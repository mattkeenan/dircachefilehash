# Update the CI linter for Go 1.27 - Testing Execution
**Task**: 39 (chore)

## Task Reference
- **Tracker ID**: internal-39
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/39-update-the-ci-linter-for-go-127
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps (none)

## Test Results
The scripted cases ran on fresh clones of commit `c88a73d1`, which holds the `ci.yml` change, with Go 1.27.5 and `GOTOOLCHAIN=local`. Outside `implementation-guide/`, only `BACKLOG.md` has changed since that commit. TC-8 used a second clone of the same commit, so that it could run beside the lint cases.

### Functional Tests

| Test ID | Test Case | Expected | Actual | Status |
|---------|-----------|----------|--------|--------|
| TC-1 | The published build is genuine | Checksum matches; 2.15.0, built with Go 1.27 or later | Checksum matches; 2.15.0, built with Go 1.27.0 | PASS |
| TC-2 | The lint job passes on clean code | Generate, `config verify` and the run exit with 0; 0 issues | All three exit with 0; 0 issues | PASS |
| TC-3 | The lint job fails on a security breach | Exit 1, naming G306 and the planted file; 0 once it is removed | Exit 1, "G306: Expect WriteFile permissions to be 0600 or less" in the planted file; then 0 | PASS |
| TC-4 | The old version still shows the fault | Exit 3, Go version too low | Exit 3, "the Go language version (go1.26) used to build golangci-lint is lower than the targeted Go version (1.27.5)" | PASS |
| TC-5 | Nothing else changed | Four lines in `ci.yml`, one entry in `BACKLOG.md` | As expected; `.golangci.yml` and all Go files are unchanged | PASS |
| TC-6 | CI's install step accepts the version | The address is that of the archive from TC-1 | v9's version pattern accepts `v2.15.0`, and the address it builds ends in `v2.15.0/golangci-lint-2.15.0-linux-amd64.tar.gz` | PASS |
| TC-8 | The test job's steps pass under the new Go set-up | Each step exits with 0 | Module check, build, tests, both CLI calls, benchmarks and `govulncheck` exit with 0 | PASS |
| TC-9 | The actions are what the plan says | All declare `node24`; the inputs exist; 1.27.5 comes from the `toolchain` line | `checkout@v5`, `setup-go@v7` and `golangci-lint-action@v9` declare `node24`; `go-version-file`, `version` and `args` exist; `setup-go` reads the `toolchain` line first unless `GOTOOLCHAIN` is already `local`, and the workflow does not set it | PASS |
| TC-7 | CI is green after the merge | Both jobs pass, with no Node.js warning | Needs the owner's push | **OPEN** |

### Non-Functional Tests
- **Security**: TC-1 and TC-3 pass
- **Reliability**: TC-5 passes; the linter is pinned to one exact version
- **Regression**: TC-8 passes, and `cwf-manage validate` reports OK

### Size against plan
- **Expected size**: 8 (d-)
- **Measured size**: 8 production edit-lines (f-, 72fef3f..ea33541)
- **Outcome**: within

## Test Failures

None.

## Coverage Report

No Go code changed, so code coverage does not apply. Every acceptance criterion has a test case; AC5 is the one still open.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Eight of the nine test cases pass. TC-7 stays open until the owner pushes. This phase changed nothing that reviewers cover, so it had no review round.

## Lessons Learned
The two CI jobs share nothing, so their steps were tested at the same time, on two clones. Both runs were done in under a minute.
