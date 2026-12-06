# Honour global --meta-dir in subcommands - Retrospective
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Template Version**: 2.1
- **Retrospective Date**: 2026-11-14

## Executive Summary
- **Duration**: under 1 day (estimate 0.5 day). Most of the time went on plan reviews; the fix itself was one statement reorder.
- **Scope**: narrowed from four commands to `update` after a baseline repro.
- **Outcome**: `--meta-dir` is honoured by `update`, the cwd repo is no longer written, and a regression test is in place.

## Variance Analysis
### Scope Changes
- **Narrowed**: the BACKLOG entry said all four commands were wrong. The repro showed only `update` was.
- **TC-4**: planned as an error-path-only guard. On the baseline it exited 0 and wrote the cwd repo, so it is a real regression guard. The expected error text in the plan was wrong (see Key Learnings).

### Quality Metrics
- 8 subtests; 4 fail on the baseline and all pass after the fix. The full suite and pre-commit gate pass. Both security reviews: no findings.

## What Went Well
- Reproducing before planning cut the scope and found the root cause (call order) straight away.
- Asserting the cwd repo's bytes unchanged in every case caught the actual harm (a write to the wrong repo), not just the wrong output.

## What Could Be Improved
- The plan specified error text taken from reading the code rather than from a run. One cheap run during planning would have caught it.

## Key Learnings
### Technical Insights
- `findDcfhRepo` caches its first result and callers keep copies, so a `DisableFlagParsing` command must call it only after `finaliseRootFlags`. This is now documented at the function.
- `ResolveRepository` does not check that the meta dir exists. A missing path fails later, at `NewMetaStore`.

### Process Learnings
- For CLI tests, take the expected output strings from a real run during planning.

## Recommendations
### Future Work
- None new. Continue with 34.2 (`Stats()` reload after update).

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-11-14
**Sign-off**: Claude Code + user review

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Checkpoints branch for 34.1 (created at squash).
