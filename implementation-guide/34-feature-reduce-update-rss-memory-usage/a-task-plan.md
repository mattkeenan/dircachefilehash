# Reduce update RSS memory usage - Plan
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Baseline Commit**: 7239e590a612bd3b345beb8d2939fd4326225d16
- **Template Version**: 2.1

## Goal
Implement the Task 33 fixes so that `dcfh update` (and `status`) peak RSS falls from multiple times `main.idx` size to close to its size, and fix the `--meta-dir` bug that made measuring it unsafe.

Source material: BACKLOG entries "Identified in: Task 33" and `implementation-guide/33-discovery-update-rss-memory-usage/f-implementation-exec.md` (attribution and ranked fixes).

## Success Criteria
- [ ] `dcfh --meta-dir <ext> update|status|diff|dupes`, run from a cwd inside a *different* repo, reads and writes only `<ext>`. A CLI test covers this.
- [ ] Nothing in the update path reloads the index it has just written. Fresh-update peak RSS on the Task 33 synthetic repo (2.25M entries, `main.idx` ≈ 570 MB) is ≤ 0.2× index size (was 2.2×).
- [ ] Incremental (10% changed) peak RSS on the same repo is ≤ 2.0× index size (was 4.2×), measured with the Task 33 `rssprobe` harness.
- [ ] Wall time for both runs is within +5% of the baseline, and `ru_majflt` does not rise materially.
- [ ] `go test ./pkg/...`, the CLI tests and the pre-commit gate (golangci-lint incl. gosec, `-race`) pass. Each fix ships with tests.

## Original Estimate
**Effort**: 4–6 days
**Complexity**: High (the sorted-slice iterator is size L and measure-first; the rest are S–M)
**Dependencies**: Task 33 harness (`tools/rssprobe.go`) and synthetic-repo generator; `zerocopyskiplist` v0.9.0.

## Major Milestones
BACKLOG priority order. Each milestone is measured against the previous one before the next starts.
1. **`--meta-dir` honoured** (Very High, S). Fixed first, because it makes measuring against an external meta dir safe.
2. **No `Stats()` reload after update** (High, S). Count and size come from the write stage.
3. **Retained read-only mappings released or dropped behind** (Medium, M). `MADV_DONTNEED` after verification and behind the merge cursor; release the old main mapping after the rename.
4. **Sorted-slice iterator for read-only loaded indices** (Medium, L). Caller-declared access mode; `SortedRefsIterator` + `MergeIterator`; Hwang-Lin unchanged. Benchmark before committing.
5. **Freed heap returned to the OS between phases** (Low, S). Re-measure first; drop if milestones 2–4 already removed the idle heap.
6. **Zero-copy skiplist keys** (Low). Re-evaluate after milestone 4. Expected outcome: dropped or deferred, because the update/status path no longer builds skiplists.

## Risk Assessment
### High Priority Risks
- **Sorted view mutated or fed unsorted input.** HL gives silently wrong results on unsorted input; an insert into a sorted slice is O(n).
  - **Mitigation**: read-only type with no mutators; O(n) sortedness check at parse time with skiplist fallback; `Mutable` is the default access mode.
- **Harness writes to real data again** (Task 33 incident).
  - **Mitigation**: milestone 1 first; one dry run on a disposable copy before any run touches the test bed.
- **Dropping pages then reading them randomly** (`MADV_DONTNEED` + binary search) makes refaults pathological.
  - **Mitigation**: drop-behind only on views consumed purely sequentially; record `ru_minflt`/`ru_majflt` per run.

### Medium Priority Risks
- **Early unmap while a zero-copy ref is live** is a fatal fault in non-Go memory.
  - **Mitigation**: prefer `MADV_DONTNEED` (mapping stays valid) over `munmap`; unmap only through the memo's refcount path.
- **`--meta-dir` fix changes flag parsing** for four subcommands with `DisableFlagParsing`.
  - **Mitigation**: CLI tests for flag before/after the subcommand and for the cwd-in-other-repo case.

## Dependencies
- Task 33 harness and attribution figures as the baseline.
- No external or team dependencies.

## Constraints
- Single entry-writing path (`TempIndexWriter`), main/cache read-only mmap, temp pure vectorio: unchanged.
- No on-disk format change.
- Hwang-Lin code stays unchanged; it already consumes `BinaryEntryIterator`.
- Status still hashes and writes `cache.idx`.

## Decomposition Check
- [ ] **Time**: Will this take >1 week? Borderline (4–6 days).
- [ ] **People**: Does this need >2 people working on different parts? No.
- [x] **Complexity**: 3+ distinct concerns? Yes: CLI flag parsing, write-stage stats, mmap residency, iterator design, GC tuning.
- [x] **Risk**: high-risk components that need isolation? Yes: the sorted-slice iterator (correctness and measure-first).
- [x] **Independence**: can parts be worked on separately? Yes: each fix is a separate BACKLOG entry with its own measurement.

3 signals triggered. Recommendation: one subtask per milestone (34.1–34.6), done in order, each with its own measurement. 34.5 and 34.6 start with a re-measure and may close as "not needed".

### Milestone-to-subtask mapping (as delivered)
| milestone | subtask | outcome |
|---|---|---|
| 1 `--meta-dir` honoured | 34.1 | done |
| 2 no `Stats()` reload | 34.2 | done |
| 3 drop-behind / release mappings | 34.3 | done (with 4) |
| 4 sorted-slice iterator | 34.3 | done |
| 5 freed heap to OS | 34.4 (re-measure) | not built. Idle heap (≤ 96.5 MiB, 0.18× `main.idx`) is GC headroom during walk/compare, not phase-boundary garbage. The `GOGC=50` trial was inconclusive on wall time. Moved to BACKLOG "Evaluate a lower default GOGC for update and status". |
| 6 zero-copy skiplist keys | 34.4 (re-check) | re-scoped. The only loaded-index skiplist left at a peak is the cache in status (47.5 MB, 19 MB of it keys). Moved to BACKLOG "Stream cache.idx through the sorted-refs iterator"; zero-copy keys demoted to Very Low. |

34.5 and 34.6 are not needed. Task 34 is complete once 34.4 lands.

## Status
**Status**: Finished
**Next Action**: Finish 34.4, then continue Task 34's own phases (no 34.5/34.6)
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All five success criteria were met (g-testing-exec).

| path | peak RSS / `main.idx` | was |
|---|---|---|
| fresh | 0.04× | 2.2× |
| incremental | 0.30× | 4.2× |
| status | 0.32–0.75× | — |

- `majflt` is unchanged.
- Wall time is within the run-to-run spread.
- Four subtasks were used, not six.

## Lessons Learned
Making the later milestones depend on a re-measure let 34.5 and 34.6 close without being built.
