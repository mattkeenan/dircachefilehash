//go:build linux

package dircachefilehash

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

// --- fixtures ---------------------------------------------------------------

type metaSnap map[string][]byte

// snapMeta captures every file under the meta dir.
func snapMeta(t *testing.T, dir string) metaSnap {
	t.Helper()
	s := metaSnap{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		s[rel] = readBytes(t, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// restoreMeta puts the meta dir back exactly as captured.
func restoreMeta(t *testing.T, dir string, s metaSnap) {
	t.Helper()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	for rel, b := range s {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// entryRegion is an index file's bytes after the header (the header holds
// a timestamp and the checksum over it).
func entryRegion(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: test temp file
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return b[HeaderSize:]
}

// rewriteIndex rewrites path with its entries passed through fn.
func rewriteIndex(t *testing.T, root, path string, fn func([][]byte) [][]byte) {
	t.Helper()
	ms := NewMetaStore(root, root)
	defer func() { _ = ms.Close() }()
	idx, err := ms.loadIndexShared(path)
	if err != nil {
		t.Fatalf("load %s: %v", path, err)
	}
	entries := make([][]byte, 0, len(idx.Refs))
	for _, r := range idx.Refs {
		b, err := NewEntrySerialiser().Serialise(NewBESkiplistEntry(r, nil))
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, b)
	}
	tmp := path + ".rewrite"
	writeIdx(t, ms, tmp, fn(entries))
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

func withMS(t *testing.T, root string, fn func(ms *MetaStore)) {
	t.Helper()
	ms := NewMetaStore(root, root)
	defer func() { _ = ms.Close() }()
	fn(ms)
}

func seedFiles(t *testing.T, root string, n int) {
	t.Helper()
	for i := range n {
		writeFile(t, root, fmt.Sprintf("d%02d/f%03d.txt", i%7, i), strings.Repeat("x", i+1))
	}
}

func mustUpdate(t *testing.T, root string) {
	t.Helper()
	withMS(t, root, func(ms *MetaStore) {
		if err := runUpdate(context.Background(), ms, ms.scanRun(), map[string]string{}); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
}

func mustRefresh(t *testing.T, root string) {
	t.Helper()
	withMS(t, root, func(ms *MetaStore) {
		if err := ms.refreshFsScanCache(context.Background(), ms.scanRun()); err != nil {
			t.Fatalf("refresh: %v", err)
		}
	})
}

// scenarios are the TC-9/TC-10 repository states.
var scenarios = []struct {
	name  string
	setup func(t *testing.T, root string)
}{
	{"fresh", func(t *testing.T, root string) { seedFiles(t, root, 40) }},
	{"incremental", func(t *testing.T, root string) {
		seedFiles(t, root, 40)
		mustUpdate(t, root)
		writeFile(t, root, "d01/new.txt", "new")
		writeFile(t, root, "d02/f002.txt", "modified")
		_ = os.Remove(filepath.Join(root, "d03/f003.txt"))
	}},
	{"cache tombstone", func(t *testing.T, root string) {
		seedFiles(t, root, 40)
		mustUpdate(t, root)
		_ = os.Remove(filepath.Join(root, "d04/f004.txt"))
		mustRefresh(t, root)
		writeFile(t, root, "d05/f005.txt", "changed after refresh")
	}},
	{"two timestamped caches", func(t *testing.T, root string) {
		seedFiles(t, root, 40)
		mustUpdate(t, root)
		var older, newer []byte
		writeFile(t, root, "d06/f006.txt", "first change")
		mustRefresh(t, root)
		withMS(t, root, func(ms *MetaStore) { older = readBytes(t, ms.CacheFile) })
		writeFile(t, root, "d06/f006.txt", "second, longer change")
		mustRefresh(t, root)
		withMS(t, root, func(ms *MetaStore) {
			newer = readBytes(t, ms.CacheFile)
			_ = os.Remove(ms.CacheFile)
			for i, b := range [][]byte{older, newer} {
				name := filepath.Join(ms.MetaDir, fmt.Sprintf("cache-20200101T00000%dZ.idx", i))
				if err := os.WriteFile(name, b, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		})
		writeFile(t, root, "d00/f007.txt", "third")
	}},
	// A leftover cache-<ts>.idx named in the current second: the run's own
	// temp gets the same name while the leftover is loaded and mapped.
	{"timestamped cache, same second", func(t *testing.T, root string) {
		seedFiles(t, root, 40)
		mustUpdate(t, root)
		writeFile(t, root, "d06/f006.txt", "change")
		mustRefresh(t, root)
		withMS(t, root, func(ms *MetaStore) {
			if err := os.Rename(ms.CacheFile, ms.GenerateTimestampedFileName("cache")); err != nil {
				t.Fatal(err)
			}
		})
		writeFile(t, root, "d00/f007.txt", "later")
	}},
	{"out-of-order main", func(t *testing.T, root string) {
		seedFiles(t, root, 40)
		mustUpdate(t, root)
		withMS(t, root, func(ms *MetaStore) {
			rewriteIndex(t, root, ms.IndexFile, func(e [][]byte) [][]byte { slices.Reverse(e); return e })
		})
		writeFile(t, root, "d01/f008.txt", "changed")
	}},
	{"duplicate-path main", func(t *testing.T, root string) {
		seedFiles(t, root, 40)
		mustUpdate(t, root)
		withMS(t, root, func(ms *MetaStore) {
			rewriteIndex(t, root, ms.IndexFile, func(e [][]byte) [][]byte {
				// A stale duplicate of an existing path; the skiplist keeps
				// the last one.
				return append(e, synthEntry(t, "d02/f009.txt", 3, false))
			})
		})
	}},
}

// --- references (the pre-34.3 skiplist composition) -------------------------

func referenceUpdate(ctx context.Context, ms *MetaStore, paths []string, c *changeCollector) (RepoStats, error) {
	sl, err := ms.LoadMainIndex()
	if err != nil {
		if len(paths) > 0 {
			return RepoStats{}, err
		}
		sl = NewSkiplistWrapper(16, "empty")
	}
	if cache, err := ms.loadCacheIndex(); err == nil && !cache.IsEmpty() {
		if err := sl.Merge(cache, MergeTheirs); err != nil {
			return RepoStats{}, err
		}
	}
	return ms.performPipelineScan(ctx, ms.scanRun(), paths, NewBinaryEntrySkiplistIterator(ctx, sl, "existing"), c)
}

func referenceRefresh(ctx context.Context, ms *MetaStore) error {
	main, err := ms.LoadMainIndex()
	if err != nil {
		return err
	}
	pre, err := ms.loadCacheIndex()
	if err != nil {
		return err
	}
	tmp := ms.GenerateTimestampedFileName("cache")
	sr := ms.scanRun()
	err = RunStatusPipeline(ctx, ms, sr, pre, NewBinaryEntrySkiplistIterator(ctx, main, "existing"),
		NewFilesystemScanIterator(ctx, sr, []string{}, "scan"), tmp)
	finaliseStatusCache(ms, tmp, err == nil)
	return err
}

// referenceDiff diffs skiplist-built iterators, as OpenRef did before 34.3.
func referenceDiff(t *testing.T, ctx context.Context, left, right *skiplistWrapper) *StatusResult {
	t.Helper()
	sink := newDiffComparisonSink(nil)
	if err := hwangLin(NewBinaryEntrySkiplistIterator(ctx, left, "l"), NewBinaryEntrySkiplistIterator(ctx, right, "r"),
		newSinkCallbackAdapter(sink), ctx); err != nil {
		t.Fatal(err)
	}
	return sink.result
}

func cloneCollector(c *changeCollector) *changeCollector {
	cl := func(in []string) []string {
		out := make([]string, len(in))
		for i, p := range in {
			out[i] = strings.Clone(p)
		}
		return out
	}
	d := map[string]int64{}
	for k, v := range c.deletedSizes {
		d[strings.Clone(k)] = v
	}
	return &changeCollector{added: cl(c.added), modified: cl(c.modified), deleted: cl(c.deleted), deletedSizes: d}
}

func newCollector() *changeCollector { return &changeCollector{deletedSizes: map[string]int64{}} }

// --- TC-9 / TC-10 -----------------------------------------------------------

func TestStreamingUpdateMatchesSkiplist(t *testing.T) {
	ctx := context.Background()
	for _, sc := range scenarios {
		for _, paths := range [][]string{nil, {"d01", "d02"}} {
			t.Run(fmt.Sprintf("%s/paths=%v", sc.name, paths), func(t *testing.T) {
				root := t.TempDir()
				sc.setup(t, root)
				meta := NewMetaStore(root, root).MetaDir
				snap := snapMeta(t, meta)

				type out struct {
					stats RepoStats
					err   error
					coll  *changeCollector
					main  []byte
				}
				run := func(fn func(ms *MetaStore, c *changeCollector) (RepoStats, error)) out {
					restoreMeta(t, meta, snap)
					var o out
					withMS(t, root, func(ms *MetaStore) {
						o.coll = newCollector()
						o.stats, o.err = fn(ms, o.coll)
						o.main = entryRegion(t, ms.IndexFile)
						o.coll = cloneCollector(o.coll) // paths alias the mapping
					})
					return o
				}
				got := run(func(ms *MetaStore, c *changeCollector) (RepoStats, error) {
					// Update pass only: the reference has no refresh pass.
					left, err := ms.mainIterator(ctx, "existing")
					if err != nil {
						if len(paths) > 0 {
							return RepoStats{}, err
						}
						left = NewBinaryEntrySkiplistIterator(ctx, nil, "empty")
					}
					left, _ = ms.overlayCache(ctx, left, "existing")
					return ms.performPipelineScan(ctx, ms.scanRun(), paths, left, c)
				})
				want := run(func(ms *MetaStore, c *changeCollector) (RepoStats, error) {
					return referenceUpdate(ctx, ms, paths, c)
				})
				if (got.err == nil) != (want.err == nil) {
					t.Fatalf("err %v, reference %v", got.err, want.err)
				}
				if got.stats != want.stats {
					t.Errorf("stats %+v, reference %+v", got.stats, want.stats)
				}
				if !reflect.DeepEqual(got.coll, want.coll) {
					t.Errorf("change-set %+v, reference %+v", got.coll, want.coll)
				}
				if string(got.main) != string(want.main) {
					t.Error("main.idx entry region differs from reference")
				}

				// The full verb (with the path-scoped refresh pass) must succeed.
				restoreMeta(t, meta, snap)
				withMS(t, root, func(ms *MetaStore) {
					if _, err := runUpdateCollecting(ctx, ms, ms.scanRun(), map[string]string{}, nil, paths...); err != nil {
						t.Errorf("runUpdateCollecting: %v", err)
					}
				})
			})
		}
	}
}

func TestStreamingStatusMatchesSkiplist(t *testing.T) {
	ctx := context.Background()
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			root := t.TempDir()
			sc.setup(t, root)
			meta := NewMetaStore(root, root).MetaDir
			snap := snapMeta(t, meta)

			// Streaming: status, then cache+main, with cache.idx captured.
			var gotStatus, gotCM *StatusResult
			var gotCache []byte
			withMS(t, root, func(ms *MetaStore) {
				var err error
				if gotStatus, err = Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil); err != nil {
					t.Fatalf("status: %v", err)
				}
				if gotCM, err = Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeCacheMain}, nil); err != nil {
					t.Fatalf("diff cache+main: %v", err)
				}
				gotCache = entryRegion(t, ms.CacheFile)
			})

			// Reference: skiplist refresh, then a skiplist diff.
			restoreMeta(t, meta, snap)
			var want *StatusResult
			var wantCache []byte
			withMS(t, root, func(ms *MetaStore) {
				if err := referenceRefresh(ctx, ms); err != nil {
					t.Fatalf("reference refresh: %v", err)
				}
				main, err := ms.LoadMainIndex()
				if err != nil {
					t.Fatal(err)
				}
				merged, err := ms.LoadMergedMainCacheIndex()
				if err != nil {
					t.Fatal(err)
				}
				want = referenceDiff(t, ctx, main, merged)
				wantCache = entryRegion(t, ms.CacheFile)
			})

			if !reflect.DeepEqual(gotStatus, want) {
				t.Errorf("status %+v\nreference %+v", gotStatus, want)
			}
			if !reflect.DeepEqual(gotCM, want) {
				t.Errorf("diff main..cache+main %+v\nreference %+v", gotCM, want)
			}
			if string(gotCache) != string(wantCache) {
				t.Error("cache.idx entry region differs from reference")
			}
		})
	}
}

// Length (status framing) must count as the skiplist does without building
// one for a sorted index.
func TestLengthMatchesSkiplist(t *testing.T) {
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			root := t.TempDir()
			sc.setup(t, root)
			mustUpdate(t, root)
			if sc.name == "duplicate-path main" || sc.name == "out-of-order main" {
				// Re-create the unsorted main the update just replaced.
				sc.setup(t, root)
			}
			withMS(t, root, func(ms *MetaStore) {
				sl, err := ms.LoadMainIndex()
				if err != nil {
					t.Fatal(err)
				}
				if got, want := ms.Length(), sl.Length(); got != want {
					t.Errorf("Length() = %d, skiplist %d", got, want)
				}
			})
		})
	}
}

