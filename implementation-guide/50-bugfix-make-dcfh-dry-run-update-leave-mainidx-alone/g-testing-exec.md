# Make dcfh --dry-run update leave main.idx alone - Testing Execution
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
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
The tests are in `pkg/update_dry_run_test.go` and `cmd/dcfh/update_dry_run_cli_test.go`. "System" is a script that runs the built tool, and that of `main` as the measure, on small repositories in a temporary folder.

| Test ID | Where | Status |
|---------|-------|--------|
| TC-1 to TC-10, TC-16, TC-17 | `pkg` | PASS |
| TC-11 to TC-13 | `cmd/dcfh` | PASS |
| TC-14 | whole suite with `-race`; `git diff` shows no other change to a present test file than the one named in e- | PASS |
| TC-15 | system | PASS |

### Non-Functional Tests
- **System**: 250 checks, 0 failed. A real update writes the same `main.idx` as the tool of `main`
- **Lint**: `make lint`, 0 issues

### Size against plan
- **Expected size**: 280 (d-)
- **Measured size**: 278 production edit-lines (f-, 9114636..7d7094d)
- **Outcome**: within

## Test Failures
None.

## Coverage Report
Statements covered by the tests of `pkg`: `performPipelineScan`, `runWriteStage`, `checkEntrySizes`, `updateBase`, `updateFullRepository` and `updateSpecificPaths` 100 %, `checkNamed` 94.1 %, `drainRetired` 92.6 %, `LoadIgnorePatterns` 87.5 %.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases pass.

## Lessons Learned
Test that a result can be read after `Close` with no other store open: a second store on the same file keeps the mapping alive and hides the fault.
