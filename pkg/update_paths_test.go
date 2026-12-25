//go:build linux

package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// The TC numbers are those of task 42.

// --- fixtures ---------------------------------------------------------------

// baseFiles is the content of the base tree, in index order.
var baseFiles = []string{"c.txt", "in.txt", "in/a.txt", "in/sub/d.txt", "in2/b.txt"}

func writeBaseTree(t *testing.T, root string) {
	t.Helper()
	for _, rel := range baseFiles {
		writeFile(t, root, rel, "base "+rel)
	}
}

func baseRepo(t *testing.T) (root string, ms *MetaStore) {
	t.Helper()
	root = t.TempDir()
	writeBaseTree(t, root)
	mustUpdate(t, root)
	return root, NewMetaStore(root, root)
}

// entriesOf reads an index back as path -> serialised entry, and fails unless
// it is in path order without repeats. A missing index is empty.
func entriesOf(t *testing.T, path string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return out
	}
	withMS(t, t.TempDir(), func(ms *MetaStore) {
		idx, err := ms.loadIndexShared(path)
		if err != nil {
			t.Fatalf("load %s: %v", path, err)
		}
		prev := ""
		for _, ref := range idx.Refs {
			b, err := NewEntrySerialiser().Serialise(NewBESkiplistEntry(ref, nil))
			if err != nil {
				t.Fatal(err)
			}
			rel := strings.Clone(ref.GetBinaryEntry().RelativePath())
			if rel <= prev {
				t.Errorf("%s: %q comes after %q", filepath.Base(path), rel, prev)
			}
			prev = rel
			out[rel] = string(b)
		}
	})
	return out
}

func sortedPaths(m map[string]string) []string {
	return slices.Sorted(maps.Keys(m))
}

// wrongMark returns entry as a deletion mark with another hash.
func wrongMark(entry string) []byte {
	mark := []byte(entry)
	e := (*binaryEntry)(ptrAt(mark, 0))
	e.Hash[0] ^= 0xff
	e.SetDeleted()
	return mark
}

// without returns m less the named paths.
func without(m map[string]string, drop ...string) map[string]string {
	out := map[string]string{}
	for p, b := range m {
		if !slices.Contains(drop, p) {
			out[p] = b
		}
	}
	return out
}

// sameEntries compares two indexes entry by entry, and names the differences.
func sameEntries(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	if g, w := sortedPaths(got), sortedPaths(want); !slices.Equal(g, w) {
		t.Errorf("%s holds %v, want %v", what, g, w)
	}
	for p, b := range want {
		if g, ok := got[p]; ok && g != b {
			t.Errorf("%s: the entry of %s changed", what, p)
		}
	}
}

// updatePathsOf runs one update in a MetaStore of its own.
func updatePathsOf(t *testing.T, root string, flags map[string]string, paths ...string) (RepoStats, *changeCollector, error) {
	t.Helper()
	var stats RepoStats
	var err error
	coll := newCollector()
	withMS(t, root, func(ms *MetaStore) {
		stats, err = runUpdateCollecting(t.Context(), ms, ms.scanRun(), flags, coll, paths...)
		coll = cloneCollector(coll)
	})
	return stats, coll, err
}

func mustUpdatePaths(t *testing.T, root string, paths ...string) (RepoStats, *changeCollector) {
	t.Helper()
	stats, coll, err := updatePathsOf(t, root, nil, paths...)
	if err != nil {
		t.Fatalf("update %q: %v", paths, err)
	}
	return stats, coll
}

func appendIgnore(t *testing.T, metaDir, line string) {
	t.Helper()
	path := filepath.Join(metaDir, "ignore")
	b, err := os.ReadFile(path) //nolint:gosec // G304: test temp file
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, "\n"+line+"\n"...), 0o600); err != nil {
		t.Fatal(err)
	}
}

