package dircachefilehash

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests that an entry edit or remove which cannot be done changes nothing.

// fixSubject lays main.idx with the given paths into a fresh .dcfh folder.
func fixSubject(t *testing.T, paths ...string) (metaDir, subject string) {
	t.Helper()
	metaDir = recoveryMetaDir(t)
	subject = filepath.Join(metaDir, MainIndex)
	if len(paths) > 0 {
		buildSubject(t, subject, paths...)
	}
	return metaDir, subject
}

// folderState maps each path below dir to its content, or to its type if it is
// not a regular file.
func folderState(t *testing.T, dir string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			state[path] = d.Type().String()
			return nil
		}
		data, err := os.ReadFile(path)
		state[path] = "file:" + string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func assertFolder(t *testing.T, dir string, want map[string]string) {
	t.Helper()
	got := folderState(t, dir)
	for path, content := range got {
		if before, ok := want[path]; !ok {
			t.Errorf("%s is new", path)
		} else if content != before {
			t.Errorf("%s changed", path)
		}
	}
	for path := range want {
		if _, ok := got[path]; !ok {
			t.Errorf("%s is gone", path)
		}
	}
}

// nullPath overwrites one path in the index, so that its entry cannot be read.
func nullPath(t *testing.T, subject, path string) {
	t.Helper()
	data := readBytes(t, subject)
	i := bytes.Index(data, []byte(path))
	if i < 0 {
		t.Fatalf("path %q not in the index", path)
	}
	copy(data[i:], make([]byte, len(path)))
	if err := os.WriteFile(subject, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func runFixCommands(subject, writeRoot string, cmds ...FixCommand) (*FixResult, error) {
	return runFixRequest(subject, writeRoot, fixRequest(cmds...))
}

func fixRequest(cmds ...FixCommand) FixRequest {
	return FixRequest{Mode: FixModeAuto, Backup: true, Commands: cmds, Flags: FixEntryFlags{Quiet: true}}
}

func runFixRequest(subject, writeRoot string, req FixRequest) (*FixResult, error) {
	refs := []IndexRef{{Path: subject, Type: RefTypeFile}}
	return RunFix(context.Background(), refs, req, writeRoot, io.Discard)
}

func editCommand(field, value, path string) FixCommand {
	return FixCommand{Op: FixOpEntryEdit, Field: field, Value: value, Paths: []string{path}}
}

func TestRunFix_RefusedEntryEditChangesNothing(t *testing.T) {
	const hash = "1111111111111111111111111111111111111111"
	cases := []struct {
		name, field, value string
		want               []string
	}{
		{"dev", "dev", "7", []string{"dev", "remove", "append"}},
		{"ino", "ino", "7", []string{"ino", "remove", "append"}},
		{"hash", "hash", hash, []string{"hash", "remove", "append"}},
		{"hash_type", "hash_type", "1", []string{"hash_type", "remove", "append"}},
		{"path", "path", "b.txt", []string{"path"}},
		{"size", "size", "7", []string{"size"}},
		{"json", "json", `{"uid":7}`, []string{"json", "not yet implemented"}},
		{"unknown", "bogus", "7", []string{`"bogus"`}},
		{"control character", "b\x1bogus", "7", []string{`"b\x1bogus"`}},
		{"bad ctime", "ctime", "soon", []string{"ctime"}},
		{"bad mtime", "mtime", "soon", []string{"mtime"}},
		{"bad mode", "mode", "rw", []string{"mode"}},
		{"bad uid", "uid", "-1", []string{"uid"}},
		{"bad gid", "gid", "4294967296", []string{"gid"}},
		{"bad file_size", "file_size", "big", []string{"file_size"}},
		{"bad flag", "flag_is_deleted", "may\x1bbe", []string{"flag_is_deleted", `may\x1bbe`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			metaDir, subject := fixSubject(t, "a.txt", "b.txt")
			before := folderState(t, metaDir)

			refused := editCommand(tc.field, tc.value, "a.txt")
			requests := map[string][]FixCommand{
				"alone":              {refused},
				"after a valid edit": {editCommand("uid", "7", "b.txt"), refused},
			}
			for name, cmds := range requests {
				res, err := runFixCommands(subject, "", cmds...)
				if err == nil {
					t.Fatalf("%s: expected an error", name)
				}
				for _, want := range tc.want {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("%s: error %q lacks %q", name, err, want)
					}
				}
				if strings.ContainsRune(err.Error(), '\x1b') {
					t.Errorf("%s: raw control character in %q", name, err)
				}
				if *res != (FixResult{}) {
					t.Errorf("%s: result = %+v, want zero", name, *res)
				}
				assertFolder(t, metaDir, before)
			}
		})
	}
}

func TestRunFix_EntryEditChangesOnlyItsField(t *testing.T) {
	const seconds = 1700000000
	wall, err := ParseTimeValue("1700000000")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		field, value string
		apply        func(e *binaryEntry)
	}{
		{"ctime", "1700000000", func(e *binaryEntry) { e.CTimeWall = wall }},
		{"mtime", "2023-11-14T22:13:20Z", func(e *binaryEntry) { e.MTimeWall = wall }},
		{"mode", "0600", func(e *binaryEntry) { e.Mode = 0o600 }},
		{"uid", "7", func(e *binaryEntry) { e.UID = 7 }},
		{"gid", "0x10", func(e *binaryEntry) { e.GID = 16 }},
		{"file_size", "99", func(e *binaryEntry) { e.FileSize = 99 }},
		{"flag_is_deleted", "yes", func(e *binaryEntry) { e.EntryFlags |= EntryFlagDeleted }},
	}
	if got := timeFromWall(wall).Unix(); got != seconds {
		t.Fatalf("a time is read as %d seconds, want %d", got, seconds)
	}
	for _, tc := range cases {
		t.Run(tc.field, func(t *testing.T) {
			_, subject := fixSubject(t, "a.txt", "b.txt")
			before := rawEntriesOf(t, subject)
			original := readBytes(t, subject)

			res, err := runFixCommands(subject, "", editCommand(tc.field, tc.value, "b.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if res.RepairsApplied != 1 {
				t.Errorf("RepairsApplied = %d, want 1", res.RepairsApplied)
			}

			tc.apply(before[1].Entry)
			after := rawEntriesOf(t, subject)
			if len(after) != 2 {
				t.Fatalf("%d entries after the edit, want 2", len(after))
			}
			for i := range after {
				if after[i].Path != before[i].Path || *after[i].Entry != *before[i].Entry {
					t.Errorf("entry %d = %q %+v, want %q %+v", i, after[i].Path, *after[i].Entry, before[i].Path, *before[i].Entry)
				}
			}
			assertOneBackup(t, subject, original)
		})
	}
}

func rawEntriesOf(t *testing.T, subject string) []*ValidatedEntry {
	t.Helper()
	entries, _, _, discarded, err := collectForEdit(subject, nil, "", "", FixEntryFlags{Quiet: true})
	if err != nil || discarded != 0 {
		t.Fatalf("read %s: %d discarded, %v", subject, discarded, err)
	}
	return entries
}

func assertOneBackup(t *testing.T, subject string, want []byte) {
	t.Helper()
	backups, err := ListBackups(subject)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("%d backups, want 1", len(backups))
	}
	if !bytes.Equal(readBytes(t, backups[0].BackupFile), want) {
		t.Error("the backup is not the index before the command")
	}
}

