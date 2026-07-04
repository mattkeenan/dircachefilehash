# Graceful interrupt on storage stall - Retrospective
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Template Version**: 2.1
- **Retrospective Date**: 2026-06-21

## Executive Summary
- **Duration**: ~2.75h active wall-clock (estimated: `<1 day` / Low–Medium; within estimate).
- **Scope**: Delivered exactly the two planned fixes (hash-pool cancel join; two-stage signal handling). One in-scope addition (atomic test seam) forced by a `-race` regression; one convention deferral (CHANGELOG → rollout). No feature descoped.
- **Outcome**: Success. All five success criteria met; both exec-phase security reviews "no findings"; full gate green. `dcfh` now exits promptly on ^C once a stalled read returns, with a second-^C force-quit escape.

## Variance Analysis
### Time and Effort
- **Estimated**: `<1 day` overall (no per-phase breakdown; Low–Medium complexity).
- **Actual** (checkpoint-commit timestamps, 2026-06-21):
  - Planning (a): 15:23
  - Design (c): +~4 min
  - Implementation plan (d): +~3 min
  - Testing plan (e): +~2 min
  - Implementation exec (f): → 18:02 (includes the D1 `-race` diagnosis + fix)
  - Testing exec (g): → 18:06
  - Rollout/Maintenance/Retro (h/i/j): documentation phases, minutes each.
- **Variance**: Well under estimate (~2.75h vs `<1 day`). The single time sink was the D1 `-race` regression (diagnosis + atomic-seam fix + 12+ verification runs), which the plan did not anticipate — but it was absorbed inside the implementation-exec phase without a re-plan.

### Scope Changes
- **Additions**:
  - **Atomic `hashPreReadHook` seam (D1)**: not in the plan. Defect 1's abandon-on-cancel silently revoked the "`runUpdate` returns ⟹ workers quiesced" invariant, so an abandoned worker could read the test seam concurrently with teardown — a hard `-race` failure in an existing test. Fixing it (plain var → `atomic.Pointer`) was mandatory to keep the gate green. Contained: test-infrastructure correctness, no production behaviour change.
- **Removals / Deferrals**:
  - **CHANGELOG entry (D2)**: deferred from implementation-exec to rollout, matching the repo convention that `## Task N` entries are completion summaries authored at rollout. Not a gap — authored in the h phase with real wall-clock-vs-estimate numbers.
- **Impact**: None on timeline of note; the addition was absorbed in-phase and the deferral was a convention alignment.

### Quality Metrics
- **Test Coverage**: `handleSignals` 100%; `hashPool.Run` 94.7% (both success and cancel branches hit); `setupSignalContext` 0% by design (impure wiring shell — logic extracted into the pure, fully-covered `handleSignals`). Four deterministic test cases (TC-1..TC-4), all PASS incl. `-race`.
- **Defect Rate**: One defect found *and fixed within the phase* (the D1 `-race` regression the fix itself introduced). Zero known post-completion defects.
- **Performance**: No hot-path cost — one relaxed atomic load per hashed file, one goroutine + close on success, one `ctx.Err()` on cancel. No benchmark warranted (by inspection, per plan).

## What Went Well
- **Deterministic tests over real stalls**: using the in-process `hashPreReadHook` seam + a non-ctx release channel (R1 mitigation) gave a regression that Fatals-on-hang in 2s rather than wedging CI — proving the fix without a real failing disk.
- **The send-on-closed risk (R2) was designed out, not patched**: leaving `hp.output` open on cancel and relying on the worker's existing `ctx.Done()` send-arm meant `-race` was clean on that axis from the first run.
- **Two independent fixes shipped together cleanly**: the pure `handleSignals(sigCh, cancel, notify, exit)` factoring made defect 2 fully unit-testable with no real signals or `os.Exit`.
- **Honesty about the hard limit**: the D-state caveat (no userspace fix for uninterruptible I/O) was stated up front in the plan and carried through to the CHANGELOG, so the fix is not oversold.

## What Could Be Improved
- **The plan reviewers reasoned about `hp.output` but not the test seam**: the D1 race lived at the *test boundary* (a leaked worker touching a test global), which the plan's R2 analysis — focused on production channels — did not surface. A "what shared state can a leaked/abandoned goroutine still touch after the join is skipped?" check belongs in any abandon-on-cancel design review.
- **Estimate had no per-phase breakdown**: fine for a `<1 day` task, but it meant the D1 detour had no baseline to measure against beyond the overall bound.

## Key Learnings
### Technical Insights
- **Abandon-on-cancel revokes the join⟹quiesced guarantee.** The moment `Run` returns without joining workers, any global a still-running worker can touch must be synchronised — even one that is inert (`nil`) in production, because the race lives only in tests. Atomicity, not a `ctx` pre-check, is the fix (a pre-check narrows the window but adds no happens-before edge).
- **Leave-the-channel-open is the correct cancel discipline** when a late producer already guards its send with `ctx.Done()`; closing to "be tidy" is what reintroduces send-on-closed.
- **A 0%-covered function can be the right shape**: `setupSignalContext` is pure wiring around `signal.Notify`/`os.Exit`; extracting the logic into `handleSignals` (100%) is more valuable than a test that only proves a real handler can be installed.

### Process Learnings
- **Deferring the CHANGELOG to rollout was correct** — only at rollout are the final gate and wall-clock-vs-estimate facts settled, so the entry is authored once with real numbers.
- **Diagnosing a self-inflicted regression inside the exec phase (not re-planning) kept momentum** while still recording it as a first-class deviation (D1) rather than a silent fix.

### Risk Mitigation Strategies
- R1 (test-that-can-hang-CI) and R2 (send-on-closed) were both anticipated in the plan and their mitigations held under `-race`. The *un*anticipated risk (test-seam race) is the one worth generalising into the review checklist above.

## Recommendations
### Process Improvements
- Add to the design-review checklist for any goroutine-abandonment change: **"enumerate the shared state a non-joined goroutine can still read/write, and confirm each is synchronised or provably unreachable post-return."**

### Tool and Technique Recommendations
- Keep the in-process fault seam (`hashPreReadHook`) as the standard way to test interrupt/cancel timing deterministically; it proved its worth again here.

### Future Work
- **Chunked index writes (cap bytes-per-writev)** — active BACKLOG item (Medium), from the same 2026-06-21 incident triage. Addresses the *write*-stage `fsync`/`writev` D-state stall that this task explicitly did not cover (R4).

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-06-21
**Sign-off**: Matt Keenan (with Claude Code)

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Planning: `a-task-plan.md`, `c-design-plan.md`, `d-implementation-plan.md`, `e-testing-plan.md`
- Execution: `f-implementation-exec.md` (D1/D2 deviations), `g-testing-exec.md` (TC-1..TC-4 results)
- Rollout/Maintenance: `h-rollout.md`, `i-maintenance.md`
- Key commits: `3ea46e82` (a) … `3363b5aa` (g exec), `3be70485` (h), `35980834` (i)
- CHANGELOG: `## Task 30` entry
