# Graceful interrupt on storage stall - Plan
**Task**: 30 (bugfix)

## Task Reference
- **Task ID**: internal-30
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/30-graceful-interrupt-on-storage-stall
- **Baseline Commit**: 77709bb55a71c4b6838f19019c37500edbc9f6ce
- **Template Version**: 2.1

## Goal
Make `dcfh` exit promptly on Ctrl-C when a hash worker is blocked in a slow or erroring file read, instead of hanging indefinitely behind the stalled pipeline.

## Success Criteria
- [ ] **SC1**: When a hash worker is parked in `file.Read()` and the context is cancelled, `RunUpdatePipeline` returns (with `ctx.Err()`) rather than blocking forever on `hashPool.Run`'s worker join. Proven by a deterministic test that would hang on today's code.
- [ ] **SC2**: A first SIGINT cancels the context (graceful); a second SIGINT force-exits with status 130. Proven by a unit test on the signal handler's two-stage behaviour (no real signals required).
- [ ] **SC3**: On-disk integrity is unchanged — an interrupted run never promotes a partial `main.idx`; the existing temp-write-then-atomic-rename guarantee still holds (no new code path writes a live index on the cancel path).
- [ ] **SC4**: No goroutine-leak panic — the cancel path must not `close` a channel a late-returning worker could still select-send on (no send-on-closed). Verified under `-race`.
- [ ] **SC5**: Full gate green — all three binaries build; `go test ./pkg/... ./cmd/...` passes; `-race -gcflags=all=-d=checkptr=0` clean.

## Original Estimate
**Effort**: <1 day
**Complexity**: Low–Medium
**Dependencies**: `hashPreReadHook` test seam (already present, from Tasks 23/27); no external deps.

## Major Milestones
1. **Defect 1 — pipeline join**: `hashPool.Run` races the worker `wg.Wait()` against `ctx.Done()`, returning promptly on cancel and leaving its output channel open; deterministic blocked-worker regression test.
2. **Defect 2 — signal escalation**: replace `setupSignalContext`'s single-shot `NotifyContext` with two-stage handling (first signal cancels, second `os.Exit(130)`), with a first-signal user notice; unit test on the two-stage logic.
3. **Verification & honesty**: gate green; design/notes record the D-state caveat (neither fix interrupts a thread genuinely stuck in uninterruptible I/O — they convert "infinite hang" into "exits as soon as the kernel releases the thread").

## Risk Assessment
### High Priority Risks
- **R1 — Test that can itself hang CI**: a regression that drives a real blocked read could wedge the suite.
  - **Mitigation**: use the in-process `hashPreReadHook` seam with a release channel and bound the test with its own timeout/`context.WithTimeout`, so a regression fails fast instead of hanging.
- **R2 — Send-on-closed panic on the cancel path**: abandoning a stuck worker while closing `output` would let a late worker send on a closed channel.
  - **Mitigation**: on cancel, return without closing `output`; the late worker's `select` already has a `ctx.Done()` arm and won't send. Verify under `-race`.

### Medium Priority Risks
- **R3 — Over-eager force-exit**: killing a merely-slow-but-progressing shutdown on a single keypress.
  - **Mitigation**: only the *second* signal exits; first prints a "press Ctrl-C again to force-quit" notice so the escalation is deliberate and discoverable.
- **R4 — Scope creep into write-path/fsync stalls**: the same FS stall can park the write stage in `fsync` (D-state), which this task cannot fix.
  - **Mitigation**: explicitly out of scope; documented as operator-owned (drive/FS) and partially addressed by the separate "chunked index writes with fsync barriers" backlog item.

## Dependencies
- `hashPreReadHook` seam in the hash path (present).
- No external, team, or release dependencies.

## Constraints
- Unix signal semantics (`signal.Notify` suppresses default disposition while registered).
- Must preserve the atomic-rename integrity model — no new live-index write on any path.
- Keep the change minimal: two small, independent fixes plus their tests.
- Cannot interrupt uninterruptible (D-state) kernel I/O — a hard limit owned by the operator's storage, not solvable in userspace.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No (<1 day).
- [ ] **People**: Does this need >2 people? No.
- [ ] **Complexity**: 3+ distinct concerns? No (two tightly-related concurrency/signal fixes).
- [ ] **Risk**: High-risk components needing isolation? No (small, well-bounded, test-backed).
- [x] **Independence**: Can parts be worked on separately? The two defects are independent — but both are small and ship together; independence alone does not justify subtasks.

**Verdict**: 1 signal (independence only); well under the 2-signal threshold. No decomposition — single task.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Both defects fixed as planned in ~2.75h wall-clock (within the `<1 day` estimate).
SC1–SC5 all met: TC-1 proves the blocked-worker cancel returns rather than hangs;
TC-2/TC-3 prove the two-stage signal contract (`handleSignals` 100% covered);
TC-4 confirms `main.idx` integrity across a mid-update interrupt; the full
`-race` gate is clean (no send-on-closed). One unplanned, in-scope addition — the
`hashPreReadHook` atomic seam (D1) — was needed to fix a `-race` regression the
cancel change itself introduced. CHANGELOG deferred to rollout per convention
(D2). Both exec-phase security reviews returned "no findings". See
`j-retrospective.md` for full variance analysis.

## Lessons Learned
An abandon-on-cancel design silently revokes the "join ⟹ workers quiesced"
guarantee that test harnesses rely on; any test-controlled global a leaked worker
can still touch must be synchronised (atomic), even when the production value is
inert. The design-review checklist for goroutine-abandonment changes should
enumerate exactly that shared state. Full learnings in `j-retrospective.md`.
