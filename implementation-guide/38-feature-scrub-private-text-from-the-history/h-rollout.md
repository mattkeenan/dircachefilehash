# Scrub private text from the history - Rollout
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Define deployment strategy and rollout plan for Scrub private text from the history.

## Deployment Strategy
### Release Type
- **Strategy**: one local swap by the owner after the merge, then one all-or-nothing push.
- **Rationale**: a history is either scrubbed or not, so it cannot be released by degrees. The steps below stop at each point where going back is still easy; only the push reaches other people.
- **Rollback Plan**: `scrub restore` puts the original back until the push. See [Rollback Plan](#rollback-plan).

### Pre-Deployment Checklist
- [x] Code review completed: every finding of the f- and g- rounds is resolved
- [x] All tests passing: the 15 cases of g-, the Go tests and CwF's validation
- [x] Security review completed, nothing open
- [x] Time measured: 15 to 30 minutes for a rehearsal
- [x] Instructions: this file; the script also writes private notes for the push and the clean-up
- [x] Rollback rehearsed on a full copy of the real repository
- [ ] The owner has checked the private list of refs that `check` leaves out
- [ ] Task 38 is merged to `main`

## Rollout Plan
The owner runs every step, in their own terminal, from the repository's top directory, with `main` checked out. `T` stands for this task's `tools` directory. Close other sessions and editors on the repository first: a file or ref that changes during the run stops it.

Until step 5 is done, do not push, fetch or pull.

### Stage 1: Prepare
Nothing in the repository changes.
1. `T/scrub list`: records GitHub's refs and scans again, now with this task's commits. Read the known-items list if it reports something new.
2. `T/rehearse`: must end with `passed`. It writes the record that the real run asks for. A new commit on `main` makes it out of date.

### Stage 2: Swap
Local only.

3. `T/scrub run`: needs 15 to 30 minutes, then swaps in the scrubbed history. It checks itself, and restores the original if a check fails.
4. Look round before the push: `git log`, a build, the notes in the scrub directory.

### Stage 3: Publish
5. The push command in the notes, first with `--dry-run`. If GitHub has moved since step 1, it refuses everything.
6. `T/scrub check` on a fresh copy of GitHub, as the notes say. It must exit with 0.
7. Delete what the notes list, and only when they say so. The backup is the only place that holds the old branches.

## Monitoring
### Key Metrics
- **Exit code**: 0 done; 1 stopped, the original is in place; 3 needs attention, do not push.
- **Every stop** prints what failed, the state of the repository and the next command.
- **The check after the push** is the measure of success: no private text in anything that a push can change.

### Alerting
None: each step runs once, with the owner present.

## Rollback Plan
### Triggers
- Exit code 3 from `run`.
- Anything missing or wrong at step 4.
- `check` finds private text that no verdict covers.

### Procedure
1. **Before the push**: `T/scrub restore`, or the copy of the script in the scrub directory if the repository is damaged. It can be killed and run again. If it names later work, it stops; `--discard-later-work` goes on, and keeps that work aside.
2. **After the push**: restoring brings back only the local history. Private text that `check` finds needs a restore, a new term, and all the steps again. Do not push the old history back.
3. After a restore, pushes stay blocked. The script says how to remove the block.

## Success Criteria
Proved in the rehearsal, and to be met by the owner's run:
- [ ] `run` exits with 0 and the result is confirmed
- [ ] The push is accepted
- [ ] `check` exits with 0
- [ ] No restore was needed

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The plan is ready. The steps themselves follow the merge, as a- asks, so this file records no result of the real run.

## Lessons Learned
Only the push cannot be taken back, so every check that can come before it does.
