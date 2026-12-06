# Streaming merge-iterator for update and status - Implementation Execution
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status when complete

## Implementation Steps (from d-implementation-plan.md)
Steps 1–7 executed in order. The tests from e-testing-plan TC-1 to TC-16 were written alongside, in:
- `pkg/index_residency_test.go`: TC-2, plus the fixture and pagemap helpers;
- `pkg/index_drop_test.go`: TC-1, TC-3, TC-4;
- `pkg/iterator_sorted_refs_test.go`: TC-5 to TC-8;
- `pkg/streaming_ab_test.go`: TC-9 to TC-14;
- `pkg/fix_backup_restore_test.go`: TC-15 and TC-16.

## Actual Results

### Step 1: Page release (KD5)
- **Actual**: `madviseDrop`, `mmapIndexFile.mapped` (set only by `loadIndexFromFileWithTracking`), `dropPages` and `dropWindow = 8 MiB` were added in `pkg/index.go`. The doc comment records the read-lock and rename-only invariants.
- **Deviations**: none.

### Step 2: Load-time drop-behind and sortedness (KD1, KD2)
- **Actual**:
  - `verifyHeaderChecksum` hashes in 8 MiB windows and drops each one behind it. Hash order and bytes are unchanged.
  - `parseTrackedEntries` returns `(refs, sorted, err)` and drops behind as it walks.
  - `Index.Sorted` is set at both construction sites.
- **Deviation (found by TC-2)**: the final drop covers the whole mapping, `[0, len)`, rather than `[lastDrop, len)`. Fault-around (the kernel maps up to 16 cached neighbours on each fault) re-mapped pages that had already been dropped in two places:
  - the loop re-reads `header.EntryCount` on page 0;
  - each entry at a window boundary re-maps up to 15 pages behind it.

  Before the fix, 45 pages were still resident after load; after it, ≤ 1.

### Step 3: Iterators (KD3, KD4, KD6)
- **Actual**: `pkg/iterator_sorted_refs.go` holds:
  - `sortedRefsIterator`: yields `NewBESkiplistEntry(ref, nil)`, drops behind with an 8 MiB lag, drops the whole mapping on `Close`, and `Close` is idempotent;
  - `mergeIterator`: one look-ahead per side, overlay wins on equal paths, sticky errors, a `HasNext` that counts held look-aheads, and a `Close` that closes both sides once and returns the first error.
- **Deviations**: none.

### Step 4: Loader entry points (KD8)
- **Actual**: `loadMainIndexShared`, `mainIterator`, `overlayCache` and `mainCacheIterator` were added in `pkg/index_loading.go`. `LoadMainIndex` now calls `loadMainIndexShared`.
- **Deviations**:
  - `mainIterator` takes a `name` argument. Without it, an empty cache would return the bare main iterator named `"main"`, and the fs-scan iterator must be named `"fs-scan"` (TC-10).
  - `mainCacheIterator` wraps a cache error as `failed to load cache index: %w`. This keeps the baseline `diff cache+main` error text (NFR2).

### Step 5: Wiring (KD8)
- **Actual**:
  - `performPipelineScan` takes `left BinaryEntryIterator`.
  - Both update modes use `mainIterator` plus a tolerant `overlayCache`. Full update falls back to an empty base, as before.
  - `refreshFsScanCache(ctx, sr) error` loads the cache first, then `mainIterator`. The post-rename reload and merge are gone.
  - `OpenRef` routes `main`, `cache+main` and `fs-scan` to iterators; the fs-scan arm is removed from `openRefSkiplist`.
  - `diff.go`: the comment is updated. Diff now also closes an already-opened side when the second `OpenRef` fails.
  - The call in `update_stats_test.go` is fixed.
- **Deviation**: `openRefSkiplist` drops its `ctx` and `sr` parameters, since its fs-scan arm was their only user (unparam lint). `PostRunTree` is updated to match.

