//go:build linux

package dircachefilehash

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// The TC numbers are those of task 50.

// dryRun does a dry run of an update in a store of its own, and fails if
// anything in the meta dir is not as before.
func dryRun(t *testing.T, root string, paths ...string) (*UpdateResult, error) {
	t.Helper()
	meta := filepath.Join(root, ".dcfh")
	before := folderState(t, meta) // before the store is opened, which must not write either
	repo := newLocalRepo(openMS(t, root))
	res, err := repo.Apply(context.Background(), ApplyRequest{Paths: paths, DryRun: true})
	if closeErr := repo.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	assertFolder(t, meta, before)
	return res, err
}

// openMS opens the store of root as the command does, without creating an index.
func openMS(t *testing.T, root string) *MetaStore {
	t.Helper()
	ms, err := OpenMetaStore(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

// changes names what differs between two indexes, in the lists of an update.
func changes(before, after map[string]string) (added, modified, deleted []string) {
	for _, p := range sortedPaths(after) {
		if old, ok := before[p]; !ok {
			added = append(added, p)
		} else if old != after[p] {
			modified = append(modified, p)
		}
	}
	for _, p := range sortedPaths(before) {
		if _, ok := after[p]; !ok {
			deleted = append(deleted, p)
		}
	}
	return added, modified, deleted
}

// changeBaseTree makes one change of each kind, inside in/ and outside it.
func changeBaseTree(t *testing.T, root string) {
	t.Helper()
	writeFile(t, root, "c.txt", "other content")
	writeFile(t, root, "new.txt", "new")
	writeFile(t, root, "in/new.txt", "new")
	mustRemove(t, root, "in2/b.txt", "in/sub/d.txt")
	if err := os.Chmod(filepath.Join(root, "in/a.txt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(root, "in.txt"), 0); err != nil { // has an entry
		t.Fatal(err)
	}
	writeFile(t, root, "in/unreadable.txt", "new")
	if err := os.Chmod(filepath.Join(root, "in/unreadable.txt"), 0); err != nil {
		t.Fatal(err)
	}
}

// TC-1, TC-2, TC-3: whatever the index files are like, a dry run changes none
// of them, and says what the real update then does.
func TestDryRunForetellsUpdate(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every file")
	}
	for _, paths := range [][]string{nil, {"in"}} {
		for _, main := range []string{"sound", "damaged", "missing"} {
			for _, cache := range []string{"sound", "damaged", "missing"} {
				t.Run(strings.Join(paths, "")+" main "+main+" cache "+cache, func(t *testing.T) {
					root, ms := baseRepo(t)
					defer func() { _ = ms.Close() }()
					changeBaseTree(t, root)
					if cache != "missing" {
						statusOf(t, root)
					}
					if cache == "damaged" {
						corruptAt(t, ms.CacheFile, corruptions[0].fn)
					}
					before := entriesOf(t, ms.IndexFile)
					switch main {
					case "damaged":
						before = nil // counts as empty
						corruptAt(t, ms.IndexFile, corruptions[0].fn)
					case "missing":
						before = nil
						mustRemove(t, root, ".dcfh/main.idx")
					}

					got, dryErr := dryRun(t, root, paths...)
					repo := newLocalRepo(openMS(t, root))
					defer func() { _ = repo.Close() }()
					want, err := repo.Apply(context.Background(), ApplyRequest{Paths: paths})
					if main == "damaged" && paths != nil {
						if dryErr == nil || err == nil || dryErr.Error() != err.Error() {
							t.Fatalf("dry run: %v, update: %v; want the same error", dryErr, err)
						}
						return
					}
					if dryErr != nil || err != nil {
						t.Fatalf("dry run: %v, update: %v", dryErr, err)
					}

					after := entriesOf(t, ms.IndexFile)
					added, modified, deleted := changes(before, after)
					if !slices.Equal(slices.Sorted(slices.Values(got.Added)), added) ||
						!slices.Equal(slices.Sorted(slices.Values(got.Modified)), modified) ||
						!slices.Equal(slices.Sorted(slices.Values(got.Deleted)), deleted) {
						t.Errorf("dry run names\n%v, %v, %v, the update did\n%v, %v, %v",
							got.Added, got.Modified, got.Deleted, added, modified, deleted)
					}
					if main == "sound" && (len(added) == 0 || len(modified) == 0 || len(deleted) == 0) {
						t.Errorf("fixture: added %v, modified %v, deleted %v", added, modified, deleted)
					}
					if got.FileCount != want.FileCount || got.TotalSize != want.TotalSize {
						t.Errorf("totals %d, %d, the update has %d, %d", got.FileCount, got.TotalSize, want.FileCount, want.TotalSize)
					}

					unread := func(w []string) []string {
						return slices.DeleteFunc(slices.Clone(w), func(s string) bool { return !strings.HasPrefix(s, "could not read") })
					}
					if g, w := unread(got.Warnings), unread(want.Warnings); len(w) == 0 || !slices.Equal(g, w) {
						t.Errorf("warnings %q, the update has %q", g, w)
					}
					all := strings.Join(got.Warnings, "\n")
					if strings.Contains(all, "every file counts as new") != (main == "damaged") {
						t.Errorf("main.idx is %s, the warnings are %q", main, got.Warnings)
					}
					if strings.Contains(all, "would drop the unreadable "+ms.CacheFile) != (cache == "damaged" && paths != nil) {
						t.Errorf("cache.idx is %s, the warnings are %q", cache, got.Warnings)
					}
				})
			}
		}
	}
}

// TC-4: a path that cannot be used is the same error, with main.idx missing too.
func TestDryRunRefusesPaths(t *testing.T) {
	for _, missing := range []bool{false, true} {
		for _, path := range []string{"nope", "../outside"} {
			t.Run(fmt.Sprintf("%s, main.idx missing %v", path, missing), func(t *testing.T) {
				root, ms := baseRepo(t)
				defer func() { _ = ms.Close() }()
				if missing {
					mustRemove(t, root, ".dcfh/main.idx")
				}
				_, dryErr := dryRun(t, root, path)
				repo := newLocalRepo(openMS(t, root))
				defer func() { _ = repo.Close() }()
				_, err := repo.Apply(context.Background(), ApplyRequest{Paths: []string{path}})
				if dryErr == nil || err == nil || dryErr.Error() != err.Error() {
					t.Errorf("dry run: %v, update: %v", dryErr, err)
				}
			})
		}
	}
}

// TC-5: a root that cannot be read fails, and leaves the meta dir alone.
func TestDryRunUnreadableRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every directory")
	}
	root := t.TempDir()
	writeBaseTree(t, root)
	meta := filepath.Join(t.TempDir(), "x.dcfh")
	ms := CreateMetaStore(root, meta)
	defer func() { _ = ms.Close() }()
	before := folderState(t, meta)
	if err := os.Chmod(root, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) }) //nolint:gosec // G302: test temp dir
	repo := newLocalRepo(ms)
	_, dryErr := repo.Apply(context.Background(), ApplyRequest{DryRun: true})
	assertFolder(t, meta, before)
	_, err := repo.Apply(context.Background(), ApplyRequest{})
	if dryErr == nil || err == nil || dryErr.Error() != err.Error() {
		t.Errorf("dry run: %v, update: %v", dryErr, err)
	}
}

