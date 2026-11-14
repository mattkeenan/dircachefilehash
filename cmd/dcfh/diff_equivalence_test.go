package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

// FR1/FR9: status and every diff spelling of (main, fs-scan) produce
// byte-identical human output, bare and filtered. On the pre-task code
// bare `diff` and the range forms were rejected outright.
func TestStatusDiffByteEquivalence(t *testing.T) {
	bin, repo := newCLIRepo(t)
	spellings := [][]string{{"diff"}, {"diff", "main", "fs-scan"}, {"diff", "main", "filesystem"}, {"diff", "main..filesystem"}}
	for _, filt := range [][]string{nil, {"--name", "*.go"}} {
		want, err := runDcfhIn(t, bin, repo, append([]string{"status"}, filt...)...)
		if err != nil {
			t.Fatalf("status: %v\n%s", err, want)
		}
		for _, sp := range spellings {
			got, err := runDcfhIn(t, bin, repo, append(slices.Clone(sp), filt...)...)
			if err != nil {
				t.Fatalf("%v: %v\n%s", sp, err, got)
			}
			if got != want {
				t.Errorf("%v %v differs from status:\nstatus:\n%s\ngot:\n%s", sp, filt, want, got)
			}
		}
	}
}

// CLAUDE.md "STATUS COMMAND HASHES FILES": status on a dirty tree rewrites
// cache.idx (new inode) with hashed entries — and so does the diff spelling.
func TestStatusAndDiffHashIntoCache(t *testing.T) {
	for _, args := range [][]string{{"status"}, {"diff", "main..filesystem"}} {
		t.Run(args[0], func(t *testing.T) {
			bin, repo := newCLIRepo(t)
			cache := filepath.Join(repo, ".dcfh", "cache.idx")
			before, statErr := os.Stat(cache)
			if out, err := runDcfhIn(t, bin, repo, args...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
			after, err := os.Stat(cache)
			if err != nil {
				t.Fatalf("cache.idx missing after %v: %v", args, err)
			}
			if statErr == nil && os.SameFile(before, after) {
				t.Errorf("%v did not rewrite cache.idx", args)
			}
			hashed := map[string]string{}
			if err := dcfh.IterateIndexFile(cache, func(e *dcfh.EntryInfo, _ string) bool {
				hashed[e.Path] = e.HashStr
				return true
			}); err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{"new.go", "new_test.go"} {
				if h := strings.Trim(hashed[p], "0"); h == "" {
					t.Errorf("%v: %s not hashed into cache.idx (hash %q)", args, p, hashed[p])
				}
			}
		})
	}
}

func jsonKeys(t *testing.T, out string) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Exact key sets, so an accidental addition (deleted_sizes, clean_status)
// fails. -v is passed to prove clean_status reaches no envelope.
func TestJSONEnvelopes(t *testing.T) {
	bin, repo := newCLIRepo(t)
	if out, err := runDcfhIn(t, bin, repo, "snapshot", "create", "--tag", "base"); err != nil {
		t.Fatalf("snapshot: %v\n%s", err, out)
	}
	diffKeys := []string{"added", "deleted", "left", "modified", "right", "summary"}
	cases := []struct {
		args []string
		want []string
	}{
		{[]string{"status", "--json", "-v"}, []string{"added", "deleted", "index_info", "modified", "repository", "summary"}},
		{[]string{"diff", "--json", "-v"}, diffKeys},
		{[]string{"diff", "main", "cache", "--json", "-v"}, diffKeys},
		{[]string{"snapshot", "status", "base", "--json"}, diffKeys},
	}
	for _, c := range cases {
		out, err := runDcfhIn(t, bin, repo, c.args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, out)
		}
		if got := jsonKeys(t, out); !slices.Equal(got, c.want) {
			t.Errorf("%v keys = %v, want %v", c.args, got, c.want)
		}
	}
}

