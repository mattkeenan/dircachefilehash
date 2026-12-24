package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// runDcfhIn runs the dcfh binary with cwd=dir and a timeout, so a hang
// (e.g. a blocking FIFO open) fails rather than stalling the suite.
func runDcfhIn(t *testing.T, bin, dir string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := runDcfhTo(t, &out, &out, bin, dir, args...)
	return out.String(), err
}

// runDcfhTo is runDcfhIn with a choice of where the output goes.
func runDcfhTo(t *testing.T, stdout, stderr *bytes.Buffer, bin, dir string, args ...string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...) //nolint:gosec // G204: test binary
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, stdout, stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("dcfh %v timed out:\n%s%s", args, stdout, stderr)
	}
	return err
}

// TestDiffMainVsIndexFile is the KD12 crash case: on the baseline,
// `dcfh diff main <path>.idx` faults in renderDiffHuman because the
// right-hand mapping is unmapped on Diff's return. The fixture differs
// from main, so the report must dereference right-side paths.
func TestDiffMainVsIndexFile(t *testing.T) {
	bin := buildDcfhBinary(t)
	repo := t.TempDir()
	for _, n := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(repo, n), []byte(n), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := runDcfhIn(t, bin, repo, "init", "."); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if out, err := runDcfhIn(t, bin, repo, "update"); err != nil {
		t.Fatalf("update: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(repo, "added-on-right.txt"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "b.txt"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	// Snapshot the pre-change main, then update so main moves on; diff the
	// old main (left) against a copy of the new one (right, RefTypeFile).
	if out, err := runDcfhIn(t, bin, repo, "update"); err != nil {
		t.Fatalf("update 2: %v\n%s", err, out)
	}
	newMain, err := os.ReadFile(filepath.Join(repo, ".dcfh", "main.idx"))
	if err != nil {
		t.Fatal(err)
	}
	right := filepath.Join(t.TempDir(), "right.idx")
	if err := os.WriteFile(right, newMain, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(repo, "added-on-right.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "b.txt"), []byte("b.txt"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := runDcfhIn(t, bin, repo, "update"); err != nil {
		t.Fatalf("update 3: %v\n%s", err, out)
	}

	out, err := runDcfhIn(t, bin, repo, "diff", "main", right)
	if err != nil {
		t.Fatalf("dcfh diff main <file>.idx failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "added-on-right.txt") {
		t.Errorf("report missing the right-only entry (vacuous fixture?):\n%s", out)
	}
}

// TestDiffRejectsNonRegularRef: a directory, FIFO or device as an index
// ref fails promptly and names the ref, rather than hanging or surfacing
// a raw mmap/short-read error.
func TestDiffRejectsNonRegularRef(t *testing.T) {
	bin := buildDcfhBinary(t)
	repo := t.TempDir()
	if out, err := runDcfhIn(t, bin, repo, "init", "."); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	fifo := filepath.Join(t.TempDir(), "fifo.idx")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	for name, ref := range map[string]string{"dir": t.TempDir(), "fifo": fifo, "devnull": os.DevNull} {
		t.Run(name, func(t *testing.T) {
			out, err := runDcfhIn(t, bin, repo, "diff", "main", ref)
			if err == nil {
				t.Fatalf("expected failure, got success:\n%s", out)
			}
			if !strings.Contains(out, "not a regular file") {
				t.Errorf("error does not explain the rejection:\n%s", out)
			}
		})
	}
}
