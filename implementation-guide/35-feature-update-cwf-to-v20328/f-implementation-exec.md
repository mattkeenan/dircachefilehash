# Update CwF to v2.0.328 - Implementation Execution
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status when complete

## Actual Results

### Part T: transition
- **T1–T2**: done before the update. FR0 record in `/var/tmp/dcfh-task35-cwf/fr0-328/`.
- **T3, owner decisions** (2026-12-20): migrate this task alone to v2.2; keep the first attempt's `refs/cwf/*`; the start seal may cover a–e, the upgrade and the migration.
- **T4**: the owner ran the script twice with `CWF_ACCEPT_UNPUSHED=1`.
  - First run: the updater refused an untracked `.cwf/task-stack.lock`, an empty leftover from the first attempt. Nothing changed. The lock was deleted.
  - Second run: `ALL CHECKS PASSED (release 9417d9c3…)`. The pasted output shows no keep/ignore/abort prompt.
- **T5**: the owner started a new session after the passing run, which is the plan's condition for an acceptable `review-328.diff`. They made no separate statement about it.
- **T6**: commit `bebdd47e`, tree `79af03fe`, equal to `tree-328.txt`.
  - `cwf-tree-diff-328.txt` holds only `A version`; `status-328.txt` lists only FR2 paths.
  - `cwf-git-hook-dispatch pre-commit`, run by hand, passed. No privacy scanner is configured, so it scanned nothing.
  - `fix-security`: 0 files repaired, `validate: OK`.
  - `validate`: 2 violations (our own `pre-commit`; the stale verdict-guard entry) and 2 config-key notices, all handled in Part F. No hash or missing-file line.
  - `.claude/settings.json` changes by category:
    - existing CwF hook commands prefixed with `${CLAUDE_PROJECT_DIR}`;
    - new hooks: owner-question stop, review capture (two), session-start check, review ledger, context inject;
    - permissions added for CwF helpers and hooks, and for `ls`, `pwd`, `git status`, `git rev-parse` and `git branch --show-current`;
    - 4 stale CwF permissions removed;
    - new deny rules for privacy trust files, session transcripts, owner-route scripts and review run records.
- **T7**: 34 exclude names, all matching the pattern. Report: 10 changes, 0 open items.
- **T8**: judgement commit `68266e2f` (the record only).
- **T9**: mechanical commit `ce5d50ed`: one header line in each of the 10 phase files, plus the record. `context-manager hierarchy 35` prints `Format: v2.2`.
- **T10**: the refusal proposed `403f12ef88ab2253f5ef9c6ea5b4b2b5a3d3a5d0`, 8 commits, 270 paths. The owner ran the line: start seal `15cfea56`, end `ce5d50ed`.

### Part F: follow-up
- **F1**: `.githooks/pre-commit` calls `cwf-git-hook-dispatch` straight after `set -e`. That cleared the `validate` violation.
- **F2**: `max-lines-exclude-paths` became `exclude-paths.cap`; `source-management` was deleted; `wf_step_config` was deleted (see Deviations).
- **F3**: the owner applied the patch removing the stale `subagentstop-security-verdict-guard` entry.
- **F4**: `.gitattributes` comment added. BACKLOG: added "Refresh stale sections of CLAUDE.md", "Enable the privacy gate", "Migrate task docs to v2.2" and "Report CwF v2.0.328 defects found in Task 35"; deleted "Refresh stale dcfhfix example syntax in CLAUDE.md".
- **F5**, probes run here (HEAD unchanged and probe files removed after each):
  - TC-6: PASS. A failing part blocked a non-Go commit, and the dispatcher named it.
  - TC-5: not valid yet. The commit was refused, but by govulncheck having no network in the sandbox; golangci-lint said "0 issues" because the tree was dirty (see Issues found). To be re-run in g- on a clean tree.
  - Extra probe for the review fix: a part that fails on a marker string passed on the first call, then refused on the second after the hook re-staged the file holding the unstaged marker.
  - Final `validate`: OK. Remaining notices: 34 tasks on v2.1, 35 without a recorded phase set, and extra phase files in tasks 14 and 30.
- **F6**: work commits `b568930e` and `82180b68`.
- **Review rounds** (six lenses each; reports in `changeset-reviews/implementation-exec/`):
  - Round 1, seal `dcf5418d`: 5 findings, all applied.
    - security-1 and robustness-1: the hook re-staged Go files after the privacy check, so that content was never checked. Fixed by a second dispatcher call after the re-staging.
    - best-practice-1: a comment now says why the first call must stay above the early exits.
    - best-practice-2 and improvements-1: the empty `phase_config` block was deleted.
  - Round 2, seal `ecf395fd`: 2 minor best-practice findings, the other five lenses clean. One went to the backlog (`ge64QpiJf10o4xEYFFQsZg`), one was declined because the probe it asks for had already been run.

## Deviations
- **This task migrated itself before closing**, although INSTALL step 7 says to migrate afterwards: v2.0.328 refuses v2.1 tasks at f-.
- **`--write` ran without a permission prompt**, because the session was in auto mode. The owner's decision at T3 was taken as the confirmation.
- **`phase_config` deleted, not renamed.** FR6, D4 and TC-10 expect the key to be present. The block was empty and the defaults are the same without it. g- judges TC-10 on the old keys being absent.
- **Second dispatcher call** in `.githooks/pre-commit`: not in D2, added for security-1.

## Issues found
- **Existing hole in the lint gate:** `golangci-lint run --new` ignores staged code while anything is unstaged or untracked. Logged as "Pre-commit lint misses staged Go code when the tree is dirty".
- **Existing hook behaviour:** unstaged hunks of partly staged Go files are committed. Logged as "Pre-commit commits unstaged hunks of partly staged Go files".
- **CHANGELOG.md:** the new `backlog-manager validate` reports CHANGELOG-002, -010 (Task 14 has two entries) and GLOBAL-003 errors. This task has not touched the file.
- **CwF defects**, logged for the CwF repository:
  - v2.1 tasks are refused despite CHANGELOG 324;
  - `${CLAUDE_PROJECT_DIR}` is unquoted in hook commands;
  - the settings merge leaves the verdict-guard registration behind.

## Blockers Encountered
None open. The first script run's refusal is covered under T4.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed, except TC-5, which is re-run in g-
- [ ] All success criteria from a-task-plan.md met: pending g-
- [ ] All requirements from b-requirements-plan.md addressed: pending g-; FR6 with the `phase_config` deviation
- [x] All design guidance in c-design-plan.md followed, with the deviations above
- [x] No planned work deferred without user approval
- [x] If work deferred: follow-up recorded in BACKLOG

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Lessons Learned
With the start seal covering the upgrade, the review windows held 84 and 35 lines, and the reviewers found a real fault in the hook.
