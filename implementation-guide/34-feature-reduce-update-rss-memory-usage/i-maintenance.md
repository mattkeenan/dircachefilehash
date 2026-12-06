# Reduce update RSS memory usage - Maintenance
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Template Version**: 2.1

## Monitoring
- There is no telemetry, because dcfh is a local CLI.
- To re-check peak RSS after any change to the load, compare or write path, use:
  - the 34.4 harness: `34.4-*/tools/measure.sh` and `rssprobe-34.4.patch`;
  - the Task 33 synthetic corpus, on a disposable copy only.
- Regression signal: incremental update or status above 1.0× `main.idx`, or fresh update above 0.2×.

## Known Issues and Follow-ups (BACKLOG)
- Stream cache.idx through the sorted-refs iterator (Medium).
- Find and remove the status `--json` end-of-run memory spike (Medium).
- Evaluate a lower default GOGC for update and status (Low).
- Flaky `TestWireRepoDiffAndApplyAgainstInProcessRemote`, about 3.5 %, which predates this task.

## Maintenance Notes
- `main.idx` streams through `sortedRefsIterator` only when its refs are verified as `Sorted`. Unsorted or duplicate input falls back to the skiplist (34.3 KD2). The cache overlay is still a skiplist (KD3).
- Measured on go1.27.4. Re-measure after a toolchain bump, because GC changes move the peak.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 34
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
None yet; the task is not released.

## Lessons Learned
None.
