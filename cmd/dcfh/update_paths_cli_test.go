package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Task 42, TC-11: the help says what a path leaves alone.
func TestUpdateHelpOnPaths(t *testing.T) {
	bin := buildDcfhBinary(t)
	out, err := runDcfhIn(t, bin, t.TempDir(), "update", "--help")
	if err != nil {
		t.Fatalf("help: %v\n%s", err, out)
	}
	text := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{
		"all other files keep their entries in the main index",
		"changes elsewhere are found by the next `dcfh status`",
		"Relative paths are read from the current directory. If the repository is on an ssh server, they are read from the root of the remote tree.",
		"A path that names nothing, on disk or in the main index, is an error, and then nothing is updated.",
		"name a file below a followed symlink from outside it",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the help does not say %q", want)
		}
	}
	for _, old := range []string{"always refreshed", "keeps its prior entry"} {
		if strings.Contains(text, old) {
			t.Errorf("the help still says %q", old)
		}
	}
}

// Task 42, TC-25: the warning about a dropped cache reaches --json.
func TestUpdateJSONWarnsOfDroppedCache(t *testing.T) {
	bin, repo := newCLIRepo(t)
	if err := os.WriteFile(filepath.Join(repo, ".dcfh", "cache.idx"), []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := runDcfhIn(t, bin, repo, "--json", "update", "a.go")
	if err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	var res UpdateOutput
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !res.Success || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "cache.idx") {
		t.Errorf("%+v, want success with one warning about cache.idx", res)
	}
	if res.FileCount != 3 {
		t.Errorf("file count %d, want 3", res.FileCount)
	}
}
