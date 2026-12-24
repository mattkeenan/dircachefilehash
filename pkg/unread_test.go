//go:build linux

package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The TC numbers are those of task 43.

// --- fixtures ---------------------------------------------------------------

// unreadTree holds two files with the same content, so that dupes has a group
// with one of them below the places under test.
var unreadTree = map[string]string{
	"in/a.txt":     "alpha",
	"in/sub/g.txt": "golf",
	"in/sub/s.txt": "same content",
	"out/b.txt":    "same content",
}

var unreadKinds = append([]string{"local"}, remoteKinds...)

// unreadCases are A, B and C of the requirements.
var unreadCases = []struct {
	name, dir string // dir gets mode, and is the place
	mode      os.FileMode
}{
	{"A", "in", 0},
	{"B", "in", 0o444},
	{"C", "in/sub", 0},
}

// unreadSide opens a repository over unreadTree, with the meta directory
// outside, and records everything.
func unreadSide(t *testing.T, kind string) (string, *side) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "root")
	for rel, content := range unreadTree {
		writeFile(t, root, rel, content)
	}
	s := openUnreadSide(t, kind, root)
	s.apply(t)
	return root, s
}

func openUnreadSide(t *testing.T, kind, root string) *side {
	t.Helper()
	if kind != "local" {
		return openSide(t, kind, root)
	}
	ms := NewMetaStore(root, t.TempDir())
	repo := newLocalRepo(ms)
	t.Cleanup(func() { _ = repo.Close() })
	return &side{repo: repo, ms: ms}
}

// lock changes the mode of a directory until the test ends, or until the
// returned function is called.
func lock(t *testing.T, path string, mode os.FileMode) (unlock func()) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root can read every directory")
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	unlock = func() { _ = os.Chmod(path, 0o755) } //nolint:gosec // G302: test temp dir
	t.Cleanup(unlock)
	return unlock
}

func (s *side) status(t *testing.T) *StatusResult {
	t.Helper()
	res, err := s.repo.Diff(t.Context(), DiffRequest{})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	return res
}

func warningFor(place string) string {
	return fmt.Sprintf("could not read %q: what is there counts as unchanged", place)
}

func wantWarnings(t *testing.T, got []string, places ...string) {
	t.Helper()
	want := make([]string, 0, len(places))
	for _, p := range places {
		want = append(want, warningFor(p))
	}
	if !slices.Equal(got, want) {
		t.Errorf("warnings %q, want %q", got, want)
	}
}

// changesBelow gives what res reports below dir.
func changesBelow(res *StatusResult, dir string) (out []string) {
	for _, list := range [][]string{res.Modified, res.Added, res.Deleted} {
		for _, p := range list {
			if strings.HasPrefix(p, dir+"/") {
				out = append(out, p)
			}
		}
	}
	return out
}

func eachUnreadKind(t *testing.T, fn func(t *testing.T, kind string)) {
	t.Helper()
	for _, kind := range unreadKinds {
		t.Run(kind, func(t *testing.T) { fn(t, kind) })
	}
}

// --- the list -----------------------------------------------------------------

// TC-12.
func TestUnreadCovers(t *testing.T) {
	var none *unreadPlaces
	if none.covers("in/a") {
		t.Error("a nil list covers a path")
	}
	var u unreadPlaces
	if u.covers("in/a") {
		t.Error("an empty list covers a path")
	}
	for _, p := range []struct {
		place string
		seen  bool
	}{{"in", true}, {"file", false}, {"twice", false}, {"twice", true}, {"twice2", true}, {"twice2", false}} {
		if err := u.add(p.place, p.seen); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]bool{
		"in": false, "in/a": true, "in/sub/deep/a": true, "in2": false, "in2/a": false, "in.txt": false,
		"file": true, "file/below": true, "files": false,
		"twice": false, "twice/a": true, "twice2": false, "twice2/a": true,
		"/in/a": false, "/": false, ".": false, "": false,
	} {
		if got := u.covers(path); got != want {
			t.Errorf("covers(%q) = %v, want %v", path, got, want)
		}
	}
	if got, want := u.places(), []string{"file", "in", "twice", "twice2"}; !slices.Equal(got, want) {
		t.Errorf("places %v, want %v", got, want)
	}
	if u.add(".", true) == nil || u.add(".", false) == nil {
		t.Error("the root was accepted as a place")
	}
}

