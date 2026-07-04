# Graceful interrupt on storage stall - Design
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Define the design for two independent fixes that let `dcfh` exit promptly on Ctrl-C when a hash worker is blocked in a slow/erroring read, without weakening the atomic-rename integrity model.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Problem Recap (root cause)
On Ctrl-C the signal context is cancelled, and three of four pipeline stages (compare, reorder, write) unwind on `<-ctx.Done()`. The hash stage does not: `hashPool.Run` calls `wg.Wait()` unconditionally (`pkg/hash_pool.go:60`), and a worker parked **inside** `file.Read()` only checks `ctx` *between* reads (`pkg/hash.go:197`, `pkg/hash_pool.go:80`). So one stuck read blocks `hashPool.Run` → blocks `RunUpdatePipeline`'s outer `wg.Wait()` (`pkg/pipeline_update.go:91`) forever. Separately, `signal.NotifyContext` (`cmd/dcfh/root.go:224`) keeps the handler installed after the first signal, suppressing the default disposition, so a second Ctrl-C is swallowed — no escape hatch. Verified live 2026-06-21 (btrfs on a budget SSD stalling in `wbt_wait`).

## Key Decisions

### Decision 1 — Hash-pool join races `ctx.Done()` (defect 1)
- **Decision**: In `hashPool.Run`, move the worker `wg.Wait()` into a goroutine that closes a `done` channel, then `select` between `done` and `ctx.Done()`. On `done`: close `output`, drain `errCh`, return the first error (today's behaviour). On `ctx.Done()`: return `ctx.Err()` **without** closing `output`.
- **Rationale**: A worker stuck in an uninterruptible/slow `read()` cannot reach its own `ctx` check; the only way to stop *waiting* on it is to stop joining it. The process is unwinding, so abandoning the worker goroutine is acceptable — it dies with the process, or self-heals (returns and exits via its existing `select { <-ctx.Done(); output<- }`) when the read finally returns.
- **Why leave `output` (i.e. `hashedCh`, wired at `pipeline_update.go:69`) open on cancel**: a late-returning worker may still execute its send `select` (`hash_pool.go:96-100`, whose `<-ctx.Done()` arm lets it exit without sending); if we had closed `output` it could panic on send-on-closed. Leaving it open is safe because the only consumer of `hashedCh` (`reorderBuffer.Run`, which multiplexes `bypassCh`+`hashedCh`) already returns on `<-ctx.Done()` (`pkg/reorder_buffer.go:36`) regardless of input and no longer reads it. `errCh` is buffered to `workers` (`hash_pool.go:49`), so an abandoned worker's error send never blocks.
- **Trade-offs**: Leaks one worker goroutine + the `done`-closing goroutine (itself blocked on `wg.Wait()`) + their channels for the lifetime of the stuck read (bounded: one per stuck read, self-healing once the read returns). Safe **only** under the one-shot-CLI precondition that the process exits and reaps them; a future long-lived/daemon consumer of `RunUpdatePipeline` would accumulate unbounded leaks across cancellations and must revisit this. No change to the success path. Does **not** interrupt the read itself.
- **Implementation directive**: carry the process-exit invariant into an inline comment at the `hashPool.Run` `select` so a future reader copying the abandon-and-leave-open idiom knows what makes it safe.

Shape (illustrative — concurrency-critical, so sketched):
```go
done := make(chan struct{})
go func() { wg.Wait(); close(done) }()
select {
case <-done:
    close(hp.output)
    close(errCh)
    for err := range errCh { return err }
    return nil
case <-ctx.Done():
    return ctx.Err() // leave hp.output open; downstream already exited on ctx
}
```

### Decision 2 — Two-stage signal handling (defect 2)
- **Decision**: Replace the single-shot `signal.NotifyContext` with an explicit handler: first signal cancels the context (graceful) and prints a one-line notice; second signal calls `exit(130)`. Factor the loop into a pure, dependency-injected function so it is unit-testable without real signals or process exit.
- **Rationale**: `NotifyContext` cannot express "second signal force-exits" — it cancels once and leaves the handler installed, permanently suppressing the default disposition. Explicit handling restores an escape hatch and keeps the graceful-first behaviour.
- **Testability (top priority)**: the core is a pure function over injected seams — a signal-source channel, the `cancel` func, a `notify` func, and an `exit func(int)`. The unit test drives it with a fake channel and a capturing `exit`, asserting first-signal→`cancel`, second-signal→`exit(130)`. No `os.Exit` in the tested path.
- **Signal-delivery robustness (must-fix)**: the wiring must use `signal.Notify` with a channel **buffered ≥ 2** so a second Ctrl-C arriving while the goroutine is between the first signal's `notify()`/`cancel()` and looping back to `<-sigCh` is not dropped — a dropped second signal would defeat the escape hatch this decision exists to provide.
- **Signature & cancel ownership**: `setupSignalContext` keeps its `(context.Context, context.CancelFunc)` return, so the `dcfh.go` wiring (`dcfh.go:55-57`, plus its `defer cancel()` and error-path `cancel()`) is unchanged. `cancel` then has two callers — the caller's defer and the signal goroutine — which is safe (`context.CancelFunc` is idempotent).
- **Trade-offs**: Slightly more code than `NotifyContext`; preserves the existing SIGINT/SIGTERM/SIGPIPE set and the first-signal-cancels semantics.

Shape (illustrative):
```go
// pure, testable core
func handleSignals(sigCh <-chan os.Signal, cancel context.CancelFunc, notify func(), exit func(int)) {
    <-sigCh; notify(); cancel() // first: graceful
    <-sigCh; exit(130)          // second: force
}
// setupSignalContext wires real signal.Notify + stderr notice + os.Exit and starts the goroutine.
```

## System Design

### Component Overview
- **`hashPool.Run` (`pkg/hash_pool.go`)**: gains the `done`-vs-`ctx` select; unchanged on the success path. Sole owner of `output`/`errCh` close semantics.
- **`setupSignalContext` / `handleSignals` (`cmd/dcfh/root.go`)**: split into a wiring function (impure, starts goroutine) and a pure loop (`handleSignals`) for testability. `cmd/dcfh/dcfh.go` wiring is unchanged (still `setupSignalContext()` → context → `rootCmd.SetContext`).
- **Test seam reuse**: `withHashPreReadHook` / `swapFn` (`pkg/fault_inject_test.go`) already exist (Tasks 23/27) — defect-1 test blocks a worker in the pre-read hook, then cancels.

### Data Flow (cancel path)
1. Ctrl-C → `handleSignals` receives first signal → `notify()` (stderr) + `cancel()`.
2. `ctx` cancelled → compare/reorder/write stages return on `<-ctx.Done()`.
3. `hashPool.Run` select takes `<-ctx.Done()` → returns `ctx.Err()` immediately, leaving `output` open; any worker stuck in `read()` is abandoned.
4. `RunUpdatePipeline`'s `wg.Wait()` now unblocks → returns `ctx.Err()`; `performPipelineScan` sees `ctx.Err() != nil` → `operationSuccessful` stays false → `finaliseMainIndex` takes the !ok branch (temp removed, **no** rename) → `main.idx` preserved.
5. If the user is impatient, a second Ctrl-C → `exit(130)` (best-effort; cannot reap a thread still in D-state).

**Division of labour between the two fixes** (the reason they ship together, not just "both small"): Defect 1 makes the *first* Ctrl-C sufficient in the common case (stuck/slow **read**) — the pipeline unwinds as soon as the read returns. Defect 2 is the universal escape hatch for everything Defect 1 cannot reach — notably the **write** stage parked in `fsync` (D-state), where `cancel()` fires but `RunUpdatePipeline`'s `wg.Wait()` still blocks on the stuck write goroutine until fsync returns; there the *second* Ctrl-C is what gets the user out. Defect 1 alone leaves write-stalls hanging on the first Ctrl-C; Defect 2 alone leaves the common read case needing a force-kill. Shipped together they cover both.

## Interface Design
- **No public API change.** `Repo`/`MetaStore` surfaces, CLI flags, exit codes (other than the new force-exit 130) and on-disk formats are untouched.
- **Internal**: one new unexported pure function `handleSignals(...)`; `hashPool.Run` internals only. No new exported symbols.

## Constraints
- Unix signal semantics: `signal.Notify` suppresses default disposition while registered — hence the explicit second-signal exit.
- Integrity model unchanged: no new code path writes a live index; cancel still routes through temp-removal, never a partial promote (preserves the "main index only on complete success" invariant).
- Concurrency safety: cancel path must never `close(output)` (send-on-closed hazard); verified under `-race`.
- Hard limit (documented, not solvable here): neither fix interrupts a thread genuinely in uninterruptible D-state (slow `read`, or the write stage parked in `fsync`). These convert "infinite hang" into "exits as soon as the kernel releases the thread". Write-path/fsync burst mitigation is the separate "chunked index writes with fsync barriers" backlog item; drive/FS choice is operator-owned.

## Decomposition Check
- [ ] **Time**: >1 week? No.
- [ ] **People**: >2 people? No.
- [ ] **Complexity**: 3+ distinct concerns? No (two small, related fixes).
- [ ] **Risk**: High-risk needing isolation? No.
- [x] **Independence**: Parts separable? Yes — but both are small and ship together.

**Verdict**: 1 signal; no decomposition.

## Validation
- [x] Design review completed (Step 8 map/reduce — 4 reviewers: improvements, misalignment, robustness, security; all clean verdicts, no blockers). Applied: buffered signal channel ≥ 2; signature/cancel-ownership note; abandon-and-leave-open precondition + inline-comment directive; read-vs-write division of labour. Security: no FR4 findings (Go concurrency/signal fix, no shell/git/env/prompt surface).
- [x] Integration points verified against codebase (hash_pool.go:60/80/96-100/49, pipeline_update.go:69/91/233-237, reorder_buffer.go:36, hash.go:197, root.go:224, dcfh.go:55-57, fault_inject_test.go seams)
- [ ] Architecture approved by user (review gate before exec)

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Design implemented as specified: `hashPool.Run` races the worker join against
`ctx.Done()` (leaving `hp.output` open on cancel); `setupSignalContext` uses a
buffered(≥2) channel + pure `handleSignals`. One design detail surfaced only at
exec — the abandon-on-cancel path also races the `hashPreReadHook` *test* seam
(D1), fixed by making the seam atomic. See `f-implementation-exec.md` and
`j-retrospective.md`.

## Lessons Learned
Abandoning (rather than joining) a goroutine on cancel invalidates the
"return ⟹ quiesced" invariant that callers and tests lean on — a design-level
consequence worth flagging in the design phase for any such change. Full
learnings in `j-retrospective.md`.
