# Graceful interrupt on storage stall - Testing Plan
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1

## Goal
Define deterministic tests proving (1) a hash worker blocked indefinitely no longer hangs the pipeline on cancel, and (2) the two-stage signal handler cancels then force-exits — plus regression that integrity and the no-send-on-closed invariant hold.

## Test Strategy
### Test Levels
- **Unit**: `handleSignals` two-stage logic (pure function, injected seams) — `cmd/dcfh`.
- **Integration**: blocked-worker cancel through the real `runUpdate` pipeline using the `withHashPreReadHook` seam — `pkg`.
- **Regression**: existing shutdown/scan-edge/atomic suites + `TestSignalHandlingRaceCondition` (send-on-closed guard).
- **System (manual, documented)**: real `dcfh status` + Ctrl-C / second Ctrl-C on a stalling volume — observational only, not gated (cannot fake D-state deterministically in CI).

### Test Coverage Targets
- **Critical paths**: 100% of the two changed functions' new branches (`hashPool.Run` cancel branch; `handleSignals` first/second-signal paths).
- **Edge cases**: cancel while a worker is unblockable; second signal arriving while first is mid-handler.
- **Regression**: full `go test ./pkg/... ./cmd/...` green, including under `-race`.
- **Determinism**: no test depends on file size / timing races; the wedge is forced via the in-process hook + a test-controlled release channel.

## Test Cases
### Functional Test Cases

- **TC-1 (defect 1, integration)**: `TestHashPool_CancelAbandonsBlockedWorker` — cancel returns instead of hanging.
  - **Given**: `seedMainRepo(t)` + a new file `z.txt`; a `withHashPreReadHook` that, for `z.txt`, closes an `entered` channel then blocks on a test-controlled `release` channel (NOT ctx — simulating an uninterruptible read the worker cannot break out of); `ctx, cancel := context.WithCancel`.
  - **When**: `runUpdate(ctx, …)` is invoked in a goroutine; the test waits for `entered`, then calls `cancel()`.
  - **Then**: `runUpdate` returns within a bounded timeout (e.g. 2s via `select { case <-done: ; case <-time.After(2s): t.Fatal("pipeline hung on a blocked worker — defect 1 regressed") }`). On pre-fix code this Fatals (hang); on fixed code it returns promptly. Afterwards `close(release)` so the abandoned worker exits cleanly (no goroutine left for `-race`/subsequent tests).
  - **Run also under `-race`** — the leave-`hashedCh`-open decision is exactly what `-race`/send-on-closed would catch if mis-implemented.

- **TC-2 (defect 2, unit)**: `TestHandleSignals_TwoStage` — first cancels, second force-exits.
  - **Given**: a fake `sigCh := make(chan os.Signal, 2)`; a `cancelCalled` bool set by a fake `cancel`; a `notifyCalled` bool; a capturing `exit := func(code int){ exitCode = code; … }` (must unblock the test — see note).
  - **When**: `handleSignals` runs in a goroutine; send one signal, observe; send a second.
  - **Then**: after the first signal → `notify` called and `cancel` called, `exit` NOT called; after the second → `exit(130)` called. Assert `exitCode == 130`.
  - **Note**: real `os.Exit` never returns; the injected `exit` seam records the code and signals a channel so the test synchronises without terminating the test binary.

- **TC-3 (defect 2, unit)**: `TestHandleSignals_FirstSignalGracefulOnly` — a single signal cancels but does not exit.
  - **Given/When**: as TC-2 but send only one signal, then assert (with a short settle) `cancel` called, `exit` NOT called. Guards against an accidental single-stage force-exit.

- **TC-4 (integrity regression)**: interrupted run preserves `main.idx` / `cache.idx`.
  - **Given**: an existing repo with a committed `main.idx`.
  - **When**: a scan is cancelled mid-flight (reuse TC-1's mechanism, or the existing interrupted-update path).
  - **Then**: `main.idx` still loads clean (`assertLoadsClean`) and is not a partial/promoted temp; no leftover temp index files in `.dcfh`. (Mostly covered by existing `TestSignalHandlingRaceCondition` asserting `main.idx` present + non-empty after interrupt; this TC records the expectation explicitly for SC3.)

### Non-Functional Test Cases
- **Reliability / integrity**: TC-4 + existing atomic-index fault-injection suite (Task 23) — cancel never yields a corrupt or partial main index.
- **Concurrency safety**: whole suite under `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...`; explicit grep for "send on closed channel" (none expected) — SC4.
- **Security**: `golangci-lint run ./...` (gosec floor) clean; `govulncheck ./...` 0 applicable; exec-phase `cwf-security-reviewer-changeset` → expect no findings (no FR4 surface).
- **Performance**: none required — success path of `hashPool.Run` is unchanged (no new work per entry); no NFR perf target.

### Out of scope (documented, not tested in CI)
- Interrupting a genuine uninterruptible D-state `read`/`fsync` — not reproducible deterministically; the force-exit goroutine-independence is a design guarantee (`handleSignals` runs off-pipeline), asserted at the unit boundary in TC-2 and noted as a manual observational check.
- Write-path/fsync burst mitigation — separate "chunked index writes with fsync barriers" backlog item.

## Test Environment
### Setup Requirements
- Standard `go test` on a Unix-like host; no external services.
- Reuses existing harness: `seedMainRepo`, `writeFile`, `freshFind`, `assertLoadsClean`, `withHashPreReadHook`/`swapFn` (`pkg/fault_inject_test.go`, `pkg/atomic_index_test.go`, `pkg/scan_edge_cases_test.go`).
- No `t.Parallel()` in seam-driven tests (shared package seam vars — NFR per `fault_inject_test.go:14-23`).

### Automation
- `make build` (dcfh, dcfhfind, dcfhfix).
- `go test ./pkg/... ./cmd/...` and `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...`.
- Pre-commit `--new` golangci-lint gate (gosec) on staged Go files; full `golangci-lint run ./...` + `govulncheck` in validation.

## Validation Criteria
- [ ] TC-1 passes (and Fatals on a reverted fix) — SC1.
- [ ] TC-2, TC-3 pass — SC2.
- [ ] TC-4 + existing interrupted-update assertions pass — SC3.
- [ ] Full suite green under `-race`, no send-on-closed — SC4.
- [ ] `make build` + `go test ./pkg/... ./cmd/...` + `golangci-lint run ./...` + `govulncheck` clean — SC5.
- [ ] `cwf-security-reviewer-changeset` verdict recorded (expected: no findings).

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
TC-1..TC-4 executed as planned, all PASS incl. `-race` (see `g-testing-exec.md`).
The deterministic seam-based approach (TC-1 parks a worker on a non-ctx release
channel and Fatals-on-hang in 2s) worked exactly as intended — a regression fails
fast instead of wedging CI.

## Lessons Learned
Bounding an interrupt test with its own deadline + Fatal-on-hang is what makes a
"does it hang?" test safe to run in CI. The planned coverage targets were met;
`setupSignalContext` at 0% is correct-by-design (logic lives in the pure
`handleSignals`). Full learnings in `j-retrospective.md`.
