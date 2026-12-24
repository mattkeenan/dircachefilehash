# Stop files without a hash passing as success - Testing Execution
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status to "Testing" when in progress, "Finished" when all pass

## Test Results

Run as an ordinary user, on Linux with the GNU tools. No test of this task was skipped. The tests are in `pkg/unhashed_test.go` if no other file is named.

### Functional Tests
| Test ID | Test | Status | Notes |
|---------|------|--------|-------|
| TC-1 | `TestUpdateKeepsUnhashed` | PASS | |
| TC-2 | `TestStatusLeavesUnhashedOut`, `TestUnhashedFilesInOutput` (`cmd/dcfh/unhashed_cli_test.go`) | PASS | |
| TC-3 | `TestUnhashedFileInPlaceOfDirectory` | PASS | |
| TC-4 | `TestUnhashedOnceReadable` | PASS | |
| TC-5 | `TestNoHashIsNeverUpToDate` | PASS | |
| TC-6 | `TestDupesLeavesOutNoHash` | PASS | |
| TC-7 | `TestFileDisappearsBeforeHash` | PASS | |
| TC-8 | `TestConnectionEndsWhileHashing`, `TestInterruptedRemoteHashesNothing` | PASS | The second comes from the review in f- |
| TC-9 | `TestHashToolThatDoesNotFinish`, `TestShellHashOfUnreadableFile` | PASS | |
| TC-10 | `TestWhoseFailureItIs`, `TestBadAlgorithmFailsTheRun`, `TestLinkThatCannotBeRead`, `TestFailedStartOfSSH` | PASS | |
| TC-11 | `TestRemoteTreeMatchesLocal` | PASS, plan corrected | The plan wanted the same paths as a local update. A local scan leaves out symlinks to a directory or to nothing, and a remote side lists them. That is older than this task; the test states it, and the backlog gets it |
| TC-12 | `TestRemoteDirectoriesLeaveTheIndex`, `TestUnhashedFileInPlaceOfDirectoryEntry` | PASS | |
| TC-13 | `TestRemoteLinkTargets` | PASS | |

### Non-Functional Tests
| Test ID | Test | Status | Notes |
|---------|------|--------|-------|
| TC-14 | `TestUnhashedFilesInOutput`, `TestStderrOfHashTool` | PASS | |
| TC-15 | `TestRefusedHashes` | PASS | |
| TC-16 | `TestErrorText`, `TestWireErrorsAreEscaped`, `TestStderrOfHashTool` | PASS | |
| TC-17 | `TestParseHashOutputLines`, `FuzzParseHashOutput` | PASS | 30 s, 8.8 million inputs (f-) |
| TC-18 | `TestUnhashedBetweenHashed`, `TestHashPoolEndsWithTheFirstError` | PASS | |
| TC-19 | `TestHashPoolEndsWithTheFirstError`, and the present tests of the pool | PASS | |
| TC-20 | `TestUnhashedInTheList`, `TestChangesInPartlyReadDirectory` | PASS | |
| TC-21 | `strace -f -c`, 300 files and 20 symlinks, one worker | PASS | The same before and after: `openat` 327, `read` 615, `newfstatat` 369, `readlinkat` 20 |

### Regression
| Test ID | Test | Status | Notes |
|---------|------|--------|-------|
| TC-22 | `go test ./...`, `go test -race -short ./...`, `make lint` | PASS | 0 lint issues |
| TC-23 | the baseline runs of b- with the built tool | PASS | Both files are named by `update`, by the second `update` and by `status`. `dupes` lists nothing |
| TC-24 | help of the five commands, `docs/ssh-shell-mode.md` | PASS | Read in the output of the built tool |

### Size against plan
- **Expected size**: 420 (d-)
- **Measured size**: 606 production edit-lines (f-, 03552ad..f30887f)
- **Outcome**: within

## Test Failures

None.

## Coverage Report

`pkg` has 73.5% of statements. Of the new functions, all are at 100% but `keepOld` (80%: the debug log and an entry without a readable path), `emitHashed` (92%) and `wireHasher.HashLink` (86%: a bad algorithm).

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 24 test cases pass.

## Lessons Learned
None beyond f-.
