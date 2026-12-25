# Bring the docs up to date with the code - Plan
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Baseline Commit**: 4d677099aee1e0be429cc4f6ccefc1874bac9798
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Bring the docs up to date with the code

**Why (intent):** People and AI agents act on the docs. `CLAUDE.md` alone names at least three functions that do not exist, and shows `dcfhfix` syntax the tool no longer has.
**Explicit request:** "start a chore task to identify the code that has changed since the last doc update then from that list of changes search through the docs to find anything out of date and update it"
**Useful?** Yes, at the cost of a review of about 2,000 lines of current docs. The alternative, fixing lines as they are noticed, left the errors above in place through several tasks that edited the same file.
- "identify the code that has changed since the last doc update": the cost is reading a diff of 156 files; without it the search has no list to work from and depends on what a reader happens to notice.
- "from that list of changes search through the docs to find anything out of date": the alternative is reading each doc against the whole code, which is slower and misses what the docs leave out.
- "and update it": without this the task produces only a list.
**Existing code touched:** none; docs only. A code fault found on the way becomes a backlog entry.

## Success Criteria
- [x] The code changes since the last full docs review (`35718304`, Task 17, 2026-06-10) are listed, and each is marked with the docs it affects or "none"
- [x] Every function, file, command, flag and config key that a current doc names exists in the code, or the doc says it is gone
- [x] Every command example in a current doc is accepted by the built tools
- [x] Changes a user can see since Task 17 are described where the docs cover that subject
- [x] Historical docs and past records keep their text

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.2 h · c Design: n/a · d Implementation plan: 0.4 h
- e Testing plan: 0.1 h · f Implementation: 0.8 h · g Testing: 0.2 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.2 h · **Total**: 2.0 h
**Complexity**: Medium
**Dependencies**: Task 46 on `main` (it is, `4d677099`)

## Major Milestones
1. **Change list**: what changed in the code since `35718304`
2. **Findings**: each out-of-date statement in the docs, with the code that contradicts it
3. **Docs corrected**: and checked against the code and the built tools

## Risk Assessment
### High Priority Risks
- **A correction is itself wrong**: a new statement written from memory or from a task's notes misleads as the old one did
  - **Mitigation**: check each new statement against the source or a run of the tool

### Medium Priority Risks
- **Errors older than the baseline are missed**: the change list starts at Task 17, but some wrong names may be older
  - **Mitigation**: check every name in the current docs, not only the ones in the change list
- **The docs grow**: describing every internal change adds text that goes stale next
  - **Mitigation**: correct or delete before adding; add only what a reader of that doc needs

## Dependencies
- None outside the repository

## Constraints
- `BACKLOG.md` and `CHANGELOG.md` change only through `backlog-manager`
- British spelling; short plain text
- `CLAUDE.md` is loaded into every session, so it must not grow without need

## Open Decisions
- Which docs count as current, and which keep their text as records?
- How are the names in the docs checked against the code so that the check can be repeated in g-?
- Do sections of `CLAUDE.md` that duplicate `docs/ARCHITECTURE.md` get corrected in place or replaced by a link?

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No, one concern over several files
- [ ] **Risk**: Are there high-risk components that need isolation? No, no code changes
- [x] **Independence**: Can parts be worked on separately? Yes, per doc, but they share the change list

One signal; no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All success criteria met in 0.6 active hours, against an estimate of 2.0.

## Lessons Learned
The check of every name, not only of the changed ones, was needed: some errors were older than the baseline.