### Step 6: `PopBackup` by rename (KD7)
- **Actual**:
  - `copyFile` returns the error from `dstFile.Close()`.
  - `PopBackup` goes through `restoreByRename`: copy to `<index>.restore.tmp`, `chmod` it to the index's mode, `fsRename` it over the index, and remove the temp on any error.

### Step 7: Full gate
- **Actual**:
  - `go build`, `go vet` and `golangci-lint run ./...` report 0 issues.
  - `go test -race -short ./...` (the pre-commit gate) passes.
  - The new tests pass 5 times in a row under `-race`.
  - Reference checks:
    - `LoadMergedMainCacheIndex` is called only by `dupes`.
    - `openRefSkiplist` is called only by `OpenRef`'s remaining arms and `PostRunTree`.
    - `LoadMainIndex` also has the out-of-scope `metastore.go` callers, which are unchanged.
  - In-place writer audit:
    - `createEmptyIndex` writes only when the file doesn't exist.
    - `fix_header`, `wire_handler` and `fix_promote` write fixed temps and then rename.
    - `snapshot.copyFileWithHash` and `recovery.copyFileWithMetadata` write copies into fresh snapshot or recovery directories, never a live loaded index.
- **Deviation**: one in-place writer was found and fixed (see below).

### Unplanned fix: `TempIndexWriter` truncated a mapped index
- **Found by**: the TC-10 scenario "timestamped cache, same second".
- **Cause**: `GenerateTimestampedFileName` has one-second resolution. If a status run starts in the same second that a leftover `cache-<ts>.idx` was written (for example by an interrupted run moments earlier), the run's own temp gets the same name. `NewTempIndexWriter` then opens it with `O_TRUNC` while that file is loaded and mapped as the hash lookup.
- **Effect**: the mapped index was rewritten in place. With drop-behind, a refault past the new end of file gave SIGBUS. The baseline was exposed to the same problem: it could read the new bytes, or SIGBUS past EOF.
- **Fix**: `NewTempIndexWriter` unlinks `tempPath` before creating it. The mapping keeps the old inode, and the content outcome is the same as before.
- **Regression check**: with the unlink disabled, the scenario reproduces the SIGBUS; with it, the scenario passes.

### Re-execution: two status fixes found by g (NFT-1)
The first NFT-1 run met the incremental-update target (178 MiB), but status was 1.19 GB clean and 1.48 GB with 10 % changed. The baseline was 2.6–3.0 GB. Two retained costs were outside the plan:

1. **`MetaStore.Length()` built a full skiplist.**
   - `dcfh status` framing calls `repo.Info` → `Length()` → `LoadMainIndex()`. That copied 2.25M keys and touched the whole mapping just to count entries.
   - Fix: `Length()` returns `len(Refs)` for a sorted index, which has no duplicates, so the count is the same. Unsorted indices keep the skiplist count.
   - `TestLengthMatchesSkiplist` checks parity for every scenario, including the out-of-order and duplicate-path `main.idx`.
   - Clean status: 1.19 GB → 177 MiB.

2. **Diff results were cloned off the mapping only at the end (`detachResult`).**
   - The sink held zero-copy paths, so cloning after the iterators had dropped the mapping refaulted every page that held a changed path. With 10 % of changes spread uniformly, that is almost every page.
   - Fix: `diffComparisonSink` clones each path as it is recorded, while its page is still resident. `detachResult` is removed, because it would now clone every path a second time.
   - The existing `TestDiffResultNotAliasingMappings` and `TestDiffResultOutlivesClose` still pass.
   - Status with 10 % changed: 888 MiB → 430 MiB.

