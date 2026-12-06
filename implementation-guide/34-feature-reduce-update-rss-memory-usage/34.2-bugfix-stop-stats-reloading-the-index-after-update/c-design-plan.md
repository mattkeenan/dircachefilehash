# Stop Stats() reloading the index after update - Design
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
- **Template Version**: 2.1

## Goal
The update pipeline's write stage counts what it writes, and `Apply` reports those counts instead of calling `ms.Stats()`.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Key Decisions
### Architecture Choice
- **Decision**: `runWriteStage` accumulates a `RepoStats{FileCount, TotalSize}` (existing type, `pkg/repo.go:62`, the pair `repoCore.Stats` already returns) over the entries it writes, using the `Stats()` rule. The value is returned up the existing call chain: `RunUpdatePipeline` → `performPipelineScan` → `updateFullRepository` / `updateSpecificPaths` → `runUpdateCollecting` → `repoCore.Apply`, which builds `UpdateResult` from it.
- **Rationale**: the write stage is the only place that sees every entry of the new `main.idx`. An explicit return value keeps the data flow visible, as `changeCollector` already is through the same functions. There are no test callers of the intermediate functions to update (`grep` at baseline), and `runUpdate` (about 40 test call sites) keeps its `error`-only signature by discarding the totals.
- **Trade-offs**: six signatures change (`runWriteStage`, `RunUpdatePipeline`, `performPipelineScan`, `updateFullRepository`, `updateSpecificPaths`, `runUpdateCollecting`) plus the status pipeline's call site. In return there is no hidden state on `MetaStore` and no lifetime question about when "last write totals" are valid.

### Rejected alternatives
- **Field on `MetaStore` (`lastWriteTotals`)**: fewer signature changes, but implicit state that outlives the call and is wrong after a failed or cancelled run.
- **Header entry count from `TempIndexWriter.GetEntryCount()`**: gives the count but not the size, and the size still needs a pass over entries.
- **Keep `Stats()` but make it cheap** (header-only read): it still needs a full pass for `FileSize`, so it still maps and touches every page.

### Counting rule
- Count from the serialised bytes, after `markSerialisedDeleted`: view `data` as a `binaryEntry` (as `markSerialisedDeleted` does, `pkg/pipeline.go:35`), and if `!IsDeleted()` add one to `FileCount` and its `FileSize` to `TotalSize`. That is the exact rule `Stats()` applies to the same bytes once they are on disk, so the totals match by construction. It needs no second `FileSize()` call and no new error path (`Serialise` already reads and checks it, `pkg/entry_serialiser.go:120`).
- Canonical (`main.idx`) runs never emit deleted entries (`comparison_sink.go:104–117`); the status/cache pipeline does, so the deleted skip is live there.
- Every function in the chain returns a zero `RepoStats` whenever it returns a non-nil error, without exception, including `performPipelineScan`'s `ctx.Err()` branch (where `RunUpdatePipeline` can return nil with partial totals after a cancel). The retained-index case carries its totals inside the error (below).
- The totals are reported when the pipeline returns nil, or from a rename warning (below). On any other error or cancellation, `Apply` returns no result.

### Failed main rename becomes a warning (amendment, user decision after plan review)
At baseline `finaliseMainIndex` swallows a failed rename (`pipeline_update.go:189–193`): the update reports success, `Stats()` reports the old `main.idx`, and `updateFullRepository` then deletes `cache.idx`, losing that work. Task 23 keeps the new index as a temp file for recovery and treats the run as a success (FR3 carve-out, `23-…/b-requirements-plan.md:57–64`). Without the reload, the reported totals would describe a file that never became `main.idx`, with nothing to say so.
- **Error type**: `*indexRetainedError{TempPath string; Totals RepoStats; Err error}`, with `Unwrap() error`. `Error()` reads "main.idx not replaced; new index retained at <TempPath>: <Err>". Carrying `Totals` inside the error keeps the zero-on-error rule absolute; no wrapping layer needs a carve-out.
- **Finalise split**: the deferred `finaliseMainIndex` keeps only the failure-path cleanup (remove the temp). On the success path, after `operationSuccessful = true`, `performPipelineScan` calls a direct promote step:
  - `os.Stat(temp)` fails → plain error, and the update fails hard. The temp was written and has vanished, so there is nothing to retain. At baseline this was silent, and the update then went on to delete `cache.idx`.
  - Rename fails → `&indexRetainedError{...}`.
  - Success → the existing `CleanupTimestampedCacheFiles`.
  This avoids named returns overwritten in a defer. It also means the typed error can only arise when the pipeline and context both succeeded, so it never hides another failure.
