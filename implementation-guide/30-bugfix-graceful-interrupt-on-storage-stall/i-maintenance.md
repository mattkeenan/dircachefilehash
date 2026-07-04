# Graceful interrupt on storage stall - Maintenance
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Keep the two interrupt fixes healthy over time: TC-1..TC-4 are permanent
regression sentinels for "^C exits promptly", and three invariants must not drift
— (1) the cancel path must never `close(hp.output)`, (2) `hashPreReadHook` must
stay test-only, (3) the abandon-on-cancel design is only safe in a one-shot
process.

## Monitoring Requirements
### System Health
- **Uptime / Performance / Resource Usage**: N/A — library/CLI, not a running
  service. The only "health" signal is CI status of the `pkg` and `cmd/dcfh` test
  packages on `main`.

### Application Metrics
- **CI signal**: `go test ./pkg/... ./cmd/...` and `go test -race
  -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...` must stay green. TC-1
  (`TestHashPool_CancelAbandonsBlockedWorker`), TC-2/TC-3 (`handleSignals`
  two-stage), TC-4 (`TestSignalHandlingRaceCondition`) are the regression
  indicators.
- **Flakiness**: TC-1 is bounded by its own 2s deadline and Fatals on a hang, so a
  reintroduced unconditional `wg.Wait()` fails fast rather than wedging CI. A
  `-race` flake on the cancel path means a leaked worker is again touching shared
  mutable state — treat as a real concurrency defect (this is exactly the D1
  regression the atomic seam fixed), not a re-run-until-green nuisance.
- **Error Rates**: N/A.

### Alerting Rules
- **Critical**: any TC-1..TC-4 failure on `main`, or a `-race` failure on the
  cancel path — the prompt-exit or no-send-on-closed guarantee has regressed;
  block the offending change.
- **Warning**: `golangci-lint`/gosec flags the seam or the signal handler.
- **Info**: routine — no standing alert.

## Maintenance Tasks
### Regular Maintenance Schedule
- **On every change touching the hash pipeline or shutdown path** (`hash_pool.go`,
  `pipeline_update.go`, `pipeline_status.go`, `cmd/dcfh/root.go`, `io_seam.go`):
  re-run the `pkg` + `cmd` suites incl. `-race`; the cancel/signal tests prove the
  interrupt path still exits.
