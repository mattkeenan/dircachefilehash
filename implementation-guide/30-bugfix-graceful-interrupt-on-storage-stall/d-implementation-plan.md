# Graceful interrupt on storage stall - Implementation Plan
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Implement the two fixes from c-design-plan.md: (1) `hashPool.Run` races its worker join against `ctx.Done()`; (2) two-stage SIGINT handling via a pure, injectable `handleSignals`.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/hash_pool.go` — `hashPool.Run` (lines 44-69): replace the unconditional `wg.Wait(); close(output); close(errCh)` block with a `done`-channel-vs-`ctx.Done()` select. Success path unchanged; cancel path returns `ctx.Err()` and leaves `hp.output` (`hashedCh`) open. Add an inline comment citing the one-shot-CLI process-exit invariant.
- `cmd/dcfh/root.go` — `setupSignalContext` (lines 221-225): replace the single-shot `signal.NotifyContext` with `context.WithCancel` + `signal.Notify` on a buffered (≥2) `chan os.Signal`, starting a goroutine that runs the new pure `handleSignals`. Add unexported `handleSignals(sigCh <-chan os.Signal, cancel context.CancelFunc, notify func(), exit func(int))`. Signature `(context.Context, context.CancelFunc)` preserved → `dcfh.go` unchanged. **New import: `os`** (`root.go` currently imports only `os/signal`, not `os`; the after-code adds `os.Signal`/`os.Stderr`/`os.Exit`). `fmt` is already imported. `syscall` already present.

### Supporting Changes
- `pkg/hash_pool_cancel_test.go` (new) — defect-1 regression: block a worker in `withHashPreReadHook`, cancel ctx, assert `RunUpdatePipeline` returns within a bounded timeout (would hang on pre-fix code). Detailed in e-testing-plan.
- `cmd/dcfh/signal_test.go` (extend) — defect-2 unit: drive `handleSignals` with a fake channel + capturing `exit`, assert first-signal→`cancel`, second-signal→`exit(130)`. No real signals, no `os.Exit`.

## Implementation Steps
### Step 1: Setup
- [ ] On branch `bugfix/30-graceful-interrupt-on-storage-stall`; re-read c-design-plan.md decisions.

### Step 2: Defect 1 — hash-pool join (test-first)
- [ ] Add failing/​hang-proving test `TestHashPool_CancelAbandonsBlockedWorker` (bounded by `context.WithTimeout` so a regression fails fast, never hangs CI).
- [ ] Edit `hashPool.Run`: spawn `go func(){ wg.Wait(); close(done) }()`; `select { case <-done: …close+drain+return err; case <-ctx.Done(): return ctx.Err() }`. Do **not** close `hp.output` on the cancel branch. Add the invariant comment.
- [ ] `make build`; run the new test green; run `pkg/` shutdown/scan-edge suites.

### Step 3: Defect 2 — two-stage signal
- [ ] Add `handleSignals(sigCh, cancel, notify, exit)` pure function: `<-sigCh; notify(); cancel(); <-sigCh; exit(130)`.
  - **Signal-set semantics (document inline)**: the two-stage behaviour applies to *any* of the registered signals (SIGINT/SIGTERM/SIGPIPE) in any order — the first of any cancels, the second of any force-exits 130 regardless of which arrived. This preserves the existing three-signal set deliberately (no narrowing/widening). Acceptable for a one-shot CLI; note that a benign SIGPIPE could consume the first slot (Go's runtime already special-cases SIGPIPE on background FDs, so this is rare in practice).
- [ ] Rewrite `setupSignalContext`: `ctx, cancel := context.WithCancel(context.Background())`; `ch := make(chan os.Signal, 2)`; `signal.Notify(ch, SIGINT, SIGTERM, SIGPIPE)`; `go handleSignals(ch, cancel, func(){ fmt.Fprintln(os.Stderr, "interrupting… press Ctrl-C again to force-quit") }, os.Exit)`; `return ctx, cancel`.
- [ ] Add `TestHandleSignals_TwoStage` unit (fake channel + capturing exit).
- [ ] `make build`; run new unit green.

### Step 4: Documentation
- [ ] Inline comments only (invariant at the `Run` select; doc-comment on `handleSignals`/`setupSignalContext`). No user-facing docs change (behaviour: ^C now exits promptly; second ^C force-quits — note in CHANGELOG at exec).

### Step 5: Validation
- [ ] `make build` (dcfh, dcfhfind, dcfhfix).
- [ ] `go test ./pkg/... ./cmd/...`.
- [ ] `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...` — special attention to no "send on closed channel".
- [ ] `golangci-lint run ./...` (gosec floor) + `govulncheck ./...`.
- [ ] `cwf-security-reviewer-changeset` (exec phase) — expect no findings (Go concurrency/signal, no FR4 surface).

## Code Changes
### Defect 1 — `pkg/hash_pool.go` `Run` (before)
```go
wg.Wait()
close(hp.output)
close(errCh)
for err := range errCh {
    return err
}
return nil
```
### Defect 1 — after
```go
done := make(chan struct{})
go func() { wg.Wait(); close(done) }()

