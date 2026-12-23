<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 40
     Window start: 2a2114b8d09ac34960f1531a70c4908d7a86d558   Run key: 2a2114b8d09a-1798049502
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; FR7 states the rule for each pass, and what an interrupt in the second pass leaves (Correct)
- robustness-2: applied — minor; the same change as improvements-1 (Correct)
- robustness-3: applied — minor; AC8 requires runs in which the scan stopped and started again (Correct)

I reviewed `./implementation-guide/40-feature-bound-the-update-reorder-buffer/b-requirements-plan.md` for robustness, round 2. I checked it against the reorder buffer, comparison sink, hash pool, both pipelines, the `status` and `update` callers, the temp writer and the index loader. I read code only and ran nothing. I did not read the supplied history of `.cwf/docs/workflow/phases.md`, because no point here depends on it.

**Round 1 findings**
All five are resolved in the current text:
- FR6 and AC6 cover `cache.idx`.
- The long-hash time target names the file that sorts first and allows for the rest of the scan.
- AC6 names the failing stage.
- AC5 has a 30-second bound and fixed mixes.
- NFR1 defines "peak".

FR6's account of today's `status` defect matches the code (`./pkg/pipeline_status.go:48-87`, `./pkg/status.go:71-72`).

**Note for the testing plan, not a finding**
With the very first hash held, no entry reaches the writer, so a write of entries cannot fail at that moment. AC6's failed-write case needs another way in, such as delaying and then failing the temp-file open through the `fsOpenFile` seam.

The three findings below are gaps in wording. None questions the approach.

## Findings

1. **FR6 and AC6 cannot hold for `update <paths>` when its second pass is interrupted**
   - `updateSpecificPaths` runs two pipelines. The first promotes the new `main.idx`. The second, `refreshFsScanCache`, rebuilds `cache.idx` (`./pkg/update.go:117-126`).
   - Both use the reorder buffer, so the scan can wait at the limit in either.
   - An interrupt or failure in the second pass returns an error after `main.idx` has been correctly replaced. FR6 says a failed `update` leaves `main.idx` as it was.
   - Fix: state the rule for each index: "an interrupted or failed pass leaves the index it was building as it was". Add that `update <paths>` may already have completed `main.idx` when its cache refresh stops. Have AC6 say which pass it interrupts.

   Grade: Correct, minor

2. **FR6 does not say what happens to the partial `cache-<timestamp>.idx` file**
   - Once an interrupted `status` counts as a failure, it takes the existing failure path, which leaves the timestamped file on disk for a later merge (`./pkg/status.go:89-95`).
   - `loadCacheIndex` then merges every such file over `cache.idx` on the next load (`./pkg/index_loading.go:201-229`). So `cache.idx` is unchanged, but the partial result is still used.
   - That matches the project's stated rule of keeping interrupted work in the cache. However, "puts no partial index in place" can also be read as "discard it", and AC6 passes either way.
   - Fix: say in FR6 that the partial timestamped file is kept and merged by the next run, or that it is removed. If kept, add to AC6 that the next uninterrupted `status` gives the same result as one with no interrupt before it.

   Grade: Correct, minor

3. **AC7 can pass without the limit ever being reached**
   - It says only that index and output "compare equal with the baseline's". A small tree, or one with no slow hash, never stops the scan, so the comparison would not exercise the new code.
   - Lost, repeated or misordered entries would come from the stop and restart, which is the case AC7 leaves out.
   - Fix: require that the compared runs include one where the scan stopped at the limit and started again, for `main.idx` from `update` and for `cache.idx` from `status`.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 3
summary: the earlier gaps are closed; what remains is that a path-limited update can fail after its main index was rightly replaced, the fate of an interrupted status run's partial cache file is unstated though the next run merges it, and the byte-for-byte comparison may never reach the limit
```