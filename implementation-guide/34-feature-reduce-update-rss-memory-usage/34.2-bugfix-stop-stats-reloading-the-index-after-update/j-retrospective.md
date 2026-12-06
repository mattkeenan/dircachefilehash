# Stop Stats() reloading the index after update - Retrospective
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
- **Template Version**: 2.1
- **Retrospective Date**: 2026-12-06

## Executive Summary
- **Duration**: under 1 day (12:48–13:30 of checkpoints, plus measurement). The estimate was 0.5 day.
- **Scope**: as planned, plus one addition: surfacing a swallowed main-rename failure as an `UpdateResult` warning.
- **Outcome**:
  - Fresh update peak RSS fell from 1.19 GB to 25 MB (2.2× → 0.04× index size).
  - Incremental peak fell from 2.35 GB to 1.65 GB (−30 %).
  - Reported totals are identical.

## Variance Analysis
### Time and Effort
On estimate. The c/d/e plans were each done twice: the second pass amended them for the rename-warning design.

### Scope Changes
- **Addition: retained-index warning.** Removing `Stats()` exposed two problems:
  - a failed main rename was swallowed as success;
  - a vanished temp returned nil.

  The fix is a typed `indexRetainedError`. `Apply` reports it as a warning and the CLI exits 0. A vanished temp is now a hard error. This broke the "no change to `UpdateResult`" constraint by adding `Warnings`.
- **Removals**: none.

### Quality Metrics
- **Tests:** 11 test cases, all passing. Two were red on the baseline (TC-7, TC-10).
- **Coverage:** changed functions are at 77–100 %, except `Unwrap` (0 %).
- **Defects:** none after the checkpoint.

## What Went Well
- The write stage already saw every entry, so the totals cost nothing extra and needed no second pass.
- Asserting the totals against `Stats()` on the written file, across six run shapes, caught the path-scoped semantics.
- An A/B of two builds on the Task 33 corpus reproduced Task 33's plateau figure exactly (1.65 GB).

## What Could Be Improved
- The error paths of the removed call were traced late, which forced a second planning round.
- The plan assumed what a path-scoped run writes; probing the baseline corrected it.

## Key Learnings
### Technical Insights
- **What the remaining 1.65 GB incremental plateau is.** It is not a streaming cost. The comparison side materialises the whole old index:
  - mapping 0.57 GB, fully resident from checksum verification;
  - skiplist key copies plus nodes ≈ 0.46 GB;
  - idle heap 0.6–0.75 GB.

  Main and cache are already sorted on disk, and the walk is sorted. A cursor merge over the mapped indices needs only a window of residency.
- **`MADV_DONTNEED` on its own (old 34.3 scope) saves only about 0.57 GB.** Skiplist refs keep refaulting the pages, so the skiplist removal is what makes drop-behind pay off.

### Process Learnings
- Before removing a call, trace both its error paths and its callers.

## Recommendations
### Future Work
Recorded in BACKLOG:
- **Re-scope of 34.3/34.4/34.6.** A streaming merge-iterator over the mapped main and cache indices:
  - no skiplist;
  - `MADV_DONTNEED` drop-behind;
  - checksum computed during the pass.

  34.6 drops off the update path.
- **Path-scoped update rewrites `main.idx` with only the in-scope entries.** This is pre-existing and probably a bug.
- **The path-scoped `refreshFsScanCache` still reloads `main.idx`.** It was not measured.
- **Status cache-rename carve-out.** The status pipeline still swallows cache-rename failures.
- **Optional:** a distinct exit code for "succeeded with warnings".

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-06
**Sign-off**: Matt Keenan / Claude

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Checkpoints: 4856c96f..48fdbed4 (preserved on the checkpoints branch)
- RSS A/B: g-testing-exec.md