// TC-6: a meta dir that cannot be written is no obstacle.
func TestDryRunReadOnlyMetaDir(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write everywhere")
	}
	for _, ignore := range []bool{true, false} {
		t.Run(fmt.Sprintf("ignore file %v", ignore), func(t *testing.T) {
			root, ms := baseRepo(t)
			defer func() { _ = ms.Close() }()
			writeFile(t, root, "new.txt", "new")
			if !ignore {
				mustRemove(t, root, ".dcfh/ignore")
			}
			if err := os.Chmod(ms.MetaDir, 0o500); err != nil { //nolint:gosec // G302: the mode under test
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(ms.MetaDir, 0o700) }) //nolint:gosec // G302: test temp dir
			res, err := dryRun(t, root)
			if err != nil || !slices.Equal(res.Added, []string{"new.txt"}) {
				t.Errorf("%+v, %v", res, err)
			}
		})
	}
}

// TC-7: a cancelled dry run is an error.
func TestDryRunCancelled(t *testing.T) {
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	before := folderState(t, ms.MetaDir)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newLocalRepo(ms).Apply(ctx, ApplyRequest{DryRun: true}); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
	assertFolder(t, filepath.Join(root, ".dcfh"), before)
}

// TC-8: the last stage of a dry run refuses an entry that is too large for the
// index, as the writer does, and counts the others.
func TestDrainRetiredChecksSize(t *testing.T) {
	drain := func(paths ...string) (RepoStats, error) {
		ch := make(chan *PipelineEntry, len(paths))
		for _, p := range paths {
			ch <- &PipelineEntry{Entry: NewBEScanEntry(p, &mockFileInfo{name: p}, &syscall.Stat_t{})}
		}
		close(ch)
		return drainRetired(context.Background(), ch, checkEntrySizes)
	}
	if got, err := drain("a", strings.Repeat("l", format.MaxPathLen)); err != nil || got.FileCount != 2 {
		t.Errorf("%+v, %v", got, err)
	}
	if got, err := drain("a", strings.Repeat("l", format.MaxPathLen+9)); err == nil || !strings.Contains(err.Error(), "too long for the index") || got != (RepoStats{}) {
		t.Errorf("%+v, %v", got, err)
	}
}