func mustRemove(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if err := os.RemoveAll(filepath.Join(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
}

// recordHashes returns a function that gives the files hashed so far, sorted.
func recordHashes(t *testing.T) func() []string {
	t.Helper()
	var mu sync.Mutex
	hashed := []string{}
	withHashPreReadHook(t, func(rel string) {
		mu.Lock()
		defer mu.Unlock()
		hashed = append(hashed, rel)
	})
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := slices.Clone(hashed)
		slices.Sort(out)
		return out
	}
}

// recordingDriver notes the requests of a remote repository, and lets a test
// change the scan reply.
type recordingDriver struct {
	WireDriver
	mu     sync.Mutex
	scans  []ScanRequest
	hashed []string
	edit   func([]FileMeta) []FileMeta

	editReply func(*ScanResponse)
	onHash    func(context.Context, HashRequest) (*HashResponse, error) // in place of the driver; calls come one at a time
	hashMu    sync.Mutex
}

func (d *recordingDriver) ScanMetadata(ctx context.Context, req ScanRequest) (*ScanResponse, error) {
	resp, err := d.WireDriver.ScanMetadata(ctx, req)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.scans = append(d.scans, req)
	if err == nil && d.edit != nil {
		resp.Files = d.edit(resp.Files)
	}
	if err == nil && d.editReply != nil {
		d.editReply(resp)
	}
	return resp, err
}

func (d *recordingDriver) HashFiles(ctx context.Context, req HashRequest) (*HashResponse, error) {
	d.mu.Lock()
	d.hashed = append(d.hashed, req.Paths...)
	d.mu.Unlock()
	if d.onHash != nil {
		d.hashMu.Lock()
		defer d.hashMu.Unlock()
		return d.onHash(ctx, req)
	}
	return d.WireDriver.HashFiles(ctx, req)
}

func (d *recordingDriver) reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.scans, d.hashed = nil, nil
}

// side is one kind of repository over the same tree.
type side struct {
	repo   Repo
	ms     *MetaStore
	driver *recordingDriver // nil for a local repository
}

func (s *side) apply(t *testing.T, paths ...string) *UpdateResult {
	t.Helper()
	res, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: paths})
	if err != nil {
		t.Fatalf("update %q: %v", paths, err)
	}
	return res
}

var remoteKinds = []string{"wire", "shell"}

func openSide(t *testing.T, kind, root string) *side {
	t.Helper()
	if kind == "local" {
		ms := NewMetaStore(root, root)
		repo := newLocalRepo(ms)
		t.Cleanup(func() { _ = repo.Close() })
		return &side{repo: repo, ms: ms}
	}
	uri := RepoURI{Scheme: "ssh", Host: "fixture", Path: root}
	if kind == "shell" {
		requireShellFixture(t)
		uri.Transport = TransportShell
	}
	meta := filepath.Join(t.TempDir(), "audit.dcfh")
	bootstrap, err := createWireRepo(t.Context(), meta, uri)
	if err != nil {
		t.Fatal(err)
	}
	if err := bootstrap.Close(); err != nil {
		t.Fatal(err)
	}
	var repo *wireRepo
	if kind == "shell" {
		ms, err := OpenMetaStore("", meta)
		if err != nil {
			t.Fatal(err)
		}
		repo = newWireRepoWithClient(ms, uri, &shellClient{uri: uri, runner: localShRunner()})
	} else {
		repo = newInProcessWireRepo(t, root, meta, uri)
	}
	driver := &recordingDriver{WireDriver: repo.session.client}
	repo.session.client = driver
	t.Cleanup(func() { _ = repo.Close() })
	return &side{repo: repo, ms: repo.ms, driver: driver}
}

// --- outside the paths --------------------------------------------------------

// TC-1: entries outside the path stay as they are, and status still names the
// changes there.
func TestUpdatePathKeepsOutside(t *testing.T) {
	for _, withStatus := range []bool{false, true} {
		t.Run(fmt.Sprintf("status before=%v", withStatus), func(t *testing.T) {
			root, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			before := entriesOf(t, ms.IndexFile)
			writeFile(t, root, "c.txt", "changed outside")
			mustRemove(t, root, "in2/b.txt")
			writeFile(t, root, "new.txt", "new outside")
			appendIgnore(t, ms.MetaDir, "/in.txt")
			writeFile(t, root, "in/a.txt", "changed inside")
			if withStatus {
				statusOf(t, root)
			}

			stats, _ := mustUpdatePaths(t, root, "in")

			after := entriesOf(t, ms.IndexFile)
			sameEntries(t, "main.idx outside", without(after, "in/a.txt"), without(before, "in/a.txt"))
			if after["in/a.txt"] == before["in/a.txt"] {
				t.Error("in/a.txt was not updated")
			}
			count, size, err := ms.Stats()
			if err != nil {
				t.Fatal(err)
			}
			if got := (RepoStats{count, size}); stats != got {
				t.Errorf("totals %+v, the file holds %+v", stats, got)
			}
			res, _ := statusOf(t, root)
			got := [][]string{res.Modified, res.Added, res.Deleted}
			if want := [][]string{{"c.txt"}, {"new.txt"}, {"in.txt", "in2/b.txt"}}; !reflect.DeepEqual(got, want) {
				t.Errorf("status afterwards %v, want %v", got, want)
			}
		})
	}
}

// TC-12: a path that names nothing changes nothing.
func TestUpdatePathNamesNothing(t *testing.T) {
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	before := entriesOf(t, ms.IndexFile)
	mustUpdatePaths(t, root, "nothere")
	sameEntries(t, "main.idx", entriesOf(t, ms.IndexFile), before)
}

