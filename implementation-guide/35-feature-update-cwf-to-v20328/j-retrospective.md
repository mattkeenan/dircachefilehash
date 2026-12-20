# Update CwF to v2.0.328 - Retrospective
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-20

## Executive Summary
- **Duration**: 1.8 active hours measured so far (estimated: 3–5)
- **Scope**: as planned, plus migrating this task to v2.2 and repairing `CHANGELOG.md`
- **Outcome**: CwF v2.0.328 is installed and has carried this task from f- onwards. One regression test fails for a reason outside this task, and the owner accepted it.

## Variance Analysis
### Time and Effort
**Measured by:** `cwf-active-hours 35`, run before j- was written (advisory)

| Phase | Actual (hours) |
|---|---|
| a-task-plan | 1.3 |
| b-requirements-plan | 0.0 |
| c-design-plan | 0.1 |
| d-implementation-plan | 0.1 |
| e-testing-plan | 0.0 |
| f-implementation-exec | 0.2 |
| g-testing-exec | 0.0 |
| h-rollout | 0.0 |
| i-maintenance | 0.0 |
| j-retrospective | 0.0 (open) |
| **Total** | **1.8** (estimate 3–5, no per-phase estimate) |

The total is under the estimate. The split between phases is not reliable: the zeros sit beside phases that had real work in them, and a- may hold time from the deleted first attempt, which had the same task number.

### Scope Changes
- **Added**: the v2.2 migration of this task (v2.0.328 cannot close a v2.1 task); a second dispatcher call in the hook (review finding); the `CHANGELOG.md` repair (see below).
- **Removed**: the `phase_config` key, because the block was empty.

### Quality Metrics
- **Reviews**: two f- rounds, seven findings: five applied, one to the backlog, one declined.
- **Tests**: 14 of 14 functional tests pass, one with a deviation. TC-R1 fails on govulncheck.

## Code review that did not happen
- **Start seal `15cfea56`** (owner, range `403f12ef..ce5d50ed`): the a–e plans, the upgrade commit and the migration had no exec-phase review. The judgement still looks right: the plans had their own plan reviews, and the CwF trees were compared with the release commit. The weakest part is the merged settings and hook files, which the agent checked (f- T6) and the owner had as a diff to read before restarting, but no reviewer saw.
- **No other waiver seal, and no agent close at the round limit.**
- **g-** had an empty changeset, so no reviewer ran and it has no seal.
- **Privacy scanner**: not configured, so CwF's automatic scan checked nothing on any commit. Only the privacy reviewer looked. Its first j- round raised three points: the owner had two reworded and judged the third generic.

### Overrides
- **The rule to change `CHANGELOG.md` only through `backlog-manager`** was set aside once, with the owner's agreement. The tool refuses every write until Task 14's two entries are merged by hand.
- **TC-R1's failure** was accepted by the owner, ahead of the rule that every commit passes all tests. No Go file is in this task.

## What Went Well
- Reading the new version's closure code during design showed the v2.1 problem before the upgrade.
- The owner-run script checked everything before and after the update, so a refused run changed nothing.
- With the start seal in place, the review windows were 84 and 35 lines. The first attempt's windows were repeatedly over the cap.
- Review found that the hook re-staged Go files after the privacy check.

## What Could Be Improved
- The script's pre-check allowed a lock file that the old updater refuses, which cost one owner run.
- The first TC-5 run was refused by the wrong tool and proved nothing.
- The `CHANGELOG.md` errors were seen in f- but treated as harmless. They blocked the j- changelog entry, so they should have been raised then.

## Key Learnings
- A check in a hook only covers what is staged when it runs. Look for later steps that change the index.
- When a test expects a refusal, confirm which check refused.
- When an upgraded tool reports errors in an existing file, find out whether they block its writes as well as its reports.
## Recommendations
### Future Work
All in `BACKLOG.md`:
1. "Move to Go 1.27.5 and x/net v0.64.0 for four vulnerabilities" (High): first, as it blocks every Go commit.
2. "Pre-commit lint misses staged Go code when the tree is dirty" and "Pre-commit commits unstaged hunks of partly staged Go files" (Medium): both touch the same hook, so one task could do both.
3. "Migrate task docs to v2.2", "Enable the privacy gate", "Refresh stale sections of CLAUDE.md" and "Report CwF v2.0.328 defects found in Task 35".

Retired: "Configure security.review.test-paths to exclude upstream-shipped CWF directories", which CwF's own set-aside of release files replaces.

## Status
**Status**: Finished
**Next Action**: Task complete; the owner fast-forwards `main`
**Blockers**: None
**Completion Date**: 2026-12-20
**Sign-off**: Privacy round, see `changeset-reviews/retrospective/`

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Individual commits: branch `feature/35-update-cwf-to-v20328-checkpoints`
- Review reports: `changeset-reviews/`
- Update script, logs and the first attempt's backups: `/var/tmp/dcfh-task35-cwf/` (outside the repository)
