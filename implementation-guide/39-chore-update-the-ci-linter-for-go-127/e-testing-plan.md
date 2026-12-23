# Update the CI linter for Go 1.27 - Testing Plan
**Task**: 39 (chore)

## Task Reference
- **Tracker ID**: internal-39
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/39-update-the-ci-linter-for-go-127
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Update the CI linter for Go 1.27.

## Test Strategy
The change is four lines of CI configuration, so there is nothing to unit-test. The tests repeat the jobs' steps by hand, with the linter build that CI will download and the Go settings that the new `setup-go` applies. The actions themselves run only on GitHub, so their source is read instead.

### Test Levels
- **System**: the jobs' steps, on a clean checkout of the commit under test (TC-1 to TC-4, TC-8)
- **Inspection**: the diff and the actions' source (TC-5, TC-6, TC-9)
- **Acceptance**: CI itself, after the merge (TC-7)

### Test Coverage Targets
Every acceptance criterion in b- has a test case. No Go code changes, so code coverage does not apply.

## Test Cases
### Functional Test Cases
- **TC-1 (AC1)**: the published build is genuine
  - **Given**: the v2.15.0 Linux archive and the checksum file from the linter's release page
  - **When**: the archive is checked against the file, before anything in it is run
  - **Then**: the checksum matches, and the program reports version 2.15.0, built with Go 1.27 or later

- **TC-2 (AC1)**: the lint job passes on clean code
  - **Given**: a fresh clone at the commit under test, where `go version` prints 1.27.5 with `GOTOOLCHAIN=local`, and an empty linter cache
  - **When**: `go generate ./...`, then `golangci-lint config verify`, then `golangci-lint run --timeout=5m`
  - **Then**: each exits with 0, and the run reports 0 issues

- **TC-3 (AC2)**: the lint job fails on a security breach
  - **Given**: the clone from TC-2, with a new non-test file in `pkg/` that writes a file with mode 0666; `go build ./pkg/` passes
  - **When**: `golangci-lint run --timeout=5m`
  - **Then**: it names gosec rule G306 and the planted file, and exits with 1, not 3. With the file removed, the run exits with 0 again

- **TC-4 (baseline)**: the tests can tell the fault from the fix
  - **Given**: the clone from TC-2, and the published v2.11.2 build, its checksum checked as in TC-1
  - **When**: `golangci-lint run --timeout=5m`
  - **Then**: it exits with 3 and says that its Go version is lower than the targeted one, as CI does today

- **TC-5 (AC3)**: nothing else changed
  - **Given**: the task's changes against `main`
  - **When**: they are read, leaving out `implementation-guide/`
  - **Then**: `ci.yml` differs in the four planned lines, and the linter's `version` is exact. `BACKLOG.md` differs only in the entry that named `setup-go@v5`. `.golangci.yml` and all Go files are unchanged

- **TC-6 (AC4)**: CI's install step accepts the version
  - **Given**: the source of `golangci/golangci-lint-action` at `v9`
  - **When**: the path from the `version` input to the download address is followed for `v2.15.0`
  - **Then**: the address is that of the archive checked in TC-1

- **TC-8 (AC7)**: the test job's steps pass as the new `setup-go` sets Go up
  - **Given**: the clone from TC-2, with Go 1.27.5 first on the path and `GOTOOLCHAIN=local`
  - **When**: `go mod verify`, `make build`, `make test`, `./dcfh --version`, `./dcfh --help`, `./run_benchmarks.sh -t small`, then `govulncheck` as the workflow runs it
  - **Then**: each exits with 0

- **TC-9 (AC6, AC7)**: the actions are what the plan says
  - **Given**: each action named by a `uses:` line in `.github/`, at the tag named there
  - **When**: its `action.yml` is read, and `setup-go`'s source for how it picks the Go version from `go.mod`
  - **Then**: each declares `node24`, every input that the workflow passes still exists, and `setup-go` takes 1.27.5 from the `toolchain` line

- **TC-7 (AC5, after the merge)**: CI is green
  - **Given**: the owner has merged and pushed
  - **When**: the CI run for that push ends
  - **Then**: the test and lint jobs both pass, with no Node.js deprecation warning. Until then this is recorded as open, not as passed

### Non-Functional Test Cases
- **Security**: TC-1 and TC-3
- **Reliability**: TC-5 (one exact version)
- **Regression**: TC-8, and `cwf-manage validate` passes
- **Performance, usability**: none; the task has no such requirement

## Test Environment
### Setup Requirements
- Linux on amd64, as in CI, with Go 1.27.5
- Network access to GitHub for the two archives and the actions' source, to the linter's site for the schema that `config verify` reads, and to Go's module proxy and vulnerability database for `govulncheck`
- The clone, the archives and the cache live in the task's scratch directory, so the planted breach never enters the working tree

### Automation
Scripts in the scratch directory run TC-1 to TC-4 and TC-8, and are not kept: from the merge on, CI is the lasting test.

## Validation Criteria
- [ ] TC-1 to TC-6, TC-8 and TC-9 pass
- [ ] `cwf-manage validate` passes
- [ ] TC-7 is recorded as open, for the owner's push

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Eight of nine test cases pass. TC-7 waits for the owner's push.

## Lessons Learned
The planted breach and the old version's run show that a pass means something.
