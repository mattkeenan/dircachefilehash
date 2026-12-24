//go:build linux

package dircachefilehash

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

// The TC numbers are those of task 44.

// --- fixtures ---------------------------------------------------------------

// unhashedFiles cannot be read in unhashedSide: bare has an entry without a
// hash, new has none, old has changed since, and same has not.
var unhashedFiles = []string{"mix/bare", "mix/new", "mix/old", "mix/same"}

// unhashedSide opens a repository with unhashedFiles, mix/good, which has
// changed too, and a snapshot in which each had another content.
func unhashedSide(t *testing.T, kind string) (s *side, snap string, unlock func()) {
	t.Helper()
	root, s := unreadSide(t, kind)
	recorded := []string{"mix/bare", "mix/good", "mix/old", "mix/same"}
	for _, rel := range recorded {
		writeFile(t, root, rel, "first "+rel)
	}
	s.apply(t)
	info, err := s.repo.Snapshots().Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range recorded {
		writeFile(t, root, rel, "second content of "+rel)
	}
	s.apply(t)
	stripHashes(t, s.ms.IndexFile, true, "mix/bare")
	for _, rel := range []string{"mix/new", "mix/old", "mix/good"} {
		writeFile(t, root, rel, "the third content of "+rel)
	}
	unlocks := make([]func(), 0, len(unhashedFiles))
	for _, rel := range unhashedFiles {
		unlocks = append(unlocks, lock(t, filepath.Join(root, rel), 0))
	}
	return s, info.ID, func() {
		for _, fn := range unlocks {
			fn()
		}
	}
}

// stripHashes takes the hash out of the entries of the named files, and the hash
// type unless keepType.
func stripHashes(t *testing.T, index string, keepType bool, rels ...string) {
	t.Helper()
	rewriteIndex(t, t.TempDir(), index, func(entries [][]byte) [][]byte {
		for _, b := range entries {
			e := (*binaryEntry)(ptrAt(b, 0))
			if !slices.Contains(rels, e.RelativePath()) {
				continue
			}
			clear(e.Hash[:])
			if !keepType {
				e.HashType = 0
			}
		}
		return entries
	})
}

func hashOfEntry(entry string) string {
	return (*binaryEntry)(ptrAt([]byte(entry), 0)).HashString()
}

func contentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// wantHash checks that index records rel with the hash of content.
func wantHash(t *testing.T, index map[string]string, rel, content string) {
	t.Helper()
	if index[rel] == "" {
		t.Errorf("%q has no entry", rel)
	} else if got := hashOfEntry(index[rel]); got != contentHash(content) {
		t.Errorf("%q has hash %q, want that of %q", rel, got, content)
	}
}

func wantChanges(t *testing.T, what string, got [3][]string, added, modified, deleted []string) {
	t.Helper()
	for i, want := range [3][]string{added, modified, deleted} {
		if !slices.Equal(got[i], want) {
			t.Errorf("%s: %s %q, want %q", what, [3]string{"added", "modified", "deleted"}[i], got[i], want)
		}
	}
}

func statusChanges(res *StatusResult) [3][]string {
	return [3][]string{res.Added, res.Modified, res.Deleted}
}

// --- update and status --------------------------------------------------------

// TC-1.
func TestUpdateKeepsUnhashed(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		s, _, _ := unhashedSide(t, kind)
		before := entriesOf(t, s.ms.IndexFile)
		hashed := recordHashes(t)
		res, err := s.repo.Apply(t.Context(), ApplyRequest{CollectChanges: true})
		if err != nil {
			t.Fatal(err)
		}
		wantWarnings(t, res.Warnings, unhashedFiles...)
		wantChanges(t, "update", [3][]string{res.Added, res.Modified, res.Deleted}, nil, []string{"mix/good"}, nil)
		after := entriesOf(t, s.ms.IndexFile)
		sameEntries(t, "main.idx", without(after, "mix/good"), without(before, "mix/good"))
		wantHash(t, after, "mix/good", "the third content of mix/good")
		if want := []string{"mix/bare", "mix/good", "mix/new", "mix/old", "mix/same"}; !slices.Equal(hashed(), want) {
			t.Errorf("hashed %v, want each of %v once", hashed(), want)
		}
	})
}

// TC-2.
func TestStatusLeavesUnhashedOut(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		s, snap, _ := unhashedSide(t, kind)
		res := s.status(t)
		wantWarnings(t, res.Warnings, unhashedFiles...)
		wantChanges(t, "status", statusChanges(res), nil, []string{"mix/good"}, nil)
		if got := sortedPaths(entriesOf(t, s.ms.CacheFile)); !slices.Equal(got, []string{"mix/good"}) {
			t.Errorf("cache.idx holds %v", got)
		}
		res, err := s.repo.DiffRefs(t.Context(), DiffRefsRequest{Left: "snapshot:" + snap, Right: "fs-scan"})
		if err != nil {
			t.Fatal(err)
		}
		wantWarnings(t, res.Warnings, unhashedFiles...)
		wantChanges(t, "diff with the snapshot", statusChanges(res), nil, []string{"mix/good"}, nil)
	})
}

