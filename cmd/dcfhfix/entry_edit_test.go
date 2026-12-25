package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repoFixture lays the one-entry index into a .dcfh folder and returns both, and
// the bytes of the index.
func repoFixture(t *testing.T) (metaDir, idx string, data []byte) {
	t.Helper()
	metaDir = filepath.Join(t.TempDir(), ".dcfh")
	if err := os.Mkdir(metaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	idx = filepath.Join(metaDir, "main.idx")
	return metaDir, idx, writeFixtureIndex(t, idx)
}

// assertOnlyIndex checks that metaDir holds the index with these bytes and
// nothing else.
func assertOnlyIndex(t *testing.T, metaDir, idx string, want []byte) {
	t.Helper()
	files, err := os.ReadDir(metaDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("%d files in .dcfh, want the index alone", len(files))
	}
	got, err := os.ReadFile(idx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("the index changed")
	}
}

func TestEntryEdit_RefusedChangesNothing(t *testing.T) {
	cases := []struct {
		field, value string
		want         []string
	}{
		{"dev", "7", []string{"dev", "remove", "append"}},
		{"ino", "7", []string{"ino", "remove", "append"}},
		{"hash", "1111111111111111111111111111111111111111", []string{"hash", "remove", "append"}},
		{"hash_type", "1", []string{"hash_type", "remove", "append"}},
		{"path", "x", []string{"path"}},
		{"size", "7", []string{"size"}},
		{"json", `{"uid":7}`, []string{"json", "not yet implemented"}},
		{"b\x1bogus", "7", []string{`"b\x1bogus"`}},
		{"uid", "many", []string{"uid"}},
		{"flag_is_deleted", "may\x1bbe", []string{"flag_is_deleted", `may\x1bbe`}},
	}
	for _, tc := range cases {
		for _, flags := range [][]string{nil, {"--dry-run"}} {
			t.Run(strings.Join(append([]string{tc.field}, flags...), " "), func(t *testing.T) {
				metaDir, idx, before := repoFixture(t)
				err := dispatchCommand("entry", idx, []string{"edit", tc.field, tc.value, fixtureEntryPath}, optsWith(t, flags...))
				if err == nil {
					t.Fatal("expected an error")
				}
				for _, want := range tc.want {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q lacks %q", err, want)
					}
				}
				if strings.ContainsRune(err.Error(), '\x1b') {
					t.Errorf("raw control character in %q", err)
				}
				assertOnlyIndex(t, metaDir, idx, before)
			})
		}
	}
}

func TestEntryCommands_NoMatchChangesNothing(t *testing.T) {
	for name, args := range map[string][]string{
		"edit":   {"edit", "uid", "7", "none"},
		"remove": {"remove", "none"},
	} {
		t.Run(name, func(t *testing.T) {
			metaDir, idx, before := repoFixture(t)
			err := dispatchCommand("entry", idx, args, optsWith(t))
			if err == nil {
				t.Fatal("expected an error")
			}
			for _, want := range []string{"no matching entries found", "index was not changed"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q lacks %q", err, want)
				}
			}
			assertOnlyIndex(t, metaDir, idx, before)
		})
	}
}

// A command that finds nothing must not hide the last real edit from fixes pop.
func TestFixesPop_AfterNoMatch(t *testing.T) {
	_, idx, before := repoFixture(t)
	opts := optsWith(t, "--quiet")
	if err := dispatchCommand("entry", idx, []string{"edit", "uid", "7", fixtureEntryPath}, opts); err != nil {
		t.Fatal(err)
	}
	if err := dispatchCommand("entry", idx, []string{"edit", "uid", "8", "none"}, opts); err == nil {
		t.Fatal("expected an error")
	}
	if err := dispatchCommand("fixes", idx, []string{"pop"}, opts); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(idx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Error("fixes pop did not bring back the index before the edit")
	}
}

func TestHelp_NamesTheEditableFields(t *testing.T) {
	want := []string{"ctime", "mtime", "mode", "uid", "gid", "file_size", "flag_is_deleted"}
	cases := []struct {
		name       string
		show       func()
		start, end string // of the list of fields
	}{
		{"--help", showHelp, "  Entry:", "\n"},
		{"help entry", showEntryHelp, "Editable Fields:\n", "\n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			help, _ := captureOutput(t, tc.show)
			_, list, _ := strings.Cut(help, tc.start)
			list, _, _ = strings.Cut(list, tc.end)
			var got []string
			for line := range strings.Lines(list) {
				names, _, _ := strings.Cut(strings.TrimSpace(line), "  ")
				got = append(got, strings.Split(names, ", ")...)
			}
			if !slices.Equal(got, want) {
				t.Errorf("the help lists the fields %q, want %q", got, want)
			}
			for _, wrong := range []string{"hashtype", "nanoseconds", "entry edit json", "entry edit hash", "  edit json <json> <path>"} {
				if strings.Contains(help, wrong) {
					t.Errorf("the help still says %q", wrong)
				}
			}
		})
	}
}