// --- files that come back -------------------------------------------------------

// TC-2: a file that was gone when status ran, and is back, is recorded.
func TestUpdateFileThatComesBack(t *testing.T) {
	for _, paths := range [][]string{nil, {"in"}} {
		for _, moved := range []bool{false, true} {
			t.Run(fmt.Sprintf("paths=%v/moved=%v", paths, moved), func(t *testing.T) {
				root, ms := baseRepo(t)
				defer func() { _ = ms.Close() }()
				file, away := filepath.Join(root, "in/a.txt"), filepath.Join(t.TempDir(), "a")
				if err := os.Rename(file, away); err != nil {
					t.Fatal(err)
				}
				statusOf(t, root)
				if moved {
					if err := os.Rename(away, file); err != nil {
						t.Fatal(err)
					}
				} else {
					writeFile(t, root, "in/a.txt", "created again")
				}
				mustUpdatePaths(t, root, paths...)
				checkIndex(t, root, ms.IndexFile, baseFiles)
			})
		}
	}
}

// TC-3: a deletion mark for a file on disk, with its metadata and a wrong
// hash, is neither believed nor used as a hash.
func TestDeletionMarkForExistingFile(t *testing.T) {
	const file = "in/a.txt"
	for _, markIn := range []string{"cache", "main"} {
		t.Run(markIn, func(t *testing.T) {
			root, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			good := entriesOf(t, ms.IndexFile)
			mark := wrongMark(good[file])
			rewriteIndex(t, root, ms.IndexFile, func(entries [][]byte) [][]byte {
				i := slices.IndexFunc(entries, func(b []byte) bool { return string(b) == good[file] })
				if markIn == "main" {
					entries[i] = mark
					return entries
				}
				writeIdx(t, ms, ms.CacheFile, [][]byte{mark})
				return slices.Delete(entries, i, i+1)
			})

			res, _ := statusOf(t, root)
			if !slices.Equal(res.Added, []string{file}) || len(res.Deleted)+len(res.Modified) > 0 {
				t.Errorf("status %+v, want only %s, as added", res, file)
			}
			if got := entriesOf(t, ms.CacheFile)[file]; got != good[file] {
				t.Error("cache.idx does not hold the file with its own hash and without the mark")
			}
			mustUpdate(t, root)
			sameEntries(t, "main.idx", entriesOf(t, ms.IndexFile), good)
		})
	}
}

// The same, without a status between: update meets the mark itself.
func TestUpdateMeetsDeletionMark(t *testing.T) {
	const file = "in/a.txt"
	for _, paths := range [][]string{nil, {"in"}} {
		root, ms := baseRepo(t)
		good := entriesOf(t, ms.IndexFile)
		mark := wrongMark(good[file])
		rewriteIndex(t, root, ms.IndexFile, func(entries [][]byte) [][]byte {
			writeIdx(t, ms, ms.CacheFile, [][]byte{mark})
			return slices.DeleteFunc(entries, func(b []byte) bool { return string(b) == good[file] })
		})
		mustUpdatePaths(t, root, paths...)
		sameEntries(t, fmt.Sprintf("main.idx after update %v", paths), entriesOf(t, ms.IndexFile), good)
		_ = ms.Close()
	}
}

// --- inside the paths -------------------------------------------------------------

// TC-4: inside the path, what is not on disk goes, and nothing else.
func TestUpdatePathDropsWhatIsGone(t *testing.T) {
	for _, kind := range append([]string{"local"}, remoteKinds...) {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			writeBaseTree(t, root)
			s := openSide(t, kind, root)
			s.apply(t)
			want := entriesOf(t, s.ms.IndexFile)
			mustRemove(t, root, "in/a.txt", "in/sub")
			appendIgnore(t, s.ms.MetaDir, "/in2/b.txt")
			if err := s.ms.ignoreManager.Reload(); err != nil {
				t.Fatal(err)
			}
			for _, step := range []struct {
				path string
				gone []string
			}{
				{"in/a.txt", []string{"in/a.txt"}},
				{"in/sub", []string{"in/sub", "in/sub/d.txt"}},
				{"in2", []string{"in2/b.txt"}},
			} {
				s.apply(t, step.path)
				want = without(want, step.gone...)
				sameEntries(t, "main.idx after "+step.path, entriesOf(t, s.ms.IndexFile), want)
			}
		})
	}
}

