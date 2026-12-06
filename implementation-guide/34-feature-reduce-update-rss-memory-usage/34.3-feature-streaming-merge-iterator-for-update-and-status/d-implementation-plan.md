# Streaming merge-iterator for update and status - Implementation Plan
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
Implement c-design KD1–KD8 in dependency order. Each step's tests must pass before the next step starts.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/index.go`:
  - `madviseDrop` (a lock-free helper);
  - the `mmapIndexFile.mapped` flag, set at `:640` only;
  - `dropPages`;
  - drop-behind inside `verifyHeaderChecksum` and `parseTrackedEntries`;
  - sortedness tracking;
  - the `dropWindow` constant.
- `pkg/index_value.go`: `Index.Sorted`.
- `pkg/iterator_sorted_refs.go` (new): `sortedRefsIterator`, `mergeIterator`.
- `pkg/index_loading.go`:
  - `loadMainIndexShared`, extracted from `LoadMainIndex`;
  - `mainIterator`;
  - `overlayCache`;
  - `mainCacheIterator`.
- `pkg/pipeline_update.go`: `performPipelineScan` takes `left BinaryEntryIterator`.
- `pkg/update.go`: both update modes use `mainIterator` and the tolerant cache overlay.
- `pkg/status.go`: `refreshFsScanCache(ctx, sr) error`, with `mainIterator` on the left and the post-rename reload and merge removed.
- `pkg/openref.go`:
  - `OpenRef` routes main, cache+main and fs-scan to iterators;
  - `openRefSkiplist` loses its fs-scan arm.
- `pkg/diff.go:44-45`: the comment now says that pages are released because hwangLin closes both iterators.
- `pkg/fix_backup.go`:
  - `PopBackup` restores by temp and rename;
  - `copyFile` returns the error from `dstFile.Close()`.

### Supporting Changes
- `pkg/update_stats_test.go:58`: new `refreshFsScanCache` signature.
- `pkg/index_memo_test.go:146-166`: re-check the memo assertions. `OpenRef(main)` now goes through `mainIterator`, which still uses the memo.
- New tests: `pkg/index_drop_test.go`, `pkg/iterator_sorted_refs_test.go`, plus additions to the update, status and fix-backup tests. Cases are in e-testing-plan.

## Implementation Steps
### Step 1: Page release (KD5)
- [ ] `madviseDrop(data []byte, from, to int) int`:
  - clamp `from` and `to` to `[0, len(data)]`;
  - round `from` up and `to` down to `os.Getpagesize()`;
  - if the range is non-empty, call `unix.Madvise(data[from:to], MADV_DONTNEED)`;
  - on error, log only under `IsDebugEnabled("load")`;
  - return the rounded `to`, so callers advance their cursor to it and never leave a resident page between windows.
  - It takes no lock. Callers must own `data`.
- [ ] Add `mapped bool` to `mmapIndexFile`, set only beside the `unix.Mmap` at `:640`. The legacy heap image and test mocks leave it unset.
- [ ] `(*mmapIndexFile).dropPages(from, to int) int`:
  - take `mutex.RLock`;
  - if `!mapped` or `Data == nil`, return `from`;
  - otherwise return `madviseDrop(Data, from, to)`. Offsets are into `Data`, so callers add `headerSize` to a ref offset.
- [ ] The doc comment states the two non-obvious invariants:
  - the read lock is held because `Cleanup` munmaps under the write lock;
  - correctness relies on indices being replaced only by rename, never written in place (KD7). A refault must read the bytes that were validated.
- [ ] Unit tests:
  - after `dropPages` on a mapped temp file with every page touched, `unix.Mincore` shows the range non-resident and the bytes read back unchanged;
  - two adjacent windows leave no resident gap;
  - heap-backed, unmapped and nil-`Data` files are no-ops;
  - out-of-range offsets don't panic.

