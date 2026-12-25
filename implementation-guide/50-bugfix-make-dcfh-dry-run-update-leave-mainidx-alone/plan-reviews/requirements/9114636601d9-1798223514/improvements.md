<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 50
     Window start: 9114636601d9b04b36ed434e4a1a6417ac038d43   Run key: 9114636601d9-1798223514
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; AC2 compares the entries themselves (Correct)
- improvements-2: applied — important; FR1 and AC1 name a missing main.idx (Correct)
- improvements-3: applied — minor; a dry run writes no file, and NFR5 says so (Simple)
- improvements-4: applied — minor; FR4 and FR5 say what the texts must state (Correct)

**What I read**
- In full: the requirements plan, the task plan (the only written prior phase) and the changeset. The c, d and e plans are unwritten templates.
- First round, so there is no previous report.
- I did not open the two supplied source histories, because the current `cmd/dcfh/update.go` answered what I needed.
- All claims below come from reading the code. I ran nothing.

**Premise: sound.** I weighed three smaller options, and each has a worse trade-off:
- **Refuse `--dry-run` with `update`.** Smallest, but gives no preview. The task plan already says so, and the owner was offered a preview.
- **Route it to `dcfh status` / `dcfh diff main..filesystem`.** This would reuse `runDiffLike`, but it rewrites `cache.idx` and names only files whose hash differs. An update also rewrites entries whose time, mode or owner changed.
- **Skip the hashing.** Faster, but unreadable new or changed files would be listed as changes. `collector.drop(sr.unread.isUnhashed)` in `pkg/pipeline_update.go` needs the hash stage to remove them.

Reusing the update pipeline with `CollectChanges` is the right small core. The totals in FR5 cost nothing, since the write stage already counts them.

## Findings

1. **AC2 checks against a tool that cannot see what FR2 asks for**
   - Where: AC2, against FR2.
   - What is wrong: AC2 says the dry run names the paths that `dcfh diff` finds between copies of `main.idx`, and that a file with only a changed time is named too. `dcfh diff` compares by content hash alone: `diffComparisonSink.OnMatch` in `./pkg/comparison_sink.go` returns early when the hashes are equal, and the doc comment of `Diff` in `./pkg/diff.go` says the same. So the two halves of AC2 contradict each other, and a correct implementation fails the check for any file that was touched or had its mode changed.
   - What to do: compare the entries of the two copies field by field. An existing tool can list them: `dcfhfind <copy>.idx --printf` with `%p %s %m %u %g %t %c %H` (fields listed in `cmd/dcfhfind/DESIGN.md`), then compare the two lists. I did not check whether `%t` and `%c` print sub-second precision. If they do not, the test should set clearly different times or compare the entries in Go.
   - Grade: Correct, important

2. **With no `main.idx`, reusing the pipeline creates one, which breaks FR1**
   - Where: FR1 and AC1. AC1 varies `cache.idx` (sound, damaged, absent) but never `main.idx`.
   - What is wrong: both update routes call `mainIterator`, which calls `loadMainIndexShared` in `./pkg/index_loading.go`. That calls `createEmptyIndex()` when the file is missing. This happens before the pipeline starts, so stopping before the rename does not prevent it.
   - What to do: add "no `main.idx`" to AC1. For the design, treat a missing index as empty in a dry run. `updateFullRepository` already has that fallback for an index that does not load (`NewBinaryEntrySkiplistIterator(ctx, nil, "empty")`), so no new mechanism is needed.
   - Grade: Correct, important

3. **NFR5 allows a leftover file that need not be written at all**
   - Where: NFR5, against FR1.
   - What is wrong: NFR5 assumes the dry run writes a complete temporary index into the meta dir and then deletes it. Nothing reads that file. It costs a write the size of the index, needs a writable meta dir, and is the only reason FR1 needs an exception for a killed run.
   - Named alternative (mine, not in the plan): keep compare, hash, reorder and serialise-and-count as they are, and have `runWriteStage` skip its `TempIndexWriter` in a dry run. NFR3 still holds, as there is still one comparison.
   - Trade-off: returning before `promoteMainIndex` and letting the existing deferred discard remove the file is a smaller diff. Skipping the writer adds a few conditions in one function, and removes NFR5, the residue and the wasted write. It also stops the dry run from finding a full disk or a read-only meta dir, where the real run fails before the replacement. FR3 would then have to exclude those failures.
   - What to do: at least reword NFR5 so that it permits a leftover file without implying one, and let the design choose.
   - Grade: Simple, minor

4. **FR5 taken literally makes a dry run report "Successfully updated index"**
   - Where: FR5, "The JSON output is that of `update` with `dry_run: true`…".
   - What is wrong: `renderUpdateResult` in `./cmd/dcfh/update.go` sets `message` to "Successfully updated index" or "Updated with warnings". A dry run that inherits this says the opposite of what happened. The human output has the same problem before the run: "Updating entire repository in …" is printed first.
   - What to do: say in FR5 that `message` states that nothing was written, and in FR4 that the opening line does not claim an update. Reuse the `UpdateOutput` struct; no second envelope is needed.
   - Grade: Correct, minor

```cwf-review
state: findings
findings: 4
summary: Reusing the update pipeline is the right small approach, but the preview check relies on dcfh diff, which ignores time-only changes, and a dry run without a main.idx would create one; the temporary index file could be avoided altogether
```