// TC-5: a path that a scan of the whole repository does not reach records
// nothing.
func TestUpdatePathNotReached(t *testing.T) {
	setup := func(t *testing.T) string {
		root, outside := t.TempDir(), t.TempDir()
		writeBaseTree(t, root)
		writeFile(t, outside, "x", "outside the repository")
		if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
		return root
	}
	for _, kind := range append([]string{"local"}, remoteKinds...) {
		t.Run(kind, func(t *testing.T) {
			s := openSide(t, kind, setup(t))
			s.apply(t)
			before := entriesOf(t, s.ms.IndexFile)
			paths := []string{"link/x"}
			if kind == "local" {
				paths = append(paths, ".dcfh/config")
			}
			for _, p := range paths {
				s.apply(t, p)
				sameEntries(t, "main.idx after "+p, entriesOf(t, s.ms.IndexFile), before)
			}
		})
	}
	t.Run("followed", func(t *testing.T) {
		root := setup(t)
		mustUpdate(t, root)
		if _, _, err := updatePathsOf(t, root, map[string]string{"symlinks": "all"}, "link/x"); err != nil {
			t.Fatal(err)
		}
		withMS(t, root, func(ms *MetaStore) {
			if _, ok := entriesOf(t, ms.IndexFile)["link/x"]; !ok {
				t.Error("link/x was not recorded with --symlinks all")
			}
		})
	})
}

// TC-6: the change list is the difference from the old main.idx, whether or
// not a status ran before.
func TestUpdateChangeList(t *testing.T) {
	cases := []struct {
		paths                    []string
		added, modified, deleted []string
	}{
		{nil, []string{"in/new.txt", "new.txt"}, []string{"c.txt", "in/a.txt"}, []string{"in/sub/d.txt", "in2/b.txt"}},
		{[]string{"in"}, []string{"in/new.txt"}, []string{"in/a.txt"}, []string{"in/sub/d.txt"}},
	}
	for _, tc := range cases {
		for _, withStatus := range []bool{false, true} {
			t.Run(fmt.Sprintf("paths=%v/status=%v", tc.paths, withStatus), func(t *testing.T) {
				root, ms := baseRepo(t)
				_ = ms.Close()
				writeFile(t, root, "new.txt", "new")
				writeFile(t, root, "in/new.txt", "new inside")
				writeFile(t, root, "c.txt", "changed content")
				mustRemove(t, root, "in/sub/d.txt", "in2/b.txt")
				touched := filepath.Join(root, "in/a.txt")
				st, err := os.Stat(touched)
				if err != nil {
					t.Fatal(err)
				}
				later := st.ModTime().Add(1e9)
				if err := os.Chtimes(touched, later, later); err != nil {
					t.Fatal(err)
				}
				if withStatus {
					statusOf(t, root)
				}
				_, coll := mustUpdatePaths(t, root, tc.paths...)
				got := [][]string{coll.added, coll.modified, coll.deleted}
				if want := [][]string{tc.added, tc.modified, tc.deleted}; !reflect.DeepEqual(got, want) {
					t.Errorf("change list %v, want %v", got, want)
				}
			})
		}
	}
}

// --- the path arguments -------------------------------------------------------------

// TC-7: every way to write a path updates the files that it names, and hashes
// no other.
func TestUpdatePathSpellings(t *testing.T) {
	inside := []string{"in/a.txt", "in/sub/d.txt"}
	withTxt := []string{"in.txt", "in/a.txt", "in/sub/d.txt"}
	cases := []struct {
		args []string // "/" stands for the root of the repository
		want []string
	}{
		{[]string{"in"}, inside},
		{[]string{"in/"}, inside},
		{[]string{"./in"}, inside},
		{[]string{"in2/../in"}, inside},
		{[]string{"/in"}, inside},
		{[]string{"in", "in.txt"}, withTxt},
		{[]string{"in.txt", "in"}, withTxt},
		{[]string{"in", "in"}, inside},
		{[]string{"in", "in/sub"}, inside},
		{[]string{"in/sub", "in"}, inside},
		{[]string{"in/a.txt", "in/sub"}, inside},
		{[]string{"in/sub"}, []string{"in/sub/d.txt"}},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			root, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			before := entriesOf(t, ms.IndexFile)
			for _, rel := range baseFiles {
				writeFile(t, root, rel, "changed content of "+rel)
			}
			args := slices.Clone(tc.args)
			for i, a := range args {
				if strings.HasPrefix(a, "/") {
					args[i] = root + a
				}
			}
			hashed := recordHashes(t)
			mustUpdatePaths(t, root, args...)

			if got := hashed(); !slices.Equal(got, tc.want) {
				t.Errorf("hashed %v, want %v", got, tc.want)
			}
			after := entriesOf(t, ms.IndexFile)
			sameEntries(t, "main.idx outside", without(after, tc.want...), without(before, tc.want...))
			for _, p := range tc.want {
				if after[p] == "" || after[p] == before[p] {
					t.Errorf("%s was not updated", p)
				}
			}
		})
	}
}

