//go:build linux

package dircachefilehash

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// The TC numbers are those of task 45.

// --- fixtures ---------------------------------------------------------------

// longPath gives a path of n bytes, with fill in every byte of its names.
func longPath(n int, fill string) string {
	var b strings.Builder
	for ; n > 255; n -= 201 {
		b.WriteString(strings.Repeat(fill, 200) + "/")
	}
	return b.String() + strings.Repeat(fill, n)
}

// openPathLen is the length of the longest path below root that can be opened.
func openPathLen(root string) int { return format.MaxPathLen - len(root) - 1 }

// writeLongFile makes a file whose path may be too long to be opened at once.
func writeLongFile(t *testing.T, root, rel string) {
	t.Helper()
	dir, err := unix.Open(root, unix.O_DIRECTORY, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Split(rel, "/")
	last := len(names) - 1
	for _, name := range names[:last] {
		err := unix.Mkdirat(dir, name, 0o755)
		if errors.Is(err, unix.EILSEQ) || errors.Is(err, unix.EINVAL) {
			t.Skipf("the file system refuses the name: %v", err)
		}
		if err != nil && !errors.Is(err, unix.EEXIST) {
			t.Fatal(err)
		}
		next, err := unix.Openat(dir, name, unix.O_DIRECTORY, 0)
		if err != nil {
			t.Fatal(err)
		}
		_ = unix.Close(dir)
		dir = next
	}
	defer func() { _ = unix.Close(dir) }()
	fd, err := unix.Openat(dir, names[last], unix.O_CREAT|unix.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unix.Close(fd) }()
	if _, err := unix.Write(fd, []byte("long")); err != nil {
		t.Fatal(err)
	}
}

// firstTooLong is the shallowest part of rel that cannot be opened below root.
func firstTooLong(root, rel string) string {
	for i := range rel {
		if rel[i] == '/' && i > openPathLen(root) {
			return rel[:i]
		}
	}
	return rel
}

// --- files on disk ------------------------------------------------------------

// TC-1.
func TestLongPathIsRecorded(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		root, s := unreadSide(t, kind)
		long := []string{longPath(3951, "p"), longPath(3952, "q"), longPath(openPathLen(root), "r")}
		for _, rel := range long {
			writeLongFile(t, root, rel)
		}
		wantWarnings(t, s.apply(t).Warnings)
		before := entriesOf(t, s.ms.IndexFile)
		if len(before) != len(unreadTree)+len(long) {
			t.Fatalf("main.idx holds %d entries", len(before))
		}
		if res := s.status(t); res.HasChanges() {
			t.Errorf("status after update: %d modified, %d added, %d deleted", len(res.Modified), len(res.Added), len(res.Deleted))
		}

		last := long[2]
		writeFile(t, root, last, "changed content")
		if res := s.status(t); !slices.Equal(res.Modified, []string{last}) {
			t.Errorf("status names %d modified files", len(res.Modified))
		}
		s.apply(t, last)
		after := entriesOf(t, s.ms.IndexFile)
		if after[last] == before[last] {
			t.Error("the changed file was not recorded")
		}
		sameEntries(t, "main.idx, the rest", without(after, last), without(before, last))

		mustRemove(t, root, last)
		if res := s.status(t); !slices.Equal(res.Deleted, []string{last}) {
			t.Errorf("status names %d deleted files", len(res.Deleted))
		}
	})
}

// TC-5, TC-8: a file that cannot be opened by its path is an unread place.
func TestTooLongPathIsUnread(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		root, s := unreadSide(t, kind)
		before := entriesOf(t, s.ms.IndexFile)
		rel := longPath(4200, "p")
		writeLongFile(t, root, rel)
		place := rel // find does not open it by its path
		if kind != "shell" {
			place = firstTooLong(root, rel)
		}
		wantWarnings(t, s.status(t).Warnings, place)
		wantWarnings(t, s.apply(t).Warnings, place)
		wantWarnings(t, s.apply(t, "out").Warnings)
		sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
	})
}

