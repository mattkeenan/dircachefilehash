package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// changeCollector accumulates op-classified relative paths during an
// update so the post-run interactive-tree viewer can label each path
// Added/Modified/Deleted. It is written ONLY by the single comparison
// goroutine (via the canonical scanWriteSink — see comparison_sink.go)
// and read ONLY after runUpdatePipeline returns (wg.Wait complete), so
// no lock is needed. A nil *changeCollector means "don't collect" — the
// default, non-interactive path.
type changeCollector struct {
	added    []string
	modified []string
	deleted  []string
	// deletedSizes records the last-known size of each deleted path so the
	// post-update viewer can rank deletions by bytes — the entry is gone
	// from the merged index after the atomic rename, so this captured at
	// comparison time is the only no-extra-walk source (task 12, KD3).
	deletedSizes map[string]int64
}

// add records one op-classified path. size is the last-known file size,
// used only for the OpDeleted branch (0 for other ops). OpUnchanged is
// ignored.
func (c *changeCollector) add(op PipelineOp, path string, size int64) {
	if c == nil {
		return
	}
	switch op {
	case OpNewFile:
		c.added = append(c.added, path)
	case OpModified:
		c.modified = append(c.modified, path)
	case OpDeleted:
		c.deleted = append(c.deleted, path)
		if c.deletedSizes == nil {
			c.deletedSizes = make(map[string]int64)
		}
		c.deletedSizes[path] = size
	}
}

// runUpdate scans the whole repository and updates the index using the
// pipeline. It is the non-collecting, whole-repo entry point used
// throughout the codebase and tests; path-scoped and/or change-set
// collecting updates go through runUpdateCollecting (used by Apply).
// A retained index (failed final rename) counts as success, per Task 23's
// FR3 carve-out.
func runUpdate(ctx context.Context, ms *MetaStore, sr *ScanRun, flags map[string]string) error {
	_, err := runUpdateCollecting(ctx, ms, sr, flags, nil)
	if _, ok := errors.AsType[*indexRetainedError](err); ok {
		return nil
	}
	return err
}

// runUpdateCollecting is runUpdate with an optional change collector
// threaded to the canonical update pass only (never the cache-refresh
// delta pass — see updateSpecificPaths). collector may be nil. It returns
// the totals of the new main.idx; they are zero on any error.
func runUpdateCollecting(ctx context.Context, ms *MetaStore, sr *ScanRun, flags map[string]string, collector *changeCollector, paths ...string) (RepoStats, error) {
	ms.applyOverridesToScanRun(sr, flags)

	if len(paths) == 0 {
		// No specific paths: update entire repository - put everything in main index
		return ms.updateFullRepository(ctx, sr, collector)
	}
	// Specific paths: selective update - manage main vs cache indices
	return ms.updateSpecificPaths(ctx, sr, paths, collector)
}

// updateFullRepository updates the entire repository: everything goes into
// the main index, and the cache index is removed.
func (ms *MetaStore) updateFullRepository(ctx context.Context, sr *ScanRun, collector *changeCollector) (RepoStats, error) {
	// Compare against main+cache so unchanged files are not re-hashed. An
	// unloadable main falls back to an empty base; the cache is optional.
	left, err := ms.mainIterator(ctx, "existing")
	if err != nil {
		left = NewBinaryEntrySkiplistIterator(ctx, nil, "empty")
	}
	left, _ = ms.overlayCache(ctx, left, "existing")

	// Pipeline: comparison → hash → reorder → write, with atomic rename on
	// success. A retained index returns early too, keeping cache.idx.
	totals, err := ms.performPipelineScan(ctx, sr, []string{}, left, collector)
	if err != nil {
		return RepoStats{}, fmt.Errorf("pipeline scan failed: %w", err)
	}

	// Remove cache file since everything is now in main index
	_ = os.Remove(ms.CacheFile) // Non-fatal if it fails
	_ = ms.checkForOrphanedIndexFiles()

	return totals, nil
}

// updateSpecificPaths updates only specified paths: changed entries land in
// the main index and the cache index is refreshed afterwards.
func (ms *MetaStore) updateSpecificPaths(ctx context.Context, sr *ScanRun, paths []string, collector *changeCollector) (RepoStats, error) {
	// Compare against main+cache so unchanged files are not re-hashed; the
	// cache is optional.
	left, err := ms.mainIterator(ctx, "existing")
	if err != nil {
		return RepoStats{}, fmt.Errorf("failed to load main index: %w", err)
	}
	left, _ = ms.overlayCache(ctx, left, "existing")

	// Pipeline: comparison → hash → reorder → write, with atomic rename on
	// success. The collector attaches to THIS canonical pass only. A
	// retained index returns early, skipping the cache refresh.
	totals, err := ms.performPipelineScan(ctx, sr, paths, left, collector)
	if err != nil {
		return RepoStats{}, fmt.Errorf("update interrupted: %w", err)
	}
	// Refresh cache.idx so it reflects the new main index state. The
	// collector is deliberately NOT passed here — this delta pass would
	// otherwise re-record the same paths and corrupt the change-set.
	if err := ms.refreshFsScanCache(ctx, sr); err != nil {
		return RepoStats{}, fmt.Errorf("failed to update cache: %w", err)
	}

	_ = ms.checkForOrphanedIndexFiles()
	return totals, nil
}