// TC-7: a path that names the root is the same as no path.
func TestUpdatePathNamesRoot(t *testing.T) {
	for _, args := range [][]string{{"."}, {"/"}, {"in", "./"}, {"in/.."}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			root, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			writeFile(t, root, "c.txt", "changed content")
			mustRemove(t, root, "in/a.txt")
			statusOf(t, root)
			if args[0] == "/" {
				args = []string{root}
			}
			mustUpdatePaths(t, root, args...)
			checkIndex(t, root, ms.IndexFile, []string{"c.txt", "in.txt", "in/sub/d.txt", "in2/b.txt"})
			if _, err := os.Stat(ms.CacheFile); !os.IsNotExist(err) {
				t.Error("cache.idx is still there")
			}
		})
	}
}

// TC-8, TC-17, TC-23: a remote repository reads the paths in the same way,
// gets one request without them, and hashes nothing outside. What it reports
// from outside changes nothing.
func TestRemoteUpdatePaths(t *testing.T) {
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			writeBaseTree(t, root)
			s := openSide(t, kind, root)
			s.apply(t)
			before := entriesOf(t, s.ms.IndexFile)
			for _, rel := range baseFiles {
				writeFile(t, root, rel, "changed content of "+rel)
			}
			writeFile(t, root, "new.txt", "new outside")
			s.driver.reset()
			s.apply(t, "in", root+"/in2")

			want := []string{"in/a.txt", "in/sub/d.txt", "in2/b.txt"}
			after := entriesOf(t, s.ms.IndexFile)
			sameEntries(t, "main.idx outside", without(after, want...), without(before, want...))
			for _, p := range want {
				if after[p] == "" || after[p] == before[p] {
					t.Errorf("%s was not updated", p)
				}
			}
			slices.Sort(s.driver.hashed)
			if !slices.Equal(s.driver.hashed, want) {
				t.Errorf("hashed %v, want %v", s.driver.hashed, want)
			}
			if len(s.driver.scans) != 1 || len(s.driver.scans[0].Paths) != 0 {
				t.Errorf("scan requests %+v, want one without paths", s.driver.scans)
			}
		})
	}
}

// TC-9: a path that names no place in the repository is refused before
// anything changes.
func TestUpdateRefusesPaths(t *testing.T) {
	for _, kind := range append([]string{"local"}, remoteKinds...) {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			writeBaseTree(t, root)
			s := openSide(t, kind, root)
			s.apply(t)
			writeFile(t, root, "c.txt", "changed content")
			outside := t.TempDir()
			writeFile(t, outside, "x", "x")
			bad := []string{"", "..", "../x", "in/../../x", outside + "/x"}
			if kind == "local" {
				link := filepath.Join(outside, "link")
				if err := os.Symlink(root, link); err != nil {
					t.Fatal(err)
				}
				bad = append(bad, link+"/in")
			}
			before := snapMeta(t, s.ms.MetaDir)
			for _, arg := range bad {
				for _, paths := range [][]string{{arg}, {".", arg}, {arg, "in"}} {
					_, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: paths})
					if err == nil {
						t.Errorf("update %q succeeded", paths)
						continue
					}
					if !strings.Contains(err.Error(), fmt.Sprintf("%q", arg)) || !strings.Contains(err.Error(), s.ms.RootDir) {
						t.Errorf("update %q: %q does not name the argument and the root", paths, err)
					}
				}
			}
			if after := snapMeta(t, s.ms.MetaDir); !reflect.DeepEqual(after, before) {
				t.Error("a refused path changed the meta directory")
			}
		})
	}
}

// --- cost -----------------------------------------------------------------------------

// TC-13: an update right after a status hashes nothing.
func TestUpdateAfterStatusHashesNothing(t *testing.T) {
	for _, paths := range [][]string{nil, {"in"}} {
		root, ms := baseRepo(t)
		_ = ms.Close()
		for _, rel := range baseFiles {
			writeFile(t, root, rel, "changed content of "+rel)
		}
		writeFile(t, root, "in/new.txt", "new")
		statusOf(t, root)
		hashed := recordHashes(t)
		mustUpdatePaths(t, root, paths...)
		if got := hashed(); len(got) > 0 {
			t.Errorf("update %v hashed %v", paths, got)
		}
	}
}

// statRecorder is an --ignore filter that drops nothing, and notes each path
// below the root that the walk gave a stat.
type statRecorder struct{ paths []string }

func (r *statRecorder) Evaluate(entry FilterEntry, _ *FilterContext) (bool, error) {
	p, err := entry.RelativePath()
	r.paths = append(r.paths, p)
	return false, err
}
func (r *statRecorder) String() string { return "stat recorder" }

