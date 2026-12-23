# Bound the update reorder buffer - Implementation Execution
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Step Results" for each step
- [x] Document any deviations from plan

## Implementation Steps (from d-implementation-plan.md)
Steps 2 to 4 are one commit each. Each passed the pre-commit hook, which runs the linter, `govulncheck` and `go test -race -short ./...`.

## Step Results

### Step 1: Baseline
- **Planned**: build `9306db33` in scratch, with a benchmark of one entry's way through the sink and the buffer
- **Actual**: done. The benchmark gave about 163 ns for each entry
- **Deviations**: none

### Step 2: The limit
- **Planned**: the limit in the buffer, the sink's `Reserve` and cancellable sends, both pipelines
- **Actual**: as in c- and d-. `Pending` and `emitPipelineEntry` are gone
- **Deviations**: e- says that a test knows from the buffer's counts that the scan has stopped. `reserved` belongs to one goroutine, so a test cannot read it during a run. The pipeline tests look for a goroutine asleep in `Reserve` instead (`scanParked`), and the buffer's own tests use `testing/synctest`. Neither needs a hook in the buffer

### Step 3: Interrupted `status`, the walk and the pool
- **Planned**: D5, D6 and D8, with each test first seen to fail
- **Actual**: on the code of Step 2 these tests failed for the expected reason, and pass now: the interrupted `status` (while the scan waits, after a batch, at two other moments, and as a command), the interrupted second pass of `update` with paths, the entry with an empty hash, and the failed walk in the iterator and in `status`
- D8 was found by reading only. It is now reproduced: with a walker that failed after one of two files, the old `status` reported success and replaced `cache.idx`
- **Deviations**: the tests of the interrupted `status` are in a new file, `pkg/status_interrupt_test.go`. The test of the unreadable buffer size was not seen to fail before the fix. Which of the two errors came first was a matter of chance, and e- does not list it among those that must fail

### Step 4: Dropped pages and the documents
- **Planned**: D7; metaphor 4 in both copies, and the table row
- **Actual**: done
- **Deviations**: none

### Step 5: Validation
- **Entry cost** (medians of ten): baseline 165 ns, new 201 ns, so 36 ns more. Target: at most 100
- **Same result**: with a limit of 50 and a long hash first, `main.idx`, `cache.idx` and the output differ from the baseline's only in the bytes in which two baseline runs differ
- **Memory and time**: 500k small files, medians, baseline and new code in turns:

| Run | Peak, baseline | Peak, new | Time, baseline | Time, new |
|---|---|---|---|---|
| `update`, large file first (n=10) | 325 MiB | 77 MiB | 11.00 s | 11.49 s |
| `update`, large file last (n=3) | 60 MiB | 58 MiB | 11.68 s | 11.62 s |
| `update`, nothing changed (n=10) | 59 MiB | 59 MiB | 1.00 s | 1.02 s |
| `status`, large file first (n=3) | 59 MiB | 59 MiB | 11.00 s | 10.92 s |
| `update`, large file first and 100k small ones (n=3) | 355 MiB | 107 MiB | 11.00 s | 11.49 s |
| `update`, six large files spread over the tree (n=3) | 275 MiB | 79 MiB | 8.29 s | 13.83 s |

  The last row is the dearest case found. Large files that lie more than the limit apart can no longer be hashed at the same time, because the scan does not reach the second while the first is being hashed. c- does not name this case
- **Tests**: the whole suite with the race detector and without `-short`: 1222 passed, none failed, 18 skipped. None of the skipped tests is new. The new tests of TC-1 to TC-11, TC-13 and TC-21 passed 20 times in a row. `golangci-lint` reports nothing

### Step 6: Review
- **Round 1**: seven of eight findings applied. The important one: the test of the exact limit checked too early to see a place given out before the write. The wait for the walk to return now also ends on a cancel. The privacy finding was declined by the owner
- **Round 2**: two findings, both on tests, applied. The limit test now fails on every one of 100 runs when the total goes up before the send, and a new test covers the cancelled wait for the walk, seen to fail in the same way
- **Round 3** (two test files): five lenses had no findings. The round was recorded before the improvements reviewer had ended, so its report is missing from it, and the owner waived the range. That report had one minor finding: the new test could reuse `failingWalker`. Not done, because the shorter test would depend on that walker's delay
- **Not done**: an interrupted `status` over ssh can still keep entries without a hash. Added to the backlog entry `Mq7VI6gjUT1peZ0JrsFNww`, which holds the cause

## Blockers Encountered
None.

## Deferral Check
Before marking status=Finished, verify:
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (if applicable)
- [x] All design guidance in c-design-plan.md followed (if applicable)
- [x] No planned work deferred without user approval
- [x] If work deferred: Follow-up task created and linked (nothing deferred)

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The limit is in the buffer and covers `update` and `status`. The peak no longer depends on where a large file sorts. An interrupted `status` leaves `cache.idx` as it was.

## Lessons Learned
Check that every reviewer has ended before a round is recorded.
