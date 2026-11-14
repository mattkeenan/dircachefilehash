package dircachefilehash

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// TestParseIndexRef covers the new selector strings added in Phase 1.
func TestParseIndexRef(t *testing.T) {
	cases := []struct {
		sel      string
		wantType string
		wantSnap string
	}{
		{"main", RefTypeMain, ""},
		{"cache", RefTypeCache, ""},
		{"cache+main", RefTypeCacheMain, ""},
		{"fs-scan", RefTypeFsScan, ""},
		{"snapshot:monthly", RefTypeSnapshot, "monthly"},
		{"snapshot:20260101T120000.000000000Z", RefTypeSnapshot, "20260101T120000.000000000Z"},
	}
	for _, c := range cases {
		ref, err := ParseIndexRef("/tmp", c.sel)
		if err != nil {
			t.Errorf("ParseIndexRef(%q) err: %v", c.sel, err)
			continue
		}
		if ref.Type != c.wantType {
			t.Errorf("ParseIndexRef(%q): type=%q, want %q", c.sel, ref.Type, c.wantType)
		}
		if ref.SnapshotID != c.wantSnap {
			t.Errorf("ParseIndexRef(%q): snapshotID=%q, want %q", c.sel, ref.SnapshotID, c.wantSnap)
		}
	}

	if _, err := ParseIndexRef("/tmp", "snapshot:"); err == nil {
		t.Errorf("ParseIndexRef(snapshot:) expected error")
	}
}

// TestDiff_MainVsFsScan_MatchesStatus pins the canonical case: Diff(main,
// fs-scan) must produce exactly the same StatusResult as the test-only
// runStatus helper (the pre-task-32 production status path).
func TestDiff_MainVsFsScan_MatchesStatus(t *testing.T) {
	ms := setupDiffRepo(t)
	defer func() { _ = ms.Close() }()

	// Mutate state so there's actually something to diff.
	root := ms.RootDir
	if err := os.WriteFile(filepath.Join(root, "added.txt"), []byte("new"), 0o644); err != nil {
		t.Fatalf("write added.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("modified content"), 0o644); err != nil {
		t.Fatalf("modify a.txt: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "b.txt")); err != nil {
		t.Fatalf("remove b.txt: %v", err)
	}

	ctx := context.Background()

	// Reference path: runStatus.
	wantSR, err := runStatus(ctx, ms, ms.scanRun(), nil, nil)
	if err != nil {
		t.Fatalf("runStatus: %v", err)
	}

	// Generic engine path: Diff(main, fs-scan).
	gotSR, err := Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil)
	if err != nil {
		t.Fatalf("Diff(main, fs-scan): %v", err)
	}

	assertStatusResultsEqual(t, wantSR, gotSR)
}

// TestDiff_CacheMainVsMain exercises the case-1 path of the engine (no
// fs-scan). After a Status run, cache+main carries the deltas; diffing it
// against bare main should reproduce the same changes the Status reported.
func TestDiff_CacheMainVsMain(t *testing.T) {
	ms := setupDiffRepo(t)
	defer func() { _ = ms.Close() }()

	// Mutate, then run Status to populate cache.idx.
	root := ms.RootDir
	if err := os.WriteFile(filepath.Join(root, "added.txt"), []byte("new"), 0o644); err != nil {
		t.Fatalf("write added.txt: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("modified"), 0o644); err != nil {
		t.Fatalf("modify a.txt: %v", err)
	}

	ctx := context.Background()
	statusSR, err := runStatus(ctx, ms, ms.scanRun(), nil, nil)
	if err != nil {
		t.Fatalf("runStatus: %v", err)
	}

	// Diff(cache+main, main) — left is the post-mutation view, right is the
	// pre-mutation view, so the symmetry is: status's Added → diff's Deleted,
	// status's Deleted → diff's Added, Modified is invariant.
	diffSR, err := Diff(ctx, ms, ms.scanRun(), IndexRef{Type: RefTypeCacheMain}, IndexRef{Type: RefTypeMain}, nil)
	if err != nil {
		t.Fatalf("Diff(cache+main, main): %v", err)
	}

	gotAdded := slices.Clone(diffSR.Added)
	gotDeleted := slices.Clone(diffSR.Deleted)
	slices.Sort(gotAdded)
	slices.Sort(gotDeleted)

	wantAdded := slices.Clone(statusSR.Deleted)
	wantDeleted := slices.Clone(statusSR.Added)
	slices.Sort(wantAdded)
	slices.Sort(wantDeleted)

	if !reflect.DeepEqual(gotAdded, wantAdded) {
		t.Errorf("Added: got %v, want %v (mirror of status.Deleted)", gotAdded, wantAdded)
	}
	if !reflect.DeepEqual(gotDeleted, wantDeleted) {
		t.Errorf("Deleted: got %v, want %v (mirror of status.Added)", gotDeleted, wantDeleted)
	}
	if len(diffSR.Modified) != len(statusSR.Modified) {
		t.Errorf("Modified count: got %d, want %d", len(diffSR.Modified), len(statusSR.Modified))
	}
}

// setupPrimedDiffRepo returns a repo whose cache.idx exists (primed by a
// clean status run) and whose tree then gains added.txt and a modified
// a.txt, so the next fs-scan rewrites cache.idx.
func setupPrimedDiffRepo(t *testing.T) *MetaStore {
	t.Helper()
	ms := setupDiffRepo(t)
	t.Cleanup(func() { _ = ms.Close() })
	if _, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil); err != nil {
		t.Fatalf("prime: %v", err)
	}
	if _, err := os.Stat(ms.CacheFile); err != nil {
		t.Fatalf("prime did not create cache.idx: %v", err)
	}
	if err := os.WriteFile(filepath.Join(ms.RootDir, "added.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ms.RootDir, "a.txt"), []byte("modified content"), 0o644); err != nil {
		t.Fatal(err)
	}
	return ms
}

func statIdentity(t *testing.T, path string) (os.FileInfo, []byte) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path) //nolint:gosec // G304: test path
	if err != nil {
		t.Fatal(err)
	}
	return info, data
}

