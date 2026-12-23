# Bound the update reorder buffer - Rollout
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Define deployment strategy and rollout plan for Bound the update reorder buffer.

## Deployment Strategy
### Release Type
- **Strategy**: merge to `main`, build, use. No stages
- **Rationale**: a command-line tool with one kind of user. The index format is unchanged, so the old and the new binary read each other's files
- **Rollback Plan**: build the commit before the merge

### Pre-Deployment Checklist
- [x] Code review: every finding of the f- and g- rounds is resolved. The owner waived the last f- range, two test files
- [x] All tests pass, with the race detector and without `-short`
- [x] Security review: nothing open
- [x] Memory and time measured against the baseline (g-)
- [x] `docs/ARCHITECTURE.md` and `pkg/doc.go` updated
- [ ] Task 40 is merged to `main`

## Rollout Plan
1. The owner merges and builds.
2. The owner runs `update` on a large repository with a change to a large file, and looks at its peak memory (`/usr/bin/time -v`).

## Monitoring
- **Peak memory** of `update`: should no longer depend on where a large changed file sorts
- **Time**: longer if several large files lie more than 65,536 entries apart (8.3 s against 14.0 s in g-)
- **Errors**: `never arrived` means that an entry was lost in the pipeline. It is a defect, and `main.idx` stays as it was

## Rollback Plan
### Triggers
- An `update` or `status` that hangs, or a `never arrived` error without another cause
- A longer `update` that costs more than the memory is worth, before the limit can be configured

### Procedure
1. Build the commit before the merge. No index needs repair.
2. Record the command, the exit code and the tree's shape in the backlog.

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Nothing is deployed yet: the release is the merge, which the owner runs.

## Lessons Learned
None.
