package dircachefilehash

import (
	"context"
	"testing"
)

// DiffRefs owns the -v CleanStatus fold now that runStatus is test-only;
// the helper's own copy would keep every runStatus caller passing even if
// DiffRefs lost it, so test DiffRefs directly.
func TestDiffRefs_VerboseAttachesCleanStatus(t *testing.T) {
	repo, root := newTestRepo(t)
	defer func() { _ = repo.Close() }()
	ctx := context.Background()
	writeFile(t, root, "a.txt", "a")
	if _, err := repo.Apply(ctx, ApplyRequest{}); err != nil {
		t.Fatal(err)
	}

	quiet, err := repo.DiffRefs(ctx, DiffRefsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if quiet.CleanStatus != nil {
		t.Error("CleanStatus set without -v")
	}
	loud, err := repo.DiffRefs(ctx, DiffRefsRequest{Options: Options{Verbose: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if loud.CleanStatus == nil {
		t.Error("CleanStatus missing with -v")
	}
	// Diff is a thin alias over DiffRefs and inherits the fold.
	viaDiff, err := repo.Diff(ctx, DiffRequest{Options: Options{Verbose: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if viaDiff.CleanStatus == nil {
		t.Error("Diff lost the CleanStatus fold")
	}
}

// Override isolation — KNOWN LEAK, pinned as observed. DiffRefs applies
// overrides via ms.config.ApplyOverrides, which mutates the handle's config,
// so a per-call --hash-workers persists into later calls on the same Repo.
// runStatus used a throwaway ScanRun and did not leak; routing Diff through
// DiffRefs extends the pre-existing DiffRefs behaviour to it. Irrelevant to
// the one-shot CLI; real for library callers. Filed in BACKLOG.md ("Repo
// handle leaks per-call config overrides"); when fixed, flip the final
// assertion to expect baseline.
func TestDiffRefs_OverridesPersistOnHandle(t *testing.T) {
	repo, root := newTestRepo(t)
	defer func() { _ = repo.Close() }()
	ctx := context.Background()
	writeFile(t, root, "a.txt", "a")
	if _, err := repo.Apply(ctx, ApplyRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DiffRefs(ctx, DiffRefsRequest{}); err != nil {
		t.Fatal(err)
	}
	baseline := repo.hashWorkers

	if _, err := repo.DiffRefs(ctx, DiffRefsRequest{Options: Options{HashWorkers: baseline + 3}}); err != nil {
		t.Fatal(err)
	}
	if repo.hashWorkers != baseline+3 {
		t.Fatalf("override not applied: hashWorkers=%d, want %d", repo.hashWorkers, baseline+3)
	}
	if _, err := repo.DiffRefs(ctx, DiffRefsRequest{}); err != nil {
		t.Fatal(err)
	}
	if repo.hashWorkers != baseline+3 {
		t.Errorf("hashWorkers=%d: the known override leak changed shape (want the leaked %d); update the BACKLOG item", repo.hashWorkers, baseline+3)
	}
}
