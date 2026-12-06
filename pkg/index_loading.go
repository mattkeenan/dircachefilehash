package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// statForMemo extracts identity for the read-only mmap memo from an
// os.FileInfo. Returns the zero value if the underlying syscall.Stat_t is
// unavailable (non-Unix platforms — dcfh is Unix-only by design, so
// this should never trigger; defensive).
func statForMemo(info os.FileInfo) cachedStat {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return cachedStat{}
	}
	return cachedStat{
		dev:   st.Dev,
		ino:   st.Ino,
		size:  info.Size(),
		mtime: info.ModTime().UnixNano(),
	}
}

// loadIndexShared returns the cached *Index for path, loading and
// memoising on first call or stat mismatch. The memo owns the mapping;
// callers must NOT DecRef the returned Index's File — the memo holds the
// single construction ref, so a caller DecRef unmaps while the memo still
// serves the *Index. Skiplist entries built from idx.Refs remain valid as
// long as the MetaStore is open: stat-mismatch evictions move the old
// entry to orphanIndices rather than unmapping immediately, and Close
// drains both.
//
// The key is the literal path string; two spellings of one file get two
// mappings. There is no release path before Close, by design. Each
// retained set is a mapping, a Refs slice and an fd. loadedIndices holds
// one set per path spelling; orphanIndices adds one per stat change per
// path; neither drains before Close. The fd is the ceiling: exhaustion
// surfaces as EMFILE process-wide, failing hash workers and the walker,
// not only index loads. Bounded by argv for the one-shot CLI; acceptable
// only because index selectors never reach the wire.
func (ms *MetaStore) loadIndexShared(path string) (*Index, error) {
	// The path stat is the comparison operand ("does this path still name
	// the file we mapped?"); the stored identity comes from the mapped fd.
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotRegularFile(path)
	}
	stat := statForMemo(info)

	ms.loadedMu.Lock()
	defer ms.loadedMu.Unlock()

	if ms.loadedIndices == nil {
		ms.loadedIndices = make(map[string]*Index)
	}

	if cached, ok := ms.loadedIndices[path]; ok {
		if cached.Stat == stat {
			return cached, nil
		}
		ms.orphanIndices = append(ms.orphanIndices, cached)
		delete(ms.loadedIndices, path)
	}

	idx, err := ms.loadIndexFromFileWithTracking(path)
	if err != nil {
		return nil, err
	}
	ms.loadedIndices[path] = idx
	return idx, nil
}

// loadMainIndexShared returns the memoised main index, creating an empty
// main.idx if none exists.
func (ms *MetaStore) loadMainIndexShared() (*Index, error) {
	idx, err := ms.loadIndexShared(ms.IndexFile)
	if os.IsNotExist(err) {
		if err := ms.createEmptyIndex(); err != nil {
			return nil, fmt.Errorf("failed to create empty main index: %w", err)
		}
		idx, err = ms.loadIndexShared(ms.IndexFile)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load main index: %w", err)
	}

	// ms.mainIndex is a non-owning per-type pointer used by IndexTimestamp
	// (pkg/metastore.go) for the mmap RWMutex. The memo owns lifetime.
	if idx.File != nil {
		idx.File.Type = "main"
		ms.registerIndex("main", idx.File)
	}
	return idx, nil
}

// LoadMainIndex loads the main index file into a skiplist with "main" context
func (ms *MetaStore) LoadMainIndex() (*skiplistWrapper, error) {
	idx, err := ms.loadMainIndexShared()
	if err != nil {
		return nil, err
	}
	return buildSkiplistFromRefs(idx.Refs, MainContext), nil
}

// mainIterator streams main.idx in path order. A sorted index is streamed
// in place; an out-of-order or duplicate-path one falls back to a skiplist,
// which sorts and collapses it as before.
func (ms *MetaStore) mainIterator(ctx context.Context, name string) (BinaryEntryIterator, error) {
	idx, err := ms.loadMainIndexShared()
	if err != nil {
		return nil, err
	}
	if idx.Sorted {
		return newSortedRefsIterator(ctx, idx, name), nil
	}
	return NewBinaryEntrySkiplistIterator(ctx, buildSkiplistFromRefs(idx.Refs, MainContext), name), nil
}

