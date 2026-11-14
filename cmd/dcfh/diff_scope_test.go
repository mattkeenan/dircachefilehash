package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

// newCLIRepo builds the dcfh binary and a repo holding a.go, a_test.go
// and b.txt, indexed; then adds new.go, new_test.go and junk.tmp on disk.
func newCLIRepo(t *testing.T) (bin, repo string) {
	t.Helper()
	bin = buildDcfhBinary(t)
	repo = t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.go", "a")
	write("a_test.go", "at")
	write("b.txt", "b")
	if out, err := runDcfhIn(t, bin, repo, "init", "."); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if out, err := runDcfhIn(t, bin, repo, "update"); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	write("new.go", "n")
	write("new_test.go", "nt")
	write("junk.tmp", "j")
	return bin, repo
}

// FR8: diff's filter surface narrows the report exactly as status's does.
func TestDiffFiltersMatchStatus(t *testing.T) {
	bin, repo := newCLIRepo(t)
	cases := [][]string{
		{"--name", "*.go"},
		{"--print", "--name", "*.go", "--ignore", "--name", "*_test.go"},
		{"--ignore", "--name", "*.tmp"},
		{"--no-ignore-file"},
	}
	for _, filt := range cases {
		st, err := runDcfhIn(t, bin, repo, append([]string{"status"}, filt...)...)
		if err != nil {
			t.Fatalf("status %v: %v\n%s", filt, err, st)
		}
		df, err := runDcfhIn(t, bin, repo, append([]string{"diff", "main..filesystem"}, filt...)...)
		if err != nil {
			t.Fatalf("diff %v: %v\n%s", filt, err, df)
		}
		if st != df {
			t.Errorf("filter %v: diff output differs from status\nstatus:\n%s\ndiff:\n%s", filt, st, df)
		}
	}
}

// --ignore short-circuits the walker: an ignored file is never hashed into
// cache.idx (the CLAUDE.md "status hashes files" invariant, at its edge).
func TestDiffIgnoreSkipsCacheWrite(t *testing.T) {
	bin, repo := newCLIRepo(t)
	if out, err := runDcfhIn(t, bin, repo, "diff", "main..filesystem", "--ignore", "--name", "*.tmp"); err != nil {
		t.Fatalf("diff: %v\n%s", err, out)
	}
	var paths []string
	if err := dcfh.IterateIndexFile(filepath.Join(repo, ".dcfh", "cache.idx"), func(e *dcfh.EntryInfo, _ string) bool {
		paths = append(paths, e.Path)
		return true
	}); err != nil {
		t.Fatalf("read cache.idx: %v", err)
	}
	joined := strings.Join(paths, ",")
	if strings.Contains(joined, "junk.tmp") {
		t.Errorf("ignored junk.tmp reached cache.idx: %s", joined)
	}
	if !strings.Contains(joined, "new.go") {
		t.Errorf("cache.idx missing new.go — scan did not run? %s", joined)
	}
}

func TestDiffArgErrors(t *testing.T) {
	bin := buildDcfhBinary(t)
	outside := t.TempDir() // not a repo: arity/scope errors must win
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"diff", "--ignore", "--name", "x", "main"}, `unexpected positional args ["main"]: positional arguments must precede the first --print/--ignore marker`},
		{[]string{"diff", "a..b..c"}, "exactly one '..'"},
		{[]string{"diff", "a", "b", "c"}, "at most two"},
		{[]string{"diff", "--ignore", "--name", "x", "--meta-dir=/elsewhere"}, "must precede the first --print/--ignore marker"},
	}
	for _, c := range cases {
		out, err := runDcfhIn(t, bin, outside, c.args...)
		if err == nil {
			t.Errorf("%v: expected failure\n%s", c.args, out)
			continue
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("%v: output lacks %q:\n%s", c.args, c.want, out)
		}
	}
}

// --json/non-TTY keeps --interactive-tree silently inert, for both commands.
func TestInteractiveTreeInertWhenPiped(t *testing.T) {
	bin, repo := newCLIRepo(t)
	for _, args := range [][]string{
		{"status", "--json", "--interactive-tree"},
		{"diff", "--json", "--interactive-tree"},
		{"diff", "main", "cache", "--interactive-tree"},
	} {
		out, err := runDcfhIn(t, bin, repo, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		if strings.Contains(out, "interactive tree") {
			t.Errorf("%v: tree was attempted:\n%s", args, out)
		}
	}
}

func TestDiffHelpShowsFilterSurface(t *testing.T) {
	bin := buildDcfhBinary(t)
	out, err := runDcfhIn(t, bin, t.TempDir(), "diff", "--help")
	if err != nil {
		t.Fatalf("diff --help: %v\n%s", err, out)
	}
	for _, want := range []string{"--name", "--print", "--ignore", "--no-ignore-file", "--interactive-tree", "<left>..<right>"} {
		if !strings.Contains(out, want) {
			t.Errorf("diff --help lacks %q", want)
		}
	}
}
