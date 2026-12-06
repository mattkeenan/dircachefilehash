# Reduce update RSS memory usage - Rollout
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Template Version**: 2.1

## Deployment Strategy
- dcfh is a local CLI tool, so there are no servers to deploy to.
- The rollout is the j-phase squash, then a fast-forward merge to `main` that the user runs, then the next release build.
- There is no on-disk format change, so old and new binaries read each other's indices.
- The streaming-merge risk was covered by 34.3's own `h-rollout.md`.

## Pre-deployment Checklist
- [x] All five success criteria pass on the integrated HEAD (g).
- [x] Lint, tests and the `-race` gate are green.
- [x] Byte identity of `main.idx` and status `--json` against the baseline was checked in 34.3 g, across 2 passes.
- [ ] Merge to `main` by fast-forward only. The user runs this.

## Rollback Plan
- **Trigger:** wrong status or update results, or a crash, in the streaming path.
- **Action:** revert the Task 34 squash commit on `main` and rebuild. Existing indices stay valid, because the format has not changed.

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance 34
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Ready for the fast-forward merge after the j phase.

## Lessons Learned
None.
