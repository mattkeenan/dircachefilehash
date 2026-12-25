<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation-exec   Task: 50
     Window start: 679a67bcd0b83fb90cf26447ae177de686d64102   Run key: 679a67bcd0b8-1798225072
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; the helper is gone, TC-14 names the exception (Simple)

I read the round 2 changeset whole, and the round 1 report of this lens (its marker names improvements). I compared the changes with `pkg/update.go`, `pkg/pipeline_update.go`, `pkg/comparison_sink.go`, `pkg/repo_local.go`, `cmd/dcfh/update.go`, `pkg/lifetime_test.go`, `pkg/streaming_ab_test.go`, `pkg/index_drop_test.go` and `pkg/update_paths_test.go`. I only read and searched; I ran no test.

**Round 1 findings**
- improvements-1 is applied: the temp name and its clean-up now sit in one `if !sr.dryRun` block.
- improvements-3 is applied: `damageFile` is gone, and `corruptAt` with `corruptions[0].fn` replaces it.
- improvements-2 was declined with a reason (a sound load stays in memory for the next use). I do not raise it again.

**Reuse in the fixes**
- The clone in `changeCollector.add` uses `strings.Clone`, as `diffComparisonSink.recordDeleted` does. It is one clone for both the list and the map key, and it sits only where the path comes from the mapping. That is the smallest place for it.
- `updateOutput` removes the repeated JSON fields and adds no new layer.
- The banner code in `cmd/dcfh/update.go` is shorter, and one path loop now serves both kinds of run.

**Considered, not raised**
- The two `-v` lines in `renderDryRun` resemble those in `renderUpdateResult`. There are only two copies, with different wording, which is below the project's rule of three.
- `TestDryRunResultOutlivesRepo` (TC-17) overlaps with `TestDryRunForetellsUpdate`, which also reads `Deleted` after the `dryRun` helper has closed the repository. TC-17 adds the `DeletedSizes` keys, also runs as root, and names the property. It is worth its few lines.
- TC-17 could use the child process of `pkg/lifetime_test.go`, so that a regression fails one test and not the whole test binary. That would be more code, not less.

One reduction follows from the fix.

## Findings

1. **The clone in the collector makes the test helper `cloneCollector` unnecessary**

   Location: `./pkg/update.go:45` (the new clone). The helper is at `./pkg/streaming_ab_test.go:247-260`.

   `cloneCollector` copies every path of a collector so that a test can read it after the store is closed. Deleted paths are now cloned when they are recorded, and added and modified ones are strings of heap entries, as the new comment on `scanWriteSink` says. Nothing in a collector points into a mapping any longer. The comment at `streaming_ab_test.go:289`, "paths alias the mapping", is now wrong.

   The 14-line helper can go, with its three calls: `streaming_ab_test.go:289`, `streaming_ab_test.go:505` and `update_paths_test.go:118`. The existing tests would then also guard the new property, because at present the helper's own copy would touch the strings before the store closes and so hide a missing clone.

   What the removal loses:
   - TC-14 asks that `git diff` shows no change to a present test file, as evidence that a real run behaves as before. The author can therefore leave this for a later task.
   - The helper turns nil lists into empty ones. From reading, `TestStreamingUpdateMatchesSkiplist` fills both compared collectors in the same way, so its `DeepEqual` should not depend on that. The suite has to confirm it.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: the fixes reuse what exists and the earlier cuts are applied; one small cut remains: the update now copies deleted paths itself, so the test helper cloneCollector and its comment about paths pointing into the index mapping are out of date and can go
```