// TC-4.
func TestUnhashedOnceReadable(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		s, _, unlock := unhashedSide(t, kind)
		s.apply(t)
		unlock()
		res := s.status(t)
		wantWarnings(t, res.Warnings)
		wantChanges(t, "status", statusChanges(res), []string{"mix/new"}, []string{"mix/bare", "mix/old"}, nil)
		wantWarnings(t, s.apply(t).Warnings)
		after := entriesOf(t, s.ms.IndexFile)
		for _, rel := range []string{"mix/new", "mix/old"} {
			wantHash(t, after, rel, "the third content of "+rel)
		}
		for _, rel := range []string{"mix/bare", "mix/same"} {
			wantHash(t, after, rel, "second content of "+rel)
		}
	})
}

// TC-3: the file stands for its own path only.
func TestUnhashedFileInPlaceOfDirectory(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		walkers := map[string]Walker{"": nil}
		if kind == "local" {
			walkers = map[string]Walker{"hashing behind": &editedWalker{}, "hashing ahead": &editedWalker{trickle: true}}
		}
		for name, walker := range walkers {
			t.Run(name, func(t *testing.T) {
				root, s := unreadSide(t, kind)
				if walker != nil {
					s.repo.(*localRepo).walker = walker
				}
				snap, err := s.repo.Snapshots().Create(t.Context(), nil)
				if err != nil {
					t.Fatal(err)
				}
				mustRemove(t, root, "in")
				writeFile(t, root, "in", "now a file")
				lock(t, filepath.Join(root, "in"), 0)
				gone := []string{"in/a.txt", "in/sub/g.txt", "in/sub/s.txt"}

				res := s.status(t)
				wantWarnings(t, res.Warnings, "in")
				wantChanges(t, "status", statusChanges(res), nil, nil, gone)
				res, err = s.repo.DiffRefs(t.Context(), DiffRefsRequest{Left: "snapshot:" + snap.ID, Right: "fs-scan"})
				if err != nil {
					t.Fatal(err)
				}
				wantWarnings(t, res.Warnings, "in")
				wantChanges(t, "diff with the snapshot", statusChanges(res), nil, nil, gone)
				wantWarnings(t, s.apply(t).Warnings, "in")
				if got := sortedPaths(entriesOf(t, s.ms.IndexFile)); !slices.Equal(got, []string{"out/b.txt"}) {
					t.Errorf("main.idx holds %v", got)
				}
			})
		}
	})
}

// TC-7: a file that disappears after the scan saw it.
func TestFileDisappearsBeforeHash(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		root, s := unreadSide(t, kind)
		before := entriesOf(t, s.ms.IndexFile)
		writeFile(t, root, "in/a.txt", "changed content")
		writeFile(t, root, "in/z.txt", "new")
		withHashPreReadHook(t, func(rel string) { _ = os.Remove(filepath.Join(root, rel)) })
		wantWarnings(t, s.apply(t).Warnings, "in/a.txt", "in/z.txt")
		sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
		wantWarnings(t, s.apply(t).Warnings)
		sameEntries(t, "main.idx after the next update", entriesOf(t, s.ms.IndexFile), without(before, "in/a.txt"))
	})
}

// --- entries without a hash -----------------------------------------------------

// TC-5.
func TestNoHashIsNeverUpToDate(t *testing.T) {
	for _, keepType := range []bool{false, true} {
		for _, paths := range [][]string{nil, {"in"}} {
			t.Run(fmt.Sprintf("type kept=%v/update %v", keepType, paths), func(t *testing.T) {
				root, s := unreadSide(t, "local")
				writeFile(t, root, "out/gone.txt", "gone")
				s.apply(t)
				bare := []string{"in/a.txt", "in/sub/g.txt", "out/b.txt"}
				stripHashes(t, s.ms.IndexFile, keepType, bare...)
				stripped := entriesOf(t, s.ms.IndexFile)
				writeFile(t, root, "in/new.txt", "new")
				writeFile(t, root, "out/new.txt", "new")
				mustRemove(t, root, "out/gone.txt")

				added, gone := []string{"in/new.txt", "out/new.txt"}, []string{"out/gone.txt"}
				wantChanges(t, "status", statusChanges(s.status(t)), added, bare, gone)
				stripHashes(t, s.ms.CacheFile, keepType, slices.Concat(added, bare, gone)...)
				wantWarnings(t, s.apply(t, paths...).Warnings)

				main, cache := entriesOf(t, s.ms.IndexFile), entriesOf(t, s.ms.CacheFile)
				wantHash(t, main, "in/a.txt", "alpha")
				wantHash(t, main, "in/sub/g.txt", "golf")
				wantHash(t, main, "in/new.txt", "new")
				if paths == nil {
					wantHash(t, main, "out/b.txt", "same content")
					wantHash(t, main, "out/new.txt", "new")
					return
				}
				if main["out/b.txt"] != stripped["out/b.txt"] || main["out/new.txt"] != "" {
					t.Error("the update changed main.idx outside its path")
				}
				if got := sortedPaths(cache); !slices.Equal(got, gone) {
					t.Errorf("cache.idx holds %v, want %v", got, gone)
				} else if !(*binaryEntry)(ptrAt([]byte(cache[gone[0]]), 0)).IsDeleted() {
					t.Error("the deletion mark is gone")
				}
			})
		}
	}
}

