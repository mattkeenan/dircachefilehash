# Stop a long path making main.idx unloadable - Plan
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
- **Baseline Commit**: 17ba155a022ced13232a182eb616a21de50d7288
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Stop a long path making main.idx unloadable

**Why (intent):** `update` accepts a file whose path is 3952 bytes or longer, relative to the repository, and reports success. The index it wrote cannot be loaded: `status` and `update <path>` fail from then on, and `update` without a path starts from nothing, so the old record is lost. One file anywhere in the tree is enough, and whoever may create files there can cause it. Tried on `main`: 3951 bytes work, 3952 do not.
**Explicit request:** "`Next I suggest the long-path fault (h8dKO4dp…): one very long path makes main.idx unloadable while update reports success.`; ok, do this". The backlog entry adds:
- "Decide: raise the limit to what Linux allows, or skip or refuse the file with a message."
- "Whichever it is, the writer should not write an entry that the loader refuses."

**Useful?** Yes. The alternative, doing nothing, leaves a repository that one file can disable.
- "Decide: raise the limit to what Linux allows, or skip or refuse the file with a message": the decision itself costs nothing. Skipping needs a new warning and a place in `status`; raising is a number, but older programs cannot read such an index.
- "the writer should not write an entry that the loader refuses": costs one comparison for each entry written.

**Existing code touched:** `pkg/format` (the limit), `pkg/entry_serialiser.go` (what is written), `pkg/fix_entry_workflow.go` (has its own copy of the limit), and tests.

**Out of scope:** that `update` without a path starts from nothing when `main.idx` does not load, for whatever reason.

## Success Criteria
- [ ] After an `update` that reports success, `main.idx` loads, whatever the length of the paths in the tree
- [ ] A file whose path the system can open is either recorded or named in a message
- [ ] A path too long for the system to open does not stop the rest of the tree from being recorded, and is named in a message
- [ ] No command can replace an index with one that the loader refuses for the size of an entry
- [ ] Indices without such paths stay the same, byte for byte

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: 0.1 h · d Implementation plan: 0.1 h
- e Testing plan: 0.05 h · f Implementation: 0.1 h · g Testing: 0.05 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.7 h
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Fault reproduced**: a failing test at 3952 bytes
2. **Fixed**: the test passes, and the writer checks what it writes
3. **Nothing else moved**: the whole test suite passes with the race detector

## Risk Assessment
### High Priority Risks
- **Another copy of the limit is missed**: one reader accepts what another refuses, so the fault moves to `dcfhfix`, `dcfhfind`, snapshots or the ssh side.
  - **Mitigation**: list every reader and writer in c-, and test a long path through each.

### Medium Priority Risks
- **Older programs**: if longer entries become legal, an older `dcfh` cannot load an index that has one.
  - **Mitigation**: no worse than today, where such an index already cannot be loaded. State it in the changelog.
- **The check stops a whole update** over one file.
  - **Mitigation**: b- settles that no path the system can open runs into it.

## Dependencies
- None

## Constraints
- No new version of the index format
- `main.idx` is replaced only on success
- A damaged size field must still be refused

## Open Decisions
- Raise the limit, or skip or refuse the file?
- If raised, to what, and does every path that Linux can open fit?
- What happens to a path that is too long even so, on a local scan and on an ssh repository?
- Where does the writer check, so that every command that writes an index is covered?

## Decomposition Check
No signal applies.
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
All five success criteria are met. The limit is raised to what Linux opens; a longer path is an unread place, as in Task 43

## Lessons Learned
None