### Step 2: Load-time drop-behind and sortedness (KD1, KD2)
- [ ] `verifyHeaderChecksum(data, header)` keeps its signature.
  - It hashes `entryData` in `dropWindow` chunks, calling `madviseDrop(data, …)` after each one.
  - Both callers (`:358`, `:684`) pass the raw `PROT_READ` mmap before anything else can see it, so no lock is needed. The out-of-scope `:358` path gets the same residency saving; its semantics are unchanged.
  - The hash order and bytes are unchanged.
- [ ] `parseTrackedEntries` returns `(refs, sorted, err)`.
  - Drop-behind: whenever `hdrSize+offset` is `dropWindow` past `lastDrop`, set `lastDrop = indexFile.dropPages(lastDrop, hdrSize+offset)`. Drop the remainder on every return path.
  - `sorted`: `strings.Compare(prev, cur) < 0` on `entry.RelativePath()` for each consecutive pair.
- [ ] Set `Index.Sorted` at both `Index` construction sites in `loadIndexFromFileWithTracking` (`:719` heap, `:729` mmap).
- [ ] Tests:
  - a checksum mismatch placed past the first window still fails the load;
  - a broken chain placed past the first window still fails the load;
  - after load, the mapping is non-resident apart from at most one page (`Mincore`);
  - `Sorted` is false for out-of-order input and for a duplicate path, and true for sorted input and an empty index.

### Step 3: Iterators (KD3, KD4, KD6)
- [ ] `sortedRefsIterator` (embeds `iteratorBase`) over `*Index`:
  - `Next`: check ctx the way `BinaryEntrySkiplistIterator` does, return `NewBESkiplistEntry(ref, nil)` (a one-line comment says why: c-design KD6), and update `currentPath`;
  - drop-behind: when `headerSize+ref.Offset−dropWindow` reaches `dropped+dropWindow`, set `dropped = file.dropPages(dropped, that)`;
  - `Close`: `dropPages(0, len(Data))` then `markClosed`. It is idempotent.
- [ ] `mergeIterator` keeps one look-ahead per side.
  - `Next` emits the smaller path. On equal paths it emits the overlay entry and discards the base entry.
  - An error from either side is returned unchanged and is sticky: later `Next` calls return it again, and `HasNext` reports false.
  - `HasNext` is true while either look-ahead is held or either side `HasNext`.
  - `Close` closes both sides, returns the first error, and is idempotent.
- [ ] Tests:
  - table-driven `mergeIterator` cases, with `skiplistWrapper.Merge(MergeTheirs)` as the oracle (paths, tombstone flag, entry bytes): disjoint, overlay-only, base-only, equal-path override, overlay tombstone over base, both empty;
  - sticky error and ctx cancel;
  - `HasNext` at each boundary;
  - `sortedRefsIterator` gives the same paths as the skiplist iterator for a 255-byte path, a path longer than 256 bytes and an empty path;
  - drop-behind leaves the range behind the cursor non-resident.

### Step 4: Loader entry points (KD8)
- [ ] Extract `loadMainIndexShared()` from `LoadMainIndex`: memo load, then not-exist → `createEmptyIndex`, then `registerIndex("main")`. `LoadMainIndex` becomes `loadMainIndexShared` plus `buildSkiplistFromRefs`.
- [ ] `mainIterator(ctx)`:
  - call `loadMainIndexShared`;
  - if `idx.Sorted`, return `newSortedRefsIterator(ctx, idx, MainContext, "main")`;
  - otherwise return `NewBinaryEntrySkiplistIterator(ctx, buildSkiplistFromRefs(idx.Refs, MainContext), "main")`.
- [ ] `overlayCache(ctx, base, name) (BinaryEntryIterator, error)`:
  - `loadCacheIndex`, which already treats not-exist as empty;
  - on error, return `(base, err)`, so the caller chooses strict or tolerant;
  - if the cache is empty, return `base`;
  - otherwise return `newMergeIterator(base, skiplist iterator, name)`.
- [ ] `mainCacheIterator(ctx, name)` is the strict variant: `mainIterator`, then `overlayCache`. On an overlay error it closes `base` and returns the error.

