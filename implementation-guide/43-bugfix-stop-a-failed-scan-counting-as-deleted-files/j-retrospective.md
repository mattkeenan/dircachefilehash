# Stop a failed scan counting as deleted files - Retrospective
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-24

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: as planned: local repositories, `dcfh remote` and shell mode
- **Outcome**: what a scan could not read is no longer taken for deleted. `update` keeps its entries, `status` and `diff` leave it out, and each place gives a warning. A root that cannot be read fails the command, where the old `update` emptied `main.idx`

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 43` on 2026-12-24, while j- was open (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.1 | 0 |
| b Requirements | 0.2 | 0.2 | 0 |
| c Design | 0.3 | 0.2 | -0.1 |
| d Implementation plan | 0.2 | 0.1 | -0.1 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.3 | 0.5 | +0.2 |
| g Testing | 0.1 | 0.1 | 0 |
| h Rollout | n/a | n/a | n/a |
| i Maintenance | n/a | n/a | n/a |
| j Retrospective | 0.1 | 0.0 (open) | -0.1 |
| Unattributed | – | 0.0 | – |
| Total | 1.4 | 1.1 | -0.3 |

- **Variance**: the phases are rounded one by one, so they do not add up to the total. f- took longer than planned, and also wrote more than planned

### Scope Changes
- **Additions**: none to the goal. Three faults in code that the task had to change anyway were put right with it: `internal,strict` could follow a link out of the root through another link, a root reached through a symlink looked empty to `dcfh remote`, and shell mode refused names with tabs
- **Removals**: none
- **Impact**: 2070 lines added and 279 removed, against 1100 expected; production code 580 and 229, against about 400

### Quality Metrics
- **Test Coverage**: `pkg/unread.go` 100 % of each function, `pkg` 73 % of statements. All 25 test cases pass, with the race detector and without a skip
- **Defect Rate**: no test failed in g-. The 15 findings on the code and its tests were small, and all were fixed
- **Performance**: `status` on 1003 files makes one system call more than before

### Overrides
None. The size went over the estimate, but no lower requirement was put ahead of a higher one.

### Reviews that did not happen
- **Waivers**: none
- **Agent close of b-**: three unreviewed fixes, all of wording. The review of c- covered them
- **Agent close of c-**: two unreviewed fixes, one of them to the strict check of link chains. The review of d- covered them
- **Declined**: one minor finding in c-, to hash over stdin instead of undoing two escapes. The reason is in D6
- **Not tried**: a real ssh connection, and csh or fish as login shell. A stand-in for `ssh` ran the commands on the same machine

## What Went Well
- One list, asked in one place, serves `update`, `status`, `diff` and both kinds of remote side. The comparison itself did not change
- 33 single lines of the change were broken one at a time. Three went unnoticed, and got a test each
- Running the built tool over the stand-in for ssh showed that `dcfh init` does not accept ssh addresses, which no test had

## What Could Be Improved
- The size estimate was about half of the result, for the tests most of all
- Some tests were written with the code and not run against the old code first. Breaking single lines made up for it, but later

## Key Learnings
### Technical Insights
- "Could not look" is a third answer beside "there" and "gone". It has to travel with the scan, as the comparison cannot find it out later
- The order of the walk makes this cheap: a place that could not be read is known before anything after it is compared
- An unknown error must count as "could not look". Keeping too much can be repaired by the next update, a lost hash cannot
- A shell command that hides its messages and its exit code hides missing files too

### Process Learnings
- Three kinds of repository multiply the tests. An estimate should count them

### Risk Mitigation Strategies
- Both high risks of a- were settled by a written rule in b- and c-, before any code: which errors mean "gone", and why the list is complete in time

## Recommendations
### Process Improvements
- Estimate tests separately from production code when a change covers local, `dcfh remote` and shell mode

### Tool and Technique Recommendations
- Break single lines of the change to check tests that were not seen to fail
- Run the built tool over a stand-in for `ssh` when the remote side changes

### Future Work
All in the backlog already:
- `Mq7VI6gjUT1peZ0JrsFNww`: files without a hash
- `hIoaQpLqArxuVMLu8p4Nng`: `dcfh init` does not accept ssh addresses
- `ZYE-pxCIOzkUAXdVP2Y7Dw`: shell mode hashes a file named `-` from stdin

Known limit, with no entry: the empty mount point of a disk that is not mounted can be read, so what was below it counts as deleted.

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
