# update RSS memory usage - Retrospective
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1
- **Retrospective Date**: 2026-11-14

## Executive Summary
- **Duration**: 1 day (estimated 1–2 days, within estimate)
- **Scope**: as planned (discovery only, no production change). Added: a harness safety check and test I8 after the incident.
- **Outcome**: multi-GB RSS fully explained. On a 570 MB `main.idx` (2.25M entries), the incremental `update` peaks at 4.2× index size and a fresh one at 2.2×. Peak sources: retained read-only mappings 2.0×, idle heap 1.1–1.3×, skiplist keys 0.44× and nodes 0.38×. Most of the fresh peak, and the final spike in the incremental run, is `Stats()` reloading the new index after the update. Test bed: +0.7% against the scaled synthetic run. Six ranked fixes are now in BACKLOG.

## Variance Analysis
### Time and Effort
- **Estimated**: 1–2 days total, no per-phase split
- **Actual**: 1 day, all phases on 2026-11-14. Testing-exec took longer than planned because of the incident and recovery.
- **Variance**: within estimate

### Scope Changes
- **Additions**:
  - cwd = META for external meta dirs, plus a post-run "main.idx replaced" check. Added after `update` ignored `--meta-dir`.
  - Test I8, and a check in `checkRoot` that external meta dir names end in `*.dcfh`, from the security review.
- **Removals**: none. Fixes were deferred to BACKLOG by design.
- **Impact**: the incident added recovery work. Results were unaffected (runs were redone).

### Quality Metrics
- **Test coverage**: n/a for line coverage (build-ignored tool). Every destructive path has a refusal test.
- **Defect rate**:
  - Two test defects, both fixed: canned MemStats input in U2, dead loop in U4.
  - One harness defect that caused the incident.
  - One product bug found: `--meta-dir` is ignored (BACKLOG, Very High).
- **Performance**: profiling overhead −0.4% (NFR1 met)

## What Went Well
- Attributing (a)–(d) against `smaps` and MemStats accounted for at least 95% of the peak, so no multiple of index size is unexplained.
- Predicted index size matched the real one exactly (U8), which made the synthetic repo a reliable stand-in for the test bed (+0.7%).
- The sha256-verified saves made the test-bed recovery exact.
- The design review after exec improved two fixes:
  - sorted views only for read-only consumers, chosen by an access mode the caller declares;
  - zero-copy keys demoted to Low.

## What Could Be Improved
- **Test bed written.** The c-plan "verified" `--meta-dir` by reading code, so the read-only constraint failed at run time. The post-run `Repository == root` check was true for either repo, so it couldn't tell them apart.
- **Canned parser inputs were invented**, not copied from real output (U2).
- **The sampling tick was fixed at 1 s** and missed short peaks. Fresh runs needed 250 ms.

## Key Learnings
### Technical Insights
- Read-only `MAP_PRIVATE` index pages count fully in RSS once the checksum check touches them, and the memo keeps them until `Close`.
- `DisableFlagParsing` on a cobra subcommand silently drops global flags.
- In-place inserts into a sorted slice cost O(n) per insert (an ~18 MB memmove at 2.25M entries), so sorted views are safe only for consumers that never write.
- Open flags (`O_RDONLY`/`PROT_READ`) are the same for every loaded index, so they can't select the data structure.

### Process Learnings
- Wherever a safety constraint protects real data, prove it end to end on a disposable copy before touching that data.
- Copy canned test inputs from real tool output.

### Risk Mitigation Strategies
- Hash-verified saves before touching the test bed, with `guard` checks before and after, turned a write to real data into an exact restore.
- An explicit list of fixes left the investigation alone; this task changed no product code.

## Recommendations
### Process Improvements
- For tasks with a "read-only test bed", require one dry run against a disposable copy that proves the real path is not written. Do this in testing-plan, before any run touches real data.

### Tool and Technique Recommendations
- If repeated, promote rssprobe's `/proc` sampler, smaps attribution and live pprof capture to `scripts/` (FR6 suggested this). Audit `dcfhDir` first, per the security review.

### Future Work
Next task, per the user: implement the ranked fixes in BACKLOG:
- `--meta-dir` ignored (Very High)
- `Stats()` reload after update (High)
- release or drop-behind of retained mappings (Medium)
- sorted-slice iterator for read-only loaded indices (Medium)
- return freed heap between phases (Low)
- zero-copy keys (Low)

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-11-14
**Sign-off**: Matt Keenan (with Claude)

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Harness: `tools/rssprobe.go`. Aggregates: `tools/pathhist.json`.
- Results and ranked fixes: `f-implementation-exec.md`. Tests: `g-testing-exec.md`.
- Raw run data was deleted with `/var/tmp/dcfh-t33` at task close, per NFR4.
- Checkpoint commits: the task's checkpoints branch.
