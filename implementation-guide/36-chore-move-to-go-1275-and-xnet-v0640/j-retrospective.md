# Move to Go 1.27.5 and x/net v0.64.0 - Retrospective
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-20

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: as planned, plus one line of `CLAUDE.md` that CwF's privacy step changed
- **Outcome**: both versions moved. The scan finds no vulnerability that dcfh's code reaches (four before), and the hook accepts commits that stage Go files again

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 36` on 2026-12-20 (advisory; see `.cwf/docs/glossary.md#active-hours`), taken while j was open

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.2 | 0.0 | -0.2 |
| b Requirements | 0.2 | 0.1 | -0.1 |
| c Design | n/a | n/a | n/a |
| d Implementation plan | 0.2 | 0.1 | -0.1 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.3 | 0.1 | -0.2 |
| g Testing | 0.3 | 0.2 | -0.1 |
| h Rollout | n/a | n/a | n/a |
| i Maintenance | n/a | n/a | n/a |
| j Retrospective | 0.4 | 0.0 (open) | – |
| Unattributed | – | 0.0 | – |
| Total | 1.7 | 0.5 (open) | – |

- **Variance**: every closed phase took less than its estimate. The change had been rehearsed in a scratch copy while planning, so exec held no surprises. The tool rounds to 0.1 h, so small phases read as 0.0

### Scope Changes
- **Additions**:
  - The notification command in `CLAUDE.md` now starts with `~`. CwF's privacy step made the edit while building f-'s review
  - Two backlog entries for faults found on the way (see Future Work)
- **Removals**: none
- **Impact**: none on the result

### Quality Metrics
- **Test Coverage**: TC-1 to TC-8 pass, covering AC1 to AC7. CI confirms AC1 on the first push
- **Defect Rate**: none found in the change
- **Size**: 26 production edit-lines, as planned
- **Flaky wire test**: 6 failures in 200 runs, against 7 in 200 on the old versions. It also failed once in f-'s normal test run, and the rerun passed

### Overrides
None: no waivers, no hook bypassed, no test disabled.

### Code review that did not happen
- **AGENT-CLOSED, d-** (round `1dcc9b64a1e9-1797770621`): the phase closed at its limit of three rounds with one minor fix unreviewed there. That plan file was in f-'s review window, and f-'s six reviewers raised nothing on it.
- Waivers: none.

## What Went Well
- Rehearsing in a scratch copy found the sandbox problem with Go's checksum record before exec, so the real run worked first time.
- Reviewers checked claims against the code. The best-practice reviewer found that the testing plan overstated what the hook covers.
- Recording the flaky test's failure rate on the old versions first made "no worse" something the test could decide.

## What Could Be Improved
- The requirements first named the hook's `--all` mode as the acceptance test, on a reviewer's suggestion, before anyone had run it. It fails on the old versions too, so it had to be changed back.
- The testing plan said the hook guards against the vulnerabilities coming back. Reading the hook's early exit would have shown that it does not for a commit like this one.

## Key Learnings
### Technical Insights
- The first use of a new Go toolchain writes to the checksum record in the user's Go directory, which the sandbox cannot write to. One run outside the sandbox is enough.
- `.githooks/pre-commit` exits before every Go check when no Go file is staged, so a dependency bump on its own is neither scanned nor tested by the hook.

### Process Learnings
- Run a proposed acceptance check on the old state before writing it into the requirements.
- CwF's privacy step can edit a file while it builds a review. Run `git status` after it, and commit the edit before launching the reviewers.

### Risk Mitigation Strategies
- The planned rule for the flaky test (record it and rerun; any other failure stops the task) was used once and needed no judgement at the time.

## Recommendations
### Process Improvements
- Until the scan gap is fixed, run `govulncheck ./...` and the tests by hand for any change that touches only `go.mod` and `go.sum`.

### Future Work
- "govulncheck never runs on a commit that changes only go.mod or go.sum" (backlog `dbwA9u8gwDIEZzzSFNSMBA`, Medium)
- "pre-commit --all fails at gopls on the non-Linux fsdedupe files" (backlog `8fbBzcbkgQjJGL3L-vCdZg`, Low)
- Open question for the owner: should go-git move to v5.19.2? v5.19.1 has two vulnerabilities that dcfh's code does not reach (GO-2026-6213 and GO-2026-6214)

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-20
**Sign-off**: Claude Opus 5.5, for the owner's review

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Review records: `plan-reviews/` and `changeset-reviews/` in this directory
- Phase commits: the branch `chore/36-move-to-go-1275-and-xnet-v0640-checkpoints`
