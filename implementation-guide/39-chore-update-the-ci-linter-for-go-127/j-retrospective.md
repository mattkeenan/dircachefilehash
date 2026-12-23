# Update the CI linter for Go 1.27 - Retrospective
**Task**: 39 (chore)

## Task Reference
- **Tracker ID**: internal-39
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/39-update-the-ci-linter-for-go-127
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-23

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: began as the linter's version. The owner added the two actions that GitHub warned about
- **Outcome**: CI's linter accepts Go 1.27.5 again, and every action targets Node.js 24. Tested here as far as possible; CI itself is proved by the owner's push

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 39` on 2026-12-23, with j- still open (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.0 | -0.1 |
| b Requirements | 0.1 | 0.1 | 0.0 |
| c Design | n/a | n/a | n/a |
| d Implementation plan | 0.1 | 0.3 | +0.2 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.1 | 0.1 | 0.0 |
| g Testing | 0.1 | 0.0 | -0.1 |
| h Rollout | n/a | n/a | n/a |
| i Maintenance | n/a | n/a | n/a |
| j Retrospective | 0.1 | 0.0 | -0.1 |
| Unattributed | – | 0.0 | – |
| Total | 0.7 | 0.6 | -0.1 |

- **Variance**: within the estimate. d- took longer because the wider scope reopened it for a third review round

### Scope Changes
- **Additions**: the lint action (v7 to v9) and `setup-go` (v5 to v7), at the owner's request
- **Removals**: none
- **Impact**: three more lines, and one more round of plan reviews

### Quality Metrics
- **Test Coverage**: every acceptance criterion has a test case. Eight of nine pass; the ninth (CI green) is open
- **Defect Rate**: none found in testing
- **Size**: 8 edit-lines, as planned

### Overrides
None. Two minor findings were declined:
- b- `robustness-1`: the plan does not say what to do if the linter reports a false positive. The run reports 0 issues, so another round would have cost more than it gained
- d- `privacy-1`: the owner judged the text generic

### Reviews that did not happen
- **Start of the task**: the owner confirmed where the task's review chain starts, because `main` did not end in a task's squash commit. That waives the review of what came before the confirmation: the first version of a-. Later reviewers read a-, so the waiver still looks right
- **d- was closed at the round limit**, with three minor fixes that no plan round reviewed: two about the backlog entry's old version number, and one about the cache key. f-'s first round covered them and found nothing wrong with them
- **g- had no round**, because it changed nothing that reviewers cover

## What Went Well
- The published linter build was run on the project before it was chosen. The local copy was built from source, so its pass proved nothing about CI
- Reviewers caught what my searches missed: the backlog entry with the old version, and then that it asked for a cache CI already has

## What Could Be Improved
- My first search for the actions' versions covered only `.github/`, not the whole repository
- I first told the owner that the Node.js 20 actions could stop working. GitHub already runs them on Node.js 24, so the warning was the only effect

## Key Learnings
### Technical Insights
- golangci-lint refuses a project whose Go language version is newer than the one it was built with. Only major and minor count: a build made with 1.27.0 accepts 1.27.5
- `setup-go` v7 reads the `toolchain` line and sets `GOTOOLCHAIN=local`; v5 read the `go` line and let Go fetch the toolchain

### Process Learnings
- A task that moves the project to a new minor version of Go must also check the linter's version in CI. The pre-commit hook does not show the fault, because it uses the local linter

## Recommendations
### Process Improvements
- When Go moves to 1.28, raise the linter's version in `ci.yml` in the same task

### Future Work
- After the owner's push: check that both CI jobs pass with no Node.js warning (AC5). A failure becomes a new task
- For the owner to decide: a `permissions: contents: read` line in `ci.yml` would limit the job token. The security reviewer suggested it as cheap hardening, outside this task

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-23
**Sign-off**: Claude Opus 5.6, for the owner's review

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Review reports: `plan-reviews/` and `changeset-reviews/` in this directory
- Per-phase commits: the task's checkpoints branch
