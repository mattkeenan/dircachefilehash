package dircachefilehash

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// setupMemoTestRepo creates a populated dcfh repo and closes the
// originating MetaStore, so the test can open a fresh one with an
// empty memo against the on-disk state.
func setupMemoTestRepo(t *testing.T) string {
	t.Helper()
	testDir := filepath.Join(t.TempDir(), "memo")
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(testDir, name), []byte(name), 0644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	ms := NewMetaStore(testDir, testDir)
	if err := runUpdate(context.Background(), ms, ms.scanRun(), map[string]string{}); err != nil {
		_ = ms.Close()
		t.Fatalf("update: %v", err)
	}
	if err := ms.Close(); err != nil {
		t.Fatalf("close setup ms: %v", err)
	}
	return testDir
}

// TestLoadMainIndexSharesMmap verifies that the read-only mmap memo
// returns the same *mmapIndexFile across repeated LoadMainIndex calls
// when the on-disk file is unchanged.
func TestLoadMainIndexSharesMmap(t *testing.T) {
	testDir := setupMemoTestRepo(t)

	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	sl1, err := ms.LoadMainIndex()
	if err != nil {
		t.Fatalf("load #1: %v", err)
	}
	idx1 := ms.mainIndex
	if idx1 == nil {
		t.Fatal("ms.mainIndex nil after load #1")
	}

	sl2, err := ms.LoadMainIndex()
	if err != nil {
		t.Fatalf("load #2: %v", err)
	}
	if ms.mainIndex != idx1 {
		t.Errorf("expected memo hit (same *mmapIndexFile); got idx1=%p idx2=%p", idx1, ms.mainIndex)
	}
	if sl1.Length() != sl2.Length() || sl1.Length() == 0 {
		t.Errorf("skiplist lengths: sl1=%d sl2=%d", sl1.Length(), sl2.Length())
	}
}

// TestLoadMainIndexInvalidatesOnMtimeChange verifies that a stat change
// on main.idx (mtime touch) causes the next LoadMainIndex to load fresh
// and orphan the previous mapping. This isolates the memo's invalidation
// path from Update's side-effects.
func TestLoadMainIndexInvalidatesOnMtimeChange(t *testing.T) {
	testDir := setupMemoTestRepo(t)

	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	if _, err := ms.LoadMainIndex(); err != nil {
		t.Fatalf("load #1: %v", err)
	}
	idx1 := ms.mainIndex

	// Bump mtime forward; dev/inode/size unchanged but the memo's
	// cachedStat compares mtime too, so this triggers invalidation.
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(ms.IndexFile, future, future); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	if _, err := ms.LoadMainIndex(); err != nil {
		t.Fatalf("load #2: %v", err)
	}
	if ms.mainIndex == idx1 {
		t.Errorf("expected stat-mismatch invalidation; both loads returned %p", idx1)
	}

	ms.loadedMu.Lock()
	orphans := len(ms.orphanIndices)
	cached := len(ms.loadedIndices)
	ms.loadedMu.Unlock()
	if orphans != 1 {
		t.Errorf("expected exactly 1 orphan after invalidation, got %d", orphans)
	}
	if cached != 1 {
		t.Errorf("expected 1 cached mapping after invalidation, got %d", cached)
	}
}

// TestLoadMainIndexNoLeak verifies that repeated LoadMainIndex calls
// (no on-disk change between them) leave a single cached mapping with
// refCount=1 and no orphans. The pre-memo behaviour overwrote
// ms.mainIndex on each call without DecRef, leaking mappings until
// process exit.
func TestLoadMainIndexNoLeak(t *testing.T) {
	testDir := setupMemoTestRepo(t)

	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	for i := range 10 {
		if _, err := ms.LoadMainIndex(); err != nil {
			t.Fatalf("load #%d: %v", i, err)
		}
	}

	ms.loadedMu.Lock()
	cached := len(ms.loadedIndices)
	orphans := len(ms.orphanIndices)
	ms.loadedMu.Unlock()
	if cached != 1 {
		t.Errorf("expected 1 cached mapping, got %d", cached)
	}
	if orphans != 0 {
		t.Errorf("expected 0 orphans, got %d", orphans)
	}
	if ms.mainIndex == nil {
		t.Fatal("ms.mainIndex nil after 10 loads")
	}
	if rc := ms.mainIndex.RefCount(); rc != 1 {
		t.Errorf("expected refCount=1 (memo's single ref), got %d", rc)
	}
}

// TestStatusUsesSingleMainMapping is the headline correctness check:
// dcfh status's Diff(main, fs-scan) path used to load main.idx twice,
// once via OpenRef(RefTypeMain) and once via refreshFsScanCache. With
// the memo, both should hit the same *mmapIndexFile.
func TestStatusUsesSingleMainMapping(t *testing.T) {
	testDir := setupMemoTestRepo(t)

	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	// Prime the memo so we observe the steady state.
	if _, err := ms.LoadMainIndex(); err != nil {
		t.Fatalf("prime: %v", err)
	}
	idxBefore := ms.mainIndex

	// Run Diff(main, fs-scan) — exactly the dcfh-status code path.
	if _, err := Diff(context.Background(), ms, ms.scanRun(), IndexRef{Type: RefTypeMain}, IndexRef{Type: RefTypeFsScan}, nil); err != nil {
		t.Fatalf("diff: %v", err)
	}

	// ms.mainIndex should still point at the same mapping as before:
	// both OpenRef(RefTypeMain) and refreshFsScanCache hit the memo.
	if ms.mainIndex != idxBefore {
		t.Errorf("Diff(main, fs-scan) replaced main mapping; expected memo hit on both sides")
	}

	// And there should be no orphans accumulated from the diff itself.
	ms.loadedMu.Lock()
	orphans := len(ms.orphanIndices)
	ms.loadedMu.Unlock()
	if orphans != 0 {
		t.Errorf("Diff(main, fs-scan) produced %d orphan mappings; expected 0", orphans)
	}
}

