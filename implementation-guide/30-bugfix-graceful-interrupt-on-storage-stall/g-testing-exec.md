# Graceful interrupt on storage stall - Testing Execution
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Execute the TC-1..TC-4 cases from e-testing-plan.md and verify the two fixes against SC1–SC5.

## Test Results

### Functional Tests

| Test ID | Test Case | Expected | Actual | Status | SC |
|---------|-----------|----------|--------|--------|----|
| TC-1 | `TestHashPool_CancelAbandonsBlockedWorker` (pkg) — worker parked in pre-read hook on a non-ctx release channel; cancel ctx | `runUpdate` returns within 2s (would hang pre-fix) | Returned promptly; PASS, incl. `-race` ×5 | PASS | SC1 |
| TC-2 | `TestHandleSignals_TwoStage` (cmd/dcfh) — fake sigCh + capturing exit | 1st sig → notify+cancel, no exit; 2nd → exit(130) | exitCode==130; PASS | PASS | SC2 |
| TC-3 | `TestHandleSignals_FirstSignalGracefulOnly` (cmd/dcfh) — single signal | cancel called, exit NOT called | PASS | PASS | SC2 |
| TC-4 | `TestSignalHandlingRaceCondition` (cmd/dcfh) — subprocess SIGINT mid-update | `main.idx` present + non-empty after interrupt; no "send on closed channel" | `main.idx` 80104 bytes; no panic/send-on-closed; PASS, incl. `-race` ×3 | PASS | SC3, SC4 |

### Non-Functional Tests

| Dimension | Command | Result | SC |
|-----------|---------|--------|----|
| Concurrency safety | `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...` | Full suite green; no "send on closed channel"; cancel-path tests clean ×12+ runs across the phase | SC4 |
| Regression (mid-scan cancel) | `go test -race … ./pkg/ -run TestScanEdge_MidScanCancel` ×5 | PASS (was failing ~2/3 before the atomic-seam fix; see f-exec D1) | SC4 |
| Build | `make build` | dcfh, dcfhfind, dcfhfix all build | SC5 |
| Lint (gosec floor) | `golangci-lint run ./...` | 0 issues | SC5 |
| Vulnerabilities | `govulncheck ./...` | 0 applicable | SC5 |
| Full suite (plain) | `go test ./pkg/... ./cmd/...` | PASS | SC5 |

## Coverage Report
Function-level (`go tool cover -func`):
- `cmd/dcfh/root.go` `handleSignals` — **100.0%** (both stages exercised by TC-2/TC-3).
- `pkg/hash_pool.go` `Run` — **94.7%** (both the `<-done` success path and the new `<-ctx.Done()` cancel branch hit; uncovered remainder is the success-path error-drain loop).
- `cmd/dcfh/root.go` `setupSignalContext` — **0.0%** — intentional: this is the impure wiring shell (real `signal.Notify` + `os.Exit`), not unit-testable without real signals/process exit. The design deliberately factors the testable logic into the pure `handleSignals` (100%), which is the SC2 target.
- `pkg/hash_pool.go` `hashEntry` — 75.0% (symlink/error branches exercised elsewhere; the new atomic hook-load line is covered).

## Test Failures
None. (The `-race` failure in `TestScanEdge_MidScanCancel_NoPartialPromotion` was diagnosed and fixed during f-implementation-exec — see f-exec Deviation D1 — and now passes under `-race`.)

## Success Criteria Verdict
- **SC1** (blocked-worker cancel returns, not hangs) — TC-1 PASS.
- **SC2** (1st sig cancels, 2nd exits 130) — TC-2/TC-3 PASS; `handleSignals` 100%.
- **SC3** (integrity: interrupted run preserves `main.idx`, no partial promote) — TC-4 PASS (main.idx intact); existing atomic-index suite green.
- **SC4** (no send-on-closed under `-race`) — full suite + cancel-path tests `-race` clean.
- **SC5** (full gate green) — build + plain + race + lint + vuln all green.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout
**Blockers**: None identified

## Lessons Learned
- A 0%-covered impure wiring shell is the *correct* shape when its sole logic has been extracted into a pure, fully-covered core — coverage on the shell would only prove the test framework can install a real signal handler, not that the behaviour is right.

## Security Review

**State**: no findings

The only non-test references are the declaration and the read (`.Load()`). No production `.Store()` — the "never assigned outside _test.go" invariant holds. The seam remains inert in production and cannot be used as an index-write override vector.

