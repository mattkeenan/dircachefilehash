package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// changeCollector accumulates op-classified relative paths during an
// update so the post-run interactive-tree viewer can label each path
// Added/Modified/Deleted, and a dry run can list them. It is written ONLY by the single comparison
// goroutine (via the canonical scanWriteSink — see comparison_sink.go)
// and read ONLY after runUpdatePipeline returns, so no lock is needed. That
// function trims the lists once, after wg.Wait, when no stage runs any longer.
// A nil *changeCollector means "don't collect" — the default, non-interactive
// path.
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
		path = strings.Clone(path) // it points into the mapping of main.idx, which Close ends
		c.deleted = append(c.deleted, path)
		if c.deletedSizes == nil {
			c.deletedSizes = make(map[string]int64)
		}
		c.deletedSizes[path] = size
	}
}

// drop takes the files that turned out to be unreadable out of the lists. A
// deletion is never one of them.
func (c *changeCollector) drop(unhashed func(string) bool) {
	if c == nil {
		return
	}
	c.added = slices.DeleteFunc(c.added, unhashed)
	c.modified = slices.DeleteFunc(c.modified, unhashed)
}

// runUpdate scans the whole repository and updates the index using the
// pipeline. It is the non-collecting, whole-repo entry point used
// throughout the codebase and tests; path-scoped and/or change-set
// collecting updates go through runUpdateCollecting (used by Apply).
// An update that only warns counts as success.
func runUpdate(ctx context.Context, ms *MetaStore, sr *ScanRun, flags map[string]string) error {
	_, err := runUpdateCollecting(ctx, ms, sr, flags, nil)
	if _, ok := errors.AsType[*updateWarningError](err); ok {
		return nil
	}
	return err
}

// normaliseUpdatePaths returns the arguments as clean paths relative to the
// repository, the root as ".".
func normaliseUpdatePaths(root string, args []string) ([]string, error) {
	base := root
	if IsRemote(root) {
		uri, err := ParseRepoURI(root)
		if err != nil {
			return nil, err
		}
		base = uri.Path
	}
	paths := make([]string, 0, len(args))
	for _, arg := range args {
		rel := arg
		var err error
		if filepath.IsAbs(arg) {
			rel, err = filepath.Rel(base, arg)
		}
		// IsLocal must see the argument before Clean, which turns "" into ".".
		if err != nil || !filepath.IsLocal(rel) {
			return nil, fmt.Errorf("path %q is outside repository %q", arg, root)
		}
		paths = append(paths, filepath.Clean(rel))
	}
	return paths, nil
}

// pathCheckError marks an error of checkNamed on its way through the pipeline,
// whose stages would add their names to it.
type pathCheckError struct{ error }

// checkNamed fails if one of names is neither on disk, as onDisk tells, nor in
// main.idx, itself or with something below it. main.idx is only loaded if the
// answer depends on it, as an update of everything works without. notFound says
// where onDisk has looked.
func (ms *MetaStore) checkNamed(ctx context.Context, names []string, onDisk func(string) bool, notFound string) error {
	left := slices.DeleteFunc(slices.Clone(names), onDisk)
	if len(left) == 0 {
		return nil
	}
	// A store that is closed after a cancelled run would keep what is loaded now.
	if err := ctx.Err(); err != nil {
		return err
	}
	notNamed := pathCheckError{fmt.Errorf("path %q names nothing: %s, and main.idx has no entry for it", left[0], notFound)}
	idx, err := ms.loadIndexShared(ms.IndexFile)
	if os.IsNotExist(err) {
		return notNamed // a dry run does not create it
	}
	if err != nil {
		return pathCheckError{fmt.Errorf("path %q: %s, and failed to load main index: %w", left[0], notFound, err)}
	}
	if idx.File != nil {
		// Nobody waits for the walk when a run is cancelled, so the store may
		// be closed while this reads.
		idx.File.IncRef()
		defer idx.File.DecRef()
	}
	it := newSortedRefsIterator(ctx, idx, "named paths")
	defer func() { _ = it.Close() }()
	for {
		entry, err := it.Next()
		if err != nil {
			return err
		}
		if entry == nil {
			return notNamed
		}
		if deleted, err := entry.IsDeleted(); err != nil {
			return err
		} else if deleted {
			continue
		}
		path, err := entry.RelativePath()
		if err != nil {
			return err
		}
		left = slices.DeleteFunc(left, func(name string) bool { return hasPathPrefix(path, name) })
		if len(left) == 0 {
			return nil
		}
	}
}

// runUpdateCollecting is runUpdate with path arguments and an optional
// change collector; collector may be nil. It returns the totals of the new
// main.idx, which a dry run does not write; they are zero on any error.
func runUpdateCollecting(ctx context.Context, ms *MetaStore, sr *ScanRun, flags map[string]string, collector *changeCollector, paths ...string) (RepoStats, error) {
	paths, err := normaliseUpdatePaths(ms.RootDir, paths)
	if err != nil {
		return RepoStats{}, err
	}
	ms.applyOverridesToScanRun(sr, flags)

	isRoot := func(p string) bool { return p == "." }
	sr.named = slices.DeleteFunc(slices.Clone(paths), isRoot)
	var totals RepoStats
	if len(paths) == 0 || slices.ContainsFunc(paths, isRoot) {
		// Update entire repository - put everything in main index
		totals, err = ms.updateFullRepository(ctx, sr, collector)
	} else {
		// Specific paths: selective update - manage main vs cache indices
		totals, err = ms.updateSpecificPaths(ctx, sr, paths, collector)
	}
	if check, ok := errors.AsType[pathCheckError](err); ok {
		err = check.error
	}
	return totals, err
}

