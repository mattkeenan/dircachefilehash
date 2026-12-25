# Stop dcfhfix entry edit removing the entry - Plan
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
- **Baseline Commit**: 0531344abedbaab5465b8ace9defdd8321541a28
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Stop dcfhfix entry edit removing the entry

**Why (intent):** `dcfhfix` is a repair tool. An edit that it cannot make must not delete the entry it was asked to change, and with names piped in from `dcfhfind` it deletes every selected entry.
**Explicit request:** "High, loses data: dcfhfix … entry edit of dev, ino, hash or hash_type removes the entry instead of changing it (d11ORcBn…).; ok, please do this"
**Useful?** Yes: without it, a documented command loses data, and the only guard is a warning in `cmd/dcfhfix/DESIGN.md`. The cost is a small change in `pkg/` and `cmd/dcfhfix/`.
- "entry edit of dev, ino, hash or hash_type removes the entry instead of changing it (d11ORcBn…)": the alternative is to leave the warning in the docs, which nobody reads before piping a list of files into the command. The backlog entry also covers the help text, and a command whose paths match nothing: it writes the index and a backup all the same.
**Existing code touched:** `pkg/fix_run.go`, `pkg/fix_entry_workflow.go`, `pkg/fix_validated_entry.go`, `cmd/dcfhfix/main.go`, `cmd/dcfhfix/DESIGN.md`

## Success Criteria
- [ ] After `entry edit` with `dev`, `ino`, `hash` or `hash_type`, the entry is still in the index
- [ ] No failed `entry edit` removes an entry that it was asked to change
- [ ] `entry edit` or `entry remove` with no matching path leaves the index, its folder and the backup stack as they were
- [ ] The help and `cmd/dcfhfix/DESIGN.md` name the fields that can be edited, and no others

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: 0.1 h · d Implementation plan: 0.1 h
- e Testing plan: 0.1 h · f Implementation: 0.3 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 1.0 h
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Failing tests**: the loss is reproduced for all four fields, and for a command without a match
2. **Fix**: the tests pass, and the working edits behave as before
3. **Texts**: help and design document agree with the code

## Risk Assessment
### High Priority Risks
- **A working edit breaks**: the same code serves edit, recovery and conversion of old indices
  - **Mitigation**: keep the existing tests unchanged; test each field that can be edited

### Medium Priority Risks
- **A third list of fields**: the fault came from two lists that disagree
  - **Mitigation**: one list, used by both the command and the library

## Dependencies
- None

## Constraints
- Entries that cannot be read are still dropped by a rewrite. That is `tw79jSmDuZd7503NCT1riw`, which the owner did not ask for here; this task must not make it worse.

## Open Decisions
- Should the four fields be refused, or made to work? The backlog entry allows both.
- Where should the one list of fields live?
- How is a backup avoided when no path matches, while it is still taken before the write?

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All success criteria met. See j-retrospective.md.

## Lessons Learned
The fault was wider than its report: a command without a match also wrote the index and a backup.
