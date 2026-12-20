# Fix govulncheck gap and flaky tests - Implementation Plan
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Template Version**: 2.2

## Goal
Implement Fix govulncheck gap and flaky tests following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends a little Efficient (seconds for each commit of module files, about 4 seconds more of `pkg` tests) and buys Correct: no dependency change goes unscanned, ssh updates work, an ssh address cannot run a command, and a red test means a fault.
- **Expected size**: 135
- **Existing code (from a-)**: see c-

The size is measured on the prototype and counts production lines only. The tests add about 265 more lines and remove about 30.

## Workflow
Each fix starts with its test, seen to fail on the old code. Then the smallest change that makes it pass.

The whole change exists as a prototype, tried in a throwaway clone. f- carries it over by these steps and does not apply it blindly: each step ends with its own check.

## Files to Modify
### Primary Changes
- `pkg/wire_client.go`: `WireClient.Close` and `WireClient.call`
- `pkg/wire_transport.go`: `dialSSH`, `sshTransport.Close`, new constant `sshCloseGrace`
- `pkg/walker_wire.go`: `wireSession.Client`
- `pkg/repo.go`: `ParseRepoURI`, new `sshNameRE`
- `pkg/wire_client_shell.go`: `shellQuote`
- `.githooks/pre-commit`: new function `run_govulncheck`, and the exit for commits without Go files
- `.github/workflows/ci.yml`: new last step in the `test` job

### Supporting Changes
- `pkg/wire_lifetime_test.go`: new file, five tests
- `pkg/ssh_auth_test.go`: new helper `installSSHScript`, taken out of `installFakeSSH`
- `pkg/wire_test.go`: the one `dialSSH` call in a test
- `pkg/repo_test.go`: five cases in `TestParseRepoURI`
- `pkg/wire_client_shell_test.go`: two cases in `TestShellQuote`
- `a-task-plan.md`, `b-requirements-plan.md`, `c-design-plan.md`: the ssh address fix, which the owner added to this task after d-'s first review
- `cmd/dcfh/internal/tui/render_test.go`: `driveUntilQuit`
- `c-design-plan.md`: one clause under Trade-offs, corrected with this plan. c-'s last review found that an ssh message over the viewer stays until the terminal is resized or the viewer closes, not until the next redraw.

## Implementation Steps
### Step 1: ssh addresses
This comes first so that the update test in step 2 fails only because of the connection.
- [x] `TestParseRepoURI`: refused are a host and a user that start with `-`, and a host and a user with shell characters, divided over both kinds of ssh repository. Accepted is one address that uses every allowed kind of character. The four refusals fail on the old code
- [x] `TestShellQuote`: a backslash before a quote, and `!`. Both cases fail on the old code
- [x] `ParseRepoURI`: check the host and, if there is one, the user against one regular expression, after the check for a missing host. The error names the part and the rule. The comment gives both reasons: ssh options, and commands in the user's ssh config
- [x] `shellQuote`: one `strings.NewReplacer` for quotes, backslashes and `!`, so that no replacement touches another's result
- [x] `wireSession.Client`: pass the path through `shellQuote`. The comment says that the remote login shell parses the command
- [x] Take the quoting out of `wireSession.Client` once, after step 3, and see `TestWireRepoOverSSHProcess` fail

### Step 2: Connection tests (they must fail first)
- [x] `pkg/ssh_auth_test.go`: move the part of `installFakeSSH` that writes the script and changes `PATH` into `installSSHScript(t, script)`. The existing tests still pass
- [x] `pkg/wire_lifetime_test.go`, five tests:
  - [x] `TestWireClientCancelAfterCall`: 2,000 requests, each with a context that is cancelled straight after the answer
  - [x] `TestWireClientCancelWhileQueued`: the context ends while the request waits for its turn
  - [x] `TestWireClientEndsStuckSSH`: two stand-ins that ignore the end of their input. One client is closed after a cancelled request, the other directly, both at the same time
  - [x] `TestWireSessionEndedContextStartsNoSSH`: a session asked for its client with a context that has ended starts no ssh
  - [x] `TestWireRepoOverSSHProcess`: an update and a comparison over a stand-in that runs the real remote side in its own process. The stand-in gives its command line to a shell, as a server does, and the directory's name contains a space, a quote, a backslash, `!`, `;` and `$(…)`
