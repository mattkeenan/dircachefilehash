# Stop a long path making main.idx unloadable - Testing Execution
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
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
The tests ran with `go test -race`; "by hand" is the built tools, against the tool as it was before the task.

| Test ID | Test | Actual | Status |
|---------|------|--------|--------|
| TC-1 | `TestLongPathIsRecorded`; by hand | As expected. By hand, with paths of 3952 bytes and of 4095 with the root: `dupes`, `dcfhfind --validate`, `diff` and `diff` with a snapshot show both | PASS |
| TC-2 | `TestEntryChecksShareOneLimit`, `TestLongestNameLoads` | 4240 accepted and 4248 refused by each check | PASS |
| TC-3 | `TestLongPathInOldFormat` | As expected | PASS |
| TC-4 | `TestAppendLongPath` | As expected | PASS |
| TC-5 | `TestTooLongPathIsUnread`, `TestPathBecomesTooLong` | One warning; the old entries stay the same | PASS |
| TC-6 | `TestReplyWithLongNames` | As expected | PASS |
| TC-7 | `TestLongNameThatJSONChanged`, `TestLongNameNotUTF8InShellMode` | `dcfh remote` fails and leaves `main.idx`; shell mode warns | PASS |
| TC-8 | `TestTooLongPathIsUnread`, `TestPathBecomesTooLong` | As expected, for both transports | PASS |
| TC-9 | `TestFixKeepsLongestPath` | As expected | PASS |
| TC-10 | By hand | The two indexes of short paths have no byte that differs. The old tool cannot load its own index with 3952 bytes; the new one loads it, `status` is clean and `update a` succeeds | PASS |
| TC-11 | `TestReplyWithLongBadNames`, `TestReplyWithLongNames` | As expected | PASS |
| TC-12 | `go test -race ./...` | All packages pass | PASS |
| TC-13 | `FuzzScanReplyNames` | 30 seconds without a finding | PASS |

### Non-Functional Tests
- **TC-14**: PASS. Nothing under `cmd` changed, so there is no new option, and the new refusals and warnings use the messages of Task 43. The local scan is unchanged. A remote scan checks the length of each name twice, and allocates only for a name that is too long. The search for the numbers finds one limit and the guard of `RelativePath`
- `make lint`: no issues
- Each of ten changes that break one guard made at least one test fail (f-, repeated after the first review round)

### Size against plan
- **Expected size**: 120 (d-)
- **Measured size**: 213 production edit-lines (f-, 17ba155..e7c850d)
- **Outcome**: over
- **Reason**: estimate: 62 lines were added and about 150 removed. The estimate counted the removed code as 90 lines; the four `…IovecSlice` methods and `WriteIoVecBatch` alone, with their comments, are about 80

## Test Failures

None.

## Coverage Report

Of the 62 production lines that this task adds, no statement is left without a test. All packages together: 67.3% of statements.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All test cases pass; no code changed in this phase

## Lessons Learned
None
