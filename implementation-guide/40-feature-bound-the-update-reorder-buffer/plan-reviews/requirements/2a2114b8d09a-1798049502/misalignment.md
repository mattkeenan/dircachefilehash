<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 40
     Window start: 2a2114b8d09ac34960f1531a70c4908d7a86d558   Run key: 2a2114b8d09a-1798049502
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; the same change as improvements-1, and AC10 names the two tests that expect the defect (Correct)

Lens: misalignment, requirements plan, task 40 (round 2).

I read the current plan, the changeset since the last seal, my previous report, the alignment set, and the pipeline, status, cache-loading and test code. I read the code only and ran no tests.

**Alignment set:** the header shows `defects: 1` (`central-template-pool`, truncated `applies-when`), so the set is knowingly incomplete. The visible part of that condition concerns template changes, which this plan does not make. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`. The task's own requirements and trade-offs sit below that block, and the changeset does not touch it.

**Round 1 findings:** all five are resolved in the text.
- NFR1 has an inconclusive outcome and a benchmark that then decides.
- "Peak" is defined as kernel maximum resident size.
- "Scan" and "waiting entry" are defined, and the latter is told apart from `Pending()`.
- FR6 covers `cache.idx`. Its statement about today's `status` matches the code: `RunStatusPipeline` returns nil after an external cancel, and `refreshFsScanCache` then promotes the temp file.

**Overlap:** nothing existing already bounds waiting entries. FR2 matches the owner's decision that the cap belongs to the buffer.

The one finding comes from the new FR6 text.

## Findings

1. **FR6 does not say that an interrupted `status` keeps its partial temp file, and it contradicts an existing test**

   Where: FR6, AC6, AC9.

   The project already has a rule for this case, and it differs from `update`'s:
   - `docs/architecture-v0.7.md` § "Completion and Error Handling" says that an interrupted or failed cache write leaves `cache-{timestamp}.idx` for the startup merge, to "preserve hash work across interruptions". An interrupted main index is deleted.
   - The code implements it. `finaliseStatusCache` in `pkg/status.go` keeps the file when `ok` is false, and `loadCacheIndex` in `pkg/index_loading.go` merges such files on the next load.
   - `TestAtomic_CacheSyncFault_RetainedTempLoadsClean` in `pkg/atomic_index_test.go` asserts that the file is kept after a failed sync.

   FR6 says only that a run "puts no partial index in place". A designer could read that as "delete the temp file, as `update` does", which would throw away the hashes already computed. AC6 would pass either way, because it checks only `main.idx` and `cache.idx`.

   An existing test also expects the behaviour FR6 removes. The "status with signal" case in `cmd/dcfh/signal_test.go` (lines 365-430) interrupts `status` after 25 ms. It then fails if `cache.idx` is missing, holds fewer than 50 entries, or lacks `file100.txt` and `file101.txt`. The preceding `update` leaves no reason for `cache.idx` to hold those entries, so whenever the signal lands mid-run, FR6 makes this case fail. AC9 requires the existing tests to pass, so FR6 and AC9 conflict as written.

   Do:
   - Add to FR6 that an interrupted or failed `status` leaves its timestamped cache file for the next run to merge, as the architecture document says, and that `update` still deletes its own.
   - Add to AC6 a check that the kept file loads, for the interrupt case.
   - Say in AC9 that the "status with signal" case changes to look for the hashed entries in the timestamped file instead of `cache.idx`.

   The fix in the code stays small: passing cancellation to `finaliseStatusCache` as a failure uses the path that already exists.

   Grade: Correct, important

```cwf-review
state: findings
findings: 1
summary: the new rule that an interrupted status must not replace cache.idx omits the documented practice of keeping its timestamped partial file for the next run to merge, and an existing signal test that expects cache.idx to be written after an interrupt would fail
```