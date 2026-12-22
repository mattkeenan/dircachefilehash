# Scrub private text from the history - Retrospective
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-22

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: as requested: a procedure proved on copies, and one script for the owner to run after the merge
- **Outcome**: ready. The full rehearsal passes on a copy of the real repository, restore included. The history itself is not scrubbed yet: that is the owner's run, by `h-rollout.md`

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 38` on 2026-12-22, while j- was open (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.3 | 0.2 | −0.1 |
| b Requirements | 0.5 | 0.4 | −0.1 |
| c Design | 0.7 | 0.5 | −0.2 |
| d Implementation plan | 0.6 | 0.3 | −0.3 |
| e Testing plan | 0.4 | 0.0 | −0.4 |
| f Implementation | 1.5 | 1.8 | +0.3 |
| g Testing | 1.0 | 0.2 | −0.8 |
| h Rollout | 0.3 | 0.2 | −0.1 |
| i Maintenance | 0.1 | 0.0 | −0.1 |
| j Retrospective | 0.4 | 0.0 (open) | – |
| Unattributed | – | 0.0 | – |
| Total | 5.8 | 3.6 | −2.2 |

- **Variance**: f- took longer because the scripts are nearly three times the planned size, and three review rounds changed them. g- was short because most cases already ran as `tools/check-plants` in f-, and a rehearsal's waiting time is not active time.

### Scope Changes
- **Additions**:
  - `scrub check`, which scans a copy of GitHub after the push: found necessary by f-'s review
  - a backlog entry for scans that stay on one file system, asked for by the owner
- **Removals**, both the owner's decisions: two broken snapshots and one old backup tag are not scrubbed. They live only in the backup
- **Impact**: about 2,500 lines of scripts and tests, against 900 planned

### Quality Metrics
- **Test Coverage**: every check, refusal, restore case and kill point has at least one case; no percentage, as planned
- **Defect Rate**: the first rehearsals found four faults; the review rounds of f- and g- found 55 points, of which 53 were fixed
- **Performance**: a rehearsal takes 13 to 15 minutes on a quiet machine, 32 at worst, against an hour expected

### Overrides
None. The size line in g- is an estimate error, not a choice.

### Code review that did not happen
- No waivers.
- b-, c- and f- were closed by the agent at the round limit, with 9, 5 and 9 last fixes not reviewed there. The next reviewed phase covered them: c- for b-, d- for c-, g- for f-. Among them were one security finding of c- and two of f-; g-'s security review checked f-'s two by name.
- g- ended with a round without findings, so nothing in it is unreviewed.
- Two findings were declined: one judged generic by the owner, and one that would have lost file permissions. The reasons are in the reports.
- CwF's privacy scanner is not configured yet, so it scanned none of this task's commits. Instead each commit was scanned by hand with the owner's term list, with no findings, and the privacy reviewers read every changeset.
- The owner confirmed that saved review reports stay unedited, as decision 5 says.

## What Went Well
- The original repository was never written to: a comparison before and after the last rehearsal shows no difference.
- Rehearsing the owner's exact command, at the real path, on a full copy.
- The CwF change was specified in c- and made in the CwF project, so this task needed no altered copy of the tool.
- Planted private text showed that the checks can fail, not only pass.

## What Could Be Improved
- The made-up tests all passed while the first rehearsals found four faults. The rehearsals could have started earlier, with `list` alone.
- One verdict was asked of the owner and later revoked, because its effect on the later scans was not thought through first.
- The rule for `check` was changed in two rounds in a row. The first fix left out too much, and said too much.
- The last rehearsal comparison ran while reviewers worked in the same repository, and had to be repeated.

## Key Learnings
### Technical Insights
- `renameat2` with the exchange flag swaps two directories with no moment in between, so a kill leaves either the old or the new `.git`.
- A background job started by a script ignores the interrupt signal, so a test of a signal handler has to use the terminate signal.
- CwF's scanner treats every home path in a bare copy as the owner's. Copies for scanning must not be bare.
- A file reached through a link can look right and still not be the tracked file. Check the parent directories too.

### Process Learnings
- Ask what a verdict hides, not only whether the text is harmless.
- When a review finds a hole in a rule, write down what the rule must still catch before changing it.

### Risk Mitigation Strategies
- The real run refuses unless a rehearsal of the same `main` gave the same new ids. So a result that was not rehearsed cannot be swapped in.
- A single all-or-nothing push names the exact commits to send and the ones GitHub must still have.

## Recommendations
### Process Improvements
- Run a new script on a copy of the real data as soon as its first command works.
- Estimate the restore and the refusals separately from the main path.

### Tool and Technique Recommendations
- A private mount that shows a copy at the real path is worth using again for any one-off change to a whole repository.

### Future Work
- The owner's run, by `h-rollout.md`. Nothing is pushed before it.
- After it: refresh `CLAUDE.md`, which should then describe the privacy check (already in the backlog).
- In the backlog from this task: "Option to keep scans on one filesystem".

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-22
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Review reports: `plan-reviews/` and `changeset-reviews/` in this directory
- Checkpoint commits: the branch `feature/38-scrub-private-text-from-the-history-checkpoints`
