# Add --warnings-as-errors to dcfhfix - Retrospective
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-25

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: the option as asked for, and a backup only after everything that can be checked
- **Outcome**: all success criteria met. With `--warnings-as-errors`, `entry edit`, `append` and `remove` fail before anything is written if they cannot read the whole index

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 49` on 2026-12-25 (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.1 | +0.0 |
| b Requirements | 0.1 | 0.1 | +0.0 |
| c Design | 0.1 | 0.1 | +0.0 |
| d Implementation plan | 0.1 | 0.1 | +0.0 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.1 | 0.1 | +0.0 |
| g Testing | 0.1 | 0.0 | -0.1 |
| h Rollout | 0.0 | 0.0 | +0.0 |
| i Maintenance | 0.0 | 0.0 | +0.0 |
| j Retrospective | 0.1 | 0.0 (open) | -0.1 |
| Unattributed | – | 0.0 | – |
| Total | 0.8 | 0.5 (j- open) | -0.3 |

- **Variance**: the code was written and tested in a scratch copy while the reviewers read the plan. The figures are rounded, so they do not add up exactly

### Scope Changes
- **Additions**: an index shorter than its header is an error, not a crash; `append` no longer allocates by the count in the header, which was 34 GB for the largest one
- **Removals**: none
- **Impact**: see the size in g-

### Quality Metrics
- **Test Coverage**: 100 % of the statements of the functions that carry the option
- **Defect Rate**: 12 findings in the first review of f-: 10 fixed, 1 declined, 1 in the backlog. None in the second
- **Performance**: n/a

### Overrides
None. No waiver. b- closed at the round limit; its last fixes were reviewed with c-. g- had no round, as it changed no code.

## What Went Well
- Three copies of the walk over the entries became one
- The owner questioned the premise of the backlog entry, and the task got smaller

## What Could Be Improved
- The first tests did not notice if the message always spoke of data left; a reviewer found it, not the author
- One new test could have put its fixture on the backup stack of a real repository above the temporary folder

## Key Learnings
### Technical Insights
- Comparing the number of entries and the end of the walk with header and file finds every loss, also one that no single entry reports

### Process Learnings
- A test that expects "no repository here" must check that first, as the search goes up to the root of the file system

### Risk Mitigation Strategies
- Every test compares the whole folder before and after

## Recommendations
### Process Improvements
- None

### Tool and Technique Recommendations
- Compare the index that each command writes with that of the tool of `main`, byte for byte

### Future Work
Backlog entries:
- `91PMPvuLgRmSMJyd24L1Dg` (Low): `RunFix` prints past the writer that its caller gives it
- `_gS648Pp8M52eMhq-gYv6Q` (Low): `entry append` accepts a path with a NUL character

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-25
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Plans, reviews and results: this directory
- Checkpoint commits: `feature/49-add-warnings-as-errors-to-dcfhfix-checkpoints`