### Re-execution: security review findings (user decision: fix all three)
1. **`verifyHeaderChecksum`** takes `drop func(from, to int) int`. `loadIndexFromFileWithTracking` passes `indexFile.dropPages`, so the `mapped` guard and read lock apply; `openAndValidateIndex` (dcfhfind/validation, outside the RSS target) passes `nil` and no longer drops. `madviseDrop` is now called only from `dropPages` (KD5).
2. **`NewTempIndexWriter`** opens with `O_CREATE|O_WRONLY|O_EXCL` after the unlink, so a concurrent same-name writer fails instead of truncating in place.
3. **`restoreByRename`** removes a stale `.restore.tmp`, then `writeRestoreTemp` creates it with `O_EXCL` at 0600 and sets the mode through the handle (`f.Chmod`). New test `TestPopBackupIgnoresPlantedTempSymlink`: a planted symlink's target is neither written nor chmodded.
4. **Side note:** the final drops in `parseTrackedEntries` and `sortedRefsIterator.Close` pass `math.MaxInt`; `dropPages` clamps under the lock.

Gate: build, vet, `golangci-lint` (0 issues), `go test ./pkg/... ./cmd/...`, and the `-race` gate pass.

**Pre-existing flake, not fixed:** `TestWireRepoDiffAndApplyAgainstInProcessRemote` fails about 3.5 % of runs with `wire client closed` (7/200 on the baseline 51cfeb35 and 7/200 at 9c1c0831). It is unrelated to 34.3; candidate backlog item.

### Red states (e-testing-plan)
Both were run on a worktree at 51cfeb35, the code before 34.3:
- **TC-2**: `7262 pages resident after load, want <= 1` (red). On the branch it passes.
- **TC-15**: `index rewritten in place (same inode)` (red). On the branch it passes.

### Test deviations
- **Residency measurement**: residency is measured from `/proc/self/pagemap` (bit 63, page present), not with `unix.Mincore`. On a file mapping, `mincore` reports page-cache residency, which `MADV_DONTNEED` doesn't change, so it can't observe the drop.
- **TC-9 reference run**: the reference is the pre-34.3 composition (skiplist `LoadMainIndex` + `Merge(MergeTheirs)` → `performPipelineScan`) run on the same repository, with the meta directory restored between runs. Copying the fixture would change inodes and ctimes. The path-scoped refresh pass is A/B-compared through TC-10's `referenceRefresh` rather than inside TC-9.
- **TC-11/TC-12 corruption position**: the corruptions sit at the end of a small real repository's index, not past 8 MiB. Corruption past the first window is covered at the loader level by TC-3.
- **TC-14**: update is cancelled part-way, on the 60th `ctx.Done()` check. Status is cancelled at the first check and compared with the reference refresh under the same cancellation. Status can still promote after a late cancel, as on the baseline, so a part-way cancel isn't deterministic there.

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [ ] All success criteria from a-task-plan.md met — the RSS, wall-time and fault targets are measured in g (NFT-1)
- [x] All requirements from b-requirements-plan.md addressed
- [x] All design guidance in c-design-plan.md followed
- [x] No planned work deferred without user approval
- [x] No work deferred

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Security Review

**State**: error

error: cap exceeded: 510 production lines > 500

### Manual re-run (at the user's request, over the cap)

**State**: findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-implementation-exec.out`. Three low-severity pattern risks:
1. `verifyHeaderChecksum` calls `madviseDrop` without the `mapped` guard. Safe for both current callers, which pass a raw `PROT_READ` mapping, but it would zero a heap buffer if one were ever passed in. This conflicts with KD5's "one guarded place".
2. `NewTempIndexWriter` does remove-then-open without `O_EXCL`. A concurrent same-second dcfh process could recreate the file between the two calls, and it would then be truncated in place.
3. `restoreByRename` creates a fixed `.restore.tmp` with `os.Create`, which follows symlinks, and then calls a path-based `Chmod`.

There is also an informational note: integrity after validation now rests entirely on the rename-only invariant.

Status: the user chose to fix all three; fixed in the re-execution above.

### Re-run after the fixes

**State**: error

error: cap exceeded: 601 production lines > 500

### Manual re-run (over the cap)

**State**: no findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-implementation-exec.out`. The reviewer confirmed all three earlier findings fixed in the live tree and found no new issues. Two informational notes, no action needed: post-validation integrity rests on the rename-only invariant (`createEmptyIndex` is the only remaining in-place writer and only creates a missing file), and any future sink that keeps paths past `Close` must clone them.

