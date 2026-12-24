# Stop a failed scan counting as deleted files - Testing Execution
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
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
Run as an ordinary user, with GNU `find`. No test of this task was skipped, neither those with permissions nor those of shell mode.

### Functional Tests

| Test | Where | Status |
|------|-------|--------|
| TC-1 | `TestUpdateKeepsUnread`, on local, `dcfh remote` and shell | PASS |
| TC-2 | `TestUpdateFileBecomesUnreadableDirectory`, on all three. `TestUpdateKeepsLinkWithUnreadTarget`, local only, as ssh follows no symlinks | PASS |
| TC-3 | `TestStatusLeavesUnreadOut`, on all three | PASS |
| TC-4 | `TestUnreadPlacesInOutput` | PASS |
| TC-5 | `TestSnapshotAgainstUnread`, `TestUnreadPlacesInOutput` | PASS |
| TC-6 | `TestGoneIsNotUnread` | PASS |
| TC-7 | `TestFileDisappearsDuringScan` | PASS |
| TC-8 | `TestUnreadRootFails`, on all three, and with the built tool | PASS |
| TC-9 | `TestPrintWarnings`, `TestUnreadPlacesInOutput` | PASS |
| TC-10 | `TestIgnoredUnreadPlace` | PASS |
| TC-11 | `TestLstatFailedJudges` | PASS |
| TC-12 | `TestUnreadCovers` | PASS |
| TC-13 | `TestLinkChains` | PASS |
| TC-14 | the tests above on both remote kinds, `TestRemoteRootThroughSymlink`, `TestRemotePlaceBelowIgnoredDirectory`, `TestRemoteGoneIsNotUnread`, `TestFileDisappearsDuringRemoteScan`, `TestFileDisappearsDuringFind`, and the run below | PASS |
| TC-15 | `TestFindThatFails`, `TestFindErrorIsNotHidden`, `TestRemoteWithoutUnreadList` | PASS |
| TC-16 | `TestOlderCallerOfRemote` | PASS |
| TC-17 | `TestWarningsComeAfterTheViewer`, and `update`, `status` and `diff` in a terminal | PASS |

**Added while testing**: for AC6, `TestRemoteGoneIsNotUnread`. `TestUpdatePathDropsWhatIsGone` already removes files on remote sides, but updates only by path and does not look at the warnings. The new test covers `status` and an update of the whole tree. It passed at once. To see it fail, `dcfh remote` and then shell mode were made to call `in` unread: each time the subtest of that transport failed, and the other passed.

**Both ssh modes with the built tool** (AC6): an `ssh` in `PATH` that runs the command on the same machine, with `sh` and `bash` as login shell. `update` keeps the entries below an unreadable `in` and exits with 0. `status --json` has the warning, nothing deleted and an empty stderr. An unreadable root fails. csh and fish are not installed here, so the command was not tried in them; nor was a real ssh connection.

### Non-Functional Tests

| Test | Where | Status |
|------|-------|--------|
| TC-18 | `TestReplyWithBadPlaces`, `TestReplyWithListedPlaces`, `TestListedPlaceWasSeen`, `TestUnreadPlaceWithReplacementCharacter` | PASS |
| TC-19 | `TestShellModeHostileNames`, `TestParseHashOutputEscapes`, `FuzzParseFindOutput` and `FuzzParseFindOutputRaw` (20 seconds each) | PASS |
| TC-20 | `TestUnreadPlacesInOutput` | PASS |
| TC-21 | `TestUnreadWhicheverRunsAhead` | PASS |
| TC-22 | `strace` of `status` on 1003 files, before and after: `newfstatat` 1206 and 1207, `openat` 204 and 204, `getdents64` 416 and 416. By reading: `dcfh remote` has one look per path as before | PASS |

### Regression

| Test | Result | Status |
|------|--------|--------|
| TC-23 | `go test ./...`, `go test -race -short ./...` and `make lint` | PASS |
| TC-24 | `in` with mode 000, 444 and 111, `update in/a.txt`, and an unreadable root: no entry is lost, where the old binary emptied `main.idx` | PASS |
| TC-25 | the help of the four commands and `docs/ssh-shell-mode.md` read. `diff` and `snapshot status` refer to the help of `status` for the details | PASS |

### Size against plan
- **Expected size**: 1100, of which about 400 production code
- **Measured size**: 2070 lines added and 279 removed, of which 580 and 229 in production code
- **Outcome**: both parts are well over the estimate: production code by about half, comments and help texts included, and the rest, nearly all tests, by about double. `cwf-exec-size` could not compare, because d- gives more than a number

## Test Failures
None.

## Coverage Report
`pkg/unread.go` 100 % of each function, `checkScanReply` and `parseFindOutput` 100 %, `addReplyUnread` 93 %, `walkOne` 89 %, `checkSymlinkChain` 77 %. `pkg` as a whole 73 %. In f-, 33 single lines of the change were broken one at a time, and a test noticed each.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 25 test cases pass. `dcfh init` turned out not to accept ssh addresses, which is older than this task: backlog entry `hIoaQpLqArxuVMLu8p4Nng`.

## Lessons Learned
Running the built tool found a fault in `dcfh init` that the tests, which make their repositories directly, do not meet.