func TestFsScanIteratorName(t *testing.T) {
	root := t.TempDir()
	seedFiles(t, root, 3)
	withMS(t, root, func(ms *MetaStore) {
		it, _, err := OpenRef(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeFsScan})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = it.Close() }()
		if it.Name() != "fs-scan" {
			t.Errorf("Name() = %q", it.Name())
		}
	})
}

// --- TC-11 to TC-13: corruption ----------------------------------------------

var corruptions = []struct {
	name string
	fn   func([]byte) []byte
}{
	{"checksum", func(b []byte) []byte { b[len(b)-3] ^= 0xff; return b }},
	{"truncated", func(b []byte) []byte { return b[:len(b)-5] }},
	{"broken chain (unclean)", func(b []byte) []byte {
		b = clearClean(b)
		(*binaryEntry)(ptrAt(b, HeaderSize)).Size = 0
		return b
	}},
	{"trailing size (unclean)", func(b []byte) []byte { return append(clearClean(b), make([]byte, 8)...) }},
}

func ptrAt(b []byte, off int) unsafe.Pointer { return unsafe.Pointer(&b[off]) }

func noTemps(t *testing.T, ms *MetaStore) {
	t.Helper()
	if m := mainTempFiles(t, ms); len(m) > 0 {
		t.Errorf("main temps left: %v", m)
	}
	if c := cacheTempFiles(t, ms); len(c) > 0 {
		t.Errorf("cache temps left: %v", c)
	}
}

