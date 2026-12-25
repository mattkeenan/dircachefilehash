# Add --warnings-as-errors to dcfhfix - Rollout
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2

## Goal
Define deployment strategy and rollout plan for Add --warnings-as-errors to dcfhfix.

## Deployment Strategy
### Release Type
- **Strategy**: merge to `main`, build, use. No stages
- **Rationale**: a command-line tool, and the index format is unchanged
- **Rollback Plan**: build the commit before the merge

### Pre-Deployment Checklist
- [x] Code review: every finding of the f- rounds is resolved
- [x] All tests pass, with the race detector
- [x] Security review: nothing open
- [x] `cmd/dcfhfix/DESIGN.md`, `CLAUDE.md` and the help updated
- [ ] Task 49 is merged to `main`

## Rollout Plan
The owner merges and builds.

## Monitoring
Nothing runs between commands. What changes for a script that does not use the option: a further warning on stderr if header and entries disagree, and an error for `entry append --dry-run` with unusable JSON.

## Rollback Plan
### Triggers
- `--warnings-as-errors` refuses an index that `dcfh status` reads without an error

### Procedure
1. Build the commit before the merge. No index needs repair.

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Nothing is deployed yet: the release is the merge, which the owner runs.

## Lessons Learned
None.
