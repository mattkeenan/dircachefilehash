# update RSS memory usage - Plan
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Baseline Commit**: ea18ad685c9a42517512151da4cc36a8218dd880
- **Template Version**: 2.1

## Goal
Explain when and how `dcfh update` builds up RSS on a large repo (multi-GB RSS against a ~400 MB `main.idx`), split by source, so a follow-up task can cut it on evidence instead of guesswork.

## Success Criteria
- [x] Reproducible measurement: peak RSS and RSS over time for `dcfh update` on a large repo (main.idx ≈ 400 MB), recorded with the exact command and environment
- [x] RSS attributed by source, covering ≥90% of peak RSS: Go heap (pprof inuse/alloc), mmap-resident index pages (main/cache), GC headroom/runtime overhead, and anything else (e.g. page cache counted against RSS, goroutine stacks)
- [x] Peak allocation sites identified from pprof heap profiles taken at the peak, not just at exit, by phase (load, walk, Hwang-Lin compare, hash, serialise/write)
- [x] Every multiple of index size accounted for (e.g. mmap ×1 + heap skiplist copy ×N + serialise buffer ×M), with the reason for each
- [x] Ranked list of candidate fixes, each with estimated RSS saving and size, ready to become follow-up tasks (no fixes carried out in this task)

## Original Estimate
**Effort**: 1–2 days
**Complexity**: Medium
**Dependencies**: A large test repo (main.idx ≈ 400 MB); the existing `DCFH_PPROF` / `DCFH_MEMPROFILE` / `DCFH_CPUPROFILE` hooks in `cmd/dcfh/dcfh.go`

## Major Milestones
1. **Baseline**: reproducible peak-RSS figure plus an RSS timeline (`/proc/<pid>/status`, `smaps_rollup` sampling)
2. **Attribution**: heap profiles at the peak via the live pprof server, cross-checked against `smaps` (anon vs file-backed) and `runtime.MemStats`
3. **Explanation**: map each RSS component to a code path and lifecycle (when it is allocated, how long it lives, why)
4. **Findings**: write-up with a ranked list of candidate fixes and proposed follow-up tasks

## Risk Assessment
### High Priority Risks
- **Profile taken at the wrong moment**: an exit-time `DCFH_MEMPROFILE` hides the transient peak
  - **Mitigation**: take repeated snapshots from the live `DCFH_PPROF` server and line them up with the RSS timeline
- **Heap ≠ RSS**: pprof sees only the Go heap, while mmap pages, GC headroom (GOGC) and freed-but-unreturned spans all count in RSS
  - **Mitigation**: reconcile pprof against `runtime.MemStats` (HeapInuse/HeapIdle/HeapReleased) and `smaps` (Anonymous vs file Rss)

### Medium Priority Risks
- **No suitable large repo / poor reproducibility**: results depend on the real dataset and on page-cache state
  - **Mitigation**: use the user's large repo read-only via `--dry-run` where it is equivalent, or a synthetic repo of comparable entry count; record cold and warm cache runs
- **Observer effect**: the profiler and sampling add overhead
  - **Mitigation**: keep sampling light; compare peak RSS with and without profiling
- **Scope creep into fixing**
  - **Mitigation**: discovery only; fixes go to follow-up tasks

## Dependencies
- Access to a large repo; the user supplies its path or approves a synthetic one
- Go toolchain `pprof` (`go tool pprof`)

## Constraints
- No production code changes, apart from throwaway instrumentation if pprof cannot reach a component (which would then be reverted or proposed as its own task)
- Never write to the user's real repo indices except through a normal, user-approved `dcfh update`; prefer a copy or `--dry-run`
- Linux `/proc` based measurement

## Decomposition Check
- [ ] **Time**: >1 week? No
- [ ] **People**: >2 people? No
- [ ] **Complexity**: 3+ distinct concerns? No (one concern: memory attribution)
- [ ] **Risk**: high-risk components needing isolation? No (read-only investigation)
- [ ] **Independence**: separable parts? No

0 signals triggered; no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan 33
**Blockers**: Need the large repo's path (or approval to build a synthetic one)

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All five criteria met in one day (estimate 1–2 days). Real index 570 MB, not ~400 MB. Incremental peak 4.2× index size; the largest single cause is `Stats()` reloading the new index after update. See f-implementation-exec.md (results, ranked fixes) and j-retrospective.md.

## Lessons Learned
The "never write the real repo" constraint needed an end-to-end check, not a code reading: the global `--meta-dir` is ignored by `update`, which wrote the test bed (restored). See j-retrospective.md.
