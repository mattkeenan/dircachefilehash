//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

// The TC numbers are those of task 43.

// TC-9: at most ten warnings in full, then how many are left.
func TestPrintWarnings(t *testing.T) {
	for _, n := range []int{0, 1, 10, 11, 12} {
		var warnings []string
		want := ""
		for i := range n {
			warnings = append(warnings, fmt.Sprintf("place %d", i))
			if i < 10 {
				want += fmt.Sprintf("Warning: place %d\n", i)
			}
		}
		if n > 10 {
			want += fmt.Sprintf("Warning: %d more; --json lists them all\n", n-10)
		}
		var got bytes.Buffer
		printWarnings(&got, OutputHuman, warnings)
		if got.String() != want {
			t.Errorf("%d warnings: got %q, want %q", n, got.String(), want)
		}
		got.Reset()
		printWarnings(&got, OutputJSON, warnings)
		if got.Len() > 0 {
			t.Errorf("%d warnings: JSON output wrote %q to stderr", n, got.String())
		}
	}
	const raw = "main.idx not replaced: injected\x1b[31m"
	var got bytes.Buffer
	printWarnings(&got, OutputHuman, []string{raw})
	if want := "Warning: " + dcfh.SanitiseLabel(raw) + "\n"; got.String() != want || strings.Contains(want, "\x1b") {
		t.Errorf("got %q, want %q", got.String(), want)
	}
}

// runSplit runs the binary and gives stdout and stderr apart.
func runSplit(t *testing.T, bin, dir string, args ...string) (stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	if err := runDcfhTo(t, &out, &errOut, bin, dir, args...); err != nil {
		t.Fatalf("dcfh %v: %v\n%s", args, err, errOut.String())
	}
	return out.String(), errOut.String()
}

// TC-4, TC-9, TC-20: what the four commands say about twelve unread places.
// One has a name that would change the colour of the terminal.
func TestUnreadPlacesInOutput(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every directory")
	}
	bin, repo := newCLIRepo(t)
	const hostile = "d00\x1b[31m"
	names := []string{hostile}
	for i := 1; i < 12; i++ {
		names = append(names, fmt.Sprintf("d%02d", i))
	}
	for _, name := range names {
		if err := os.MkdirAll(filepath.Join(repo, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name, "f"), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runSplit(t, bin, repo, "update")
	runSplit(t, bin, repo, "snapshot", "create", "--tag", "t")
	for _, args := range unreadCommands {
		out, errOut := runSplit(t, bin, repo, append(slices.Clone(args), "--json")...)
		if strings.Contains(out, `"warnings"`) || errOut != "" {
			t.Errorf("%v without unread places: stdout %s\nstderr %s", args, out, errOut)
		}
	}
	for _, name := range names {
		dir := filepath.Join(repo, name)
		if err := os.Chmod(dir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) }) //nolint:gosec // G302: test temp dir
	}

	wantUnreadOutput(t, bin, repo, names, "/f")
}

// unreadCommands scan the file system. update is last, as it changes what the
// others find.
var unreadCommands = [][]string{
	{"status"}, {"diff", "main..filesystem"}, {"diff", "snapshot:t", "filesystem"},
	{"snapshot", "status", "t", "--vs", "filesystem"}, {"update"},
}

// wantUnreadOutput checks what the commands say when the twelve names cannot be
// read: ten warnings and a count, or all of them in the JSON output. leak must
// not be in the text output.
func wantUnreadOutput(t *testing.T, bin, repo string, names []string, leak string) {
	t.Helper()
	var lines strings.Builder
	warnings := make([]string, len(names))
	for i, name := range names {
		warnings[i] = fmt.Sprintf("could not read %q: what is there counts as unchanged", name)
		if i < 10 {
			lines.WriteString("Warning: " + warnings[i] + "\n")
		}
	}
	lines.WriteString("Warning: 2 more; --json lists them all\n")

	stdouts := map[string]string{}
	for _, args := range unreadCommands {
		out, errOut := runSplit(t, bin, repo, args...)
		stdouts[args[0]+" "+args[len(args)-1]] = out
		if errOut != lines.String() {
			t.Errorf("%v: stderr %q, want %q", args, errOut, lines.String())
		}
		if strings.Contains(out, leak) {
			t.Errorf("%v names what it could not read:\n%s", args, out)
		}
		out, errOut = runSplit(t, bin, repo, append(slices.Clone(args), "--json")...)
		var got struct{ Warnings []string }
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%v: %v in %s", args, err, out)
		}
		if !slices.Equal(got.Warnings, warnings) || errOut != "" || strings.Contains(out, "\x1b") {
			t.Errorf("%v --json: warnings %q, stderr %q", args, got.Warnings, errOut)
		}
	}
	if status, diff := stdouts["status status"], stdouts["diff main..filesystem"]; status != diff {
		t.Errorf("status prints %q, and diff main..filesystem %q", status, diff)
	}
}

// TC-17: a warning printed before the viewer would vanish behind it. The
// viewer needs a terminal, which script(1) provides.
func TestWarningsComeAfterTheViewer(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every directory")
	}
	if out, err := exec.Command("script", "--version").Output(); err != nil || !bytes.Contains(out, []byte("util-linux")) {
		t.Skip("needs script from util-linux")
	}
	bin, repo := newCLIRepo(t)
	dir := filepath.Join(repo, "in")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	for _, args := range []string{"status", "diff snapshot:t filesystem", "update"} {
		if strings.HasPrefix(args, "diff") {
			runSplit(t, bin, repo, "snapshot", "create", "--tag", "t")
		}
		if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte(args), 0o600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		cmd := exec.CommandContext(ctx, "script", "-qec", "'"+bin+"' "+args+" --interactive-tree", "/dev/null")
		cmd.Dir, cmd.Env = repo, append(os.Environ(), "TERM=xterm")
		keys, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// A key that arrives before the viewer reads is kept by the terminal.
		_, _ = keys.Write([]byte("q"))
		err = cmd.Wait()
		cancel()
		_ = keys.Close()
		left := bytes.LastIndex(out.Bytes(), []byte("\x1b[?1049l"))
		warned := bytes.Index(out.Bytes(), []byte("Warning: could not read"))
		if err != nil || left < 0 || warned < left {
			t.Errorf("%s: %v, viewer left at %d, warning at %d", args, err, left, warned)
		}
	}
}
