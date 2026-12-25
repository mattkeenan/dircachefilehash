# Stop update accepting paths it cannot use - Implementation Execution
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Step Results" for each step
- [x] Document any deviations from plan

## Step Results

### Step 1: See the fault
- **Actual**: `dcfh-before` built. The tests of changed behaviour failed on the old code for the reasons in a-; those of paths that stay accepted passed
- **Deviations**: none

### Step 2: The check
- **Actual**: as planned, in `pkg/update.go`
- **Deviations**: none

### Step 3: Both walks
- **Actual**: as planned. The shared search is `findListed`
- **Deviations**: none

### Step 4: The command
- **Actual**: as planned
- **Deviations**: none

### Step 5: Present tests
- **Actual**: `TestUpdatePathNotReached` and `TestUpdateHelpOnPaths` changed as planned. No other present test failed
- **Deviations**: `TestUpdatePathNamesNothing` is removed, as `TestUpdateRefusesPathToNothing` checks the same and more. `unreadKinds` is now `allKinds`, for all tests that need it

### After the first review
- `checkNamed` looks at the context before it loads `main.idx`: in a store that is closed already, nothing would release it
- b- and the help name one more difference that stays: a relative path in a directory that was entered through a followed symlink

### Step 6: Validation
- **Actual**: `go test -race ./...` passes, and `make lint` finds nothing. 15 changes that each break one thing were tried, among them all that d- names; each made at least one test fail. The indexes of `dcfh-before` and the new tool are the same, byte for byte, for five sets of paths
- **Deviations**: a local scan does not record a symlink without a target, before this task either, so the test expects its entry only for ssh repositories

## Blockers Encountered
None

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (if applicable)
- [x] All design guidance in c-design-plan.md followed (if applicable)
- [x] No planned work deferred without user approval
- [x] If work deferred: Follow-up task created and linked (none deferred)

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
`dcfh update` reads relative paths from the current directory, and refuses a path that names nothing before it hashes or writes anything

## Lessons Learned
Look for an existing test helper before writing one: three lenses reported the same copy of `lock`
