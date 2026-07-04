# Graceful interrupt on storage stall - Implementation Execution
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Execute the two fixes from d-implementation-plan.md / c-design-plan.md and prove them with the tests from e-testing-plan.md.

## Actual Results

### Step 1: Setup
- **Actual**: On branch `bugfix/30-graceful-interrupt-on-storage-stall`, clean tree at baseline `ed17e62c`. Re-read c/d/e plans.

### Step 2: Defect 1 — hash-pool join races ctx.Done()
- **Planned**: In `hashPool.Run`, move `wg.Wait()` into a goroutine closing a `done` channel; `select` on `done` vs `ctx.Done()`; on cancel return `ctx.Err()` leaving `hp.output` open, with the one-shot-CLI invariant comment.
- **Actual**: Implemented exactly as planned in `pkg/hash_pool.go`. Success path (`<-done`) unchanged; cancel path (`<-ctx.Done()`) returns `ctx.Err()` without closing `hp.output`; inline comment cites the leave-open rationale and the process-exit precondition.

### Step 3: Defect 2 — two-stage signal handling
- **Planned**: Replace single-shot `signal.NotifyContext` with `context.WithCancel` + `signal.Notify` on a buffered(≥2) channel + a goroutine running the new pure `handleSignals(sigCh, cancel, notify, exit)`. Add `os` import.
- **Actual**: Implemented exactly as planned in `cmd/dcfh/root.go`. `handleSignals` is pure over injected seams; `setupSignalContext` keeps its `(context.Context, context.CancelFunc)` signature so `dcfh.go` wiring is unchanged. First signal prints `interrupting… press Ctrl-C again to force-quit` to stderr + cancels; second `os.Exit(130)`. `os` added to imports.

### Step 4: Tests
- **Actual**:
  - `pkg/hash_pool_cancel_test.go` (new) — `TestHashPool_CancelAbandonsBlockedWorker` (TC-1): parks a worker in the pre-read hook on a test-controlled `release` channel, cancels, asserts `runUpdate` returns within 2s (Fatals on the pre-fix hang), then releases the worker. Passes; passes under `-race` ×10.
  - `cmd/dcfh/signal_test.go` (extended) — `TestHandleSignals_TwoStage` (TC-2) + `TestHandleSignals_FirstSignalGracefulOnly` (TC-3): drive `handleSignals` over a fake channel + capturing `exit`; assert first→cancel(no exit), second→exit(130). No real signals / no real `os.Exit`.

### Step 5: Validation
- **Actual** — all gates green:
  - `make build` — dcfh, dcfhfind, dcfhfix all build.
  - `go test ./pkg/... ./cmd/...` — pass.
  - `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...` — pass (full suite); cancel-path tests clean ×12+ runs.
  - `golangci-lint run ./...` — 0 issues (gosec floor included).
  - `govulncheck ./...` — 0 applicable vulnerabilities.

## Deviations from Plan

### D1 — `-race` regression in an existing test forced an atomic test seam (in scope, fix contained)
The planned defect-1 change broke a previously-relied-upon invariant: *"`runUpdate` returning ⟹ all hash workers stopped."* Because `Run` now returns on `ctx.Done()` without joining workers, a cancelled hash worker can loop back (Go `select` randomness picks the `input` arm over `ctx.Done()`) and read the `hashPreReadHook` test seam **after** `runUpdate` has returned — racing the test's `t.Cleanup` that restores the seam. This surfaced as a hard `-race` failure in the existing `TestScanEdge_MidScanCancel_NoPartialPromotion` (confirmed pre-change passes 3/3 under `-race`; post-change fails ~2/3). The plan's reviewers reasoned carefully about `hp.output` but did not consider the test seam, because in **production** `hashPreReadHook` is `nil` and never assigned — production is genuinely race-free.

**Fix** (beyond the planned `hash_pool.Run` edit):
- `pkg/io_seam.go`: `hashPreReadHook` changed from a plain `func(string)` var to `atomic.Pointer[func(relPath string)]`, with a comment explaining that an abandoned worker may read it concurrently with test teardown (the `fs*` seams need no such treatment — they sit on the always-joined write/rename stage).
- `pkg/hash_pool.go` `hashEntry`: call site changed to `if hook := hashPreReadHook.Load(); hook != nil { (*hook)(relPath) }` — one relaxed atomic pointer load per file (negligible vs the MB-scale read it guards).
- `pkg/fault_inject_test.go` `withHashPreReadHook`: stores/restores via `hashPreReadHook.Store/.Load` instead of the plain-assignment `swapFn` (which stays for the `fs*` seams).

A `ctx` pre-check was considered and rejected: it narrows but cannot eliminate the race (no happens-before edge), whereas the atomic seam makes the access race-free by construction. No production behaviour change.

