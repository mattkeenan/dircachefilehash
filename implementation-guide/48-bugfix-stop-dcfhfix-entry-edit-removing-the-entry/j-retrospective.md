# Stop dcfhfix entry edit removing the entry - Retrospective
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-25

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: `entry edit` as planned, and the same treatment for a command without a match, `entry remove` included
- **Outcome**: all success criteria met. `entry edit` refuses what it cannot do before it writes anything

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 48` on 2026-12-25 (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.0 | -0.1 |
| b Requirements | 0.1 | 0.1 | 0.0 |
| c Design | 0.1 | 0.1 | 0.0 |
| d Implementation plan | 0.1 | 0.1 | 0.0 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.3 | 0.1 | -0.2 |
| g Testing | 0.1 | 0.0 | -0.1 |
| h Rollout | n/a | n/a | n/a |
| i Maintenance | n/a | n/a | n/a |
| j Retrospective | 0.1 | 0.0 (open) | – |
| Unattributed | – | 0.0 | – |
| Total | 1.0 | 0.4 (j- open) | -0.6 |

- **Variance**: tests and code were drafted while the reviewers read the plans. The figures are rounded, so they do not add up exactly

### Scope Changes
- **Additions**: a command without a match writes nothing, neither index nor backup
- **Removals**: none
- **Impact**: 396 production edit-lines, 330 expected

### Quality Metrics
- **Test Coverage**: 100 % of the statements of the changed functions but `RunFix` (91.3 %)
- **Defect Rate**: 10 findings in the first review of f-, 9 fixed and 1 declined; none in the second
- **Performance**: n/a

### Overrides
None. No waiver. b- closed at the round limit with one finding, which went to the backlog (`_QjvUQgA78X4_NqRe-I6Wg`); no fix is unreviewed. g- had no round, as it changed no code.

## What Went Well
- The tests were seen to fail on the old code, and the system script on the old tools
- One `switch` is now the only list of what `entry edit` can do; 5 helpers and 1 stub went

## What Could Be Improved
- The first help test could not fail for most of the fields; a reviewer found it, not the author
- The test of a failed write was wrong at first: the writer removes an empty folder that is in its way

## Key Learnings
### Technical Insights
- A backup taken before the check of a command hides the last good one from `fixes pop`

### Process Learnings
- A guard needs a run in which it fails, the test of a text included

### Risk Mitigation Strategies
- The present test files stayed unchanged, so they show that the other commands behave as before

## Recommendations
### Process Improvements
- None

### Tool and Technique Recommendations
- Run a system script on the tools of `main` too

### Future Work
Backlog entries:
- `tw79jSmDuZd7503NCT1riw` (High): entry commands drop unreadable entries of a damaged index; now only if a path matches, or for `append`
- `fz3C0v_tLZSO2hBxr0FRoA` (Medium): a time out of range is stored as another time
- `_QjvUQgA78X4_NqRe-I6Wg` (Low): `entry show` does not print the inode
- `A5SVt3aTwvA3UJTMVdgtkQ` (Low): `entry append` makes its backup before it checks the JSON

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-25
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Plans, reviews and results: this directory
- Checkpoint commits: `bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry-checkpoints`