// KD7: no scan runs when the diff is rejected, so cache.idx keeps its inode.
func TestDiff_RejectsFsScanBothSides(t *testing.T) {
	ms := setupPrimedDiffRepo(t)
	before, _ := statIdentity(t, ms.CacheFile)
	_, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeFsScan}, IndexRef{Type: RefTypeFsScan}, nil)
	if err == nil {
		t.Fatal("expected error for fs-scan on both sides")
	}
	after, _ := statIdentity(t, ms.CacheFile)
	if !os.SameFile(before, after) {
		t.Error("cache.idx was rewritten: a scan ran before the rejection")
	}
}

// KD6: a non-cache right opens before an fs-scan left, so a bad right ref
// fails without the scan having written cache.idx.
func TestDiff_BadRightRefLeavesCacheUntouched(t *testing.T) {
	ms := setupPrimedDiffRepo(t)
	before, beforeData := statIdentity(t, ms.CacheFile)
	_, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeFsScan}, IndexRef{Type: RefTypeSnapshot, SnapshotID: "bogus"}, nil)
	if err == nil {
		t.Fatal("expected error for snapshot:bogus")
	}
	after, afterData := statIdentity(t, ms.CacheFile)
	if !os.SameFile(before, after) || string(beforeData) != string(afterData) {
		t.Error("cache.idx changed: the scan ran before the bad right ref was opened")
	}
}

// KD6 exception: a cache-derived right opens after the scan and so sees the
// refreshed cache. Expected sets are hand-written: post-refresh, fs-scan is
// {a, added, b, sub/c} and the sparse cache delta is {a, added}.
func TestDiff_FsScanVsCacheDerived(t *testing.T) {
	cases := []struct {
		name        string
		right       func(ms *MetaStore) IndexRef
		wantDeleted []string
	}{
		{"cache", func(*MetaStore) IndexRef { return IndexRef{Type: RefTypeCache} }, []string{"b.txt", "sub/c.txt"}},
		{"cache+main", func(*MetaStore) IndexRef { return IndexRef{Type: RefTypeCacheMain} }, nil},
		{"cache.idx by path", func(ms *MetaStore) IndexRef {
			// A different spelling of the same file: identity must be dev/ino.
			return IndexRef{Type: RefTypeFile, Path: filepath.Join(ms.MetaDir, "..", ".dcfh", "cache.idx")}
		}, []string{"b.txt", "sub/c.txt"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ms := setupPrimedDiffRepo(t)
			right := c.right(ms)
			if rightOpensFirst(ms, IndexRef{Type: RefTypeFsScan}, right) {
				t.Fatal("cache-derived right would open first; exception branch not taken")
			}
			got, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeFsScan}, right, nil)
			if err != nil {
				t.Fatalf("diff: %v", err)
			}
			deleted := slices.Sorted(slices.Values(got.Deleted))
			if len(got.Added) != 0 || len(got.Modified) != 0 || !slices.Equal(deleted, c.wantDeleted) {
				t.Errorf("got added=%v modified=%v deleted=%v; want deleted=%v only", got.Added, got.Modified, deleted, c.wantDeleted)
			}
		})
	}
}

