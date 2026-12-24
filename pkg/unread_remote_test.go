//go:build linux

package dircachefilehash

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The TC numbers are those of task 43.

// --- both kinds -------------------------------------------------------------

// failsUnchanged breaks the remote side, wants status and update to fail with
// text in the error, and the index files to stay.
func failsUnchanged(t *testing.T, s *side, breaks func(), text string) {
	t.Helper()
	s.status(t)
	main, cache := readBytes(t, s.ms.IndexFile), readBytes(t, s.ms.CacheFile)
	wantErr := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s succeeded", what)
		} else if !strings.Contains(err.Error(), text) {
			t.Errorf("%s: %q does not hold %q", what, err, text)
		}
	}
	breaks()
	_, err := s.repo.Diff(t.Context(), DiffRequest{})
	wantErr("status", err)
	_, err = s.repo.Apply(t.Context(), ApplyRequest{})
	wantErr("update", err)
	if string(readBytes(t, s.ms.IndexFile)) != string(main) || string(readBytes(t, s.ms.CacheFile)) != string(cache) {
		t.Error("an index file changed")
	}
}

// TC-14: a remote root may be a symlink to a directory.
func TestRemoteRootThroughSymlink(t *testing.T) {
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root, _ := unreadSide(t, "local")
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(root, link); err != nil {
				t.Fatal(err)
			}
			s := openSide(t, kind, link)
			wantWarnings(t, s.apply(t).Warnings)
			got := entriesOf(t, s.ms.IndexFile)
			for rel := range unreadTree {
				if got[rel] == "" {
					t.Errorf("%s was not recorded", rel)
				}
			}
		})
	}
}

// TC-14: an update of the whole remote tree drops what was gone before the
// scan, and gives no warning. TestUpdatePathDropsWhatIsGone names the paths.
func TestRemoteGoneIsNotUnread(t *testing.T) {
	gone := []string{"in/a.txt", "in/sub", "in/sub/g.txt", "in/sub/s.txt"}
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := unreadSide(t, kind)
			before := entriesOf(t, s.ms.IndexFile)
			mustRemove(t, root, "in/a.txt", "in/sub")

			res := s.status(t)
			wantWarnings(t, res.Warnings)
			if !slices.Equal(res.Deleted, gone) {
				t.Errorf("status names %v as deleted, want %v", res.Deleted, gone)
			}

			wantWarnings(t, s.apply(t).Warnings)
			after := entriesOf(t, s.ms.IndexFile)
			if after["in"] == "" {
				t.Error("the entry of in is gone")
			}
			// The removal changed the times of in.
			sameEntries(t, "main.idx", without(after, "in"), without(before, append(gone, "in")...))
		})
	}
}

// TC-14: ignoring the directory above silences a place too.
func TestRemotePlaceBelowIgnoredDirectory(t *testing.T) {
	for _, kind := range remoteKinds {
		t.Run(kind, func(t *testing.T) {
			root, s := unreadSide(t, kind)
			appendIgnore(t, s.ms.MetaDir, "/in")
			if err := s.ms.ignoreManager.Reload(); err != nil {
				t.Fatal(err)
			}
			lock(t, filepath.Join(root, "in/sub"), 0)
			wantWarnings(t, s.apply(t).Warnings)
		})
	}
}

// TC-15: a remote side that does not say whether it missed something.
func TestRemoteWithoutUnreadList(t *testing.T) {
	root, s := unreadSide(t, "wire")
	s.driver.editReply = func(r *ScanResponse) { r.Unread = nil }
	mustRemove(t, root, "in/a.txt")
	writeFile(t, root, "out/b.txt", "changed content")
	before := readBytes(t, s.ms.IndexFile)
	s.driver.reset()
	_, err := s.repo.Apply(t.Context(), ApplyRequest{})
	if err == nil || !strings.Contains(err.Error(), "upgrade it") {
		t.Errorf("update: %v", err)
	}
	if string(readBytes(t, s.ms.IndexFile)) != string(before) || len(s.driver.hashed) > 0 {
		t.Errorf("update changed main.idx, or hashed %v", s.driver.hashed)
	}
	res := s.status(t)
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "Upgrade it") {
		t.Errorf("status warns %q", res.Warnings)
	}
	if !slices.Equal(res.Deleted, []string{"in/a.txt"}) || !slices.Equal(res.Modified, []string{"out/b.txt"}) {
		t.Errorf("status %+v", res)
	}
}

