# Streaming merge-iterator for update and status - Plan
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Baseline Commit**: 57be8bc5180cea4509ec36b267341166293daf71
- **Template Version**: 2.1

## Goal
On the update/status comparison side, stream the old index through a cursor merge of the mapped `main.idx` and `cache.idx`, instead of building it into a skiplist. Residency then stays at a window rather than the whole index.

Source: BACKLOG "Streaming merge-iterator for the update/status comparison side". It re-scopes the old 34.3 (drop-behind), 34.4 (sorted-slice iterator) and 34.6 (zero-copy keys). The detailed analysis is in the BACKLOG entries "Sorted-slice iterator…" and "Release or drop-behind…".

## Success Criteria
- [ ] The update and status comparison side builds no skiplist from `main.idx` or `cache.idx`.
- [ ] Incremental (10 % changed) peak RSS on the Task 33 corpus is < 1.0× `main.idx` (570 MB). The baseline is 1.65 GB, 2.9×. Measure with `rssprobe`.
- [ ] Fresh-update peak stays ≤ 0.2× (now 25 MB). Wall time is within +5 % of baseline on both runs, and `ru_majflt` does not rise materially.
- [ ] A corrupt `main.idx` or `cache.idx` still fails the run. No rename happens, and `main.idx` is unchanged.
- [ ] Results (status categories, written `main.idx`/`cache.idx` bytes) are identical to the baseline across the existing test suite and an A/B on the corpus. The pre-commit gate passes.

## Original Estimate
**Effort**: 2–3 days
**Complexity**: High
**Dependencies**: 34.2 (landed, 57be8bc5); Task 33 `rssprobe` harness and corpus.

## Major Milestones
In order. Each is measured before the next starts.
1. **Cursor merge.** Update and status compare against a merge of sorted views over main and cache, with no skiplist. This is the largest saving (keys and nodes, plus most of the idle heap).
2. **Checksum during the pass.** Verification no longer pre-faults the whole mapping. A mismatch aborts before the rename.
3. **Drop-behind.** Pages behind the cursor are released, so the mapping stays at a window.
4. **Old main mapping released after the rename.**
5. **Re-measure.** Record the idle heap for 34.5.

## Risk Assessment
### High Priority Risks
- **Unsorted or corrupt input gives silently wrong comparisons.** Hwang-Lin assumes sorted input.
  - **Mitigation**: check sortedness during the pass, and treat a failure like a checksum failure: abort before the rename.
- **Deferred checksum lets a corrupt index influence output before detection.** Status prints results and update writes the temp.
  - **Mitigation**: nothing is committed before the rename. Status output timing needs a decision in design: buffer, or fail with partial output.
- **Hidden dependency on skiplist behaviour.** Examples are `GetContext()` via `Find`, random lookups, and mutation of the loaded main.
  - **Mitigation**: audit every consumer on the update/status path before design. Callers outside that path keep the skiplist.

### Medium Priority Risks
- **Drop-behind refault cost.** Dropped pages that are read again (write stage reusing old entries zero-copy) refault.
  - **Mitigation**: record `ru_minflt`/`ru_majflt`. Size the window behind the slowest consumer.
- **Early release of a mapping with live refs** is a fatal fault.
  - **Mitigation**: `MADV_DONTNEED` keeps the mapping valid. Unmap only through the memo refcount.
- **Path-scoped update** reloads `main.idx` in `refreshFsScanCache` (BACKLOG).
  - **Mitigation**: measure it. Fold it in only if it uses the same loader; otherwise leave it in BACKLOG.

## Dependencies
- 34.2 merged into feature/34 (done).
- No external dependencies.

## Constraints
- Hwang-Lin logic unchanged; it consumes `BinaryEntryIterator`.
- No on-disk format change; single writer (`TempIndexWriter`); main and cache stay read-only mmap.
- Callers outside update/status keep skiplist loading (`Mutable` by default).
- Status still hashes and writes `cache.idx`.

## Decomposition Check
- [ ] **Time**: >1 week? No (2–3 days).
- [ ] **People**: >2 people? No.
- [x] **Complexity**: 3+ distinct concerns? Yes: iterator, checksum timing, madvise, mapping lifetime.
- [ ] **Risk**: isolation needed? No. The risks are in one code path and gated by the A/B.
- [ ] **Independence**: separable? Weakly. Drop-behind is pointless without the iterator, and the checksum change is what lets drop-behind work.

1 signal. The user deliberately chose one subtask with ordered milestones (34.2 retrospective re-scope). No further decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All five criteria met. Update and status build no skiplist when the index is sorted. Incremental peak RSS 1647 → 162 MiB (0.30×), and fresh stays at 24 MiB. Corrupt indices still fail the run before any rename. Output is byte-identical to the baseline. Wall time is within run-to-run noise. Done in under a day against a 2–3 day estimate.

## Lessons Learned
The precise BACKLOG analysis from Task 33 made the estimate pessimistic. The risk list missed the status framing cost: `Length()` built a skiplist.
