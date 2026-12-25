package main

import (
	"os"
	"strings"
	"testing"
	"unsafe"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

func strictOpts(t *testing.T, flags ...string) *ParsedOptions {
	t.Helper()
	return optsWith(t, append([]string{"--warnings-as-errors"}, flags...)...)
}

func strictArgs() map[string][]string {
	return map[string][]string{
		"edit":   {"edit", "uid", "7", fixtureEntryPath},
		"append": {"append", `{"path":"z.txt","hash":"1111111111111111111111111111111111111111","hash_type":1,"mtime":"0","ctime":"0"}`},
		"remove": {"remove", fixtureEntryPath},
	}
}

// raiseCount makes the header count an entry that is not there.
func raiseCount(t *testing.T, idx string) []byte {
	t.Helper()
	data, err := os.ReadFile(idx)
	if err != nil {
		t.Fatal(err)
	}
	(*format.Header)(unsafe.Pointer(&data[0])).EntryCount++
	if err := os.WriteFile(idx, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestStrict_DamagedIndex(t *testing.T) {
	for name, args := range strictArgs() {
		for _, flags := range [][]string{{"--quiet"}, {"--quiet", "--dry-run"}} {
			t.Run(name+strings.Join(flags, ""), func(t *testing.T) {
				metaDir, idx, _ := repoFixture(t)
				before := raiseCount(t, idx)
				var err error
				stdout, stderr := captureOutput(t, func() { err = dispatchCommand("entry", idx, args, strictOpts(t, flags...)) })
				if err == nil {
					t.Fatal("expected an error")
				}
				want := 1
				if name == "append" {
					want = 0
				}
				if n := strings.Count(err.Error(), "failed to process entries"); n != want {
					t.Errorf("error %q has the prefix %d times, want %d", err, n, want)
				}
				if !strings.Contains(err.Error(), "read 1 of the 2 entries") {
					t.Errorf("error %q lacks the numbers", err)
				}
				if stdout+stderr != "" {
					t.Errorf("printed %q", stdout+stderr)
				}
				assertOnlyIndex(t, metaDir, idx, before)
			})
		}
	}
}

func TestStrict_DryRun(t *testing.T) {
	for name, args := range strictArgs() {
		t.Run(name, func(t *testing.T) {
			metaDir, idx, before := repoFixture(t)
			var err error
			stdout, _ := captureOutput(t, func() { err = dispatchCommand("entry", idx, args, strictOpts(t, "--dry-run")) })
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stdout, "Would ") || strings.Contains(stdout, "Removing entry") {
				t.Errorf("stdout %q", stdout)
			}
			assertOnlyIndex(t, metaDir, idx, before)
		})
	}
	for name, args := range map[string][]string{
		"edit":   {"edit", "uid", "7", "none"},
		"remove": {"remove", "none"},
	} {
		t.Run(name+" without a match", func(t *testing.T) {
			_, idx, _ := repoFixture(t)
			if err := dispatchCommand("entry", idx, args, strictOpts(t, "--dry-run")); err == nil || !strings.Contains(err.Error(), "no matching entries") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

// Without the option a dry run does not read the index, but it does check JSON.
func TestDefault_DryRun(t *testing.T) {
	_, idx, _ := repoFixture(t)
	raiseCount(t, idx)
	for name, args := range strictArgs() {
		if err := dispatchCommand("entry", idx, args, optsWith(t, "--dry-run")); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := dispatchCommand("entry", idx, []string{"append", `{"path":"z.txt"}`}, optsWith(t, "--dry-run")); err == nil {
		t.Error("unusable JSON: expected an error")
	}
}

func TestStrict_OtherCommands(t *testing.T) {
	_, idx, _ := repoFixture(t)
	raiseCount(t, idx)
	for _, c := range []struct {
		command string
		args    []string
	}{
		{"header", []string{"show"}},
		{"header", []string{"edit", "flags", "0"}},
		{"fixes", []string{"list"}},
	} {
		if err := dispatchCommand(c.command, idx, c.args, strictOpts(t, "--quiet")); err != nil {
			t.Errorf("%s %v: %v", c.command, c.args, err)
		}
	}
}

func TestHelp_NamesWarningsAsErrors(t *testing.T) {
	stdout, _ := captureOutput(t, showHelp)
	if !strings.Contains(stdout, "--warnings-as-errors") {
		t.Error("the help does not name the option")
	}
}
