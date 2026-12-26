package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/mattkeenan/dircachefilehash/pkg/fsdedupe"
)

// The TC numbers are those of task 51.

// dryRunRepo is newCLIRepo with three snapshots and the user's directories
// moved below top, so that fileState(top) sees all that dcfh could write.
func dryRunRepo(t *testing.T) (bin, repo, top string) {
	t.Helper()
	bin, repo = newCLIRepo(t)
	top = t.TempDir()
	t.Setenv("HOME", filepath.Join(top, "home"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(top, "cache"))
	moved := filepath.Join(top, "repo")
	if err := os.Rename(repo, moved); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"home", "empty", "new"} {
		if err := os.Mkdir(filepath.Join(top, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		if out, err := runDcfhIn(t, bin, moved, "snapshot", "create"); err != nil {
			t.Fatalf("snapshot create: %v\n%s", err, out)
		}
	}
	return bin, moved, top
}

// fileState describes every file and directory below top.
func fileState(t *testing.T, top string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		var content []byte
		if d.Type().IsRegular() {
			if content, err = os.ReadFile(path); err != nil {
				return err
			}
		}
		state[path] = fmt.Sprint(info.Mode(), info.Size(), info.ModTime().UnixNano(), string(content))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return state
}

// changedFiles lists the paths below top that differ from before.
func changedFiles(t *testing.T, top string, before map[string]string) []string {
	t.Helper()
	after := fileState(t, top)
	all := maps.Clone(before)
	maps.Copy(all, after)
	maps.DeleteFunc(all, func(path, _ string) bool { return before[path] == after[path] })
	return slices.Sorted(maps.Keys(all))
}

func firstSnapshot(t *testing.T, repo string) string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repo, ".dcfh", "snapshots"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("no snapshots: %v", err)
	}
	return entries[0].Name()
}

// frontAndEnd is args with --dry-run at each of the two places.
func frontAndEnd(args []string) [][]string {
	return [][]string{
		append([]string{"--dry-run"}, args...),
		append(slices.Clone(args), "--dry-run"),
	}
}

// Spelt out, so that a wrong dryRunCommands fails.
const dryRunNames = "only with: dupes, snapshot forget, snapshot remove, update"

func refusal(command string) string {
	return "--dry-run does not work with 'dcfh " + command + "', " + dryRunNames
}

// TC-1: the option is refused before anything is touched. The commands come
// from the tool, so that a new one needs a row here or a place in dryRunCommands.
func TestDryRunRefused(t *testing.T) {
	bin, repo, top := dryRunRepo(t)
	cases := map[string][][]string{
		"init":            {{filepath.Join(top, "new")}, {"--external", filepath.Join(top, "new")}},
		"config":          {{"verbose.level", "2"}, {"verbose.level"}, {"--list"}, {}},
		"snapshot create": {{}, {"--tag", "x"}},
		"snapshot list":   {{}},
		"snapshot status": {{}},
		"status":          {{}},
		"diff":            {{}, {"main..cache"}},
		"subrepo":         {{}},
		"subrepo find":    {{}},
		"subrepo add":     {{"x"}},
		"completion":      {{"bash"}},
		"version":         {{}},
		"remote":          {{"."}},
	}

	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		name := strings.TrimPrefix(cmd.CommandPath(), "dcfh ")
		if cmd.Runnable() && name != "help" && !slices.Contains(dryRunCommands, name) && cases[name] == nil {
			t.Errorf("no case for %q", name)
		}
		for _, sub := range cmd.Commands() {
			walk(sub)
		}
	}
	walk(rootCmd)

	before := fileState(t, top)
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		for _, args := range cases[name] {
			for _, argv := range frontAndEnd(append(strings.Fields(name), args...)) {
				for _, place := range []struct {
					dir   string
					extra []string
				}{
					{dir: repo},
					{dir: filepath.Join(top, "empty")},
					{dir: repo, extra: []string{"--meta-dir", filepath.Join(top, "missing")}},
				} {
					argv := append(slices.Clone(place.extra), argv...)
					var stdout, stderr bytes.Buffer
					err := runDcfhTo(t, &stdout, &stderr, bin, place.dir, argv...)
					var exit *exec.ExitError
					if !errors.As(err, &exit) || exit.ExitCode() != 1 {
						t.Errorf("%v in %s: %v, want exit status 1", argv, place.dir, err)
					}
					if stdout.Len() > 0 {
						t.Errorf("%v prints to stdout:\n%s", argv, &stdout)
					}
					if want := "Error: " + refusal(name) + "\n"; stderr.String() != want {
						t.Errorf("%v prints\n%s, want\n%s", argv, &stderr, want)
					}
				}
			}
		}
		if changed := changedFiles(t, top, before); len(changed) > 0 {
			t.Fatalf("%s was refused, but changed %q", name, changed)
		}
	}
}

