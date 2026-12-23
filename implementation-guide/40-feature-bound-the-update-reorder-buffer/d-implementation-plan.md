# Bound the update reorder buffer - Implementation Plan
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Implement Bound the update reorder buffer following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends a little `Efficient` (about 30 ns for each entry, and scan time after a long hash). Buys `Useful` (a bounded peak) and `Correct` (an interrupted `status` no longer passes for a complete one).
- **Expected size**: 220
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/reorder_buffer.go` - `reorderLimit`, `Reserve`, atomic `nextSeqNum`, the wake-up signal, the stronger `Validate` at the end of `Run`
- `pkg/comparison_sink.go` - the sink holds the context and the buffer; `emit` reserves, then sends or gives up, and returns an error
- `pkg/hash_pool.go` - the buffer size is read once in `Run`; no error channel; a worker drops its entry when the run is cancelled; the comments on `newHashPool` and `Run` about closing the output
- `pkg/pipeline_update.go` - the buffer is made before the stages
- `pkg/pipeline_status.go` - the same, and the caller's context error is returned
- `pkg/iterator_sorted_refs.go` - drops from the start of the mapping
- `pkg/iterator_filesystem.go` - the end of the walk is reported only once its result is known (D8); the `HasNext` override and the `nextScanned` field go

### Supporting Changes
- `pkg/reorder_buffer_test.go` - the existing tests reserve their numbers first; new tests for the limit
- `pkg/reorder_limit_test.go` - new: both pipelines at small limits
- `pkg/hash_pool_test.go` - a buffer size that cannot be read; a cancelled hash is not passed on
- `pkg/iterator_filesystem_test.go` - one more test: a walk that fails
- `pkg/streaming_ab_test.go` - `TestStreamingInterruption`, the `status` half
- `cmd/dcfh/signal_test.go` - a new test that interrupts `dcfh status`. It builds with `buildDcfhBinary` and sets up with `runDcfhIn`; only the interrupted run needs its own `exec.Cmd`. The "status with signal" case goes, with the branches that only it uses: nothing runs it, and the new test covers it. `TestAdaptiveStatusInterruptionRefactored` stays, as a probe for crashes
- `docs/ARCHITECTURE.md`, `pkg/doc.go` - metaphor 4, in both copies, names the limit and says where the scan waits; so does the table row for the buffer

- **Deletes**: emitPipelineEntry, scanComplete, nextScanned

`reorderBuffer.Pending` and `FilesystemScanIterator.HasNext` go too. They are not in the line above, because other types have methods with those names.

## Implementation Steps
Each step ends with `go test -race -short ./...` passing, and is one commit. A test for a repaired defect is first seen to fail on the old code.

### Step 1: Baseline
- [x] Extract the source at `9306db33` into scratch with `git archive`, and build `dcfh` there, for the comparisons in Step 5
- [x] Benchmark one entry's way through the sink and the buffer, as a test file inside that tree. The new code gets the same benchmark

### Step 2: The limit
The buffer and the sink change together: once `Run` checks the numbers given out, a sink that does not call `Reserve` fails every run.
- [x] Write the buffer's tests first: the limit holds exactly; the scan restarts after one entry; `Reserve` ends on cancellation; a missing last number is an error
- [x] Add `reorderLimit`, `Reserve` and the signal; make `nextSeqNum` atomic and raise it after the send
- [x] `Validate` compares the numbers given out with the total passed on; `Run` ends with it instead of the last flush
- [x] Change the existing tests to reserve their numbers; remove `Pending`
- [x] Write the pipeline tests first, for `update` and `status`
- [x] `emit` calls `Reserve`, then sends with a `select` that also watches the context; its callers return its error. Fold `emitPipelineEntry` into it
- [x] Make the buffer before the stages start in both pipelines, and pass it and the pipeline's own context to the sink

### Step 3: Interrupted `status` (D6), the walk (D8) and the pool (D5)
- [x] Write the tests first: the error, `cache.idx` unchanged, the kept file, no empty hash, the pool's start-up error, a failed walk. After a cancelled hash the worker chooses at random between ending and sending, so the test for empty hashes works at the pool: it cancels during the hash, leaves room in the output, and repeats until chance cannot hide the defect
- [x] `getNextScannedFile` becomes one `select` on the scan channel and the context. When the channel is closed, it waits for the walk to return and gives its error, or the end. `scanComplete` goes, and so does its other reader, the `HasNext` override, which throws away the entry that it finds. Only tests call it, and `iteratorBase.HasNext` serves them. `nextScanned` is never set, and goes
- [x] Test the failed walk with a stub `Walker` that closes the channel, waits, then returns its error; the test loops on `Next`. The flag's own race gets no test: its window is a few instructions, so no test could be seen to fail on the old code
- [x] Read the buffer size once at the top of `hashPool.Run`; return its error with the output open; remove `errCh`. When all workers have ended, `Run` closes the output and returns `ctx.Err()`, which is nil for a normal run
- [x] The worker returns when the context is cancelled after a hash
- [x] `RunStatusPipeline` returns the caller's `ctx.Err()` when no stage reported an error. It keeps the caller's context under its own name: the pipeline's own context replaces it in the function today, and can learn of a cancel later
- [x] Update `TestStreamingInterruption`, delete the skipped signal case, add the test of the command. Run that one by name, without `-short`, with `-count=1 -v`

### Step 4: Dropped pages (D7) and the documents
- [x] `sortedRefsIterator.Next` drops from 0
- [x] Update `docs/ARCHITECTURE.md` and `pkg/doc.go`

### Step 5: Validation
- [x] `golangci-lint run ./...` and the full test suite, with the race detector and without `-short`; record how many tests passed, failed and were skipped
- [x] Peak memory and times with the scratch script from a-, baseline and new code in turns
- [x] The benchmark of one entry's cost, both versions, ten runs each
- [x] Compare index and output with the baseline's, at a small limit
- [x] Record all figures in f- and g-

## Code Changes
Only the limiter is shown, because its order of operations matters.

### Before
```go
delete(rb.pending, rb.nextSeqNum)
rb.nextSeqNum++

select {
case <-ctx.Done():
	return ctx.Err()
case rb.output <- pe:
}
```

### After
```go
// Reserve waits until fewer than limit entries are on their way through the
// pipeline, then gives out the next sequence number.
func (rb *reorderBuffer) Reserve(ctx context.Context) (uint64, error) {
	for rb.reserved-rb.nextSeqNum.Load() >= rb.limit {
		select {
		case <-rb.room:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	seq := rb.reserved
	rb.reserved++
	return seq, nil
}

// in flush, for each entry:
select {
case <-ctx.Done():
	return ctx.Err()
case rb.output <- pe:
}
delete(rb.pending, seq)
rb.nextSeqNum.Add(1) // before the signal, or a woken scan could miss it
select {
case rb.room <- struct{}{}:
default: // a signal is already waiting
}
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Out of scope, and in the backlog: the two existing defects of `update` found during the design review (a recreated file that is missing from `main.idx`, and `update` with paths dropping all other files).

**If you must defer work**:
1. Get user approval with clear rationale
2. Update success criteria to reflect descoped work
3. Create follow-up task immediately
4. Document deferral in Actual Results section

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Done in the planned steps. 334 edit-lines against 220 expected.

## Lessons Learned
Count the lines that go as well as those that come.