// diff cache filesystem: the left cache opens first, before the refresh, so
// it is the primed (empty) delta and every on-disk path is Added.
func TestDiff_CacheVsFsScanUnchanged(t *testing.T) {
	ms := setupPrimedDiffRepo(t)
	got, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeCache}, IndexRef{Type: RefTypeFsScan}, nil)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	added := slices.Sorted(slices.Values(got.Added))
	want := []string{"a.txt", "added.txt", "b.txt", "sub/c.txt"}
	if !slices.Equal(added, want) || len(got.Deleted) != 0 {
		t.Errorf("got added=%v deleted=%v; want added=%v", added, got.Deleted, want)
	}
}

// Fresh repo, no cache.idx yet: the stat fails, so the given order is kept
// and the scan creates cache.idx before the file side opens.
func TestDiff_FsScanVsCachePathFreshRepo(t *testing.T) {
	ms := setupDiffRepo(t)
	defer func() { _ = ms.Close() }()
	if _, err := os.Stat(ms.CacheFile); !os.IsNotExist(err) {
		t.Fatalf("precondition: cache.idx should not exist yet (err=%v)", err)
	}
	t.Chdir(ms.RootDir)
	right := IndexRef{Type: RefTypeFile, Path: filepath.Join(".dcfh", "cache.idx")}
	if _, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeFsScan}, right, nil); err != nil {
		t.Fatalf("diff filesystem .dcfh/cache.idx on a fresh repo: %v", err)
	}
}

func setupDiffRepo(t *testing.T) *MetaStore {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"a.txt":     "alpha",
		"b.txt":     "beta",
		"sub/c.txt": "gamma",
	}
	for rel, body := range files {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	ms := NewMetaStore(root, filepath.Join(root, ".dcfh"))
	if err := runUpdate(context.Background(), ms, ms.scanRun(), map[string]string{}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	return ms
}

func assertStatusResultsEqual(t *testing.T, want, got *StatusResult) {
	t.Helper()
	wantMod := slices.Clone(want.Modified)
	gotMod := slices.Clone(got.Modified)
	wantAdd := slices.Clone(want.Added)
	gotAdd := slices.Clone(got.Added)
	wantDel := slices.Clone(want.Deleted)
	gotDel := slices.Clone(got.Deleted)
	slices.Sort(wantMod)
	slices.Sort(gotMod)
	slices.Sort(wantAdd)
	slices.Sort(gotAdd)
	slices.Sort(wantDel)
	slices.Sort(gotDel)
	if !reflect.DeepEqual(wantMod, gotMod) {
		t.Errorf("Modified: got %v, want %v", gotMod, wantMod)
	}
	if !reflect.DeepEqual(wantAdd, gotAdd) {
		t.Errorf("Added: got %v, want %v", gotAdd, wantAdd)
	}
	if !reflect.DeepEqual(wantDel, gotDel) {
		t.Errorf("Deleted: got %v, want %v", gotDel, wantDel)
	}
	if want.ModifiedBytes != got.ModifiedBytes {
		t.Errorf("ModifiedBytes: got %d, want %d", got.ModifiedBytes, want.ModifiedBytes)
	}
	if want.AddedBytes != got.AddedBytes {
		t.Errorf("AddedBytes: got %d, want %d", got.AddedBytes, want.AddedBytes)
	}
	if want.DeletedBytes != got.DeletedBytes {
		t.Errorf("DeletedBytes: got %d, want %d", got.DeletedBytes, want.DeletedBytes)
	}
}