// TC-5, TC-8: the tree moves to where its longest path cannot be opened.
func TestPathBecomesTooLong(t *testing.T) {
	for _, kind := range []string{"local", "wire"} {
		t.Run(kind, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "root")
			writeFile(t, root, "a.txt", "a")
			rel := longPath(openPathLen(root), "p")
			writeLongFile(t, root, rel)
			s := openUnreadSide(t, kind, root)
			s.apply(t)
			before := entriesOf(t, s.ms.IndexFile)
			_ = s.repo.Close()

			deeper := filepath.Join(filepath.Dir(root), "deeper")
			if err := os.Mkdir(deeper, 0o755); err != nil {
				t.Fatal(err)
			}
			deeper = filepath.Join(deeper, "root")
			if err := os.Rename(root, deeper); err != nil {
				t.Fatal(err)
			}
			moved := &side{}
			if kind == "local" {
				moved.ms = NewMetaStore(deeper, filepath.Dir(s.ms.MetaDir))
				moved.repo = newLocalRepo(moved.ms)
			} else {
				repo := newInProcessWireRepo(t, deeper, s.ms.MetaDir, RepoURI{Scheme: "ssh", Host: "fixture", Path: deeper})
				moved.ms, moved.repo = repo.ms, repo
			}
			t.Cleanup(func() { _ = moved.repo.Close() })

			res := moved.status(t)
			wantWarnings(t, res.Warnings, rel)
			if res.HasChanges() {
				t.Errorf("status: %d modified, %d added, %d deleted", len(res.Modified), len(res.Added), len(res.Deleted))
			}
			wantWarnings(t, moved.apply(t).Warnings, rel)
			sameEntries(t, "main.idx", entriesOf(t, moved.ms.IndexFile), before)
		})
	}
}

// TC-7: JSON makes three bytes of each that is not UTF-8, so a file that can be
// opened may come with a name that is too long, and is not the real one.
func TestLongNameThatJSONChanged(t *testing.T) {
	root, s := unreadSide(t, "wire")
	rel := longPath(2000, "\xff")
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o755); err != nil {
		t.Skipf("the file system refuses the name: %v", err)
	}
	wantWarnings(t, s.apply(t).Warnings) // directories only
	wantWarnings(t, s.status(t).Warnings)

	writeFile(t, root, rel, "x")
	runFails(t, s, "status", "not valid UTF-8")
	runFails(t, s, "update", "not valid UTF-8")
}

// TC-7: shell mode has the real name.
func TestLongNameNotUTF8InShellMode(t *testing.T) {
	for _, fill := range []string{"\xff", "\uFFFD"} {
		t.Run(fmt.Sprintf("%q", fill), func(t *testing.T) {
			root, s := unreadSide(t, "shell")
			before := entriesOf(t, s.ms.IndexFile)
			name := strings.Repeat(fill, 200/len(fill))
			rel := strings.Repeat(name+"/", 21) + "f"
			writeLongFile(t, root, rel)
			wantWarnings(t, s.apply(t).Warnings, rel)
			sameEntries(t, "main.idx", entriesOf(t, s.ms.IndexFile), before)
		})
	}
}

// --- replies ------------------------------------------------------------------