### D2 — CHANGELOG entry deferred to rollout (convention, not a gap)
The d-plan noted "note in CHANGELOG at exec". The repo's CHANGELOG `## Task N` entries are rich completion summaries (wall-clock-vs-estimate, completion date, retrospective notes) authored at the rollout phase. Writing one mid-workflow (before g-testing-exec) would be premature and inconsistent with every prior task. Deferred to `/cwf-rollout`.

## Blockers Encountered
None. The `-race` regression (D1) was diagnosed and fixed within the phase.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed.
- [x] All success criteria from a-task-plan.md met (SC1–SC5; see Validation).
- [x] b-requirements not used (no separate requirements phase for this task).
- [x] All design guidance in c-design-plan.md followed (two fixes; leave-output-open; buffered≥2; pure handleSignals).
- [x] No planned work deferred without note (CHANGELOG → rollout per convention, D2).

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

## Lessons Learned
- An abandon-on-cancel design silently revokes the "join ⟹ quiesced" guarantee that test harnesses lean on. Any **test-controlled** global a leaked worker can still touch must be synchronised (atomic), even when the production value is inert — the race lives at the test boundary, not in production.

## Security Review

**State**: no findings

I now have the complete changeset. Let me reason through the threat categories.

This task is a Go concurrency/signal bugfix. The production changes are:

1. `cmd/dcfh/root.go` — two-stage signal handling (`handleSignals` + rewritten `setupSignalContext`).
2. `pkg/hash_pool.go` — `Run` races worker join against `ctx.Done()`; `hashEntry` uses atomic seam load.
3. `pkg/io_seam.go` — `hashPreReadHook` changed to `atomic.Pointer`.

Plus test files, plan docs, and a BACKLOG entry.

**Category (a) — Bash injection / unsafe command construction.** No shell invocation anywhere in the diff. No `system()`, no `exec`, no command string construction. None of the Go code shells out. Not applicable.

**Category (b) — Perl helpers consuming git/user output.** No Perl in this changeset. Not applicable.

**Category (c) — Prompt injection via user-supplied strings.** The signal-notice string `"interrupting… press Ctrl-C again to force-quit"` is a static literal printed to stderr — no interpolation of user data. No `{arguments}` substitution, no task-description flow into LLM context. The plan/exec markdown docs are CWF process artefacts authored by the workflow, not untrusted external content fed into a downstream model at runtime. No new prompt-injection surface.

**Category (d) — Unsafe environment-variable handling.** No env vars read or written. `os.Exit(130)`, `os.Stderr`, `os.Signal` are the only `os` uses; none touch `os.Getenv`, paths fed to `chmod`/`rm`, or clone URLs. Not applicable.

**Category (e) — Pattern-based risks (safe-here-but-risky-elsewhere).** This is where the substantive review lives. Two patterns warrant the safe-here framing:

1. **Abandon-worker-and-leave-`output`-open on cancel** (`hash_pool.go:72-83`). This deliberately leaks a goroutine + channel set per cancellation. It is safe here because dcfh is a one-shot CLI — the process exits and reaps the abandoned worker. The code already documents this precondition inline. This is a correctness/resource pattern, not a classic injection security concern, but it is exactly the "safe because of a callsite invariant" shape: if `RunUpdatePipeline` were ever reused in a long-lived/daemon consumer, repeated cancellations would leak unbounded goroutines (a resource-exhaustion / DoS-adjacent risk). The inline comment already carries the required framing ("A long-lived consumer would leak one set per cancel and must revisit this"). No action needed; the invariant is documented at the callsite per the do-instead guidance.

2. **Two-stage signal, second-of-any force-exits** (`root.go:66-72`). `os.Exit(130)` on the second signal bypasses deferred cleanup (including `defer cancel()` and any temp-file cleanup). This is intentional (force-quit). It is safe with respect to on-disk integrity because the atomic-rename model never promotes a partial `main.idx` — a force-exit during a temp write just leaves an orphan temp file, not a corrupt live index. The "second of any registered signal force-exits" semantics (including a benign SIGPIPE consuming the first slot) is documented and bounded. No security concern: `exit` is an injected seam, the only caller passes `os.Exit`, and there is no path where attacker-controlled data selects the exit code.

I also checked the seam-hardening change: `hashPreReadHook` moving to `atomic.Pointer` is test-infrastructure correctness (fixing a `-race` failure), with the production invariant preserved — the seam is still never assigned outside `_test.go`, and the `io_seam.go` comment reaffirms the "never assigned in production" invariant that keeps it from being an index-write override vector. No weakening of that security-relevant invariant.

No secrets, no auth surface, no new file-open from untrusted paths, no network. The diff is a contained concurrency/signal fix.

Verdict: no actionable security findings. The two pattern-risk items are already correctly framed and documented inline in the code, so they are observations confirming good hygiene rather than findings requiring change.

```cwf-review
state: no findings
summary: Go concurrency/signal bugfix; no FR4 (a)-(d) surface. Two (e) pattern-risks (abandon-worker leak, force-exit-on-2nd-signal) are safe under the one-shot-CLI invariant and already documented inline per the do-instead guidance.
```
