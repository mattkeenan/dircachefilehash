# Update docs for changes since last release - Plan
**Task**: 52 (chore)

## Task Reference
- **Tracker ID**: internal-52
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/52-update-docs-for-changes-since-last-release
- **Baseline Commit**: 0f7970fa160e3f23b596240b84497d0371667192
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Update docs for changes since last release

**Why (intent):** People and AI agents act on the docs. Tasks 48 to 51 changed what `dcfh --dry-run` and `dcfhfix` do; each task corrected the lines it knew of, and nobody has compared the docs as a whole with the code since.
**Explicit request:** "do a chore task to assess what has changed since the last public release and/or last global doc update and update our docs to match the current functionality"
**Useful?** Yes, at the cost of one more pass over the current docs. The alternative is to publish Tasks 41 to 51 with docs checked only up to Task 46.
- "assess what has changed since the last public release and/or last global doc update": the cost is reading four task diffs. Without it the update has no list to work from.
- "update our docs to match the current functionality": without this the task produces only a list.
**Existing code touched:** none; docs only. A code fault found on the way becomes a backlog entry.

**Baselines:** the last public release is `v0.13.40` (`a4c2afba`), where `origin/main` stands. The last global doc update, Task 47, checked the docs against `4d677099` (Task 46). So Tasks 41 to 46 are unreleased but checked; Tasks 48 to 51 are neither.

## Success Criteria
- [x] Each change since `v0.13.40` that a user or a contributor can see is listed with the docs it affects, or "none"
- [x] No current doc contradicts the behaviour of the code or of the built tools
- [x] Every function, file, command, option and config key that a current doc names exists, or the doc says it is gone
- [x] The docs index states the commit and date of this check
- [x] Historical docs and past records keep their text

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: n/a · d Implementation plan: 0.2 h
- e Testing plan: 0.1 h · f Implementation: 0.2 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.9 h
**Complexity**: Low
**Dependencies**: Task 51 on `main` (it is, `0f7970fa`)

## Major Milestones
1. **Change list**: what changed since `v0.13.40`, and what of it Task 47 already covered
2. **Findings**: each out-of-date statement, with the code that contradicts it
3. **Docs corrected**: and checked against the code and the built tools

## Risk Assessment
### High Priority Risks
- **A correction is itself wrong**: a statement taken from a changelog entry misleads as the old one did
  - **Mitigation**: check each new statement against the source or a run of the tool

### Medium Priority Risks
- **Task 47 missed something**: its result is taken as the baseline for Tasks 41 to 46
  - **Mitigation**: check every name in the current docs, and run every command that they name; the list for Tasks 41 to 46 is not repeated
- **The docs grow**: detail that the help texts already give is repeated
  - **Mitigation**: correct or delete before adding

## Dependencies
- None outside the repository

## Constraints
- `BACKLOG.md` and `CHANGELOG.md` change only through `backlog-manager`
- British spelling; short plain text
- `CLAUDE.md` is loaded into every session, so it must not grow without need
- Wrong help texts and comments in Go files stay with their backlog entry (`5qZX3O8MfIiFTYjstO8gYw`)

## Open Decisions
- How are the names in the docs checked against the code, in a way that g- can repeat?
- Does the behaviour of a dry run belong in `docs/ARCHITECTURE.md`, or only in the README and the help?

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No, no code changes
- [ ] **Independence**: Can parts be worked on separately? No, they share the change list

No signal; no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All five criteria are met. Three docs changed.

## Lessons Learned
The estimate of 0.9 h was too high: the tasks since the last check had mostly corrected their docs themselves.
