# Stop update accepting paths it cannot use - Plan
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
- **Baseline Commit**: b802443f438be6910681318ae4b0a28720480181
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Stop update accepting paths it cannot use

**Why (intent):** `update` reports success for a path that it did nothing with, so the user believes that a file is recorded when it is not. Tried on `main`:
- `dcfh update nothere` reports success, although nothing has that name.
- `cd in; dcfh update a.txt` looks for `a.txt` at the root of the repository and reports success; `status` still names `in/a.txt` as modified.
- `cd in; dcfh update ../in/a.txt` is refused as outside the repository.

**Explicit request:** "`I suggest "update accepts path arguments that it cannot use" (JrU1x-sq…, Medium).`; go ahead and do this". The proposal that this answers:
- "The fix would read relative paths from the current directory, as git does"
- "and refuse a path that names nothing on disk or in the index"

**Useful?** Yes. The alternative is to leave a command that can report success for a mistyped name.
- "The fix would read relative paths from the current directory, as git does": a script that runs `dcfh update` in a subdirectory with paths from the root gets an error, or updates another file if the name exists in both places. The owner was told this before approving.
- "and refuse a path that names nothing on disk or in the index": repeating `dcfh update gone.txt` after its entry is dropped becomes an error, as it is with `git add`.

**Existing code touched:** `cmd/dcfh/update.go` (arguments and help), `cmd/dcfh/dupes.go` (has its own resolution of paths), `pkg/update.go`, perhaps `pkg/walker_wire.go`, and tests.

**Out of scope:** a path that is on disk but that no scan records (ignored, inside `.dcfh`, or behind a symlink that is not followed) is accepted as before. So are the path arguments of `dcfhfind` and `dcfhfix`.

## Success Criteria
- [ ] In a subdirectory of a local repository, `dcfh update <name>` updates the file of that name in that directory
- [ ] `dcfh update <name>` fails and names the argument if nothing on disk or in `main.idx` has that name, on a local and on an ssh repository
- [ ] A refused run changes no index and hashes no file, whatever other paths are given
- [ ] `dcfh update <name>` still drops the entry of a file that is gone from disk
- [ ] Run from the root of the repository, paths that name something give the same index as before

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: 0.1 h · d Implementation plan: 0.1 h
- e Testing plan: 0.05 h · f Implementation: 0.1 h · g Testing: 0.05 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.7 h
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Faults reproduced**: failing tests for the subdirectory and for the unknown name
2. **Fixed**: the tests pass on a local repository and on both kinds of ssh repository
3. **Nothing else moved**: the whole test suite passes with the race detector

## Risk Assessment
### High Priority Risks
- **A path that names something is refused**: a file that cannot be read, a deleted file, an empty directory, or a current directory reached through a symlink.
  - **Mitigation**: b- lists each case with its result, and each gets a test.

### Medium Priority Risks
- **A wrong path is only noticed after long hashing**, and the work is lost.
  - **Mitigation**: a success criterion rules it out.
- **An ssh repository has no current directory**, and its files cannot be looked up from here.
  - **Mitigation**: settle both in b- and c-; test both kinds of ssh repository.

## Dependencies
- None

## Constraints
- `main.idx` is replaced only on success
- No new request to the remote side, so that older remote programs keep working

## Open Decisions
- What is a relative path relative to on an ssh repository, and on a local one when the current directory is outside it (`--meta-dir`)?
- Where are the arguments resolved: in the command, or in the library, whose callers have no current directory?
- How is a name looked up on an ssh repository, where only the scan reply tells what exists?
- Does `dupes` share the resolution of paths?
- Which form of the path do the messages and the JSON output show?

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
All five success criteria are met

## Lessons Learned
None
