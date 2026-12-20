# Fix govulncheck gap and flaky tests - Implementation Execution
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Step Results" for each step
- [x] Document any deviations from plan

## Step Results
The reviewed prototype was carried over one step at a time, tests before the fix.

### Step 1: ssh addresses
- **Actual**: on the old code the four refusal cases of `TestParseRepoURI` fail, and so does `TestShellQuote`. With the fix both pass.
- **Deviations**: the check that the path's quoting is needed runs as one of the fault copies in TC-6 (g-), not by hand here.

### Step 2: Connection tests
- **Actual**: on the old code four of the five new tests fail:
  - `TestWireClientCancelAfterCall`: "wire client closed" at request 140
  - `TestWireClientCancelWhileQueued`: wrong error, and the next request fails
  - `TestWireClientEndsStuckSSH`: one close returned before ssh had ended, the other took 60 seconds
  - `TestWireRepoOverSSHProcess`: the update fails because the remote side closed the connection
- `TestWireSessionEndedContextStartsNoSSH` passes on the old code, where `exec.CommandContext` refuses an ended context. Step 3 takes that away, and the test guards the check that replaces it.
- **Deviations**: none

### Step 3: Connection fix
- **Actual**: the five tests and the other connection tests pass with the race detector.
- **Deviations**: none

### Step 4: Viewer tests
- **Actual**: changed as planned. The comparison of old and new is TC-12 in g-.
- **Deviations**: the binary of the old tests was already built during planning. `render_test.go` had not changed since.

### Step 5: Hook
- **Actual**: changed as planned; `bash -n` finds no fault. The trial commits are TC-7 in g-.
- **Deviations**: none

### Step 6: CI
- **Actual**: the step is the last one of the `test` job. It first runs in CI at the owner's first push.
- **Deviations**: none

### Step 7: Whole tree
- **Actual**: `gofmt` and `go vet` are clean and golangci-lint reports 0 issues. `go test ./...` passes, and so does `go test -race -short ./...`.
- **Size**: about 140 production lines changed (planned 135), after the first review.
- **Deviations**: `docs/ssh-shell-mode.md` gains a section with the rule for host and user names, and what to do with a name like `DOMAIN\user`. The plan had missed that users need to know it.

### After the first review
- The hook's message for a missing scanner names v1.9.0, the version CI runs, not `@latest`.
- `WireClient.call` returns the context's error for a request cancelled under way. It used to return the closed pipe's.
- `ParseRepoURI` refuses a port that is not a number. It used to leave that to ssh.
- `countHashed` in the new tests uses `IterateIndexFile`.
- Not done: a fuzz test for the quoting. An end-to-end test already runs it through a real shell.

### Added at the owner's request
- Backlog entry "Move go-git to v5.19.2" (`M50tEdX3pbFI1ZWUhkrUyw`).

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [x] All requirements from b-requirements-plan.md addressed; their proof is in g-
- [x] All design guidance in c-design-plan.md followed
- [x] No planned work deferred

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
See Step Results.

## Lessons Learned
The hook refused its own first commit because the sandbox blocked the vulnerability database. It said "no result", not "vulnerabilities found", as designed.
