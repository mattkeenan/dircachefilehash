# Stop update dropping files from main.idx - Testing Execution
**Task**: 42 (bugfix)

## Task Reference
- **Tracker ID**: internal-42
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/42-stop-update-dropping-files-from-mainidx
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
The tests ran with `-count=1 -race`. None was skipped, so the shell mode cases and TC-24 ran.

### Functional Tests
| Test ID | Test | Status | Notes |
|---------|------|--------|-------|
| TC-1 | `TestUpdatePathKeepsOutside` | PASS | |
| TC-2 | `TestUpdateFileThatComesBack` | PASS | |
| TC-3 | `TestDeletionMarkForExistingFile`, `TestUpdateMeetsDeletionMark` | PASS | |
| TC-4 | `TestUpdatePathDropsWhatIsGone` | PASS | local, `dcfh remote` and shell mode |
| TC-5 | `TestUpdatePathNotReached` | PASS | as TC-4 |
| TC-6 | `TestUpdateChangeList` | PASS | |
| TC-7 | `TestUpdatePathSpellings`, `TestUpdatePathNamesRoot` | PASS | |
| TC-8 | `TestRemoteUpdatePaths` | PASS | both remote sides |
| TC-9 | `TestUpdateRefusesPaths` | PASS | as TC-4 |
| TC-10 | `TestCorruptMainIndex` | PASS | |
| TC-11 | `TestUpdateHelpOnPaths` | PASS | built `dcfh` |
| TC-12 | `TestUpdatePathNamesNothing` | PASS | |

### Non-Functional Tests
| Test ID | Test | Status | Notes |
|---------|------|--------|-------|
| TC-13 | `TestUpdateAfterStatusHashesNothing` | PASS | |
| TC-14 | reading | PASS | `updateSpecificPaths` streams `main.idx` through `mainIterator`. Only the cache entries outside the paths are held in memory |
| TC-15 | `TestBuildFindPipelineQuotesRoot`, `TestShellScanRefusesPaths` | PASS | |
| TC-16 | `TestCheckScanReply` | PASS | |
| TC-17 | `TestUpdateRefusesBadReply`, `TestRemoteUpdatePaths` | PASS | |
| TC-18 | `TestLongestNameLoads` | PASS | |
| TC-19 | `TestStreamingInterruption` | PASS | |
| TC-20 | `TestPathUpdateFailsAfterReplacement` | PASS | cancel and rename fault |
| TC-21 | `TestUpdatePathWithoutMainIndex`, `TestCorruptCacheIndex` | PASS | |
| TC-22 | `TestUpdatePathCarriesCacheOver` | PASS | three runs |
| TC-23 | `TestUpdatePathWalkIsLimited`, `TestRemoteUpdatePaths` | PASS | the root is no longer asked about, see f- |
| TC-24 | `TestUpdatePathParentNotListable` | PASS | |
| TC-25 | `TestUpdatePathDropsDamagedCache`, `TestUpdateJSONWarnsOfDroppedCache` | PASS | |
| TC-26 | `TestApplyRenameFaultWarns` | PASS | |

Added during the review of f-: `TestSizeFilterSparesDirectories`, `TestSizeFilterBeforeNameFilter` and `TestUpdateWithSymlinkedRoot`, all PASS. Each fails when its part of the fix is undone.

### Validation criteria
- The whole suite passes under the race detector, and `make lint` reports 0 issues
- The runs of b-, "Baseline", with the built tools give the right `main.idx` each time. The path outside is refused with exit code 1
- `update in/a.txt --ignore --max-size 10k` keeps a file of 20 kB, and the same without a path keeps that file alone. Before the fix the first dropped it, and the second emptied `main.idx`
- f- names every present test that changed

### Work in this phase
The two test findings of the last review round of f-: `TestSizeFilterBeforeNameFilter` builds its filter with `BuildScanIgnore`, as the commands do, and `TestUpdateWithSymlinkedRoot` has a subtest per case. Both still fail on the broken code.

### Size against plan
- **Expected size**: 450 (d-)
- **Measured size**: 636 production edit-lines (f-, 532bdad..ae8d0db)
- **Outcome**: within

## Test Failures
None.

## Coverage Report
`pkg`: 72.0% of statements.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
See "Test Results".

## Lessons Learned
Undoing one part of the fix at a time showed that each new test notices its own fault.
