package dircachefilehash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A snapshot ID must be a single path component: "../x" used to be joined
// under SnapshotsDir and returned verbatim, so snapshot:../../evil opened
// <outside>/main.idx whenever a metadata.json sat beside it.
func TestResolveSnapshotID_RejectsPathEscape(t *testing.T) {
	meta := t.TempDir()
	if err := os.MkdirAll(filepath.Join(meta, "snapshots"), 0o755); err != nil {
		t.Fatal(err)
	}
	evil := t.TempDir()
	if err := os.WriteFile(filepath.Join(evil, "metadata.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(filepath.Join(meta, "snapshots"), evil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rel, "..") {
		t.Fatalf("precondition: %q should escape SnapshotsDir", rel)
	}
	for _, id := range []string{rel, "..", "."} {
		if got, err := ResolveSnapshotID(meta, id); err == nil {
			t.Errorf("ResolveSnapshotID(%q) = %q, want error", id, got)
		}
	}
}
