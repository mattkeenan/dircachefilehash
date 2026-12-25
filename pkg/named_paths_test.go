//go:build linux

package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// The TC numbers are those of task 46.

func lookedOn(kind string) string {
	if kind == "local" {
		return "it is not on disk"
	}
	return "the scan of the remote side did not find it"
}

// refused runs an update that has to fail because of name, without hashing a
// file or changing the meta directory.
func refused(t *testing.T, kind string, s *side, name string, paths ...string) {
	t.Helper()
	hashed := recordHashes(t)
	before := snapMeta(t, s.ms.MetaDir)
	_, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: paths})
	want := fmt.Sprintf("path %q names nothing: %s, and main.idx has no entry for it", name, lookedOn(kind))
	if err == nil || err.Error() != want {
		t.Errorf("update %q: error %v, want %s", paths, err, want)
	}
	if got := hashed(); len(got) > 0 {
		t.Errorf("update %q hashed %v", paths, got)
	}
	if !reflect.DeepEqual(snapMeta(t, s.ms.MetaDir), before) {
		t.Errorf("update %q changed the meta directory", paths)
	}
}

// baseSide is a repository with the base tree, all of it recorded.
func baseSide(t *testing.T, kind string) (string, *side) {
	t.Helper()
	root := t.TempDir()
	writeBaseTree(t, root)
	s := openSide(t, kind, root)
	s.apply(t)
	return root, s
}

// TC-7
func TestUpdateRefusesPathToNothing(t *testing.T) {
	for _, kind := range allKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := baseSide(t, kind)
			writeFile(t, root, "in/a.txt", "changed inside")
			writeFile(t, root, "c.txt", "changed outside")
			for _, name := range []string{"nothere", "in/nothere", "in/a.txt/x"} {
				refused(t, kind, s, name, name)
				refused(t, kind, s, name, "in", name)
				refused(t, kind, s, name, name, "in")
				refused(t, kind, s, name, ".", name)
			}
		})
	}
}

// TC-9: what names something is accepted, alone and with the root.
func TestUpdateAcceptsPathToSomething(t *testing.T) {
	long := strings.Repeat("l", 200) + "/" + strings.Repeat("m", 200)
	const locked = "locked/x"
	cases := []struct {
		name   string
		path   string
		change func(t *testing.T, root string, s *side)
		entry  string // path unless given
		stays  bool   // whether main.idx has the entry afterwards
		warns  bool
		once   bool // whether a second update is refused

		notLocal bool // whether stays holds for remote sides only
	}{
		{name: "new file", path: "in/new.txt", stays: true, change: func(t *testing.T, root string, _ *side) {
			writeFile(t, root, "in/new.txt", "new")
		}},
		{name: "directory", path: "in", entry: "in/a.txt", stays: true},
		{name: "empty directory", path: "empty", change: func(t *testing.T, root string, _ *side) {
			if err := os.Mkdir(filepath.Join(root, "empty"), 0o750); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "deleted file", path: "in/a.txt", once: true, change: func(t *testing.T, root string, _ *side) {
			mustRemove(t, root, "in/a.txt")
		}},
		{name: "deleted directory", path: "in/sub", once: true, entry: "in/sub/d.txt", change: func(t *testing.T, root string, _ *side) {
			mustRemove(t, root, "in/sub")
		}},
		{name: "deleted long path", path: long, once: true, change: func(t *testing.T, root string, _ *side) {
			mustRemove(t, root, long)
		}},
		{name: "ignored file", path: "in/a.txt", change: func(t *testing.T, _ string, s *side) {
			appendIgnore(t, s.ms.MetaDir, "/in/a.txt")
			if err := s.ms.ignoreManager.Reload(); err != nil {
				t.Fatal(err)
			}
		}},
		// A local scan leaves such a symlink out.
		{name: "symlink to nothing", path: "dangling", stays: true, notLocal: true, change: func(t *testing.T, root string, _ *side) {
			if err := os.Symlink("nowhere", filepath.Join(root, "dangling")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "old file in a locked directory", path: "in2/b.txt", stays: true, warns: true, change: func(t *testing.T, root string, _ *side) {
			lock(t, filepath.Join(root, "in2"), 0)
		}},
		{name: "new file in a locked directory", path: locked, warns: true, change: func(t *testing.T, root string, _ *side) {
			writeFile(t, root, locked, "x")
			lock(t, filepath.Join(root, "locked"), 0)
		}},
		{name: "locked directory", path: "locked", entry: locked, warns: true, change: func(t *testing.T, root string, _ *side) {
			writeFile(t, root, locked, "x")
			lock(t, filepath.Join(root, "locked"), 0)
		}},
	}
	for _, kind := range allKinds {
		for _, tc := range cases {
			for _, withRoot := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/root=%v", kind, tc.name, withRoot), func(t *testing.T) {
					root := t.TempDir()
					writeBaseTree(t, root)
					writeFile(t, root, long, "long")
					s := openSide(t, kind, root)
					s.apply(t)
					if tc.change != nil {
						tc.change(t, root, s)
					}
					paths := []string{tc.path}
					if withRoot {
						paths = append(paths, ".")
					}
					res := s.apply(t, paths...)
					if got := len(res.Warnings) > 0; got != tc.warns {
						t.Errorf("warnings %q, want some: %v", res.Warnings, tc.warns)
					}
					entry := tc.entry
					if entry == "" {
						entry = tc.path
					}
					if _, ok := entriesOf(t, s.ms.IndexFile)[entry]; ok != (tc.stays && (kind != "local" || !tc.notLocal)) {
						t.Errorf("main.idx has %s: %v", entry, ok)
					}
					if tc.once {
						refused(t, kind, s, tc.path, paths...)
					}
				})
			}
		}
	}
}

