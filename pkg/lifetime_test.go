package dircachefilehash

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

// lifetimeChildEnv marks the re-exec'd child of TestDiffResultOutlivesClose.
const lifetimeChildEnv = "DCFH_LIFETIME_CHILD"

// setupDifferingRefs builds a repo, snapshots its v4 main.idx to a file
// outside .dcfh, then changes the tree and updates. Diff(file, main) then
// yields Deleted from the file's mapping and Added/Modified from main's —
// non-empty on every slice, so the provenance checks cannot go vacuous.
func setupDifferingRefs(t *testing.T) (testDir, oldIdx string) {
	t.Helper()
	testDir = setupMemoTestRepo(t)
	oldIdx = copyIndexFixture(t, filepath.Join(testDir, ".dcfh", "main.idx"))
	if err := os.Remove(filepath.Join(testDir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(testDir, "b.txt"), []byte("changed b"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(testDir, "d.txt"), []byte("d"), 0600); err != nil {
		t.Fatal(err)
	}
	ms := NewMetaStore(testDir, testDir)
	if err := runUpdate(context.Background(), ms, ms.scanRun(), map[string]string{}); err != nil {
		_ = ms.Close()
		t.Fatalf("update: %v", err)
	}
	if err := ms.Close(); err != nil {
		t.Fatal(err)
	}
	return testDir, oldIdx
}

func diffFileVsMain(ms *MetaStore, oldIdx string) (*StatusResult, error) {
	return Diff(context.Background(), ms, nil, IndexRef{Type: RefTypeFile, Path: oldIdx}, IndexRef{Type: RefTypeMain}, nil)
}

// TestDiffResultNotAliasingMappings pins KD12 Part 2 at one instant: no
// string in a Diff result points into any live mapping (memoised or
// orphaned). Pointer arithmetic only; the mappings stay live throughout.
func TestDiffResultNotAliasingMappings(t *testing.T) {
	testDir, oldIdx := setupDifferingRefs(t)
	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	res, err := diffFileVsMain(ms, oldIdx)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if len(res.Added) == 0 || len(res.Modified) == 0 || len(res.Deleted) == 0 {
		t.Fatalf("fixture vacuous: added=%v modified=%v deleted=%v", res.Added, res.Modified, res.Deleted)
	}

	ms.loadedMu.Lock()
	var mapped [][]byte
	for _, idx := range ms.loadedIndices {
		if idx.File != nil && !idx.File.heapBacked {
			mapped = append(mapped, idx.File.Data)
		}
	}
	for _, idx := range ms.orphanIndices {
		if idx.File != nil && !idx.File.heapBacked {
			mapped = append(mapped, idx.File.Data)
		}
	}
	ms.loadedMu.Unlock()
	if len(mapped) < 2 {
		t.Fatalf("expected both sides mmap-backed, got %d mappings", len(mapped))
	}

	sizeKeys := make([]string, 0, len(res.DeletedSizes))
	for k := range res.DeletedSizes {
		sizeKeys = append(sizeKeys, k)
	}
	if len(sizeKeys) == 0 {
		t.Fatal("DeletedSizes empty: map-key provenance would be vacuous")
	}
	for name, ss := range map[string][]string{"Added": res.Added, "Modified": res.Modified, "Deleted": res.Deleted, "DeletedSizes key": sizeKeys} {
		for _, s := range ss {
			if s == "" {
				continue
			}
			p := uintptr(unsafe.Pointer(unsafe.StringData(s)))
			for _, m := range mapped {
				lo := uintptr(unsafe.Pointer(&m[0]))
				if p >= lo && p < lo+uintptr(len(m)) {
					t.Errorf("%s entry %q aliases a live index mapping", name, s)
				}
			}
		}
	}
}

// TestDiffResultOutlivesClose pins the property Part 2 exists for: a
// result read after MetaStore.Close. A fault there is a fatal throw, so
// the read runs in a re-exec'd child and surfaces as a non-zero exit.
func TestDiffResultOutlivesClose(t *testing.T) {
	// The child builds its own fixture rather than receiving paths: gosec's
	// taint analysis treats env and file contents as sources and would flag
	// every downstream os call in the package.
	if _, ok := os.LookupEnv(lifetimeChildEnv); ok {
		lifetimeChild(setupDifferingRefs(t))
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestDiffResultOutlivesClose$") //nolint:gosec // G204: re-exec of this test binary
	cmd.Env = append(os.Environ(), lifetimeChildEnv+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child failed (%v):\n%s", err, out)
	}
	for _, want := range []string{"added=d.txt", "modified=b.txt", "deleted=a.txt", "sizes=a.txt:5"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("child output missing %q:\n%s", want, out)
		}
	}
}

func lifetimeChild(testDir, oldIdx string) {
	ms := NewMetaStore(testDir, testDir)
	res, err := diffFileVsMain(ms, oldIdx)
	if err != nil {
		fmt.Println("diff:", err)
		os.Exit(3)
	}
	if err := ms.Close(); err != nil {
		fmt.Println("close:", err)
		os.Exit(3)
	}
	keys := make([]string, 0, len(res.DeletedSizes))
	for k, n := range res.DeletedSizes {
		keys = append(keys, fmt.Sprintf("%s:%d", k, n))
	}
	fmt.Printf("added=%s modified=%s deleted=%s sizes=%s\n",
		strings.Join(res.Added, ","), strings.Join(res.Modified, ","), strings.Join(res.Deleted, ","), strings.Join(keys, ","))
}
