# Reduce update RSS memory usage - Retrospective
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Template Version**: 2.1
- **Retrospective Date**: 2026-12-06

## Executive Summary
- **Duration**: from 2026-11-14 to 2026-12-06 on the calendar. Effort was not tracked against the 4–6 day estimate.
- **Scope**: four subtasks instead of the planned six. 34.4 measured milestones 5 and 6 and decided neither should be built as planned.
- **Outcome**: all five success criteria are met. Peak RSS against `main.idx` size, with the Task 33 baseline:

| run | Task 33 | now | target |
|---|---|---|---|
| fresh update | 2.2× | 0.04× | ≤ 0.2× |
| incremental update | 4.2× | 0.30× | ≤ 2.0× |
| status, 10 % changed | — | 0.75× | — |
| status, clean | — | 0.32× | — |

## Variance Analysis
### Scope Changes
- Milestones 3 and 4 were delivered together in 34.3, because drop-behind only pays off once the path streams.
- Milestone 5 (return heap to the OS) was not built. The idle heap at peak is GC headroom (34.4).
- Milestone 6 (zero-copy keys) was re-scoped to "stream cache.idx" and moved to BACKLOG.
- Additions: the measurement harness from 34.4, and a security fix for planted temp symlinks (34.3 pass 2).

### Quality Metrics
- Lint is clean, and the tests and `-race` gate are green on the integrated HEAD.
- The byte identity of `main.idx` and of status `--json` against the baseline was checked in 34.3.
- Security reviews: 34.3 had three findings, fixed and re-reviewed. The whole-task review exceeded the 500-production-line cap (g), so coverage comes from the per-subtask reviews.

## What Went Well
- Measuring between milestones. It showed that milestone 4 already met the targets with a wide margin, which made 5 and 6 cheap to decide against.
- Fixing `--meta-dir` first (34.1). No measurement run touched real data after the Task 33 incident.
- Streaming with a fall-back to the skiplist kept Hwang-Lin unchanged and the results byte-identical.

## What Could Be Improved
- The plan's ±5 % wall-time criterion was tighter than the run-to-run spread (up to about 15 %). Both 34.3 and 34.4 needed extra runs to argue it.
- On Linux, the pre-commit `--all` mode reports gopls errors for darwin. This predates Task 34, but it makes the full-repo gate unusable as written.

## Key Learnings
### Technical Insights
- The largest gain came from not materialising loaded indices at all, rather than from shrinking them: 4.2× fell to 0.30×.
- Once the indices stream, the remaining peak is GC headroom plus the cache overlay. GC tuning is the next lever, with a wall-time cost.

### Process Learnings
- Make the later milestones of a plan conditional on a re-measure (34.5 and 34.6 here), so they can close without being built.
- Base percentage thresholds on the baseline's measured variance.

## Recommendations
### Future Work (in BACKLOG)
- Stream cache.idx through the sorted-refs iterator (Medium).
- Find and remove the status `--json` end-of-run memory spike (Medium).
- Evaluate a lower default GOGC for update and status (Low).
- Fix the flaky `TestWireRepoDiffAndApplyAgainstInProcessRemote`.

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-06
**Sign-off**: Matt Keenan, with Claude

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Subtask records: `34.1-*` to `34.4-*`.
- Checkpoint commits: `feature/34-reduce-update-rss-memory-usage-checkpoints`.
