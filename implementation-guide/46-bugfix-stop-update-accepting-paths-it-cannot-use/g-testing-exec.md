# Stop update accepting paths it cannot use - Testing Execution
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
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
The tests ran with `go test -race`; "by hand" is the built tool, against the tool as it was before the task.

| Test ID | Test | Actual | Status |
|---------|------|--------|--------|
| TC-1, TC-2, TC-3, TC-5, TC-8 | `TestUpdatePathFromWorkingDirectory` | As expected, also in a directory entered through a symlink inside the repository | PASS |
| TC-4 | `TestUpdateInRemovedDirectory` | As expected | PASS |
| TC-6 | `TestUpdatePathOfRemoteRepository` | As expected, for both transports | PASS |
| TC-7 | `TestUpdateRefusesPathToNothing` | As expected | PASS |
| TC-9 | `TestUpdateAcceptsPathToSomething`, `TestRemoteUpdateOfDirectoryNotListed` | As expected, with the exception for a symlink without a target that f- names | PASS |
| TC-10 | `TestUpdateOfPathThatIsPassedOver` | As expected | PASS |
| TC-11 | `TestUpdateRefusesPathWithoutLiveEntry` | As expected | PASS |
| TC-12 | `TestUpdatePathIgnoresWorkingDirectory` | As expected | PASS |
| TC-13 | `TestUpdateHelpOnPaths` | As expected | PASS |
| TC-14 | `TestUpdatePathWithDamagedMainIndex` | As expected | PASS |
| TC-15 | `TestUpdatePathWithUnsortedMainIndex` | As expected | PASS |
| TC-16 | `TestCheckNamedOutlivesStore`, `TestCheckNamedAfterClose` | As expected. The second is the case found in review: the store is closed before the check loads the index | PASS |
| TC-17 | By hand | Five sets of paths; no byte of `main.idx` or `cache.idx` differs | PASS |
| TC-18 | `go test -race ./...` | All packages pass. Changes to present tests are in f- | PASS |

### Non-Functional Tests
- **TC-19**: PASS, `TestUpdatePrintsPathsAsTyped`
- **TC-20**: PASS, `TestUpdatePrintsPathsAsTyped`, `TestRemoteUpdatePaths`
- **TC-21**: PASS, by reading the diff. Without paths `checkNamed` returns before any lookup. `main.idx` is loaded only if a path is left that is not on disk
- `make lint`: no issues
- Each of 16 changes that break one guard made at least one test fail

### Size against plan
- **Expected size**: 110 (d-)
- **Measured size**: 179 production edit-lines (f-, b802443..1168e5f)
- **Outcome**: over
- **Reason**: estimate: it left out the comments and help text, and counted the resolution of paths in the command as a few lines; `pathsFromCwd` has 36

## Test Failures

None.

## Coverage Report

In `pkg`, two error returns in `checkNamed` have no test: an entry of a loaded index whose flags or path cannot be read. The lines in `cmd/dcfh` run in the built tool, which the coverage does not count; four of the 16 changes above are there, and tests of the built tool notice each. The one return there without a test is that of `filepath.Rel`, which cannot fail on two absolute paths. All packages together: 69.2% of statements.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All test cases pass; no code changed in this phase

## Lessons Learned
None