// TC-11.
func TestLstatFailedJudges(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "in/a.txt", "a")
	judge := func(rel string, errno error) []string {
		var u unreadPlaces
		if err := u.lstatFailed(filepath.Join(root, rel), rel, &os.PathError{Op: "lstat", Path: rel, Err: errno}); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return u.places()
	}
	for _, errno := range []error{syscall.ENOENT, syscall.ENOTDIR, syscall.ELOOP} {
		if !isGone(errno) {
			t.Errorf("%v does not count as gone", errno)
		}
		if got := judge("in/a.txt", errno); len(got) > 0 {
			t.Errorf("%v: places %v, want none", errno, got)
		}
	}
	for _, errno := range []error{syscall.EACCES, syscall.EPERM, syscall.EIO, syscall.ESTALE, syscall.ENOTCONN, errors.New("unknown")} {
		if isGone(errno) {
			t.Errorf("%v counts as gone", errno)
		}
		// Both directories can be entered, so the path itself is the place.
		for _, rel := range []string{"in/a.txt", "in"} {
			if got := judge(rel, errno); !slices.Equal(got, []string{rel}) {
				t.Errorf("%v for %s: places %v", errno, rel, got)
			}
		}
	}
	lock(t, filepath.Join(root, "in"), 0o444)
	if got := judge("in/a.txt", syscall.EACCES); !slices.Equal(got, []string{"in"}) {
		t.Errorf("in a directory that cannot be entered: places %v, want in", got)
	}
	if got := judge("in/a.txt", syscall.EIO); !slices.Equal(got, []string{"in/a.txt"}) {
		t.Errorf("an input error in such a directory: places %v, want in/a.txt", got)
	}
	lock(t, root, 0o444)
	var u unreadPlaces
	if err := u.lstatFailed(filepath.Join(root, "in"), "in", syscall.EACCES); err == nil {
		t.Error("a root that can no longer be entered did not end the scan")
	}
}

// --- update ---------------------------------------------------------------------

// TC-1.
func TestUpdateKeepsUnread(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		for _, c := range unreadCases {
			pathSets := [][]string{nil}
			if c.name == "A" {
				pathSets = append(pathSets, []string{"in"}, []string{"in/a.txt"}, []string{"out"})
			}
			for _, paths := range pathSets {
				t.Run(fmt.Sprintf("%s/%v", c.name, paths), func(t *testing.T) {
					root, s := unreadSide(t, kind)
					before := entriesOf(t, s.ms.IndexFile)
					writeFile(t, root, "out/b.txt", "changed content")
					if c.name == "C" {
						writeFile(t, root, "in/a.txt", "changed content")
					}
					lock(t, filepath.Join(root, c.dir), c.mode)
					res := s.apply(t, paths...)

					after := entriesOf(t, s.ms.IndexFile)
					for rel := range unreadTree {
						changed := rel == "out/b.txt" || rel == "in/a.txt" && c.name == "C"
						if want := changed && insidePaths(paths, rel); after[rel] == "" || (after[rel] != before[rel]) != want {
							t.Errorf("%s: kept %v, changed %v, want changed %v", rel, after[rel] != "", after[rel] != before[rel], want)
						}
					}
					if slices.Equal(paths, []string{"out"}) {
						wantWarnings(t, res.Warnings)
					} else {
						wantWarnings(t, res.Warnings, c.dir)
					}
				})
			}
		}
	})
}

