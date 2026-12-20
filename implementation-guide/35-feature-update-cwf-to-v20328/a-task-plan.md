# Update CwF to v2.0.328 - Plan
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Baseline Commit**: 403f12ef88ab2253f5ef9c6ea5b4b2b5a3d3a5d0
- **Template Version**: 2.2

## Goal
Upgrade the vendored CwF install from v1.1.201 to v2.0.328 with the release's own runbook (INSTALL.md § "Upgrading an existing install"), keeping this repo's hooks, settings and project docs working.

## Background
A first attempt (the deleted task 35, branch `feature/35-update-cwf-to-v20320`) upgraded to v2.0.320, then v2.0.321 and v2.0.322, but could not close f-. Its review rounds lost their records (CwF defect 5), and two window waivers that shared a start made the anchor ambiguous (defect 6), so every round restarted at the baseline over the cap. v2.0.324 replaced that record-time model with sealed review (`cwf-seal`, seal commits carrying `CwF-Start`/`CwF-End` trailers). v2.0.326 derives a task's chain start from history instead of the Baseline Commit line. The old branch and its uncommitted work are kept in `/var/tmp/dcfh-task35-cwf/` (`task35-branch.bundle`, `task35-staged.patch`, `task35-unstaged.patch`), along with the owner update scripts.

## Success Criteria
- [ ] `.cwf/version` reads `cwf_version=v2.0.328` and `cwf_method=read-tree`, and the upgrade lands as one commit on the task branch (no merge commits)
- [ ] `cwf-manage fix-security` and `cwf-manage validate` exit 0 after the upgrade commit, or the owner accepts each remaining line
- [ ] The repo's own pre-commit gate (golangci-lint, build, vet, tests, `-race`) still runs on commit, and so do CwF's hook parts (`post-checkout` task stack, `commit-msg`, privacy)
- [ ] Repo-specific content survives: the project part of `CLAUDE.md` and the local entries in `.claude/settings.json` and `.gitignore`
- [ ] No product code changes; `go build ./...` and `go test ./pkg/...` pass unchanged
- [ ] The first attempt's carry-overs land: `cwf-project.json` key renames, the `.gitattributes` comment, and the BACKLOG changes (two new entries, three retired or deleted)
- [ ] f- closes under sealed review: each range has a review seal or an owner waiver seal

## Original Estimate
**Effort**: 3–5 active hours, including owner-terminal steps and a Claude Code restart
**Complexity**: Medium
**Dependencies**: The local CwF clone `~/repo/coding-with-files`, with tag `v2.0.328` (`9417d9c3`) at HEAD

## Major Milestones
1. **Pre-flight**: read the CwF CHANGELOG for v1.1.202–v2.0.328 (focus on v2.0.322–328); clean tree; take the first attempt's findings and carry-overs from the backups
2. **Update**: the owner runs an update script modelled on `cwf-update-322.sh` in their own terminal (the sandbox makes `.claude/` read-only)
3. **Review and commit**: review the update's changes, stage the files an upgrade changes, commit once
4. **Restart and check**: restart Claude Code; `fix-security`; `validate`; settle the first-task seal start (INSTALL step 8)
5. **Hooks and config**: make our `.githooks/pre-commit` call CwF's dispatcher; adopt the current config keys; apply the carry-overs
6. **Verify and follow up**: build, tests and hooks pass; BACKLOG entry for the v2.2 phase-file migration

## Risk Assessment
### High Priority Risks
- **Old updater across a large gap**: the update is run by the installed v1.1.201 `cwf-manage`, and fixes to it only apply forward. The first attempt crossed v1.1.201 → v2.0.320 without trouble, so this risk is lower than it was.
  - **Mitigation**: re-run first, since it resumes; if that fails, follow INSTALL § "Recovering an install stuck on an old `cwf-manage`".
- **Changeset review size**: f-'s changeset includes the whole CwF tree (about 71k production lines against a cap of 1000). The first attempt halted on this repeatedly.
  - **Mitigation**: check how sealed review sets aside upstream-identical files (derived-upstream) in v2.0.328 before f-. If it still breaches, the owner waives that range with `cwf-seal waive` (owner-only), and the non-CwF changes are reviewed on their own.
- **First-task seal start refused** (INSTALL step 8): task 34's squash has no seal, so the chain start is refused, and the refusal prints a `!` line for the owner.
  - **Mitigation**: check that the proposed start is task 34's squash `403f12ef`, and read the commit count and paths before the owner runs the line. Never compose `--start`/`--end` by hand.
- **Our `.githooks/pre-commit` is not CwF's stub**, so CwF's pre-commit parts only run if our hook calls the dispatcher.
  - **Mitigation**: add the dispatcher line, as c0fe7ea0 did in the first attempt.

### Medium Priority Risks
- **In-flight task across the upgrade**: a–e are written under v1.1.201, and f–j run under v2.0.328, whose rules are stricter.
  - **Mitigation**: commit every planning phase before the update; run `validate` after it and fix this task's files through the CwF skills.
- **Privacy step rewrites**: the changeset producer rewrites `.cwf/version`'s `cwf_source` to `file://~/…` (accepted by the owner in the first attempt).
  - **Mitigation**: expect it; the `~` form is readable since v2.0.321.
- **Further CwF defects**: four of the first attempt's six defects (1–3 and 6) may still be present.
  - **Mitigation**: record any that recur in f- for the CwF repo; pause rather than work around CwF integrity checks.

## Dependencies
- The owner, available to run the update in their own terminal, run any owner-only seal lines and restart Claude Code
- The `v2.0.328` tag in the local CwF clone (confirmed)

## Constraints
- One upgrade commit; linear history; never push; never merge to main
- No product (Go) code changes
- The v2.1→v2.2 phase-file migration is out of scope (INSTALL step 7: its own task, after this one closes)
- Never re-record hashes by hand to clear `validate`
- Owner-only routes (`cwf-seal waive`, privacy acceptance, update) are run by the owner

## Decomposition Check
- [ ] **Time**: <1 day
- [ ] **People**: owner + agent on one sequence
- [ ] **Complexity**: one concern (the upgrade); the hook and config reconciliation is part of it
- [x] **Risk**: the update and the first sealed review are high-risk, but the runbook isolates both with undo procedures and owner routes
- [ ] **Independence**: steps are strictly sequential

One signal: no subtasks. The v2.2 migration is the natural split and is already a separate follow-up task.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All criteria met, with three qualifications:
- of the config keys, `wf_step_config` was removed rather than renamed, because it was empty;
- the backlog ended with more new entries than planned (seven) and one deleted in f-; one more was retired in j-;
- build and tests pass, but govulncheck fails on go1.27.4 (accepted by the owner).

The v2.2 migration, listed here as out of scope, was done for this task alone: v2.0.328 cannot close a v2.1 task.

## Lessons Learned
Reading the new version's closure code in c- showed that a v2.1 task could not close, before any work depended on it. The first attempt met that kind of problem only after the upgrade.
