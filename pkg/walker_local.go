package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"syscall"
)

// localWalker delegates filesystem scanning to the metaStore's scanPath.
// Stateless — the per-call ScanRun carries everything walker-relevant;
// territory identity (RootDir) is reached via sr.Store.
type localWalker struct{}

func (lw *localWalker) Walk(ctx context.Context, paths []string, sr *ScanRun, resultChan chan<- *scannedPath) error {
	return sr.Store.scanPath(ctx, sr, paths, resultChan)
}

func (lw *localWalker) Close() error { return nil }

// localHasher hashes files on the local filesystem through the existing
// HashFileInterruptibleToBytes pipeline. Paths are resolved against
// ms.RootDir so callers pass repository-relative paths.
type localHasher struct{ ms *MetaStore }

func (lh *localHasher) HashOne(ctx context.Context, relPath string, buffer []byte) ([]byte, uint16, error) {
	filePath := filepath.Join(lh.ms.RootDir, relPath)
	hash, hashType, err := lh.ms.HashFileInterruptibleToBytes(ctx, filePath, buffer)
	return hash, hashType, judgeLocal(err)
}

func (lh *localHasher) HashLink(_ *ScanRun, relPath string) ([]byte, uint16, error) {
	hash, hashType, err := lh.ms.hashSymlinkTargetToBytes(filepath.Join(lh.ms.RootDir, relPath))
	return hash, hashType, judgeLocal(err)
}

// judgeLocal says whose failure err is. An error of the system belongs to the
// file, unless the system had nothing left to open any file with.
func judgeLocal(err error) error {
	// First, as it would take errUnhashed away too.
	err = withoutPath(err)
	var errno syscall.Errno
	if !errors.As(err, &errno) || errno == syscall.EMFILE || errno == syscall.ENFILE || errno == syscall.ENOMEM {
		return err
	}
	return fmt.Errorf("%w: %w", errUnhashed, err)
}

func (lh *localHasher) Close() error { return nil }
