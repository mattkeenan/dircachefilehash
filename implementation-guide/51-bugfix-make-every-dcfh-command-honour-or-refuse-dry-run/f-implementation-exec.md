# Make every dcfh command honour or refuse --dry-run - Implementation Execution
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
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

### Step 1: Tests
- **Planned**: the tests of e-, with those for the refusal failing on the old code
- **Actual**: `cmd/dcfh/dry_run_cli_test.go`, seven tests. With only the list added, the refusal tests failed
- **Deviations**: the files of TC-3 are of 4 KiB, as `--fs-dedupe` leaves smaller ones out

### Step 2: Code
- **Planned**: the list, the check and the help text in `root.go`
- **Actual**: as planned
- **Deviations**: none

### Step 3: Documentation
- **Planned**: the row of `--dry-run` in `README.md`
- **Actual**: the row, and the sentence above the table, which said that all options apply across the commands
- **Deviations**: none

### Step 4: Validation
- **Planned**: the tests of e- and the checks of the hook
- **Actual**: `fix-check`, `lint`, `vulncheck` and `test-race` pass. Five broken versions of the change each fail the tests: no check, check at the end of the function, `help` refused, `update` missing from the list, `status` added to it
- **Deviations**: none

## Blockers Encountered

The first version of TC-3 ran `update` in the process of the test. The tool keeps the repository that it found, and an earlier test had left the checkout's own there. So in the first run of the whole suite the test updated the `main.idx` of the checkout, which git ignores, and not that of its temporary repository. The earlier content of that file is lost. Now the test updates through the built tool, and forgets the kept repository before it runs anything in its own process. The checksums of all indices of the checkout are the same before and after the whole suite.

The present `TestResticStyleForgetFlags` runs a real `snapshot forget` on the checkout in the same way. The checkout has no snapshots, so nothing was lost there. It is in the backlog.

## Deferral Check
Before marking status=Finished, verify:
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (if applicable)
- [x] All design guidance in c-design-plan.md followed (if applicable)
- [x] No planned work deferred without user approval
- [x] If work deferred: Follow-up task created and linked (nothing deferred)

**If deferral required**: Get user approval, document rationale, create follow-up task.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Every command but `dupes`, `snapshot forget`, `snapshot remove` and `update` refuses `--dry-run` before it touches anything.

## Lessons Learned
`findDcfhRepo` keeps the repository it found for the whole process, tests included.
