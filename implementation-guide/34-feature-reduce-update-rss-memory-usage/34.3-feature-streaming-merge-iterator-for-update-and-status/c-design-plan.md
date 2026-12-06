# Streaming merge-iterator for update and status - Design
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
The update and status comparison side iterates the mapped `main.idx` in file order, with the cache overlay merged on read. Pages are released behind the load-time validation and behind the cursor.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Key Decisions
### KD1 — Validate at load, windowed, with drop-behind. No deferred checksum.
- **Decision**: `loadIndexFromFileWithTracking` keeps checksum verification and `parseTrackedEntries` before it returns. Both walk the mapping in order and release each finished window with `MADV_DONTNEED`.
- **Rationale**: FR2 requires every corruption case to be caught before any entry is used, with the baseline outcome; for example, full update falls back when `main.idx` won't load. If the checksum were checked during the pass, corruption would be found after output, hashing or temp writes had already started, and every caller would need abort and restart paths. Validating at load with drop-behind meets NFR1 just as well, because the mapping is never fully resident, and it changes no semantics. This replaces the mechanism in a-task-plan milestone 2; b-requirements already states it as an outcome.
- **Trade-off**: a page can fault three times (checksum, parse, pass). After the first, these are minor faults from the page cache: about 140k pages at 570 MB, tens of ms per pass. g- measures `ru_minflt` and wall time.
  - Folding the checksum into the parse walk would save one pass. Only do it if g- shows the extra pass matters.
- **Applies to every load through the memo.** `DONTNEED` on an unmodified `PROT_READ`, `MAP_PRIVATE` file mapping is correctness-safe: the next access refaults the same bytes (see KD7 for the invariant). Out-of-scope consumers get identical results and lower RSS, and no access mode has to be threaded through the memo.

### KD2 — A sorted view over `Index.Refs`, with skiplist fall-back.
- **Decision**: `parseTrackedEntries` also records whether paths are strictly ascending, in a new `Index.Sorted`.
  - Paths come from `binaryEntry.RelativePath()`, the same key the skiplist extracts.
  - The comparison is `strings.Compare`, the comparator shared by the skiplist and Hwang-Lin.
  - With `Sorted`, the caller gets a `sortedRefsIterator`. Otherwise it gets today's skiplist iterator over `buildSkiplistFromRefs`.
- **Rationale**: FR1 requires baseline results for out-of-order or duplicate input. The skiplist sorts and collapses such input, so the fall-back reproduces the baseline exactly. The check is one compare per entry during a walk that already happens.
- **Trade-off**: malformed input keeps the old memory cost.

### KD3 — The cache overlay stays a skiplist, merged on read.
- **Decision**:
  - `loadCacheIndex` is unchanged: `cache.idx` plus timestamped caches, merged oldest to newest, a corrupt timestamped cache skipped.
  - A new `mergeIterator(base, overlay)` emits paths in order. When paths are equal it emits the overlay entry, tombstones included, and drops the base entry (`MergeTheirs`).
- **Contract**:
  - errors from either side are returned unchanged and are terminal;
  - when one side is exhausted, the other drains;
  - `Close` closes both sides, is idempotent, and returns the first error.
- **Rationale**: the cache is a sparse delta, bounded by changes, not by index size. Keeping it unchanged preserves precedence, skip-on-corrupt and status's random `hashLookup` exactly.
- **Trade-off**: a cache close to index size (every file changed) still costs skiplist memory. That case is outside NFR1's load shape.

### KD4 — Release the old main by drop-behind and drop-on-Close. Never `munmap` early.
- **Decision**:
  - `sortedRefsIterator` drops `[dropped, cursor − lag)` as it advances;
  - `Close` drops the rest;
  - the mapping stays mapped until `MetaStore.Close`, as today.
- **Rationale**:
  - `munmap` after the rename is unsafe: `UpdateResult` change-set paths and in-flight write-stage entries alias the mapping. `DONTNEED` leaves both valid (NFR5).
  - This implements a-task-plan milestone 4. hwangLin's deferred `Close` runs when the comparison ends, so only refaulted stragglers stay resident after the rename.
- **Lag**: one window (8 MiB). The write stage trails the cursor by the channel and reorder buffers. A late read takes a minor refault.

