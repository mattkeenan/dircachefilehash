# Fix govulncheck gap and flaky tests - Retrospective
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-20

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: the request (scan gap, flaky tests), and three additions by the owner: ssh updates, the scan in CI, and a security hole in ssh addresses
- **Outcome**: all done. The flaky wire test turned out to report a real bug, which also made every `dcfh update` over `ssh://` fail in the trials

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 37` on 2026-12-20, while j- was open (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.5 | 0.2 | −0.3 |
| b Requirements | 0.2 | 0.1 | −0.1 |
| c Design | 0.2 | 0.2 | 0 |
| d Implementation plan | 0.2 | 0.4 | +0.2 |
| e Testing plan | 0.1 | 0.0 | −0.1 |
| f Implementation | 0.4 | 0.2 | −0.2 |
| g Testing | 0.3 | 0.1 | −0.2 |
| h Rollout | n/a | – | – |
| i Maintenance | n/a | – | – |
| j Retrospective | 0.3 | 0.0 (open) | – |
| Unattributed | – | 0.0 | – |
| Total | 2.2 | 1.2 | −1.0 |

- **Variance**: d- took twice its estimate because its review found the address hole, which was then fixed and rehearsed there. f- and g- were short because the whole change and its trials had been rehearsed while planning.

### Scope Changes
- **Additions**, each decided by the owner:
  - ssh updates: the same mistake as the flaky test's, in the same code
  - the scan in CI as well as in the hook
  - ssh addresses that could run a command: found by d-'s security review
  - a backlog entry for go-git v5.19.2
- **Removals**: none
- **Impact**: 142 production lines instead of the few that the request alone needed

### Quality Metrics
- **Test Coverage**: every new guard has a test that fails without it (16 of 16)
- **Defect Rate**: none found in g-. f-'s review led to five small changes, none for a security fault
- **Performance**: `pkg`'s race tests take 3.3 s longer (limit 10 s)

### Overrides
None.

### Code review that did not happen
- No waivers.
- b- and d- were closed by the agent at the round limit, with 1 and 3 last fixes not reviewed there. The next reviewed phase covered them: c- for b-, f- for d-. d-'s security fix (`!` in csh) was checked by name in both f- rounds.
- g- had no review round, because it changed nothing under review.
- Declined findings: four, all minor or judged generic by the owner. The reasons are in the reports.
- CwF's privacy scanner is not configured, so it scanned none of this task's commits. The privacy reviewers read every changeset.

## What Went Well
- Asking what the flaky test had caught, not how to quieten it, led to the ssh bug.
- d-'s review found the address hole before any code was written.
- The prototype in a throwaway clone let the reviews and trials run on real code during planning.
- The hook's new "no result" message proved itself on its own first commit, when the sandbox blocked the vulnerability database.

## What Could Be Improved
- The plan missed the user documentation for the new address rule. f- added it.
- f- first recorded that the hook's race tests run with `checkptr` off. They run with it on; an old note was trusted without a look at the hook. The full suite passes with it on.
- One review answer was first written from the previous phase's file. It was noticed and put right before the next commit.

## Key Learnings
### Technical Insights
- A process that outlives an operation must not be started with the operation's context.
- When two channels are ready, `select` picks one at random. `context.AfterFunc` with its stop function has no such race.
- ssh joins its command words into one line for the remote login shell, so every variable word needs quoting. A host or user that starts with `-` is read as an option.

### Process Learnings
- Test a flaky test's fix by running old and new under the same load.
- Put each old fault back, one at a time, to prove that the tests guard something.

### Risk Mitigation Strategies
- The risk that ssh outlives dcfh was met with a kill after 2 seconds and a test with a process that refuses to end.

## Recommendations
### Process Improvements
- List the user documents to change in d-, next to the code files.
- Check a remembered fact about the hook against the hook.

### Tool and Technique Recommendations
- Copies of the tree with one fault each, tested at the same time: about a minute for 17 copies.

### Future Work
- In the backlog from this task:
  - "A failed filesystem scan can be mistaken for an empty tree" (High)
  - "Files left without a hash are reported as success and never repaired" (High)
  - "Move go-git to v5.19.2" (Low)
  - "CI runs the tests without the race detector" (Medium)
- Still untested: a real ssh server, and fish or csh as the remote shell.
- Pending: the CI step's first run, at the owner's first push.

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-20
**Sign-off**: Claude Opus 5.5

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Review reports: `plan-reviews/` and `changeset-reviews/` in this directory
- Checkpoints branch: `bugfix/37-fix-govulncheck-gap-and-flaky-tests-checkpoints`