// TC-2: a directory that cannot be read has taken the name of a file. The
// directory itself was seen, so the file is gone.
func TestUpdateFileBecomesUnreadableDirectory(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		root, s := unreadSide(t, kind)
		before := entriesOf(t, s.ms.IndexFile)
		mustRemove(t, root, "out/b.txt")
		writeFile(t, root, "out/b.txt/x", "x")
		lock(t, filepath.Join(root, "out/b.txt"), 0)
		res := s.apply(t)
		if after := entriesOf(t, s.ms.IndexFile); after["out/b.txt"] == before["out/b.txt"] {
			t.Error("the entry of the file is still there")
		}
		wantWarnings(t, res.Warnings, "out/b.txt")
	})
}

// TC-2: a symlink into a directory that may not be entered is itself the place.
func TestUpdateKeepsLinkWithUnreadTarget(t *testing.T) {
	root, s := unreadSide(t, "local")
	outside := t.TempDir()
	writeFile(t, outside, "x", "x")
	if err := os.Symlink(filepath.Join(outside, "x"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	s.apply(t)
	before := entriesOf(t, s.ms.IndexFile)
	if before["link"] == "" {
		t.Fatal("fixture: the link was not recorded")
	}
	lock(t, outside, 0)
	res := s.apply(t)
	sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
	wantWarnings(t, res.Warnings, "link")
}

// TC-10.
func TestIgnoredUnreadPlace(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		ignore := func(t *testing.T, s *side, line string) {
			appendIgnore(t, s.ms.MetaDir, line)
			if err := s.ms.ignoreManager.Reload(); err != nil {
				t.Fatal(err)
			}
		}
		leaves := func(t *testing.T, s *side, res *UpdateResult) {
			t.Helper()
			wantWarnings(t, res.Warnings)
			for p := range entriesOf(t, s.ms.IndexFile) {
				if strings.HasPrefix(p, "in/") {
					t.Errorf("%s is still there", p)
				}
			}
		}
		t.Run("ignore file", func(t *testing.T) {
			root, s := unreadSide(t, kind)
			ignore(t, s, "/in")
			lock(t, filepath.Join(root, "in"), 0)
			leaves(t, s, s.apply(t))
		})
		t.Run("a file below", func(t *testing.T) {
			root, s := unreadSide(t, kind)
			before := entriesOf(t, s.ms.IndexFile)
			ignore(t, s, "/in/a.txt")
			unlock := lock(t, filepath.Join(root, "in"), 0)
			wantWarnings(t, s.apply(t).Warnings, "in")
			after := entriesOf(t, s.ms.IndexFile)
			for rel := range unreadTree {
				if after[rel] != before[rel] {
					t.Errorf("the entry of %s changed", rel)
				}
			}
			unlock()
			wantWarnings(t, s.apply(t).Warnings)
			if after := entriesOf(t, s.ms.IndexFile); after["in/a.txt"] != "" || after["in/sub/s.txt"] == "" {
				t.Errorf("once readable, main.idx holds %v", sortedPaths(after))
			}
		})
		if kind != "local" {
			return // --ignore has no effect there
		}
		for _, mode := range []os.FileMode{0, 0o444} {
			t.Run(fmt.Sprintf("--ignore/%o", mode), func(t *testing.T) {
				root, s := unreadSide(t, kind)
				lock(t, filepath.Join(root, "in"), mode)
				res, err := s.repo.Apply(t.Context(), ApplyRequest{Ignores: []FilterOptions{{Names: []string{"in"}}}})
				if err != nil {
					t.Fatal(err)
				}
				leaves(t, s, res)
			})
		}
		t.Run("--ignore of all that is below", func(t *testing.T) {
			root, s := unreadSide(t, kind)
			writeFile(t, root, "tmp/x.tmp", "x")
			lock(t, filepath.Join(root, "tmp"), 0o444)
			res, err := s.repo.Apply(t.Context(), ApplyRequest{Ignores: []FilterOptions{{Names: []string{"x.tmp"}}}})
			if err != nil {
				t.Fatal(err)
			}
			wantWarnings(t, res.Warnings)
		})
	})
}

