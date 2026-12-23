//go:build linux

package dircachefilehash

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// --- helpers ------------------------------------------------------------------

// scanParked reports whether a goroutine is asleep inside Reserve. The stack
// shows it without a hook in the buffer, and unlike a sleep it is certain.
func scanParked() bool {
	buf := make([]byte, 1<<20)
	for g := range strings.SplitSeq(string(buf[:runtime.Stack(buf, true)]), "\n\n") {
		header, frames, _ := strings.Cut(g, "\n")
		if strings.Contains(header, "[select") && strings.Contains(frames, "(*reorderBuffer).Reserve(") {
			return true
		}
	}
	return false
}

func waitScanParked(t *testing.T) {
	t.Helper()
	eventually(t, "the scan to wait for room", scanParked)
}

// holdHash keeps the hash of path from starting until release is called, at
// the latest when the test ends. started counts the hashes asked for, the
// held one included.
func holdHash(t *testing.T, path string) (started *atomic.Int64, release func()) {
	t.Helper()
	started = new(atomic.Int64)
	gate := make(chan struct{})
	release = sync.OnceFunc(func() { close(gate) })
	withHashPreReadHook(t, func(rel string) {
		started.Add(1)
		if rel == path {
			<-gate
		}
	})
	t.Cleanup(release)
	return started, release
}

// goroutinesSettle checks that the number of goroutines comes back to before
// (TC-19).
func goroutinesSettle(t *testing.T, before int) {
	t.Helper()
	eventually(t, "the pipeline's goroutines to end", func() bool { return runtime.NumGoroutine() <= before })
}

// checkIndex fails unless the index at path holds exactly the files in want,
// in order, each with the hash of its content.
func checkIndex(t *testing.T, root, path string, want []string) {
	t.Helper()
	withMS(t, root, func(ms *MetaStore) {
		idx, err := ms.loadIndexShared(path)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		got := make([]string, 0, len(want))
		for _, ref := range idx.Refs {
			e := ref.GetBinaryEntry()
			rel := strings.Clone(e.RelativePath())
			got = append(got, rel)
			sum, _, err := (&localHasher{ms: ms}).HashOne(context.Background(), rel, make([]byte, 4096))
			if err != nil {
				t.Fatal(err)
			}
			if h := e.HashString(); h != hex.EncodeToString(sum) {
				t.Errorf("%s: hash %q, want %x", rel, h, sum)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("index holds %d files %v, want %d %v", len(got), got, len(want), want)
		}
	})
}

func fileNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("f%03d.txt", i)
	}
	return names
}

// limitRuns are the two pipelines that share the buffer. Both run with two
// workers, so that one held hash leaves one to do the rest.
var limitRuns = []struct {
	name  string
	run   func(ctx context.Context, ms *MetaStore) error
	index func(ms *MetaStore) string
}{
	{
		"update",
		func(ctx context.Context, ms *MetaStore) error { return runUpdate(ctx, ms, ms.scanRun(), nil) },
		func(ms *MetaStore) string { return ms.IndexFile },
	},
	{
		"status",
		func(ctx context.Context, ms *MetaStore) error {
			sr := ms.scanRun()
			sr.HashWorkers = 2
			return ms.refreshFsScanCache(ctx, sr)
		},
		func(ms *MetaStore) string { return ms.CacheFile },
	},
}

// seedLimitRepo makes a repo whose main.idx holds z.txt. cache.idx holds
// y.txt and the names in cached; the names in fresh are in neither.
func seedLimitRepo(t *testing.T, cached, fresh []string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "z.txt", "in main")
	mustUpdate(t, root)
	for _, n := range append([]string{"y.txt"}, cached...) {
		writeFile(t, root, n, "cached "+n)
	}
	mustRefresh(t, root)
	for _, n := range fresh {
		writeFile(t, root, n, "fresh "+n)
	}
	return root
}

// wantIndex is what the index of the named pipeline holds for seedLimitRepo's
// repo: status writes only what differs from main.idx.
func wantIndex(pipeline string, files []string) []string {
	want := append(slices.Clone(files), "y.txt")
	if pipeline == "update" {
		want = append(want, "z.txt")
	}
	return want
}

// --- tests --------------------------------------------------------------------