// TC-9: a scan reply can hold a file without its directory, as shell mode
// judges each name by itself.
func TestRemoteUpdateOfDirectoryNotListed(t *testing.T) {
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := baseSide(t, kind)
			writeFile(t, root, "new/x.txt", "new")
			writeFile(t, root, "new.txt", "sorts between the directory and its files")
			s.driver.edit = func(files []FileMeta) []FileMeta {
				return slices.DeleteFunc(files, func(f FileMeta) bool { return f.Path == "new" })
			}
			s.apply(t, "new")
			got := entriesOf(t, s.ms.IndexFile)
			if got["new/x.txt"] == "" || got["new.txt"] != "" {
				t.Errorf("main.idx holds %v", sortedPaths(got))
			}
			refused(t, kind, s, "ne", "ne")
		})
	}
}

// TC-10: what a local scan passes over is on disk all the same. A remote side
// does not report it.
func TestUpdateOfPathThatIsPassedOver(t *testing.T) {
	name := strings.Repeat("n", 300)
	for _, kind := range allKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := baseSide(t, kind)
			if err := syscall.Mkfifo(filepath.Join(root, "fifo"), 0o600); err != nil {
				t.Fatal(err)
			}
			if kind != "local" {
				refused(t, kind, s, "fifo", "fifo")
				refused(t, kind, s, name, name)
				return
			}
			before := entriesOf(t, s.ms.IndexFile)
			if res := s.apply(t, "fifo"); len(res.Warnings) > 0 {
				t.Errorf("fifo: warnings %q", res.Warnings)
			}
			if res := s.apply(t, name); len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], name) {
				t.Errorf("long name: warnings %q, want one that names it", res.Warnings)
			}
			sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
		})
	}
}

// TC-11: neither an entry marked as deleted nor one in the cache is a file.
func TestUpdateRefusesPathWithoutLiveEntry(t *testing.T) {
	const file = "in/a.txt"
	for _, kind := range allKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := baseSide(t, kind)
			good := entriesOf(t, s.ms.IndexFile)
			mustRemove(t, root, file)
			rewriteIndex(t, root, s.ms.IndexFile, func(entries [][]byte) [][]byte {
				i := slices.IndexFunc(entries, func(b []byte) bool { return string(b) == good[file] })
				entries[i] = wrongMark(good[file])
				return entries
			})
			refused(t, kind, s, file, file)
			refused(t, kind, s, file, ".", file)
		})
	}
	t.Run("cache only", func(t *testing.T) {
		root, s := baseSide(t, "local")
		writeFile(t, root, "new.txt", "new")
		statusOf(t, root)
		if entriesOf(t, s.ms.CacheFile)["new.txt"] == "" {
			t.Fatal("fixture: the cache does not hold new.txt")
		}
		mustRemove(t, root, "new.txt")
		refused(t, "local", s, "new.txt", "new.txt")
	})
}

