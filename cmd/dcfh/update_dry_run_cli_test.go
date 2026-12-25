package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

// The TC numbers are those of task 50.

func readMain(t *testing.T, repo string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, ".dcfh", "main.idx")) //nolint:gosec // G304: test temp file
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TC-11: --dry-run counts before and after the command, and the output says
// what would happen.
func TestUpdateDryRunText(t *testing.T) {
	bin, repo := newCLIRepo(t)
	const name = "esc\x1b[31m.txt"
	if err := os.WriteFile(filepath.Join(repo, name), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "a.go"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(repo, "b.txt")); err != nil {
		t.Fatal(err)
	}
	before := readMain(t, repo)
	want := "DRY RUN: update in " + repo + "\n" +
		"Would add entry: " + dcfh.SanitiseLabel(name) + "\n" +
		"Would add entry: junk.tmp\n" +
		"Would add entry: new.go\n" +
		"Would add entry: new_test.go\n" +
		"Would modify entry: a.go\n" +
		"Would delete entry: b.txt\n" +
		"Would add 4, modify 1 and delete 1 entries; main.idx was not changed\n"
	for _, args := range [][]string{{"--dry-run", "update"}, {"update", "--dry-run"}, {"--dry-run", "update", "--interactive-tree"}} {
		out, err := runDcfhIn(t, bin, repo, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		if out != want {
			t.Errorf("%v prints\n%q, want\n%q", args, out, want)
		}
		if readMain(t, repo) != before {
			t.Errorf("%v changed main.idx", args)
		}
	}
	if strings.Contains(want, "\x1b") {
		t.Error("the name was not made safe")
	}

	if out, err := runDcfhIn(t, bin, repo, "update"); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	out, err := runDcfhIn(t, bin, repo, "--dry-run", "update")
	if err != nil || out != "DRY RUN: update in "+repo+"\nNo entry in main.idx would change\n" {
		t.Errorf("without a change: %v\n%s", err, out)
	}
	out, err = runDcfhIn(t, bin, repo, "--dry-run", "-v", "update", "a.go")
	if err != nil || !strings.Contains(out, "\n  a.go\n") || !strings.Contains(out, "✓ Would index 6 files, ") {
		t.Errorf("with -v: %v\n%s", err, out)
	}
}

// TC-12: the JSON has the lists in a dry run, empty ones too, and no new key
// in a real run.
func TestUpdateDryRunJSON(t *testing.T) {
	bin, repo := newCLIRepo(t)
	const name = "esc\x1b[31m.txt"
	if err := os.WriteFile(filepath.Join(repo, name), nil, 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (UpdateOutput, map[string]any) {
		var stdout, stderr bytes.Buffer
		if err := runDcfhTo(t, &stdout, &stderr, bin, repo, append([]string{"--json", "update"}, args...)...); err != nil {
			t.Fatalf("%v: %v\n%s%s", args, err, &stdout, &stderr)
		}
		var res UpdateOutput
		var keys map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
			t.Fatalf("%v\n%s", err, &stdout)
		}
		if err := json.Unmarshal(stdout.Bytes(), &keys); err != nil {
			t.Fatal(err)
		}
		return res, keys
	}

	dry, keys := run("--dry-run")
	if !dry.DryRun || !dry.Success || dry.Message != "DRY RUN: main.idx was not changed" {
		t.Fatalf("%+v", dry)
	}
	if want := []string{name, "junk.tmp", "new.go", "new_test.go"}; !slices.Equal(dry.Added, want) {
		t.Errorf("added %q, want %q", dry.Added, want)
	}
	for _, key := range []string{"modified", "deleted"} {
		if list, ok := keys[key].([]any); !ok || len(list) != 0 {
			t.Errorf("%s is %v, want an empty list", key, keys[key])
		}
	}

	real, keys := run()
	if dry.FileCount != real.FileCount || dry.TotalSize != real.TotalSize {
		t.Errorf("totals %d, %d; the update has %d, %d", dry.FileCount, dry.TotalSize, real.FileCount, real.TotalSize)
	}
	for _, key := range []string{"dry_run", "added", "modified", "deleted"} {
		if _, ok := keys[key]; ok {
			t.Errorf("a real update has the key %s", key)
		}
	}
}

// TC-13: the help says what a dry run does.
func TestUpdateHelpOnDryRun(t *testing.T) {
	out, err := runDcfhIn(t, buildDcfhBinary(t), t.TempDir(), "update", "--help")
	if err != nil {
		t.Fatalf("help: %v\n%s", err, out)
	}
	text := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"With --dry-run, nothing in the meta dir is changed", "stores no hash in the meta dir"} {
		if !strings.Contains(text, want) {
			t.Errorf("the help does not say %q", want)
		}
	}
}
