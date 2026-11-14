package dircachefilehash

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// KD10: the tree is sourced from the diff's right ref. For
// `diff snapshot:base main`-style pairs it must show the right ref's entries
// and sizes, not the current main+cache universe.
func TestPostRunTree_FromRightRef(t *testing.T) {
	repo, root := newTestRepo(t)
	defer func() { _ = repo.Close() }()
	ctx := context.Background()

	writeFile(t, root, "kept.txt", "kept\n")
	writeFile(t, root, "old-only.txt", "this was in the snapshot\n")
	if _, err := repo.Apply(ctx, ApplyRequest{}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if _, err := NewSnapshotRepository(repo.ms.MetaDir).CreateSnapshot(root, []string{"base"}); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "old-only.txt")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "new-only.txt", "new\n")
	if _, err := repo.Apply(ctx, ApplyRequest{}); err != nil {
		t.Fatalf("apply 2: %v", err)
	}

	// diff main snapshot:base — right is the snapshot.
	res, err := repo.DiffRefs(ctx, DiffRefsRequest{Left: "main", Right: "snapshot:base"})
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	rightRef := IndexRef{Type: RefTypeSnapshot, SnapshotID: "base"}
	tree, err := repo.PostRunTree(ctx, ChangeSet{
		Added: res.Added, Modified: res.Modified, Deleted: res.Deleted, DeletedSizes: res.DeletedSizes,
	}, WithTreeRef(rightRef))
	if err != nil {
		t.Fatalf("PostRunTree: %v", err)
	}
	old := descend(t, tree.Root, "old-only.txt")
	if old.Cat != Added || old.Stats.Bytes != int64(len("this was in the snapshot\n")) {
		t.Errorf("old-only.txt: cat=%v stats=%+v; want Added with its snapshot size", old.Cat, old.Stats)
	}
	gone := descend(t, tree.Root, "new-only.txt") // only on the left: unioned as Deleted
	if gone.Cat != Deleted || gone.Stats.DeletedBytes != int64(len("new\n")) {
		t.Errorf("new-only.txt: cat=%v stats=%+v; want Deleted with DeletedSizes size", gone.Cat, gone.Stats)
	}
}

// The fs-scan → cache+main mapping keeps PostRunTree an index read: a
// fs-scan tree ref must not walk or rewrite cache.idx.
func TestPostRunTree_FsScanRefDoesNotScan(t *testing.T) {
	repo, root := newTestRepo(t)
	defer func() { _ = repo.Close() }()
	ctx := context.Background()
	writeFile(t, root, "a.txt", "a")
	if _, err := repo.Apply(ctx, ApplyRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DiffRefs(ctx, DiffRefsRequest{}); err != nil { // creates cache.idx
		t.Fatal(err)
	}
	before, err := os.Stat(repo.ms.CacheFile)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "b.txt", "b") // a walk would now rewrite cache.idx
	if _, err := repo.PostRunTree(ctx, ChangeSet{}, WithTreeRef(IndexRef{Type: RefTypeFsScan})); err != nil {
		t.Fatalf("PostRunTree: %v", err)
	}
	after, err := os.Stat(repo.ms.CacheFile)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Error("PostRunTree with an fs-scan ref rewrote cache.idx: it walked the filesystem")
	}
}

// Labels from an arbitrary index are hostile input: control bytes must not
// reach the terminal.
func TestBuildTree_HostilePathLabel(t *testing.T) {
	tree := buildTreeFromEntries([]treeEntry{{Path: "d\x1b[2J/f\x07.txt", Size: 1}}, ChangeSet{})
	for _, c := range tree.Root.Children {
		for _, l := range []string{c.Label, c.Children[0].Label} {
			for _, r := range l {
				if r < 0x20 || r == 0x7f {
					t.Errorf("label %q carries a control byte", l)
				}
			}
		}
	}
}

// A corrupt negative size clamps to zero, and near-max sizes saturate
// rather than wrapping an ancestor negative.
func TestBuildTree_SizeClampAndSaturate(t *testing.T) {
	tree := buildTreeFromEntries([]treeEntry{
		{Path: "neg.txt", Size: -100},
		{Path: "ok.txt", Size: 10},
	}, ChangeSet{})
	if tree.Root.Stats.Bytes != 10 {
		t.Errorf("root Bytes = %d, want 10 (negative clamped)", tree.Root.Stats.Bytes)
	}

	big := buildTreeFromEntries([]treeEntry{
		{Path: "d/a", Size: math.MaxInt64 - 1},
		{Path: "d/b", Size: math.MaxInt64 - 1},
		{Path: "c", Size: math.MaxInt64 - 1},
	}, ChangeSet{Added: []string{"d/a", "d/b", "c"}})
	for _, n := range []*Node{big.Root, descend(t, big.Root, "d")} {
		if n.Stats.Bytes != math.MaxInt64 || n.Stats.AddedBytes != math.MaxInt64 {
			t.Errorf("%q: Bytes=%d AddedBytes=%d, want saturated at MaxInt64", n.Label, n.Stats.Bytes, n.Stats.AddedBytes)
		}
	}
}
