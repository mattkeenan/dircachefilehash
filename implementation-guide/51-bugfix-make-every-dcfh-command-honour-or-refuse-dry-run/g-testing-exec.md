# Make every dcfh command honour or refuse --dry-run - Testing Execution
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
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
Run on the state after the review of f-, all in `cmd/dcfh/dry_run_cli_test.go`.

| Test ID | Test Case | Expected | Actual | Status | Notes |
|---------|-----------|----------|--------|--------|-------|
| TC-1 | `TestDryRunRefused` | refused, no file changed | as expected | PASS | 19 sets of arguments, 2 places of the option, 3 surroundings |
| TC-2 | `TestDryRunHonoured` | no file changed, but by the real run | as expected | PASS | goes through the list, so a new entry needs a case; `dupes` is skipped here and tested by TC-3 |
| TC-3 | `TestDryRunReachesDedupe` | dry run, dry run, real run | as expected | PASS | |
| TC-4 | `TestDryRunRefusedByNewCommand` | both kinds refused | as expected | PASS | |
| TC-5 | `TestDryRunLeavesHelpAlone` | same output as without the option | as expected | PASS | |
| TC-6 | `TestDryRunFalse` | `cache.idx` is written | as expected | PASS | |
| TC-7 | `TestDryRunHelpNamesCommands` | the four names in `dcfh --help` | as expected | PASS | `README.md` read by eye |

### Non-Functional Tests
- **Reliability**: TC-1 outside a repository and with a missing `--meta-dir`: PASS
- **Security**: TC-1 compares the whole error: PASS
- **Regression**: the whole suite with the race detector: PASS, with no present test changed
- **Guards**: five broken versions of the change each fail the tests: no check, check at the end, `help` refused, `update` missing from the list, `status` added to it

### Size against plan
```
- **Expected size**: 25 lines of code, 200 of tests
- **Measured size**: 21 lines added in `root.go` and `README.md`, 336 of tests
- **Outcome**: the code is as planned. The tests are larger, as they compare every file and name what changed
```

## Test Failures

In the first run of the whole suite, TC-3 worked on the checkout and not on its temporary repository, and replaced the checkout's `main.idx`; f- has the cause and the repair. The checksums of the checkout's indices stay the same over the whole suite since then.

## Coverage Report

`finaliseRootFlags`, tests in the process alone: 46.7% of statements. The lines of the check are all covered.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All seven test cases pass.

## Lessons Learned
Checksums of the checkout's own indices before and after the suite show a test that strays.
