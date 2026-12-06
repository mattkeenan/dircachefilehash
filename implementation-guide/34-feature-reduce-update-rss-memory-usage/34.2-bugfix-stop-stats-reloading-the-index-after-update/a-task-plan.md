# Stop Stats() reloading the index after update - Plan
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
- **Baseline Commit**: be0aaecbd4b6d28060dfbaf046c026289decf5c9
- **Template Version**: 2.1

## Goal
Report update's file count and total size without reloading the `main.idx` the update has just written.

## Findings (baseline be0aaecb)
- `repoCore.Apply` (`pkg/repo_local.go:315`) calls `ms.Stats()` after `runUpdateCollecting` returns. `Stats()` (`pkg/metastore.go:144`) calls `LoadMainIndex()`: mmap of the new index, checksum verification over every page, and a full skiplist, only to count non-deleted entries and sum `FileSize`.
- Task 33 measured this as the whole 1.19 GB fresh-update peak (2.2× index size; the pipeline itself runs at about 25 MB) and about 0.6–0.7 GB of the 2.34 GB incremental peak (BACKLOG "Stats() after update reloads the new index").
- Every entry written to the new `main.idx` passes through `runWriteStage` (`pkg/pipeline_update.go:101`), which already knows whether each one is deleted (`OpDeleted`). The counts are available there for free.
- The only consumer is `cmd/dcfh/update.go:110` (`--json` `file_count`/`total_size`, and the `-v` "Indexed N files" line).
- `Apply`'s re-entrant no-op branch (`repo_local.go:295`) and `repoCore.Stats` (`repo_local.go:163`) also call `ms.Stats()`. They are not on the update hot path.

## Success Criteria
- [x] `dcfh update` (full and path-scoped) no longer calls `LoadMainIndex` after the rename. A test fails if it does.
- [x] `--json` `file_count` and `total_size` after update are identical to the baseline's for the same tree: fresh, incremental, with deletions, and path-scoped.
- [x] Peak RSS of a fresh update on the Task 33 synthetic corpus falls from about 2.2× to well under 1× the index size; an incremental update loses the post-plateau spike (re-measured with the Task 33 `rssprobe`).
- [x] Pre-commit gate passes.

## Original Estimate
**Effort**: 0.5 day
**Complexity**: Low
**Dependencies**: 34.1 (merged), so measurements can target an external meta dir

## Major Milestones
1. **Equivalence test**: write-stage totals equal what `Stats()` reports on the written index, across fresh, incremental, deletion and path-scoped runs.
2. **Fix**: the pipeline returns the totals; `Apply` uses them instead of `Stats()`.
3. **Re-measure** the RSS with `rssprobe` and update the BACKLOG entries that depend on this one (mapping-release saving; idle-heap re-measure).

## Risk Assessment
### Medium Priority Risks
- **Totals drift from the index contents** (for example, deleted entries counted, or a path-scoped run counting only the in-scope entries, when the written `main.idx` holds the whole tree).
  - **Mitigation**: the equivalence test compares against `Stats()` on the written file for each run shape.
- **Path-scoped update still reloads main.idx** in `refreshFsScanCache`, so its peak may not drop.
  - **Mitigation**: measure it. If it reloads, record that as a finding for 34.3/34.4; fixing it is out of scope here.

## Dependencies
- None blocking. The result changes the expected saving in 34.3 (release retained mappings).

## Constraints
- No change to `UpdateResult`, the JSON output shape or the index format.
- `MetaStore.Stats()` stays for its other callers.

## Decomposition Check
- [ ] **Time**: No
- [ ] **People**: No
- [ ] **Complexity**: No (one call site, one counter)
- [ ] **Risk**: No
- [ ] **Independence**: No

0 signals. No decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 34.2
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All four criteria met (see g):
- `TestApplyDoesNotReloadMainIndex` fails on the baseline.
- Totals are identical to `Stats()` across six run shapes.
- Fresh peak: 1.19 GB → 25 MB (0.04×). Incremental peak: 2.35 → 1.65 GB (−30 %).
- Gate passes.

Deviation from the constraints: `UpdateResult` gained `Warnings`. This surfaces a main-rename failure that the old code swallowed.

## Lessons Learned
- "No change to the result shape" was set before the error paths had been read. Removing `Stats()` exposed a swallowed failure, and fixing it needed a new field.
- The path-scoped `refreshFsScanCache` reload risk was not measured; it is recorded in BACKLOG.
