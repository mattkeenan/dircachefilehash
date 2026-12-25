# Add --warnings-as-errors to dcfhfix - Implementation Execution
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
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
See d-implementation-plan.md.

## Step Results
Step names as in d-implementation-plan.md.

### Step 1: Tests first
- **Actual**: `pkg/fix_strict_test.go`, `cmd/dcfhfix/strict_test.go`. On the old code, with an option that does nothing, the tests of changed behaviour fail. The one for a file shorter than its header ends in the panic that it is there to prevent. It stops the run, so the two tests after it were run on their own, and fail as well: `append` asked for 34 GB for a header with the largest count

- **Deviations**: from review round 1. The tests now also check that the message does not speak of data left when there is none, and use the present helper `corruptAt`. The test without a `.dcfh` folder is skipped if there is one above the temporary folder, as it would write a backup there

### Step 2: The one reader
- **Actual**: as planned

### Step 3: RunFix
- **Actual**: as planned

### Step 4: The command
- **Actual**: as planned

### Step 5: Documents
- **Actual**: as planned

### Step 6: Validation
- **Actual**: `make build`, `make lint` and `go test -race` pass; the deleted names are in no Go file; no present test changed; the helper `optsWith` defines the new option

## Blockers Encountered

[Document any blockers and resolutions]

## Deferral Check
Before marking status=Finished, verify:
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (if applicable)
- [x] All design guidance in c-design-plan.md followed (if applicable)
- [x] No planned work deferred without user approval
- [x] If work deferred: nothing deferred

**If deferral required**: Get user approval, document rationale, create follow-up task.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
With `--warnings-as-errors`, `entry edit`, `append` and `remove` fail before anything is written if they cannot read the whole index. Without it they go on as before, with one more warning.

## Lessons Learned
Counting what was read finds losses that no single entry reports, such as an entry covered by its neighbour's size.