// TC-23: the walk looks at the way to the path and what is below it only.
func TestUpdatePathWalkIsLimited(t *testing.T) {
	cases := []struct{ args, want []string }{
		{[]string{"in/sub"}, []string{"in", "in/sub", "in/sub/d.txt"}},
		{[]string{"in/sub", "in.txt", "in/sub/d.txt"}, []string{"in", "in.txt", "in/sub", "in/sub/d.txt"}},
		{nil, []string{".dcfh", "c.txt", "in", "in.txt", "in/a.txt", "in/sub", "in/sub/d.txt", "in2", "in2/b.txt"}},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			_, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			rec := &statRecorder{}
			sr := ms.scanRun()
			sr.ScanIgnore = rec
			if _, err := runUpdateCollecting(t.Context(), ms, sr, nil, nil, tc.args...); err != nil {
				t.Fatal(err)
			}
			slices.Sort(rec.paths)
			if !slices.Equal(rec.paths, tc.want) {
				t.Errorf("looked at %v, want %v", rec.paths, tc.want)
			}
		})
	}
}

// A size filter judges files, and not the directories around them, whether
// they are reached by name or through a link.
func TestSizeFilterSparesDirectories(t *testing.T) {
	const limit = 1 << 20 // more than any directory here
	files := []string{"c.txt", "in/a.txt", "link/x"}
	for _, tc := range []struct{ paths, want []string }{
		{nil, []string{"in/a.txt", "link/x"}},
		{[]string{"in/a.txt"}, files},
		{[]string{"link/x"}, files},
	} {
		t.Run(fmt.Sprintf("paths=%v", tc.paths), func(t *testing.T) {
			root, target := t.TempDir(), t.TempDir()
			writeFile(t, root, "c.txt", "small")
			writeFile(t, root, "in/a.txt", strings.Repeat("a", limit+1))
			writeFile(t, target, "x", strings.Repeat("x", limit+1))
			if err := os.Symlink(target, filepath.Join(root, "link")); err != nil {
				t.Fatal(err)
			}
			follow := map[string]string{"symlinks": "all"}
			if _, _, err := updatePathsOf(t, root, follow); err != nil {
				t.Fatal(err)
			}
			withMS(t, root, func(ms *MetaStore) {
				sr := ms.scanRun()
				sr.ScanIgnore = &MaxSizeTest{Max: limit}
				if _, err := runUpdateCollecting(t.Context(), ms, sr, follow, nil, tc.paths...); err != nil {
					t.Fatal(err)
				}
				checkIndex(t, root, ms.IndexFile, tc.want)
			})
		})
	}
}

// Several --ignore segments are joined with OR. One that cannot judge a
// directory does not keep the next from skipping it by name.
func TestSizeFilterBeforeNameFilter(t *testing.T) {
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	size := int64(1 << 30)
	ignore, err := BuildScanIgnore([]FilterOptions{{MinSize: &size}, {Names: []string{"in"}}})
	if err != nil {
		t.Fatal(err)
	}
	sr := ms.scanRun()
	sr.ScanIgnore = ignore
	if _, err := runUpdateCollecting(t.Context(), ms, sr, nil, nil); err != nil {
		t.Fatal(err)
	}
	checkIndex(t, root, ms.IndexFile, []string{"c.txt", "in.txt", "in2/b.txt"})
}

// A root that is a symlink, as an external meta directory can name, is followed
// whatever --symlinks says.
func TestUpdateWithSymlinkedRoot(t *testing.T) {
	for _, paths := range [][]string{nil, {"in"}} {
		t.Run(fmt.Sprintf("paths=%v", paths), func(t *testing.T) {
			root := t.TempDir()
			writeBaseTree(t, root)
			ms := NewMetaStore(root, t.TempDir())
			defer func() { _ = ms.Close() }()
			if _, err := runUpdateCollecting(t.Context(), ms, ms.scanRun(), nil, nil); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(root, link); err != nil {
				t.Fatal(err)
			}
			ms.RootDir = link
			if _, err := runUpdateCollecting(t.Context(), ms, ms.scanRun(), nil, nil, paths...); err != nil {
				t.Fatal(err)
			}
			checkIndex(t, root, ms.IndexFile, baseFiles)
		})
	}
}

// TC-24: a directory above the path that can be entered but not listed does
// not make the files below look deleted.
func TestUpdatePathParentNotListable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can list every directory")
	}
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	writeFile(t, root, "in/sub/d.txt", "changed content")
	parent := filepath.Join(root, "in")
	if err := os.Chmod(parent, 0o311); err != nil { //nolint:gosec // G302: the mode under test
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) }) //nolint:gosec // G302: test temp dir
	mustUpdatePaths(t, root, "in/a.txt", "in/sub")
	checkIndex(t, root, ms.IndexFile, baseFiles)
}

