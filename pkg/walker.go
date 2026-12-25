package dircachefilehash

import (
	"context"
	"errors"
)

// Walker produces sorted filesystem metadata under a root. The channel
// carries the existing *scannedPath type so downstream consumers
// (FilesystemScanIterator, Hwang-Lin callbacks) stay unchanged
// when the underlying filesystem source swaps between local syscalls
// and a wire-backed walker.
//
// Implementations MUST close resultChan when the walk completes, whether
// normally or due to context cancellation; streaming errors are reported
// by closing the channel and returning from Walk.
//
// paths limits the walk to what lies inside them; empty means everything. They
// must be clean and relative to the root, as normaliseUpdatePaths makes them:
// others are not checked, and can loop or leave the root. A walker may send
// more than was asked for, so the consumer has to select. The consumer takes a
// path that is missing for deleted, which is right for what the ignore and
// symlink rules leave out. Where the walker could not look, it has to add the
// place to sr.unread, before it closes resultChan or sends any path that sorts
// after something the place covers. A walker whose paths are not on this machine
// also fills sr.linkTargets, before it sends the first path. Before that, every
// walker has to call checkNamed, or a mistyped path passes for a success.
//
// sr carries the per-call instruments and scratch state (symlink mode,
// scan-time --ignore predicate, etc.). Walkers read what they need
// from sr; the per-repo identity lives in sr.Store.
type Walker interface {
	Walk(ctx context.Context, paths []string, sr *ScanRun, resultChan chan<- *scannedPath) error
	Close() error
}

// errUnhashed is what a Hasher returns if only the one file cannot be read. The
// run goes on without it. Every other error ends the run.
var errUnhashed = errors.New("the content could not be read")

// Hasher computes content hashes for files addressed by a path relative
// to the repository root. The buffer is caller-owned, pre-allocated per
// worker, and reused across calls to avoid GC pressure when hashing
// many files; local implementations MUST use it for their read loop.
// Wire implementations that don't read file bytes locally may leave it
// untouched.
//
// Returned hashType identifies the algorithm (SHA1=1, SHA256=2, SHA512=3)
// so callers can record it without a side-channel config lookup.
type Hasher interface {
	HashOne(ctx context.Context, relPath string, buffer []byte) ([]byte, uint16, error)
	// HashLink hashes the target path of the symlink at relPath, not what it
	// leads to. sr is that of the scan that saw the symlink.
	HashLink(sr *ScanRun, relPath string) ([]byte, uint16, error)
	Close() error
}