// --- status -----------------------------------------------------------------------

// TC-3.
func TestStatusLeavesUnreadOut(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		for _, c := range unreadCases {
			for _, statusBefore := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/status before=%v", c.name, statusBefore), func(t *testing.T) {
					root, s := unreadSide(t, kind)
					writeFile(t, root, "in/sub/s.txt", "changed content")
					writeFile(t, root, "in/sub/n.txt", "new")
					mustRemove(t, root, "in/sub/g.txt")
					wantBelow := []string{"in/sub/s.txt", "in/sub/n.txt", "in/sub/g.txt"}
					if statusBefore {
						if got := changesBelow(s.status(t), "in/sub"); !slices.Equal(got, wantBelow) {
							t.Fatalf("fixture: status names %v", got)
						}
					}
					unlock := lock(t, filepath.Join(root, c.dir), c.mode)
					res := s.status(t)
					wantWarnings(t, res.Warnings, c.dir)
					if got := changesBelow(res, c.dir); len(got) > 0 {
						t.Errorf("status names %v", got)
					}
					cached, err := s.repo.DiffRefs(t.Context(), DiffRefsRequest{Left: "main", Right: "cache"})
					if err != nil {
						t.Fatal(err)
					}
					for p := range entriesOf(t, s.ms.CacheFile) {
						if strings.HasPrefix(p, c.dir+"/") {
							t.Errorf("cache.idx holds %s", p)
						}
					}
					wantWarnings(t, cached.Warnings)
					groups, err := s.repo.Groups(t.Context(), GroupsRequest{})
					if err != nil {
						t.Fatal(err)
					}
					// ssh repositories have a group of all directories as well.
					if !slices.ContainsFunc(groups, func(g DuplicateGroup) bool {
						return slices.Equal(g.Files, []string{"in/sub/s.txt", "out/b.txt"})
					}) {
						t.Errorf("dupes %+v", groups)
					}
					unlock()
					res = s.status(t)
					wantWarnings(t, res.Warnings)
					if got := changesBelow(res, "in/sub"); !slices.Equal(got, wantBelow) {
						t.Errorf("once readable, status names %v, want %v", got, wantBelow)
					}
				})
			}
		}
	})
}

// TC-5: a snapshot that differs from main.idx below the place.
func TestSnapshotAgainstUnread(t *testing.T) {
	for _, partly := range []bool{false, true} {
		t.Run(fmt.Sprintf("partly listed=%v", partly), func(t *testing.T) {
			root, s := unreadSide(t, "local")
			snap, err := s.repo.Snapshots().Create(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, root, "in/a.txt", "other content")
			writeFile(t, root, "in/new.txt", "new")
			mustRemove(t, root, "in/sub/g.txt")
			writeFile(t, root, "out/new.txt", "new")
			s.apply(t)
			if partly {
				s.repo.(*localRepo).walker = &editedWalker{
					places: []string{"in"},
					drop:   func(p string) bool { return strings.HasPrefix(p, "in/") && p != "in/a.txt" },
				}
			} else {
				lock(t, filepath.Join(root, "in"), 0)
			}
			for _, refs := range [][2]string{{"snapshot:" + snap.ID, "fs-scan"}, {"fs-scan", "snapshot:" + snap.ID}} {
				res, err := s.repo.DiffRefs(t.Context(), DiffRefsRequest{Left: refs[0], Right: refs[1]})
				if err != nil {
					t.Fatal(err)
				}
				if got := changesBelow(res, "in"); len(got) > 0 {
					t.Errorf("%v names %v", refs, got)
				}
				if got := changesBelow(res, "out"); !slices.Equal(got, []string{"out/new.txt"}) {
					t.Errorf("%v names %v below out", refs, got)
				}
				wantWarnings(t, res.Warnings, "in")
			}
		})
	}
}