### Step 5: Wiring (KD8)
- [ ] `performPipelineScan(ctx, sr, paths, left BinaryEntryIterator, collector)`: delete the line that turned the skiplist into an iterator.
- [ ] `updateFullRepository`:
  - `left, err := ms.mainIterator(ctx)`. On error, use `NewBinaryEntrySkiplistIterator(ctx, nil, "empty")`;
  - then `left, _ = ms.overlayCache(ctx, left, "existing")`, which is tolerant as today.
- [ ] `updateSpecificPaths`:
  - if `mainIterator` fails, return the error as today;
  - otherwise apply the same tolerant `overlayCache`;
  - then call `refreshFsScanCache` and check only its error.
- [ ] `refreshFsScanCache(ctx, sr) error`:
  - load `cacheSkiplistPre` first, then `mainIterator`, so a cache error leaves nothing open;
  - remove the post-rename reload and merge (lines 89–100);
  - update the doc comment.
- [ ] `OpenRef`:
  - `RefTypeMain` → `mainIterator` (name `"main"`);
  - `RefTypeCacheMain` → `mainCacheIterator(ctx, "cache+main")`;
  - `RefTypeFsScan` → `refreshFsScanCache`, then `mainCacheIterator(ctx, "fs-scan")`;
  - everything else → `openRefSkiplist`;
  - the error prefixes are unchanged (`"OpenRef main: %w"` and so on).
- [ ] Remove the fs-scan arm from `openRefSkiplist`.
- [ ] Update the comment at `diff.go:44-45`.
- [ ] Fix the callers that no longer compile: `update_stats_test.go:58`, plus anything `go build ./... && go vet ./...` reports.

### Step 6: `PopBackup` by rename (KD7)
- [ ] `copyFile` returns the error from `dstFile.Close()`. Today it is discarded, which could let a short write go unnoticed by every caller.
- [ ] `PopBackup`:
  - `tmp := indexFile + ".restore.tmp"`, the fixed-name temp pattern used by `fix_promote.go:139` and `wire_handler.go:441`;
  - `copyFile(latest.BackupFile, tmp)`;
  - if `indexFile` exists, `Chmod` `tmp` to its mode;
  - `fsRename(tmp, indexFile)`;
  - on any error, remove `tmp` and leave `indexFile` untouched.
- [ ] Tests:
  - after a restore, the content equals the backup, the inode has changed and the mode is preserved;
  - a rename fault injected through the `fsRename` seam removes `tmp` and leaves `indexFile` unchanged;
  - the existing fix-backup tests pass.

### Step 7: Full gate
- [ ] `go build ./...`, `go test ./pkg/... ./cmd/...`, and the pre-commit gate: golangci-lint (including gosec) and `-race` with `checkptr=0`.
- [ ] `findReferences` checks:
  - `LoadMergedMainCacheIndex` and `openRefSkiplist` are called only by `dupes` and `PostRunTree`;
  - nothing writes in place to `main.idx`, `cache.idx` or `cache-*.idx`. The only exception is `createEmptyIndex`, which runs only when the file does not exist.

## Code Changes
See c-design KD1–KD8 and the step bullets above.

## Test Coverage
**See e-testing-plan.md for the complete test plan.**

## Validation Criteria
**See e-testing-plan.md.** In summary: the b-requirements AC1–AC4 pass, and g- records the RSS A/B.

## Scope Completion
The BACKLOG item "path-scoped `refreshFsScanCache` reload" is resolved here: Step 5 makes it stream. The path-scoped `main.idx` scoping bug stays in BACKLOG, unchanged.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Steps 1–7 were executed as planned (see f). One unplanned fix was needed: `TempIndexWriter` used `O_TRUNC` on a mapped index. Two re-execution rounds followed NFT-1, and three followed security review.

## Lessons Learned
For RSS work, the consumer audit needs to include framing calls (`Info`, `Length`) as well as the compare path.
