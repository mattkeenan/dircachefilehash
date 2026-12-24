package dircachefilehash

import (
	"context"
	"fmt"
	"os"
)

// Diff compares two index references and returns a StatusResult describing
// the differences. Either side may be a virtual ref (cache+main, fs-scan,
// snapshot) or a concrete file/skiplist ref.
//
// Result semantics, in terms of right vs left:
//   - Modified — paths present in both, with differing content hashes
//   - Added    — paths present only on the right
//   - Deleted  — paths present only on the left
//
// OpenRef materialises both sides into hashed iterators (fs-scan opens
// itself by side-effecting a cache refresh, so callers don't have to
// think about cache lifecycle) and hwangLin drives a
// diffComparisonSink to accumulate the result. A non-nil filter narrows
// the result without affecting cache writes — entries filtered out are
// excluded from Modified/Added/Deleted slices and from byte counts.
func Diff(ctx context.Context, ms *MetaStore, sr *ScanRun, leftRef, rightRef IndexRef, filter FilterExpr) (*StatusResult, error) {
	// Each fs-scan open is a full walk plus a cache.idx rename; two in one
	// diff would compare the filesystem against itself, twice the cost.
	if leftRef.Type == RefTypeFsScan && rightRef.Type == RefTypeFsScan {
		return nil, fmt.Errorf("diff: fs-scan on both sides is not supported")
	}

	sides := [2]IndexRef{leftRef, rightRef}
	names := [2]string{"left", "right"}
	order := [2]int{0, 1}
	if rightOpensFirst(ms, leftRef, rightRef) {
		order = [2]int{1, 0}
	}
	var iters [2]BinaryEntryIterator
	for _, i := range order {
		iter, closer, err := OpenRef(ctx, ms, sr, sides[i])
		if err != nil {
			// hwangLin never runs, so release the side already opened.
			for _, it := range iters {
				if it != nil {
					_ = it.Close()
				}
			}
			return nil, fmt.Errorf("diff: open %s %s: %w", names[i], sides[i].Type, err)
		}
		// Every OpenRef arm returns noopCloser (the memo owns the mapping);
		// pages are released because hwangLin closes both iterators.
		defer func() { _ = closer() }()
		iters[i] = iter
	}
	leftIter, rightIter := iters[0], iters[1]

	sink := newDiffComparisonSink(filter)
	// The fs-scan side is the cache laid over main.idx. Against main.idx that
	// says enough; against anything else, unread places would be compared by
	// entries that nobody has looked at.
	if (leftRef.Type == RefTypeFsScan || rightRef.Type == RefTypeFsScan) &&
		leftRef.Type != RefTypeMain && rightRef.Type != RefTypeMain {
		sink.unread = &sr.unread
	}
	adapter := newSinkCallbackAdapter(sink)
	if err := hwangLin(leftIter, rightIter, adapter, ctx); err != nil {
		return nil, fmt.Errorf("diff: %w", err)
	}
	return sink.result, nil
}

// rightOpensFirst reports whether Diff should open the right ref before an
// fs-scan left. Opens are eager and fs-scan rewrites cache.idx, so:
//   - a cache-derived right (cache, cache+main, or a file that IS the repo's
//     cache.idx) must open after the scan, to observe the refreshed cache;
//   - any other right opens first, so a bad right ref (snapshot:bogus)
//     fails before the scan writes cache.idx.
//
// Cache identity is by dev/ino (os.SameFile), not by path spelling. The
// stat runs once, before either open (the refresh renames cache.idx to a
// new inode), and only for a RefTypeFile right. If either stat fails the
// given order is kept: on a fresh repo cache.idx does not exist until the
// scan creates it.
func rightOpensFirst(ms *MetaStore, left, right IndexRef) bool {
	if left.Type != RefTypeFsScan {
		return false
	}
	switch right.Type {
	case RefTypeCache, RefTypeCacheMain:
		return false
	case RefTypeFile:
		rightInfo, err := os.Stat(right.Path)
		if err != nil {
			return false
		}
		cacheInfo, err := os.Stat(ms.CacheFile)
		if err != nil {
			return false
		}
		return !os.SameFile(rightInfo, cacheInfo)
	}
	return true
}
