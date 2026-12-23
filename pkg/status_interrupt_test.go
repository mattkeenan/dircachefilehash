//go:build linux

package dircachefilehash

import (
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"sync"
	"testing"
)

// statusOf runs status and returns its result and the cache.idx it wrote.
func statusOf(t *testing.T, root string) (res *StatusResult, cache string) {
	t.Helper()
	withMS(t, root, func(ms *MetaStore) {
		var err error
		if res, err = Diff(t.Context(), ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil); err != nil {
			t.Fatalf("status: %v", err)
		}
		cache = string(entryRegion(t, ms.CacheFile))
	})
	return res, cache
}

// TC-10, TC-11: an interrupted status keeps the hashes it had written, all of
// them sound, and the next status uses them.
func TestInterruptedStatusKeepsHashes(t *testing.T) {
	files := fileNames(200)
	root := seedLimitRepo(t, nil, files)
	meta := NewMetaStore(root, root).MetaDir
	snap := snapMeta(t, meta)
	wantRes, wantCache := statusOf(t, root)

	restoreMeta(t, meta, snap)
	const heldAt = 150 // past the writer's first batches
	_, release := holdHash(t, files[heldAt])
	var kept []string
	withMS(t, root, func(ms *MetaStore) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		sr := ms.scanRun()
		sr.HashWorkers = 2
		done := make(chan error, 1)
		go func() { done <- ms.refreshFsScanCache(ctx, sr) }()
		eventually(t, "a batch to be written", func() bool {
			temps := cacheTempFiles(t, ms)
			if len(temps) == 0 {
				return false
			}
			st, err := os.Stat(temps[0])
			return err == nil && st.Size() > HeaderSize
		})
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("error %v, want context.Canceled", err)
		}
		release()

		temps := cacheTempFiles(t, ms)
		if len(temps) != 1 {
			t.Fatalf("partial files %v, want one", temps)
		}
		idx, err := ms.loadIndexShared(temps[0])
		if err != nil {
			t.Fatalf("the partial file does not load: %v", err)
		}
		if len(idx.Refs) == 0 || len(idx.Refs) > heldAt {
			t.Fatalf("the partial file holds %d entries", len(idx.Refs))
		}
		kept = files[:len(idx.Refs)]
		checkIndex(t, root, temps[0], kept)
	})

	var mu sync.Mutex
	var rehashed []string
	withHashPreReadHook(t, func(rel string) {
		mu.Lock()
		defer mu.Unlock()
		if slices.Contains(kept, rel) {
			rehashed = append(rehashed, rel)
		}
	})
	gotRes, gotCache := statusOf(t, root)
	if len(rehashed) > 0 {
		t.Errorf("hashed again: %v", rehashed)
	}
	if !reflect.DeepEqual(gotRes, wantRes) {
		t.Errorf("status %+v, without the interrupt %+v", gotRes, wantRes)
	}
	if gotCache != wantCache {
		t.Error("cache.idx differs from a run without the interrupt")
	}
}

// TC-13: an update with paths that is interrupted while it refreshes the
// cache has replaced main.idx, and the next status puts the rest right.
func TestPathUpdateInterruptedInRefresh(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "d/a.txt", "alpha")
	writeFile(t, root, "out.txt", "outside")
	mustUpdate(t, root)
	writeFile(t, root, "d/b.txt", "bravo")
	meta := NewMetaStore(root, root).MetaDir
	snap := snapMeta(t, meta)

	update := func(ctx context.Context) (err error) {
		withMS(t, root, func(ms *MetaStore) {
			_, err = runUpdateCollecting(ctx, ms, ms.scanRun(), nil, nil, "d")
		})
		return err
	}
	if err := update(t.Context()); err != nil {
		t.Fatal(err)
	}
	wantRes, wantCache := statusOf(t, root)

	restoreMeta(t, meta, snap)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// The first pass leaves out.txt alone, so its hash marks the second.
	withHashPreReadHook(t, func(rel string) {
		if rel == "out.txt" {
			cancel()
		}
	})
	if err := update(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want context.Canceled", err)
	}
	withMS(t, root, func(ms *MetaStore) {
		checkIndex(t, root, ms.IndexFile, []string{"d/a.txt", "d/b.txt"})
	})
	gotRes, gotCache := statusOf(t, root)
	if !reflect.DeepEqual(gotRes, wantRes) {
		t.Errorf("status %+v, without the interrupt %+v", gotRes, wantRes)
	}
	if gotCache != wantCache {
		t.Error("cache.idx differs from a run without the interrupt")
	}
}

// TC-21: when the walk fails, status fails too, and what it keeps does not
// call the files that the walk never reached deleted.
func TestStatusFailedWalk(t *testing.T) {
	ms := seedMainRepo(t)
	defer func() { _ = ms.Close() }()
	sr := ms.scanRun()
	sr.Walker = failingWalker{[]string{"a.txt"}}
	if err := ms.refreshFsScanCache(t.Context(), sr); !errors.Is(err, errInjected) {
		t.Errorf("error %v, want the walker's", err)
	}
	if _, err := os.Stat(ms.CacheFile); !os.IsNotExist(err) {
		t.Error("cache.idx was written")
	}
	for _, path := range cacheTempFiles(t, ms) {
		idx, err := ms.loadIndexShared(path)
		if err != nil {
			continue // a file that does not load marks nothing
		}
		for _, ref := range idx.Refs {
			if e := ref.GetBinaryEntry(); e.IsDeleted() {
				t.Errorf("%s exists, but is marked as deleted", e.RelativePath())
			}
		}
	}
}
