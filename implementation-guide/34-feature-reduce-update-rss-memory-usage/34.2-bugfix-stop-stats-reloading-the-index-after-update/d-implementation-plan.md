# Stop Stats() reloading the index after update - Implementation Plan
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
- **Template Version**: 2.1

## Goal
Return `RepoStats` from the update write stage up to `repoCore.Apply`, and drop `Apply`'s post-rename `ms.Stats()` call.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/pipeline_update.go`:
  - `runWriteStage` returns `(RepoStats, error)` and counts each written entry from its serialised bytes.
  - `RunUpdatePipeline` becomes unexported `runUpdatePipeline` (its only caller is `performPipelineScan`; the signature changes anyway) and, like `performPipelineScan`, returns `(RepoStats, error)`.
  - New `indexRetainedError{TempPath string; Totals RepoStats; Err error}` with `Error()` ("main.idx not replaced; new index retained at <TempPath>: <Err>") and `Unwrap()`.
  - `finaliseMainIndex` keeps only the `!ok` branch. It becomes `discardMainIndexTemp(tempName string)`: no `ms`, `ok` or `logPrefix` parameters, prefix hard-coded. It is deferred as `defer func() { if !operationSuccessful { discardMainIndexTemp(name) } }()`. The success branch moves into a direct call `promoteMainIndex(ms, tempName, totals) error`, made after `operationSuccessful = true`:
    - stat fails → `fmt.Errorf("new main index %s missing before rename: %w", …)`;
    - rename fails → `&indexRetainedError{…}`;
    - success → `CleanupTimestampedCacheFiles` as today.
    The debug-gated rename `Fprintf` goes.
  - Refresh the comments that name the old symbols: the `RunUpdatePipeline` doc (line 11), the `performPipelineScan` doc (200–202), the cancel comment (227–232), and `pkg/update.go:13`.
