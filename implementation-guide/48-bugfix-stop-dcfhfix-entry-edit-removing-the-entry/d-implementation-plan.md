# Stop dcfhfix entry edit removing the entry - Implementation Plan
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
- **Template Version**: 2.2

## Goal
Implement Stop dcfhfix entry edit removing the entry following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends some `Efficient` (a check up front, a read before the backup) and buys `Correct` (an edit that cannot be done changes nothing) and `Simple` (one list of fields)
- **Expected size**: 330
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/fix_validated_entry.go`: `ApplyFieldFix` with the refused fields and wrapped errors; new `ValidateEntryEdit`
- `pkg/fix_run.go`: the check up front, `backupSubject`, and one function for `entry edit` and `entry remove`
- `pkg/fix_entry_workflow.go`: a failed edit is `fatal`; two functions go
- `pkg/fix_parse.go`: `ParseBoolValue` escapes the value; the comment at the top no longer speaks of validators in the command
- `cmd/dcfhfix/main.go`: uses `ValidateEntryEdit`; help texts

### Supporting Changes
- `cmd/dcfhfix/DESIGN.md`: the field list and warnings of FR6
- `pkg/fix_header.go`: the comment on `ParseUint16` no longer speaks of the validators in the command
- `pkg/fix_entry_edit_test.go`, `cmd/dcfhfix/entry_edit_test.go`: new tests, see e-

- **Deletes**: fixOpMutatesIndex, ProcessEntriesWithAppend, ProcessEntriesWithRemoval, entryFieldValidators, errWrap, entryEditJSON

## Implementation Steps
### Step 1: Tests first
- [ ] Write the tests of e- and see those of the fault fail on the present code

### Step 2: The list of fields
- [ ] `ApplyFieldFix`: each editable case assigns the value and the error of its parser; after the `switch` the error is returned as `invalid <field> value: %w`
- [ ] Refused cases: `dev`, `ino`, `hash`, `hash_type` ("cannot be edited; replace the entry with 'entry remove' and 'entry append'"), `path` and `size` (the present texts of the command), `json` ("not yet implemented"). Default: `unknown entry field: %q`
- [ ] `ValidateEntryEdit(field, value)`: `ApplyFieldFix` on an empty entry, only the error is returned
- [ ] `ParseBoolValue`: `%q` for the value

### Step 3: The walk
- [ ] `processSingleEntry`: a failed edit returns `entryOutcome{fatal: …}` with the path of the entry, escaped
- [ ] Delete `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval`

### Step 4: RunFix
- [ ] After the check for one subject and before the loop: `ValidateEntryEdit` for each `FixOpEntryEdit`
- [ ] `backupSubject(cmd, dest, req, writeRoot, warnOut)`: returns at once on a dry run or without `Backup`; else `confineBackupDir`, if there is a write root, and `CreateBackup`. Called in the cases of `header edit` and `entry append` of the `switch`, before their work
- [ ] `runEntryEdit` and `runEntryRemove` become one function, `runEntryRewrite`. It is what c- calls `writeMatched`, with the read included, so that the results of the read need not be passed on:
  1. collect, by the operation
  2. error: add the discarded count only, return the error
  3. nothing matched: return without a count
  4. dry run: add both counts, return
  5. `backupSubject`, `writeRepairedIndex`, then add both counts
- [ ] `backupOperationName`: the case of `entry edit` goes, as the default gives the same name. `backupDescription`: its `json` branch goes
- [ ] `fixOpMutatesIndex` goes; the comments on `runOneFixCommand`, on `FixOpRecoveryRebuild`, on `FixCommand` (`json`), on `FixResult.EntriesDiscarded` and in `runHeaderEdit` follow

### Step 5: The command
- [ ] `entryEdit` calls `ValidateEntryEdit` before the dry-run message; the `json` branch of `handleEntryCommand` goes
- [ ] The error without a match, for `edit` and `remove`: "no matching entries found for specified paths; the index was not changed"
- [ ] `showHelp` and `showEntryHelp`: the seven fields; no `json`, `hash`, `size`, `flags`, `hashtype`, `dev` or `ino` as a field to edit; times in seconds or as UTC. No example of `entry edit` with a pattern, as there are none

### Step 6: DESIGN.md
- [ ] "Entry Commands", the sentence on editable fields: the form of a time
- [ ] "Entry Commands", the warning about `dev`, `ino`, `hash` and `hash_type`: out; instead, the way to change them by `remove` and `append`
- [ ] "Entry Commands", the warning about a damaged index: the loss stays for a match, the sentence about a command without a match goes
- [ ] "Entry Commands", the sentence on `entry append`: it stores 0 for an `ino` that is left out, and `entry show` does not print it
- [ ] "Backup Management", the bullet about a command without a match: out
- [ ] "Path Handling", the bullet on paths without an entry: the exception for a damaged index goes

### Step 7: Validation
- [ ] `make build`, `make lint`, `go test -race ./...`
- [ ] The names under **Deletes** appear in no Go file

## Code Changes
None that is hard enough to show here.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
All steps belong to this task. What is left out is in the Constraints of b-, each with its backlog entry.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All steps done; 396 production edit-lines, 330 expected.

## Lessons Learned
State the order of early returns; two reviewers found the one that was wrong.
