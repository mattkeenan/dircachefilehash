# Bound the update reorder buffer - Plan
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Baseline Commit**: 9306db3390bdee54976e0735f9d1759d8ba146d0
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, h-rollout.md, i-maintenance.md, j-retrospective.md

## Goal
Bound the update reorder buffer

**Why (intent):** Keep the memory footprint of `update` down on a repository that already has an index. Entries are written in path order. While one large file is hashed, every later entry waits in memory, with no limit, so the peak depends on where a changed file sorts and how long it takes to hash.

**Explicit request:** "create the feature task for the reorder buffer; we need a feature task because we need to make sure we have a good design". Named in the discussion before it:
- a cap on the reorder buffer, which acts as backpressure on the scan;
- "the cap should belong to the buffer, right? not the function that's using the buffer";
- the scan stops at zero free slots and restarts when the buffer has room, without deadlocks.

**Useful?** Yes. Measured at the baseline commit, 500k small files and a 111 MiB `main.idx`: an update after a change to a large file that sorts first peaks at 308 MiB, against 57 MiB when the same file sorts last. That is about 0.5 kB for each waiting entry, so about 1.1 GB in the worst case for a 410 MB index. The cost is a wait in the scan, and possibly a longer update while one very long hash runs. The alternative, doing nothing, leaves the largest known peak in place.
- "a cap on the reorder buffer": without it nothing else in the task has a purpose.
- "the cap should belong to the buffer": costs nothing extra, and saves a second copy of the rule for `status`, which uses the same buffer.
- "without deadlocks": the price of any wait between stages. A hang is worse than the memory it saves.

**Existing code touched:** `pkg/reorder_buffer.go`, `pkg/comparison_sink.go`, `pkg/pipeline_update.go`, `pkg/pipeline_status.go`, and their tests.

## Success Criteria
- [x] The peak memory of an update no longer depends on where a changed large file sorts: first and last in path order differ by no more than a fixed amount, whatever the number of files.
- [x] `update` and `status` produce the same index and output as before.
- [x] No run hangs: not at the limit, not on an interrupt, not when a stage fails.
- [x] Update time is measured before and after, with and without a long hash, and any cost is stated.

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.2 h · b Requirements: 0.3 h · c Design: 0.5 h · d Implementation plan: 0.4 h
- e Testing plan: 0.2 h · f Implementation: 0.6 h · g Testing: 0.5 h · h Rollout: 0.1 h
- i Maintenance: 0.1 h · j Retrospective: 0.3 h · **Total**: 3.2 h
**Complexity**: Medium
**Dependencies**: none outside the repository

## Major Milestones
1. **Design agreed**: the owner has reviewed how the limit works and who waits for whom
2. **Limit in place**: both pipelines use it, and the tests for order, limit and cancellation pass
3. **Measured**: memory and time compared with the baseline

## Risk Assessment
### High Priority Risks
- **Deadlock**: a new wait between stages can stop the pipeline for good.
  - **Mitigation**: the design states why the oldest unwritten entry can always go forward. Tests run at the smallest limits, under the race detector, with a time limit.

### Medium Priority Risks
- **Slower updates**: while the scan waits, a hash worker may have nothing to do.
  - **Mitigation**: measure the time at several limits before choosing one.
- **Hang on cancellation**: a wait that ignores an interrupt keeps the process alive. The scan's present channel sends already ignore it.
  - **Mitigation**: every wait that this task adds or changes also ends on cancellation, with a test.

## Dependencies
- None.

## Constraints
- The index stays in path order, with the same format and atomic replacement.
- No busy-waiting, as the project's rules for goroutines say.
- No new dependency.

## Open Decisions
- What does the limit count: entries, or bytes?
- How large is it, and is it fixed or a configuration option?
- How does the scan learn that there is room: a counting semaphore, or a running total with a wake-up signal?
- Who gives out the sequence numbers: the comparison, as now, or the buffer?
- Is waiting the right answer at all, against keeping runs of unchanged entries in a compact form, or filling in hashes in the file later?
- Do late writes bring index pages back into memory, and does the limit bound that too?

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: no, hours
- [ ] **People**: no
- [ ] **Complexity**: no, one concern
- [ ] **Risk**: no, the deadlock risk is in the one component being changed
- [ ] **Independence**: no

No signal is set, so no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All four success criteria are met; see g-. The task took less than half of the estimate.

## Lessons Learned
Settling the design with the owner first made the plan phases short.