// updateBase streams main.idx for the comparison. In a dry run a missing one
// is not created, and counts as empty.
func (ms *MetaStore) updateBase(ctx context.Context, sr *ScanRun) (BinaryEntryIterator, error) {
	if sr.dryRun {
		if _, err := ms.loadIndexShared(ms.IndexFile); os.IsNotExist(err) {
			return NewBinaryEntrySkiplistIterator(ctx, nil, "empty"), nil
		}
	}
	return ms.mainIterator(ctx, "existing")
}

// updateFullRepository updates the entire repository: everything goes into
// the main index, and the cache index is removed.
func (ms *MetaStore) updateFullRepository(ctx context.Context, sr *ScanRun, collector *changeCollector) (RepoStats, error) {
	// The cache only supplies hashes; one that does not load supplies none.
	cache, _ := ms.loadCacheIndex()
	// An unloadable main falls back to an empty base.
	left, mainErr := ms.updateBase(ctx, sr)
	if mainErr != nil {
		left = NewBinaryEntrySkiplistIterator(ctx, nil, "empty")
	}

	// Pipeline: comparison → hash → reorder → write, with atomic rename on
	// success. A retained index returns early too, keeping cache.idx.
	totals, err := ms.performPipelineScan(ctx, sr, nil, left, cache, collector)
	if err != nil {
		return RepoStats{}, fmt.Errorf("pipeline scan failed: %w", err)
	}
	if sr.dryRun {
		if mainErr != nil {
			return RepoStats{}, &updateWarningError{
				Totals: totals,
				Err:    fmt.Errorf("main.idx cannot be read and would be replaced, every file counts as new: %w", mainErr),
			}
		}
		return totals, nil
	}

	// Remove cache file since everything is now in main index
	_ = os.Remove(ms.CacheFile) // Non-fatal if it fails
	_ = ms.checkForOrphanedIndexFiles()

	return totals, nil
}

// updateSpecificPaths updates only what is inside paths: main.idx keeps its
// other entries, and so does the cache, which is written again without a scan.
func (ms *MetaStore) updateSpecificPaths(ctx context.Context, sr *ScanRun, paths []string, collector *changeCollector) (RepoStats, error) {
	// Loaded before the scan, as replacing main.idx removes the timestamped
	// files that belong to the cache.
	cache, cacheErr := ms.loadCacheIndex()
	left, err := ms.updateBase(ctx, sr)
	if err != nil {
		return RepoStats{}, fmt.Errorf("failed to load main index: %w", err)
	}

	// Pipeline: comparison → hash → reorder → write, with atomic rename on
	// success. A retained index returns early, and the cache stays as it is.
	totals, err := ms.performPipelineScan(ctx, sr, paths, left, cache, collector)
	if err != nil {
		return RepoStats{}, fmt.Errorf("update interrupted: %w", err)
	}
	if sr.dryRun {
		if cacheErr != nil {
			return RepoStats{}, &updateWarningError{
				Totals: totals,
				Err:    fmt.Errorf("the update would drop the unreadable %s: %w", ms.CacheFile, cacheErr),
			}
		}
		return totals, nil
	}
	if err := ms.writeCacheOutside(ctx, cache, paths); err != nil {
		return RepoStats{}, fmt.Errorf("failed to update cache: %w", err)
	}

	_ = ms.checkForOrphanedIndexFiles()
	if cacheErr != nil {
		return RepoStats{}, &updateWarningError{
			Totals: totals,
			Err:    fmt.Errorf("dropped the unreadable %s; the next status makes it again: %w", ms.CacheFile, cacheErr),
		}
	}
	return totals, nil
}

// writeCacheOutside replaces cache.idx with the entries of cache that lie
// outside paths. Inside them main.idx is what the scan just saw, so there is
// no difference left to keep; where the scan could not look, the next status
// that can finds it again. An old entry without a hash is left out: it would hide
// the one in main.idx from dupes. On an error the new file is removed, as the next
// load would lay it over cache.idx. cache may be nil.
func (ms *MetaStore) writeCacheOutside(ctx context.Context, cache *skiplistWrapper, paths []string) (err error) {
	serialiser := NewEntrySerialiser()
	var entries [][]byte
	it := NewBinaryEntrySkiplistIterator(ctx, cache, "cache")
	for {
		entry, err := it.Next()
		if err != nil {
			return err
		}
		if entry == nil {
			break
		}
		path, err := entry.RelativePath()
		if err != nil {
			return fmt.Errorf("failed to get cached path: %w", err)
		}
		if insidePaths(paths, path) {
			continue
		}
		if deleted, err := entry.IsDeleted(); err != nil {
			return fmt.Errorf("failed to read cached entry: %w", err)
		} else if !deleted && hasNoHash(entry) {
			continue
		}
		data, err := serialiser.Serialise(entry)
		if err != nil {
			return fmt.Errorf("failed to serialise cached entry: %w", err)
		}
		entries = append(entries, data)
	}

	tempName := ms.GenerateTimestampedFileName("cache")
	writer, err := NewTempIndexWriter(ms, tempName)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tempName)
		}
	}()
	if err := errors.Join(writer.WriteSerialised(entries), writer.Close()); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return promoteCacheIndex(ms, tempName)
}
