# Stop Stats() reloading the index after update - Testing Plan
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
- **Template Version**: 2.1

## Goal
Prove that update's reported totals equal what `Stats()` would have reported, that `Apply` no longer maps the new `main.idx`, and that the fresh-update peak RSS drops.

## Test Strategy
### Test Levels
- **Package (internal)**:
  - `pkg/update_stats_test.go` (new): `TestUpdateTotalsMatchStats`, `TestApplyRenameFaultWarns`, `TestApplyVanishedTempFails`.
  - `pkg/index_memo_test.go`: `TestApplyDoesNotReloadMainIndex`.
  Internal access is needed for the memo, the unexported chain and the fault seams.
- **CLI unit**: `TestRenderUpdateResult` (`cmd/dcfh/update_render_test.go`, new). The rename fault can't be injected into the built binary, so the output branch is tested through the extracted helper.
- **Regression**: the full `go test ./pkg/... ./cmd/...` suite, including `TestAtomic_*` (unchanged rename carve-out) and the cancellation test at `scan_edge_cases_test.go:180`, plus the pre-commit gate.
- **Measurement**: Task 33 `rssprobe` (`go run implementation-guide/33-discovery-update-rss-memory-usage/tools/rssprobe.go gen|mutate|run|summarise`) on its synthetic corpus.

### Coverage Targets
- **Red states on the baseline**, recorded in f. TC-7 and TC-10 use baseline APIs only, so they are written first and must fail there:
  - TC-7: the memo holds the new stat;
  - TC-10: `Apply` returns a nil error.
  TC-1 to TC-6, TC-8 and TC-9 need the new APIs; their red state is "does not compile".
- Every line added to `runWriteStage` is hit by TC-1 to TC-6, except the short-slice error path, which `Serialise` cannot produce (noted, not tested).
- Each branch of `promoteMainIndex` is covered: success (TC-1 to TC-7), a failed rename (TC-9), a failed stat (TC-10).

## Test Cases
Each TC-1 to TC-6 case uses its own `t.TempDir()` and a fresh `NewMetaStore(dir, dir)`. The final run uses `runUpdateCollecting`. **Then** for every case: returned `RepoStats` == `ms.Stats()`, and == the count/size computed from the fixture.

### Functional Test Cases
- **TC-1 empty**: **Given** an empty dir. **When** full update. **Then** `{0, 0}`.
- **TC-2 fresh**: **Given** three files of distinct sizes. **When** full update. **Then** `{3, sum}`.
- **TC-3 incremental**: **Given** an updated repo. **When** one file grows and one is added, then full update. **Then** totals reflect both.
- **TC-4 deletion**: **Given** an updated repo. **When** one file is removed, then full update. **Then** it is not counted.
- **TC-5 cache tombstone**: **Given** an updated repo with a file removed and `refreshFsScanCache` run (deleted entry in `cache.idx`). **When** full update. **Then** the tombstone is not counted.
- **TC-6 path-scoped**: **Given** an updated repo with a subdir. **When** a file in the subdir changes and update runs with that path. **Then** totals equal `Stats()`; the expected fixture values follow whatever the baseline keeps in `main.idx` for a path-scoped run (confirmed at f before the fix).
- **TC-7 no reload**: **Given** `setupMemoTestRepo` and a fresh `ms`, with a file modified. **When** `newLocalRepo(ms).Apply(ctx, ApplyRequest{})`. **Then**, reading under `ms.loadedMu`: `len(ms.orphanIndices)` is unchanged, and no `loadedIndices` entry's `Stat` equals `statForMemo` of the new `main.idx`.
- **TC-8 render helper** (`TestRenderUpdateResult`, `cmd/dcfh`): **Given** an in-memory `UpdateResult`, with and without `Warnings`. **When** `renderUpdateResult` runs in human and in JSON mode. **Then**:
  - with no warnings: output is byte-identical to the pre-refactor text, and `showTree` is true;
  - with a warning: stderr has `Warning: <sanitised text>`; the JSON has `warnings` and `"message": "Updated with warnings"`; `showTree` is false.
- **TC-9 rename warning** (`TestApplyRenameFaultWarns`, subtests `full` and `path-scoped`):
  - **Given** `seedCacheRepo` (so `cache.idx` exists), a modified file, and `withRenameFault`.
  - **When** `Apply` runs.
  - **Then**:
    - nil error;
    - exactly one warning, which names the retained `main-<ts>.idx` and has no "pipeline scan failed" or "update interrupted" prefix;
    - `main.idx` and `cache.idx` are byte-identical;
    - the totals equal the fixture constants.
- **TC-10 vanished temp** (`TestApplyVanishedTempFails`):
  - **Given** `seedCacheRepo`, a modified file, and an `fsSync` seam that removes the temp before syncing.
  - **When** a full `Apply` runs.
  - **Then** it returns a non-nil error that is not an `*indexRetainedError`, and `main.idx` and `cache.idx` are byte-identical.
- **TC-11 Task 23 contract**: `TestAtomic_MainRenameFault_PreservesIndex` passes with its assertions unchanged (`runUpdate` still returns nil on a rename fault).

### Non-Functional Test Cases
- **Performance (NFR)**: `rssprobe` on the Task 33 synthetic corpus (2.25M entries), external meta dir:
  - fresh update: peak RSS well under 1× `main.idx` size (Task 33: 1.19 GB, 2.2×);
  - 10 % incremental: no spike above the pre-rename plateau (Task 33: 2.34 GB peak vs about 1.7 GB plateau).
  Record both against Task 33's numbers in g. If the corpus is not available, regenerate with `rssprobe gen` using Task 33's seed.
- **Concurrency**: the pre-commit `-race` run covers the totals hand-off from the write goroutine.
- **Security**: all fixtures under `t.TempDir()`; no new inputs.

## Test Environment
### Setup Requirements
- Go toolchain. For the RSS run: free disk for the synthetic corpus (Task 33 sizes) and an external meta dir outside the repo (34.1 made `--meta-dir` work for `update`).

### Automation
- TC-1 to TC-8 run in `go test ./pkg/... ./cmd/...` and the pre-commit gate (`-race`, `-d=checkptr=0`). The RSS measurement is manual.

## Validation Criteria
- [ ] TC-7 and TC-10 fail before the fix (recorded) and pass after
- [ ] TC-1 to TC-6, TC-8, TC-9 and TC-11 pass
- [ ] `go test ./pkg/... ./cmd/...` passes, incl. `TestAtomic_*` unchanged
- [ ] Pre-commit gate passes
- [ ] RSS numbers recorded against Task 33

## Decomposition Check
0 signals. No decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 34.2
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-11 pass (see g). The RSS check used a two-build A/B instead of `rssprobe run`.

## Lessons Learned
`rssprobe run` is pinned to the installed binary. Plan an A/B of two builds from the start.