- **Periodic** (with the repo's normal dead-code / dependency sweeps): confirm
  `hashPreReadHook` still has exactly zero assignment sites outside `_test.go`.
  Command of record: `rg 'hashPreReadHook\s*\.\s*Store|hashPreReadHook\s*=' pkg/`
  → only the `_test.go` `.Store` calls; no production writer.

### Preventive Maintenance
- **Guard the cancel-path invariant**: `hashPool.Run` must NOT `close(hp.output)`
  on the `ctx.Done()` branch. A late-returning worker still selects on
  `ctx.Done()` in its send; closing the channel would reintroduce a send-on-closed
  panic (R2). The inline comment records this — preserve it on any refactor.
- **Guard the seam INVARIANT**: `hashPreReadHook` (now `atomic.Pointer`) must never
  be assigned from non-test code, and must never be wired to an env var / config
  key / CLI flag. Doing so converts a test seam into a runtime
  pre-read-injection / index-write override vector. Documented inline in
  `io_seam.go`; both security reviews flagged this as the category-(e) pattern to
  audit on future change.
- **One-shot-process precondition**: the abandon-worker-and-leave-output-open
  design leaks a worker goroutine + done-goroutine + channels per cancellation. It
  is safe ONLY because `dcfh` exits after one command and the OS reaps them. If
  `RunUpdatePipeline` is ever reused in a long-lived/daemon consumer, repeated
  cancellations leak unbounded goroutines — the consumer MUST revisit this (the
  inline comment carries the same warning).
- Dead-code audit (see `.cwf/docs/dead-code-audit.md`): `setupSignalContext` reads
  as 0% covered and `hashPreReadHook` as "only `.Load()` in production" — both are
  by design (impure wiring shell; inert seam), not dead code. Note it so a sweep
  does not delete them.

## Incident Response
### Common Issues
- **`dcfh` hangs on ^C again under a storage stall**: first confirm whether the
  stuck thread is in the *read* stage (this task's scope — TC-1 guards it) or the
  *write/`fsync`* stage (out of scope, operator-owned FS/drive). `cat
  /proc/<pid>/task/*/stack` or `ps -o wchan` distinguishes them. A read-stage
  regression means the `ctx.Done()` race in `hashPool.Run` was undone.
- **A second ^C does nothing**: the two-stage handler regressed — check that
  `signal.Notify`'s channel is still buffered ≥2 and that `handleSignals` reads
  the channel twice (first cancels, second `os.Exit(130)`). A single-shot
  `signal.NotifyContext` reintroduces defect 2.
- **`-race` failure on `TestScanEdge_MidScanCancel`**: a leaked worker is racing a
  test global again. Do not paper over with a `ctx` pre-check (rejected in D1 — no
  happens-before); the touched global must be made atomic.

### Troubleshooting Guide
- **Symptom**: an interrupt test fails or flakes after a pipeline/shutdown change.
- **Diagnosis**: read the failing assertion — TC-1 names "returns within 2s",
  TC-2/TC-3 name the two-stage contract, TC-4 names `main.idx` preservation. Map
  back to SC1–SC4 in `a-task-plan.md`.
- **Resolution**: restore the guarded behaviour; re-run `pkg`+`cmd` incl. `-race`.

### Escalation Procedures
- N/A — single-repo developer workflow. "Escalation" is opening a follow-up CWF
  task (e.g. the chunked-writes backlog item for the write-path stall).

## Performance Optimisation
### Optimisation Areas
- None outstanding. The production change adds no hot-path cost: one relaxed
  atomic pointer load per hashed file, one goroutine + channel close on the
  success path, one `ctx.Err()` on cancel.

### Scaling Strategy
- N/A.

## Documentation
### Runbooks
- Re-running the interrupt tests: `go test ./pkg/ -run TestHashPool_Cancel -v` and
  `go test ./cmd/dcfh/ -run 'TestHandleSignals|TestSignalHandling' -v`.
- Full safety gate: `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...`
  then `golangci-lint run ./...`.
- Seam-invariant audit: the `rg` command under Preventive Maintenance.

### Knowledge Base
- Architecture decision: on cancel, `hashPool.Run` abandons a possibly-stuck
  worker rather than joining it, returning `ctx.Err()` and leaving `hp.output`
  open. Safe under the one-shot-CLI invariant; the cost is a per-cancel goroutine
  leak that process exit reaps.
- Hard limit (recorded honestly): neither fix interrupts a thread in
  uninterruptible D-state on a frozen FS — nothing in userspace can. They convert
  "infinite hang" into "exits as soon as the kernel releases the thread", plus a
  second-^C force-quit escape.

## Follow-up Items
- **Backlog (Medium, active)**: "Chunked index writes (cap bytes-per-writev)" —
  the same FS stall can park the *write* stage in `fsync`/`writev` D-state, which
  this task cannot address. Bounding bytes-per-writev is the partial mitigation.
  Filed from the same 2026-06-21 incident triage.

## Success Criteria
- [x] Monitoring defined — CI green on `pkg`+`cmd` incl. `-race` is the single
      signal; TC-1..TC-4 are the sentinels.
- [x] Maintenance procedures documented — cancel-path / seam / one-shot invariants
      with audit command and re-run procedure recorded.
- [x] Common issues documented with resolutions — read-vs-write stall triage,
      second-^C regression, cancel-path `-race` flake captured.
- [x] Follow-up captured — chunked-writes backlog item linked for the write-path
      stall.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 30
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Maintenance for a concurrency/signal bugfix is regression-sentinel upkeep, not
service ops: keep TC-1..TC-4 green (treating any cancel-path `-race` flake as a
real bug), and protect three invariants — no `close(hp.output)` on cancel,
`hashPreReadHook` stays test-only, and the abandon-on-cancel design stays inside a
one-shot process. One follow-up (chunked-writes for the write-path stall) is
already on the backlog.

## Lessons Learned
The maintenance template assumes a deployed service (SLAs, on-call, scaling). For
this fix the durable artefacts are the named invariants a future refactor could
silently break — closing the output channel on cancel, externalising the test
seam, or reusing the abandon-on-cancel pipeline in a daemon — each of which turns
a safe-here pattern into a real defect. Recording those is worth more than
placeholder uptime targets.