## Pass 3: comment fixes from the g Pass 2 review

Comment-only changes. Build and golangci-lint are clean.
- `pkg/temp_index_writer.go`: `O_EXCL` only refuses a file or symlink planted between the remove and the open. It is not mutual exclusion between processes.
- `pkg/fix_backup.go` (`writeRestoreTemp`): same correction. The caller removes `tmp` first, and `O_EXCL` covers only the window between the remove and the open.
- `pkg/comparison_sink.go` (`scanWriteSink`): the comment no longer says Diff detaches its result. DiffRefs paths are now cloned as they are recorded.

### Security Review (Pass 3, `--max-lines=1000` at the user's request)

**State**: findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-implementation-exec.out`.

There is one low-severity (e) pattern risk, and the rest of the changeset is clean:
- `madviseDrop` zero-fills heap or anonymous memory if it is called outside `dropPages`;
- its comment only says "the caller must own data";
- fix: document that `data` must be a read-only file mapping and point callers to `dropPages`, or optionally narrow `verifyHeaderChecksum`'s `drop` parameter.

Surfaced to the user. The user chose to document the precondition and to narrow the parameter.

## Pass 4: narrow the drop parameter (user decision)
- `madviseDrop`'s comment now says `data` must be a read-only file mapping, because `MADV_DONTNEED` zero-fills the next read on heap, anonymous or written private memory. It directs callers to `dropPages`.
- `verifyHeaderChecksum(data, header, release *mmapIndexFile)` calls `release.dropPages` itself, so a caller can no longer bypass the `mapped` guard. The loader passes `indexFile`, and `openAndValidateIndex` passes `nil`.
- Build, vet and golangci-lint are clean, and `go test ./pkg/` passes.

### Security Review (Pass 4, `--max-lines=1000`)

**State**: no findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-implementation-exec.out`. There is nothing actionable. The pattern notes say three things:
- `madviseDrop` must be reached only through `dropPages`;
- indices must be replaced only by rename, and `createEmptyIndex` is the one remaining truncating writer (pre-existing, and only used when `main.idx` is missing);
- every new string field in the diff sink must be cloned when it is recorded.

## Pass 5: confine backups to their stack (user decision on g Pass 3 F1)
- `ListBackups` now skips any metadata whose `BackupFile` is not directly in `BackupDir(indexFile)`. The check is the new `inBackupDir`, which compares `filepath.Abs` results.
  - `PopBackup`, `DiscardBackup` and `ClearBackups` all go through `ListBackups`, so restore and delete are both confined.
  - Deviation: the check is in `ListBackups` instead of only `PopBackup`, so it also protects `removeBackupFiles` on the discard and clear paths. It matches the existing "skip invalid metadata" handling.
- The two `writeRestoreTemp` G304 rationales now cite the real guards:
  - for the backup source, the `ListBackups` / `inBackupDir` check;
  - for `tmp`, the caller's index path (confined by `RunFix`, or the `dcfhfix` CLI subject) plus a fixed suffix, opened with `O_EXCL`.
- `TestPopBackupRefusesBackupOutsideStack` covers both restore and discard: the index and an out-of-stack victim are left untouched. It fails on the code before this pass ("pop succeeded from a backup outside the stack") and passes after it. Vet and golangci-lint are clean.

### Security Review (Pass 5, `--max-lines=1000`)

**State**: no findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-implementation-exec.out`. F1 is confirmed fixed. Three pattern notes need no action:
- `madviseDrop` must be reached only through `dropPages`;
- index writers must replace by rename;
- `inBackupDir` does not resolve symlinks, which is fine because `.dcfh/fixes` is owned by the user.

## Lessons Learned
- `mincore` can't observe `MADV_DONTNEED` on file mappings; use pagemap.
- Fault-around re-maps up to 16 cached pages per fault, so drop-behind needs a final whole-range drop.
- The rename-only invariant must hold for name collisions too, not only for the deliberate replacement paths.
