# Bound the update reorder buffer - Testing Plan
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Bound the update reorder buffer.

## Test Strategy
### Test Levels
- **Unit**: the reorder buffer without a pipeline, and the hash pool alone
- **Integration**: `update` and `status` pipelines at small limits, with a held hash and injected write faults
- **System**: the `dcfh` command, interrupted; index and output compared with the baseline's; memory and time on the test tree
- **Acceptance**: AC1 to AC10 of b-

### Test Coverage Targets
- **New and changed lines**: each one runs in at least one test
- **Waits**: each wait that the task adds or changes is ended once by progress and once by cancellation
- **Regression**: the whole existing suite passes. Only the tests that c- and d- name may change

## Test Cases
### Functional Test Cases
Buffer and pool, no pipeline:
- **TC-1** (AC1, AC2): the limit is exact
  - **Given**: a buffer with a limit of 3, and three places given out
  - **When**: a fourth is asked for, and then the first entry is passed on
  - **Then**: the fourth waits until that moment, and never more than 3 entries are waiting
- **TC-2** (AC3): the scan restarts early
  - **Given**: a full buffer whose writer takes one entry at a time
  - **When**: the writer takes the first entry
  - **Then**: `Reserve` returns while the other entries are still held
- **TC-3** (AC6): cancellation ends the wait
  - **Given**: a full buffer and a waiting `Reserve`
  - **When**: the context is cancelled
  - **Then**: `Reserve` returns the context's error
- **TC-4** (D5): a missing number is an error
  - **Given**: three numbers given out
  - **When**: the inputs close without the last one, and in a second case without the middle one
  - **Then**: `Run` returns an error in both; with all three it returns none
- **TC-5** (D5): the pool cannot read its buffer size
  - **Given**: a configuration whose hash buffer size is not valid
  - **When**: an `update` runs
  - **Then**: the error names the buffer size, not a missing number, and `main.idx` is unchanged

Pipelines, for `update` and `status` each:
- **TC-6** (AC1, AC2, AC4): the scan stops at the limit
  - **Given**: a small limit, two workers, the hash of the first file held, more files than the limit
  - **When**: the scan has stopped
  - **Then**: exactly the limit is waiting, the other queued files have been hashed, and the run finishes once the hash is released
- **TC-7** (AC5): no deadlock
  - **Given**: limits of 1, 100 and 101, and three mixes: only the oldest entry needs a hash, only the oldest does not, both kinds in turn
  - **When**: each run starts
  - **Then**: each finishes within 30 seconds with a complete index
- **TC-8** (AC6, AC7): an interrupt while the scan waits
  - **Given**: the state of TC-6
  - **When**: the context is cancelled
  - **Then**: the run ends within 5 seconds with an error, and `main.idx` and `cache.idx` are unchanged
- **TC-9** (AC6, AC7): a failed write while the scan waits
  - **Given**: the state of TC-6, with a write fault that is let through only after the scan has stopped
  - **When**: the fault strikes
  - **Then**: as TC-8, and the error is the fault

Interrupted `status`:
- **TC-10** (AC7): finished hashes are kept
  - **Given**: `status` over more changed files than one write batch
  - **When**: it is cancelled after a batch is written, and `status` runs again
  - **Then**: the partial file loads and is not empty; the second run does not hash its files again, and gives the same result as a run without the interrupt
- **TC-11** (AC7): no empty hash is kept
  - **Given**: the pool alone, with room in its output, and a hash cancelled midway; 50 times, so that chance cannot hide the defect
  - **When**: the pool has ended
  - **Then**: no entry without a hash was passed on. In a whole `status` run, every entry in the partial file has its correct hash
- **TC-12** (AC7): the command
  - **Given**: `dcfh status` running as a process on files that take long to hash
  - **When**: it gets SIGINT
  - **Then**: it exits with an error, and `cache.idx` is unchanged
- **TC-13** (AC7): `update` with paths, interrupted in its second pass
  - **Given**: a repository with files inside and outside the path
  - **When**: the second pass is cancelled, and `status` runs
  - **Then**: the first pass's `main.idx` is in place, and `status` gives the same result as without the interrupt
- **TC-21** (AC7, D8): a walk that ended early
  - **Given**: a stub walker that sends some entries, closes its channel, and returns its error a moment later
  - **When**: `Next` is called until it gives an error or the end; and, in a second case, `status` runs with this walker
  - **Then**: the iterator gives the error. `status` fails, and its partial file marks no file as deleted that exists

Same result:
- **TC-14** (AC8): the baseline's index and output
  - **Given**: two copies of one tree, and a build whose limit is small enough for the scan to stop
  - **When**: the baseline and the new code each run `update`, then `status`, after the same changes
  - **Then**: indexes and output are equal byte for byte, apart from what differs between two baseline runs; that difference is measured first

### Non-Functional Test Cases
- **TC-15 Memory** (AC9): on the test tree, `update` after a change to the file that sorts first peaks at most 64 MiB above one after a change to the last. Medians of three runs, baseline and new code in turns
- **TC-16 Time for each entry** (AC9): the benchmark's difference is at most 100 ns, medians of ten runs each
- **TC-17 Time, one long hash** (AC9): at most the baseline's time plus an update with nothing changed, medians of ten
- **TC-18 Time, worst case** (AC9): many smaller changed files behind the large one; reported, with no target
- **TC-19 Goroutines** (AC10): the number returns to its starting value after a normal, an interrupted and a failed run
- **TC-20 Many long hashes** (D7): mapped pages of `main.idx` do not grow with the number of long hashes; read from the peak of a run with several
- **Security**: no case of its own; NFR4 adds no input, file or permission

## Test Environment
### Setup Requirements
- The seams that exist: `withHashPreReadHook`, `withOpenFault`, `withSyncFault`, `withRenameFault`. The limit is set the same way, so none of these tests may run in parallel
- A test knows that the scan has stopped from the buffer's own counts, not from a sleep
- The baseline build and the test tree are made in scratch. The two large files are sparse
- No figure or path that describes the machine goes into g-

### Automation
- TC-1 to TC-13, TC-19 and TC-21 are Go tests, and run in the hook and in CI with the race detector. A case that needs more than a few seconds is skipped with `-short`, and runs in g-
- TC-14 to TC-18 and TC-20 are run by hand in g-, from scripts in scratch

## Validation Criteria
- [x] TC-1 to TC-17 and TC-19 to TC-21 pass; TC-18 is reported
- [x] Each new test for a repaired defect is first seen to fail on the old code: TC-8 (`status`), TC-11, TC-12, TC-21
- [x] The whole suite passes under the race detector, without `-short`, and the passed, failed and skipped tests are counted. TC-6 to TC-11 and TC-21 pass 20 times in a row
- [x] `golangci-lint run ./...` reports nothing

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases pass; three tests were added in g-.

## Lessons Learned
A test cannot read counts that belong to one goroutine. `testing/synctest` answers the same question.
