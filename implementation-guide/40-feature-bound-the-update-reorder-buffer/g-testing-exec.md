# Bound the update reorder buffer - Testing Execution
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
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

### Functional Tests

| Test ID | Test Case | Status | Test or result |
|---|---|---|---|
| TC-1, TC-2 | the limit is exact, and the scan restarts after one entry | PASS | `TestReorderBufferLimit` |
| TC-3 | a cancel ends `Reserve` | PASS | `TestReorderBufferReserveCancelled` |
| TC-4 | a missing number is an error | PASS | `TestReorderBufferValidate` |
| TC-5 | unreadable hash buffer size | PASS | `TestHashPoolBadBufferSize` |
| TC-6 | the scan stops at the limit | PASS | `TestScanStopsAtLimit` |
| TC-7 | no deadlock at limits 1, 100 and 101 | PASS | `TestLimitNeverDeadlocks` |
| TC-8 | interrupt while the scan waits | PASS | `TestInterruptWhileScanWaits` |
| TC-9 | failed write while the scan waits | PASS | `TestWriteFaultWhileScanWaits` |
| TC-10 | finished hashes are kept | PASS | `TestInterruptedStatusKeepsHashes` |
| TC-11 | no empty hash is kept | PASS | `TestHashPoolDropsCancelledHash`, `TestInterruptedStatusKeepsHashes` |
| TC-12 | `dcfh status` gets SIGINT | PASS | `TestStatusInterrupted` |
| TC-13 | `update` with paths, interrupted in its second pass | PASS | `TestPathUpdateInterruptedInRefresh` |
| TC-14 | the baseline's index and output | PASS | By hand, limit 50. Two baseline runs differ in byte 96 of an index and byte 199 of the last output; the new code differs from the baseline in the same bytes and no others |
| TC-19 | goroutines end after a normal, an interrupted and a failed run | PASS | Checked in the tests of TC-6 to TC-9 |
| TC-21 | a walk that ended early | PASS | `TestFilesystemScanIterator_FailedWalk`, `TestStatusFailedWalk` |

Three tests were added in this phase, because the coverage of the new lines showed gaps. Each fails on every one of 20 runs when its code is broken, and passes on the real code:
- `TestScanWriteSinkSendCancelled`: a cancel ends the sink's send
- `TestHashPoolCancelledWhileSending`: a cancel ends a worker that waits to pass on a hash
- `TestSortedRefsIteratorDropsReturnedPages` (D7): pages that come back behind the reader go at its next drop. The test that existed ended before the first drop, so nothing guarded this change

### Whole suite
- Race detector, no `-short`: 1244 run, 1226 passed, 0 failed, 18 skipped. No new test is among the skipped
- The new tests passed 20 times in a row
- `golangci-lint run ./...`: 0 issues

### Non-Functional Tests
On a fresh build of the final production code. 500k small files; medians, baseline and new code in turns.

| Test ID | Measured | Baseline | New | Target | Status |
|---|---|---|---|---|---|
| TC-15 | peak, large file first / last | 319 / 59 MiB | 74 / 60 MiB | at most 64 MiB apart | PASS (14) |
| TC-16 | each entry | 166 ns | 211 ns | at most 100 ns more | PASS (46) |
| TC-17 | time, one long hash (n=10) | 11.05 s | 11.62 s | at most 12.14 s | PASS |
| TC-18 | 100k small changed files behind the large one | 11.02 s, 355 MiB | 11.62 s, 110 MiB | reported | - |
| TC-20 | peak with six long hashes | 275 MiB | 80 MiB | does not grow with their number | PASS |

- An `update` with nothing changed takes 1.09 s and 1.11 s, and 59 and 60 MiB. A `status` without an interrupt with the large file first: 10.97 s and 10.98 s, 59 MiB each
- **Cost found**: the run of TC-20 takes 8.30 s on the baseline and 13.95 s now. Large files that lie more than the limit apart are no longer hashed at the same time. No requirement sets a target for this case

### Size against plan
- **Expected size**: 220 (d-)
- **Measured size**: 334 production edit-lines (f-, 9306db3..86b4cfd)
- **Outcome**: over
- **Reason**: estimate: too low for the removals. About half of the lines are deletions, most of them in `iterator_filesystem.go`, where D8 let more code go than expected

## Test Failures

None.

## Coverage Report

Every new or changed production line runs in at least one test. `pkg` as a whole: 71.4% of statements from its own tests.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases pass; TC-18 is reported. The peak of `update` no longer depends on where a large file sorts.

## Lessons Learned
Look at the coverage of the changed lines before the reviews, not after.
