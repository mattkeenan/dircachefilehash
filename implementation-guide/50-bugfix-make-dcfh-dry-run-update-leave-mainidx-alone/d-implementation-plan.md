# Make dcfh --dry-run update leave main.idx alone - Implementation Plan
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
- **Template Version**: 2.2

## Goal
Implement Make dcfh --dry-run update leave main.idx alone following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends `Efficient` (a dry run hashes, and the real update hashes again) and buys `Correct` (the preview is what the real update finds) and `Simple` (one comparison, one last stage)
- **Expected size**: 280
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/scan_context.go`: the field `dryRun` in `ScanRun`
- `pkg/repo.go`: `ApplyRequest.DryRun`; the comments on `UpdateResult`
- `pkg/repo_local.go`: `Apply` sets the field and makes the collector
- `pkg/update.go`: `updateBase`; the early returns; `checkNamed`
- `pkg/pipeline_update.go`: `drainRetired`; the dry run in `runUpdatePipeline` and `performPipelineScan`
- `pkg/temp_index_writer.go`: `checkEntrySizes`
- `pkg/ignore.go`, `pkg/metastore.go`: only `init` creates the `ignore` file
- `cmd/dcfh/common.go`: four fields in `UpdateOutput`
- `cmd/dcfh/update.go`: the option, the first line, `renderDryRun`, the help

### Supporting Changes
- `pkg/update_dry_run_test.go`, `cmd/dcfh/update_dry_run_cli_test.go`: new tests, see e-

- **Deletes**: none

## Implementation Steps
### Step 1: Tests first
- [ ] Write the tests of e-. They need `ApplyRequest.DryRun` and the four fields of `UpdateOutput` to compile, so these come first, with nothing that reads or sets them; see the tests fail without the rest

### Step 2: The last stage
- [ ] `checkEntrySizes(entries)`: the loop at the top of `WriteSerialised`, which calls it in its place
- [ ] `drainRetired(ctx, retiredCh, flush)`: the loop of `runWriteStage`, with `flush` where it calls the writer, and without closing anything
- [ ] `runWriteStage`: opens the writer, calls `drainRetired`; on an error closes the writer and returns the error of the drain; on success returns the totals with the error of `Close`

### Step 3: The run
- [ ] `ScanRun.dryRun`, set in `Apply` from the request; the collector is made for `CollectChanges` or `DryRun`
- [ ] `runUpdatePipeline`: the last stage is chosen by `sr.dryRun`, not by the empty path
- [ ] `performPipelineScan`: the name of the temporary index and its deferred removal are for a real run only; a dry run returns the totals after the check for a cancelled run
- [ ] `updateBase(ctx, sr)`: an empty iterator in a dry run without `main.idx`, else `mainIterator`. Both update routes call it
- [ ] `updateFullRepository`, after the pipeline: a dry run returns the totals, with the warning about `main.idx` if it did not load
- [ ] `updateSpecificPaths`, after the pipeline: a dry run returns the totals, with the warning about the cache if it did not load
- [ ] `checkNamed`: a missing `main.idx` gives the error of a path that names nothing
- [ ] `LoadIgnorePatterns`: a missing file means no patterns. `CreateMetaStore` creates the default file if there is none, before it loads the patterns
- [ ] The comments that promise a new `main.idx`, or name the tree as the only use of the collector, get a clause on the dry run: `runUpdatePipeline`, `performPipelineScan`, `updateWarningError`, `runUpdateCollecting`, `changeCollector`, `Apply`

### Step 4: The command
- [ ] The four fields of `UpdateOutput` have `omitzero`
- [ ] In a dry run: no tree; the first line in place of "Updating …"; `renderDryRun` in place of `renderUpdateResult`. The line "Scanning directory..." of `-v` stays
- [ ] `renderDryRun`: JSON with lists that are never `nil`; else the lines of c-, each name through `SanitiseLabel`
- [ ] Help: the paragraph on `--dry-run`, which says of the hashes only that none is stored in the meta dir, as the server of an ssh repository has a cache of its own; and the option in the sentence on when the tree is off

### Step 5: Validation
- [ ] `make build`, `make lint`, `go test -race ./...`
- [ ] The system script of e-, with the tool of `main` as the measure for the real update

## Code Changes
None that is hard enough to show here.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
All steps belong to this task. What is left out is in the Constraints of b-, with its backlog entry.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All steps done.

## Lessons Learned
The review of the plan found that opening a repository writes a file. Reading the code of `update` alone does not show it.