- **The `update.go` chain**: wraps it with `%w` and returns early as for any error, so `updateFullRepository` skips deleting `cache.idx` and `updateSpecificPaths` skips `refreshFsScanCache`.
- **`Apply`**: `errors.As` finds it, so the call succeeds. `UpdateResult` gains `Warnings []string` (`json:"warnings,omitempty"`), holding the typed error's own `Error()` (not the wrapped text, so there is no "pipeline scan failed:" prefix on a successful run). It reports `Totals` from the error. `lastScanError` is not set.
- **`runUpdate`** (the error-only wrapper; only tests call it): `errors.As` → nil, so Task 23's FR3 contract ("update returns nil on a rename fault") and `TestAtomic_MainRenameFault_PreservesIndex` hold. That test's "swallowed by the deferred finalise" comment is updated.
- **The debug-gated stderr rename warning** in `finaliseMainIndex` (`pipeline_update.go:190–192`) is removed, because the CLI now reports it.
- **CLI** (`cmd/dcfh/update.go`):
  - Human mode prints each warning to stderr as `Warning: …`, in the existing stderr style (`pkg/metastore.go:85`).
  - In `--json`, `UpdateOutput` gains `Warnings` (omitempty), and `Message` becomes "Updated with warnings".
  - The interactive tree is not launched when there are warnings, since the repo's `main.idx` is still the old one and would contradict the change labels.
  - Exit code stays 0.
- **Why a new `Warnings` field**: no result or output struct has one. The codebase's convention is a direct `Fprintf(os.Stderr, "Warning: …")` inside `pkg`, but `--json` must carry the warning, and stderr can't.
- **Why a typed error and `errors.As`**: the handler needs the temp path and totals, not just the identity, which rules out an `errors.Is` sentinel. `Unwrap` keeps the underlying cause testable (`errors.Is(err, fs.ErrPermission)`).
- **Rejected**:
  - Returning a third `(RepoStats, warning, error)` value through six signatures: more churn than one error type.
  - Making the rename a hard failure: breaks Task 23's contract.
  - A separate subtask: the plan review offered one. Kept in 34.2 because removing the reload is what makes the reported totals wrong on this path; before, `Stats()` described the on-disk index.
- **Unchanged**: the cache-path rename carve-out in `pkg/status.go:116` (status has no result totals to mislead). Noted as a finding for the parent task.

## System Design
### Component Overview
- **`runWriteStage`** (`pkg/pipeline_update.go`): adds the accumulator and returns it.
- **Status pipeline** (`pkg/pipeline_status.go:74`): the other `runWriteStage` caller. It writes the sparse `cache.idx` delta and discards the totals (`_, err :=`); they describe the delta, not the repo, and must not be reported as main-index stats.
- **`RunUpdatePipeline` / `performPipelineScan`**: pass it through. The write-stage goroutine stores it in a local that is read after `wg.Wait()`.
- **`updateFullRepository` / `updateSpecificPaths` / `runUpdateCollecting`** (`pkg/update.go`): pass it through. `runUpdate` discards it.
- **`repoCore.Apply`** (`pkg/repo_local.go:315`): uses the totals; no `ms.Stats()` call.
- **Unchanged**: `MetaStore.Stats()`, `repoCore.Stats()`, and `Apply`'s re-entrant no-op branch (`repo_local.go:295`). That branch is unreachable while `scanMutex` is held across the `scanInProgress` window, and it is not on the update path; removing it is out of scope.

