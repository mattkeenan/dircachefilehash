# Update CwF to v2.0.328 - Rollout
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Land the CwF v2.0.328 upgrade on `main` and say how to back it out.

## Deployment Strategy
- **Strategy**: one fast-forward of `main` to the task's squash commit, run by the owner after j-. CwF is development tooling in this repo: no binary changes, so nothing is released and no phased rollout applies.
- **Already live**: the upgrade has been in use on the task branch since `bebdd47e`. f- and g- closed under it.
- **Local only**: nothing is pushed.

### Pre-Deployment Checklist
- [x] f- reviewed in two sealed rounds, all findings settled; g- changeset empty
- [x] `cwf-manage validate`: OK
- [x] Functional tests TC-1 to TC-14 pass (two with notes, see g-)
- [x] Go gate: lint, vet, race tests and build pass when run directly
- [ ] govulncheck: fails on go1.27.4; accepted by the owner, fixed in its own task
- [x] Undo route identified (not rehearsed)

## Rollout Plan
1. j- closes and squashes the task.
2. The owner fast-forwards `main`.
3. Run `.cwf/scripts/cwf-manage fix-security`, then `.cwf/scripts/cwf-manage validate`. Git resets CwF's file modes on a branch switch.
4. Start the Go 1.27.5 task first. Until it lands, pre-commit refuses any commit that stages Go files.

## Monitoring
- `validate` after step 3: OK, with only the known notices (34 tasks on v2.1, 35 without a recorded phase set, extra phase files in tasks 14 and 30).
- The first commit of the next task shows both the CwF dispatcher and the Go gate running.

## Rollback Plan
### Triggers
- CwF hooks refuse valid commits, or a task cannot be closed, with no fix available from CwF.

### Procedure
- **Before the merge**: leave `main` where it is; it still has v1.1.201.
- **After the merge**: follow "Undoing a committed upgrade" in the CwF `INSTALL.md`. The squash holds the upgrade, hook line and config keys together, so one revert takes them out together; v1.1.201 must not be left with the dispatcher line or the new keys. The `cwf-*` links under `.claude/` are restored by hand if the revert leaves any wrong.
- The task's individual commits stay on its checkpoints branch.

## Success Criteria
- [x] Upgrade in use on the task branch without a blocking fault
- [x] Rollback route documented
- [x] Landing steps handed to the owner

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance
**Blockers**: None

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The rollout is prepared. `main` has not moved: the fast-forward is the owner's, after j-.

## Lessons Learned
A toolchain vulnerability can block unrelated Go work overnight, because the pre-commit gate checks a live database.
