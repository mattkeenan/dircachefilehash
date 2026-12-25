# Stop update accepting paths it cannot use - Testing Plan
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Stop update accepting paths it cannot use.

## Test Strategy
### Test Levels
- **Integration**: `Apply` on a local repository and through both ssh transports, over real trees, with the helpers of Task 42 (`openSide`, `entriesOf`, `snapMeta`, `recordHashes`, `corruptAt`). "All kinds" below means these three
- **System**: the built tool, run in different directories. For an ssh repository a script named `ssh` in `PATH` runs the remote command on this machine

"Refused" means: an error, no file hashed, and each file in the meta directory the same as before, byte for byte.

### Test Coverage Targets
- Every line that this task adds, apart from error returns that nothing can cause
- Each criterion of b- has a test case

## Test Cases
### Functional Test Cases
- **TC-1** (AC1): paths from a subdirectory, built tool
  - **Given**: all files changed; the command runs in `in/`, also entered through a symlink from outside, with `PWD` set to that spelling
  - **When**: `update` with `a.txt`, `./a.txt`, `../in/a.txt`, the real absolute path, `.` and `..`
  - **Then**: the first four update `in/a.txt` only, `.` all of `in/` only, `..` everything
- **TC-2** (AC1): the same with an external meta directory whose root is spelt through a symlink, with `--meta-dir`
  - **Then**: as in TC-1 for the relative ones. The absolute path spelt with that symlink works, the real one is refused
- **TC-3** (AC1): refused with "outside repository", built tool: `../../x`, `""`, the absolute path through the first symlink, and `a.txt` from a directory outside with `--meta-dir`
- **TC-4** (AC1a): a current directory that has been removed, with `--meta-dir`
  - **Then**: `a.txt` fails and the error says that the current directory cannot be found out; the absolute path and a run without paths work
- **TC-5** (c-, D1): a root that is gone, with `--meta-dir` and a relative path
  - **Then**: the error quotes the root and gives the reason
- **TC-6** (AC2): an ssh repository, both transports, built tool in a directory that has an `in/a.txt` of its own
  - **Then**: `in/a.txt` is that of the remote root
- **TC-7** (AC3): names that name nothing, all kinds
  - **Given**: a changed file in `in` and one outside
  - **When**: `nothere`, `in/nothere`, `in/a.txt/x`; each alone, after `in`, before `in`, and with the root
  - **Then**: refused; the error quotes the name, and for ssh says that the scan of the remote side did not find it. It holds no name of a stage
- **TC-8** (AC3): the built tool in `in/` reports `nothere` as `in/nothere`
- **TC-9** (AC4): what names something, all kinds
  - **When**: a new file, a directory, an empty directory, a deleted file, a deleted directory with files, a deleted file with a path of more than 256 bytes, an ignored file with an entry, a new symlink without a target, a file in a directory that may not be entered, and that directory
  - **Then**: accepted, alone and with the root; the entries of what is gone are dropped, those of what cannot be read stay, with the warning. A second update of the deleted file is refused
- **TC-10** (AC4): the differences. A FIFO and a name of 300 bytes: accepted on a local repository, the name with a warning; refused through ssh
- **TC-11** (AC5): an entry marked as deleted in `main.idx`, and a file that is only in `cache.idx`; not on disk
  - **Then**: refused, all kinds for the first
- **TC-12** (AC6): `Apply` with `in/a.txt` while the process is in another directory that has an `in/a.txt`: the file below the root is updated
- **TC-13** (AC7): the help says where relative paths are read from, for both kinds of repository, and that a path that names nothing is an error
- **TC-14** (AC9): a damaged `main.idx`, local and ssh, each kind of damage in `corruptions`
  - **Then**: no path, the root, and the root with `in` succeed. The root with `nothere` is refused; the error holds "failed to load main index" and `nothere`, and no name of a stage
- **TC-15**: an index that is not in path order, local. A deleted file whose entry is the last is accepted
- **TC-16**: a run that is cancelled while the check reads `main.idx`, after which the repository is closed at once
  - **Then**: the pass ends with the error of the context, and the index is unmapped only after that
- **TC-17** (a-, last criterion): the old and the new tool, at the root, with a changed, a new and a deleted file and a directory as paths
  - **Then**: the same index but for time and checksum
- **TC-18** (AC10): the present tests, with only those changed that d- names

### Non-Functional Test Cases
- **TC-19** (AC8): a name with an escape sequence, refused and accepted, with and without `-v`: no output holds the escape byte
- **TC-20** (AC8a): `update --json a.txt` in `in/` reports `a.txt`. An ssh update with paths sends one scan request without paths
- **TC-21** (NFR1): by reading the diff: without paths there is no lookup, and `main.idx` is only looked at for a path that is not on disk

## Test Environment
### Setup Requirements
- Linux. Cases with places that cannot be read are skipped as root

### Automation
- `go test -race ./...` in the hook and in CI. TC-17 and TC-21 are done by hand in g-

## Validation Criteria
- [ ] All test cases pass
- [ ] Each new test of changed behaviour fails without the change, and each one of a path that stays accepted fails once the reason is taken out that lets the path pass (d-, Step 6)
- [ ] `make lint` finds nothing

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 21 test cases pass

## Lessons Learned
None