### KD5 — Page release is one guarded method, enabled positively.
- **Decision**: `mmapIndexFile` gains `mapped bool`, set only beside the two `unix.Mmap` calls in `pkg/index.go`. `(*mmapIndexFile).dropPages(from, to int)` then:
  - takes `from`/`to` as offsets into `Data`, so callers add `headerSize` to a ref offset;
  - takes `mutex.RLock`;
  - does nothing unless `mapped` is set and `Data` is non-nil;
  - clamps to `[0, len(Data)]`, rounds `from` up and `to` down to a page, and skips if the result is empty;
  - calls `unix.Madvise(MADV_DONTNEED)`;
  - logs errors under debug `load` and otherwise ignores them, since this is a hint.
- **Rationale**:
  - `Cleanup` munmaps under the write lock and sets `Data = nil`, so the read lock stops `madvise` racing an unmap and then zeroing a reused heap range.
  - The positive flag means a Go-allocated `Data`, such as the legacy transcode image or the test mocks that omit `heapBacked`, can never be madvised.
  - This is the one way the feature could corrupt memory, so it lives in one place.
- Page rounding relies on `Data` starting at a page. Mappings are taken at offset 0, so it does.

### KD6 — Entry type: `BESkiplistEntry` with a nil skiplist.
- **Decision**: `sortedRefsIterator` yields `NewBESkiplistEntry(ref, nil)`.
- **Rationale**: the existing `BEIndexFileMmapEntry.RelativePath` scans a fixed 256-byte window. It returns `"."` for longer and empty paths and can read past the last entry. `BESkiplistEntry` is what the baseline yields, so path semantics and the serialiser fast path stay byte-identical, and the serialiser needs no change. Its only use of the skiplist is `GetContext`, which has no production caller; with a nil skiplist it returns an error, as it already does today.

### KD7 — Make the no-in-place-writer invariant true.
- **Decision**: `PopBackup` (`pkg/fix_backup.go:217`) restores by writing a temp sibling and renaming it over the index. Today `copyFile` uses `os.Create`, which truncates in place.
- **Rationale**: drop-behind guarantees refaults. With no repo lock, a concurrent `dcfhfix` restore could truncate the inode under a running update or status and cause SIGBUS or unvalidated bytes. With rename, a running dcfh keeps the old inode. b-requirements already relies on this invariant.

### KD8 — Wiring
- **`ms.mainIterator(ctx)`**:
  - loads `main.idx` through the memo, registers it, and returns the sorted view or the skiplist fall-back;
  - shares the load and not-exist → `createEmptyIndex` step with `LoadMainIndex` through `loadMainIndexShared()`, so that rule has one owner.
- **`ms.mainCacheIterator(ctx)`** is the streaming `LoadMergedMainCacheIndex`. It is `mergeIterator(mainIterator, cache skiplist iterator)`, with the same strictness: a main error or a cache error other than not-exist is returned.
- **`OpenRef`**:
  - `RefTypeMain` → `mainIterator`;
  - `RefTypeCacheMain` → `mainCacheIterator`;
  - `RefTypeFsScan` → `refreshFsScanCache`, then `mainCacheIterator`; the cache has just been renamed, so this is the post-refresh view, as the `OpenRef` doc says;
  - other types → `openRefSkiplist`, unchanged.
  - `openRefSkiplist` loses its fs-scan arm. Its other caller, `PostRunTree`, maps fs-scan to cache+main and keeps the skiplist (`BuildTree`), as does `dupes` via `LoadMergedMainCacheIndex`.
  - So every `diff` with a main or cache+main side streams. Results are identical (FR1).
- **`refreshFsScanCache(ctx, sr) error`**:
  - the pipeline's left side is `mainIterator`, with `cacheSkiplistPre` as hash lookup, as today;
  - the post-rename reload and in-place `Merge` are removed;
  - `updateSpecificPaths` and the test caller only need the error.
- **Update keeps its tolerant composition** (`pkg/update.go`):
  - the base is `mainIterator`. On error, full update uses an empty base and path-scoped update fails, as today;
  - the cache is `loadCacheIndex`. Any error, or an empty cache, means no overlay, as today. Otherwise it is wrapped with `mergeIterator`;
  - so a corrupt `cache.idx` never pushes full update onto the empty base.
- **`performPipelineScan`** takes the left `BinaryEntryIterator` instead of a `*skiplistWrapper`.

