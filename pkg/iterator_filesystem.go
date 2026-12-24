package dircachefilehash

import (
	"context"
	"fmt"
)

// FilesystemScanIterator streams files directly from filesystem scanning
// using BinaryEntryInterface. This provides memory-efficient iteration that
// maintains strict sorted order required by the Hwang-Lin algorithm.
// Hash coordination is handled by callbacks, not the iterator.
type FilesystemScanIterator struct {
	iteratorBase

	// Filesystem scanning
	sr          *ScanRun
	paths       []string
	scanChan    chan *scannedPath
	ctx         context.Context
	cancel      context.CancelFunc
	scanStarted bool
	walkDone    chan struct{} // closed once the walk has returned
	scanError   error         // the walk's result; read only after walkDone
}

// NewFilesystemScanIterator creates a new iterator that scans
// paths using BinaryEntryInterface. What paths must look like, and that more
// than them can come back, is described at Walker. sr carries the
// walker, ignore predicate, and territory back-reference (sr.Store).
func NewFilesystemScanIterator(ctx context.Context, sr *ScanRun, paths []string, name string) *FilesystemScanIterator {
	if sr == nil || sr.Store == nil {
		return &FilesystemScanIterator{
			iteratorBase: iteratorBase{
				name:      name,
				exhausted: true,
			},
		}
	}

	childCtx, cancel := context.WithCancel(ctx)

	iterator := &FilesystemScanIterator{
		iteratorBase: iteratorBase{name: name},
		sr:           sr,
		paths:        paths,
		scanChan:     make(chan *scannedPath, 100), // Buffered for performance
		ctx:          childCtx,
		cancel:       cancel,
		walkDone:     make(chan struct{}),
	}

	return iterator
}

// Next returns the next file entry from the filesystem scan as BinaryEntryInterface
func (ufsi *FilesystemScanIterator) Next() (BinaryEntryInterface, error) {
	if err := ufsi.checkClosed(); err != nil {
		return nil, err
	}

	// Check if we're already exhausted (e.g., due to nil MetaStore)
	if ufsi.exhausted {
		return nil, nil
	}

	// Start scanning if not already started
	if !ufsi.scanStarted {
		if err := ufsi.startScan(); err != nil {
			ufsi.markExhausted()
			return nil, fmt.Errorf("failed to start filesystem scan: %w", err)
		}
	}

	// Get the next scanned file
	scanned, err := ufsi.getNextScannedFile()
	if err != nil {
		return nil, err
	}

	if scanned == nil {
		// No more files - exhausted
		ufsi.markExhausted()
		return nil, nil
	}

	// Create BEScanEntry from scanned file
	scanEntry := ufsi.createScanEntry(scanned)

	// Iterator is synchronous: just creates entries with metadata
	// Hash coordination happens in callbacks using CallbackHashCoordinator pattern

	// Update current path and return the interface
	ufsi.updateCurrentPathFromInterface(scanEntry)
	return scanEntry, nil
}

// getNextScannedFile gets the next scanned file from the scan channel, or nil
// once a walk that succeeded has sent them all.
func (ufsi *FilesystemScanIterator) getNextScannedFile() (*scannedPath, error) {
	select {
	case scanned, ok := <-ufsi.scanChan:
		if ok {
			return scanned, nil
		}
		// A walker closes the channel before it returns its error. Reporting
		// the end now could pass a failed walk off as a complete one, and
		// every file it did not reach as deleted.
		select {
		case <-ufsi.walkDone:
			return nil, ufsi.scanError
		case <-ufsi.ctx.Done():
		}
	case <-ufsi.ctx.Done():
	}
	return nil, fmt.Errorf("filesystem scan interrupted: %w", ufsi.ctx.Err())
}

// createScanEntry creates a heap-allocated BEScanEntry from scannedPath
// v0.7: No scan index file needed - direct heap allocation with lazy hashing
func (ufsi *FilesystemScanIterator) createScanEntry(scanned *scannedPath) BinaryEntryInterface {
	// v0.7: Create heap-allocated entry directly (no scan index file)
	// Entry will have metadata but no hash initially (lazy hashing)
	return NewBEScanEntry(scanned.RelPath, scanned.Info, scanned.StatInfo)
}

// startScan begins the filesystem scanning in a separate goroutine
func (ufsi *FilesystemScanIterator) startScan() error {
	if ufsi.scanStarted {
		return nil
	}

	if ufsi.sr == nil || ufsi.sr.Store == nil {
		return fmt.Errorf("ScanRun or its Store is nil")
	}

	ufsi.scanStarted = true

	// Start scanning in background goroutine
	go func() {
		defer close(ufsi.walkDone)
		// The walker closes scanChan itself.
		ufsi.scanError = ufsi.sr.Walker.Walk(ufsi.ctx, ufsi.paths, ufsi.sr, ufsi.scanChan)
	}()

	return nil
}

// Close stops the filesystem scan and releases resources
func (ufsi *FilesystemScanIterator) Close() error {
	// Check if already closed to prevent double-close
	if err := ufsi.checkClosed(); err != nil {
		return nil //nolint:nilerr // intentional: double-close is a no-op, not an error
	}

	ufsi.markClosed()

	// Signal shutdown to scanning goroutine
	if ufsi.cancel != nil {
		ufsi.cancel()
	}

	// Drain any remaining entries from the channel (non-blocking)
	if ufsi.scanChan != nil {
		// Non-blocking drain - just empty what's currently buffered.
		// Must check ok to stop when channel is closed (closed channels
		// return zero values on every read, causing infinite loops).
	drainLoop:
		for {
			select {
			case _, ok := <-ufsi.scanChan:
				if !ok {
					break drainLoop // channel closed
				}
			default:
				break drainLoop // nothing buffered
			}
		}
	}

	return nil
}
