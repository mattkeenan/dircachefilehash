# Remove JavaScript actions from CI - Retrospective
**Task**: 41 (chore)

## Task Reference
- **Tracker ID**: internal-41
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/41-remove-javascript-actions-from-ci
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-24

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: the three actions, as planned, and the checks shared between the hook and CI, which the owner added after the first plan review
- **Outcome**: CI runs no JavaScript that this project chose. The hook and CI call the same `make` targets, each from its own list. The proof on GitHub's runner waits for the first push

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 41` on 2026-12-24, with j- still open (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.1 | 0.0 |
| b Requirements | 0.1 | 0.5 | +0.4 |
| c Design | n/a | n/a | n/a |
| d Implementation plan | 0.2 | 0.2 | 0.0 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.1 | 0.2 | +0.1 |
| g Testing | 0.1 | 0.3 | +0.2 |
| h Rollout | n/a | n/a | n/a |
| i Maintenance | n/a | n/a | n/a |
| j Retrospective | 0.1 | 0.0 | -0.1 |
| Shared checks, over b- to g- | 0.6 | above | -0.6 |
| Unattributed | – | 0.0 | – |
| Total | 1.4 | 1.3 | -0.1 |

- **Variance**: close to the estimate as a whole. b- took the most, since it was written twice and reviewed in five rounds

### Scope Changes
- **Additions**: one definition of each check for the hook and CI (owner). From the reviews of that part, and agreed by the owner: the whole list for any Go or module change, and no commit of unstaged hunks. From the f- review: the README text
- **Removals**: the hook's gopls step and its `--all` mode (owner)
- **Impact**: 244 production edit-lines against 100 expected. The measure counts removed lines, and the hook alone lost over 100

### Quality Metrics
- **Test Coverage**: 13 of 14 test cases pass; TC-9 waits for the push. No Go code changed
- **Defect Rate**: none found in g-. The plan reviews found two in the drafts: a failed repair made the hook refuse the next commit, and a failed linter download skipped the vulnerability scan
- **Performance**: the hook takes 20.7 s on average, against 21.3 s before. In the bare environment here `test` takes 76 s and `checks` 54 s

### Overrides
Declined findings:
- b- `improvements-1`: running the scanner with `go run` failed where Go's checksum records cannot be written
- d- `improvements-1`: the scratch script that compares the two workflows was kept
- f- `best-practice-1`: FR9 keeps the hook's `go fix` repair, although it can touch files outside the commit

### Reviews that did not happen
- **After d-'s third round: waived by the owner** (`a54f6e42`). The range holds the first testing plan, a one-line status change in d-, and responses to findings. The waiver let the plans be reviewed again with the shared checks. It still looks right: e- is not a reviewed phase, and it was revised afterwards
- **b- was first closed at the round limit** with one wording fix unreviewed. The next review of d- covered it
- **g- had no review**: nothing under review changed in it

## What Went Well
- The owner's question about sharing the checks found real gaps: CI had no race detector, and the hook let lint issues through in a tree with other changes
- Every step was run in a bare environment before it was planned, so f- had no surprises
- A fault was planted for each check, and tried on the old hook too

## What Could Be Improved
- The first plan took CI alone, although four backlog entries were about the hook or CI's checks
- When the owner asked for the new plans, I went on experimenting before starting the phase, and explained costs they already knew

## Key Learnings
### Technical Insights
- A plain fetch of a branch does not include a pull request's merge commit. A fetch by commit id does
- `make -k` reports every failed check in one run and still fails at the end
- `golangci-lint run --new` looks only at unstaged changes when there are any, so it can pass staged code unseen

### Process Learnings
- A check that is written in two places drifts apart. Share the definition, and let each use keep its own list

## Recommendations
### Process Improvements
- Before planning a change to one gate, look at what the other gates run, and at the backlog entries about them

### Future Work
- After the push: read the first run on GitHub (TC-9). If a failure repeats, revert the commit and open a new task
- `make fmt` does not simplify code as the linter expects: backlog `ZOIJT5dEbPCa8MHexCqG5A`
- For CwF: when nothing under review changes in g-, there is no review seal, and `workflow-manager control` keeps calling g- uncommitted after its checkpoint commit

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-24
**Sign-off**: Claude Opus 5.6, for the owner's review

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Review reports: `plan-reviews/` and `changeset-reviews/` in this directory
- Per-phase commits: the task's checkpoints branch
