# Stop files without a hash passing as success - Retrospective
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-24

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: as asked, with both kinds of ssh repository
- **Outcome**: a file that cannot be read keeps its old entry and gives a warning. Every other failure of hashing ends the run and leaves `main.idx` alone. `dupes` no longer lists files without a hash

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 44` on 2026-12-24, before j- was finished (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.1 | 0 |
| b Requirements | 0.2 | 0.2 | 0 |
| c Design | 0.2 | 0.2 | 0 |
| d Implementation plan | 0.1 | 0.1 | 0 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.4 | 0.4 | 0 |
| g Testing | 0.1 | 0.0 | -0.1 |
| h Rollout | n/a | n/a | |
| i Maintenance | n/a | n/a | |
| j Retrospective | 0.1 | 0.0 (open) | |
| Unattributed | – | 0.0 | |
| Total | 1.3 | 0.9 | -0.4 |

- **Variance**: the phases that write code or designs took what was estimated. The size was 606 production edit-lines against 420

### Scope Changes
- **Additions**: the remote handler returns a cancel as the error of the request, found in review
- **Removals**: none
- **Impact**: one more review round

### Quality Metrics
- **Test Coverage**: every new rule was broken once to see a test fail
- **Defect Rate**: one important defect found in the review of f-, none in g-
- **Performance**: the same system calls as before on a tree of readable files

### Overrides
none

### Reviews
- No waivers
- b- was closed by the agent at its round limit, with three fixes that no round of b- saw. The first round of f- covered the task from its baseline, and its six reviewers were given b- as part of the changeset
- g- changed no code, so none of its three reviewers ran

## What Went Well
- Most of the work was already there: the list, the warnings and the JSON key of Task 43 took the unhashed files as they are
- The tests written against the old code failed for each fault before anything was changed

## What Could Be Improved
- An interrupted `dcfh remote` would have made every remaining file "unreadable", with exit code 0. The design had said that `pkg/wire_handler.go` stays as it is, and nobody had read what it puts into the error field

## Key Learnings
### Technical Insights
- A tool that fails for one bad file and for a lost connection with the same exit code needs a sign that it got to its end. In shell mode a last argument of `/dev/null` gives one
- `errors.Is` with one sentinel for "only this file" makes every unknown error end the run, which is the safe side

### Process Learnings
- When a field gets a new meaning, read every place that writes it

### Risk Mitigation Strategies
- Mutations through `go test -overlay` leave the working tree alone

## Recommendations
### Process Improvements
- None

### Tool and Technique Recommendations
- None

### Future Work
- `3n3TljbguIxB0dq4x2DH7Q`: a remote side lists symlinks that a local scan leaves out. Added to the entry
- `tUbhZ_7EnsIUsXahAhVlUA`: stderr of the remote side reaches the terminal unescaped
- `t3VoKnf8GJSx_qPLLmn9gg`: the algorithm hash manager is not used

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-24
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Phase files a- to g- and the review rounds, in this directory