// Against main.idx, what was seen below an unread place is still reported.
func TestStatusOfPartlyReadDirectory(t *testing.T) {
	root, s := unreadSide(t, "local")
	writeFile(t, root, "in/a.txt", "other content")
	s.repo.(*localRepo).walker = &editedWalker{
		places: []string{"in"},
		drop:   func(p string) bool { return strings.HasPrefix(p, "in/") && p != "in/a.txt" },
	}
	res := s.status(t)
	if !slices.Equal(res.Modified, []string{"in/a.txt"}) || len(res.Deleted) > 0 {
		t.Errorf("modified %v, deleted %v; want in/a.txt modified", res.Modified, res.Deleted)
	}
	wantWarnings(t, res.Warnings, "in")
}

// editedWalker sends what a real walk finds less what drop names, and adds
// places to the list. With trickle it waits before each file, so that the
// comparison is most likely ahead; otherwise the whole walk is done before the
// first file is sent.
type editedWalker struct {
	localWalker
	places  []string
	drop    func(string) bool
	trickle bool
}

func (w *editedWalker) Walk(ctx context.Context, paths []string, sr *ScanRun, out chan<- *scannedPath) error {
	defer close(out)
	for _, p := range w.places {
		if err := sr.unread.add(p, placeSeen); err != nil {
			return err
		}
	}
	size := 1000
	if w.trickle {
		size = 0
	}
	in := make(chan *scannedPath, size)
	done := make(chan error, 1)
	go func() { done <- w.localWalker.Walk(ctx, paths, sr, in) }()
	if !w.trickle {
		if err := <-done; err != nil {
			return err
		}
		done <- nil
	}
	for sp := range in {
		if w.drop != nil && w.drop(sp.RelPath) {
			continue
		}
		if w.trickle {
			time.Sleep(2 * time.Millisecond)
		}
		out <- sp
	}
	return <-done
}

// TC-21.
func TestUnreadWhicheverRunsAhead(t *testing.T) {
	for _, c := range unreadCases {
		for _, trickle := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/trickle=%v", c.name, trickle), func(t *testing.T) {
				root, s := unreadSide(t, "local")
				// Sent before anything below c.dir, so before a look there fails.
				writeFile(t, root, c.dir+"-x", "sorts between a directory and its files")
				s.apply(t)
				before := entriesOf(t, s.ms.IndexFile)
				lock(t, filepath.Join(root, c.dir), c.mode)
				s.repo.(*localRepo).walker = &editedWalker{trickle: trickle}
				wantWarnings(t, s.apply(t).Warnings, c.dir)
				sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
			})
		}
	}
}

// --- what is gone -----------------------------------------------------------------

