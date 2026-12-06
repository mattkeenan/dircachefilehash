package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGlobalMetaDirHonoured guards the update ordering bug: update
// resolved its repo from cwd before --meta-dir was applied, so it wrote
// the cwd repo's index instead of the one --meta-dir named.
func TestGlobalMetaDirHonoured(t *testing.T) {
	bin := buildDcfhBinary(t)
	tmp := t.TempDir()
	a := filepath.Join(tmp, "a")
	e := filepath.Join(tmp, "e")
	ext := filepath.Join(tmp, "e.dcfh")
	for _, d := range []string{a, e} {
		if err := os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	mustRun := func(dir string, args ...string) {
		t.Helper()
		if out, err := runDcfhIn(t, bin, dir, args...); err != nil {
			t.Fatalf("dcfh %v: %v\n%s", args, err, out)
		}
	}
	write := func(path string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(filepath.Base(path)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(a, "a.txt"))
	write(filepath.Join(e, "e.txt"))
	mustRun(a, "init", ".")
	mustRun(a, "update")
	mustRun(tmp, "init", "--external", e, "--meta-dir", ext)
	mustRun(ext, "update")
	// Pending changes, so a no-op update can't pass.
	write(filepath.Join(a, "a-only.txt"))
	write(filepath.Join(e, "e-only.txt"))

	readIdx := func(path string) []byte {
		b, err := os.ReadFile(path) //nolint:gosec // G304: test fixture path
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return b
	}
	aFiles := []string{filepath.Join(a, ".dcfh", "main.idx"), filepath.Join(a, ".dcfh", "cache.idx")}
	run := func(t *testing.T, dir string, args ...string) (string, error) {
		t.Helper()
		before := make([][]byte, len(aFiles))
		for i, f := range aFiles {
			before[i] = readIdx(f)
		}
		out, err := runDcfhIn(t, bin, dir, args...)
		for i, f := range aFiles {
			if !bytes.Equal(before[i], readIdx(f)) {
				t.Errorf("dcfh %v modified %s\n%s", args, f, out)
			}
		}
		return out, err
	}
	wantUpdate := "Updating entire repository in " + e

	t.Run("update/before", func(t *testing.T) {
		extMain := filepath.Join(ext, "main.idx")
		before := readIdx(extMain)
		out, err := run(t, a, "--meta-dir", ext, "update")
		if err != nil || !strings.Contains(out, wantUpdate) {
			t.Fatalf("err=%v, want %q in:\n%s", err, wantUpdate, out)
		}
		if bytes.Equal(before, readIdx(extMain)) {
			t.Errorf("%s unchanged; update did not pick up e-only.txt", extMain)
		}
	})
	t.Run("update/after", func(t *testing.T) {
		out, err := run(t, a, "update", "--meta-dir", ext)
		if err != nil || !strings.Contains(out, wantUpdate) {
			t.Fatalf("err=%v, want %q in:\n%s", err, wantUpdate, out)
		}
	})
	t.Run("update/outside", func(t *testing.T) {
		out, err := run(t, t.TempDir(), "--meta-dir", ext, "update")
		if err != nil || !strings.Contains(out, wantUpdate) {
			t.Fatalf("err=%v, want %q in:\n%s", err, wantUpdate, out)
		}
	})
	t.Run("update/bad-meta-dir", func(t *testing.T) {
		missing := filepath.Join(tmp, "missing.dcfh")
		out, err := run(t, a, "--meta-dir", missing, "update")
		want := "repository not found: " + missing + " does not exist"
		if err == nil || !strings.Contains(out, want) {
			t.Fatalf("err=%v, want failure with %q:\n%s", err, want, out)
		}
	})
	for _, cmd := range []string{"status", "dupes"} {
		for pos, args := range map[string][]string{
			"before": {"--json", "--meta-dir", ext, cmd},
			"after":  {"--json", cmd, "--meta-dir", ext},
		} {
			t.Run(cmd+"/"+pos, func(t *testing.T) {
				out, err := run(t, a, args...)
				if err != nil {
					t.Fatalf("dcfh %v: %v\n%s", args, err, out)
				}
				var got struct {
					Repository string `json:"repository"`
				}
				start := strings.Index(out, "{")
				if start < 0 {
					t.Fatalf("dcfh %v: no JSON in output:\n%s", args, out)
				}
				if err := json.Unmarshal([]byte(out[start:]), &got); err != nil {
					t.Fatalf("decode %v: %v\n%s", args, err, out)
				}
				if got.Repository != e {
					t.Errorf("repository = %q, want %q", got.Repository, e)
				}
			})
		}
	}
}
