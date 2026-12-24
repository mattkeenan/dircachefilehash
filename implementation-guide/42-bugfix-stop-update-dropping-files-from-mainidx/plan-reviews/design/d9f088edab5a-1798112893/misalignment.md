<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: design   Task: 42
     Window start: d9f088edab5a810fa4d09a7bb20f216977c169a6   Run key: d9f088edab5a-1798112893
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; as improvements-1, and D6 says why `CallbackToIovecSlice` is not used (Simple)
- misalignment-2: applied — minor; rename and cleanup come out of `finaliseStatusCache` into a function that returns the error (Correct)
- misalignment-3: applied — minor; the comments and both places in `docs/ARCHITECTURE.md` are listed (Simple)

I reviewed the revised design against the alignment set and the current update, status, sink, scan, wire, index-loading, skiplist and writer code. This was by reading and searching only; nothing was run.

**Alignment set:** `dropped: 0`, `defects: 1`. The defect is the truncated `applies-when` of `.cwf/docs/abstractions/central-template-pool.md`. The plan touches no template, so the result is unaffected. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`, and the plan follows it: each decision names its trade-offs.

**Earlier round:** its marker names my lens. Its one finding, folding `overlayCache` into `mainCacheIterator`, is in the current text. I do not raise it again.

**What aligns with existing code:**
- D1 filters in the one place that queues children (`enqueueDirChildren`). It leaves the symlink, ignore and `.dcfh` rules in the walk, and drops the hand-written `isPathUnder`.
- D1 and D3 share `hasPathPrefix` (`pkg/wire_handler.go`), which does mean "at or below".
- D2 follows `refreshFsScanCache`: `mainIterator` on the left, the cache as `hashLookup`.
- D4 gives sound reasons for keeping `normaliseDupePaths` separate.
- D5 sits at the one point both remote kinds share.
- D6 relies on mappings that live until `MetaStore` closes, which is the contract stated at `loadIndexShared`.
- The backlog UIDs cited in the design resolve in `BACKLOG.md`.

All findings concern D6, the new part, and what it leaves out of date.

## Findings

1. **The new cache writer risks being a third copy of the index-writing loop**

   Location: D6 "Decision", and "Cache writer (new, `pkg/update.go`)" in the Component Overview.

   The plan names `TempIndexWriter`, but not the code that drives it. That code (serialise, batch by 64, flush, close on every error path) already exists twice: in `runWriteStage` (`pkg/pipeline_update.go`) and in `writeRepairedIndex` (`pkg/fix_entry_workflow.go`). A new writer in `pkg/update.go` would be the third copy. This is the "Parallel implementation" case in `.cwf/docs/dead-code-audit.md`, "Plan-time heuristics".

   What to do: say in D6 which existing route is used.
   - `runWriteStage` fits. It takes a channel of `PipelineEntry`, already serves both `main.idx` and `cache.idx`, and stops on a cancelled context. It also keeps deletion marks, because `serialiseSkiplistEntry` copies the entry's bytes. The feeder must stop when the write fails, so both need a shared cancellable context.
   - If a goroutine seems too much for this, move the batch loop out of `runWriteStage` into a helper that both use.
   - `skiplistWrapper.CallbackToIovecSlice` with `TempIndexWriter.WriteIoVecBatch` looks like a ready-made filtered writer, but neither has a caller outside its own file. It also bypasses `EntrySerialiser`, which `CLAUDE.md` requires ("Single Entry Writing Path"). If it is not chosen, one line saying so would stop the implementer from picking it.

   Grade: Simple, minor

2. **"As `status` does" points at a function that hides the error D6 must report**

   Location: D6 "Decision" and "Failures".

   The existing step that renames to `cache.idx` and removes the timestamped files is `finaliseStatusCache` (`pkg/status.go`). It returns nothing: a failed rename is only printed in debug mode, and a missing temp file is ignored. D6 and NFR5 need the rename error reported and the new file removed. So the function cannot be reused as it is, yet the plan says `pkg/status.go` stays. The implementer must either lose the error or write the rename and cleanup again.

   What to do: decide it in the design. The smaller choice is to take the rename and cleanup out of `finaliseStatusCache` into a helper that returns the error. `finaliseStatusCache` calls it and handles the error as now, and D6 calls it and reports. `pkg/status.go` then moves to the "changes" list, with no change in what `status` does. If the few lines are to be repeated instead, say so and why.

   Grade: Correct, minor

3. **Some comments and architecture text still describe the removed second pass**

   Location: "Existing code" (`pkg/comparison_sink.go`) and "Not named in a-" (`CLAUDE.md`, `docs/ARCHITECTURE.md`).

   The plan lists the comments on the canonical policy and on `hashLookup`, and one new sentence on the comparison in `docs/ARCHITECTURE.md`. These also go out of date and are not listed:
   - the comment on `newScanWriteSink` (`pkg/comparison_sink.go`), which justifies the nil collector by the "second scan" of an update
   - the comment on `runUpdateCollecting` (`pkg/update.go`), which refers to the "cache-refresh delta pass" in `updateSpecificPaths`
   - `docs/ARCHITECTURE.md`, the index table ("rewritten as a side-effect of `status`") and section 8, "Status writes cache.idx". After D6, an update with a path also writes `cache.idx`, by copying and without a scan. That is a second way to produce the file, and the document is where a reader would look for it.

   What to do: add the comments to the list, and let the planned `docs/ARCHITECTURE.md` change also say that an update with a path carries the cache over.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the new step that copies the cache after an update with a path should name the existing index-writing loop it reuses rather than add a third copy; the existing status helper that renames the cache file swallows the rename error this step must report, so it needs splitting; and some comments and the architecture document still describe the removed second scan
```