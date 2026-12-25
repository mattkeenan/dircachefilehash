# Stop a long path making main.idx unloadable - Testing Plan
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Stop a long path making main.idx unloadable.

## Test Strategy
### Test Levels
- **Unit**: the limit in each function that judges an entry; the checks of a scan reply
- **Integration**: `update`, `status`, `dcfhfix` and both ssh transports over real trees, with the helpers of Tasks 42 to 44 (`unreadSide`, `openSide`, `editReply`, `entriesOf`, `buildSubject`)
- **System**: the built tools, against the tool as it was before the task

"Long" is a path of 4096 bytes or more, "longest" one of 4095.

### Test Coverage Targets
- Every line that this task adds, apart from error returns that nothing can cause
- Each criterion of b- has a test case

## Test Cases
### Functional Test Cases
- **TC-1** (AC1): files whose paths are 3951, 3952 and as long as the system can open
  - **Given**: a local repository with these and a few short files
  - **When**: `update`, `status`, a change of a long file, `update <path>`, removal of a long file, `dupes`, `dcfhfind` with validation, `diff` with a snapshot
  - **Then**: exit 0 without warnings; clean; reported as modified; recorded; reported as deleted; the long files are shown by each
- **TC-2** (AC2): one function for each check of an entry
  - **Given**: an entry of 4240 bytes and one of 4248
  - **When**: `ValidateEntry`, `NewSafeEntry`, `validateEntryStructure`, `NewValidatedEntry` and the loader judge them
  - **Then**: the first is accepted; the second is refused, with an error about its size
- **TC-3** (AC2): old format
  - **Given**: an index of version 3 with a path of 4095 bytes, and one with 4096
  - **When**: it is loaded, and repaired with `dcfhfix`
  - **Then**: the first loads and is repaired. The second does neither, and the file is unchanged
- **TC-4** (AC3): `dcfhfix` appends a path of 4095, 4096 and 70000 bytes
  - **Then**: the first is there afterwards. The others fail with an error that quotes the path and gives its length; the index is the same, byte for byte, and no other file is left
- **TC-5** (AC4): a file that a local scan cannot open
  - **Given**: a tree made step by step, with a file whose whole path is over 4095 bytes; and a repository that is moved below a deeper directory
  - **When**: `update` and `status`
  - **Then**: one warning; the others are recorded; after the move the old entries are the same, byte for byte, and none is reported as deleted
- **TC-6** (AC5): a reply with long names, through `dcfh remote`
  - **Given**: a long name as a file, as an unread place, and as a directory with a file below it; and a longest name
  - **When**: `update`, `update` of another path, `status`
  - **Then**: a warning for each file and place, none for the directory; no warning for the other path; the rest is recorded, and the longest name too
- **TC-7** (AC5a): a long file name with U+FFFD
  - **Then**: `dcfh remote`: `update` and `status` fail, and `main.idx` stays. Shell mode: only the warning, also with a byte that is not UTF-8. A long directory name with U+FFFD fails in neither
- **TC-8** (AC5b): real trees with a long path, for both transports
  - **Then**: a warning, and the rest is recorded. After a move that makes an old file too long to open, through `dcfh remote`, its entry stays, and `status` does not name it
- **TC-9** (AC6): `dcfhfix` and the longest path
  - **Given**: an index with a longest path among short ones; the same with a damaged entry before it; the same with the longest entry itself damaged. The size field of the damaged entry is intact
  - **When**: another entry is edited, appended and removed
  - **Then**: all entries that are not damaged stay
- **TC-10** (AC7): the index of a tree with short paths, written by the old and by the new tool, is the same but for time and checksum. The index that the old tool wrote at 3952 bytes loads
- **TC-11** (AC8): bad names that are long as well
  - **Given**: not clean, absolute, above the root, NUL byte, repeated, out of order, listed and unread
  - **Then**: each is refused, for files and for places where the reason applies, and `main.idx` stays. An escape sequence in a long name is shown escaped in the warning
- **TC-12** (AC9): the present tests, with only those changed that d- names
- **TC-13**: the fuzz test of a scan reply, with the property in d-. Its seeds hold accepted replies with long names: inside and outside the paths, and a directory with a file below it

### Non-Functional Test Cases
- **TC-14** (AC10): the diff has no new option or kind of message, and no new system call or allocation for a file; the search for the numbers finds one limit and the guard

## Test Environment
### Setup Requirements
- Linux, not as root. Paths over 4095 bytes are made with `unix.Mkdirat` and `unix.Openat`
- The tool as it was before the task, in the scratch directory

### Automation
- `go test -race ./...` in the hook and in CI. TC-10 and TC-14 are done by hand in g-

## Validation Criteria
- [ ] All test cases pass
- [ ] Each new test fails without the change that it is for, where there is one
- [ ] `make lint` finds nothing

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 14 test cases pass

## Lessons Learned
None
