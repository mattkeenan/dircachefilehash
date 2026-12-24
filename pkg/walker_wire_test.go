package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// newInProcessWireRepo spins a RemoteHandler over an io.Pipe pair and
// returns a wireRepo wired to it. root is the remote-side fixture;
// metaDir is the invoker-side .dcfh (must already exist). Delegates to
// the production newWireRepoWithClient so future wiring additions are
// exercised by this test automatically.
func newInProcessWireRepo(t *testing.T, root, metaDir string, uri RepoURI) *wireRepo {
	t.Helper()

	handler, err := NewRemoteHandler(root, "")
	if err != nil {
		t.Fatalf("NewRemoteHandler: %v", err)
	}
	t.Cleanup(func() { _ = handler.Close() })

	ct, si, so := newPipePair()
	wait := runServer(t, handler, si, so)
	t.Cleanup(func() { _ = wait() })

	ms, err := OpenMetaStore("", metaDir)
	if err != nil {
		t.Fatalf("OpenMetaStore(%s): %v", metaDir, err)
	}
	return newWireRepoWithClient(ms, uri, NewWireClient(ct))
}

func TestWireRepoDiffAndApplyAgainstInProcessRemote(t *testing.T) {
	ctx := context.Background()

	root := t.TempDir()
	writes := map[string]string{
		"a.txt":   "alpha",
		"b/c.txt": "bravo-charlie",
		"z.txt":   "zulu",
	}
	for rel, data := range writes {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	invokerMeta := filepath.Join(t.TempDir(), "audit.dcfh")
	uri := RepoURI{Scheme: "ssh", Host: "fixture", Path: root}
	bootstrap, err := createWireRepo(ctx, invokerMeta, uri)
	if err != nil {
		t.Fatalf("createWireRepo: %v", err)
	}
	if err := bootstrap.Close(); err != nil {
		t.Fatalf("bootstrap Close: %v", err)
	}

	repo := newInProcessWireRepo(t, root, invokerMeta, uri)
	defer func() { _ = repo.Close() }()

	diff, err := repo.Diff(ctx, DiffRequest{})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	for _, want := range []string{"a.txt", "b/c.txt", "z.txt"} {
		if !slices.Contains(diff.Added, want) {
			t.Errorf("Diff.Added missing %q; got %v", want, diff.Added)
		}
	}
	if len(diff.Modified) != 0 {
		t.Errorf("Diff.Modified should be empty for initial scan: %v", diff.Modified)
	}

	upd, err := repo.Apply(ctx, ApplyRequest{})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if upd.FileCount < 3 {
		t.Errorf("Apply.FileCount = %d, want >= 3", upd.FileCount)
	}

	// Second Diff on unchanged fixture must be a no-op.
	diff2, err := repo.Diff(ctx, DiffRequest{})
	if err != nil {
		t.Fatalf("Diff (post-apply): %v", err)
	}
	if len(diff2.Added)+len(diff2.Modified)+len(diff2.Deleted) != 0 {
		t.Errorf("second Diff should be clean; got added=%v modified=%v deleted=%v",
			diff2.Added, diff2.Modified, diff2.Deleted)
	}
}

// longestName is the length of the longest name that fits into an entry.
func longestName() int {
	n := 0
	for BESizeFromPathLen(n+1) <= format.MaxEntrySize {
		n++
	}
	return n
}

// Task 42, TC-16.
func TestCheckScanReply(t *testing.T) {
	longest := longestName()
	const utf8Hint = "not valid UTF-8"
	cases := []struct {
		name  string
		paths []string
		bad   string // the refused entry; unused if ok
		ok    bool
	}{
		{"empty name", []string{""}, "", false},
		{"root", []string{"."}, ".", false},
		{"parent", []string{".."}, "..", false},
		{"above the root", []string{"../x"}, "../x", false},
		{"absolute", []string{"/x"}, "/x", false},
		{"parent inside", []string{"c.txt", "in/../c.txt"}, "in/../c.txt", false},
		{"trailing slash", []string{"in/"}, "in/", false},
		{"double slash", []string{"a//b"}, "a//b", false},
		{"NUL byte", []string{"a\x00"}, "a\x00", false},
		{"too long", []string{strings.Repeat("n", longest+1)}, strings.Repeat("n", longest+1), false},
		{"repeated", []string{"a", "b", "b"}, "b", false},
		{"out of order", []string{"b", "a"}, "a", false},
		{"repeated U+FFFD", []string{"\uFFFD", "\uFFFD"}, "\uFFFD", false},

		{"no files", nil, "", true},
		{"longest", []string{strings.Repeat("n", longest)}, "", true},
		{"index order", []string{"in.txt", "in/a.txt"}, "", true},
		{"like an option", []string{"-delete"}, "", true},
		{"line break", []string{"a\nb"}, "", true},
		{"U+FFFD", []string{"\uFFFD"}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := make([]FileMeta, len(tc.paths))
			for i, p := range tc.paths {
				files[i].Path = p
			}
			err := checkScanReply(files)
			if tc.ok {
				if err != nil {
					t.Errorf("refused: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("accepted")
			}
			if !strings.Contains(err.Error(), fmt.Sprintf("%q", tc.bad)) {
				t.Errorf("%q does not quote the name", err)
			}
			if got, want := strings.Contains(err.Error(), utf8Hint), strings.Contains(tc.bad, "\uFFFD"); got != want {
				t.Errorf("%q: mentions UTF-8: %v, want %v", err, got, want)
			}
		})
	}
}
