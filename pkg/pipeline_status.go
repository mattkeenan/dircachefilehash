package dircachefilehash

import (
	"context"
	"fmt"
	"sync"
)

// RunStatusPipeline executes the 4-stage status pipeline:
//
//	Stage 1 (Compare)  → main.idx vs filesystem, with cache as hash lookup
//	Stage 2 (Hash)     → worker pool computes file hashes for uncached changes
//	Stage 3 (Reorder)  → reassembles entries in path-sorted order
//	Stage 4 (Write)    → serialises entries and writes to temp cache index file
//
// Only entries that differ from main are written to the cache (sparse delta).
// The resulting cache file IS the status — its entries are the changes.
// The caller derives StatusResult by reading the cache after the pipeline completes.
//
// A cancelled run returns the context's error. The file at tempPath then holds
// some of the changes only, and none whose hash the cancel cut short.
func RunStatusPipeline(callerCtx context.Context, ms *MetaStore, sr *ScanRun, cacheSkiplist *skiplistWrapper, leftIter, rightIter BinaryEntryIterator, tempPath string) error {
	const bufSize = 100

	hashCh := make(chan *PipelineEntry, bufSize)
	bypassCh := make(chan *PipelineEntry, bufSize)
	hashedCh := make(chan *PipelineEntry, bufSize)
	retiredCh := make(chan *PipelineEntry, bufSize)

	ctx, cancel := context.WithCancel(callerCtx)
	defer cancel()

	var errs []error
	var errMu sync.Mutex
	var wg sync.WaitGroup

	recordErr := func(err error) {
		if err != nil {
			errMu.Lock()
			errs = append(errs, err)
			errMu.Unlock()
			cancel()
		}
	}

	// Made before the stages start: the comparison takes its sequence numbers
	// from it.
	rb := newReorderBuffer(retiredCh)

	// Delta (cache-refresh) pass: never collect change-set labels here —
	// that is the canonical update pass's job (see comparison_sink.go).
	sink := newScanWriteSink(ctx, rb, cacheSkiplist, scanWriteDelta, hashCh, bypassCh, nil)
	sink.unread = &sr.unread

	// --- Stage 1: Compare (main.idx vs filesystem) ---
	wg.Go(func() {
		adapter := newSinkCallbackAdapter(sink)
		err := hwangLin(leftIter, rightIter, adapter, ctx)
		if err != nil && ctx.Err() == nil {
			recordErr(fmt.Errorf("comparison stage: %w", err))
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
	wg.Go(func() {
		// The totals describe the sparse cache delta, not the repo.
		_, err := runWriteStage(ctx, ms, tempPath, retiredCh)
		if err != nil && ctx.Err() == nil {
			recordErr(fmt.Errorf("write stage: %w", err))
		}
	})

	wg.Wait()

	if len(errs) > 0 {
		return errs[0]
	}

	// The stages do not report a cancel. The caller's own context is asked,
	// because the derived one can learn of it later.
	return callerCtx.Err()
}