// TC-6.
func TestDupesLeavesOutNoHash(t *testing.T) {
	for _, keepType := range []bool{false, true} {
		root, s := unreadSide(t, "local")
		for _, rel := range []string{"bare/1", "bare/2"} {
			writeFile(t, root, rel, "content of "+rel)
		}
		for _, rel := range []string{"empty/1", "empty/2"} {
			writeFile(t, root, rel, "")
		}
		s.apply(t)
		stripHashes(t, s.ms.IndexFile, keepType, "bare/1", "bare/2")
		groups, err := s.repo.Groups(t.Context(), GroupsRequest{})
		if err != nil {
			t.Fatal(err)
		}
		got := make([][]string, 0, len(groups))
		for _, g := range groups {
			got = append(got, g.Files)
		}
		slices.SortFunc(got, slices.Compare)
		if want := [][]string{{"empty/1", "empty/2"}, {"in/sub/s.txt", "out/b.txt"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("type kept=%v: dupes %v, want %v", keepType, got, want)
		}
	}
}

// --- failures of the run ----------------------------------------------------------

// changeAll changes every file of unreadTree, so that each has to be hashed.
func changeAll(t *testing.T, root string) {
	t.Helper()
	for rel := range unreadTree {
		writeFile(t, root, rel, "changed content of "+rel)
	}
}

// wantHashedTemps fails if a cache file that a failed run left behind holds a
// live entry without a hash.
func wantHashedTemps(t *testing.T, ms *MetaStore) {
	t.Helper()
	for _, tmp := range cacheTempFiles(t, ms) {
		withMS(t, t.TempDir(), func(ms *MetaStore) {
			idx, err := ms.loadIndexShared(tmp)
			if err != nil {
				return // cut short, so it is not used
			}
			for _, ref := range idx.Refs {
				if e := ref.GetBinaryEntry(); !e.IsDeleted() && e.IsHashEmpty() {
					t.Errorf("%s holds %s without a hash", filepath.Base(tmp), e.RelativePath())
				}
			}
		})
	}
}

// runFails wants verb to fail with each of texts in the error, and the index files
// to stay.
func runFails(t *testing.T, s *side, verb string, texts ...string) {
	t.Helper()
	main, cache := readBytes(t, s.ms.IndexFile), readBytes(t, s.ms.CacheFile)
	var err error
	if verb == "status" {
		_, err = s.repo.Diff(t.Context(), DiffRequest{})
	} else {
		_, err = s.repo.Apply(t.Context(), ApplyRequest{})
	}
	if err == nil {
		t.Errorf("%s succeeded", verb)
	}
	for _, text := range texts {
		if err != nil && !strings.Contains(err.Error(), text) {
			t.Errorf("%s: %q does not hold %q", verb, err, text)
		}
	}
	if string(readBytes(t, s.ms.IndexFile)) != string(main) || string(readBytes(t, s.ms.CacheFile)) != string(cache) {
		t.Errorf("%s changed an index file", verb)
	}
	wantHashedTemps(t, s.ms)
}

// changedSide opens a repository whose files have all changed since the last
// status, for each remote kind and for both commands.
func changedSide(t *testing.T, kinds []string, fn func(t *testing.T, kind, verb, root string, s *side)) {
	t.Helper()
	for _, kind := range kinds {
		for _, verb := range []string{"status", "update"} {
			t.Run(kind+"/"+verb, func(t *testing.T) {
				root, s := unreadSide(t, kind)
				s.status(t)
				changeAll(t, root)
				fn(t, kind, verb, root, s)
			})
		}
	}
}

// TC-8.
func TestConnectionEndsWhileHashing(t *testing.T) {
	changedSide(t, remoteKinds, func(t *testing.T, kind, verb, _ string, s *side) {
		left := 2
		s.driver.onHash = func(ctx context.Context, req HashRequest) (*HashResponse, error) {
			if left == 0 && kind == "shell" {
				return nil, errors.New("exit status 255")
			}
			if left == 0 {
				_ = s.driver.Close()
			} else {
				left--
			}
			return s.driver.WireDriver.HashFiles(ctx, req)
		}
		cause := map[string]string{"wire": "wire client closed", "shell": "exit status 255"}[kind]
		runFails(t, s, verb, `hash "`, cause)
	})
}

// TC-8: a remote program that got a signal answers on, but hashes nothing.
func TestInterruptedRemoteHashesNothing(t *testing.T) {
	changedSide(t, []string{"wire"}, func(t *testing.T, _, verb, root string, s *side) {
		h, err := NewRemoteHandler(root, "")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		s.driver.onHash = func(_ context.Context, req HashRequest) (*HashResponse, error) {
			return h.HashFiles(ctx, req)
		}
		runFails(t, s, verb, `hash "`, context.Canceled.Error())
	})
}

// hashWith lets a test change the commands that hash.
func hashWith(s *side, run func(ctx context.Context, next shellRunner, pipeline string, stderr io.Writer) ([]byte, error)) {
	next := localShRunner()
	s.driver.WireDriver.(*shellClient).runner = func(ctx context.Context, pipeline string, stderr io.Writer) ([]byte, error) {
		if strings.Contains(pipeline, "find ") {
			return next(ctx, pipeline, stderr)
		}
		return run(ctx, next, pipeline, stderr)
	}
}

// TC-9: the hash tool does not run to its end.
func TestHashToolThatDoesNotFinish(t *testing.T) {
	const line = `printf '%s  %s\n' ` + "0123456789012345678901234567890123456789012345678901234567890123 "
	for name, tc := range map[string]struct {
		change func(root, pipeline string) string
		text   string
	}{
		"missing tool": {func(_, p string) string { return strings.Replace(p, "sha256sum", "sha256nothere", 1) }, "not found"},
		"killed":       {func(_, p string) string { return line + `"$0"; kill -9 $$; ` + p }, "killed"},
		"half a line":  {func(_, _ string) string { return "printf 01234; exit 1" }, "exit status 1"},
		"no error":     {func(_, _ string) string { return "true" }, "did not run to its end"},
		"lost root": {func(root, p string) string {
			return strings.Replace(p, shellQuote(root), shellQuote(root+"-away"), 1)
		}, "cd"},
	} {
		t.Run(name, func(t *testing.T) {
			changedSide(t, []string{"shell"}, func(t *testing.T, _, verb, root string, s *side) {
				hashWith(s, func(ctx context.Context, next shellRunner, pipeline string, stderr io.Writer) ([]byte, error) {
					return next(ctx, tc.change(root, pipeline), stderr)
				})
				runFails(t, s, verb, `hash "`, tc.text)
			})
		})
	}
}

// TC-9: the exit code is 1 here as well.
func TestShellHashOfUnreadableFile(t *testing.T) {
	root, _ := requireShellFixture(t)
	lock(t, filepath.Join(root, "a.txt"), 0)
	sc := &shellClient{uri: RepoURI{Path: root}, runner: localShRunner()}
	resp, err := sc.HashFiles(t.Context(), HashRequest{Paths: []string{"a.txt", "z.txt"}, Algo: "sha256"})
	if err != nil {
		t.Fatal(err)
	}
	if d := resp.Digests; d[0].Err == "" || d[1].Hash != contentHash("zulu") {
		t.Errorf("got %+v", d)
	}
}

// TC-14, TC-16: stderr of the hash tool is shown to nobody, except the end of it
// in the error that ends the run.
func TestStderrOfHashTool(t *testing.T) {
	for name, fails := range map[string]bool{"succeeds": false, "fails": true} {
		t.Run(name, func(t *testing.T) {
			changedSide(t, []string{"shell"}, func(t *testing.T, _, verb, _ string, s *side) {
				noise := `printf 'START\033[31m' >&2; head -c 5000 /dev/zero | tr '\0' x >&2; printf '\033[31mEND' >&2; `
				hashWith(s, func(ctx context.Context, next shellRunner, pipeline string, stderr io.Writer) ([]byte, error) {
					if stderr != nil {
						t.Error("stderr of the hash tool goes somewhere")
					}
					if fails {
						pipeline = "exit 3"
					}
					return next(ctx, noise+pipeline, stderr)
				})
				if !fails {
					if verb == "status" {
						wantWarnings(t, s.status(t).Warnings)
					} else {
						wantWarnings(t, s.apply(t).Warnings)
					}
					return
				}
				runFails(t, s, verb, "exit status 3", `x\x1b[31mEND`)
				_, err := s.repo.Apply(t.Context(), ApplyRequest{})
				if text := err.Error(); strings.Contains(text, "START") || strings.Contains(text, "\x1b") || len(text) > maxStderr+200 {
					t.Errorf("error of %d bytes: %q", len(text), text)
				}
			})
		})
	}
}

// TC-15: answers that are no hash of the file.
func TestRefusedHashes(t *testing.T) {
	full := contentHash("anything")
	answers := map[string]func(path string) []PathDigest{
		"no digest":   func(string) []PathDigest { return nil },
		"two digests": func(p string) []PathDigest { return []PathDigest{{Path: p, Hash: full}, {Path: p, Hash: full}} },
		"other path":  func(string) []PathDigest { return []PathDigest{{Path: "other", Hash: full}} },
	}
	bad := map[string]string{
		"short": full[:62], "long": full + "00", "odd": full[:63], "not hex": "x" + full[1:], "zeros": strings.Repeat("0", 64),
	}
	for name, hash := range bad {
		answers[name] = func(p string) []PathDigest { return []PathDigest{{Path: p, Hash: hash}} }
	}
	answers["empty"] = func(p string) []PathDigest { return []PathDigest{{Path: p}} }
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			changedSide(t, remoteKinds, func(t *testing.T, _, verb, _ string, s *side) {
				s.driver.onHash = func(_ context.Context, req HashRequest) (*HashResponse, error) {
					return &HashResponse{Digests: answer(req.Paths[0])}, nil
				}
				runFails(t, s, verb, `hash "`)
			})
		})
	}
	bad["empty"] = ""
	for name, hash := range bad {
		t.Run("from the tool/"+name, func(t *testing.T) {
			changedSide(t, []string{"shell"}, func(t *testing.T, _, verb, _ string, s *side) {
				hashWith(s, func(ctx context.Context, next shellRunner, pipeline string, stderr io.Writer) ([]byte, error) {
					out, err := next(ctx, pipeline, stderr)
					_, rest, _ := strings.Cut(string(out), " ")
					return []byte(hash + " " + rest), err
				})
				runFails(t, s, verb, `hash "`)
			})
		})
	}
}