## Security review — testing-exec changeset (Task 30)

I reviewed the full changeset (both pages) and verified the production-code claims against the on-disk source rather than trusting the diff's own narrative. This is a Go concurrency/signal bugfix. The testing-exec phase adds: one new pure-Go test (`pkg/hash_pool_cancel_test.go`), an extended `pkg/fault_inject_test.go`, the `hashPreReadHook` atomic-seam hardening (`pkg/io_seam.go` + `pkg/hash_pool.go` call site), the `hashPool.Run` cancel-branch edit, the `root.go` two-stage signal handler, plus CWF process docs (`a`/`c`/`d`/`e`/`f`/`g`/`j` markdown) and a BACKLOG entry.

Reasoning through the threat categories:

**(a) Bash injection / unsafe command construction.** No shell invocation anywhere in the diff — no `system`, `exec`, `os/exec`, or command-string construction. The new Go code does not shell out. Not applicable.

**(b) Perl helpers consuming git/user output.** No Perl in this changeset. Not applicable.

**(c) Prompt injection via user-supplied strings.** The only runtime string literal added is the static stderr notice `"interrupting… press Ctrl-C again to force-quit"` — no interpolation of user data. No `{arguments}` substitution, no task-description flow into LLM context at runtime. The markdown plan/exec/retrospective files are CWF process artefacts authored by the workflow, not untrusted external content fed to a downstream model. Note: the diff embeds the prior implementation-exec phase's own `cwf-review` block inside `f-implementation-exec.md` (lines 741–744 of the `.out`); that is diff *content*, not my verdict, and my emitted block below is the single authoritative one. No new prompt-injection surface.

**(d) Unsafe environment-variable handling.** No env vars read or written. The `os` package uses are `os.Exit`, `os.Stderr`, `os.Signal` only — none touch `os.Getenv`, nor feed paths to `chmod`/`rm`/`open`, nor build clone URLs. Not applicable.

**(e) Pattern-based risks (safe-here-but-risky-elsewhere).** Two patterns warrant the safe-here framing; both are already correctly documented inline, so they are confirmations of good hygiene rather than findings:

1. **Abandon-worker-and-leave-`hp.output`-open on cancel** (`pkg/hash_pool.go`, the `<-ctx.Done()` branch). Deliberately leaks a worker goroutine + the done-goroutine + channels per cancellation. Safe here because dcfh is a one-shot CLI — the process exits and reaps them. Reused in a long-lived/daemon consumer of `RunUpdatePipeline`, repeated cancellations would leak unbounded goroutines (resource-exhaustion / DoS-adjacent). The inline comment already carries exactly this framing ("Safe because dcfh is a one-shot CLI… A long-lived consumer would leak one set per cancel and must revisit this"). No action needed.

2. **Second-of-any-signal force-exits via `os.Exit(130)`** (`cmd/dcfh/root.go`, `handleSignals`). `os.Exit` bypasses deferred cleanup (`defer cancel()`, temp-file removal). Safe with respect to on-disk integrity because the atomic-rename model never promotes a partial `main.idx` — a force-exit mid-temp-write leaves only an orphan temp file, not a corrupt live index (SC3, verified by TC-4). `exit` is an injected seam; the sole production caller passes `os.Exit`, and no attacker-controlled data selects the code. Bounded and documented.

I also verified the testing-phase seam-hardening directly against source: `hashPreReadHook` moving to `atomic.Pointer` is test-infrastructure correctness (fixing a `-race` regression introduced by defect 1's abandon-on-cancel). The security-relevant invariant — "never assigned outside `_test.go`, else it becomes a runtime index-write override vector" — is preserved: `grep` confirms the only non-test references are the declaration and a `.Load()`; there is no production `.Store()`. The `io_seam.go` comment reaffirms this invariant.

No secrets, no auth surface, no new file-open from untrusted paths, no network, no new external input. The test code (`hash_pool_cancel_test.go`, `fault_inject_test.go`) uses only in-process channels and the existing seam harness.

Verdict: no actionable security findings. The two category-(e) pattern-risks are safe under the one-shot-CLI invariant and already framed inline per the "do instead" guidance.

```cwf-review
state: no findings
summary: Go concurrency/signal bugfix + tests; no FR4 (a)-(d) surface. Two (e) pattern-risks (abandon-worker leak, force-exit-on-2nd-signal) safe under one-shot-CLI invariant and documented inline; hashPreReadHook atomic seam preserves the never-assigned-in-production invariant (verified against source).
```