// TC-6.
func TestGoneIsNotUnread(t *testing.T) {
	root, s := unreadSide(t, "local")
	for _, link := range []string{"dangling", "loop"} {
		if err := os.Symlink("out/b.txt", filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, root, "dir/x", "x")
	s.apply(t)

	mustRemove(t, root, "in/a.txt", "in/sub", "dir", "dangling", "loop")
	writeFile(t, root, "dir", "now a file")
	for link, target := range map[string]string{"dangling": "nowhere", "loop": "loop"} {
		if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	res := s.status(t)
	wantWarnings(t, res.Warnings)
	want := []string{"dangling", "dir/x", "in/a.txt", "in/sub/g.txt", "in/sub/s.txt", "loop"}
	if !slices.Equal(res.Deleted, want) {
		t.Errorf("status names %v as deleted, want %v", res.Deleted, want)
	}
	wantWarnings(t, s.apply(t).Warnings)
	checkIndex(t, root, s.ms.IndexFile, []string{"dir", "out/b.txt"})
}

// onPath runs act when the walk asks about path, and drops nothing.
type onPath struct {
	path string
	act  func()
}

func (f *onPath) Evaluate(entry FilterEntry, _ *FilterContext) (bool, error) {
	if p, err := entry.RelativePath(); err == nil && p == f.path {
		f.act()
	}
	return false, nil
}
func (f *onPath) String() string { return "on path" }

// TC-7: a file that disappears after its directory was listed.
func TestFileDisappearsDuringScan(t *testing.T) {
	root, s := unreadSide(t, "local")
	s.repo.(*localRepo).scanIgnore = &onPath{"in/sub/g.txt", func() { mustRemove(t, root, "in/sub/s.txt") }}
	wantWarnings(t, s.apply(t).Warnings)
	checkIndex(t, root, s.ms.IndexFile, []string{"in/a.txt", "in/sub/g.txt", "out/b.txt"})
}

// A listing that breaks off gives the names it had, and the rest stays.
func TestPartialListing(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "in/a.txt", "a")
	writeFile(t, root, "in/b.txt", "b")
	withMS(t, root, func(ms *MetaStore) {
		entries, err := os.ReadDir(filepath.Join(root, "in"))
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			rel    string
			err    error
			places []string
			fails  bool
		}{
			{"in", nil, nil, false},
			{"in", syscall.EIO, []string{"in"}, false},
			{"in", syscall.ENOENT, nil, false},
			{".", syscall.EIO, nil, true},
			{".", syscall.ENOENT, nil, true},
		} {
			sr := ms.scanRun()
			queue, err := ms.enqueueDirChildren(sr, nil, filepath.Join(root, "in"), tc.rel, entries[:1], tc.err)
			if (err != nil) != tc.fails {
				t.Errorf("%s, %v: error %v", tc.rel, tc.err, err)
			}
			if !tc.fails && !slices.Equal(queue, []string{filepath.Join(root, "in/a.txt")}) {
				t.Errorf("%s, %v: queue %v", tc.rel, tc.err, queue)
			}
			if got := sr.unread.places(); !slices.Equal(got, tc.places) {
				t.Errorf("%s, %v: places %v, want %v", tc.rel, tc.err, got, tc.places)
			}
		}
	})
}

// --- the root ---------------------------------------------------------------------------

// TC-8.
func TestUnreadRootFails(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		breakRoot := map[string]func(t *testing.T, root string){
			"unreadable":     func(t *testing.T, root string) { lock(t, root, 0) },
			"listable only":  func(t *testing.T, root string) { lock(t, root, 0o444) },
			"enterable only": func(t *testing.T, root string) { lock(t, root, 0o111) },
			"missing": func(t *testing.T, root string) {
				if err := os.Rename(root, root+"-away"); err != nil {
					t.Fatal(err)
				}
			},
			"a file": func(t *testing.T, root string) {
				if err := os.Rename(root, root+"-away"); err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Dir(root), filepath.Base(root), "a file")
			},
		}
		for name, breaks := range breakRoot {
			for _, ignore := range []string{"", ".*", "*"} {
				t.Run(name+"/ignore "+ignore, func(t *testing.T) {
					root, s := unreadSide(t, kind)
					writeFile(t, root, "out/b.txt", "changed content")
					s.status(t)
					if ignore != "" {
						appendIgnore(t, s.ms.MetaDir, ignore)
						if err := s.ms.ignoreManager.Reload(); err != nil {
							t.Fatal(err)
						}
					}
					breaks(t, root)
					mainBefore, cacheBefore := readBytes(t, s.ms.IndexFile), readBytes(t, s.ms.CacheFile)
					if _, err := s.repo.Diff(t.Context(), DiffRequest{}); err == nil {
						t.Error("status succeeded")
					}
					for _, tmp := range cacheTempFiles(t, s.ms) {
						withMS(t, t.TempDir(), func(ms *MetaStore) {
							idx, err := ms.loadIndexShared(tmp)
							if err != nil {
								return // cut short, so it is not used
							}
							for _, ref := range idx.Refs {
								if e := ref.GetBinaryEntry(); e.IsDeleted() {
									t.Errorf("%s marks %s as deleted", filepath.Base(tmp), e.RelativePath())
								}
							}
						})
					}
					if _, err := s.repo.Apply(t.Context(), ApplyRequest{}); err == nil {
						t.Error("update succeeded")
					} else if want := fmt.Sprintf("cannot read the root of the repository %q", root); name == "enterable only" && !strings.Contains(err.Error(), want) {
						t.Errorf("update: %v; want %s", err, want)
					}
					_, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: []string{"in/a.txt"}})
					// Only the local walk can do without listing the root.
					if works := name == "enterable only" && kind == "local"; works != (err == nil) {
						t.Errorf("update in/a.txt: %v", err)
					} else if works {
						return
					}
					if string(readBytes(t, s.ms.IndexFile)) != string(mainBefore) || string(readBytes(t, s.ms.CacheFile)) != string(cacheBefore) {
						t.Error("an index file changed")
					}
				})
			}
		}
	})
}

