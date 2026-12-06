# Re-measure idle heap after streaming merge - Retrospective
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1
- **Retrospective Date**: 2026-12-06

## Executive Summary
- **Duration**: about 0.5 day of work plus measurement runs (estimate 0.5 day).
- **Scope**: as planned. Milestones 5 and 6 of Task 34 were decided rather than built, so 34.5 and 34.6 are not needed.
- **Outcome**: decisions made on evidence. No product code change. Three BACKLOG items replace the old milestone 5 and 6 items.

## Variance Analysis
### Time and Effort
- Plan phases (a–e) ran as expected. Execution ran longer than planned because the 250 ms smoke runs were all invalid (D4) and fresh-only repeats were added to try to settle the wall-time question (D7).

### Scope Changes
- **Additions**: harness support for `status` runs and cache-write checks; per-tick smaps; adjacency and gap validity checks; 9-run fresh trials (D7).
- **Removals**: valid attribution for fresh and status10 (structural limits, D5).
- **Impact**: none on the decisions. fresh's idle heap is under 11 MiB throughout; status10's spike was turned into a BACKLOG item.

### Quality Metrics
- **Tests**: all cases pass except TC-I3 (PARTIAL) and NFT-2 (2 of 4 within).
- **Defects**: none in the harness or driver.
- **Security review**: no findings in f or g.

## What Went Well
- The decision rule was fixed before measuring, so the milestone 5 outcome was not argued after the fact.
- The commit-pinned binary check and disposable-corpus guards held: no run touched real data (TC-I4).
- One profile set answered both the milestone 5 and milestone 6 questions.

## What Could Be Improved
- The ±5 % wall-time and reproducibility criteria were tighter than the run-to-run spread, which left FR4 inconclusive and NFT-2 with two misses.
- The plan assumed a 250 ms tick would catch a 6–9 s run's peak; it never did.

## Key Learnings
### Technical Insights
- Idle heap at the peak is GC headroom: heap in use plus idle stays at 145–150 MiB, and only the split moves with the GC cycle. Releasing memory at phase boundaries would not reduce peak RSS.
- `GOGC=50` lowers peak RSS by 15–26 % on three shapes at a wall-time cost; `GOMEMLIMIT` near the live heap backfires.
- Kernel per-CPU RSS counter drift exceeds 5 % on processes of about 26 MiB, so sampled VmRSS can exceed Maxrss.
- Measured on go1.27.4; GC behaviour may differ on other toolchains.

### Process Learnings
- Check the baseline's own variance before setting a percentage threshold.

### Risk Mitigation Strategies
- Comparing sampled peaks with `getrusage` Maxrss caught every missed peak, as planned.

## Recommendations
### Process Improvements
- For short runs, start at a 100 ms tick and use n ≥ 5 per shape.

### Tool and Technique Recommendations
- Keep `tools/measure.sh` and `tools/rssprobe-34.4.patch` as the starting point for later memory measurements.

### Future Work
Already in BACKLOG:
- Stream cache.idx through the sorted-refs iterator (Medium).
- Find and remove the status --json end-of-run memory spike (Medium).
- Evaluate a lower default GOGC for update and status (Low).

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-06
**Sign-off**: Matt Keenan, with Claude

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Findings and deviations: `f-implementation-exec.md`; test results: `g-testing-exec.md`.
- Harness: `tools/measure.sh`, `tools/rssprobe-34.4.patch`.
- Checkpoint commits: the task's checkpoints branch.
