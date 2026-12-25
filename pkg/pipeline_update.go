package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unsafe"
)

// runUpdatePipeline executes the 4-stage update pipeline:
//
//	Stage 1 (Compare)  → classifies entries, routes to hash or bypass channel
//	Stage 2 (Hash)     → worker pool computes file hashes
//	Stage 3 (Reorder)  → reassembles entries in path-sorted order
//	Stage 4 (Write)    → serialises entries and writes to temp index file;
//	                     a dry run only counts them
//
// paths limits both the scan and what the comparison takes from it, so one
// argument feeds the two: a limited scan next to a sink that knows no paths
// would drop everything outside them. cache supplies hashes, and may be nil.
//
// It returns the totals of the entries written to tempPath; the caller
// (performPipelineScan) promotes or discards the temp file. A dry run writes
// nothing, and returns the totals of what a real one would write.
// collector, when non-nil, records op-classified changed paths during
// the comparison stage for the post-run interactive-tree view or a dry run. It is
// safe without a lock: only the single comparison goroutine writes it, it
// is trimmed here after wg.Wait() returns, and the caller reads it then.
func runUpdatePipeline(ctx context.Context, ms *MetaStore, sr *ScanRun, leftIter BinaryEntryIterator, paths []string, cache *skiplistWrapper, tempPath string, collector *changeCollector) (RepoStats, error) {
	// Channel buffer size: absorbs burst between stages without excessive memory
	const bufSize = 100

	hashCh := make(chan *PipelineEntry, bufSize)
	bypassCh := make(chan *PipelineEntry, bufSize)
	hashedCh := make(chan *PipelineEntry, bufSize)
	retiredCh := make(chan *PipelineEntry, bufSize)

	// Derive a cancellable context so any stage failure stops all others
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var errs []error
	var errMu sync.Mutex
	var wg sync.WaitGroup

	recordErr := func(err error) {
		if err != nil {
			errMu.Lock()
			errs = append(errs, err)
			errMu.Unlock()
			cancel() // signal all stages to stop
		}
	}

	// Made before the stages start: the comparison takes its sequence numbers
	// from it.
	rb := newReorderBuffer(retiredCh)

	// --- Stage 1: Compare (runs in this goroutine via hwangLin) ---
	// We run comparison in a goroutine so the other stages can start concurrently.
	wg.Go(func() {
		sink := newScanWriteSink(ctx, rb, cache, scanWriteCanonical, hashCh, bypassCh, collector)
		sink.paths = paths
		sink.unread = &sr.unread
		adapter := newSinkCallbackAdapter(sink)
		rightIter := NewFilesystemScanIterator(ctx, sr, paths, "scan")
		err := hwangLin(leftIter, rightIter, adapter, ctx)
		if err != nil {
			// If the error is from context cancellation, don't double-report
			if ctx.Err() == nil {
				recordErr(fmt.Errorf("comparison stage: %w", err))
			}
			// Ensure channels are closed even on error so downstream stages unblock
			// (OnComplete/Close may not have been called if hwangLin returned early)
			// sink.Close() is idempotent via the adapter's OnComplete
		}
	})

	// --- Stage 2: Hash Pool ---
	wg.Go(func() {
		pool := newHashPool(ms, sr, hashCh, hashedCh, sr.HashWorkers)
		if err := pool.Run(ctx); err != nil && ctx.Err() == nil {
			recordErr(fmt.Errorf("hash stage: %w", err))
		}
	})

	// --- Stage 3: Reorder Buffer ---
	wg.Go(func() {
		if err := rb.Run(ctx, bypassCh, hashedCh); err != nil && ctx.Err() == nil {
			recordErr(fmt.Errorf("reorder stage: %w", err))
		}
	})

	// --- Stage 4: Write ---
	// totals is written only by this goroutine and read after wg.Wait().
	var totals RepoStats
	wg.Go(func() {
		var err error
		if sr.dryRun {
			totals, err = drainRetired(ctx, retiredCh, checkEntrySizes)
		} else {
			totals, err = runWriteStage(ctx, ms, tempPath, retiredCh)
		}
		if err != nil && ctx.Err() == nil {
			recordErr(fmt.Errorf("write stage: %w", err))
		}
	})

	wg.Wait()

	if len(errs) > 0 {
		return RepoStats{}, errs[0]
	}
	// Not covers: what was seen in a directory that could only be read in part
	// is a change.
	collector.drop(sr.unread.isUnhashed)
	return totals, nil
}