// TC-11
func TestCorruptMainIndex(t *testing.T) {
	ctx := context.Background()
	for _, c := range corruptions {
		t.Run(c.name, func(t *testing.T) {
			ms := seedMainRepo(t)
			root := ms.RootDir
			_ = ms.Close()
			writeFile(t, root, "c.txt", "charlie\n")
			mustRefresh(t, root) // cache.idx now holds c.txt
			withMS(t, root, func(ms *MetaStore) { corruptAt(t, ms.IndexFile, c.fn) })
			meta := NewMetaStore(root, root).MetaDir
			snap := snapMeta(t, meta)

			withMS(t, root, func(ms *MetaStore) {
				before := readBytes(t, ms.IndexFile)
				if _, err := runUpdateCollecting(ctx, ms, ms.scanRun(), nil, nil, "sub"); err == nil {
					t.Error("path-scoped update succeeded on a corrupt main.idx")
				}
				if string(readBytes(t, ms.IndexFile)) != string(before) {
					t.Error("path-scoped update changed main.idx")
				}
				noTemps(t, ms)
			})

			restoreMeta(t, meta, snap)
			withMS(t, root, func(ms *MetaStore) {
				cacheBefore := readBytes(t, ms.CacheFile)
				if _, err := Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil); err == nil {
					t.Error("status succeeded on a corrupt main.idx")
				}
				if string(readBytes(t, ms.CacheFile)) != string(cacheBefore) {
					t.Error("status changed cache.idx")
				}
				noTemps(t, ms)
			})

			restoreMeta(t, meta, snap)
			withMS(t, root, func(ms *MetaStore) {
				coll := newCollector()
				stats, err := runUpdateCollecting(ctx, ms, ms.scanRun(), nil, coll)
				if err != nil {
					t.Fatalf("full update must fall back to empty main + cache: %v", err)
				}
				// Everything is new against an empty base, except c.txt,
				// which the cache supplies.
				if want := (RepoStats{3, 20}); stats != want {
					t.Errorf("stats %+v, want %+v", stats, want)
				}
				if !slices.Equal(cloneCollector(coll).added, []string{"a.txt", "sub/b.txt"}) {
					t.Errorf("added %v", coll.added)
				}
				noTemps(t, ms)
			})
		})
	}
}

