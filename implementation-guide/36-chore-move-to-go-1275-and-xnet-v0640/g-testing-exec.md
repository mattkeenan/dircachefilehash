# Move to Go 1.27.5 and x/net v0.64.0 - Testing Execution
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps

## Test Results

### Functional Tests

| Test ID | Test Case | Actual | Status |
|---------|-----------|--------|--------|
| TC-1 (AC1) | Build uses Go 1.27.5 | Built with `GOTOOLCHAIN` unset. All three binaries report go1.27.5, and both CI jobs still use `go-version-file: go.mod` | PASS |
| TC-2 (AC2, AC3) | Only the expected modules moved | Five lines of `go.mod` changed, to the planned versions. The `go` line says 1.26.0. `go mod tidy -diff` prints nothing | PASS |
| TC-3 (AC4) | Documentation is current | `CLAUDE.md` names go1.27.5. Every other hit is a record of the past | PASS |

### Non-Functional Tests

| Test ID | Test Case | Actual | Status |
|---------|-----------|--------|--------|
| TC-4 (AC5) | No reachable vulnerability | "Your code is affected by 0 vulnerabilities". Two in required modules are not reached, as expected | PASS |
| TC-5 (AC5) | The hook accepts a Go commit | Commit made in a throwaway clone. Lint, the scan and the race tests all ran, ending "All pre-commit checks passed!" | PASS |
| TC-6 (AC6) | Downloads are verified | `GOSUMDB` is `sum.golang.org` and the other four are empty, as f- recorded before the download. "all modules verified" | PASS |
| TC-7 (AC7) | Nothing regressed | `go test -count=1 ./...`: every package passes. `golangci-lint run ./...`: 0 issues | PASS |
| TC-8 (AC7) | The flaky wire test is no worse | 6 failures in 200 runs, at most 15 allowed, each with "wire client closed" | PASS |

### Size against plan
- **Expected size**: 26 (d-)
- **Measured size**: 26 production edit-lines (f-, 34c59d4..1041b57)
- **Outcome**: within

## Test Failures

None outside TC-8's allowance. The flaky test `TestWireRepoDiffAndApplyAgainstInProcessRemote` failed 2 times in the apply step and 4 times in the diff after it. To reproduce: `go test -count=200 -run TestWireRepoDiffAndApplyAgainstInProcessRemote ./pkg/`. It failed 7 times in 200 on the old versions, and has its own backlog entry.

## Coverage Report

Every acceptance criterion (AC1 to AC7) has a passing test case. Line coverage was not measured, as no code changed.

The throwaway clone was removed, and the repository has no stray Go change.

## Plan Correction

e- said the hook's scan guards against the vulnerabilities coming back. It does not scan a commit that stages only the module files, so the sentence now says so and names the backlog entry.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-8 pass. Commits that stage Go files are accepted again.

## Lessons Learned
A failure rate measured on the old versions lets a flaky test give a clear answer.
