package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	dcfh "github.com/mattkeenan/dircachefilehash/pkg"
)

// The TC numbers are those of task 46.

var cwdFiles = []string{"in/a.txt", "in/b.txt", "top.txt"}

func writeAll(t *testing.T, root, content string) {
	t.Helper()
	for _, rel := range cwdFiles {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content+rel), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// cwdRepo is a repository whose main.idx has cwdFiles. Its meta directory is
// outside, and names the root as root, which may be a symlink or a remote URI.
type cwdRepo struct {
	bin, meta string
	tmp       string // an existing directory outside the repository
	real      string // the files, spelt without symlinks
}

func newCwdRepo(t *testing.T, bin string, rootOf func(real, tmp string) string) *cwdRepo {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &cwdRepo{bin: bin, tmp: tmp, real: filepath.Join(tmp, "real"), meta: filepath.Join(tmp, "meta.dcfh")}
	writeAll(t, r.real, "old ")
	repo, err := dcfh.CreateRepo(t.Context(), rootOf(r.real, tmp), r.meta)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}
	r.must(t, tmp, "update")
	return r
}

func (r *cwdRepo) run(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	return runDcfhIn(t, r.bin, dir, append([]string{"--meta-dir", r.meta}, args...)...)
}

func (r *cwdRepo) must(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := r.run(t, dir, args...)
	if err != nil {
		t.Fatalf("dcfh %q in %s: %v\n%s", args, dir, err, out)
	}
	return out
}

// updates changes every file, and checks which of them the command records.
func (r *cwdRepo) updates(t *testing.T, dir, arg string, want ...string) {
	t.Helper()
	r.must(t, r.tmp, "update")
	writeAll(t, r.real, "changed for "+dir+" "+arg+" ")
	r.must(t, dir, "update", arg)
	var status StatusOutput
	out := r.must(t, r.tmp, "--json", "status")
	if err := json.Unmarshal([]byte(out), &status); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	left := slices.DeleteFunc(slices.Clone(cwdFiles), func(f string) bool { return slices.Contains(want, f) })
	if !slices.Equal(status.Modified, left) {
		t.Errorf("update %q in %s left %v, want %v", arg, dir, status.Modified, left)
	}
}

// refuses checks that the command fails with an output that holds each of want.
func (r *cwdRepo) refuses(t *testing.T, dir, arg string, want ...string) {
	t.Helper()
	index := filepath.Join(r.meta, "main.idx")
	before, err := os.ReadFile(index) //nolint:gosec // G304: test temp file
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.run(t, dir, "update", arg)
	if err == nil {
		t.Errorf("update %q in %s succeeded\n%s", arg, dir, out)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("update %q in %s: want %q in:\n%s", arg, dir, w, out)
		}
	}
	if after, _ := os.ReadFile(index); !bytes.Equal(before, after) { //nolint:gosec // G304: test temp file
		t.Errorf("update %q in %s changed main.idx", arg, dir)
	}
}

// TC-1 to TC-3, TC-5, TC-8: a relative path is read from the current directory.
func TestUpdatePathFromWorkingDirectory(t *testing.T) {
	bin := buildDcfhBinary(t)
	inside := cwdFiles[:2]
	for _, spelling := range []string{"real", "symlink"} {
		t.Run("root="+spelling, func(t *testing.T) {
			r := newCwdRepo(t, bin, func(real, tmp string) string {
				link := filepath.Join(tmp, "rootlink")
				mustSymlink(t, real, link)
				if spelling == "real" {
					return real
				}
				return link
			})
			in := filepath.Join(r.real, "in")
			inLink := filepath.Join(r.tmp, "inlink")
			mustSymlink(t, in, inLink)
			insideLink := filepath.Join(r.real, "link")
			mustSymlink(t, in, insideLink)
			realFile, linkFile := filepath.Join(in, "a.txt"), filepath.Join(r.tmp, "rootlink/in/a.txt")
			good, bad := realFile, linkFile
			if spelling == "symlink" {
				good, bad = linkFile, realFile
			}

			for _, dir := range []string{in, inLink, insideLink} {
				for _, arg := range []string{"a.txt", "./a.txt", "../in/a.txt", good} {
					r.updates(t, dir, arg, "in/a.txt")
				}
				r.updates(t, dir, ".", inside...)
				r.updates(t, dir, "..", cwdFiles...)

				for _, arg := range []string{"../../x", "", bad} {
					r.refuses(t, dir, arg, "is outside repository")
				}
				r.refuses(t, dir, "nothere", `path "in/nothere" names nothing: it is not on disk`)
			}
			r.refuses(t, r.tmp, "a.txt", "is outside repository")

			if err := os.Rename(r.real, r.real+".away"); err != nil {
				t.Fatal(err)
			}
			root := r.real
			if spelling == "symlink" {
				root = filepath.Join(r.tmp, "rootlink")
			}
			r.refuses(t, r.tmp, "a.txt", strconv.Quote(root), "no such file or directory")
		})
	}
}