// --- the cache --------------------------------------------------------------------------

// TC-22: the cache keeps its entries outside the path, and none inside,
// without a scan.
func TestUpdatePathCarriesCacheOver(t *testing.T) {
	for _, run := range []string{"cache.idx", "timestamped", "no status"} {
		t.Run(run, func(t *testing.T) {
			root, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			writeFile(t, root, "c.txt", "changed outside")
			writeFile(t, root, "new.txt", "new outside")
			writeFile(t, root, "in/a.txt", "same content")
			writeFile(t, root, "in/new.txt", "same content")
			mustRemove(t, root, "in2/b.txt", "in/sub/d.txt")
			want := map[string]string{}
			if run != "no status" {
				statusOf(t, root)
				all := entriesOf(t, ms.CacheFile)
				want = without(all, "in/a.txt", "in/new.txt", "in/sub/d.txt")
				if got := sortedPaths(want); !slices.Equal(got, []string{"c.txt", "in2/b.txt", "new.txt"}) {
					t.Fatalf("fixture: the cache holds %v outside", got)
				}
			}
			if run == "timestamped" {
				if err := os.Rename(ms.CacheFile, filepath.Join(ms.MetaDir, "cache-20200101T000000Z.idx")); err != nil {
					t.Fatal(err)
				}
			}

			hashed := recordHashes(t)
			mustUpdatePaths(t, root, "in")

			var wantHashed []string
			if run == "no status" {
				wantHashed = []string{"in/a.txt", "in/new.txt"}
			}
			if got := hashed(); !slices.Equal(got, wantHashed) {
				t.Errorf("hashed %v, want %v", got, wantHashed)
			}
			sameEntries(t, "cache.idx", entriesOf(t, ms.CacheFile), want)
			noTemps(t, ms)
			withMS(t, root, func(ms *MetaStore) {
				groups, err := runFindDuplicates(t.Context(), ms, ms.scanRun(), nil, DupeFilter{})
				if err != nil {
					t.Fatal(err)
				}
				if len(groups) != 1 || !slices.Equal(groups[0].Files, []string{"in/a.txt", "in/new.txt"}) {
					t.Errorf("dupes %+v, want the two files inside", groups)
				}
			})
			res, _ := statusOf(t, root)
			got := [][]string{res.Modified, res.Added, res.Deleted}
			if want := [][]string{{"c.txt"}, {"new.txt"}, {"in2/b.txt"}}; !reflect.DeepEqual(got, want) {
				t.Errorf("status afterwards %v, want %v", got, want)
			}
		})
	}
}

// TC-25: a damaged cache.idx is dropped with a warning, unless the update
// fails.
func TestUpdatePathDropsDamagedCache(t *testing.T) {
	for _, c := range corruptions {
		t.Run(c.name, func(t *testing.T) {
			root, ms := baseRepo(t)
			writeFile(t, root, "in/a.txt", "changed content")
			writeFile(t, root, "c.txt", "changed outside")
			statusOf(t, root)
			corruptAt(t, ms.CacheFile, c.fn)
			before := entriesOf(t, ms.IndexFile)

			res, err := newLocalRepo(ms).Apply(t.Context(), ApplyRequest{Paths: []string{"in"}})
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], ms.CacheFile) {
				t.Errorf("warnings %q, want one that names %s", res.Warnings, ms.CacheFile)
			}
			after := entriesOf(t, ms.IndexFile)
			sameEntries(t, "main.idx outside", without(after, "in/a.txt"), without(before, "in/a.txt"))
			if after["in/a.txt"] == before["in/a.txt"] {
				t.Error("in/a.txt was not updated")
			}
			if count, size, _ := ms.Stats(); res.FileCount != count || res.TotalSize != size {
				t.Errorf("totals %d, %d; the file holds %d, %d", res.FileCount, res.TotalSize, count, size)
			}
			if st, _ := statusOf(t, root); !slices.Equal(st.Modified, []string{"c.txt"}) {
				t.Errorf("status afterwards %+v", st)
			}
			_ = ms.Close()

			corruptAt(t, ms.CacheFile, c.fn)
			corruptAt(t, ms.IndexFile, c.fn)
			damaged := readBytes(t, ms.CacheFile)
			if _, _, err := updatePathsOf(t, root, nil, "in"); err == nil {
				t.Error("the update succeeded on a damaged main.idx")
			}
			if string(readBytes(t, ms.CacheFile)) != string(damaged) {
				t.Error("a failed update replaced the damaged cache.idx")
			}
		})
	}
}