func TestRunFix_EntryRemoveBacksUpFirst(t *testing.T) {
	_, subject := fixSubject(t, "a.txt", "b.txt")
	original := readBytes(t, subject)
	if _, err := runFixCommands(subject, "", FixCommand{Op: FixOpEntryRemove, Paths: []string{"a.txt"}}); err != nil {
		t.Fatal(err)
	}
	assertOneBackup(t, subject, original)
}

func TestCollectForEdit_FailedEditIsNoDiscard(t *testing.T) {
	_, subject := fixSubject(t, "a.txt", "b.txt")
	collected, _, _, discarded, err := collectForEdit(subject, map[string]bool{"a.txt": true}, "bogus", "7", FixEntryFlags{Quiet: true})
	if err == nil {
		t.Fatal("expected an error")
	}
	if collected != nil || discarded != 0 {
		t.Errorf("%d entries, %d discarded, want none", len(collected), discarded)
	}
}

func TestRunFix_NoMatchWritesNothing(t *testing.T) {
	commands := map[string]FixCommand{
		"edit":   editCommand("uid", "7", "none"),
		"remove": {Op: FixOpEntryRemove, Paths: []string{"none"}},
	}
	for name, cmd := range commands {
		t.Run(name+" sound", func(t *testing.T) {
			metaDir, subject := fixSubject(t, "a.txt", "b.txt")
			assertNoMatch(t, metaDir, subject, cmd)
		})
		t.Run(name+" damaged", func(t *testing.T) {
			metaDir, subject := fixSubject(t, "a.txt", "b.txt")
			nullPath(t, subject, "b.txt")
			assertNoMatch(t, metaDir, subject, cmd)
		})
		t.Run(name+" over the limit", func(t *testing.T) {
			metaDir, subject := fixSubject(t)
			buildCorruptSubject(t, subject, unfixableEntryCap+1)
			before := folderState(t, metaDir)
			assertOverLimit(t, subject, cmd)
			assertFolder(t, metaDir, before)
		})
	}
}