// TC-6: with the first file's hash held, exactly the limit is under way, and
// the run is complete once the hash is let go.
func TestScanStopsAtLimit(t *testing.T) {
	const limit = 5
	for _, p := range limitRuns {
		t.Run(p.name, func(t *testing.T) {
			swapFn(t, &reorderLimit, uint64(limit))
			files := fileNames(20)
			root := seedLimitRepo(t, nil, files)
			started, release := holdHash(t, files[0])
			before := runtime.NumGoroutine()

			withMS(t, root, func(ms *MetaStore) {
				done := make(chan error, 1)
				go func() { done <- p.run(t.Context(), ms) }()
				waitScanParked(t)
				// The scan cannot move until the held hash ends, so what is
				// under way now is all there will be.
				eventually(t, "the queued files to be hashed", func() bool { return started.Load() >= limit })
				if n := started.Load(); n != limit {
					t.Errorf("%d entries under way, limit %d", n, limit)
				}
				if !scanParked() {
					t.Error("the scan went on while the first hash was held")
				}
				release()
				if err := <-done; err != nil {
					t.Fatal(err)
				}
				goroutinesSettle(t, before)
				checkIndex(t, root, p.index(ms), wantIndex(p.name, files))
			})
		})
	}
}

// TC-7: every mix of hashed and passed-through entries finishes at limits
// below, at and above the channel size.
func TestLimitNeverDeadlocks(t *testing.T) {
	files := fileNames(250)
	mixes := []struct {
		name  string
		fresh func(i int) bool // the i-th file needs a hash
	}{
		{"only the oldest hashed", func(i int) bool { return i == 0 }},
		{"only the oldest not hashed", func(i int) bool { return i != 0 }},
		{"in turn", func(i int) bool { return i%2 == 0 }},
	}
	for _, p := range limitRuns {
		for _, limit := range []uint64{1, 100, 101} {
			for _, mix := range mixes {
				t.Run(fmt.Sprintf("%s/%d/%s", p.name, limit, mix.name), func(t *testing.T) {
					var cached, fresh []string
					for i, f := range files {
						if mix.fresh(i) {
							fresh = append(fresh, f)
						} else {
							cached = append(cached, f)
						}
					}
					root := seedLimitRepo(t, cached, fresh)
					swapFn(t, &reorderLimit, limit)
					release := func() {}
					if mix.fresh(0) {
						_, release = holdHash(t, files[0])
					}
					ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
					defer cancel()
					withMS(t, root, func(ms *MetaStore) {
						done := make(chan error, 1)
						go func() { done <- p.run(ctx, ms) }()
						if mix.fresh(0) {
							waitScanParked(t)
						}
						release()
						if err := <-done; err != nil {
							t.Fatal(err)
						}
						checkIndex(t, root, p.index(ms), wantIndex(p.name, files))
					})
				})
			}
		}
	}
}

// stopWhileParked runs a pipeline until its scan waits for room, calls stop,
// and checks that the run fails within 5 seconds and replaces no index. It
// returns the error.
func stopWhileParked(t *testing.T, run func(context.Context, *MetaStore) error, stop func(cancel context.CancelFunc)) error {
	t.Helper()
	files := fileNames(20)
	root := seedLimitRepo(t, nil, files)
	swapFn(t, &reorderLimit, uint64(5))
	_, release := holdHash(t, files[0])
	before := runtime.NumGoroutine()

	var err error
	withMS(t, root, func(ms *MetaStore) {
		mainBefore, cacheBefore := readBytes(t, ms.IndexFile), readBytes(t, ms.CacheFile)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- run(ctx, ms) }()
		waitScanParked(t)
		stop(cancel)
		select {
		case err = <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("the run did not end within 5 seconds")
		}
		if err == nil {
			t.Error("the run reported success")
		}
		if string(readBytes(t, ms.IndexFile)) != string(mainBefore) {
			t.Error("main.idx changed")
		}
		if string(readBytes(t, ms.CacheFile)) != string(cacheBefore) {
			t.Error("cache.idx changed")
		}
		// The worker with the held hash is left behind on purpose, until the
		// read it is in returns.
		release()
		cancel()
		goroutinesSettle(t, before)
	})
	return err
}

// TC-8: an interrupt while the scan waits for room.
func TestInterruptWhileScanWaits(t *testing.T) {
	for _, p := range limitRuns {
		t.Run(p.name, func(t *testing.T) {
			err := stopWhileParked(t, p.run, func(cancel context.CancelFunc) { cancel() })
			if !errors.Is(err, context.Canceled) {
				t.Errorf("error %v, want context.Canceled", err)
			}
		})
	}
}

// TC-9: a failed write while the scan waits for room.
func TestWriteFaultWhileScanWaits(t *testing.T) {
	for _, p := range limitRuns {
		t.Run(p.name, func(t *testing.T) {
			strike := make(chan struct{})
			err := stopWhileParked(t, func(ctx context.Context, ms *MetaStore) error {
				swapFn(t, &fsOpenFile, func(string, int, os.FileMode) (*os.File, error) {
					<-strike
					return nil, errInjected
				})
				return p.run(ctx, ms)
			}, func(context.CancelFunc) { close(strike) })
			if !errors.Is(err, errInjected) {
				t.Errorf("error %v, want the injected fault", err)
			}
		})
	}
}
