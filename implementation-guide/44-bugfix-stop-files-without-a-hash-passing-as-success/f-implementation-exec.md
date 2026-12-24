# Stop files without a hash passing as success - Implementation Execution
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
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

The six steps of `d-implementation-plan.md`, "Implementation Steps".

## Step Results

The steps were not made one after the other: the signatures of steps 1 to 3 depend on each other, so the code went in at once and was tested as a whole.

### Tests first
`pkg/unhashed_test.go` was written against the old API. All 12 tests in it failed on the old code: TC-1 to TC-8, TC-11 to TC-13 and the first part of TC-18.

### Step 1: Symlinks and directories of a remote side (D5)
- **Actual**: as planned

### Step 2: Shell mode (D6)
- **Actual**: as planned

### Step 3: Whose failure it is, and what becomes of it (D1, D2, D3, D7)
- **Actual**: as planned
- **Deviations**: `runWriteStage` returns `writer.Close()` directly together with the totals, as the new check took it over the complexity limit of the linter. The caller drops the totals on an error

### Step 4: No hash is never up to date (D4)
- **Actual**: as planned

### Step 5: Texts
- **Actual**: as planned

### Step 6: Validation
- **Actual**:
  - `go test -race -short ./...` passes, `make lint` gives 0 issues
  - the baseline of b- again, with the built tool as an ordinary user: `update` warns about both files and exits with 0, `dupes` lists nothing, and a second `update` and `status` warn again
  - the text search found no other description of the old behaviour. `pkg/shutdown_test.go:128` and `pkg/iterator_filesystem_test.go:59` stay true

### Tests written after the code
The tests for TC-9, TC-10, TC-14 to TC-17, TC-19, TC-20 and the rest of TC-18 need the new signatures. To see them fail, 30 changes that each break one rule were built with `go test -overlay`. All 30 make a test fail. One did not at first: an old directory entry was kept for a file that cannot be read. `TestUnhashedFileInPlaceOfDirectoryEntry` was added for it.

`FuzzParseHashOutput` ran for 30 s, 8.8 million inputs, without a failure.

### Present tests that changed
- New signatures only: `pkg/hash_pool_test.go`, `pkg/reorder_buffer_test.go`, `pkg/ssh_auth_test.go`, the runners in `pkg/wire_client_shell_test.go` and `pkg/unread_remote_test.go`
- `TestParseHashOutput`, `TestParseHashOutputEscapes`: the line of `/dev/null`
- `TestParseHashOutputRejectsNonHex` is gone. `TestRefusedHashes` checks that such a hash fails the command
- `TestScanEdge_DeleteBeforeHash_Tolerated`, `TestScanEdge_FileToDirBeforeHash_Tolerated`: they wanted an entry without a hash, which is the fault. They now want no entry and a warning
- `TestRemoteGoneIsNotUnread`: a remote side gives no directories any longer

### Found on the way
A remote side lists symlinks that lead to a directory or to nothing, and a local scan skips them. That is a further case of the backlog entry `3n3TljbguIxB0dq4x2DH7Q`, and it goes there at the end of the task. `TestRemoteTreeMatchesLocal` states the difference.

### Review
Round 1 (`03552ad8e197-1798148704`): 10 findings, all applied. One was important: after a signal, `dcfh remote` goes on answering and gave its cancel as an error of each file, so the caller took every remaining file for unreadable and finished with success. `HashFiles` in `pkg/wire_handler.go` now returns the cancel as the error of the request. This departs from c-, which leaves that file as it is. `TestInterruptedRemoteHashesNothing` fails with the old handler. A remote program that is not upgraded keeps the fault.

Round 2 (`74026732803e-1798148955`): 3 minor findings, all applied: the comment of `HashFiles`, and a check that the reason of a file from the remote side is escaped. Round 3: no findings.

### Environment
Run as an ordinary user, so the permission tests ran. The shell-mode tests ran too, with the GNU tools of this machine and `sh` in place of ssh.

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

**If deferral required**: Get user approval, document rationale, create follow-up task.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Files without a hash no longer pass as success; see "Step Results".

## Lessons Learned
Breaking each rule once, through a build overlay, found a rule without a test.