// failingHasher fails for one file.
type failingHasher struct {
	Hasher
	path string
	err  error
}

func (h *failingHasher) HashOne(ctx context.Context, relPath string, buffer []byte) ([]byte, uint16, error) {
	if relPath == h.path {
		return nil, 0, judgeLocal(h.err)
	}
	return h.Hasher.HashOne(ctx, relPath, buffer)
}

// TC-10.
func TestWhoseFailureItIs(t *testing.T) {
	const file = "in/a.txt"
	for _, err := range []error{
		syscall.EACCES, syscall.ENOENT, syscall.EIO, syscall.ESTALE,
		syscall.EMFILE, syscall.ENFILE, syscall.ENOMEM, errInjected,
	} {
		ofFile := errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.EIO) || errors.Is(err, syscall.ESTALE)
		wrapped := fmt.Errorf("failed to open: %w", &os.PathError{Op: "open", Path: "/raw/path", Err: err})
		t.Run(err.Error(), func(t *testing.T) {
			changedSide(t, []string{"local"}, func(t *testing.T, _, verb, _ string, s *side) {
				r := s.repo.(*localRepo)
				r.fileHasher = &failingHasher{r.fileHasher, file, wrapped}
				if !ofFile {
					runFails(t, s, verb, `hash "in/a.txt": `+err.Error())
				} else if verb == "status" {
					wantWarnings(t, s.status(t).Warnings, file)
				} else {
					wantWarnings(t, s.apply(t).Warnings, file)
				}
			})
		})
	}
	if err := judgeLocal(nil); err != nil {
		t.Errorf("no error became %v", err)
	}
}