// TC-21: without a main.idx, an update with a path starts from an empty one.
func TestUpdatePathWithoutMainIndex(t *testing.T) {
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	if err := os.Remove(ms.IndexFile); err != nil {
		t.Fatal(err)
	}
	mustUpdatePaths(t, root, "in")
	checkIndex(t, root, ms.IndexFile, []string{"in/a.txt", "in/sub/d.txt"})
}

// TC-20: a fault after main.idx is replaced is reported, leaves the complete
// new main.idx, and the next status is right.
func TestPathUpdateFailsAfterReplacement(t *testing.T) {
	for _, fault := range []string{"cancelled", "rename"} {
		t.Run(fault, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "d/a.txt", "alpha")
			writeFile(t, root, "out.txt", "outside")
			mustUpdate(t, root)
			writeFile(t, root, "d/b.txt", "bravo")
			writeFile(t, root, "out2.txt", "outside, too")
			mustRefresh(t, root)
			meta := NewMetaStore(root, root).MetaDir
			snap := snapMeta(t, meta)

			mustUpdatePaths(t, root, "d")
			wantRes, wantCache := statusOf(t, root)

			restoreMeta(t, meta, snap)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			withMS(t, root, func(ms *MetaStore) {
				swapFn(t, &fsRename, func(from, to string) error {
					if to == ms.CacheFile && fault == "rename" {
						return errInjected
					}
					err := os.Rename(from, to)
					if to == ms.IndexFile && fault == "cancelled" {
						cancel()
					}
					return err
				})
				want := errInjected
				if fault == "cancelled" {
					want = context.Canceled
				}
				if _, err := runUpdateCollecting(ctx, ms, ms.scanRun(), nil, nil, "d"); !errors.Is(err, want) {
					t.Fatalf("error %v, want %v", err, want)
				}
				noTemps(t, ms)
				checkIndex(t, root, ms.IndexFile, []string{"d/a.txt", "d/b.txt", "out.txt"})
			})
			fsRename = os.Rename
			gotRes, gotCache := statusOf(t, root)
			if !reflect.DeepEqual(gotRes, wantRes) {
				t.Errorf("status %+v, without the fault %+v", gotRes, wantRes)
			}
			if gotCache != wantCache {
				t.Error("cache.idx differs from a run without the fault")
			}
		})
	}
}

// --- the remote reply ---------------------------------------------------------------------

// TC-17: a reply with a bad name fails the update, and main.idx stays.
func TestUpdateRefusesBadReply(t *testing.T) {
	root := t.TempDir()
	writeBaseTree(t, root)
	s := openSide(t, "wire", root)
	s.apply(t)
	before := readBytes(t, s.ms.IndexFile)
	s.driver.edit = func(files []FileMeta) []FileMeta {
		i := slices.IndexFunc(files, func(m FileMeta) bool { return m.Path == "in/a.txt" })
		bad := files[i]
		bad.Path = "in/../c.txt"
		return slices.Insert(files, i, bad)
	}
	for _, paths := range [][]string{nil, {"in"}} {
		if _, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: paths}); err == nil {
			t.Errorf("update %v accepted the reply", paths)
		}
		if string(readBytes(t, s.ms.IndexFile)) != string(before) {
			t.Errorf("update %v changed main.idx", paths)
		}
	}
}

// TC-18: the longest name that an entry can hold survives being written and
// loaded, and one that is a byte longer does not.
func TestLongestNameLoads(t *testing.T) {
	dir := t.TempDir()
	fits := synthEntry(t, strings.Repeat("n", format.MaxPathLen), 1, false)
	tooLong := synthEntry(t, strings.Repeat("n", format.MaxPathLen+1), 1, false)
	withMS(t, dir, func(ms *MetaStore) {
		path := filepath.Join(dir, "written.idx")
		writeIdx(t, ms, path, [][]byte{fits})
		if _, err := ms.loadIndexShared(path); err != nil {
			t.Errorf("the longest name: %v", err)
		}

		w, err := NewTempIndexWriter(ms, filepath.Join(dir, "refused.idx"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = w.Close() }()
		if err := w.WriteSerialised([][]byte{fits, tooLong}); err == nil || w.GetEntryCount() != 0 {
			t.Errorf("a byte more: %d entries written, error %v", w.GetEntryCount(), err)
		}

		// The writer makes no such file, but an older dcfh did.
		for _, entry := range [][]byte{fits, tooLong} {
			path := filepath.Join(dir, fmt.Sprintf("laid%d.idx", len(entry)))
			if err := os.WriteFile(path, append(clearClean(layHeaderBytes(1)), entry...), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := ms.loadIndexShared(path)
			if len(entry) <= format.MaxEntrySize {
				if err != nil {
					t.Errorf("the longest name, laid by hand: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "unreasonably large") {
				t.Errorf("a byte more, laid by hand: %v", err)
			}
		}
	})
}