// TC-6, and the escape sequence of TC-11.
func TestReplyWithLongNames(t *testing.T) {
	_, s := unreadSide(t, "wire")
	before := entriesOf(t, s.ms.IndexFile)
	longest := strings.Repeat("l", format.MaxPathLen)
	dir := strings.Repeat("m", format.MaxPathLen+1)
	file := "n\x1b[31m" + strings.Repeat("n", format.MaxPathLen)
	place := strings.Repeat("p", format.MaxPathLen+1)
	s.driver.editReply = func(r *ScanResponse) {
		like := r.Files[slices.IndexFunc(r.Files, func(m FileMeta) bool { return m.Path == "in/a.txt" })]
		for _, name := range []string{longest, dir, dir + "/f", file} {
			meta := like
			meta.Path = name
			if name == dir {
				meta.Kind = FileKindDir
			}
			r.Files = append(r.Files, meta)
		}
		slices.SortFunc(r.Files, func(a, b FileMeta) int { return strings.Compare(a.Path, b.Path) })
		r.Unread = append(r.Unread, place)
	}
	s.driver.onHash = func(ctx context.Context, req HashRequest) (*HashResponse, error) {
		if req.Paths[0] != longest {
			t.Errorf("hashed a file that did not change, or is too long: %.20q", req.Paths[0])
		}
		req.Paths = []string{"in/a.txt"}
		resp, err := s.driver.WireDriver.HashFiles(ctx, req)
		if err == nil {
			resp.Digests[0].Path = longest
		}
		return resp, err
	}
	wantWarnings(t, s.apply(t, "out").Warnings)
	sameEntries(t, "main.idx after out", entriesOf(t, s.ms.IndexFile), before)

	for range 2 {
		wantWarnings(t, s.apply(t).Warnings, dir+"/f", file, place)
		after := entriesOf(t, s.ms.IndexFile)
		if after[longest] == "" {
			t.Error("the longest name was not recorded")
		}
		sameEntries(t, "main.idx, the rest", without(after, longest), before)
	}
	res := s.status(t)
	wantWarnings(t, res.Warnings, dir+"/f", file, place)
	if res.HasChanges() {
		t.Errorf("status: %d modified, %d added, %d deleted", len(res.Modified), len(res.Added), len(res.Deleted))
	}
}

// TC-11: a long name passes no other check that a short one would not.
func TestReplyWithLongBadNames(t *testing.T) {
	_, s := unreadSide(t, "wire")
	long := strings.Repeat("n", format.MaxPathLen+1)
	files := func(names ...string) func(*ScanResponse) {
		return func(r *ScanResponse) {
			r.Files = nil
			for _, name := range names {
				r.Files = append(r.Files, FileMeta{Path: name, Kind: FileKindRegular})
			}
		}
	}
	places := func(name string) func(*ScanResponse) {
		return func(r *ScanResponse) { r.Unread = []string{name} }
	}
	type badReply struct {
		name, bad string
		edit      func(*ScanResponse)
	}
	cases := append(make([]badReply, 0, 13),
		badReply{"repeated", long, files(long, long)},
		badReply{"out of order", long, files("z", long)},
		badReply{"listed and unread", long, func(r *ScanResponse) { files(long)(r); places(long)(r) }},
	)
	for name, bad := range map[string]string{
		"not clean": "a//" + long, "parent inside": "in/../" + long, "absolute": "/" + long, "above": "../" + long, "NUL": long + "\x00",
	} {
		cases = append(cases, badReply{name + " file", bad, files(bad)}, badReply{name + " place", bad, places(bad)})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s.driver.editReply = nil
			s.status(t)
			s.driver.editReply = tc.edit
			runFails(t, s, "update", fmt.Sprintf("%q", tc.bad))
		})
	}
}

// TC-13. A reply is one line for each file, with "/" at the end for a directory.
func FuzzScanReplyNames(f *testing.F) {
	fits, tooLong := strings.Repeat("n", format.MaxPathLen), strings.Repeat("n", format.MaxPathLen+1)
	f.Add("a\nin/\nin/b", "c", "in")
	f.Add(fits, "", "")
	f.Add(tooLong, "", "")
	f.Add(fits+"/\n"+fits+"/f", "in", "")
	f.Add(tooLong+"/\n"+tooLong+"/f", "in", "")
	f.Add("in/"+tooLong+"\nout/"+tooLong, "out", "in")
	f.Add("in/"+tooLong+"/\nin/"+tooLong+"/f\nout/"+tooLong+"/\nout/"+tooLong+"/f", "", "in")
	f.Fuzz(func(t *testing.T, lines, place, path string) {
		resp := &ScanResponse{}
		for line := range strings.SplitSeq(lines, "\n") {
			meta := FileMeta{Path: line, Kind: FileKindRegular}
			if name, isDir := strings.CutSuffix(line, "/"); isDir {
				meta = FileMeta{Path: name, Kind: FileKindDir}
			}
			resp.Files = append(resp.Files, meta)
		}
		if place != "" {
			resp.Unread = []string{place}
		}
		var paths []string
		if path != "" {
			paths = []string{path}
		}
		var unread unreadPlaces
		if checkScanReply(resp.Files) != nil || addReplyUnread(&unread, resp, paths) != nil {
			return
		}
		all := slices.Clone(resp.Files)
		told := unread.places()
		kept := takeTooLong(&unread, resp.Files, paths)
		var want []FileMeta
		for _, m := range all {
			switch {
			case BESizeFromPathLen(len(m.Path)) <= format.MaxEntrySize:
				want = append(want, m)
			case m.Kind != FileKindDir && insidePaths(paths, m.Path):
				told = append(told, m.Path)
			}
		}
		if !slices.Equal(kept, want) {
			t.Errorf("%d files are left, want %d", len(kept), len(want))
		}
		slices.Sort(told)
		if got := unread.places(); !slices.Equal(got, slices.Compact(told)) {
			t.Errorf("%d unread places, want %d", len(got), len(told))
		}
	})
}