// TC-10: an algorithm that does not exist is no property of the files.
func TestBadAlgorithmFailsTheRun(t *testing.T) {
	changedSide(t, unreadKinds, func(t *testing.T, _, verb, _ string, s *side) {
		s.ms.config.ini.Section("filehash").Key("default").SetValue("nonsense")
		if r, ok := s.repo.(*wireRepo); ok {
			r.fileHasher = &wireHasher{sess: r.session, ms: s.ms} // it has looked up the algorithm
		}
		runFails(t, s, verb, "nonsense")
	})
}

// TC-10: a symlink that turns into a file cannot be read as one.
func TestLinkThatCannotBeRead(t *testing.T) {
	root, s := unreadSide(t, "local")
	link := filepath.Join(root, "link")
	if err := os.Symlink("out/b.txt", link); err != nil {
		t.Fatal(err)
	}
	withHashPreReadHook(t, func(rel string) {
		if rel == "link" {
			_ = os.Remove(link)
			writeFile(t, root, "link", "a file")
		}
	})
	wantWarnings(t, s.apply(t).Warnings, "link")
}

// A failed start of ssh is a PathError, but not one of the file.
func TestFailedStartOfSSH(t *testing.T) {
	changedSide(t, []string{"shell"}, func(t *testing.T, _, verb, _ string, s *side) {
		hashWith(s, func(context.Context, shellRunner, string, io.Writer) ([]byte, error) {
			return nil, fmt.Errorf("ssh shell pipeline: %w", &os.PathError{Op: "fork/exec", Path: "/usr/bin/ssh", Err: syscall.EACCES})
		})
		runFails(t, s, verb, "ssh shell pipeline: fork/exec /usr/bin/ssh: permission denied")
	})
}

// --- the pool and the list -----------------------------------------------------------

// blockingHasher fails for the file "bad", and waits with the others for the end of
// the run.
type blockingHasher struct{ cancelledHasher }

func (blockingHasher) HashOne(ctx context.Context, relPath string, _ []byte) ([]byte, uint16, error) {
	if relPath == "bad" {
		return nil, 0, errInjected
	}
	<-ctx.Done()
	return nil, 0, errUnhashed // what a cancel can look like from outside
}

