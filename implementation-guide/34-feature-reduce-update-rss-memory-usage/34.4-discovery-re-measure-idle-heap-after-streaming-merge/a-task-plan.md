# Re-measure idle heap after streaming merge - Plan
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Baseline Commit**: d51a0f33b01c84f160ae60f8d8315068086763e1
- **Template Version**: 2.1

## Goal
Measure how much retained-but-idle Go heap is left at the peak after Task 34.3, and decide on that evidence whether Task 34 milestone 5 ("return freed heap to the OS") is worth building or should be closed.

Task 33 measured 0.6–0.75 GB idle heap (`HeapIdle − HeapReleased`) at the incremental peak, mostly skiplist churn. 34.3 removed those skiplists from update and status, and peak RSS fell to 0.30× `main.idx` (incremental) and 0.75× (status at 10 % changed). The idle heap has not been measured since.

## Success Criteria
- [ ] For the four 34.3 NFT-1 runs (fresh update, incremental update, status clean, status at 10 %), the peak is broken down as Go heap in use, idle-not-released heap, other Go runtime memory, and file-backed index pages, on the Task 33 corpus at the baseline commit.
- [ ] A decision for milestone 5, by a rule fixed before measuring: close it if idle-not-released heap at the peak is ≤ 0.1× `main.idx` (≈ 57 MB) in every run. Otherwise, try runtime settings (`GOGC`, `GOMEMLIMIT`) without code changes, and recommend a code change only if one cuts peak RSS by ≥ 10 % with wall time within +5 %.
- [ ] The status-at-10 % peak (407 MiB, the largest remaining) is attributed to its main contributors with a heap profile at the peak.
- [ ] Milestone 6 (zero-copy skiplist keys) is re-checked from the same profiles: does any update or status run still build a skiplist from a loaded index, and how much heap do its keys take?
- [ ] BACKLOG reflects the outcome: the "Return freed heap" and "Zero-copy skiplist keys" items are closed, re-scoped or re-prioritised, and any new finding is added.

## Original Estimate
**Effort**: 0.5 day
**Complexity**: Low
**Dependencies**: Task 33 `rssprobe` harness; the disposable corpus at `/var/tmp/dcfh-t33`; `DCFH_PPROF` live pprof server.

## Major Milestones
1. **Harness check**: the Task 33 harness still runs against the current binary, and samples often enough to catch the peak of a 6–9 s run.
2. **Measure**: the four runs, with a MemStats and RSS timeline and one heap profile at the peak, repeated enough to give a stable figure.
3. **Decide**: apply the decision rule; trial runtime settings only if the rule says so.
4. **Record**: findings, the milestone 5 and 6 decisions, and BACKLOG updates.

## Risk Assessment
### High Priority Risks
- **The harness touches real data** (the Task 33 incident).
  - **Mitigation**: runs only on the disposable copy at `/var/tmp/dcfh-t33`, with the external meta dir, which `--meta-dir` honours since 34.1. Keep the harness's guard checks.
- **The peak is missed.** The runs last 6–9 s, so a 1 s sample can miss the high-water moment, and a heap profile taken off-peak misattributes it.
  - **Mitigation**: sample faster, and check the sampled peak against the kernel high-water mark (`getrusage` max RSS). Treat a gap of more than 10 % as a missed peak.

### Medium Priority Risks
- **Measurement disturbs the result.** The pprof server and profile requests allocate in the measured process.
  - **Mitigation**: compare max RSS with and without `DCFH_PPROF`, and report the difference.
- **Run-to-run noise** makes a small idle heap look significant, or not.
  - **Mitigation**: at least 3 runs per shape, interleaved; report the median and range; the decision uses the worst run.

## Dependencies
- 34.3 merged into the parent branch (done, `d51a0f33`).
- Task 33 corpus and harness. No external dependencies.

## Constraints
- Discovery only: no production code change ships from this task. Runtime settings are tried through environment variables; any code change becomes a BACKLOG item or a later subtask.
- Runs only on the disposable corpus, never on real data.
- Results are comparable with 34.3 NFT-1: same corpus, the same four run shapes, medians of 3.

## Decomposition Check
- [ ] **Time**: no (≈ 0.5 day)
- [ ] **People**: no
- [ ] **Complexity**: no; one measurement question and one decision
- [ ] **Risk**: no; the data-safety risk is handled by the existing harness guards
- [ ] **Independence**: no; the milestone 6 check reuses the same profiles

0 signals triggered. No subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan 34.4
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All five criteria met, two with limits (see f and g):
- Breakdown: valid for incr and statusclean. fresh (RSS counter drift on a 26 MiB process) and status10 (peak after the profiler stops) are recorded limitations.
- Milestone 5: not closed by the rule (worst idle heap 96.5 MiB > 54.3 MiB). The runtime trial was inconclusive, so no code change. Re-scoped to BACKLOG "Evaluate a lower default GOGC for update and status".
- status10 attribution: four sites cover 85.1 % of 121.5 MB of heap in use; the ≈100 MiB end-of-run `--json` spike is unattributed, so it became a BACKLOG item.
- Milestone 6: only status10 still builds a skiplist from a loaded index (the cache, 47.5 MB). Re-scoped to "Stream cache.idx through the sorted-refs iterator".
- Effort: about 0.5 day as estimated, plus extra repeat runs.

## Lessons Learned
- Idle heap at the peak is GC headroom, not garbage left between phases. Measure the in-use/idle split before planning a release-to-OS change.