// --- the checks of an entry -----------------------------------------------------

// TC-2. TestLongestNameLoads has the loader.
func TestEntryChecksShareOneLimit(t *testing.T) {
	checks := map[string]func([]byte) error{
		"ValidateEntry": func(b []byte) error { return (*binaryEntry)(ptrAt(b, 0)).ValidateEntry() },
		"NewSafeEntry": func(b []byte) error {
			_, err := format.NewSafeEntry(b, 0, 0, format.CurrentIndexVersion)
			return err
		},
		"validateEntryStructure": func(b []byte) error { return validateEntryStructure((*binaryEntry)(ptrAt(b, 0)), 0) },
		"NewValidatedEntry": func(b []byte) error {
			_, err := NewValidatedEntry(b, 0, 0, format.CurrentIndexVersion)
			return err
		},
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) {
			if err := check(layEntryBytes(strings.Repeat("n", format.MaxPathLen), 1, 1)); err != nil {
				t.Errorf("the longest path: %v", err)
			}
			tooLong := layEntryBytes(strings.Repeat("n", format.MaxPathLen+1), 1, 1)
			if err := check(tooLong); err == nil || !strings.Contains(err.Error(), fmt.Sprint(len(tooLong))) {
				t.Errorf("a byte more: %v", err)
			}
		})
	}
}

// layV3Index gives an index of version 3 with one entry: Dev and Ino had 4
// bytes each, where they have 8 now.
func layV3Index(path string) []byte {
	b := layEntryBytes(path, 1, 2)
	dev, ino, mode := unsafe.Offsetof(binaryEntry{}.Dev), unsafe.Offsetof(binaryEntry{}.Ino), unsafe.Offsetof(binaryEntry{}.Mode)
	entry := slices.Concat(b[:dev+4], b[ino:ino+4], b[mode:format.MinEntrySize()], []byte(path), []byte{0})
	entry = append(entry, make([]byte, (8-len(entry)%8)%8)...)
	(*binaryEntry)(ptrAt(b, 0)).Size = format.RecordSize(len(entry))
	copy(entry, b[:4])
	header := clearClean(layHeaderBytes(1))
	(*indexHeader)(ptrAt(header, 0)).Version = 3
	return append(header, entry...)
}

