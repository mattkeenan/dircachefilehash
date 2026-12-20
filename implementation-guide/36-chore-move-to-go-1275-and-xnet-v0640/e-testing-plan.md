# Move to Go 1.27.5 and x/net v0.64.0 - Testing Plan
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Move to Go 1.27.5 and x/net v0.64.0.

## Test Strategy
### Test Levels
- **Regression**: the existing unit, integration and command-line tests, and lint. They are the main defence against a behaviour change in the standard library.
- **System**: a commit that stages a Go file, through the real hook.
- **Acceptance**: one test case for each acceptance criterion in the requirements.

No new automated tests. The task adds no behaviour. The hook's scan guards commits that stage a Go file, but not one that stages only `go.mod` and `go.sum`; that gap is a backlog entry (`dbwA9u8gwDIEZzzSFNSMBA`).

### Test Coverage Targets
- **Acceptance criteria**: AC1 to AC7 each have a test case
- **Regression**: every existing test, not only those `-short` keeps
- **Line coverage**: no target, as no code changes

## Test Cases
### Functional Test Cases
- **TC-1 (AC1)**: the build uses Go 1.27.5
  - **Given**: the changed module files, and no `GOTOOLCHAIN` set for the command
  - **When**: `make build`, then `go version dcfh dcfhfind dcfhfix`
  - **Then**: all three report go1.27.5, and both jobs in `.github/workflows/ci.yml` still use `go-version-file: go.mod`

- **TC-2 (AC2, AC3)**: only the expected modules moved
  - **Given**: the changed module files
  - **When**: compare `go.mod` with the version on `main`, and run `go mod tidy -diff`
  - **Then**: the toolchain, x/net, x/sys, x/term and x/text lines changed to the versions in the implementation plan and nothing else did, the `go` line still says 1.26.0, and the tidy check prints nothing

- **TC-3 (AC4)**: the documentation is current
  - **When**: search tracked files for `1.27.4` and `v0.60.0`
  - **Then**: every hit is a record of the past, and `CLAUDE.md` names go1.27.5 as the toolchain

### Non-Functional Test Cases
- **TC-4 (AC5, security)**: no reachable vulnerability
  - **When**: `govulncheck ./...`
  - **Then**: "Your code is affected by 0 vulnerabilities". The two in go-git that the code does not reach are expected

- **TC-5 (AC5)**: the hook accepts a Go commit
  - **Given**: a throwaway clone of the branch in the task's scratch directory, built once with `make build` so the generated files exist, and with `core.hooksPath` set to `.githooks` (a clone does not copy that setting, and without it no hook runs)
  - **When**: add a comment to a Go file, stage it and commit
  - **Then**: the commit is made, and the output shows the scan and the race tests ran and ends with "All pre-commit checks passed!"

- **TC-6 (AC6, security)**: downloads are verified
  - **When**: `go env GOSUMDB GONOSUMDB GOPRIVATE GOINSECURE GOFLAGS`, then `go mod verify`
  - **Then**: the first is `sum.golang.org`, the others are empty, f- recorded the same values before the download, and the result is "all modules verified". If one of the others is not empty, record "not empty" and not its value, which could name a private host

- **TC-7 (AC7, reliability)**: nothing regressed
  - **When**: `go test -count=1 ./...` and `golangci-lint run ./...`
  - **Then**: every test passes and lint reports 0 issues, as at the baseline recorded in f-

- **TC-8 (AC7, reliability)**: the flaky wire test is no worse
  - **When**: `go test -count=200 -run TestWireRepoDiffAndApplyAgainstInProcessRemote ./pkg/`
  - **Then**: at most 15 failures, each with "wire client closed". About 7 are expected, so the command itself exits with a failure

Performance and usability: not tested, as the requirements set none.

### Reading a failure
- **The flaky wire test fails in TC-5 or TC-7** with "wire client closed": record it and run that case again. TC-8 judges its rate.
- **TC-8 finds more than 15 failures, or another message**: a regression. Stop and report it.
- **TC-4 finds a vulnerability other than the original four**: report it to the owner. AC5 stays open.
- **Anything else**: stop and find the cause before going on.

## Test Environment
### Setup Requirements
- The f- phase is finished, so its Step 2 has left the checksum record that sandboxed `go` commands need
- Network access to `vuln.go.dev` for TC-4 and TC-5
- `govulncheck`, `golangci-lint` and `gopls` on `PATH`. The hook skips a tool it cannot find without failing, so TC-5 checks the output and not only the result
- `GOLANGCI_LINT_CACHE` set to a scratch directory, as the sandbox cannot write to the usual one

### Automation
- TC-1, TC-2, TC-3 and TC-6 take seconds. TC-4, TC-5, TC-7 and TC-8 do not depend on each other, but run TC-8 by itself: load from the others could change its failure rate
- CI runs the build, tests, lint and `go mod verify` on the first push to `main`. That run is after the task, and confirms AC1 for CI

## Decomposition Check
No signals.

## Validation Criteria
- [ ] TC-1 to TC-8 pass
- [ ] Any failure of the flaky test is recorded with its count
- [ ] The throwaway clone is removed, and `git status` shows no stray Go change in the repository

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-8 pass. One sentence about what the hook's scan covers was corrected during g-.

## Lessons Learned
Read the hook's early exits before relying on it as a safeguard.