select {
case <-done:
    close(hp.output)
    close(errCh)
    for err := range errCh {
        return err
    }
    return nil
case <-ctx.Done():
    // Cancelled: a worker may be parked inside an uninterruptible/slow
    // read() it cannot break out of. Stop *waiting* on it rather than
    // hang the pipeline. Leave hp.output (hashedCh) OPEN — a late worker
    // still selects on ctx.Done() (worker(): the send select) and won't
    // send, so closing would risk send-on-closed; the only consumer
    // (reorderBuffer) has already returned on ctx. Safe because dcfh is a
    // one-shot CLI: the abandoned worker + this done-goroutine die with
    // the process. A long-lived consumer would leak per cancel and must
    // revisit.
    return ctx.Err()
}
```

### Defect 2 — `cmd/dcfh/root.go` (before)
```go
func setupSignalContext() (context.Context, context.CancelFunc) {
    return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE)
}
```
### Defect 2 — after
```go
// handleSignals implements two-stage interrupt: the first signal cancels
// (graceful), a second force-exits. Pure over injected seams for testing.
func handleSignals(sigCh <-chan os.Signal, cancel context.CancelFunc, notify func(), exit func(int)) {
    <-sigCh
    notify()
    cancel()
    <-sigCh
    exit(130) // 128 + SIGINT
}

func setupSignalContext() (context.Context, context.CancelFunc) {
    ctx, cancel := context.WithCancel(context.Background())
    ch := make(chan os.Signal, 2) // buffered >=2 so a fast second ^C isn't dropped
    signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE)
    go handleSignals(ch, cancel,
        func() { fmt.Fprintln(os.Stderr, "interrupting… press Ctrl-C again to force-quit") },
        os.Exit)
    return ctx, cancel
}
```

## Test Coverage
**See e-testing-plan.md for complete test plan.** Summary: defect-1 blocked-worker cancel regression (pkg, bounded timeout, **also run under `-race`** since the leave-open decision is exactly what `-race` would catch if mis-implemented); defect-2 `handleSignals` two-stage unit (cmd/dcfh); plus the existing `TestSignalHandlingRaceCondition` (send-on-closed guard) and scan-edge/shutdown suites as regression. Note for the testing plan: the force-exit path runs in a goroutine **independent** of the pipeline, so a second signal fires `exit(130)` even while the main goroutine is blocked in `RunUpdatePipeline`'s `wg.Wait()` behind a stuck write/fsync — record this (unit boundary covers the logic; the goroutine-independence is the design guarantee, optionally a documented manual check).

## Validation Criteria
**See e-testing-plan.md.** Maps to SC1 (defect-1 test returns, not hangs), SC2 (defect-2 unit), SC3 (integrity — interrupted run leaves `main.idx` intact, covered by existing interrupted-update assertions), SC4 (`-race`, no send-on-closed), SC5 (full gate green + lint/vuln).

## Scope Completion
**IMPORTANT**: Complete both fixes + both tests before marking Finished. No deferral expected (small, bounded). Out of scope (explicitly, not deferred): write-path/fsync stall mitigation → separate "chunked index writes with fsync barriers" backlog item; interrupting genuine D-state I/O (kernel limit, operator-owned).

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All planned steps executed as written (the three production edits + the two test
files). The plan's before/after snippets matched the implementation; the only
addition beyond the plan was the `hashPreReadHook` atomic-seam change (D1),
required to keep the `-race` gate green. See `f-implementation-exec.md`.

## Lessons Learned
The implementation plan's file list and step ordering held up; the miss was not
in the steps but in an unstated invariant (a leaked worker touching a test seam)
that only `-race` exposed. Full learnings in `j-retrospective.md`.