// TC-3: an entry grows by 8 bytes when it is read, so what fitted in version 3
// may not fit now.
func TestLongPathInOldFormat(t *testing.T) {
	for _, extra := range []int{0, 1} {
		t.Run(fmt.Sprint(format.MaxPathLen+extra), func(t *testing.T) {
			subject := filepath.Join(t.TempDir(), "main.idx")
			path := strings.Repeat("n", format.MaxPathLen+extra)
			before := layV3Index(path)
			if err := os.WriteFile(subject, before, 0o600); err != nil {
				t.Fatal(err)
			}
			withMS(t, t.TempDir(), func(ms *MetaStore) {
				if _, err := ms.loadIndexShared(subject); (err == nil) != (extra == 0) {
					t.Errorf("load: %v", err)
				}
			})
			_, discarded, err := ProcessEntriesWithWorkflow(subject, map[string]bool{}, "", "", FixEntryFlags{Quiet: true, EditInPlace: true, Force: true})
			if extra == 0 {
				if err != nil || discarded != 0 {
					t.Fatalf("repair: %d discarded, %v", discarded, err)
				}
				if got := sortedPaths(entriesOf(t, subject)); !slices.Equal(got, []string{path}) {
					t.Errorf("the repaired index holds %d entries", len(got))
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "too long") {
				t.Errorf("repair: %v", err)
			}
			if !bytes.Equal(readBytes(t, subject), before) {
				t.Error("the repair changed the index")
			}
		})
	}
}

// --- dcfhfix --------------------------------------------------------------------

func fixInPlace(t *testing.T, subject string, cmd FixCommand) error {
	t.Helper()
	req := FixRequest{Mode: FixModeAuto, Commands: []FixCommand{cmd}, Flags: FixEntryFlags{Quiet: true, EditInPlace: true, Force: true}}
	_, err := RunFix(t.Context(), []IndexRef{{Path: subject, Type: RefTypeFile}}, req, "", os.Stderr)
	return err
}

func appendCommand(t *testing.T, path string) FixCommand {
	t.Helper()
	value, err := json.Marshal(EntryJSON{Path: path, Hash: strings.Repeat("1", 40), HashType: 1, MTime: "0", CTime: "0"})
	if err != nil {
		t.Fatal(err)
	}
	return FixCommand{Op: FixOpEntryAppend, Value: string(value)}
}

// TC-4. At 70000 bytes the size is also over the limit of RelativePath, which
// panics.
func TestAppendLongPath(t *testing.T) {
	for _, n := range []int{format.MaxPathLen, format.MaxPathLen + 1, 70000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			subject := filepath.Join(dir, "main.idx")
			buildSubject(t, subject, "a.txt")
			before := readBytes(t, subject)
			path := strings.Repeat("n", n)
			err := fixInPlace(t, subject, appendCommand(t, path))
			if n == format.MaxPathLen {
				if err != nil {
					t.Fatal(err)
				}
				if got := sortedPaths(entriesOf(t, subject)); !slices.Equal(got, []string{"a.txt", path}) {
					t.Errorf("the index holds %d entries", len(got))
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%q", path)) || !strings.Contains(err.Error(), fmt.Sprintf("%d bytes", n)) {
				t.Errorf("error %.300v", err)
			}
			if !bytes.Equal(readBytes(t, subject), before) {
				t.Error("the index changed")
			}
			if files, _ := os.ReadDir(dir); len(files) != 1 {
				t.Errorf("%d files are left", len(files))
			}
		})
	}
}

// TC-9.
func TestFixKeepsLongestPath(t *testing.T) {
	longest := strings.Repeat("n", format.MaxPathLen)
	commands := map[string]FixCommand{
		"edit":   {Op: FixOpEntryEdit, Field: "uid", Value: "7", Paths: []string{"a.txt"}},
		"append": appendCommand(t, "z.txt"),
		"remove": {Op: FixOpEntryRemove, Paths: []string{"a.txt"}},
	}
	for name, cmd := range commands {
		for _, damaged := range []string{"", "m.txt", longest} {
			t.Run(fmt.Sprintf("%s/damaged=%.5s", name, damaged), func(t *testing.T) {
				subject := filepath.Join(t.TempDir(), "main.idx")
				buildSubject(t, subject, "a.txt", "m.txt", longest, "o.txt")
				before := entriesOf(t, subject)
				if damaged != "" {
					data := readBytes(t, subject)
					data = bytes.Replace(data, []byte(damaged), make([]byte, len(damaged)), 1)
					if err := os.WriteFile(subject, data, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if err := fixInPlace(t, subject, cmd); err != nil {
					t.Fatal(err)
				}
				sameEntries(t, "main.idx, the rest", without(entriesOf(t, subject), "a.txt", "z.txt"), without(before, "a.txt", damaged))
			})
		}
	}
}