// A match found before the walk gives up is no repair, as nothing is written.
func TestRunFix_MatchBeforeTheLimitIsNoRepair(t *testing.T) {
	commands := map[string]FixCommand{
		"edit":   editCommand("uid", "7", "a.txt"),
		"remove": {Op: FixOpEntryRemove, Paths: []string{"a.txt"}},
	}
	for name, cmd := range commands {
		t.Run(name, func(t *testing.T) {
			paths := make([]string, 1, unfixableEntryCap+2)
			paths[0] = "a.txt"
			for i := range unfixableEntryCap + 1 {
				paths = append(paths, fmt.Sprintf("b%05d.txt", i))
			}
			metaDir, subject := fixSubject(t, paths...)
			for _, path := range paths[1:] {
				nullPath(t, subject, path)
			}
			before := folderState(t, metaDir)
			assertOverLimit(t, subject, cmd)
			assertFolder(t, metaDir, before)
		})
	}
}

func assertOverLimit(t *testing.T, subject string, cmd FixCommand) {
	t.Helper()
	res, err := runFixCommands(subject, "", cmd)
	if err == nil || !strings.Contains(err.Error(), "too many unfixable entries") {
		t.Errorf("error = %v, want too many unfixable entries", err)
	}
	if want := (FixResult{EntriesDiscarded: unfixableEntryCap + 1}); *res != want {
		t.Errorf("result = %+v, want %+v", *res, want)
	}
}

func assertNoMatch(t *testing.T, metaDir, subject string, cmd FixCommand) {
	t.Helper()
	before := folderState(t, metaDir)
	for _, dryRun := range []bool{false, true} {
		req := fixRequest(cmd)
		req.DryRun = dryRun
		res, err := runFixRequest(subject, "", req)
		if err != nil {
			t.Fatal(err)
		}
		if *res != (FixResult{}) {
			t.Errorf("dry run %t: result = %+v, want zero", dryRun, *res)
		}
		assertFolder(t, metaDir, before)
	}
}

func TestRunFix_EntryEditFailuresKeepTheIndex(t *testing.T) {
	cases := map[string]func(t *testing.T, metaDir, subject string){
		"backup": func(t *testing.T, metaDir, _ string) {
			if err := os.WriteFile(filepath.Join(metaDir, "fixes"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"write": func(t *testing.T, _, subject string) {
			// Not empty, as the writer removes an empty folder.
			if err := os.MkdirAll(filepath.Join(subject+".fix.tmp", "in-the-way"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			metaDir, subject := fixSubject(t, "a.txt")
			breakIt(t, metaDir, subject)
			before := readBytes(t, subject)
			res, err := runFixCommands(subject, "", editCommand("uid", "7", "a.txt"))
			if err == nil {
				t.Fatal("expected an error")
			}
			if *res != (FixResult{}) {
				t.Errorf("result = %+v, want zero", *res)
			}
			if !bytes.Equal(readBytes(t, subject), before) {
				t.Error("the index changed")
			}
		})
	}
}

func TestRunFix_BackupFolderOutsideRoot(t *testing.T) {
	metaDir, subject := fixSubject(t, "a.txt")
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(metaDir, "fixes")); err != nil {
		t.Fatal(err)
	}
	before, outsideBefore := folderState(t, metaDir), folderState(t, outside)

	if _, err := runFixCommands(subject, metaDir, editCommand("uid", "7", "a.txt")); err == nil {
		t.Error("expected an error")
	}
	assertFolder(t, metaDir, before)
	assertFolder(t, outside, outsideBefore)
}