// copyIndexFixture copies the v4 main.idx written by setupMemoTestRepo
// (the current writer always emits v4, so the load is mmap-backed) to a
// standalone path outside .dcfh, for use as a RefTypeFile ref.
func copyIndexFixture(t *testing.T, src string) string {
	t.Helper()
	data, err := os.ReadFile(src) //nolint:gosec // G304: test fixture path
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	dst := filepath.Join(t.TempDir(), "copy.idx")
	if err := os.WriteFile(dst, data, 0600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return dst
}

// TestOpenFileRefCloserKeepsMapping pins KD12 Part 1: running openFileRef's
// closer must not release the mapping the memo still serves. Pointer and
// counter checks only — a dereference after a release could fault.
func TestOpenFileRefCloserKeepsMapping(t *testing.T) {
	testDir := setupMemoTestRepo(t)
	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()
	path := copyIndexFixture(t, ms.IndexFile)

	_, closer, err := OpenRef(context.Background(), ms, nil, IndexRef{Type: RefTypeFile, Path: path})
	if err != nil {
		t.Fatalf("OpenRef file: %v", err)
	}
	ms.loadedMu.Lock()
	idx := ms.loadedIndices[path]
	ms.loadedMu.Unlock()
	if idx == nil || idx.File == nil {
		t.Fatal("file ref not memoised")
	}
	if idx.File.heapBacked {
		t.Fatal("fixture loaded heap-backed; the test needs a v4 mmap-backed index to be meaningful")
	}

	if err := closer(); err != nil {
		t.Fatalf("closer: %v", err)
	}
	if rc := idx.File.RefCount(); rc <= 0 {
		t.Errorf("closer released the mapping: refCount=%d", rc)
	}
	ms.loadedMu.Lock()
	still := ms.loadedIndices[path]
	ms.loadedMu.Unlock()
	if still != idx {
		t.Errorf("memo entry changed after closer: %p -> %p", idx, still)
	}
}

// TestLoadIndexRejectsNonRegular covers both guards: the pre-open stat in
// loadIndexShared and the fd check in loadIndexFromFileWithTracking. The
// error must not read as not-found (LoadMainIndex would truncate).
func TestLoadIndexRejectsNonRegular(t *testing.T) {
	testDir := setupMemoTestRepo(t)
	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	check := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected rejection, got nil")
		}
		if os.IsNotExist(err) {
			t.Fatalf("rejection reads as not-found: %v", err)
		}
		if !strings.Contains(err.Error(), "not a regular file") {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	t.Run("dir_shared", func(t *testing.T) {
		_, err := ms.loadIndexShared(t.TempDir())
		check(t, err)
	})
	t.Run("devnull_shared", func(t *testing.T) {
		_, err := ms.loadIndexShared(os.DevNull)
		check(t, err)
	})
	t.Run("fifo_fd_guard", func(t *testing.T) {
		fifo := filepath.Join(t.TempDir(), "fifo.idx")
		if err := syscall.Mkfifo(fifo, 0600); err != nil {
			t.Skipf("mkfifo: %v", err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := ms.loadIndexFromFileWithTracking(fifo)
			done <- err
		}()
		select {
		case err := <-done:
			check(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("open of a FIFO blocked; O_NONBLOCK missing")
		}
	})
}

// TestLegacyIndexMemoSelfConsistent pins that the heap-transcode return
// site also records Stat: otherwise every legacy load compares unequal
// and is evicted and reloaded on each call.
func TestLegacyIndexMemoSelfConsistent(t *testing.T) {
	ms := trackingMetaStore()
	defer func() { _ = ms.Close() }()
	for i := range 3 {
		if _, err := ms.loadIndexShared(goldenV3); err != nil {
			t.Fatalf("load #%d: %v", i, err)
		}
	}
	ms.loadedMu.Lock()
	orphans := len(ms.orphanIndices)
	ms.loadedMu.Unlock()
	if orphans != 0 {
		t.Errorf("legacy index re-loaded on unchanged file: %d orphans", orphans)
	}
}

// TestApplyDoesNotReloadMainIndex pins that update reports its totals
// without mapping the main.idx it has just written (Task 33: that reload
// was the whole fresh-update RSS peak).
func TestApplyDoesNotReloadMainIndex(t *testing.T) {
	testDir := setupMemoTestRepo(t)
	ms := NewMetaStore(testDir, testDir)
	defer func() { _ = ms.Close() }()

	if err := os.WriteFile(filepath.Join(testDir, "a.txt"), []byte("changed"), 0644); err != nil {
		t.Fatalf("modify: %v", err)
	}
	ms.loadedMu.Lock()
	orphansBefore := len(ms.orphanIndices)
	ms.loadedMu.Unlock()

	if _, err := newLocalRepo(ms).Apply(context.Background(), ApplyRequest{}); err != nil {
		t.Fatalf("apply: %v", err)
	}

	info, err := os.Stat(ms.IndexFile)
	if err != nil {
		t.Fatalf("stat main.idx: %v", err)
	}
	newStat := statForMemo(info)
	ms.loadedMu.Lock()
	defer ms.loadedMu.Unlock()
	if got := len(ms.orphanIndices); got != orphansBefore {
		t.Errorf("orphanIndices grew from %d to %d: the old main.idx mapping was evicted by a reload", orphansBefore, got)
	}
	for path, idx := range ms.loadedIndices {
		if idx.Stat == newStat {
			t.Errorf("new main.idx was mapped after update (memo key %s)", path)
		}
	}
}
