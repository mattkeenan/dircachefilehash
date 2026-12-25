# Add --warnings-as-errors to dcfhfix - Plan
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Baseline Commit**: b9d6ffc97d071ebfeeff83b83fa19b13d47ed288
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, h-rollout.md, i-maintenance.md, j-retrospective.md

## Goal
Add --warnings-as-errors to dcfhfix

**Why (intent):** `dcfhfix` leaves out what it cannot read when it writes a damaged index anew. It warns and goes on, as Unix tools do. A user who does not want that needs a way to stop it before anything is written, as with the flag of a compiler.
**Explicit request:** "just do the task now with the `--warnings-as-errors` feature and retire `TecwlB9cSMWOtfHO6xmmjw` while you're a it"
**Useful?** Yes: a script, or a careful user, can then rely on the exit status. The cost is one option and one check.
- "the `--warnings-as-errors` feature": the alternative is to compare the number of entries before and after by hand, which is what `cmd/dcfhfix/DESIGN.md` says now.
- "retire `TecwlB9cSMWOtfHO6xmmjw`": it is done since Task 28; leaving it in the backlog costs a reader's time.
**Existing code touched:** `pkg/fix_run.go`, `pkg/fix_options.go`, `pkg/fix_entry_workflow.go`, `cmd/dcfhfix/main.go`, `cmd/dcfhfix/DESIGN.md`

What was agreed with the owner: the default stays as it is; with the option a command stops before it writes, index and backup stack untouched, with a non-zero exit status; the error is printed with `-q` too, and there is no `-qq`; with `--dry-run` the option shows whether a repair would drop anything.

## Success Criteria
- [x] With `--warnings-as-errors`, a command that would drop unreadable entries fails, and index, folder and backup stack are as before
- [x] The same command with `--dry-run` fails too, and succeeds on a sound index
- [x] The error is printed with `-q`
- [x] Without the option, every command writes the same index as before; b- lists what else changes
- [x] Help and `cmd/dcfhfix/DESIGN.md` describe the option
- [x] `TecwlB9cSMWOtfHO6xmmjw` is retired as done by Task 28

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: 0.1 h · d Implementation plan: 0.1 h
- e Testing plan: 0.1 h · f Implementation: 0.1 h · g Testing: 0.1 h · h Rollout: 0.0 h
- i Maintenance: 0.0 h · j Retrospective: 0.1 h · **Total**: 0.8 h
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Failing tests**: the option is unknown, and the library writes a shortened index
2. **Option**: the tests pass, and the commands without the option behave as before
3. **Texts**: help, design document and backlog agree with the code

## Risk Assessment
### High Priority Risks
- **The check comes too late**: a backup or a `.pre-fix` file is left behind although the command was refused
  - **Mitigation**: compare the whole `.dcfh` folder before and after in the tests

### Medium Priority Risks
- **The default changes by accident**: the same code serves commands with and without the option
  - **Mitigation**: keep the present tests unchanged, and test the default on a damaged index too

## Dependencies
- None

## Constraints
- `dcfhfix` only; `dcfh` and `dcfhfind` do not get the option
- No `-qq`

## Open Decisions
- Which warnings count? `dcfhfix` prints two kinds: about entries that it cannot read, and about `--edit-in-place`.
- Does the walk stop at the first unreadable entry, or go on and report all of them?
- `entry append` makes its backup before it reads the index. How is that avoided?
- `--dry-run` does not read the index now. Does it with the option?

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
All success criteria met. See j-retrospective.md.

## Lessons Learned
The request came out of the owner's doubt about a planned refusal by default. The option is the smaller change, and it leaves the default to those who rely on it.
