# Stop a failed scan counting as deleted files - Implementation Execution
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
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
All six steps of d-, in order. The tests and the lint run passed after the last one.

## Step Results

### Step 1: The list, and the local scan
- **Actual**: as planned
- **Tests first**: run against the old behaviour, with the new types present but not connected. The tests for unread places, for the root and for the link chains failed. TC-6 and TC-7 (what is really gone) and the ignored places passed already, so they only guard against going too far

### Step 2: The warnings
- **Actual**: as planned
- **Deviations**: the CLI tests were written together with the code, and not run against the old code

### Step 3: `dcfh remote` and shell mode send the list
- **Actual**: as planned. The judgement of a listing error was the same in both walks, so it is one method, `unreadPlaces.listingFailed`
- **Deviations**: the tests of steps 3 and 4 were written with the code. In place of seeing them fail first, 33 single lines of the change were broken one at a time in a copy of the tree. Three were not noticed, which gave three more tests: `TestListedPlaceWasSeen`, `TestStatusOfPartlyReadDirectory`, and a case in `TestIgnoredUnreadPlace`. After that all 33 were noticed

### Step 4: The walker reads the list
- **Actual**: as planned. The three unread cases of `update` and `status` now run on local, `dcfh remote` and shell repositories alike

### Step 5: Texts
- **Actual**: help of `update`, `status`, `diff` and `snapshot`, and `docs/ssh-shell-mode.md`

### Step 6: Validation
- `go test -race -short ./...` and `make lint` pass. `FuzzParseFindOutput` ran for 20 seconds without a finding
- The runs of b- with the built tools: `in` with mode 000, 444 and 111 keeps its entries in `main.idx`, `status` reports nothing as deleted, and both warn and exit with 0. `update in/a.txt` too
- An unreadable root (mode 000 and 444) with an external `.dcfh`: `update` and `status` fail, and `main.idx` is unchanged. The old binary emptied it and exited with 0
- System calls of `status` on 201 directories with 1000 files, before and after: `newfstatat` 1206 and 1207, `openat` 204 and 204, `getdents64` 416 and 416
- No outdated text was found by the search of d-

### Present tests that changed
- `pkg/scan_filter_test.go`: the calls take one more return value
- `pkg/wire_client_shell_test.go`: the new records, and the command without `sort`. `TestParseFindLineRejectsMalformed` became `TestParseFindOutputRejectsMalformed`
- `cmd/dcfh/update_render_test.go`: no `showTree`, and the text of the warnings moved to the test of `printWarnings`
- `pkg/update_paths_test.go`: a hook in the recording driver, no changed expectation

- `cmd/dcfh/diff_lifetime_cli_test.go`: `runDcfhIn` now runs through `runDcfhTo`, no changed expectation

The tests with permissions and those of shell mode ran and were not skipped.

### Reviews
- **Round 1**: twelve small findings, some of them twice, all applied. The one visible change: a root that `find` may not list gives the same error as on the other routes, with its path. The help of `diff` and `snapshot status` now refers to that of `status` for the details
- **Round 2**: three findings on the wording of two texts from round 1, all applied. A file `in-x`, which sorts between a directory and what is below it, joined `TestUnreadWhicheverRunsAhead`
- **Round 3**: no findings
- A reviewer found that shell mode hashes a file named `-` from stdin. That is older than this task, and is now backlog entry `ZYE-pxCIOzkUAXdVP2Y7Dw`

## Blockers Encountered
None.

## Deferral Check
Before marking status=Finished, verify:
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
A scan names what it could not look at. `update` keeps those entries, `status` and `diff` do not report them as deleted, and each place gives a warning. An unreadable root fails the command.

## Lessons Learned
Tests that were not seen to fail first need another check. Breaking single lines found three gaps.
