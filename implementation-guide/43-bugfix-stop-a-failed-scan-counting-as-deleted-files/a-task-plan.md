# Stop a failed scan counting as deleted files - Plan
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
- **Baseline Commit**: 5fb7750a82ac40acd685ef41498a15209084e645
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Stop a failed scan counting as deleted files

**Why (intent):** `main.idx` is the record that every other command trusts. A directory that cannot be read, because of its permissions, a dead mount or a disk error, makes `update` leave out everything below it. It exits with 0 and says nothing. The record of the hashes is then gone, just when a failing disk makes it most useful.
**Explicit request:** "ok, let's make a task for `B2zncaxt_na-alnrACpvZQ`", then "yes, call all the remaining plan wf phases", in answer to a proposal to plan with "keep the old entries and warn" as the working assumption.

**Useful?** Yes. The alternative is to fail the whole update on any unreadable path. That is simpler, but one directory that belongs to another user would then stop every update.
- "`B2zncaxt_na-alnrACpvZQ`": its first half, the walker's error that got lost, was fixed in Task 40 and has tests (`TestFilesystemScanIterator_FailedWalk`, `TestStatusFailedWalk`). What is left is its second half: errors below the start of the scan.
- "keep the old entries and warn": costs a way for the scan to say what it could not read, and for `status` to pass that on.

**Existing code touched:** `pkg/scan.go`, `pkg/scan_symlinks.go`, `pkg/comparison_sink.go`, both pipelines, `pkg/update.go`, `pkg/status.go`, the ssh side (`pkg/wire.go`, `pkg/wire_handler.go`, `pkg/wire_client_shell.go`, `pkg/walker_wire.go`), and what `status` and `update` print.

**Scope, for the owner to see:** ssh repositories are included. The backlog entry names `pkg/scan.go` only, but both remote sides skip unreadable directories in the same way, and Task 42 filed that under this entry.

## Success Criteria
- [x] After an update that could not read part of the tree, `main.idx` still lists what it listed there before, with the same hashes and metadata
- [x] `status` does not report files as deleted when it could not look
- [x] Both commands name what they could not read
- [x] A file or directory that is really gone is still dropped, and still reported as deleted
- [x] All of this holds for a local repository and for both kinds of ssh repository

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.2 h · c Design: 0.3 h · d Implementation plan: 0.2 h
- e Testing plan: 0.1 h · f Implementation: 0.3 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 1.4 h
**Complexity**: Medium
**Dependencies**: Task 42, which is merged

## Major Milestones
1. **Fault reproduced**: a failing test for the local scan and for each remote side
2. **Local repository right**: `update` and `status` keep and warn
3. **ssh right**: the same, for `dcfh remote` and shell mode
4. **Nothing else moved**: the whole test suite passes with the race detector

## Risk Assessment
### High Priority Risks
- **Files that are gone are kept for ever**: an error that does mean "gone" is taken for "could not look".
  - **Mitigation**: a requirement that lists which errors mean "gone", and tests of each.
- **The comparison learns too late that a directory was not read**, and has dropped its entries by then. The scan and the comparison run at the same time.
  - **Mitigation**: the design must say why the order is safe, and the tests run with the race detector.

### Medium Priority Risks
- **Older `dcfh` on the remote side** does not say what it could not read.
  - **Mitigation**: decide in b- what the local side does then, and test it.
- **Shell mode reads error text** that differs between systems.
  - **Mitigation**: prefer something other than text; where it cannot be told, fail instead of guessing.

## Dependencies
- None

## Constraints
- No change to the index format
- `main.idx` holds no deleted entries, and is replaced only on success
- The scan stays streamed: no second walk, and no in-memory copy of the tree
- `status` and `diff` give the same output, byte for byte

## Open Decisions
- Which errors mean "gone", and which "could not look"?
- What happens when the root itself cannot be read: warn, or fail?
- What does `status` do with changes that an earlier `status` cached below a directory that it now cannot read?
- How does the scan tell the comparison what it could not read, in time?
- How does each remote side report it, and what does the local side do with an older `dcfh remote` that does not?
- Where does the warning appear for `status` and `diff`, with and without `--json`, and does the exit code change?

## Decomposition Check
One signal at most: the ssh side could be a second task, but it needs the same keeping and warning, and would otherwise go on losing files.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes: local first, then ssh, within this task

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All five criteria are met, for the last one with a stand-in for ssh on the same machine. 1.1 active hours were measured against 1.4 estimated; the size was about double the plan.

## Lessons Learned
Naming the two high risks here made b- and c- settle them before any code.
