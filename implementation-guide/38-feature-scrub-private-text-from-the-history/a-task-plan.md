# Scrub private text from the history - Plan
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Baseline Commit**: c43a68570ad2cefa932bdd6d98c4d0b452f9c57f
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, h-rollout.md, i-maintenance.md, j-retrospective.md

## Goal
Prepare and prove, in clones, a procedure that scrubs private text from the history, and leave the owner one script to run on the real repository after this task is merged.

**Why (intent):** the history holds private terms and local paths. Some are already on GitHub, and eight unpushed commits on `main` would publish more. Nothing is pushed until this is done.
**Explicit request:** a "scrub the history" feature task; "done the scrub test in a clone to check the procedure will work correctly then run the actual scrub script after the 'scrub the history' task is finished"; use the same privacy settings as the CwF project.
**Useful?** Yes. Without it, either private text is published or `main` can never be pushed. A hand-made rewrite without a rehearsal could lose history.
- "scrub test in a clone": the cost is some hours of rehearsal; the alternative is to find faults on the only copy.
- "actual scrub script after the task is finished": running it last means it also covers this task's own commits.
- "same privacy settings": no cost. The term list and rules are already user-wide; the config block is three lines.

**Existing code touched:** no Go code. One script and its instructions in this task's directory; `BACKLOG.md` and `CHANGELOG.md` at the end.

## What the history holds
Measured on 2026-12-20 with `cwf-privgrep history` over every ref. Findings are described, never quoted.

- 103,079 findings in 392 files' versions, but only about 35 distinct texts.
- 101,850 are in one trace log, and most of the rest of the bulk is in seven compiled or index files. All eight are only on old local branches; `main` never had them.
- Some of it is already public. A push can replace most of that, but not every published copy.
- 62 local branches and 11 tags share `main`'s history and never held the large files. 46 branches, 38 tags and the stashes come from an older, separate history that does hold them.
- The current tree has 127 findings, most of them in task documents.
- 312 commits on the current branch, 1,719 over all refs; 113 branches, 55 tags, 3 stashes, 8 kept snapshots, 2 extra worktrees.

## Success Criteria
- [x] In the rehearsal copy, a full scan of everything that will be kept in use finds no private text outside the findings the owner judged generic
- [x] The same check fails when private text is planted in a file, a message, a file name and a ref name
- [x] The rewritten `main` has the same commits in the same order, with the same authors and dates, and its files differ only where private text was replaced
- [x] The rewritten project builds, passes its tests and passes CwF's own validation
- [x] The exact script the owner will run has been rehearsed from start to finish on a full copy, including going back to the original
- [x] No document or script in this task holds private text

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.3 h · b Requirements: 0.5 h · c Design: 0.7 h · d Implementation plan: 0.6 h
- e Testing plan: 0.4 h · f Implementation: 1.5 h · g Testing: 1 h · h Rollout: 0.3 h
- i Maintenance: 0.1 h · j Retrospective: 0.4 h · **Total**: 5.8 h
**Complexity**: High
**Dependencies**: the CwF v2.0.328 scrub tool and scanner; the owner's term list; the owner's verdict on ambiguous findings

## Major Milestones
1. **Scope settled**: the owner has decided what is rewritten, what is archived and what is pushed
2. **Findings settled**: each distinct ambiguous text is judged generic or private
3. **Scrub proven**: a rehearsal passes its checks, and the checks catch planted leaks
4. **Script rehearsed**: the owner's script has run from start to finish on a full copy

## Risk Assessment
### High Priority Risks
- **History or work is lost**: branches, stashes or worktrees do not survive the swap
  - **Mitigation**: the original repository is never written to; it is kept whole as the backup; every ref is counted before and after
- **Private text survives**: the scrub tool leaves binary files unchanged, and the scanner knows only its rules and the listed terms
  - **Mitigation**: treat the flagged binaries separately; list every host, account and email address in the history for the owner to check
- **Private text stays public**: some published copies outlive a force-push
  - **Mitigation**: tell the owner privately what remains, where, and what can be done about it

### Medium Priority Risks
- **A false match is rewritten**: for example inside a `go.sum` checksum, which would break the build
  - **Mitigation**: compare the files before and after, and run the build and tests on the result
- **CwF rejects the new history**: review seals name commits whose ids change
  - **Mitigation**: run CwF's validation and start a trial task on the rehearsal copy; record any waiver the owner must make
- **The run is too slow to rehearse**: one scan takes about five minutes today
  - **Mitigation**: measure early; most of that cost is the eight large files

## Dependencies
- `cwf-history-scrub` and `cwf-privgrep`, as shipped with CwF v2.0.328
- Two new options in `cwf-history-scrub`, one for identity lines and one that limits the run to named refs, specified in c- and made by the owner in the CwF project. The real run and the full rehearsal wait for them; the rest of the task does not
- The owner: scope decisions, verdicts on findings, the real run and the push

## Constraints
- The real scrub, any force-push and any change to the privacy trust files are the owner's acts
- The original repository is not rewritten in place, and no branch is deleted from the backup
- Private text is described, never quoted, in anything committed
- Nothing is pushed before the scrub

## Open Decisions
- Is the history already on GitHub rewritten and force-pushed, or only the unpushed commits?
- Which refs are scrubbed and stay in use: all of them, or only `main`, its tags and recent task branches, with the rest kept in the untouched backup?
- What happens to the eight large files on old branches that the scrub tool cannot clean?
- How does the scrubbed copy take the place of the working repository, and how are the stashes and worktrees carried over?
- When is the commit-time privacy check switched on: by the script, or in a follow-up?
- Does this task close the backlog entry "Enable the privacy gate"?

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No: scan, scrub and swap are one procedure
- [x] **Risk**: Are there high-risk components that need isolation? Yes, but the rehearsal clones isolate them
- [ ] **Independence**: Can parts be worked on separately? No: each step needs the one before

One signal, so no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan 38
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All six criteria are met on a full copy of the real repository; g- has the results. The real run is still to come, after the merge, as the request says.

## Lessons Learned
Scope questions about history (which refs, which tags, what is pushed) decide the whole design. Settling them with the owner before c- saved a redesign.
