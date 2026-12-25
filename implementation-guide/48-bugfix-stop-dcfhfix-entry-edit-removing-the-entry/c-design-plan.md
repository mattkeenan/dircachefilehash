# Stop dcfhfix entry edit removing the entry - Design
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Stop dcfhfix entry edit removing the entry.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `pkg/fix_run.go`: changes. The backup of `entry edit` and `entry remove` moves behind the read; the branches for `entry edit json` go, and so does `fixOpMutatesIndex`
- `pkg/fix_entry_workflow.go`: changes. A failed edit ends the walk. `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval` go: no caller, and they write past `RunFix`. A program outside this repository that calls them would break (`Simple` over a compatibility that nobody is known to use)
- `pkg/fix_validated_entry.go`: changes. `ApplyFieldFix` becomes the one list of fields
- `cmd/dcfhfix/main.go`: changes. `entryFieldValidators`, `errWrap` and `entryEditJSON` go
- `cmd/dcfhfix/DESIGN.md`: changes, see FR6
- `pkg/fix_parse.go`, not named in a-: changes. `ParseBoolValue` escapes the value in its error

### One list of fields
- **Decision**: the `switch` in `ApplyFieldFix` is the list. A new `ValidateEntryEdit(field, value)` applies the edit to an empty entry and returns the error. The command calls it before the dry-run message, `RunFix` before its first command
- **Rationale**: `ApplyFieldFix` works on a copy and does no I/O, so a check by trial costs nothing and cannot disagree with the edit
- **Trade-offs**: `Simple` and `Efficient` over the exact shape of `headerFieldEditors`, which keeps two functions for each field. The name and the use follow `ValidateHeaderEdit`

### Refused fields
- **Decision**: `dev`, `ino`, `hash`, `hash_type`, `path`, `size` and `json` have their own cases with a reason; everything else is "unknown entry field". The messages of the command move into the library, "invalid <field> value" around the error of a parser included. A name that is not known is printed escaped
- **Trade-offs**: `Simple` for the user, for a few more lines

### Order of a write
- **Decision**: `entry edit` and `entry remove` read, stop if no path matches or on `--dry-run`, make the backup, write. `header edit` and `entry append` keep the backup first, each asking for it in its own case of the `switch`. `fixOpMutatesIndex` goes: it decided on the early backup for all four, and the comment on `FixOpRecoveryRebuild` that names it changes
- **Rationale**: only after the read is it known whether there is something to write
- **Trade-offs**: `Correct`. If another program replaces the index between the read and the backup, the backup holds the newer index, which is also the one that the write replaces. So the backup is what `fixes pop` has to bring back. The newer changes are lost from the index either way, as now

### A failed edit in the walk
- **Decision**: `processSingleEntry` returns it as `fatal`, which the walk already hands on
- **Rationale**: after the check up front this cannot happen through `RunFix`. The walk still must not turn a refusal into a loss, if a later change forgets the check
- **Trade-offs**: less code than now

## System Design
### Component Overview
- `ApplyFieldFix`: knows the fields, their parsers and the reasons for refusal
- `ValidateEntryEdit`: the same question without an entry
- `RunFix`: checks every `entry edit` first, then runs the commands
- `backupSubject`: the confinement check of the backup folder and `CreateBackup`, called for `header edit`, for `append` and by `writeMatched`
- `writeMatched`: the common end of `edit` and `remove`: nothing to do, or backup and write

### Data Flow
1. `RunFix`: `ValidateEntryEdit` for each `entry edit`; an error ends the request
2. `runOneFixCommand`: `confineWriteDest`, as now
3. `collectForEdit` or `collectForRemoval`: read and walk, as now
4. `writeMatched`: return if nothing matched, without a count, or on a dry run; else `backupSubject`, then `writeRepairedIndex`

## Interface Design
- New: `func ValidateEntryEdit(field, value string) error`
- Gone: `ProcessEntriesWithAppend`, `ProcessEntriesWithRemoval`
- `RunFix` with an `entry edit` that is refused: an error, an empty result, nothing read or written. Without a match: no error, both counts 0, as nothing was dropped. A dry run reports the counts of the real run. The error over the limit of 100 still reports `EntriesDiscarded`
- The command without a match: "no matching entries found for specified paths; the index was not changed"
- The walk prints "discarding" for an unreadable entry and "Removing entry" for a match before anything is written. Both stay: if nothing is written, the command ends with an error and a caller of `RunFix` sees the counts or the error; `tw79jSmDuZd7503NCT1riw` decides about these entries

## Constraints
- `collectForEdit` with no path and no field serves the recovery and the conversion. The check of the field therefore stays out of it
- No format of a file or of the wire changes

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Validation
- [ ] Each FR of b- has a place in the data flow or in a decision
- [ ] No present test relies on a function that goes

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed. A dry run without a match now reports 0, which the first text left open.

## Lessons Learned
Trying an edit on an empty entry checks it without a second list of fields.