### Data Flow (after fix)
1. Compare → hash → reorder stages unchanged.
2. Write stage: for each retired entry, serialise, write, and add to the totals if not deleted.
3. The pipeline returns totals and nil error; `performPipelineScan`'s promote step renames the temp file (or returns `*indexRetainedError` carrying the totals).
4. `Apply` returns `UpdateResult{FileCount: totals.Files, TotalSize: totals.Bytes, ...}`. The new `main.idx` is not mapped.

### Path-scoped update
`updateSpecificPaths` calls `refreshFsScanCache`, which runs `LoadMainIndex()` on the new `main.idx` (`pkg/status.go:55`). So a path-scoped update still maps the new index, and baseline `Stats()` was a memo hit there. This task changes its reported numbers' source but not its peak. Recorded as a finding for 34.3/34.4, not fixed here.

## Interface Design
One additive change: `UpdateResult.Warnings` and `UpdateOutput.Warnings`, both `omitempty`, so output is unchanged unless the rename fails. No change to `RepoStats` or the index format.

### Test interface
- **Equivalence**: for empty-repo, fresh, incremental (modified + added), deletion, path-scoped, and incremental-with-a-deleted-entry-in-`cache.idx` runs, the totals returned by `runUpdateCollecting` equal `ms.Stats()` on the written index.
- **No reload (full update)**: after `Apply`, the `loadIndexShared` memo holds no entry whose stat matches the new `main.idx`, and `ms.orphanIndices` has not grown. Internal-package access; both fail on the baseline, where `Stats()` loads the new file and orphans the old one.
- **Rename warning**:
  - **Seed**: seed a `cache.idx` first, with a status run as `seedCacheRepo` (`atomic_index_test.go`) does.
  - **Fault**: apply `withRenameFault` (`fault_inject_test.go:26`).
  - **Full and path-scoped `Apply` both**:
    - succeed with one warning naming the temp file and no "pipeline scan failed" prefix;
    - leave `main.idx` and `cache.idx` byte-identical;
    - report totals equal to a count over the temp file (loaded with `ms.loadIndexShared(tempPath)` and the `Stats()` loop).
  - `TestAtomic_MainRenameFault_PreservesIndex` passes.
- **Vanished temp**: swap the `fsSync` seam for one that removes `f.Name()` then syncs. The write still succeeds, and the promote step's stat fails. `Apply` returns an error (not a warning), and `main.idx` and `cache.idx` are unchanged.
- **Cancellation**: the existing cancel test (`scan_edge_cases_test.go:180`) keeps covering `main.idx` preservation; the zero-totals-on-error rule needs no extra test because `Apply` discards the result on any error.
- **RSS**: re-run the Task 33 `rssprobe` on its synthetic corpus, fresh and 10 % incremental, and compare with the Task 33 numbers.

## Constraints
- `Stats()` keeps its other callers.
- The pipeline's concurrency and error reporting are unchanged; the totals add no locking because only the write goroutine writes them and they are read after `wg.Wait()`.

## Decomposition Check
- [ ] **Time**: No
- [ ] **People**: No
- [ ] **Complexity**: No
- [ ] **Risk**: No
- [ ] **Independence**: No

## Validation
- [x] Design review completed (plan-review subagents: security clean; applied the second `runWriteStage` caller, `RepoStats` reuse, counting from the serialised bytes, and the weaker rename guarantee)
- [x] Rename-warning amendment reviewed: security clean. Applied:
  - totals carried in the error;
  - an explicit promote step instead of the defer;
  - a hard error when the temp has vanished;
  - the warning text taken from the typed error;
  - the tree suppressed when there are warnings;
  - test seeding and helpers named.
  The subtask split was declined, with the reason recorded above.
- [ ] Architecture approved by team
- [x] Integration points verified (only `cmd/dcfh/update.go:110` consumes `FileCount`/`TotalSize` from `Apply`)

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 34.2
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Implemented as designed, including the amendment (typed `indexRetainedError` with `errors.As`).

## Lessons Learned
The amendment came from tracing the error paths behind the call being removed. Do that trace before the first design pass.