// TC-12
func TestCorruptCacheIndex(t *testing.T) {
	ctx := context.Background()
	for _, c := range corruptions {
		t.Run(c.name, func(t *testing.T) {
			ms := seedCacheRepo(t)
			root := ms.RootDir
			_ = ms.Close()
			corruptAt(t, NewMetaStore(root, root).CacheFile, c.fn)
			meta := NewMetaStore(root, root).MetaDir
			snap := snapMeta(t, meta)

			for _, paths := range [][]string{nil, {"sub"}} {
				restoreMeta(t, meta, snap)
				withMS(t, root, func(ms *MetaStore) {
					if _, err := runUpdateCollecting(ctx, ms, ms.scanRun(), nil, nil, paths...); err != nil &&
						!strings.Contains(err.Error(), "failed to update cache") {
						t.Errorf("update %v must ignore a corrupt cache.idx: %v", paths, err)
					}
				})
			}

			for _, right := range []string{RefTypeFsScan, RefTypeCacheMain} {
				restoreMeta(t, meta, snap)
				withMS(t, root, func(ms *MetaStore) {
					_, err := Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: right}, nil)
					if err == nil || !strings.Contains(err.Error(), "failed to load cache index") {
						t.Errorf("diff main..%s: err %v", right, err)
					}
					noTemps(t, ms)
				})
			}
		})
	}
}

