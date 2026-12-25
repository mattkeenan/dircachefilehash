# Stop a long path making main.idx unloadable - Implementation Execution
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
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
Six steps: see the fault, one limit, the writer, replies from a remote side, tests, validation.

## Step Results

### Step 1: See the fault
- **Actual**: with only the constant `MaxPathLen` added, every test in `pkg/long_path_test.go` failed but one: `TestReplyWithLongBadNames`, whose names were refused before for their length or for the same reason as now. `repro.sh` with the old tool: at 3952 bytes `update` says "Updated index", and `status` and `update a` then fail on the size of 4104
- **Deviations**: the old index for AC7 is made in g-, where it is used

### Step 2: One limit
- **Actual**: as planned. `MaxPathLen` 4095, `MaxEntrySize` 4240, and both assertions
- **Deviations**: none

### Step 3: The writer
- **Actual**: as planned
- **Deviations**: none

### Step 4: Replies from a remote side
- **Actual**: as planned
- **Deviations**: none

### Step 5: Tests
- **Actual**: 11 new tests and `FuzzScanReplyNames` in `pkg/long_path_test.go`. Ten changes that each break one guard were tried; at least one test failed for each. A `takeTooLong` that does nothing fails the fuzz test on its seeds
- **Deviations**: none

### Step 6: Validation
- **Actual**: `make lint` finds nothing; `go test -race ./...` passes; the three fuzz tests ran 30 seconds each without a finding. `repro.sh` with the new tool: `update`, `status`, `update a` and `update` succeed at 3952 bytes and at 4068, which makes 4094 with the root. The search for the numbers finds the one limit and the guard of `RelativePath`; the other hits are the block size in `dupes`
- **Deviations**: none

## Blockers Encountered
None.

## Deferral Check
Before marking status=Finished, verify:
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (if applicable)
- [x] All design guidance in c-design-plan.md followed (if applicable)
- [x] No planned work deferred without user approval
- [x] If work deferred: Follow-up task created and linked

Nothing is deferred. The checks by hand of e- (TC-10, TC-14, and the commands of TC-1) belong to g-.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Two review rounds: nine findings in the first, of which eight are fixed and one is in the backlog; none in the second

## Lessons Learned
A test helper that skips on every error can hide that a test never ran
