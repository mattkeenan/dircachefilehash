# Stop files without a hash passing as success - Plan
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Baseline Commit**: 03552ad8e1970d4eab220f705d630a70ae529724
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Stop files without a hash passing as success

**Why (intent):** A file that could not be hashed goes into `main.idx` with an empty hash. `update` exits with 0 and says nothing, and `status` then calls the tree clean. Later updates compare metadata only, so the hash stays empty for good. `dupes` takes all such files for copies of each other, and someone who deletes files by its output can lose data. Seen on `main` with two unreadable files of different content and size.
**Explicit request:** "`Files without a hash (Mq7VI6gj…, High): do this next`; make it so". The item it accepts lists this scope:
- "`dupes` skips entries with no hash"
- "`update` hashes entries that have none, and warns when it can't"
- "A lost ssh connection fails the update and leaves `main.idx` alone"
- "Two causes on ssh repositories, from `3n3Tljbg…`: directories recorded as files, and symlinks hashed on the local machine"

**Useful?** Yes. The alternative is to fail the update on any file that cannot be hashed. That is simpler, but one file of another user would then stop every update.
- "`dupes` skips entries with no hash": costs one check for each entry. It is still needed when `update` is right, as existing indices hold such entries.
- "`update` hashes entries that have none, and warns when it can't": costs a new attempt at each unreadable file in every run, which fails at once in the usual case.
- "A lost ssh connection fails the update and leaves `main.idx` alone": costs a way to tell a lost connection from a file that cannot be read. The alternative, a warning for each remaining file, throws good hashes away.
- "Two causes on ssh repositories": without them, every update of an ssh repository with a directory or a symlink would warn, and try again, for ever.

**Existing code touched:** `pkg/hash_pool.go`, `pkg/comparison_sink.go`, `pkg/binary_entry_interface.go` (`needsHash`), both pipelines, `pkg/update.go`, `pkg/status.go`, `pkg/dupes.go`, the ssh side (`pkg/walker_wire.go`, `pkg/wire_client.go`, `pkg/wire_client_shell.go`), and what `status` and `update` print.

**Out of scope:** the rest of `3n3Tljbg…` (`--ignore`, `.dcfh`, `--symlinks` and invalid UTF-8 over ssh), and `ZYE-pxCI…` (a file named `-`).

## Success Criteria
- [x] Files that have no hash are never reported as duplicates of each other
- [x] A file whose hash is missing gets one from the next run that can read it, without a change to the file
- [x] Whoever runs `update` or `status` is told which files could not be hashed
- [x] When the connection to an ssh repository is lost, the update fails and `main.idx` stays as it was
- [x] An update of an ssh repository records no directories, and records symlinks with the hash that a local update gives them

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.2 h · c Design: 0.2 h · d Implementation plan: 0.1 h
- e Testing plan: 0.1 h · f Implementation: 0.4 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 1.3 h
**Complexity**: Medium
**Dependencies**: Task 43, which is merged

## Major Milestones
1. **Faults reproduced**: a failing test for each success criterion
2. **Local repository right**: `update`, `status` and `dupes`
3. **ssh right**: lost connection, directories and symlinks, for `dcfh remote` and shell mode
4. **Nothing else moved**: the whole test suite passes with the race detector

## Risk Assessment
### High Priority Risks
- **A good hash is lost**: a file that had a hash is changed and then cannot be read, and its old record is overwritten with nothing.
  - **Mitigation**: decide in b- what the index holds then, and test it.
- **A lost connection is taken for an unreadable file, or the reverse**: the first keeps the fault, the second lets one file stop every update.
  - **Mitigation**: a requirement that says which failures belong to one file; all others count as a lost connection. Tests of both, for both kinds of remote side.

### Medium Priority Risks
- **`status` no longer agrees with `update`**: a file without a hash can look clean, changed or unknown.
  - **Mitigation**: b- settles one answer for `status`, `diff` and `update`.
- **Existing ssh indices hold directories**, which the first update after this change drops.
  - **Mitigation**: decide in b- whether they are reported as deleted, and test it.

## Dependencies
- None

## Constraints
- No change to the index format
- `main.idx` is replaced only on success
- No new field that an older `dcfh remote` would have to send
- `status` and `diff` give the same output, byte for byte

## Open Decisions
- What does `main.idx` hold for a file that could not be hashed: no entry, an entry without a hash, or the old entry if there is one?
- How do `status` and `diff` show a file that has no hash on one side, or on both?
- Which failures belong to one file, and which to the connection?
- What does `status` do when the connection is lost: fail, or keep what it has hashed so far?
- Where does the warning appear, with and without `--json`, and does the exit code change? Task 43 set a pattern for places that could not be read.
- Do other readers of the hash (`dcfhfind`, snapshots, `dcfhfix`) treat an empty one wrongly?
- Are the directories in an existing ssh index reported as deleted when they are dropped?

## Decomposition Check
One signal: the ssh side could be a second task, but `update` would then warn about every remote directory and symlink until it is done.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No, one: an empty hash is not a hash
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes: local first, then ssh, within this task

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All five criteria are met, on ssh with a stand-in for the connection on the same machine. The measured time is in j-.

## Lessons Learned
The risk that a lost connection is taken for an unreadable file was named here, and still came back in f- in a form nobody had listed.