// TC-12: the library reads paths from the root, wherever the process is.
func TestUpdatePathIgnoresWorkingDirectory(t *testing.T) {
	root, s := baseSide(t, "local")
	other := t.TempDir()
	writeFile(t, other, "in/a.txt", "another file")
	writeFile(t, other, "only.txt", "not in the repository")
	t.Chdir(other)
	before := entriesOf(t, s.ms.IndexFile)
	writeFile(t, root, "in/a.txt", "changed")
	s.apply(t, "in/a.txt")
	checkIndex(t, root, s.ms.IndexFile, baseFiles)
	if entriesOf(t, s.ms.IndexFile)["in/a.txt"] == before["in/a.txt"] {
		t.Error("in/a.txt was not updated")
	}
	refused(t, "local", s, "only.txt", "only.txt")
}

// TC-14: a damaged main.idx stops an update only if the answer depends on it.
func TestUpdatePathWithDamagedMainIndex(t *testing.T) {
	for _, kind := range allKinds {
		for _, c := range corruptions {
			t.Run(kind+"/"+c.name, func(t *testing.T) {
				_, s := baseSide(t, kind)
				good := entriesOf(t, s.ms.IndexFile)
				for _, paths := range [][]string{nil, {"."}, {".", "in"}} {
					corruptAt(t, s.ms.IndexFile, c.fn)
					s.apply(t, paths...)
					sameEntries(t, fmt.Sprintf("main.idx after update %q", paths), entriesOf(t, s.ms.IndexFile), good)
				}

				corruptAt(t, s.ms.IndexFile, c.fn)
				before := snapMeta(t, s.ms.MetaDir)
				hashed := recordHashes(t)
				_, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: []string{".", "nothere"}})
				want := fmt.Sprintf("path %q: %s, and failed to load main index: ", "nothere", lookedOn(kind))
				if err == nil || !strings.HasPrefix(err.Error(), want) {
					t.Errorf("error %v, want %s...", err, want)
				}
				if got := hashed(); len(got) > 0 {
					t.Errorf("hashed %v", got)
				}
				if !reflect.DeepEqual(snapMeta(t, s.ms.MetaDir), before) {
					t.Error("the refused update changed the meta directory")
				}
			})
		}
	}
}

// TC-15: an entry is found in an index that is not in path order.
func TestUpdatePathWithUnsortedMainIndex(t *testing.T) {
	root, s := baseSide(t, "local")
	rewriteIndex(t, root, s.ms.IndexFile, func(entries [][]byte) [][]byte {
		slices.Reverse(entries)
		return entries
	})
	if idx, err := s.ms.loadIndexShared(s.ms.IndexFile); err != nil || idx.Sorted {
		t.Fatalf("fixture: error %v, or the index is sorted", err)
	}
	mustRemove(t, root, "c.txt")
	s.apply(t, "c.txt")
	checkIndex(t, root, s.ms.IndexFile, baseFiles[1:])
}

// closingContext closes a store while the check is under way, and then says
// that the run is cancelled.
type closingContext struct {
	context.Context
	looks int
	onEnd func()
}

func (c *closingContext) Done() <-chan struct{} {
	if c.looks++; c.looks == 3 {
		c.onEnd()
	}
	return c.Context.Done()
}

// TC-16: the index stays mapped until the check has ended.
func TestCheckNamedOutlivesStore(t *testing.T) {
	_, ms := baseRepo(t)
	idx, err := ms.loadIndexShared(ms.IndexFile)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	closed := false
	during := &closingContext{Context: ctx, onEnd: func() {
		closed = true
		cancel()
		if err := ms.Close(); err != nil {
			t.Error(err)
		}
		if idx.File.Data == nil {
			t.Error("the index was unmapped during the check")
		}
	}}
	err = ms.checkNamed(during, []string{"nothere"}, func(string) bool { return false }, "")
	if !closed || !errors.Is(err, context.Canceled) {
		t.Errorf("closed: %v, error %v, want context.Canceled", closed, err)
	}
	if idx.File.Data != nil {
		t.Error("the index is still mapped after the check")
	}
}

// A walk that ends after its run was cancelled, and the store closed, does not
// load the index again: nothing would release it.
func TestCheckNamedAfterClose(t *testing.T) {
	_, ms := baseRepo(t)
	if err := ms.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := ms.checkNamed(ctx, []string{"nothere"}, func(string) bool { return false }, "")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want context.Canceled", err)
	}
	if len(ms.loadedIndices) > 0 {
		t.Error("the closed store holds an index")
	}
}