// TC-4
func TestUpdateInRemovedDirectory(t *testing.T) {
	bin := buildDcfhBinary(t)
	r := newCwdRepo(t, bin, func(real, _ string) string { return real })
	run := func(args ...string) (string, error) {
		t.Helper()
		gone := filepath.Join(r.tmp, "gone")
		if err := os.Mkdir(gone, 0o700); err != nil {
			t.Fatal(err)
		}
		return runDcfhIn(t, "sh", gone, append([]string{"-c", `rmdir ../gone && exec "$@"`, "sh", r.bin, "--meta-dir", r.meta, "update"}, args...)...)
	}
	if out, err := run("a.txt"); err == nil || !strings.Contains(out, "current directory") {
		t.Errorf("a relative path: error %v\n%s", err, out)
	}
	for _, args := range [][]string{nil, {filepath.Join(r.real, "in/a.txt")}} {
		if out, err := run(args...); err != nil {
			t.Errorf("update %q: %v\n%s", args, err, out)
		}
	}
}

// TC-6: on an ssh repository a path is read from the remote root. The ssh here
// runs the remote command on this machine.
func TestUpdatePathOfRemoteRepository(t *testing.T) {
	bin := buildDcfhBinary(t)
	fake := t.TempDir()
	script := "#!/bin/sh\nwhile [ \"$1\" != -- ]; do shift; done\nshift\nexec sh -c \"$*\"\n"
	if err := os.WriteFile(filepath.Join(fake, "ssh"), []byte(script), 0o700); err != nil { //nolint:gosec // G306: has to be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", strings.Join([]string{fake, filepath.Dir(bin), os.Getenv("PATH")}, string(os.PathListSeparator)))
	t.Setenv("HOME", t.TempDir())
	for _, scheme := range []string{"ssh", "ssh+shell"} {
		t.Run(scheme, func(t *testing.T) {
			if err := exec.CommandContext(t.Context(), "find", "--version").Run(); err != nil && scheme == "ssh+shell" {
				t.Skip("GNU find required")
			}
			r := newCwdRepo(t, bin, func(real, _ string) string { return scheme + "://fixture" + real })
			here := filepath.Join(r.tmp, "here")
			writeAll(t, here, "not in the repository ")
			r.updates(t, here, "in/a.txt", "in/a.txt")
			for _, dir := range []string{filepath.Join(here, "in"), filepath.Join(r.real, "in")} {
				r.updates(t, dir, "in/a.txt", "in/a.txt")
				r.refuses(t, dir, "a.txt", `path "a.txt" names nothing: the scan of the remote side did not find it`)
			}
		})
	}
}

// TC-19, TC-20: what update prints of its arguments.
func TestUpdatePrintsPathsAsTyped(t *testing.T) {
	bin := buildDcfhBinary(t)
	r := newCwdRepo(t, bin, func(real, _ string) string { return real })
	in := filepath.Join(r.real, "in")

	var res UpdateOutput
	out := r.must(t, in, "update", "--json", "a.txt")
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !slices.Equal(res.PathsUpdated, []string{"a.txt"}) {
		t.Errorf("paths %q, want a.txt as typed", res.PathsUpdated)
	}

	const hostile = "red\x1b[31m"
	for _, exists := range []bool{false, true} {
		if exists {
			if err := os.WriteFile(filepath.Join(in, hostile), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, args := range [][]string{{"update", hostile}, {"-v", "update", hostile}} {
			out, err := r.run(t, in, args...)
			if (err == nil) != exists {
				t.Errorf("dcfh %q: error %v, the file is there: %v", args, err, exists)
			}
			if strings.Contains(out, "\x1b") {
				t.Errorf("dcfh %q printed an escape byte: %q", args, out)
			}
			if (!exists || len(args) == 3) && !strings.Contains(out, "red") {
				t.Errorf("dcfh %q does not name the file: %q", args, out)
			}
		}
	}
}
