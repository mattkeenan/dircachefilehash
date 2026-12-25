# Make dcfh --dry-run update leave main.idx alone - Testing Plan
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Make dcfh --dry-run update leave main.idx alone.

## Test Strategy
### Test Levels
- **Unit and integration tests**: `pkg/update_dry_run_test.go`, on `Apply` with real folders, and on `drainRetired`
- **Command tests**: `cmd/dcfh/update_dry_run_cli_test.go`, with the built tool
- **System test**: a script with the built tool and the tool of `main`, for what only the whole tool shows

### Test Coverage Targets
- Each branch that this task adds or changes is run by a test
- The present tests pass unchanged

## Test Cases
"Unchanged" means: the meta dir has the same files with the same bytes. "Foretells" means: the lists of the dry run are exactly the paths whose entries differ in any byte, or are there on one side only, between `main.idx` before and after the same real update.

### Functional Test Cases
- **TC-1** (AC1, AC2): an update of everything and one of a folder
  - **Given**: files added, changed, deleted, changed in mode alone, one with an entry that can no longer be read, a new one that cannot be read, and one that did not change, inside the folder and outside it; `main.idx` sound
  - **When**: a dry run, then the real update
  - **Then**: unchanged after the dry run; it foretells the update; the totals and the warnings about files are those of the update
- **TC-2** (AC1, AC3): TC-1 with each of a sound, a damaged and a missing `cache.idx`. Only a damaged one, with a path, gives the warning that the update would drop it
- **TC-3** (AC1, AC3): TC-1 and TC-2 with a damaged and with a missing `main.idx`. A damaged one gives the warning that every file counts as new or, with a path, the error of the update; a missing one stays missing
- **TC-4** (AC3): a path that names nothing and one outside the repository, with and without `main.idx`: the error of the update, unchanged
- **TC-5** (AC3): a root that cannot be read: an error, unchanged
- **TC-6** (AC1): a meta dir that cannot be written, with and without an `ignore` file: the dry run works
- **TC-7** (AC8): a cancelled dry run: an error, unchanged
- **TC-8** (AC3): `drainRetired` with the check of the size: an entry that is too large is an error, the largest one counts
- **TC-9** (b-, Trade-offs): an update after a dry run hashes the changed file again, and its `main.idx` is right
- **TC-10** (AC1, AC2): each kind of remote repository: unchanged, and foretells the update
- **TC-11** (AC1, AC4): the output for people, whole: the option before and after `update` and with `--interactive-tree`; a name with an escape character; without a change
- **TC-12** (AC5): the JSON: the four keys, the message, the totals of the update after it, the real name of the file, empty lists as `[]`; a real update has none of the four keys
- **TC-13** (AC6): the help on `--dry-run` and on the hashes
- **TC-14** (AC7): the whole suite with `-race`; `git diff` shows no change to a present test file, except that the helper `cloneCollector` and its calls are gone, as the collector itself copies the deleted paths

- **TC-16** (AC1): no `ignore` file, and one that is a symlink to nothing: the dry run works and creates neither the file nor the target. A new repository has the file
- **TC-17** (b-, Constraints): the lists of the result are right after the repository is closed

### Non-Functional Test Cases
- **TC-15** (AC1 to AC5, AC8): the system script. TC-1 to TC-6 with the built tool, with a time changed alone, the inodes and times of the meta dir compared as well; the real update against the tool of `main`; a run that is ended by a signal while it hashes
- **Security**: the escape character of TC-11
- **Performance**: no test. A real update has the same steps

## Test Environment
### Setup Requirements
- `t.TempDir()` for all files; no network, no database
- Present helpers: `baseRepo`, `entriesOf`, `folderState`, `assertFolder`, `unreadSide`, `recordHashes`, `newCLIRepo`
- Tests with files that cannot be read are skipped for root

### Automation
- `go test`, run by the pre-commit hook and by CI
- The system script stays in the scratch folder of the task; its result goes into g-

## Validation Criteria
- [ ] TC-1 to TC-17 pass
- [ ] TC-1 to TC-3, TC-11, TC-12 and TC-16 fail on the code before the change
- [ ] `make lint` is clean

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases run and pass. TC-17 came out of the review of f-.

## Lessons Learned
Compare the whole meta dir, not only the file the task is about.
