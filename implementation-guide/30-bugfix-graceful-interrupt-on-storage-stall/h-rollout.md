# Graceful interrupt on storage stall - Rollout
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Land task 30 on `main`: two independent fixes that make `dcfh` exit promptly on
Ctrl-C when a hash worker is parked in a slow/erroring read — (1) `hashPool.Run`
races the worker join against `ctx.Done()`, (2) two-stage SIGINT handling
(first cancels, second `os.Exit(130)`).

## Deployment Strategy
### Release Type
- **Strategy**: Single linear fast-forward squash to `main` (no phased/canary
  rollout). This is a developer-facing library/CLI repo, not a running service:
  "deploy" means the change becomes part of the trunk and ships in the next
  tagged build. There is no user cohort to ramp, no live traffic to canary.
- **Rationale**: Production footprint is 72 insertions / 17 deletions across 3
  files. The behavioural surface is two narrow changes: `hashPool.Run` now
  returns `ctx.Err()` on cancel instead of blocking forever on a stuck worker
  (strictly *adds* a prompt-exit path — the success path is byte-identical), and
  the signal handler gains a second-signal force-exit escape. The
  `io_seam.go` `hashPreReadHook` move to `atomic.Pointer` is test-infrastructure
  correctness (it is `nil` in production, never assigned outside `_test.go`), so
  it is behaviour-neutral for any real caller. No on-disk format change, no
  config/flag surface, no migration.
- **Rollback Plan**: `git revert` the squash commit. The change is self-contained
  (three small production edits + new `pkg/hash_pool_cancel_test.go`, extended
  `signal_test.go`/`fault_inject_test.go`) with no migration and no on-disk
  format change, so a revert is clean and leaves no residue.

### Pre-Deployment Checklist
- [x] Code review completed and approved — CWF changeset security review on both
      exec phases returned **no findings**; the two category-(e) pattern-risks
      (abandon-worker leak, force-exit-on-2nd-signal) are safe under the
      one-shot-CLI invariant and documented inline.
- [x] All tests passing (unit, integration, system) — `go test ./pkg/... ./cmd/...`
      green; `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...` green;
      cancel-path tests clean ×12+ runs; the `-race` regression in
      `TestScanEdge_MidScanCancel` (introduced by defect 1, fixed via the atomic
      seam — see f-exec D1) now passes under `-race`.
- [x] Security scan completed with no critical issues — `golangci-lint run ./...`
      (gosec inside) **0 issues**; `govulncheck ./...` 0 applicable.
- [x] Performance testing validated against requirements — by inspection: one
      relaxed atomic pointer load per hashed file (negligible vs the MB-scale read
      it guards), one goroutine + channel close on the success path, one
      `ctx.Err()` on cancel. None on the hot byte path. No benchmark warranted.
- [x] Documentation updated — process docs (f/g exec) record actual results and
      deviations D1 (atomic seam) / D2 (CHANGELOG deferred here); CHANGELOG
      `## Task 30` entry authored in this phase. No user-facing CLI docs affected.
- [x] Monitoring and alerting configured — N/A for a library/CLI merge; the
      standing CI gate (test + race + lint + govulncheck) is the monitor.
- [x] Rollback plan tested and ready — revert is a single `git revert`; TC-1
      (blocked-worker cancel) and TC-2/TC-3 (two-stage signal) are the regression
      sentinels, so a reintroduced hang surfaces in CI, not silently.

## Rollout Plan
### Phase 1: Limited Release
- **Scope**: Land the task branch on `main` (the trunk). No partial-cohort
  release exists for this repo.
- **Duration**: Immediate; validated by the pre-merge gate.
- **Success Metrics**: Pre-commit + CI gate green (build, `go test`, `-race`,
  `golangci-lint`, `govulncheck`).

### Phase 2: Gradual Rollout
- **Scope**: N/A — no staged user rollout for a developer library/CLI.
- **Duration**: N/A.
- **Success Metrics**: N/A.

### Phase 3: Full Release
- **Scope**: Change is on `main` and included in the next tagged build that
  downstream consumers pick up.
- **Monitoring**: Ongoing CI on `main`.

## Monitoring
### Key Metrics
- **Performance**: No new runtime hot-path cost; no metric to track beyond the
  existing test-suite wall-clock.
- **Errors**: CI test/race/lint/govulncheck status on `main`. TC-1..TC-4 are the
  regression sentinels for the interrupt-promptness and signal-escalation
  guarantees going forward.
- **Business**: N/A.

### Alerting
- A red CI run on `main` is the alert channel; a failure of TC-1 (hang on
  blocked-worker cancel) or TC-2/TC-3 (signal two-stage) flags a regression in the
  interrupt guarantees.

## Rollback Plan
### Triggers
- TC-1..TC-4 become flaky or fail on `main`.
- A `-race` failure reappears on the cancel path (the abandon-on-cancel design
  re-races a test seam).
- A real-world report that `dcfh` hangs on ^C again under a storage stall.

### Procedure
1. **Immediate**: Identify the failing case from CI output (each assertion names
   the invariant it guards).
2. **Rollback**: `git revert` the task 30 squash commit on `main`.
3. **Communication**: Note the revert reason in the commit; no external users to
   notify.
4. **Analysis**: Re-open via `/cwf-implementation-exec` to fix and re-run the
   cancel/signal tests before re-landing.

## Success Criteria
- [x] Deployment completed without issues — both exec checkpoints committed; gates
      green.
- [x] All monitoring metrics within acceptable ranges — CI gate green.
- [x] User feedback positive or neutral — N/A (internal; the change only adds a
      prompt-exit path and a force-quit escape).
- [x] Business objectives met — SC1–SC5 all verified; ^C now exits promptly once
      the kernel releases the stuck read, with a second-^C force escape.
- [x] No rollbacks required.

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance 30
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Rollout is a trunk squash-merge, not a service deployment. All pre-deployment
checks pass: tests + `-race` + `golangci-lint` + `govulncheck` green, both CWF
security reviews "no findings". Production footprint is 72/17 lines across three
files; the rest is tests and process docs. The CHANGELOG `## Task 30` entry
(deferred from exec per D2) is authored in this phase and rides the squash to
`main`. Rollback is a single `git revert` with no migration to unwind. The
hard-limit caveat is recorded honestly: neither fix interrupts a thread genuinely
stuck in uninterruptible D-state — they convert "infinite hang" into "exits as
soon as the kernel releases the thread".

The trunk squash-merge itself is the user's to execute (the workflow never runs a
merge to `main`).

## Lessons Learned
The standard rollout template is service-deployment-shaped (canary %, user
cohorts, business metrics); for a library/CLI two-fix change every staged phase
collapses to "squash to trunk, CI is the monitor, `git revert` is the rollback".
Deferring the CHANGELOG completion summary to this phase (D2) was correct: only at
rollout are the wall-clock-vs-estimate and final-gate facts settled, so the entry
is authored once with real numbers rather than rewritten mid-workflow.