- `pkg/pipeline_status.go:74`: `_, err := runWriteStage(...)`.
- `pkg/update.go`: `updateFullRepository`, `updateSpecificPaths` and `runUpdateCollecting` return `(RepoStats, error)`. They return early on any error (as today), so a retained index skips the `cache.idx` removal and `refreshFsScanCache`. `runUpdate` keeps `error`, discards the totals, and maps `*indexRetainedError` (`errors.As`) to nil.
- `pkg/repo_local.go:310–322` (`Apply`): use the returned totals; delete the `ms.Stats()` call at line 315. On `errors.As(err, &re)` for `*indexRetainedError`, return success with `re.Totals`, `Warnings: []string{re.Error()}`, and the collector's change lists (they describe the retained index, as the totals do). Set `lastScanError = nil`, as the normal success path does. The re-entrant branch's call at line 295 stays: it is unreachable while `scanMutex` serialises `Apply`, and removing it is out of scope.
- `pkg/repo.go:145`: `UpdateResult` gains `Warnings []string` (`json:"warnings,omitempty"`). Its comment says it carries local paths and is not for the wire (`Apply` is local-only today).
- `cmd/dcfh/common.go:217`: `UpdateOutput` gains `Warnings []string` (`json:"warnings,omitempty"`).
- `cmd/dcfh/update.go`: move the post-`Apply` output block (lines 109–133) into `renderUpdateResult(stdout, stderr io.Writer, format, repoRoot string, paths []string, result *dcfh.UpdateResult, elapsed time.Duration) (showTree bool)`. It returns false when there are warnings, so the caller skips `launchInteractiveTree`.
  - Human mode prints each warning to stderr as `Warning: <dcfh.SanitiseLabel(w)>` (the CLI's convention for paths and error text, `common.go:49`).
  - JSON mode sets `Warnings`, and `Message` becomes "Updated with warnings".
- `docs/ARCHITECTURE-IMPROVEMENTS.md:71`: `promoteMainIndex` now owns the `main.idx` rename and `discardMainIndexTemp` owns the failure cleanup, replacing the `finaliseMainIndex` reference.
- `pkg/atomic_index_test.go:99`: update the "swallowed by the deferred finalise" comment (the assertion is unchanged).

The write stage's count deliberately duplicates the `Stats()` rule, which stays for `repoCore.Stats`. `TestUpdateTotalsMatchStats` keeps the two from drifting.

### Supporting Changes
- `pkg/update_stats_test.go` (new): equivalence, rename-warning and vanished-temp tests. The no-reload test goes in `pkg/index_memo_test.go`.
- `cmd/dcfh/update_render_test.go` (new): `TestRenderUpdateResult`.

Plan-review notes on the amendment: the security review is clean. Applied:
- the test ordering;
- the trimmed `discardMainIndexTemp` signature;
- constant expected totals;
- a render helper instead of a filesystem CLI fault;
- `SanitiseLabel` on the warning;
- the change lists and `lastScanError` on the retained path;
- the stale doc and comment refreshes.
Kept `Warnings []string` over a single string, for the JSON-list shape agreed with the user.

Retrospective notes (not work in this task): retire the Stats BACKLOG entry, amend the dependent entries (mapping-release saving, idle-heap re-measure) with re-measured numbers, and add a finding for the path-scoped `refreshFsScanCache` reload.

## Implementation Steps
### Step 1: Failing tests
All new tests live in package `dircachefilehash`, so one non-compiling test hides every other failure. Order:
- **1a, baseline APIs only**: write `TestApplyDoesNotReloadMainIndex` and `TestApplyVanishedTempFails`, the latter asserting only `err != nil`. Run them on the baseline and record the failures in f: the memo holds the new stat, and the error is nil.
- **1b, new APIs**: add `TestUpdateTotalsMatchStats`, `TestApplyRenameFaultWarns`, and the vanished-temp `errors.As` check. Their red state is "does not compile", also recorded.

- [ ] `TestUpdateTotalsMatchStats`, table-driven, each case in its own `t.TempDir()` with a fresh `NewMetaStore(dir, dir)`:
  1. `empty`: no files, full update.
  2. `fresh`: three files of distinct sizes, full update.
  3. `incremental`: after a full update, modify one file (size change) and add one, full update.
  4. `deletion`: after a full update, remove one file, full update.
  5. `cache-tombstone`: after a full update, remove one file, run `refreshFsScanCache` (writes a deleted entry to `cache.idx`), then full update.
  6. `path-scoped`: after a full update, modify one file in a subdir, update with that path.
  Each case calls `runUpdateCollecting` for the final run. Then it asserts the returned `RepoStats` equals `ms.Stats()` and also equals the expected count and size computed from the fixture, so a bug that affected both would still be caught. For `path-scoped`, first confirm at exec on the baseline which entries a path-scoped run keeps in `main.idx`, and derive the expected values from that, so a pre-existing behaviour isn't mistaken for a regression.
- [ ] `TestApplyDoesNotReloadMainIndex`, in `index_memo_test.go` next to `TestStatusUsesSingleMainMapping`, reading the memo under `ms.loadedMu` as those tests do: populate with `setupMemoTestRepo`, open a fresh `ms`, then modify a file so the full update writes a new `main.idx`. `newLocalRepo(ms).Apply(ctx, ApplyRequest{})`. Then assert:
  - `len(ms.orphanIndices)` is unchanged.
  - No `ms.loadedIndices` entry has a `Stat` equal to `statForMemo(os.Stat(ms.IndexFile))`.
- [ ] `TestApplyRenameFaultWarns` (`pkg/update_stats_test.go`), subtests `full` and `path-scoped`:
  - seed with `seedCacheRepo` (`atomic_index_test.go`), so `cache.idx` exists, then modify a file;
  - snapshot the `main.idx` and `cache.idx` bytes;
  - apply `withRenameFault(t, errInjected)` and call `newLocalRepo(ms).Apply`;
  - assert:
    - nil error and exactly one warning, which contains the temp path and does not contain "pipeline scan failed" or "update interrupted";
    - both index files are byte-identical;
    - `result.FileCount`/`TotalSize` equal the constants for the fixed `seedCacheRepo` fixture plus the modified file (the counting rule itself is covered by `TestUpdateTotalsMatchStats`).
- [ ] `TestApplyVanishedTempFails`: seed with `seedCacheRepo`, modify a file, and run a full `Apply` with `swapFn(t, &fsSync, func(f *os.File) error { _ = os.Remove(f.Name()); return f.Sync() })`. Assert:
  - `Apply` returns a non-nil error;
  - after 1b, the error is not an `*indexRetainedError`;
  - `main.idx` and `cache.idx` are byte-identical.
- [ ] `TestRenderUpdateResult` (`cmd/dcfh`), table-driven over human and JSON output, with and without warnings, using an in-memory `UpdateResult`. Assert:
  - the `Warning:` line on stderr (sanitised);
  - the JSON `warnings` field and the `Message` text;
  - `showTree` is false when there are warnings;
  - output without warnings is unchanged.
  A filesystem-level rename fault through the built binary is not attempted: `fsRename` isn't reachable from `cmd`, and a read-only or directory `main.idx` fails before the rename.

### Step 2: Fix
- [ ] `runWriteStage`: declare `var totals RepoStats`. After `markSerialisedDeleted`, view `data` as `*binaryEntry` (the `markSerialisedDeleted` cast, `pipeline.go:35–41`). If `data` is shorter than the end of `EntryFlags` (which also covers `FileSize`), return an error rather than skip it. If `!IsDeleted()`, increment `FileCount` and add `FileSize`. Return `RepoStats{}` alongside every error, including a `writer.Close()` error on the clean path; return `totals` only when `Close` returns nil.
- [ ] `runUpdatePipeline`: the write goroutine assigns `totals` to a local, read after `wg.Wait()`; return it only when `len(errs) == 0`.
- [ ] `performPipelineScan`: return `RepoStats{}` on the pipeline error and on the `ctx.Err()` branch. Then set `operationSuccessful = true` and return `totals, promoteMainIndex(...)`. On a promote error, return zero totals; the retained case carries them in the error.
- [ ] `update.go` chain: pass through; zero on error. `runUpdate` maps the retained error to nil.
- [ ] `Apply`: `totals, err := runUpdateCollecting(...)`; build `UpdateResult` from it, or from the retained error with a warning.
- [ ] `UpdateResult.Warnings`, `UpdateOutput.Warnings` and the CLI output/tree changes.
- [ ] Status pipeline call site discards the totals.
- [ ] Re-run Step 1 tests: pass.

### Step 3: Regression and gates
- [ ] `go test ./pkg/... ./cmd/...`
- [ ] Pre-commit gate (golangci-lint incl. gosec, `-race` with `-d=checkptr=0`).

### Step 4: Measure
- [ ] Rebuild the Task 33 `rssprobe` (`implementation-guide/33-discovery-update-rss-memory-usage/tools/`) against this branch. Run it on the Task 33 synthetic corpus, fresh and 10 % incremental, against an external meta dir. Record peak RSS against the Task 33 baselines (fresh 1.19 GB, incremental 2.34 GB) in g-testing-exec.

### Step 5: Documentation
- [ ] `dcfh update help`: one line saying a failed final rename prints a warning and keeps the new index as a `main-<ts>.idx` temp file for recovery (remove it by hand once recovered), and the exit code stays 0.
- [ ] `docs/ARCHITECTURE-IMPROVEMENTS.md:71` as listed above.
- [ ] Update the `MetaStore.Stats` doc comment only if it names update as a caller (it does not at baseline).

## Code Changes
### Before (`pkg/repo_local.go:310–322`)
```go
if err := runUpdateCollecting(ctx, r.ms, r.scanRun(), flags, collector, req.Paths...); err != nil {
	r.lastScanError = err
	return nil, err
}
r.lastScanError = nil
count, size, err := r.ms.Stats()
if err != nil {
	return nil, err
}
res := &UpdateResult{FileCount: count, TotalSize: size, PathsUpdated: req.Paths}
```

### After
```go
totals, err := runUpdateCollecting(ctx, r.ms, r.scanRun(), flags, collector, req.Paths...)
if err != nil {
	r.lastScanError = err
	return nil, err
}
r.lastScanError = nil
res := &UpdateResult{FileCount: totals.FileCount, TotalSize: totals.TotalSize, PathsUpdated: req.Paths}
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

**If you must defer work**:
1. Get user approval with clear rationale
2. Update success criteria to reflect descoped work
3. Create follow-up task immediately
4. Document deferral in Actual Results section

## Decomposition Check
0 signals (one value threaded through one call chain, plus one test file). No decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 34.2
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Followed the plan, with three deviations:
- `addSerialised` and `serialiseForWrite` were extracted for gocognit.
- `serialiser` is passed as the interface, not a pointer to it.
- The path-scoped expectation was corrected after probing the baseline.

## Lessons Learned
Run the cognitive-complexity linter on the touched functions while planning. `runWriteStage` was already close to the limit.