// Labels are alias-folded: the filesystem spelling is reported as fs-scan.
func TestJSONLabelsCanonical(t *testing.T) {
	bin, repo := newCLIRepo(t)
	if out, err := runDcfhIn(t, bin, repo, "snapshot", "create", "--tag", "base"); err != nil {
		t.Fatalf("snapshot: %v\n%s", err, out)
	}
	pairs := [][2][]string{
		{{"diff", "main..filesystem", "--json"}, {"diff", "main", "fs-scan", "--json"}},
		{{"snapshot", "status", "base", "--vs", "filesystem", "--json"}, {"snapshot", "status", "base", "--vs", "fs-scan", "--json"}},
	}
	for _, p := range pairs {
		a, err := runDcfhIn(t, bin, repo, p[0]...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", p[0], err, a)
		}
		b, err := runDcfhIn(t, bin, repo, p[1]...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", p[1], err, b)
		}
		if a != b {
			t.Errorf("%v differs from %v:\n%s\n---\n%s", p[0], p[1], a, b)
		}
	}
}

func TestVsVocabulary(t *testing.T) {
	bin, repo := newCLIRepo(t)
	if out, err := runDcfhIn(t, bin, repo, "snapshot", "create", "--tag", "base"); err != nil {
		t.Fatalf("snapshot: %v\n%s", err, out)
	}
	// scan with zero scan files used to say "resolved to 0 refs".
	for _, vs := range []string{"typo", "scan", "all", "scan-x/../../../tmp/scan-y.idx", "some.idx", ""} {
		out, err := runDcfhIn(t, bin, repo, "snapshot", "status", "base", "--vs", vs)
		if err == nil {
			t.Errorf("--vs %q accepted:\n%s", vs, out)
			continue
		}
		if !strings.Contains(out, "use main, cache, cache+main, fs-scan (or filesystem), or snapshot:<id-or-tag>") {
			t.Errorf("--vs %q: error does not enumerate the vocabulary:\n%s", vs, out)
		}
	}
	for _, vs := range []string{"main", "cache", "cache+main", "filesystem", "snapshot:base"} {
		if out, err := runDcfhIn(t, bin, repo, "snapshot", "status", "base", "--vs", vs); err != nil {
			t.Errorf("--vs %q rejected: %v\n%s", vs, err, out)
		}
	}
}

func TestStatusAndDiffArgumentGuards(t *testing.T) {
	bin, repo := newCLIRepo(t)
	cases := []struct {
		args []string
		want string
	}{
		// status must not grow an unconfined two-ref surface.
		{[]string{"status", "somefile.idx"}, "status accepts no positional arguments"},
		// `..` in the two-arg form is a path ref; the failure names it.
		{[]string{"diff", "..", "main"}, `index file ".." is not a regular file`},
		{[]string{"diff", "--hash-workers=abc"}, `invalid argument "abc"`},
	}
	for _, c := range cases {
		out, err := runDcfhIn(t, bin, repo, c.args...)
		if err == nil {
			t.Errorf("%v: expected failure\n%s", c.args, out)
			continue
		}
		if !strings.Contains(out, c.want) {
			t.Errorf("%v: output lacks %q:\n%s", c.args, c.want, out)
		}
	}
}

// Config-vs-flag precedence on DisableFlagParsing commands: cobra never marks
// a segment-zero flag Changed, so applyViperDefaults' Changed() guard cannot
// protect it. An explicit --hash-workers must still beat [performance]
// hash_workers. It holds today apparently because applyViperDefaults never
// applies config values at all (observed: [output] format is ignored even
// with no flag; suspected viper ReadInConfig failure — filed in BACKLOG.md);
// this pins the guarantee for when that is fixed.
func TestExplicitHashWorkersBeatsConfigOnScopeMarkerCommands(t *testing.T) {
	_, repo := newCLIRepo(t) // config carries hash_workers = 2
	t.Chdir(repo)
	savedRoot, savedMeta, savedHW := cachedRepoRoot, cachedMetaDir, flagHashWorkers
	cachedRepoRoot, cachedMetaDir = "", ""
	defer func() { cachedRepoRoot, cachedMetaDir, flagHashWorkers = savedRoot, savedMeta, savedHW }()

	for _, c := range []struct {
		cmd  *cobra.Command
		name string
	}{{statusCmd, cmdStatus}, {diffCmd, cmdDiff}} {
		if _, _, _, _, _, err := resolveScopes([]string{"--hash-workers=7"}, c.name); err != nil {
			t.Fatal(err)
		}
		if err := finaliseRootFlags(c.cmd); err != nil {
			t.Fatal(err)
		}
		if flagHashWorkers != 7 {
			t.Errorf("%s: flagHashWorkers=%d; config overrode an explicit --hash-workers=7", c.name, flagHashWorkers)
		}
	}
}
