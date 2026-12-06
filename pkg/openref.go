package dircachefilehash

import (
	"context"
	"fmt"
	"path/filepath"
)

// IndexRef.Type vocabulary recognised by OpenRef.
//
// File-backed (set by ResolveIndexSelectors from on-disk paths):
//   - "main"       — the canonical main.idx
//   - "cache"      — the cache.idx (sparse delta over main)
//   - "scan"       — a scan-<id>.idx file (transient)
//   - "file"       — an arbitrary .idx path
//
// Virtual (no Path; materialised on Open):
//   - "cache+main" — cache deltas applied over main; cache wins
//   - "fs-scan"    — live filesystem state (refreshing cache.idx as a
//     side-effect; the result is exposed as cache+main)
//   - "snapshot"   — a snapshot's main.idx, identified by SnapshotID
const (
	RefTypeMain      = "main"
	RefTypeCache     = "cache"
	RefTypeScan      = "scan"
	RefTypeFile      = "file"
	RefTypeCacheMain = "cache+main"
	RefTypeFsScan    = "fs-scan"
	RefTypeSnapshot  = "snapshot"
)

// CanonicalName folds selector aliases to their canonical spelling for
// display: "filesystem" becomes "fs-scan". Everything else — file paths,
// snapshot tags — passes through verbatim; paths are never cleaned and
// tags never resolved. Labels built from it still need SanitiseLabel.
func CanonicalName(sel string) string {
	if sel == "filesystem" {
		return RefTypeFsScan
	}
	return sel
}

// OpenRef dispatches on ref.Type and returns a path-sorted iterator backed
// by the resolved data, plus a closer. Every arm is memo-backed, so the
// closer is a no-op; it is retained for signature compatibility.
//
// Lifetime invariant: nothing derived from an OpenRef iterator (entry
// paths are zero-copy strings into the mapping) may outlive the owning
// MetaStore's Close, except values the engine has explicitly cloned
// (Diff's return). Never call skiplistWrapper.DecRef on a memoised
// skiplist: it unmaps underneath the memo.
//
// The returned iterator is safe to drive directly with hwangLin.
//
// fs-scan is a side-effecting case: opening it triggers a Status-style
// pipeline run that refreshes cache.idx, after which the iterator exposes
// cache+main. The user-visible cache write semantics are preserved by
// design — every fs-scan banks its hashing work, regardless of which Diff
// caller asked for it.
func OpenRef(ctx context.Context, ms *MetaStore, sr *ScanRun, ref IndexRef) (BinaryEntryIterator, func() error, error) {
	// main, cache+main and fs-scan stream the mapping instead of building
	// a skiplist from it.
	switch ref.Type {
	case RefTypeMain:
		it, err := ms.mainIterator(ctx, "main")
		if err != nil {
			return nil, nil, fmt.Errorf("OpenRef main: %w", err)
		}
		return it, noopCloser, nil
	case RefTypeCacheMain:
		it, err := ms.mainCacheIterator(ctx, "cache+main")
		if err != nil {
			return nil, nil, fmt.Errorf("OpenRef cache+main: %w", err)
		}
		return it, noopCloser, nil
	case RefTypeFsScan:
		// The cache write is a structural property of opening fs-scan:
		// every scan banks its hashing work into cache.idx.
		if err := ms.refreshFsScanCache(ctx, sr); err != nil {
			return nil, nil, fmt.Errorf("OpenRef fs-scan: %w", err)
		}
		it, err := ms.mainCacheIterator(ctx, "fs-scan")
		if err != nil {
			return nil, nil, fmt.Errorf("OpenRef fs-scan: %w", err)
		}
		return it, noopCloser, nil
	}

	sl, name, err := openRefSkiplist(ms, ref)
	if err != nil {
		return nil, nil, err
	}
	return NewBinaryEntrySkiplistIterator(ctx, sl, name), noopCloser, nil
}

// openRefSkiplist is OpenRef's core: it resolves ref to a memo-backed
// skiplist and the iterator name. It returns no closer — the memo owns
// every mapping until Close, and a DecRef here would unmap underneath it.
// The OpenRef lifetime invariant applies to everything it returns.
func openRefSkiplist(ms *MetaStore, ref IndexRef) (*skiplistWrapper, string, error) {
	switch ref.Type {
	case RefTypeMain:
		sl, err := ms.LoadMainIndex()
		if err != nil {
			return nil, "", fmt.Errorf("OpenRef main: %w", err)
		}
		return sl, "main", nil

	case RefTypeCache:
		sl, err := ms.loadCacheIndex()
		if err != nil {
			return nil, "", fmt.Errorf("OpenRef cache: %w", err)
		}
		return sl, "cache", nil

	case RefTypeCacheMain:
		sl, err := ms.LoadMergedMainCacheIndex()
		if err != nil {
			return nil, "", fmt.Errorf("OpenRef cache+main: %w", err)
		}
		return sl, "cache+main", nil

	case RefTypeFile, RefTypeScan:
		return openFileRef(ms, ref)

	case RefTypeSnapshot:
		return openSnapshotRef(ms, ref)

	default:
		return nil, "", fmt.Errorf("OpenRef: unknown ref type %q", ref.Type)
	}
}

// openFileRef opens an arbitrary .idx file (or a scan-<id>.idx) through
// the read-only mmap memo, which owns the mapping until Close. ref.Path is
// the memo key verbatim — it is never normalised.
func openFileRef(ms *MetaStore, ref IndexRef) (*skiplistWrapper, string, error) {
	idx, err := ms.loadIndexShared(ref.Path)
	if err != nil {
		return nil, "", fmt.Errorf("OpenRef %s %s: %w", ref.Type, ref.Path, err)
	}
	name := ref.Type
	if ref.ScanID != "" {
		name = "scan-" + ref.ScanID
	}
	return buildSkiplistFromRefs(idx.Refs, ContextForIndexBasename(filepath.Base(ref.Path))), name, nil
}

// openSnapshotRef resolves a snapshot's main.idx through the memo, so
// repeated `dcfh snapshot status` calls against one snapshot share a
// single mapping. SnapshotID may be an exact ID or a tag; tag lookups
// return the most recent matching snapshot.
func openSnapshotRef(ms *MetaStore, ref IndexRef) (*skiplistWrapper, string, error) {
	if ref.SnapshotID == "" {
		return nil, "", fmt.Errorf("OpenRef snapshot: SnapshotID is required")
	}
	id, err := ResolveSnapshotID(ms.MetaDir, ref.SnapshotID)
	if err != nil {
		return nil, "", fmt.Errorf("OpenRef snapshot %q: %w", ref.SnapshotID, err)
	}
	path := filepath.Join(ms.MetaDir, "snapshots", id, "main.idx")
	idx, err := ms.loadIndexShared(path)
	if err != nil {
		return nil, "", fmt.Errorf("OpenRef snapshot %s: %w", id, err)
	}
	return buildSkiplistFromRefs(idx.Refs, MainContext), "snapshot-" + id, nil
}

func buildSkiplistFromRefs(refs []binaryEntryRef, ctx string) *skiplistWrapper {
	sl := NewSkiplistWrapper(16, ctx)
	for _, ref := range refs {
		sl.Insert(ref, ctx)
	}
	return sl
}

func noopCloser() error { return nil }