// --- symlinks to directories ---------------------------------------------------------------

// TC-13: each step of a chain is judged by where the kernel goes.
func TestLinkChains(t *testing.T) {
	for _, linkedRoot := range []bool{false, true} {
		for _, mode := range []string{"internal", "internal,strict"} {
			t.Run(fmt.Sprintf("linked root=%v/%s", linkedRoot, mode), func(t *testing.T) {
				base := realPath(t, t.TempDir())
				root := filepath.Join(base, "real/root")
				outside := filepath.Join(base, "outside")
				writeFile(t, root, "d/z/f", "z")
				writeFile(t, root, "d/e/plain", "e")
				writeFile(t, outside, "y/f", "outside")
				if linkedRoot {
					if err := os.Symlink(root, filepath.Join(base, "link")); err != nil {
						t.Fatal(err)
					}
					root = filepath.Join(base, "link")
				}
				for name, target := range map[string]string{
					"l":         "d/e",
					"d/e/k":     "../z",
					"cleaned":   "l/../z",
					"s":         outside,
					"leaves":    "s/y",
					"loopchain": "d/e/k",
					"absolute":  filepath.Join(root, "d/z"),
				} {
					if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
						t.Fatal(err)
					}
				}
				ms := NewMetaStore(root, t.TempDir())
				defer func() { _ = ms.Close() }()
				sr := ms.scanRun()
				if _, err := runUpdateCollecting(t.Context(), ms, sr, map[string]string{"symlinks": mode}, nil); err != nil {
					t.Fatal(err)
				}
				wantWarnings(t, sr.warnings())
				want := []string{
					"absolute/f", "cleaned/f", "d/e/k/f", "d/e/plain", "d/z/f",
					"l/k/f", "l/plain", "loopchain/f",
				}
				if got := sortedPaths(entriesOf(t, ms.IndexFile)); !slices.Equal(got, want) {
					t.Errorf("recorded %v, want %v", got, want)
				}
			})
		}
	}
}

// A chain whose check fails leaves open whether the link is to be followed.
func TestLinkChainThatCannotBeChecked(t *testing.T) {
	root, s := unreadSide(t, "local")
	outside := t.TempDir()
	writeFile(t, outside, "d/f", "f")
	if err := os.Symlink(filepath.Join(outside, "d"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	follow := ApplyRequest{Options: Options{Symlinks: "external"}}
	if _, err := s.repo.Apply(t.Context(), follow); err != nil {
		t.Fatal(err)
	}
	before := entriesOf(t, s.ms.IndexFile)
	if before["link/f"] == "" {
		t.Fatal("fixture: the link was not followed")
	}
	lock(t, outside, 0)
	res, err := s.repo.Apply(t.Context(), follow)
	if err != nil {
		t.Fatal(err)
	}
	sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
	wantWarnings(t, res.Warnings, "link")
}