// TC-9: the hashes are not kept, and a real update after a dry run is the one
// that it would have been without.
func TestUpdateAfterDryRun(t *testing.T) {
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	writeFile(t, root, "c.txt", "other content")
	if _, err := dryRun(t, root); err != nil {
		t.Fatal(err)
	}
	hashed := recordHashes(t)
	mustUpdate(t, root)
	if got := hashed(); !slices.Equal(got, []string{"c.txt"}) {
		t.Errorf("hashed %v", got)
	}
	if got := slices.Collect(maps.Keys(entriesOf(t, ms.IndexFile))); len(got) != len(baseFiles) {
		t.Errorf("main.idx holds %v", got)
	}
}

// TC-10: with a remote repository too, the local meta dir stays as it is, and
// the dry run names what the update then does.
func TestDryRunRemote(t *testing.T) {
	eachUnreadKind(t, func(t *testing.T, kind string) {
		root, s := unreadSide(t, kind)
		writeFile(t, root, "new.txt", "new")
		writeFile(t, root, "in/a.txt", "other content")
		mustRemove(t, root, "out/c.txt")
		state := folderState(t, s.ms.MetaDir)
		before := entriesOf(t, s.ms.IndexFile)
		got, err := s.repo.Apply(t.Context(), ApplyRequest{DryRun: true})
		if err != nil {
			t.Fatal(err)
		}
		assertFolder(t, s.ms.MetaDir, state)
		s.apply(t)
		added, modified, deleted := changes(before, entriesOf(t, s.ms.IndexFile))
		if len(added) == 0 || len(modified) == 0 ||
			!slices.Equal(got.Added, added) || !slices.Equal(got.Modified, modified) || !slices.Equal(got.Deleted, deleted) {
			t.Errorf("dry run: %v, %v, %v; update: %v, %v, %v", got.Added, got.Modified, got.Deleted, added, modified, deleted)
		}
	})
}

// TC-16: a missing ignore file is not made, neither by a dry run nor through a
// symlink to nothing; init makes it.
func TestMissingIgnoreFile(t *testing.T) {
	root, ms := baseRepo(t)
	defer func() { _ = ms.Close() }()
	ignore := filepath.Join(ms.MetaDir, "ignore")
	if _, err := os.Stat(ignore); err != nil {
		t.Fatalf("init: %v", err)
	}
	mustRemove(t, root, ".dcfh/ignore")
	if _, err := dryRun(t, root); err != nil {
		t.Error(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.Symlink(target, ignore); err != nil {
		t.Fatal(err)
	}
	repo := newLocalRepo(openMS(t, root))
	defer func() { _ = repo.Close() }()
	if _, err := repo.Apply(t.Context(), ApplyRequest{DryRun: true}); err != nil {
		t.Error(err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Errorf("the target of the symlink: %v", err)
	}
}

// TC-17: the lists can be read after the repository is closed, when main.idx
// is no longer mapped.
func TestDryRunResultOutlivesRepo(t *testing.T) {
	root, ms := baseRepo(t)
	if err := ms.Close(); err != nil {
		t.Fatal(err)
	}
	mustRemove(t, root, "c.txt")
	res, err := dryRun(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.DeletedSizes["c.txt"]; !ok || !slices.Equal(res.Deleted, []string{"c.txt"}) {
		t.Errorf("deleted %q, sizes %v", res.Deleted, res.DeletedSizes)
	}
}
