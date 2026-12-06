package dircachefilehash

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUpdateTotalsMatchStats pins that the write-stage totals update
// reports equal what Stats() reads back from the written main.idx, and
// the fixture's own count and size, for each run shape.
func TestUpdateTotalsMatchStats(t *testing.T) {
	ctx := context.Background()
	noFlags := map[string]string{}
	seed := func(t *testing.T, ms *MetaStore) {
		t.Helper()
		writeFile(t, ms.RootDir, "a.txt", "aa")
		writeFile(t, ms.RootDir, "sub/b.txt", "bbbb")
		writeFile(t, ms.RootDir, "sub/c.txt", "cccccc")
		if err := runUpdate(ctx, ms, ms.scanRun(), noFlags); err != nil {
			t.Fatalf("seed update: %v", err)
		}
	}
	remove := func(t *testing.T, ms *MetaStore, rel string) {
		t.Helper()
		if err := os.Remove(filepath.Join(ms.RootDir, rel)); err != nil {
			t.Fatalf("remove %s: %v", rel, err)
		}
	}

	cases := []struct {
		name  string
		setup func(t *testing.T, ms *MetaStore)
		paths []string
		want  RepoStats
	}{
		{"empty", func(*testing.T, *MetaStore) {}, nil, RepoStats{}},
		{"fresh", func(t *testing.T, ms *MetaStore) {
			writeFile(t, ms.RootDir, "a.txt", "aa")
			writeFile(t, ms.RootDir, "sub/b.txt", "bbbb")
			writeFile(t, ms.RootDir, "sub/c.txt", "cccccc")
		}, nil, RepoStats{3, 12}},
		{"incremental", func(t *testing.T, ms *MetaStore) {
			seed(t, ms)
			writeFile(t, ms.RootDir, "a.txt", "aaaaa")
			writeFile(t, ms.RootDir, "d.txt", "ddddddd")
		}, nil, RepoStats{4, 22}},
		{"deletion", func(t *testing.T, ms *MetaStore) {
			seed(t, ms)
			remove(t, ms, "sub/c.txt")
		}, nil, RepoStats{2, 6}},
		{"cache-tombstone", func(t *testing.T, ms *MetaStore) {
			seed(t, ms)
			remove(t, ms, "sub/c.txt")
			if err := ms.refreshFsScanCache(ctx, ms.scanRun()); err != nil {
				t.Fatalf("refresh cache: %v", err)
			}
		}, nil, RepoStats{2, 6}},
		// Baseline (be0aaecb) keeps only the in-scope entries in main.idx
		// after a path-scoped update, so a.txt is not counted.
		{"path-scoped", func(t *testing.T, ms *MetaStore) {
			seed(t, ms)
			writeFile(t, ms.RootDir, "sub/b.txt", "bbbbbbbbbb")
		}, []string{"sub"}, RepoStats{2, 16}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ms := NewMetaStore(dir, dir)
			defer func() { _ = ms.Close() }()
			tc.setup(t, ms)

			got, err := runUpdateCollecting(ctx, ms, ms.scanRun(), noFlags, nil, tc.paths...)
			if err != nil {
				t.Fatalf("update: %v", err)
			}
			count, size, err := ms.Stats()
			if err != nil {
				t.Fatalf("stats: %v", err)
			}
			if stats := (RepoStats{count, size}); got != stats {
				t.Errorf("totals %+v != Stats() %+v", got, stats)
			}
			if got != tc.want {
				t.Errorf("totals %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestApplyRenameFaultWarns: a failed final rename keeps the new index
// for recovery and reports success with one warning (Task 23 FR3).
func TestApplyRenameFaultWarns(t *testing.T) {
	cases := []struct {
		name  string
		paths []string
		want  RepoStats
	}{
		// a.txt (6) + rewritten sub/b.txt (7) + new c.txt (8).
		{"full", nil, RepoStats{3, 21}},
		// Path-scoped keeps only in-scope entries: sub/b.txt as rewritten.
		{"path-scoped", []string{"sub"}, RepoStats{1, 7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ms := seedCacheRepo(t)
			writeFile(t, ms.RootDir, "c.txt", "charlie\n")
			writeFile(t, ms.RootDir, "sub/b.txt", "bravo2\n")
			priorMain := readBytes(t, ms.IndexFile)
			priorCache := readBytes(t, ms.CacheFile)

			withRenameFault(t, errInjected)
			res, err := newLocalRepo(ms).Apply(context.Background(), ApplyRequest{Paths: tc.paths})
			if err != nil {
				t.Fatalf("rename fault must be a warning, got error: %v", err)
			}
			temps := mainTempFiles(t, ms)
			if len(res.Warnings) != 1 || len(temps) != 1 {
				t.Fatalf("want 1 warning and 1 retained temp, got %q and %v", res.Warnings, temps)
			}
			w := res.Warnings[0]
			if !strings.Contains(w, temps[0]) {
				t.Errorf("warning %q does not name the retained temp %s", w, temps[0])
			}
			for _, prefix := range []string{"pipeline scan failed", "update interrupted"} {
				if strings.Contains(w, prefix) {
					t.Errorf("warning %q carries the error-wrap prefix %q", w, prefix)
				}
			}
			if string(readBytes(t, ms.IndexFile)) != string(priorMain) {
				t.Error("main.idx changed")
			}
			if string(readBytes(t, ms.CacheFile)) != string(priorCache) {
				t.Error("cache.idx changed or removed")
			}
			if got := (RepoStats{res.FileCount, res.TotalSize}); got != tc.want {
				t.Errorf("totals %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestApplyVanishedTempFails: a temp index that disappears between write
// and rename leaves nothing to retain, so the update must fail rather
// than report success and drop cache.idx.
func TestApplyVanishedTempFails(t *testing.T) {
	ms := seedCacheRepo(t)
	priorMain := readBytes(t, ms.IndexFile)
	priorCache := readBytes(t, ms.CacheFile)
	writeFile(t, ms.RootDir, "c.txt", "charlie\n")

	swapFn(t, &fsSync, func(f *os.File) error {
		_ = os.Remove(f.Name())
		return f.Sync()
	})
	_, err := newLocalRepo(ms).Apply(context.Background(), ApplyRequest{})
	if err == nil {
		t.Fatal("vanished temp must fail the update")
	}
	if _, ok := errors.AsType[*indexRetainedError](err); ok {
		t.Errorf("vanished temp must be a hard error, not a retained index: %v", err)
	}

	if string(readBytes(t, ms.IndexFile)) != string(priorMain) {
		t.Error("main.idx changed")
	}
	if string(readBytes(t, ms.CacheFile)) != string(priorCache) {
		t.Error("cache.idx changed or removed")
	}
}
