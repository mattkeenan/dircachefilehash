package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// hashPool is a bounded worker pool that computes file hashes for PipelineEntry
// values. Workers read from input, compute the hash, call entry.SetHash(), and
// forward the entry to output. The pool uses context.Context for cancellation.
//
// Ownership: each PipelineEntry is owned by exactly one worker while being
// hashed, then ownership transfers to the output channel consumer.
type hashPool struct {
	ms      *MetaStore
	sr      *ScanRun
	input   <-chan *PipelineEntry
	output  chan<- *PipelineEntry
	workers int
}

// newHashPool creates a hash pool. The caller must close input when no more
// entries will be sent. The pool closes output once all workers have ended;
// see Run for when it does not.
// The hasher used per file comes from sr.FileHasher; ms is held only for
// hashSymlinkTargetToBytes (territory-side helper) and getHashBufferSize.
func newHashPool(ms *MetaStore, sr *ScanRun, input <-chan *PipelineEntry, output chan<- *PipelineEntry, workers int) *hashPool {
	if workers < 1 {
		workers = 1
	}
	return &hashPool{
		ms:      ms,
		sr:      sr,
		input:   input,
		output:  output,
		workers: workers,
	}
}

// Run starts the worker pool and blocks until all workers have ended or ctx is
// cancelled. A normal run closes the output channel. It stays open when the
// pool cannot start, so that the reorder buffer does not report the missing
// entries before this error is recorded, and when workers are left behind
// after a cancel.
func (hp *hashPool) Run(ctx context.Context) error {
	bufferSize, err := hp.ms.getHashBufferSize()
	if err != nil {
		return fmt.Errorf("failed to get hash buffer size: %w", err)
	}

	var wg sync.WaitGroup
	for range hp.workers {
		wg.Go(func() { hp.worker(ctx, make([]byte, bufferSize)) })
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
		close(hp.output)
		return ctx.Err() // nil unless a cancel is what ended the workers
	case <-ctx.Done():
		// Cancelled: a worker may be parked inside an uninterruptible/slow
		// read() it cannot break out of (ctx is only checked between reads).
		// Stop *waiting* on it rather than hang the pipeline. Leave hp.output
		// OPEN — a late-returning worker still selects on ctx.Done() in its
		// send (see worker()) and won't send, so closing here would risk
		// send-on-closed; the only consumer (reorderBuffer) has already
		// returned on ctx. Safe because dcfh is a one-shot CLI: the abandoned
		// worker and this done-goroutine die with the process. A long-lived
		// consumer would leak one set per cancel and must revisit this.
		return ctx.Err()
	}
}

// worker processes entries from the input channel until it is closed or the
// context is cancelled.
func (hp *hashPool) worker(ctx context.Context, buffer []byte) {
	for {
		select {
		case <-ctx.Done():
			return
		case pe, ok := <-hp.input:
			if !ok {
				return // input closed
			}
			if err := hp.hashEntry(ctx, pe, buffer); err != nil {
				// Log hash errors but don't fail the pipeline — the entry
				// will proceed with an empty hash (matching existing behaviour
				// where hash failures are non-fatal).
				if IsDebugEnabled("hash") {
					VerboseLog(3, "[HASH-POOL] Hash failed: %v", err)
				}
			}
			// A cancelled hash is an empty one, and the select below could
			// still send it. In a kept cache file, later runs would trust it.
			if ctx.Err() != nil {
				return
			}

			select {
			case <-ctx.Done():
				return
			case hp.output <- pe:
			}
		}
	}
}

// hashEntry computes the file hash and updates the entry. The buffer is
// pre-allocated per worker and reused across files to avoid GC pressure.
func (hp *hashPool) hashEntry(ctx context.Context, pe *PipelineEntry, buffer []byte) error {
	entry := pe.Entry

	relPath, err := entry.RelativePath()
	if err != nil {
		return fmt.Errorf("failed to get relative path: %w", err)
	}

	if hook := hashPreReadHook.Load(); hook != nil {
		(*hook)(relPath)
	}

	// Check for symlink — hash target path, not target contents
	mode, err := entry.Mode()
	if err != nil {
		return fmt.Errorf("failed to get file mode for %s: %w", relPath, err)
	}

	var hashBytes []byte
	var hashType uint16

	if os.FileMode(mode)&os.ModeSymlink != 0 {
		filePath := filepath.Join(hp.ms.RootDir, relPath)
		hashBytes, hashType, err = hp.ms.hashSymlinkTargetToBytes(filePath)
	} else {
		hashBytes, hashType, err = hp.sr.FileHasher.HashOne(ctx, relPath, buffer)
	}

	if err != nil {
		return fmt.Errorf("failed to hash %s: %w", relPath, err)
	}

	if setErr := entry.SetHash(hashBytes, hashType); setErr != nil {
		return fmt.Errorf("failed to set hash for %s: %w", relPath, setErr)
	}

	return nil
}