// TC-13: a corrupt timestamped cache is skipped.
func TestCorruptTimestampedCacheSkipped(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	seedFiles(t, root, 10)
	mustUpdate(t, root)
	writeFile(t, root, "d01/f001.txt", "changed")
	meta := NewMetaStore(root, root).MetaDir
	snap := snapMeta(t, meta)

	var want *StatusResult
	withMS(t, root, func(ms *MetaStore) {
		var err error
		want, err = Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil)
		if err != nil {
			t.Fatal(err)
		}
	})
	restoreMeta(t, meta, snap)
	withMS(t, root, func(ms *MetaStore) {
		if err := os.WriteFile(ms.GenerateTimestampedFileName("cache"), []byte("dcfh garbage"), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	withMS(t, root, func(ms *MetaStore) {
		got, err := Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
}

// --- TC-14: interruption -------------------------------------------------------

// cancelAfter is a context cancelled on the n-th Done() call, so a run is
// interrupted part-way through without timing.
type cancelAfter struct {
	context.Context
	mu    sync.Mutex
	n     int
	done  chan struct{}
	fired bool
}

func newCancelAfter(n int) *cancelAfter {
	return &cancelAfter{Context: context.Background(), n: n, done: make(chan struct{})}
}

func (c *cancelAfter) Done() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n--; c.n <= 0 && !c.fired {
		c.fired = true
		close(c.done)
	}
	return c.done
}

func (c *cancelAfter) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.fired {
		return context.Canceled
	}
	return nil
}

func TestStreamingInterruption(t *testing.T) {
	root := t.TempDir()
	seedFiles(t, root, 200)
	mustUpdate(t, root)
	writeFile(t, root, "d01/f001.txt", "changed")
	meta := NewMetaStore(root, root).MetaDir
	snap := snapMeta(t, meta)

	for _, paths := range [][]string{nil, {"d01"}} {
		restoreMeta(t, meta, snap)
		withMS(t, root, func(ms *MetaStore) {
			before := readBytes(t, ms.IndexFile)
			if _, err := runUpdateCollecting(newCancelAfter(60), ms, ms.scanRun(), nil, nil, paths...); err == nil {
				t.Errorf("update %v: interrupted run reported success", paths)
			}
			if string(readBytes(t, ms.IndexFile)) != string(before) {
				t.Errorf("update %v: main.idx changed", paths)
			}
			if m := mainTempFiles(t, ms); len(m) > 0 {
				t.Errorf("update %v: main temps left: %v", paths, m)
			}
		})
	}

	// Status: main.idx untouched, and the cache files end as the reference
	// (pre-34.3 skiplist) refresh leaves them under the same interruption.
	// Status may still promote after a late cancel (as before), so the
	// cancel fires at the first check to make both runs deterministic.
	cacheState := func(ms *MetaStore) (string, int) {
		return string(entryRegion(t, ms.CacheFile)), len(cacheTempFiles(t, ms))
	}
	restoreMeta(t, meta, snap)
	var gotCache string
	var gotTemps int
	withMS(t, root, func(ms *MetaStore) {
		before := readBytes(t, ms.IndexFile)
		_ = ms.refreshFsScanCache(newCancelAfter(1), ms.scanRun())
		if string(readBytes(t, ms.IndexFile)) != string(before) {
			t.Error("status changed main.idx")
		}
		gotCache, gotTemps = cacheState(ms)
	})
	restoreMeta(t, meta, snap)
	withMS(t, root, func(ms *MetaStore) {
		_ = referenceRefresh(newCancelAfter(1), ms)
		wantCache, wantTemps := cacheState(ms)
		if gotCache != wantCache || gotTemps != wantTemps {
			t.Errorf("cache state (%d bytes, %d temps), reference (%d bytes, %d temps)",
				len(gotCache), gotTemps, len(wantCache), wantTemps)
		}
	})
}
