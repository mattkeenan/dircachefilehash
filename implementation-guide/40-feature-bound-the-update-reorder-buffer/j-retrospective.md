# Bound the update reorder buffer - Retrospective
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-23

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: as planned, with the interrupted `status` added by the owner and two defects found while designing (D7, D8)
- **Outcome**: the peak memory of `update` no longer depends on where a changed large file sorts: 319 MiB became 74 MiB on the test tree, for about 0.6 s more. An interrupted `status` no longer passes for a complete one

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 40` on 2026-12-23, with j- still open (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.2 | 0.3 | +0.1 |
| b Requirements | 0.3 | 0.1 | -0.2 |
| c Design | 0.5 | 0.1 | -0.4 |
| d Implementation plan | 0.4 | 0.1 | -0.3 |
| e Testing plan | 0.2 | 0.0 | -0.2 |
| f Implementation | 0.6 | 0.5 | -0.1 |
| g Testing | 0.5 | 0.2 | -0.3 |
| h Rollout | 0.1 | 0.0 | -0.1 |
| i Maintenance | 0.1 | 0.0 | -0.1 |
| j Retrospective | 0.3 | 0.0 | -0.3 |
| Unattributed | – | 0.0 | – |
| Total | 3.2 | 1.4 | -1.8 |

- **Variance**: under half of the estimate, mostly in the plan phases. Much of the design was settled in the discussion with the owner before the task began

### Scope Changes
- **Additions**: the interrupted `status` (owner's decision); the streaming reader's page drops (D7); a failed walk that could pass for a complete one (D8)
- **Removals**: none. The limit is fixed; making it a setting is a backlog item
- **Impact**: 334 production edit-lines against 220 expected, about half of them deletions

### Quality Metrics
- **Test Coverage**: every new or changed production line runs in a test. 1226 passed, 0 failed, 18 skipped, none of them new
- **Defect Rate**: none found in g-. The reviews found one test that could miss the defect it was written for, and g- found that nothing tested the page drops
- **Performance**: all targets met. One cost that no target names: six large files far apart take 14.0 s instead of 8.3 s

### Overrides
Declined findings:
- f- `privacy-1`: the owner judged the index size in a- generic
- g- `best-practice-1` to `-3`: three points of test style, not worth another round

### Reviews that did not happen
- **f-, last range: waived by the owner** (`aa2ebc1a`; two test files, no production code). The author recorded round 3 while the improvements reviewer was still running, so that report is missing from the round, and no round was left. The report came later, with one minor finding, which was not applied. The waiver still looks right, but it should not have been needed
- **b- and c- were closed at the round limit**, with seven and one fixes that no round of their own phase reviewed. The window of the next phase's review starts at the last seal, so it took them in

## What Went Well
- The owner's view of the limit held: it belongs to the buffer, and the counter is raised before the signal, at the end of the loop. Both pipelines got it from one place
- Each defect was reproduced before its repair. The reviewers saw that the test of the limit caught its defect only by chance, although I had seen it fail; since then each new guard was run many times against broken code
- Measuring cases beyond the plan's found the one real cost

## What Could Be Improved
- Reviews were counted from memory. Five of six reports had come in when the round was recorded
- c- looked at one long hash, and not at several far apart, so the cost came out only in f-
- The coverage of new lines was first looked at in g-. In f- it would have shown the three gaps before the reviews

## Key Learnings
### Technical Insights
- A limit on a reorder buffer also limits how far apart two items can be worked on at the same time. It bounds parallel work, not only memory
- `testing/synctest` proves that a goroutine is blocked, without sleeps or hooks, and turns a missing cancel into a deadlock report
- A closed channel says that nothing more comes, not that the sender succeeded. The walk's error must be read before the end is reported

### Process Learnings
- A guard's failure once is not proof. Run the broken form many times

## Recommendations
### Process Improvements
- Before a round is recorded, check that every launched reviewer has ended

### Future Work
- Make the limit a setting: backlog `EqO4aN6KK1T3zf5ErsESNQ`
- Entries without a hash after an interrupted `status` over ssh: backlog `Mq7VI6gjUT1peZ0JrsFNww`

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-23
**Sign-off**: Claude Opus 5.6, for the owner's review

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Review reports: `plan-reviews/` and `changeset-reviews/` in this directory
- Per-phase commits: the task's checkpoints branch