// serialisedEntryMinLen is the shortest serialised entry from which
// FileSize and EntryFlags can be read.
var serialisedEntryMinLen = max(
	unsafe.Offsetof(binaryEntry{}.EntryFlags)+unsafe.Sizeof(binaryEntry{}.EntryFlags),
	unsafe.Offsetof(binaryEntry{}.FileSize)+unsafe.Sizeof(binaryEntry{}.FileSize),
)

// addSerialised counts one serialised entry by the MetaStore.Stats rule:
// non-deleted entries add one file and their FileSize.
func (s *RepoStats) addSerialised(data []byte) error {
	if uintptr(len(data)) < serialisedEntryMinLen {
		return fmt.Errorf("serialised entry too short: %d bytes", len(data))
	}
	if entry := (*binaryEntry)(unsafe.Pointer(&data[0])); !entry.IsDeleted() {
		s.FileCount++
		s.TotalSize += entry.FileSize
	}
	return nil
}

// serialiseForWrite produces pe's on-disk bytes, flagging deletions, and
// adds them to totals.
func serialiseForWrite(serialiser EntrySerialiser, pe *PipelineEntry, totals *RepoStats) ([]byte, error) {
	data, err := serialiser.Serialise(pe.Entry)
	if err != nil {
		return nil, fmt.Errorf("failed to serialise entry: %w", err)
	}
	// Mark deleted entries in the serialised copy (safe — it's heap-allocated)
	if pe.Operation == OpDeleted {
		markSerialisedDeleted(data)
	}
	if err := totals.addSerialised(data); err != nil {
		return nil, err
	}
	pe.WriteData = data
	return data, nil
}

// runWriteStage reads ordered entries from retiredCh, serialises them,
// and writes them to a temp index file using TempIndexWriter. It returns
// the count and total size of the non-deleted entries written, counted
// from the serialised bytes by the same rule as MetaStore.Stats, so
// update can report totals without reloading the file it wrote.
func runWriteStage(ctx context.Context, ms *MetaStore, tempPath string, retiredCh <-chan *PipelineEntry) (RepoStats, error) {
	writer, err := NewTempIndexWriter(ms, tempPath)
	if err != nil {
		return RepoStats{}, fmt.Errorf("failed to create temp index writer: %w", err)
	}
	totals, err := drainRetired(ctx, retiredCh, writer.WriteSerialised)
	if err != nil {
		// Don't close the writer properly — the temp file will be cleaned up
		_ = writer.Close()
		return RepoStats{}, err
	}
	return totals, writer.Close()
}

// drainRetired reads the ordered entries from retiredCh to the end, serialises
// them and gives them to flush in batches. It returns their totals. It is the
// whole last stage of a dry run, which only checks the entries.
func drainRetired(ctx context.Context, retiredCh <-chan *PipelineEntry, flush func([][]byte) error) (RepoStats, error) {
	var totals RepoStats

	serialiser := NewEntrySerialiser()

	// Batch entries before writing for efficiency
	const batchSize = 64
	batch := make([][]byte, 0, batchSize)

	flushBatch := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := flush(batch); err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return RepoStats{}, ctx.Err()
		case pe, ok := <-retiredCh:
			if !ok {
				// All entries received — flush remaining
				if err := flushBatch(); err != nil {
					return RepoStats{}, err
				}
				return totals, nil
			}
			if pe.Entry == nil {
				continue // the file could not be read, and has no old entry
			}

			data, err := serialiseForWrite(serialiser, pe, &totals)
			if err != nil {
				return RepoStats{}, err
			}
			batch = append(batch, data)

			if len(batch) >= batchSize {
				if err := flushBatch(); err != nil {
					return RepoStats{}, err
				}
			}
		}
	}
}

// updateWarningError reports something the user should know about an update
// that succeeded, or about a dry run, so callers treat it as a warning. Totals
// describe the new main index.
type updateWarningError struct {
	Totals RepoStats
	Err    error
}

func (e *updateWarningError) Error() string { return e.Err.Error() }

