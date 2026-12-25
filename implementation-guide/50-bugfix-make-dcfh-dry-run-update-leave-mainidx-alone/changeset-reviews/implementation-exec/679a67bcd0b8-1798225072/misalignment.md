<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 50
     Window start: 679a67bcd0b83fb90cf26447ae177de686d64102   Run key: 679a67bcd0b8-1798225072
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: declined — minor; a child process is more code, and TestDryRunForetellsUpdate would end the test run with the same fault anyway (Simple over Useful)
- misalignment-2: applied — minor; as improvements-1 (Simple)

# Misalignment review: Task 50 changeset, round 2 (implementation-exec)

I read the changeset, the alignment set, my report of round 1 (its marker names this lens) and the touched source as it stands. I ran no build or tests, because this lens has no Bash. No finding depends on one.

**Alignment set.** The header shows `dropped: 0` and `defects: 1`: the `applies-when` of `central-template-pool` is truncated. The visible part covers workflow-file templates and the phase set, and this change touches neither.
- `standing-requirements` (`.cwf/docs/conventions/standing-requirements.md`) applies. The design trade-offs still name the objectives they trade.
- The conditions of the session, shell, subagent and worktree entries are not met.

**The three findings of round 1 are fixed:**
- **JSON envelope.** `updateOutput` (`cmd/dcfh/update.go:187`) builds the shared fields once, and the dry run adds only its own four. The real run's fields are unchanged.
- **`-v`.** The dry run now lists the path arguments, the time and the totals, in the same layout and with the same `✓` lines as a real run.
- **`damageFile`.** It is gone. The test uses `corruptAt` with the shared `corruptions` table.

**The other fixes match the project:**
- **Cloned deletions.** `changeCollector.add` clones the path once, for both the list and the size key, as `diffComparisonSink.recordDeleted` already does. Added and modified paths come from the scan side, whose `BEScanEntry` holds the path on the heap, so the new comment on `scanWriteSink` is right.
- **Temp file.** In `performPipelineScan` the discard is now deferred only where a temp name exists. That is simpler than the former double condition.
- **Texts.** The new warning and the "No entry in main.idx would change" line are the same in code, tests and design. No code or current plan still has the old wording.

There are two minor divergences, both consequences of the clone fix.

## Findings

1. **TC-17 does not follow the present pattern for "outlives Close" tests**

   `TestDryRunResultOutlivesRepo` (`pkg/update_dry_run_test.go:335`) reads the lists in the test process. If the clone is ever lost, the read is a segmentation fault, as `f-implementation-exec.md:40` records. That ends the whole `pkg` test binary, so the other tests give no result.

   `pkg/lifetime_test.go` already handles this property for `Diff` in two ways:
   - `TestDiffResultOutlivesClose` (line 108) does the read in a re-executed child, and its comment gives this reason.
   - `TestDiffResultNotAliasingMappings` (line 52) compares pointers while the mappings are live, so nothing can fault.

   Fix: use the pointer check for the update result, with the range loop of lines 65 to 102 shared by both tests. Leaving it is defensible: the test is short and does detect the regression. `TestDryRunForetellsUpdate` also reads `Deleted` after the store is closed, so it would crash as well, and changing TC-17 alone does not contain the fault.

   Grade: Useful, minor

2. **`cloneCollector` in the tests now repeats what the collector does**

   `cloneCollector` (`pkg/streaming_ab_test.go:247`) exists because collected paths pointed into the mapping. Its call at line 289 still says "paths alias the mapping", which is no longer true. The other calls are at `pkg/streaming_ab_test.go:505` and `pkg/update_paths_test.go:118`. With the clone in `changeCollector.add`, no collected path points into a mapping.

   Fix: remove the helper and use the collector directly. The removal loses only a second copy. The helper also turns nil lists into empty ones, but the `DeepEqual` in `TestStreamingUpdateMatchesSkiplist` compares two collectors made the same way.

   TC-14 of the testing plan asks that no present test file changes in this task, so this belongs in the backlog unless the author relaxes that.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 2
summary: the earlier duplication and missing -v details are fixed; minor: the new test for reading results after close would crash the whole test binary on a regression, unlike the existing lifetime tests, and a test helper that copies collected paths is now redundant with a stale comment
```