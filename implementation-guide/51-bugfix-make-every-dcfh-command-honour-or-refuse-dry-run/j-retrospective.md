# Make every dcfh command honour or refuse --dry-run - Retrospective
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-26

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: every command of `dcfh` but `dupes`, `snapshot forget`, `snapshot remove` and `update` refuses `--dry-run`
- **Outcome**: all success criteria met. `init`, `config` and `snapshot create` used to take the option and write

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 51` on 2026-12-26 (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.2 | +0.1 |
| b Requirements | 0.1 | 0.1 | +0.0 |
| c Design | 0.1 | 0.0 | -0.1 |
| d Implementation plan | 0.1 | 0.1 | +0.0 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.1 | 0.1 | +0.0 |
| g Testing | 0.1 | 0.0 | -0.1 |
| j Retrospective | 0.1 | 0.0 (open) | -0.1 |
| Unattributed | – | 0.0 | – |
| Total | 0.8 | 0.5 (j- open) | -0.3 |

- **Variance**: the change is one check in one place. The figures are rounded, so they do not add up exactly

### Scope Changes
- **Additions**: `status` and `diff` refuse the option too, as they write `cache.idx`
- **Removals**: no dry run for `init`, `config` or `snapshot create`
- **Impact**: see the size in g-

### Quality Metrics
- **Test Coverage**: all statements of the check
- **Defect Rate**: 7 findings in the first review of f- (5 fixed, 2 declined), none in the second
- **Performance**: not affected

### Overrides
None. No waiver. g- had no round, as it changed no code.

## What Went Well
- The tests take the commands from the tool, so a new command is covered without a change to them
- Five broken versions of the check each fail the tests

## What Could Be Improved
- A new test ran `update` on the checkout and replaced its own `.dcfh/main.idx`. The old file is lost. It is not in git, and the next `update` would have replaced it as well, but it was not the test's to touch

## Key Learnings
### Technical Insights
- `findDcfhRepo` keeps the first repository it finds, so tests in one process share it

### Process Learnings
- Before a test runs a command that writes, check which repository it finds

### Risk Mitigation Strategies
- The checksums of the checkout's indices are compared around each run of the suite

## Recommendations
### Process Improvements
- None

### Tool and Technique Recommendations
- Run commands that write through the built tool, in a temporary directory

### Future Work
Backlog entries:
- `UUszquvWdYr1UBVD9pHQZg` (Medium): the tests of `cmd/dcfh` can work on the checkout's own index
- `Yotq68uZhajEk-q3OinDFA` (Low): `snapshot remove --dry-run` accepts snapshots that do not exist

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-26
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Plans, reviews and results: this directory
- Checkpoint commits: `bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run-checkpoints`
