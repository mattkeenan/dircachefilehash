# Reduce update RSS memory usage - Testing Plan
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Confirm, on the integrated branch, that the success criteria in `a-task-plan.md` are met. Each subtask already ran its own tests and measurements, so this plan does not repeat them.

## Test Strategy
- **Functional:** re-run the full suite and the lint gate once on the integrated HEAD. This catches interactions between the subtasks.
- **Performance:** no new measurements. HEAD's product code is identical to `d51a0f33`, the 34.3 squash; 34.4 changed only docs and its harness. The 34.3 NFT-1 and 34.4 runs were both made at that code. Check: `git diff d51a0f33 HEAD -- pkg cmd` is empty.
- **Security:** the g-phase changeset review over the whole Task 34 diff.

## Test Cases
| id | success criterion | given / when / then | evidence |
|---|---|---|---|
| TC-P1 | `--meta-dir` honoured | Given a cwd inside another repo. When running update, status, diff or dupes with `--meta-dir <ext>`. Then only `<ext>` is read and written. | `TestGlobalMetaDirHonoured` (34.1), re-run on HEAD |
| TC-P2 | no reload; fresh ≤ 0.2× | Given the Task 33 corpus. When running a fresh update. Then Maxrss ≤ 0.2× `main.idx`. | 34.2 g (0.04×); 34.3 NFT-1 (0.04×) |
| TC-P3 | incremental ≤ 2.0× | Given 10 % changed. When running update. Then Maxrss ≤ 2.0× `main.idx`. | 34.3 NFT-1, both passes (0.30×); 34.4 incr runs |
| TC-P4 | wall within +5 %, `majflt` flat | As TC-P2 and TC-P3. | 34.3 NFT-1 pass 1 and pass 2, with the spread footnotes; 34.4 D7 fresh repeats |
| TC-P5 | tests and gate green | Given HEAD. When running `go test ./pkg/... ./cmd/...`, golangci-lint and the `-race` gate. Then all pass. | re-run on HEAD |
| TC-P6 | product code unchanged since 34.3 | When running `git diff d51a0f33 HEAD -- pkg cmd`. Then the output is empty. | re-run on HEAD |

## Known Flake
`TestWireRepoDiffAndApplyAgainstInProcessRemote` fails in about 3.5 % of runs, and it did so before Task 34 too (BACKLOG). If it fails, re-run it once and record the failure.

## Test Environment
- Local machine, go1.27.4.
- No corpus runs: the performance evidence is reused (see Test Strategy).

## Decomposition Check
Done in `a-task-plan.md`.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 34
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
See g-testing-exec.md.

## Lessons Learned
None yet.
