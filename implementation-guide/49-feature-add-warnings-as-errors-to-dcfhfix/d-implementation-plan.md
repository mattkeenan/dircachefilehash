# Add --warnings-as-errors to dcfhfix - Implementation Plan
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2

## Goal
Implement Add --warnings-as-errors to dcfhfix following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends some `Efficient` (a strict dry run reads the index) and buys `Correct` (a loss is noticed, a refused command leaves no backup) and `Simple` (one walk instead of three)
- **Expected size**: 330
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/fix_entry_workflow.go`: the comparison after the walk; `readIndexForFix`, `checkWritable`; five functions go
- `pkg/fix_run.go`: `runEntryRewrite` for all three commands; the backup of `header edit` after its checks
- `pkg/fix_options.go`: `WarningsAsErrors`
- `pkg/fix_header.go`: a file shorter than its header is an error
- `pkg/fix_recovery.go`: the option is cleared
- `pkg/temp_index_writer.go`: `pathTooLongError`
- `cmd/dcfhfix/main.go`: the option, its help line, the strict dry run

### Supporting Changes
- `cmd/dcfhfix/DESIGN.md`, `CLAUDE.md`: FR7
- `pkg/fix_strict_test.go`, `cmd/dcfhfix/strict_test.go`: new tests, see e-

- **Deletes**: collectForAppend, collectForRemoval, processAllEntriesForAppend, processAllEntriesForRemoval, runEntryAppend, backupOperationName, attemptErrorFixAtOffsetValidated

## Implementation Steps
### Step 1: Tests first
- [ ] `FixEntryFlags.WarningsAsErrors`, `DefineOption` and `fixFlags`, so that the tests compile; the comment and the "three flags" of the type follow
- [ ] Write the tests of e- and see those of a changed behaviour fail

### Step 2: The walk
- [ ] `readIndexForFix`: reads the file and returns "index file too small" if it is shorter than `V2HeaderSize`, or than `HeaderSizeForVersion` of its version. `collectForEdit` and `ApplyHeaderEdit` use it
- [ ] `processAllEntriesWorkflow` also returns where the last entry that was read ends
- [ ] `collectForEdit`: if `len(collected)` is not the count of the header, or that end is not the end of the file: the error of c- with the option, else the warning of c- on stderr unless `Quiet`. Errors of the walk are returned without the prefix
- [ ] `attemptErrorFixAtOffsetValidated` and its branch in `handleCorruptedEntry` go
- [ ] `checkWritable(checksumType, entries)`: `newFixMetaStore` for the type, as it does no I/O, and no path over `format.MaxPathLen`, with the text of the writer, which both take from a new `pathTooLongError`

### Step 3: RunFix
- [ ] `runEntryRewrite`, in this order:
  1. `append`: parse the JSON
  2. collect by `collectForEdit`; `append` and `remove` pass no paths, field or value
  3. error: add the discarded count only, return the error
  4. `append`: add the entry, one match. `remove`: split off the matching entries, keep their paths
  5. nothing matched: return without a count
  6. `checkWritable`
  7. `backupSubject`; on a dry run only its check
  8. not on a dry run: "Removing entry" lines unless `Quiet`, then `writeRepairedIndex`
  9. add both counts
- [ ] `backupSubject`: returns at once without `Backup`, and on a dry run without the option. Then `confineBackupDir`, if there is a write root as now. On a dry run the error of `BackupDir`, in the words of the real run; else `CreateBackup`
- [ ] `runHeaderEdit`: `json` stub, `ValidateHeaderEdit`, dry run, `backupSubject`, `ApplyHeaderEdit`
- [ ] The two collectors and the two walks for `append` and `remove` go, and so do `runEntryAppend`, `backupOperationName` and the `json` branch of `backupDescription`
- [ ] `runRecoveryRebuild`: a copy of `req.Flags` without the option goes to `mergeSourcesIntoEntries`
- [ ] Comments that speak of three walks, or of a backup that the caller has taken, follow

### Step 4: The command
- [ ] `showHelp`
- [ ] `runEntryCommand`: calls `runFixWrite` for the three commands, puts the prefix of c- in front of its error for `edit` and `remove`, and returns `errNoMatch` if nothing was matched. A dry run with the option calls it before its message, so both runs give the same error
- [ ] `entryAppend`: `ParseEntryFromJSON` first, for both runs, with the error text of `RunFix`
- [ ] The comment in `headerEditJSON` follows

### Step 5: Documents
- [ ] `DESIGN.md`: the option in the table, with what a dry run does with it and that it does not prove the index sound; the warning about dropped entries names it; the sentence on the backup of a refused `append` goes
- [ ] `CLAUDE.md`: the option in the list of `dcfhfix`

### Step 6: Validation
- [ ] `make build`, `make lint`, `go test -race ./...`
- [ ] The names under **Deletes** appear in no Go file

## Code Changes
None that is hard enough to show here.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
All steps belong to this task. What is left out is in the Constraints of b-.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All steps done.

## Lessons Learned
A prototype beside the plan showed where the two disagree, before the reviewers did.
