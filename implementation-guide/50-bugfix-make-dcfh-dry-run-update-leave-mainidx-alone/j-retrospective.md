# Make dcfh --dry-run update leave main.idx alone - Retrospective
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-25

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: a dry run of `update` that writes nothing and lists the entries that would change
- **Outcome**: all success criteria met. `dcfh --dry-run update` used to replace `main.idx`

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 50` on 2026-12-25 (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.2 | +0.1 |
| b Requirements | 0.1 | 0.1 | +0.0 |
| c Design | 0.1 | 0.1 | +0.0 |
| d Implementation plan | 0.1 | 0.1 | +0.0 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.1 | 0.2 | +0.1 |
| g Testing | 0.1 | 0.0 | -0.1 |
| j Retrospective | 0.1 | 0.0 (open) | -0.1 |
| Unattributed | – | 0.0 | – |
| Total | 0.8 | 0.7 (j- open) | -0.1 |

- **Variance**: within the estimate; implementation took twice its share because of three review rounds. The figures are rounded, so they do not add up exactly

### Scope Changes
- **Additions**: only `init` creates a missing `.dcfh/ignore`; the deleted paths of an `UpdateResult` stay valid after the repository is closed; with `-v` a dry run prints paths, time and totals
- **Removals**: the hashes of a dry run are not kept for the next update, as nothing in the meta dir changes
- **Impact**: see the size in g-

### Quality Metrics
- **Test Coverage**: 100 % of the statements of the update functions that know the option
- **Defect Rate**: 12 findings in the first review of f- (11 fixed, 1 declined), 4 in the second (3 fixed, 1 declined), no in the third
- **Performance**: a dry run hashes what the update would hash

### Overrides
None. No waiver. g- had no round, as it changed no code.

## What Went Well
- The dry run is compared with what the next real update does to `main.idx`
- The reviewers found a read of unmapped memory that the tests had not hit

## What Could Be Improved
- The first tests kept another store open, which hid that fault

## Key Learnings
### Technical Insights
- The paths of deleted entries point into the mapping of `main.idx`; those of added and modified ones do not

### Process Learnings
- A test for "writes nothing" compares the folder, with inodes and times, not one file

### Risk Mitigation Strategies
- The built tool is compared with that of `main` for the real update

## Recommendations
### Process Improvements
- None

### Tool and Technique Recommendations
- Run a new test once against the code without the fix

### Future Work
Backlog entry:
- `RzCLN7JdbLWjIDqYITr0vA` (Medium): `init`, `config` and `snapshot create` ignore `--dry-run`

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-25
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Plans, reviews and results: this directory
- Checkpoint commits: `bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone-checkpoints`
