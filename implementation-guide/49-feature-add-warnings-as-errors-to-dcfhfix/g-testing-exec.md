# Add --warnings-as-errors to dcfhfix - Testing Execution
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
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
| TC-1 | strict commands | `TestStrict_DamagedIndexIsRefused`, `TestStrict_LimitKeepsItsError`, `TestStrict_SoundIndex`, `TestStrict_DamagedIndex`, system | PASS |
| TC-2 | the last entry cannot be read | `TestStrict_DamagedIndexIsRefused` | PASS |
| TC-3 | strict dry run | as TC-1, `TestRefusedBeforeTheBackup`, `TestStrict_DryRunLooksForTheBackupFolder`, `TestStrict_DryRun`, system | PASS |
| TC-4 | default | `TestDefault_DamagedIndexWarns`, `TestDefault_DryRun`, system | PASS |
| TC-5 | refusals leave no backup | `TestRefusedBeforeTheBackup` | PASS |
| TC-6 | an earlier command stays done | `TestStrict_EarlierCommandStaysDone` | PASS |
| TC-7 | recovery and other commands | `TestStrict_HasNoEffectElsewhere`, `TestStrict_OtherCommands` | PASS |
| TC-8 | help | `TestHelp_NamesWarningsAsErrors` | PASS |
| TC-9 | short file, largest count | `TestFix_IndexShorterThanItsHeader`, `TestAppend_LargestCount` | PASS |
| TC-10 | backup folder outside the write root | `TestFix_BackupFolderOutsideRoot` | PASS |

### Non-Functional Tests
- **System**: 30 checks, all pass. Without the option, the index that each command writes from a damaged one is byte for byte that of the tool of `main`
- **Whole suite**: `go test -race -short ./...` passes. No present test changed; the helper `optsWith` defines the new option
- **Lint**: `make lint`, 0 issues

### Size against plan
- **Expected size**: 330 (d-)
- **Measured size**: 462 production edit-lines (f-, b9d6ffc..a2e1664)
- **Outcome**: within

## Test Failures
None.

## Coverage Report
`runEntryRewrite`, `backupSubject`, `runHeaderEdit`, `collectForEdit` and `checkWritable`: 100 % of the statements. `processAllEntriesWorkflow`: 93.8 %. `readIndexForFix`: 83.3 %; a file that cannot be read has no test.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases pass.

## Lessons Learned
Two tests of the old code never ran at first, as a panic before them stopped the run. Run them on their own.