## System Design
### Component Overview
- **`pkg/index.go`**:
  - `mapped` flag and `dropPages` (KD5);
  - windowed `verifyHeaderChecksum` and `parseTrackedEntries` with drop-behind (KD1);
  - `Sorted` (KD2).
- **`pkg/iterator_sorted_refs.go`** (new):
  - `sortedRefsIterator`: a read-only `BinaryEntryIterator` over `*Index`. It checks ctx in the same form as the skiplist iterator, drops behind, and drops everything on `Close`;
  - `mergeIterator`.
- **`pkg/index_loading.go`**: `loadMainIndexShared`, `mainIterator`, `mainCacheIterator`.
- **`pkg/openref.go`, `pkg/status.go`, `pkg/update.go`, `pkg/pipeline_update.go`**: KD8 wiring.
- **`pkg/fix_backup.go`**: KD7.

### Data Flow (incremental update)
1. `mainIterator`: the memo loads `main.idx` with a windowed checksum, then a windowed parse, both dropping behind, so about one window is resident. The cache skiplist is overlaid with `mergeIterator`.
2. hwangLin pulls from the merge and from the scan iterator. The sorted view faults ahead and drops behind.
3. Unchanged entries reach the write stage by `binaryEntryRef`, which copies them out of the mapping. A late entry refaults.
4. hwangLin returns and closes its iterators, which drops the rest of the mapping. The write stage finishes and the rename follows.

### Data Flow (status = `Diff(main, fs-scan)`)
1. `OpenRef(main)` returns sorted view A.
2. `OpenRef(fs-scan)`:
   - runs the refresh pipeline over sorted view B against the filesystem, then B closes and `cache.idx` is renamed;
   - then returns `mainCacheIterator`, which is sorted view C overlaid with the new cache.
3. hwangLin drives A against C in lockstep. Each drops behind its own cursor over the one memo mapping.

## Interface Design
- `Index.Sorted bool`; `mmapIndexFile.mapped bool`.
- `newSortedRefsIterator(ctx, idx *Index, context, name string) BinaryEntryIterator`
- `newMergeIterator(base, overlay BinaryEntryIterator, name string) BinaryEntryIterator`
- `(*MetaStore).mainIterator(ctx)`, `(*MetaStore).mainCacheIterator(ctx)`, both returning `(BinaryEntryIterator, error)`.
- `refreshFsScanCache(ctx, sr) error`; `performPipelineScan(..., left BinaryEntryIterator, ...)`.
- `dropWindow = 8 << 20`: the checksum and parse window, and the cursor lag.

## Constraints
- `PROT_READ` mapping: nothing writes into it, so `DONTNEED` never discards private data. Left-side entries are never hashed, because `emitHashed` submits scanned entries only.
- The other loader, `openAndValidateIndex`/`collectEntryRefs` (recovery, processors), is out of scope and unchanged.

## Decomposition Check
- [ ] **Time**: >1 week? No.
- [ ] **People**: >2? No.
- [x] **Complexity**: 3+ concerns? Load residency, iterator, wiring.
- [ ] **Risk**: needs isolation? No. KD5 isolates the unsafe part.
- [ ] **Independence**: KD1/KD5 could ship alone, but the RSS target needs both. One task.

## Validation
- [x] Design review completed: 4 reviewers. Applied:
  - entry type (KD6);
  - fall-back fidelity (KD8);
  - positive `mapped` guard and offset basis (KD5);
  - `PopBackup` (KD7);
  - fs-scan as refresh then cache+main (KD8);
  - `mergeIterator` contract (KD3).
- [ ] Architecture approved by user (review before exec)
- [x] Integration points verified:
  - `OpenRef`/`openRefSkiplist` callers (`diff.go:40`, `repo_local.go:358`);
  - `refreshFsScanCache` callers (`openref.go`, `update.go:140`, `update_stats_test.go:58`);
  - `Cleanup` locking (`index.go:58`);
  - `GetContext` has no production caller;
  - `BEScanEntry.GetBinaryEntryRef` returns false.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
The design held: `BinaryEntryIterator` took the merge iterator, and Hwang-Lin is unchanged. Two additions came from measurement: result paths are cloned when recorded, and `Length()` short-circuits for sorted indices. One came from review: release goes only through `dropPages`.

## Lessons Learned
The rename-only rule became a correctness invariant once drop-behind was in. The design should have listed every writer of `.dcfh/*.idx` up front, rather than leaving that to the f audit.
