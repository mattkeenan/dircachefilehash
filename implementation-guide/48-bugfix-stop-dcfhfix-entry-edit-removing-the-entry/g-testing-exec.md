# Stop dcfhfix entry edit removing the entry - Testing Execution
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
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
"System" is a script that runs the built tools on small repositories in a temporary folder.

| Test ID | Test Case | Where | Status |
|---------|-----------|-------|--------|
| TC-1 | refused fields | `TestRunFix_RefusedEntryEditChangesNothing`, `TestEntryEdit_RefusedChangesNothing`, system | PASS |
| TC-2 | a refused edit after a valid one | `TestRunFix_RefusedEntryEditChangesNothing` | PASS |
| TC-3 | editable fields | `TestRunFix_EntryEditChangesOnlyItsField`, system | PASS |
| TC-4 | refused values | as TC-1 | PASS |
| TC-5 | failed edit in the walk | `TestCollectForEdit_FailedEditIsNoDiscard` | PASS |
| TC-6 | no match, also as a dry run of `RunFix` | `TestRunFix_NoMatchWritesNothing`, `TestEntryCommands_NoMatchChangesNothing`, system | PASS |
| TC-6a | a match before the limit | `TestRunFix_MatchBeforeTheLimitIsNoRepair` | PASS |
| TC-7 | `fixes pop` after a miss | `TestFixesPop_AfterNoMatch`, system | PASS |
| TC-8 | one backup for a match | `TestRunFix_EntryEditChangesOnlyItsField`, `TestRunFix_EntryRemoveBacksUpFirst` | PASS |
| TC-9 | failed backup, failed write | `TestRunFix_EntryEditFailuresKeepTheIndex` | PASS |
| TC-10 | texts | `TestHelp_NamesTheEditableFields`; `DESIGN.md` read by eye | PASS |
| TC-11 | whole suite with `-race`; no present test file changed | `go test -race ./...`, `git diff` | PASS |

The system script has 32 checks, and all pass. With the tools of `main`, its first check, `entry edit dev`, takes `b.txt` out of the index. The checks after it then fail too, most of them only as a result.

### Non-Functional Tests
- **TC-12** (security), backup folder outside the write root: `TestRunFix_BackupFolderOutsideRoot`, PASS
- **Lint**: `make lint`, 0 issues

### Size against plan
- **Expected size**: 330 (d-)
- **Measured size**: 396 production edit-lines (f-, 0531344..adf5acb)
- **Outcome**: within

## Test Failures
None.

## Coverage Report
`ApplyFieldFix`, `ValidateEntryEdit`, `processSingleEntry`, `backupSubject` and `runEntryRewrite`: 100 % of the statements. `RunFix`: 91.3 %.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases pass.

## Lessons Learned
Running the same script on the tools of `main` shows that its checks can fail.