// TC-18: bad places in a reply.
func TestReplyWithBadPlaces(t *testing.T) {
	root, s := unreadSide(t, "wire")
	if err := os.Symlink("a.txt", filepath.Join(root, "in/link")); err != nil {
		t.Fatal(err)
	}
	s.apply(t)
	before := readBytes(t, s.ms.IndexFile)
	for _, place := range []string{"../x", "/x", "", ".", "a\x00b", "in/", "in/a.txt", "in/link"} {
		s.driver.editReply = func(r *ScanResponse) { r.Unread = []string{"in", place} }
		// The path is elsewhere, and the reply is still refused.
		for _, paths := range [][]string{nil, {"out"}} {
			_, err := s.repo.Apply(t.Context(), ApplyRequest{Paths: paths})
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%q", place)) {
				t.Errorf("place %q, update %v: %v", place, paths, err)
			}
			if string(readBytes(t, s.ms.IndexFile)) != string(before) {
				t.Fatalf("place %q changed main.idx", place)
			}
		}
	}
}

// TC-18: what a listed place, a place named twice, and a file listed below a
// place mean.
func TestReplyWithListedPlaces(t *testing.T) {
	_, s := unreadSide(t, "wire")
	before := entriesOf(t, s.ms.IndexFile)
	drop := func(r *ScanResponse, names ...string) {
		r.Files = slices.DeleteFunc(r.Files, func(m FileMeta) bool { return slices.Contains(names, m.Path) })
	}
	s.driver.editReply = func(r *ScanResponse) {
		drop(r, "in/sub", "in/sub/g.txt", "out")
		r.Unread = []string{"in", "in", "out"}
		i := slices.IndexFunc(r.Files, func(m FileMeta) bool { return m.Path == "in/a.txt" })
		r.Files[i].MtimeNs++
	}
	wantWarnings(t, s.apply(t).Warnings, "in", "out")
	after := entriesOf(t, s.ms.IndexFile)
	if after["in/a.txt"] == before["in/a.txt"] {
		t.Error("in/a.txt was listed with a new time, and is unchanged")
	}
	sameEntries(t, "main.idx", without(after, "in/a.txt"), without(before, "in/a.txt"))
}

// A listed place was itself seen: an entry of that very name may be judged.
func TestListedPlaceWasSeen(t *testing.T) {
	var u unreadPlaces
	resp := &ScanResponse{Files: []FileMeta{{Path: "in", Kind: FileKindDir}}, Unread: []string{"in", "out"}}
	if err := addReplyUnread(&u, resp, nil); err != nil {
		t.Fatal(err)
	}
	if u.covers("in") || !u.covers("in/a") || !u.covers("out") {
		t.Errorf("covers in: %v, in/a: %v, out: %v; want all but in", u.covers("in"), u.covers("in/a"), u.covers("out"))
	}
}

// TC-18: JSON may have changed a name with U+FFFD. Shell mode reads the bytes.
func TestUnreadPlaceWithReplacementCharacter(t *testing.T) {
	for _, name := range []string{"\uFFFD", "\xff"} {
		for _, kind := range remoteKinds {
			t.Run(fmt.Sprintf("%s/%q", kind, name), func(t *testing.T) {
				root, s := unreadSide(t, kind)
				dir := filepath.Join(root, name)
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Skipf("the file system refuses the name: %v", err)
				}
				lock(t, dir, 0)
				res, err := s.repo.Apply(t.Context(), ApplyRequest{})
				if kind == "shell" {
					if err != nil {
						t.Fatal(err)
					}
					wantWarnings(t, res.Warnings, name)
				} else if err == nil || !strings.Contains(err.Error(), "not valid UTF-8") {
					t.Errorf("update: %v", err)
				}
			})
		}
	}
}

// --- dcfh remote --------------------------------------------------------------