func (e *updateWarningError) Unwrap() error { return e.Err }

// discardMainIndexTemp removes an incomplete main-index temp file after a
// failed or cancelled run.
func discardMainIndexTemp(tempName string) {
	if _, err := os.Stat(tempName); err != nil {
		return
	}
	if removeErr := os.Remove(tempName); removeErr != nil && IsDebugEnabled("scan") {
		fmt.Fprintf(os.Stderr, "[PIPELINE] Warning: failed to remove incomplete main index %s: %v\n", tempName, removeErr)
	} else if IsDebugEnabled("scan") {
		fmt.Fprintf(os.Stderr, "[PIPELINE] Removed incomplete main index: %s\n", filepath.Base(tempName))
	}
}

// promoteMainIndex atomically renames a complete temp index into
// main.idx. A failed rename returns *updateWarningError carrying totals: the
// update itself succeeded (Task 23 FR3 carve-out), and the new index is kept
// for recovery. A temp that has vanished is a plain error, as there is
// nothing to keep.
func promoteMainIndex(ms *MetaStore, tempName string, totals RepoStats) error {
	stat, err := os.Stat(tempName)
	if err != nil {
		return fmt.Errorf("new main index %s missing before rename: %w", tempName, err)
	}
	if IsDebugEnabled("write") {
		VerboseLog(3, "[PIPELINE] Renaming %s (%d bytes) -> %s", tempName, stat.Size(), ms.IndexFile)
	}
	if renameErr := fsRename(tempName, ms.IndexFile); renameErr != nil {
		return &updateWarningError{
			Totals: totals,
			Err:    fmt.Errorf("main.idx not replaced; new index retained at %s: %w", tempName, renameErr),
		}
	}
	if cleanupErr := ms.CleanupTimestampedCacheFiles(); cleanupErr != nil && IsDebugEnabled("scan") {
		fmt.Fprintf(os.Stderr, "[PIPELINE] Warning: failed to cleanup timestamped cache files: %v\n", cleanupErr)
	}
	return nil
}

// performPipelineScan runs the four-stage update pipeline (compare → hash →
// reorder → write), promotes the resulting temp index to main.idx, and
// returns the totals of the entries written. On any error the totals are
// zero; a retained index carries them in *updateWarningError. A dry run stops
// before anything is written, and returns the totals all the same.
//
// The "only one scan at a time" guard (scanMutex / scanInProgress /
// lastScanError) used to live here. It is now owned by the Repo impl
// and acquired around the verb call (see localRepo.Apply); this
// function performs the work, the caller serialises the calls.
func (ms *MetaStore) performPipelineScan(ctx context.Context, sr *ScanRun, paths []string, left BinaryEntryIterator, cache *skiplistWrapper, collector *changeCollector) (RepoStats, error) {
	defer VerboseEnter()()

	sr.needUnreadList = true

	// A dry run has no name for a temp: a real update in the same second would
	// have the same one, and the deferred call would remove its file.
	var tempMainIndexFileName string
	var operationSuccessful bool
	if !sr.dryRun {
		tempMainIndexFileName = ms.GenerateTimestampedFileName("main")
		defer func() {
			if !operationSuccessful {
				discardMainIndexTemp(tempMainIndexFileName)
			}
		}()
	}

	// Run the pipeline
	totals, err := runUpdatePipeline(ctx, ms, sr, left, paths, cache, tempMainIndexFileName, collector)
	if err != nil {
		return RepoStats{}, err
	}

	// A cancelled context must not promote a partial index: the pipeline
	// stages only record errors while ctx is live (ctx.Err() == nil), so a
	// mid-scan cancel can leave runUpdatePipeline returning nil with only a
	// subset of entries written. Treating cancellation as non-success keeps
	// operationSuccessful false, so the deferred discardMainIndexTemp
	// removes the temp and main.idx is preserved.
	if ctx.Err() != nil {
		return RepoStats{}, ctx.Err()
	}
	if sr.dryRun {
		return totals, nil
	}

	// From here the temp is complete: it is either promoted or, if the
	// rename fails, retained for recovery — never discarded.
	operationSuccessful = true
	if err := promoteMainIndex(ms, tempMainIndexFileName, totals); err != nil {
		return RepoStats{}, err
	}
	return totals, nil
}
