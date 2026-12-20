# Fix govulncheck gap and flaky tests - Testing Execution
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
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
The trials ran in fresh clones: "new" is f-'s commit `b0d63301`, "old" is `1f39fb38`, the commit before this task.

### Functional Tests
| Test | Actual | Status |
|---|---|---|
| TC-1 cancel after the answer | 2,000 requests succeed | PASS |
| TC-2 cancel while queued | context's error; the next request succeeds | PASS |
| TC-3 stuck ssh | both processes ended, test takes 2.1 s. The cancelled request now has to return the context's error, not just any error | PASS |
| TC-4 ended context starts no ssh | ssh not started | PASS |
| TC-5 update over the ssh stand-in | 50 files, 50 hashes, no change reported | PASS |
| TC-6 tests fail when they should | 16 of 16 fault copies fail; the unchanged tree passes | PASS |
| TC-7 hook | 7 of 7 commits as planned | PASS |
| TC-8 CI command | this tree: exit 0, 0 vulnerabilities reached. With go1.27.4: error exit, 4 reached | PASS |
| TC-9 address and quoting cases | all pass, and so does the new port case | PASS |
| TC-10 crafted addresses | old command: 3 of 5 ran the crafted command (host, user and path of `ssh://`). New: 0 of 5 | PASS |

TC-6 has two copies more than planned, for the port check and the cancel error that f-'s review added.

### Non-Functional Tests
| Test | Actual | Status |
|---|---|---|
| TC-11 wire test, 2,000 runs | new: 0 fail. Old: 79 fail | PASS |
| TC-12 viewer tests, 600 runs each, 24 at a time | new: 0 fail. Old: 30 fail, each with a data race | PASS |
| TC-13 regression | `go test ./...` and the race tests pass; golangci-lint: 0 issues | PASS |
| TC-14 `pkg` race test time | 7.1 s, was 3.8 s: 3.3 s longer (limit 10) | PASS |
| TC-15 security of the diff | host key handling unchanged, no new setting, no new ssh argument | PASS |

One message does change: a cancelled remote request now says "context canceled", not that a pipe is closed.

### Not tested
- A real ssh server. TC-5 and the path cases of TC-10 use a stand-in that hands its command line to a shell, as a server does.
- fish and csh as the remote shell. Neither is installed here; their quoting rests on their documented rules.
- The CI step in CI itself: **pending** until the owner's first push.

### Size against plan
- **Expected size**: 135 (d-)
- **Measured size**: 142 production edit-lines (f-, 1f39fb3..266c523)
- **Outcome**: within

## Test Failures
None.

## Coverage Report
By the connection, ssh, shell and address tests alone: `WireClient.Close`, `sshTransport.Close`, `sshArgs` and `shellQuote` 100 %, `ParseRepoURI` 97 %, `WireClient.call` 80 %, `wireSession.Client` 71 %, `dialSSH` 70 %.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 15 test cases pass.

## Lessons Learned
Rates belong next to the load they were measured under: the old viewer tests failed 30 of 600 here and 33 of 600 while planning.
