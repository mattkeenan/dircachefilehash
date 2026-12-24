package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
)

// hashPool is a bounded worker pool that computes file hashes for PipelineEntry
// values. Workers read from input, compute the hash, call entry.SetHash(), and
// forward the entry to output. A file that cannot be read goes on with its old
// entry, or with none; any other error ends the pool.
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
// getHashBufferSize.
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

// Run starts the worker pool and blocks until all workers have ended, one has
// failed, or ctx is cancelled. Only a run without an error closes the output
// channel: otherwise the reorder buffer could report the missing entries before
// this error is recorded, and workers that are left behind could still send.
func (hp *hashPool) Run(ctx context.Context) error {
	bufferSize, err := hp.ms.getHashBufferSize()
	if err != nil {
		return fmt.Errorf("failed to get hash buffer size: %w", err)
	}

	ctx, fail := context.WithCancelCause(ctx)
	defer fail(nil)

	var wg sync.WaitGroup
	for range hp.workers {
		wg.Go(func() { hp.worker(ctx, fail, make([]byte, bufferSize)) })
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
	case <-ctx.Done():
		// Cancelled, or one failed: a worker may be parked inside an
		// uninterruptible/slow read() it cannot break out of (ctx is only
		// checked between reads). Stop *waiting* on it rather than hang the
		// pipeline. Leave hp.output OPEN — a late-returning worker still
		// selects on ctx.Done() in its send (see worker()) and won't send, so
		// closing here would risk send-on-closed; the only consumer
		// (reorderBuffer) returns on the context of the pipeline. Safe because
		// dcfh is a one-shot CLI: the abandoned worker and this done-goroutine
		// die with the process. A long-lived consumer would leak one set per
		// cancel and must revisit this.
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	close(hp.output)
	return nil
}

// worker processes entries from the input channel until it is closed or the
// context is cancelled. It calls fail with an error that belongs to the run.
func (hp *hashPool) worker(ctx context.Context, fail context.CancelCauseFunc, buffer []byte) {
	for {
		select {
		case <-ctx.Done():
			return
		case pe, ok := <-hp.input:
			if !ok {
				return // input closed
			}
			err := hp.hashEntry(ctx, pe, buffer)
			// First, as the cancel can be what err comes from. And a cancelled
			// hash is an empty one, which the select below could still send.
			if ctx.Err() != nil {
				return
			}
			if err != nil && !hp.keepOld(pe, err) {
				fail(err)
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

// keepOld puts the old entry in the place of a file that could not be read, and
// notes the file for the warnings. It reports false if err is not of that kind.
func (hp *hashPool) keepOld(pe *PipelineEntry, err error) bool {
	if !errors.Is(err, errUnhashed) {
		return false
	}
	relPath, pathErr := pe.Entry.RelativePath()
	if pathErr != nil {
		return false
	}
	if IsDebugEnabled("hash") {
		VerboseLog(3, "[HASH-POOL] Hash failed: %v", err)
	}
	hp.sr.unread.addFile(relPath)
	pe.Entry = pe.Old
	return true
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
		return fmt.Errorf("failed to get file mode for %q: %w", relPath, err)
	}

	var hashBytes []byte
	var hashType uint16

	if os.FileMode(mode)&os.ModeSymlink != 0 {
		hashBytes, hashType, err = hp.sr.FileHasher.HashLink(hp.sr, relPath)
	} else {
		hashBytes, hashType, err = hp.sr.FileHasher.HashOne(ctx, relPath, buffer)
	}

	if err == nil {
		err = entry.SetHash(hashBytes, hashType)
	}
	if err != nil {
		return fmt.Errorf("hash %q: %w", relPath, err)
	}
	return nil
}
