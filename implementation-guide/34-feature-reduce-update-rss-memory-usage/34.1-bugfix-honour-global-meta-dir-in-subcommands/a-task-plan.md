# Honour global --meta-dir in subcommands - Plan
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Baseline Commit**: ee78aa79173ac8c4c1d0ca5fd0b757ad0763adda
- **Template Version**: 2.1

## Goal
Make `dcfh --meta-dir <ext> update` read and write only `<ext>`, never the repo the cwd discovers.

## Findings (repro at baseline, v0.13.0-LOCAL-88aa8674)
Repro script: `/tmp/claude-{uid}/-~-repo-dircachefilehash/093c56cb-5fd7-4d50-a28a-317fcb1e3bfa/scratchpad/repro341.sh`. cwd in repo `a`, `--meta-dir` pointing at external `ext.dcfh`:
- `update`: **wrong repo**. Reports `a`, and `a/.dcfh/main.idx` is replaced while `ext.dcfh/main.idx` is unchanged.
- `status`, `diff`: correct (report `ext` as root).
- `dupes`: no repo-dependent output in the repro; the code order is correct.
- From a cwd outside any repo, `update` fails with "not a dcfh repository".

Narrower than the BACKLOG entry, which names all four commands. Root cause: `cmd/dcfh/update.go:48` calls `findDcfhRepo()` *before* `resolveScopes` and `finaliseRootFlags`. `findDcfhRepo` caches the cwd discovery and returns it; `finaliseRootFlags`, which applies `--meta-dir`, runs only after `repoRoot`/`metaDir` have been read. `status`, `diff` and `dupes` call `finaliseRootFlags` first.

## Success Criteria
- [ ] `dcfh --meta-dir <ext> update`, run from a cwd inside a different repo, changes only `<ext>`'s indices; the cwd repo's `main.idx` and `cache.idx` stay byte-identical.
- [ ] The same holds from a cwd outside any repo (no "not a dcfh repository" error).
- [ ] A CLI test covers `update`, `status` and `dupes` with `--meta-dir` both before and after the subcommand, from a cwd in another repo, so a regression fails. `diff` is covered through `status`'s shared `runDiffLike` route.
- [ ] Pre-commit gate passes.

## Original Estimate
**Effort**: 0.5 day
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Regression test** that fails on the baseline for `update`.
2. **Fix**: resolve the repo only after the root flags are finalised.
3. **BACKLOG entry** narrowed and retired at rollout.

## Risk Assessment
### Medium Priority Risks
- **The ordering trap stays open** for the next `DisableFlagParsing` command that calls `findDcfhRepo` early.
  - **Mitigation**: the four-command test; design phase decides whether `findDcfhRepo` should refuse to run before root flags are finalised.

## Dependencies
- None. Unblocks safe measurement against external meta dirs in 34.2+.

## Constraints
- No change to the root-flag dialect or `resolveScopes` behaviour.

## Decomposition Check
- [ ] **Time**: No
- [ ] **People**: No
- [ ] **Complexity**: No (one ordering bug)
- [ ] **Risk**: No
- [ ] **Independence**: No

0 signals. No decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 34.1
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
*To be filled upon completion*

## Lessons Learned
*To be captured during implementation*