- [x] Run them on the old code and note which fail. `dialSSH` still takes a context at this point, so the stuck-process test passes one until step 3 removes it. The stuck process holds the old code for its full 60 seconds

### Step 3: Connection fix
- [x] `WireClient.Close`: a field made with `sync.OnceValue(t.Close)` runs the close once, keeps its error and makes later callers wait. It replaces the `transport` field. `closed` is set first, so new requests are refused at once
- [x] `WireClient.call`:
  - [x] after taking the lock, return the context's error if it has ended
  - [x] replace the watching goroutine with `context.AfterFunc`, and defer its stop function. The comment says why: the scan's context ends before the session does
- [x] `dialSSH`: drop the context parameter and use `exec.Command`. The `//nolint:gosec` note for G204 stays as it is: step 1 makes its claim of a validated address true, here and in `pkg/wire_client_shell.go`
- [x] `sshTransport.Close`: start a timer that kills the process after `sshCloseGrace` (2 seconds), wait for the process, stop the timer
- [x] `wireSession.Client`: return the context's error before anything else. Its comment says that the process belongs to the session
- [x] The five tests pass with the race detector, and so does the rest of `pkg`

### Step 4: Viewer tests
- [x] Build the old tests with the race detector, and keep that binary for the comparison in e-
- [x] `driveUntilQuit`: wrap the simulated screen so that its `Init` queues the key, then call `runScreen` directly. The goroutine, the ticker and the retries go

### Step 5: Hook
- [x] Add `run_govulncheck` above the code that looks for Go files, and below the call to CwF's parts. It tells apart success, exit 3 (vulnerabilities found), any other exit (no result), and a scanner that is not installed (a warning with the command to run by hand, and the commit goes on)
- [x] In the exit for commits without Go files: if `go.mod` or `go.sum` is staged, run the scan and exit. Otherwise print today's line and exit
- [x] Replace the old scan block with a call to the function, in the same place
- [x] Update the comment at the top of the hook, which says that only Go files are checked

### Step 6: CI
- [x] Last step of the `test` job, named "Scan for known vulnerabilities": `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...`, with `if: ${{ !cancelled() }}` so that it also runs after a failed step

### Step 7: Whole tree
- [x] `gofmt`, `go vet`, `golangci-lint run ./...`, `go test ./...` and `go test -race -short ./...`
- [x] Read the diff against this plan

The change to the hook takes effect in the commit that contains it, so that commit is already checked by the new version.

## Code Changes
The two parts where a small slip brings a race back:

### Before
```go
done := make(chan struct{})
defer close(done)
go func() {
	select {
	case <-cancelCh:
		_ = c.Close() // can be chosen even when done is ready too
	case <-done:
	}
}()
```

### After
```go
// Nothing is sent yet, so an ended context must not close the client.
if err := ctx.Err(); err != nil {
	return fmt.Errorf("%s: %w", kind, err)
}
…
stop := context.AfterFunc(ctx, func() { _ = c.Close() })
defer stop()
```
The check comes after the lock is taken. Before it, a context could still end while the request waits.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

**If you must defer work**:
1. Get user approval with clear rationale
2. Update success criteria to reflect descoped work
3. Create follow-up task immediately
4. Document deferral in Actual Results section

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All seven steps done, 142 production lines against 135 planned. The plan missed the user documentation for the new address rule; f- added it.

## Lessons Learned
Rehearsing the whole change in a throwaway clone made f- short, and the order of the steps was already known to work.
