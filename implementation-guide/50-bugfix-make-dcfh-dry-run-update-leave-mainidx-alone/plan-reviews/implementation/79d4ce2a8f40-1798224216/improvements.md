<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation   Task: 50
     Window start: 79d4ce2a8f409679221fc026e139ac167a3233ff   Run key: 79d4ce2a8f40-1798224216
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; four plain fields with omitzero, c- corrected too (Simple)
- improvements-2: applied — minor; one way through the function; the deferred call is for a real run only (Simple)

Improvements review, implementation plan of Task 50, round 1.

**Read.**
- In full: the plan, a-, b- and c- (written), and the current source of `pkg/update.go`, `pkg/pipeline_update.go`, `pkg/temp_index_writer.go`, `pkg/repo_local.go`, `pkg/scan_context.go` and `cmd/dcfh/update.go`.
- In part: `cmd/dcfh/common.go`, `pkg/repo.go`, `pkg/index_loading.go`, `pkg/wire.go`, and the changeset (first 150 of 164 lines).
- Not read: e- is an unwritten template. I did not open the source histories, as nothing here turns on them.
- First round on this file, so there is no prior lens review. The inputs say this lens had no findings on the design.

**Weighed and kept.**
- A dry run that writes a real temporary index outside the meta dir and discards it would need neither `drainRetired` nor `checkEntrySizes`. It loses: b- says a dry run writes no file, a killed run would leave one behind, and it writes the whole index for nothing.
- `drainRetired` and `checkEntrySizes` are justified. `writeCacheOutside` and `pkg/fix_entry_workflow.go` also call `WriteSerialised`, so the size check cannot simply move into the pipeline loop.
- `updateBase` is justified: two callers, one rule.
- The `dryRun` field in `ScanRun` is the smallest way to carry the option.

## Findings

1. **`DryRunOutput` and its pointer embedding are not needed: `omitzero` does this**

   Where: Step 4, first item; `cmd/dcfh/common.go` under Files to Modify; c- § JSON.

   c- justifies the extra exported type by saying that `omitempty` would also drop an empty list. `omitzero` does not: for a slice it drops only `nil` and keeps `[]`. The repository already relies on that difference in `pkg/wire.go:131` (`Unread`, where empty and nil mean different things), and `go.mod` has Go 1.26. I confirmed the rule in `go doc encoding/json`, but did not run an encoding of `UpdateOutput`.

   Do: put four plain fields in `UpdateOutput`: `dry_run`, `added`, `modified` and `deleted`, each with `omitzero`. `renderDryRun` already turns `nil` lists into `[]`, so a dry run prints all four keys and a real run none, as FR5 asks. Tests can still decode into `UpdateOutput`.

   Trade-off: the pointer ties the four keys together by type, whereas here a missed `nil` conversion would drop a key instead of printing `null`. Both break FR5, and the AC5 test for `[]` catches either. In return, one exported type and one level of indirection go. This changes a decision in c-, so correct its JSON section too.

   Grade: Simple, minor

2. **`performPipelineScan` does not need a second path that repeats the pipeline call and the cancel check**

   Where: Step 3, third item.

   The plan adds a separate dry-run branch ahead of the temporary name. It repeats the call to `runUpdatePipeline`, its error return and the `ctx.Err()` check. That check has a long comment on why it is needed (a cancelled run can return `nil` with partial results), and a second copy can drift from it.

   Do: keep one path. Generate the name only if `!sr.dryRun`, otherwise leave it empty. After the existing `ctx.Err()` check, return the totals if `sr.dryRun`. The deferred `discardMainIndexTemp("")` is harmless, as it returns when `os.Stat` fails. c-'s reason for having no name (not removing the file of a real update running at the same time) still holds.

   Trade-off: the deferred clean-up runs with an empty name in a dry run. If that is too implicit, guard the `defer` with the same condition; it is still less than a repeated run and check.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 2
summary: the extra exported JSON struct for dry-run keys can be plain omitzero fields, which keep empty lists; the dry-run branch in the pipeline scan repeats the run and cancel check where one early return would do
```