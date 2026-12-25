# Stop dcfhfix entry edit removing the entry - Testing Plan
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Stop dcfhfix entry edit removing the entry.

## Test Strategy
### Test Levels
- **Unit Tests**: `pkg/fix_entry_edit_test.go`, on `ApplyFieldFix`, the walk and `RunFix`
- **Command Tests**: `cmd/dcfhfix/entry_edit_test.go`, on `dispatchCommand` with a real index file
- **System Tests**: a script with the built tools, for the exit status and the whole `.dcfh` folder

### Test Coverage Targets
- Each branch that this task adds or changes is run by a test
- The present tests pass unchanged

## Test Cases
"Unchanged" means: the folder has the same files with the same bytes, `.pre-fix` files and backups included.

### Functional Test Cases
- **TC-1** (AC1): refused fields
  - **Given**: an index with two entries, in a `.dcfh` folder, backups on
  - **When**: `entry edit` of `dev`, `ino`, `hash`, `hash_type`, `path`, `size`, `json`, an unknown name and a name with a control character; by the command, by the command with `--dry-run`, and by `RunFix`
  - **Then**: an error that names the field, for the first four also `remove` and `append`; the control character is escaped; the folder is unchanged
- **TC-2** (AC1): a refused edit in a request
  - **Given**: as TC-1
  - **When**: `RunFix` with a valid edit first and a refused one second
  - **Then**: an error, 0 repairs, the folder is unchanged
- **TC-3** (AC2): editable fields
  - **Given**: as TC-1
  - **When**: each of the seven fields is edited on one entry
  - **Then**: that field has the new value; the other fields and the other entry are as before
- **TC-4** (AC3): refused values
  - **Given**: as TC-1
  - **When**: each of the seven fields gets a value that its parser refuses, one with a control character for `flag_is_deleted`; by the command and by `RunFix`
  - **Then**: an error that names the field, the control character escaped; the folder is unchanged
- **TC-5** (AC3a): the walk
  - **Given**: an index with two entries
  - **When**: `collectForEdit` gets a field that it does not know and a path that matches
  - **Then**: an error and no entries; 0 discarded
- **TC-6** (AC4): no match
  - **Given**: a sound index; one with an entry that cannot be read; one with 101 of them
  - **When**: `entry edit` and `entry remove` of a path that is not there, by the command and by `RunFix`
  - **Then**: the command fails and, but for the third index, says that the index was not changed; `RunFix` gives 0 repairs, 0 discarded and no error, for the third index "too many unfixable entries"; the folder is unchanged
- **TC-6a**: a match before more than 100 entries that cannot be read
  - **When**: `RunFix` with `entry edit` and `entry remove` of that match
  - **Then**: "too many unfixable entries", 0 repairs, 101 discarded; the folder is unchanged
- **TC-7** (AC4): `fixes pop` after a miss
  - **Given**: an index after one edit
  - **When**: an edit without a match, then `fixes pop`
  - **Then**: the index is the one before the first edit
- **TC-8** (AC5): a match
  - **Given**: as TC-1
  - **When**: `entry edit` and `entry remove` with a matching path
  - **Then**: one backup, equal to the index before
- **TC-9** (AC5): failures
  - **Given**: a file where the backup folder should be; a folder with the name of the temporary index
  - **When**: `entry edit` with a matching path
  - **Then**: an error, and the index has the same bytes
- **TC-10** (AC6): texts
  - **When**: both help screens are printed, and `DESIGN.md` is read
  - **Then**: the help screens name the seven fields and none of the refused ones as one to edit; `DESIGN.md` is read by eye against AC6
- **TC-11** (AC7): the whole suite with `-race`, and `git diff` shows no change to a present test file

### Non-Functional Test Cases
- **TC-12** (AC8, security): a `.dcfh/fixes` that is a link to a folder outside the write root; `RunFix` with that root, backups on and a matching path. An error; the index and the outer folder are unchanged
- **Performance**: no test. The number of reads is the same by the code

## Test Environment
### Setup Requirements
- `t.TempDir()` for all files; no network, no database
- The helpers `buildSubject`, `buildCorruptSubject`, `writeFixtureIndex` and `optsWith`

### Automation
- `go test`, run by the pre-commit hook and by CI
- The system test is a script in the scratch folder of the task; its result goes into g-

## Validation Criteria
- [ ] TC-1 to TC-12 pass
- [ ] TC-1, TC-2, TC-4, TC-5 and TC-6 fail on the code before the change
- [ ] `make lint` is clean

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases run and pass.

## Lessons Learned
Comparing the whole folder finds stray backups that a look at the index misses.