// TC-2: a dry run changes no file where the real run does.
func TestDryRunHonoured(t *testing.T) {
	bin, repo, top := dryRunRepo(t)
	// In the order of the list each leaves the next one something to change.
	for _, name := range dryRunCommands {
		t.Run(name, func(t *testing.T) {
			args := strings.Fields(name)
			switch name {
			case cmdDupes:
				t.Skip("changes no file that a comparison would show: see TestDryRunReachesDedupe")
			case "snapshot forget":
				args = append(args, "--keep-daily=1")
			case "snapshot remove":
				args = append(args, firstSnapshot(t, repo))
			case cmdUpdate:
			default:
				t.Fatal("no case")
			}
			before := fileState(t, top)
			for _, argv := range frontAndEnd(args) {
				if out, err := runDcfhIn(t, bin, repo, argv...); err != nil {
					t.Fatalf("%v: %v\n%s", argv, err, out)
				}
				if changed := changedFiles(t, top, before); len(changed) > 0 {
					t.Fatalf("%v changed %q", argv, changed)
				}
			}
			if out, err := runDcfhIn(t, bin, repo, args...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
			if len(changedFiles(t, top, before)) == 0 {
				t.Errorf("%v changed nothing, so the dry run proved nothing", args)
			}
		})
	}
}

// executeInProcess runs the tool in the process of the test, in the repository of
// the current directory: an earlier test may have left another one cached, such as
// that of the checkout.
func executeInProcess(t *testing.T, args ...string) error {
	t.Helper()
	resetFlags()
	savedRoot, savedMeta := cachedRepoRoot, cachedMetaDir
	cachedRepoRoot, cachedMetaDir = "", ""
	defer func() {
		cachedRepoRoot, cachedMetaDir = savedRoot, savedMeta
		resetFlags()
	}()
	rootCmd.SetArgs(args)
	return rootCmd.ExecuteContext(context.Background())
}

// TC-3: the step that dedupes learns of the dry run.
func TestDryRunReachesDedupe(t *testing.T) {
	bin, repo, _ := dryRunRepo(t)
	same := bytes.Repeat([]byte("s"), int(dedupeDefaultMinSize))
	for _, n := range []string{"same1", "same2"} {
		if err := os.WriteFile(filepath.Join(repo, n), same, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := runDcfhIn(t, bin, repo, "update"); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	t.Chdir(repo)

	orig := runFSDedupe
	defer func() { runFSDedupe = orig }()
	var got []bool
	runFSDedupe = func(_ context.Context, _ []fsdedupe.Group, opts fsdedupe.Options) (*fsdedupe.Result, error) {
		got = append(got, opts.DryRun)
		return &fsdedupe.Result{}, nil
	}
	args := []string{"dupes", "--fs-dedupe"}
	for _, argv := range append(frontAndEnd(args), args) {
		if err := executeInProcess(t, argv...); err != nil {
			t.Fatalf("%v: %v", argv, err)
		}
	}
	if want := []bool{true, true, false}; !slices.Equal(got, want) {
		t.Errorf("dry run is %v, want %v", got, want)
	}
}

// TC-4: a command that says nothing about the option refuses it, whether
// cobra reads its options or the command itself.
func TestDryRunRefusedByNewCommand(t *testing.T) {
	ran := false
	parsed := &cobra.Command{Use: "made-up", RunE: func(*cobra.Command, []string) error {
		ran = true
		return nil
	}}
	selfParsing := &cobra.Command{Use: "made-up", DisableFlagParsing: true, RunE: func(cmd *cobra.Command, args []string) error {
		if _, _, _, _, _, err := resolveScopes(args, cmdStatus); err != nil {
			return err
		}
		if err := finaliseRootFlags(cmd); err != nil {
			return err
		}
		ran = true
		return nil
	}}
	for _, cmd := range []*cobra.Command{parsed, selfParsing} {
		rootCmd.AddCommand(cmd)
		for _, argv := range frontAndEnd([]string{"made-up"}) {
			err := executeInProcess(t, argv...)
			if err == nil || err.Error() != refusal("made-up") {
				t.Errorf("%v (self-parsing: %v): got %v", argv, cmd.DisableFlagParsing, err)
			}
		}
		rootCmd.RemoveCommand(cmd)
	}
	if ran {
		t.Error("the command ran")
	}
}

// TC-5: help, the version and completion work as they do without the option.
func TestDryRunLeavesHelpAlone(t *testing.T) {
	bin, repo, _ := dryRunRepo(t)
	for _, args := range [][]string{
		{"help", "init"}, {"init", "--help"}, {"status", "--help"}, {"--version"}, {}, {"snapshot"},
	} {
		want, err := runDcfhIn(t, bin, repo, args...)
		if err != nil || want == "" {
			t.Fatalf("%v: %v\n%s", args, err, want)
		}
		for _, argv := range frontAndEnd(args) {
			if out, err := runDcfhIn(t, bin, repo, argv...); err != nil || out != want {
				t.Errorf("%v: %v\n%s\nwant\n%s", argv, err, out, want)
			}
		}
	}
	out, err := runDcfhIn(t, bin, repo, "__complete", "--dry-run", "upd")
	if err != nil || !strings.HasPrefix(out, "update\t") {
		t.Errorf("completion: %v\n%s", err, out)
	}
}

// TC-6: the value of the option counts, not that it is there.
func TestDryRunFalse(t *testing.T) {
	bin, repo, top := dryRunRepo(t)
	before := fileState(t, top)
	if out, err := runDcfhIn(t, bin, repo, "status", "--dry-run=false"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cache := filepath.Join(repo, ".dcfh", "cache.idx")
	if after := fileState(t, top); after[cache] == "" || after[cache] == before[cache] {
		t.Error("status did not write cache.idx")
	}
}

// TC-7: the help says which commands take the option.
func TestDryRunHelpNamesCommands(t *testing.T) {
	bin := buildDcfhBinary(t)
	out, err := runDcfhIn(t, bin, t.TempDir(), "--help")
	if err != nil || !strings.Contains(out, "("+dryRunNames+")") {
		t.Errorf("%v\n%s", err, out)
	}
}