// TC-18, TC-19: an error ends the other workers, wins over what they say, and
// leaves the output open. What was cut short is not in the list.
func TestHashPoolEndsWithTheFirstError(t *testing.T) {
	ms := seedMainRepo(t)
	defer func() { _ = ms.Close() }()
	info, err := os.Stat(filepath.Join(ms.RootDir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		sr := ms.scanRun()
		sr.FileHasher = blockingHasher{}
		input, output := make(chan *PipelineEntry, 4), make(chan *PipelineEntry, 4)
		for _, rel := range []string{"x", "y", "bad"} {
			input <- &PipelineEntry{Entry: NewBEScanEntry(rel, info, info.Sys().(*syscall.Stat_t)), NeedsHash: true}
		}
		if err := newHashPool(ms, sr, input, output, 3).Run(t.Context()); !errors.Is(err, errInjected) {
			t.Errorf("Run returned %v", err)
		}
		synctest.Wait()
		select {
		case pe, open := <-output:
			t.Errorf("the output gave %v, open %v", pe, open)
		default:
		}
		if got := sr.unread.places(); len(got) > 0 {
			t.Errorf("the list holds %v", got)
		}
	})
}

// TC-20.
func TestUnhashedInTheList(t *testing.T) {
	var u unreadPlaces
	check := func(want map[string]bool, places ...string) {
		t.Helper()
		for path, covered := range want {
			if got := u.covers(path); got != covered {
				t.Errorf("covers(%q) = %v", path, got)
			}
		}
		if got := u.places(); !slices.Equal(got, places) {
			t.Errorf("places %v, want %v", got, places)
		}
	}
	u.addFile("m")
	check(map[string]bool{"m": true, "m/below": false, "m2": false}, "m")
	for _, place := range []string{"z", "a", "m"} {
		if err := u.add(place, placeSeen); err != nil {
			t.Fatal(err)
		}
	}
	check(map[string]bool{"m": true, "z": false, "z/b": true}, "a", "m", "z")
	if !u.isUnhashed("m") || u.isUnhashed("z") {
		t.Error("isUnhashed does not tell files from places")
	}
}

// TC-20: what was seen in a partly read directory is a change.
func TestChangesInPartlyReadDirectory(t *testing.T) {
	root, s := unreadSide(t, "local")
	writeFile(t, root, "in/a.txt", "other content")
	s.repo.(*localRepo).walker = &editedWalker{places: []string{"in"}}
	res, err := s.repo.Apply(t.Context(), ApplyRequest{CollectChanges: true})
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, res.Warnings, "in")
	if !slices.Equal(res.Modified, []string{"in/a.txt"}) {
		t.Errorf("modified %v", res.Modified)
	}
}

// --- the output of the hash tool -------------------------------------------------------

// TC-17.
func TestParseHashOutputLines(t *testing.T) {
	const end = "00  /dev/null\n"
	for _, tc := range []struct {
		raw   string
		whole bool
		bad   string // the line in the error; none if empty
	}{
		{"01  a\n" + end, true, ""},
		{end, true, ""},
		{"", false, ""},
		{"01  a\n", false, ""},
		{"01  a\n0", false, `"0"`},
		{"banner\n01  a\n" + end, true, `"banner"`},
		{"\n" + end, true, `""`},
		{"  a\n" + end, true, `"  a"`},
		{"01  other\nbanner\n" + end, true, `"01  other"`},
		{"01 xa\n" + end, true, `"01 xa"`},
		{strings.Repeat("y", 500) + "\n" + end, true, `"` + strings.Repeat("y", 100) + `"`},
	} {
		digests, whole, err := parseHashOutput([]byte(tc.raw), []string{"a"})
		if whole != tc.whole || len(digests) != 1 || digests[0].Path != "a" {
			t.Errorf("%q: %+v, whole %v", tc.raw, digests, whole)
		}
		if (err != nil) != (tc.bad != "") || err != nil && !strings.HasSuffix(err.Error(), "line "+tc.bad) {
			t.Errorf("%q: error %v, want %s", tc.raw, err, tc.bad)
		}
	}
}