// TC-16: a request from an older caller.
func TestOlderCallerOfRemote(t *testing.T) {
	for _, c := range unreadCases {
		t.Run(c.name, func(t *testing.T) {
			root, _ := unreadSide(t, "local")
			h, err := NewRemoteHandler(root, "")
			if err != nil {
				t.Fatal(err)
			}
			if resp, err := h.ScanMetadata(t.Context(), ScanRequest{}); err != nil || len(resp.Files) != 7 {
				t.Fatalf("nothing unread: %+v, %v", resp, err)
			}
			lock(t, filepath.Join(root, c.dir), c.mode)
			_, err = h.ScanMetadata(t.Context(), ScanRequest{})
			if err == nil {
				t.Fatal("the scan succeeded")
			}
			if !strings.Contains(err.Error(), fmt.Sprintf("%q", c.dir)) || strings.Contains(err.Error(), root) {
				t.Errorf("error %q", err)
			}
			resp, err := h.ScanMetadata(t.Context(), ScanRequest{WantUnread: true})
			if err != nil || !slices.Equal(resp.Unread, []string{c.dir}) {
				t.Errorf("a newer caller gets %+v, %v", resp, err)
			}
		})
	}
	h, err := NewRemoteHandler(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.ScanMetadata(t.Context(), ScanRequest{Paths: []string{"nothere"}, WantUnread: true}); err == nil {
		t.Error("a start path that does not exist was accepted")
	}
}

// removingContext removes a file when it is asked for its error the nth time.
type removingContext struct {
	context.Context
	n      int
	remove func()
}

func (c *removingContext) Err() error {
	if c.n--; c.n == 0 {
		c.remove()
	}
	return c.Context.Err()
}

// TC-14: a file that disappears after its directory was listed.
func TestFileDisappearsDuringRemoteScan(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a", "a")
	writeFile(t, root, "z", "z")
	h, err := NewRemoteHandler(root, "")
	if err != nil {
		t.Fatal(err)
	}
	// Asked once before the walk, and then before each of the two files.
	ctx := &removingContext{t.Context(), 2, func() { mustRemove(t, root, "z") }}
	resp, err := h.ScanMetadata(ctx, ScanRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Files) != 1 || resp.Files[0].Path != "a" || resp.Unread == nil || len(resp.Unread) > 0 {
		t.Errorf("reply %+v, want a and an empty list", resp)
	}
}

// --- shell mode -----------------------------------------------------------------

// shellWith lets a test change the command or the result of the scan.
func shellWith(s *side, run func(ctx context.Context, next shellRunner, pipeline string) ([]byte, error)) {
	next := localShRunner()
	s.driver.WireDriver.(*shellClient).runner = func(ctx context.Context, pipeline string) ([]byte, error) {
		if !strings.Contains(pipeline, "find ") {
			return next(ctx, pipeline)
		}
		return run(ctx, next, pipeline)
	}
}

// TC-14: find does not count such a file as an error.
func TestFileDisappearsDuringFind(t *testing.T) {
	root, s := unreadSide(t, "shell")
	writeFile(t, root, "race/a", "a")
	writeFile(t, root, "race/z", "z")
	s.apply(t)
	shellWith(s, func(ctx context.Context, next shellRunner, pipeline string) ([]byte, error) {
		// Whichever of the two find reads first removes the other.
		cut := strings.Replace(pipeline, "-ignore_readdir_race ",
			`-ignore_readdir_race '(' -not -path './race/a' -o -exec rm -f race/z ';' ')' '(' -not -path './race/z' -o -exec rm -f race/a ';' ')' `, 1)
		return next(ctx, cut)
	})
	wantWarnings(t, s.apply(t).Warnings)
	after := entriesOf(t, s.ms.IndexFile)
	if (after["race/a"] == "") == (after["race/z"] == "") {
		t.Errorf("main.idx holds %v, want one of the two files", sortedPaths(after))
	}
}

// TC-15: find says that it missed something, and not what.
func TestFindThatFails(t *testing.T) {
	_, s := unreadSide(t, "shell")
	failed := errors.New("exit status 1")
	failsUnchanged(t, s, func() {
		shellWith(s, func(ctx context.Context, next shellRunner, pipeline string) ([]byte, error) {
			out, err := next(ctx, pipeline)
			if err != nil {
				t.Errorf("fixture: %v", err)
			}
			return out, failed
		})
	}, failed.Error())
}

// A real error of find reaches the exit code of the command.
func TestFindErrorIsNotHidden(t *testing.T) {
	_, s := unreadSide(t, "shell")
	failsUnchanged(t, s, func() {
		shellWith(s, func(ctx context.Context, next shellRunner, pipeline string) ([]byte, error) {
			return next(ctx, strings.Replace(pipeline, "find .", "find . ./nothere", 1))
		})
	}, "exit status 1")
}

// TC-19: names and link targets that look like records.
func TestShellModeHostileNames(t *testing.T) {
	root, s := unreadSide(t, "shell")
	before := entriesOf(t, s.ms.IndexFile)
	fake := "x\tf\t1\t644\t0\t0\t1.0\t1.0\t1\t\n./in\tunread\t\t\t\t\t\t\t\t\n./in/a.txt\tf\t1\t644\t0\t0\t1.0\t1.0\t1\t\n"
	tabs := strings.ReplaceAll(strings.ReplaceAll(fake, "\n", "\t"), "/", "_")
	contents := map[string]string{tabs: "tabs", `back\slash`: "backslash", `\`: "only a backslash", "carriage\rreturn": "return", `\r`: "not a return"}
	for name, content := range contents {
		writeFile(t, root, name, content)
	}
	if err := os.Symlink(fake, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, s.apply(t).Warnings)
	after := entriesOf(t, s.ms.IndexFile)
	sameEntries(t, "main.idx, the old part", without(after, tabs, `back\slash`, `\`, "carriage\rreturn", `\r`, "link"), before)
	for name, content := range contents {
		entry := after[name]
		if entry == "" {
			t.Errorf("%q was not recorded", name)
			continue
		}
		sum := sha256.Sum256([]byte(content))
		if got := (*binaryEntry)(ptrAt([]byte(entry), 0)).HashString(); got != hex.EncodeToString(sum[:]) {
			t.Errorf("%q has hash %s, want that of its content", name, got)
		}
	}
	if after["link"] == "" {
		t.Error("the link was not recorded")
	}

	writeFile(t, root, "new\nline", "x")
	_, err := s.repo.Apply(t.Context(), ApplyRequest{})
	if err == nil || !strings.Contains(err.Error(), `"new\nline"`) {
		t.Errorf("a name with a newline: %v", err)
	}
	sameEntries(t, "main.idx after the failure", entriesOf(t, s.ms.IndexFile), after)
}

func TestParseHashOutputEscapes(t *testing.T) {
	names := []string{`a\b`, "c\rd", `\r`, `\\`, "plain"}
	raw := "\\01  a\\\\b\n\\02  c\\rd\n\\03  \\\\r\n\\04  \\\\\\\\\n05  plain\n"
	for i, d := range parseHashOutput([]byte(raw), names) {
		if want := fmt.Sprintf("%02d", i+1); d.Hash != want || d.Err != "" {
			t.Errorf("%q: %+v, want %s", names[i], d, want)
		}
	}
}

// TC-19: whatever a name and a link target hold, one record is one file.
func FuzzParseFindOutput(f *testing.F) {
	f.Add("a", "")
	f.Add("a\tf\t1", "b\n./in\tunread\t\t\t")
	f.Add("new\nline", "x")
	f.Add("unread", "unread")
	f.Add("\xff", "\uFFFD")
	f.Fuzz(func(t *testing.T, name, target string) {
		if name == "" || strings.ContainsAny(name, "/\x00") || strings.Contains(target, "\x00") {
			t.Skip("not possible on disk")
		}
		files, unread, err := parseFindOutput([]byte(findRecord(".", "d", "") + findRecord("./"+name, "l", target)))
		if len(unread) > 0 {
			t.Fatalf("places %q", unread)
		}
		if strings.Contains(name, "\n") {
			if err == nil {
				t.Fatal("a newline in the name was accepted")
			}
			return
		}
		if err != nil || len(files) != 1 || files[0].Path != name || files[0].LinkTarget != target {
			t.Fatalf("got %+v, %v", files, err)
		}
	})
}

// Bytes that find never prints are refused or read, without a panic.
func FuzzParseFindOutputRaw(f *testing.F) {
	f.Add([]byte(findRecord(".", "d", "") + findRecord("./a", "f", "")))
	f.Add([]byte(findRecord(".", "d", "") + findRecord("./in", findUnreadType, "")))
	f.Add([]byte("./a\x00f\x00"))
	f.Add([]byte{0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, raw []byte) {
		files, unread, err := parseFindOutput(raw)
		if err != nil {
			if files != nil || unread != nil {
				t.Fatalf("%v, and yet %v and %q", err, files, unread)
			}
			return
		}
		if len(files)+len(unread) > bytes.Count(raw, []byte{0})/findFieldCount {
			t.Fatalf("%d files and %d places from %q", len(files), len(unread), raw)
		}
		for _, m := range files {
			unread = append(unread, m.Path)
		}
		for _, name := range unread {
			if strings.Contains(name, "\n") {
				t.Fatalf("the name %q holds a newline", name)
			}
		}
	})
}