// overlayCache merges the cache overlay over base. On a cache load error it
// returns base unchanged with the error, so the caller decides whether the
// cache is optional (update) or required (status, diff).
func (ms *MetaStore) overlayCache(ctx context.Context, base BinaryEntryIterator, name string) (BinaryEntryIterator, error) {
	cache, err := ms.loadCacheIndex()
	if err != nil {
		return base, err
	}
	if cache.IsEmpty() {
		return base, nil
	}
	return newMergeIterator(base, NewBinaryEntrySkiplistIterator(ctx, cache, "cache"), name), nil
}

// mainCacheIterator streams the cache+main view, failing on a cache error.
func (ms *MetaStore) mainCacheIterator(ctx context.Context, name string) (BinaryEntryIterator, error) {
	base, err := ms.mainIterator(ctx, name)
	if err != nil {
		return nil, err
	}
	it, err := ms.overlayCache(ctx, base, name)
	if err != nil {
		_ = base.Close()
		return nil, fmt.Errorf("failed to load cache index: %w", err)
	}
	return it, nil
}

// LoadMergedMainCacheIndex loads the main index and merges the cache index on
// top, giving callers the complete existing file state without scanning.
func (ms *MetaStore) LoadMergedMainCacheIndex() (*skiplistWrapper, error) {
	// Load main index as base
	mergedSkiplist, err := ms.LoadMainIndex()
	if err != nil {
		return nil, fmt.Errorf("failed to load main index: %w", err)
	}

	// Load cache index and merge into the merged skiplist (avoid .Copy() - merge directly)
	cacheSkiplist, err := ms.loadCacheIndex()
	if err != nil {
		// Cache index might not exist, continue with just main index
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load cache index: %w", err)
		}
	} else {
		// Merge cache into the merged skiplist (name reflects its actual purpose)
		if err := mergedSkiplist.Merge(cacheSkiplist, MergeTheirs); err != nil {
			return nil, fmt.Errorf("failed to merge cache index: %w", err)
		}
	}

	return mergedSkiplist, nil
}

// LoadCacheIndex loads the cache index file and merges timestamped cache files
func (ms *MetaStore) loadCacheIndex() (*skiplistWrapper, error) {
	skiplist := NewSkiplistWrapper(16, CacheContext)

	idx, err := ms.loadIndexShared(ms.CacheFile)
	switch {
	case err == nil:
		if idx.File != nil {
			idx.File.Type = "cache"
			ms.registerIndex("cache", idx.File)
		}
		for _, ref := range idx.Refs {
			skiplist.Insert(ref, CacheContext)
		}
		if IsDebugEnabled("load") {
			VerboseLog(3, "loadCacheIndex: loaded %d entries from cache.idx", len(idx.Refs))
		}
	case !os.IsNotExist(err):
		return nil, fmt.Errorf("failed to load cache index: %w", err)
	}

	// Load and merge timestamped cache files in chronological order
	timestampedCaches, err := ms.ScanForTimestampedCacheFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to scan for timestamped cache files: %w", err)
	}

	for _, cacheFile := range timestampedCaches {
		if IsDebugEnabled("load") {
			VerboseLog(3, "loadCacheIndex: merging timestamped cache file: %s", filepath.Base(cacheFile))
		}

		idx, err := ms.loadIndexShared(cacheFile)
		if err != nil {
			if IsDebugEnabled("scan") {
				fmt.Fprintf(os.Stderr, "[CACHE] Warning: skipping corrupted cache file %s: %v\n", cacheFile, err)
			}
			continue
		}

		if idx.File != nil {
			idx.File.Type = "timestamped-cache"
			ms.registerIndex(fmt.Sprintf("timestamped-cache-%s", filepath.Base(cacheFile)), idx.File)
		}

		timestampedSkiplist := buildSkiplistFromRefs(idx.Refs, CacheContext)

		if err := skiplist.Merge(timestampedSkiplist, MergeTheirs); err != nil {
			return nil, fmt.Errorf("failed to merge timestamped cache file %s: %w", cacheFile, err)
		}

		if IsDebugEnabled("load") {
			VerboseLog(3, "loadCacheIndex: merged %d entries from %s", len(idx.Refs), filepath.Base(cacheFile))
		}
	}

	if IsDebugEnabled("load") && len(timestampedCaches) > 0 {
		VerboseLog(3, "loadCacheIndex: final merged cache has %d entries", skiplist.Length())
	}

	return skiplist, nil
}