// TC-17: whatever the names are, each gets its own hash.
func FuzzParseHashOutput(f *testing.F) {
	f.Add("a", "b", false, []byte("01  a\n"))
	f.Add("*x", "x", true, []byte("\\01  a"))
	f.Add(`back\slash`, "carriage\rreturn", false, []byte("\n\n"))
	f.Add(`\r`, `\\`, true, []byte(" "))
	f.Add(" a", "  ", false, []byte("0  /dev/null"))
	escape := strings.NewReplacer(`\`, `\\`, "\r", `\r`)
	f.Fuzz(func(t *testing.T, a, b string, binary bool, raw []byte) {
		if digests, _, _ := parseHashOutput(raw, []string{a, b}); len(digests) != 2 || digests[0].Path != a || digests[1].Path != b {
			t.Fatalf("%q gives %+v", raw, digests)
		}
		for _, name := range []string{a, b} {
			if name == "" || name == hashEndMarker || strings.ContainsAny(name, "\n\x00") {
				t.Skip("not possible in a request")
			}
		}
		if a == b {
			t.Skip("one name")
		}
		sep := "  "
		if binary {
			sep = " *"
		}
		var out strings.Builder
		for i, name := range []string{a, b, hashEndMarker} {
			mark := ""
			if strings.ContainsAny(name, "\\\r") {
				mark, name = `\`, escape.Replace(name)
			}
			fmt.Fprintf(&out, "%s%02d%s%s\n", mark, i+1, sep, name)
		}
		digests, whole, err := parseHashOutput([]byte(out.String()), []string{a, b})
		if err != nil || !whole || digests[0].Hash != "01" || digests[1].Hash != "02" {
			t.Fatalf("%q gives %+v, %v, %v", out.String(), digests, whole, err)
		}
	})
}

// TC-16: text of dcfh remote in an error.
func TestWireErrorsAreEscaped(t *testing.T) {
	err := &WireRemoteError{Kind: WireKindHashFiles, Code: "c\x1b[31m", Message: "m\x1b[31m"}
	if text := err.Error(); strings.Contains(text, "\x1b") || !strings.Contains(text, `c\x1b[31m`) || !strings.Contains(text, `m\x1b[31m`) {
		t.Errorf("error %q", text)
	}
	in, out := io.Pipe()
	defer func() { _ = in.Close() }()
	go func() { _, _ = io.WriteString(out, `{"id":1,"kind":"k\u001b[31m","payload":{}}`+"\n") }()
	_, got := NewWireClient(replyOnly{in}).ServerInfo(t.Context())
	if got == nil || !strings.Contains(got.Error(), `"k\x1b[31m"`) {
		t.Errorf("another kind: %v", got)
	}

	_, s := unreadSide(t, "wire")
	s.driver.onHash = func(_ context.Context, req HashRequest) (*HashResponse, error) {
		return &HashResponse{Digests: []PathDigest{{Path: req.Paths[0], Err: "e\x1b[31m"}}}, nil
	}
	_, _, got = s.repo.(*wireRepo).fileHasher.HashOne(t.Context(), "in/a.txt", nil)
	if !errors.Is(got, errUnhashed) || !strings.HasSuffix(got.Error(), `: e\x1b[31m`) {
		t.Errorf("the reason of one file: %v", got)
	}
}

// replyOnly is a transport that ignores what is sent.
type replyOnly struct{ io.ReadCloser }

func (replyOnly) Write(p []byte) (int, error) { return len(p), nil }

// --- remote trees -------------------------------------------------------------------

// TC-11: a remote tree gives what a local update of it gives. Symlinks that lead
// to a directory or to nothing are listed by a remote side only (backlog,
// 3n3TljbguIxB0dq4x2DH7Q).
func TestRemoteTreeMatchesLocal(t *testing.T) {
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "root")
			for rel, content := range unreadTree {
				writeFile(t, root, rel, content)
			}
			writeFile(t, root, "*x", "a star")
			for link, target := range map[string]string{"to-file": "out/b.txt", "to-dir": "in", "in/to-nothing": "nowhere"} {
				if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
					t.Fatal(err)
				}
			}
			hashes := func(s *side) map[string]string {
				wantWarnings(t, s.apply(t).Warnings)
				out := map[string]string{}
				for rel, b := range entriesOf(t, s.ms.IndexFile) {
					out[rel] = fmt.Sprint((*binaryEntry)(ptrAt([]byte(b), 0)).HashType, hashOfEntry(b))
				}
				return out
			}
			want := hashes(openUnreadSide(t, "local", root))
			for link, target := range map[string]string{"to-dir": "in", "in/to-nothing": "nowhere"} {
				want[link] = fmt.Sprint(HashTypeSHA256, contentHash(target))
			}
			s := openSide(t, kind, root)
			// The root of the remote side reads as a relative path here.
			t.Chdir(t.TempDir())
			decoy := filepath.Join(s.ms.RootDir, "to-file")
			if err := os.MkdirAll(filepath.Dir(decoy), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("decoy", decoy); err != nil && !os.IsExist(err) {
				t.Fatal(err)
			}
			s.driver.reset()
			if got := hashes(s); !reflect.DeepEqual(got, want) {
				t.Errorf("main.idx holds %v\nwant %v", got, want)
			}
			slices.Sort(s.driver.hashed)
			if files := []string{"*x", "in/a.txt", "in/sub/g.txt", "in/sub/s.txt", "out/b.txt"}; !slices.Equal(s.driver.hashed, files) {
				t.Errorf("asked for %v, want %v", s.driver.hashed, files)
			}
			if res := s.status(t); len(res.Added)+len(res.Modified)+len(res.Deleted)+len(res.Warnings) > 0 {
				t.Errorf("status afterwards %+v", res)
			}
		})
	}
}

// TC-12: directories in an index of an older version.
func TestRemoteDirectoriesLeaveTheIndex(t *testing.T) {
	for _, kind := range remoteKinds {
		for _, tc := range []struct {
			locked  string
			dropped []string
		}{
			{"", []string{"in", "in/sub"}},
			{"in/sub", []string{"in", "in/sub"}},
			{"in", []string{"in"}},
		} {
			t.Run(kind+"/locked "+tc.locked, func(t *testing.T) {
				root, s := unreadSide(t, kind)
				files := without(entriesOf(t, s.ms.IndexFile), "in", "in/sub", "out")
				rewriteIndex(t, t.TempDir(), s.ms.IndexFile, func([][]byte) [][]byte {
					all := map[string]string{"in": dirEntry(t, "in"), "in/sub": dirEntry(t, "in/sub")}
					maps.Copy(all, files)
					out := make([][]byte, 0, len(all))
					for _, rel := range sortedPaths(all) {
						out = append(out, []byte(all[rel]))
					}
					return out
				})
				before := entriesOf(t, s.ms.IndexFile)
				var places []string
				if tc.locked != "" {
					lock(t, filepath.Join(root, tc.locked), 0)
					places = []string{tc.locked}
				}
				res := s.status(t)
				wantWarnings(t, res.Warnings, places...)
				wantChanges(t, "status", statusChanges(res), nil, nil, tc.dropped)
				wantWarnings(t, s.apply(t).Warnings, places...)
				sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), without(before, tc.dropped...))
			})
		}
	}
}

// TC-12: such an entry is no old entry of a file that cannot be read.
func TestUnhashedFileInPlaceOfDirectoryEntry(t *testing.T) {
	const file = "out/b.txt"
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := unreadSide(t, kind)
			before := entriesOf(t, s.ms.IndexFile)
			rewriteIndex(t, t.TempDir(), s.ms.IndexFile, func(entries [][]byte) [][]byte {
				for i, b := range entries {
					if (*binaryEntry)(ptrAt(b, 0)).RelativePath() == file {
						entries[i] = []byte(dirEntry(t, file))
					}
				}
				return entries
			})
			lock(t, filepath.Join(root, file), 0)
			wantWarnings(t, s.apply(t).Warnings, file)
			sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), without(before, file))
		})
	}
}

// dirEntry is what an older version wrote for a directory of a remote side.
func dirEntry(t *testing.T, rel string) string {
	t.Helper()
	sp := metaToScannedPath(FileMeta{Path: rel, Kind: FileKindDir, Mode: uint32(os.ModeDir) | 0o755, Size: 4096}, "/")
	b, err := NewEntrySerialiser().Serialise(NewBEScanEntry(rel, sp.Info, sp.StatInfo))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TC-13.
func TestRemoteLinkTargets(t *testing.T) {
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := unreadSide(t, kind)
			targets := map[string]string{"bad": "a\xffb", "real": "a\uFFFDb", "z-empty": "x"}
			for link, target := range targets {
				if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
					t.Skipf("the file system refuses the target: %v", err)
				}
			}
			s.driver.editReply = func(r *ScanResponse) {
				i := slices.IndexFunc(r.Files, func(m FileMeta) bool { return m.Path == "z-empty" })
				r.Files[i].LinkTarget = ""
			}
			unhashed := []string{"z-empty"}
			if kind == "wire" {
				unhashed = []string{"bad", "z-empty"}
			}
			wantWarnings(t, s.apply(t).Warnings, unhashed...)
			after := entriesOf(t, s.ms.IndexFile)
			for link, target := range targets {
				if !slices.Contains(unhashed, link) {
					wantHash(t, after, link, target)
				} else if after[link] != "" {
					t.Errorf("%s was recorded", link)
				}
			}
		})
	}
}

// --- order ----------------------------------------------------------------------------

// TC-18.
func TestUnhashedBetweenHashed(t *testing.T) {
	root := t.TempDir()
	files := make([]string, 0, 200)
	var unhashed []string
	for i := range 200 {
		rel := fmt.Sprintf("f%03d", i)
		writeFile(t, root, rel, "content of "+rel)
		files = append(files, rel)
		if i%3 == 0 {
			unhashed = append(unhashed, rel)
			lock(t, filepath.Join(root, rel), 0)
		}
	}
	withHashPreReadHook(t, func(rel string) { time.Sleep(time.Duration(rel[3]%5) * time.Millisecond) })
	want := slices.DeleteFunc(files, func(rel string) bool { return slices.Contains(unhashed, rel) })
	var first map[string]string
	for _, workers := range []int{1, 8} {
		ms := NewMetaStore(root, t.TempDir())
		repo := newLocalRepo(ms)
		res, err := repo.Apply(t.Context(), ApplyRequest{Options: Options{HashWorkers: workers}})
		if err != nil {
			t.Fatal(err)
		}
		wantWarnings(t, res.Warnings, unhashed...)
		got := entriesOf(t, ms.IndexFile)
		if first == nil {
			first = got
		}
		sameEntries(t, fmt.Sprintf("main.idx of %d workers", workers), got, first)
		if !slices.Equal(sortedPaths(got), want) {
			t.Errorf("%d workers recorded %v", workers, sortedPaths(got))
		}
		_ = repo.Close()
	}
}
