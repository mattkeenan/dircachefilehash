# Add --warnings-as-errors to dcfhfix - Design
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Add --warnings-as-errors to dcfhfix.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `pkg/fix_entry_workflow.go`: changes, and shrinks — three walks over the entries become one, so that there is one place for the check
- `pkg/fix_run.go`: changes — `runEntryAppend` joins `runEntryRewrite`; `header edit` makes its own backup after its checks
- `pkg/fix_options.go`: one field more
- `pkg/fix_header.go`: `ApplyHeaderEdit` refuses a file that is shorter than its header
- `pkg/fix_recovery.go`: one line, as recovery must ignore the option
- `cmd/dcfhfix/main.go`, `cmd/dcfhfix/DESIGN.md`, `CLAUDE.md`: the option, and texts

### Architecture Choice
- **Decision**: `processAllEntriesWorkflow`, the walk of `entry edit`, serves all three commands. After it, `collectForEdit` compares the number of entries read with the header, and the end of the last one with the end of the file. If they differ it prints one warning, or returns an error if `WarningsAsErrors` is set.
- **Rationale**: it is the rule that the strict readers `collectEntryRefs` and `TranscodeLegacyIndex` already apply. An unreadable entry, a skipped neighbour, a cut file and a wrong count all show in the same two numbers. So one comparison covers every case of FR2, and no list of kinds of damage is needed. The walks of `append` and `remove` are copies of that of `edit` without an edit.
- **Trade-offs**: `Simple` and `Correct` over a smaller diff: the two copies go, instead of getting the check three times.

### Why not
- **A limit of 0 unreadable entries** instead of 100: stops at the first one, so the other warnings are lost, and it misses a covered neighbour.
- **A check of `EntriesDiscarded` in `RunFix`**: misses a covered neighbour, a cut file and a wrong count.
- **The checksum of the file**: refuses the repair of a single wrong field, where no entry is lost, and that is what the tool is for.

### Technology Stack
- Go standard library only.

## System Design
### Component Overview
- **`FixEntryFlags.WarningsAsErrors`**: set by the command from the option. Three places read it: `collectForEdit`, `backupSubject` in a dry run, and the dry run of the command.
- **`collectForEdit`**: reads the file, walks it and compares. Without paths it keeps every entry unchanged, as recovery uses it now. It no longer puts `failed to process entries: ` in front of an error, as the command does that for `edit` and `remove`. The branch in the walk for a repaired entry goes: its repair is a stub that always fails.
- **`readIndexForFix`**: new; reads a file for `collectForEdit` and `ApplyHeaderEdit`, and refuses one that is shorter than the header its version asks for. `checkEntryRegionAccess` of the loaders does not serve here, as it also refuses an unknown version, which `header edit` must be able to repair.
- **`runEntryRewrite`**: runs `entry edit`, `append` and `remove`. `append` parses its JSON, collects, and adds the entry; `remove` collects, and takes out the entries whose path matches. Then for all three, in this order: no match, nothing to do; `checkWritable`; `backupSubject`; end of a dry run; "Removing entry" lines; write. `collectForAppend`, `collectForRemoval`, their two walks and `runEntryAppend` go. With the first goes the memory reserved from the count in the header.
- **`checkWritable`**: new; refuses an unknown checksum type and a path longer than `format.MaxPathLen`, with the texts that the writer uses now. It looks at every entry to be written, as an index of version 3 can hold a path that is one byte too long for version 4. The writer keeps its own checks, for other callers.
- **`runHeaderEdit`**: checks field and value, returns on a dry run, makes the backup, then writes. The unfinished `json` form fails before the backup, so its branches in `backupOperationName` and `backupDescription` go.
- **`backupSubject`**: in a dry run with the option it looks for the backup folder and confines it, and writes nothing. In a dry run without it, it does nothing, as `TestRunFix_DryRunWritesNothing` expects.
- **`runRecoveryRebuild`**: clears the option in its copy of the request.
- **`cmd/dcfhfix`**: a dry run of the three commands calls `RunFix` with `DryRun` if the option is set, and stops on its error or on no match. Then it prints what it prints now. `append` checks its JSON before every dry run.

### Data Flow
1. The command turns options into `FixEntryFlags` and calls `RunFix`.
2. `RunFix` confines the path of the index and hands over to `runEntryRewrite`.
3. `collectForEdit` reads all entries, warns, and compares them with the header and the file.
4. `checkWritable` checks what is to be written.
5. Only after that, `backupSubject` confines the backup folder and fills it, and `writeRepairedIndex` replaces the index.

## Interface Design
### Command
`--warnings-as-errors`: fail instead of leaving out entries that cannot be read.

### Messages
- Warning, unless `-q`: `Warning: main.idx: read 2 of the 6 entries that the header counts`, followed by `, and data is left after the last one` if the last entry that was read ends before the end of the file. Recovery reads several files and prints it too, so it names the file
- Error: `main.idx: read 2 of the 6 entries that the header counts; the index was not rewritten (--warnings-as-errors)`, with the same addition. For `edit` and `remove` the command puts `failed to process entries: ` in front, as for their other errors

### Library
`FixEntryFlags` gets `WarningsAsErrors bool`. A refusal is an error from `RunFix`; `EntriesDiscarded` holds the unreadable entries, as at the limit of 100.

## Constraints
- The walk trusts the `size` of an entry to find the next one. The comparison finds a wrong size afterwards; it cannot say which entry had it.
- `EntriesDiscarded` keeps its meaning. Entries that were covered by a neighbour are not in it, only in the numbers of the warning.
- Without a match an index with an unknown checksum type still ends in "no matching entries": nothing is written, so the type does not matter.
- `append` parses its JSON before it reads the index, as `TestHandleEntryCommand` expects.

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Validation
- [ ] Design review completed
- `ProcessEntriesWithWorkflow` is called by tests only. It stays, as NFR5 keeps those tests unchanged.
- [ ] Every caller of the deleted functions is known: `runEntryRewrite` and `runEntryAppend` only

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed.

## Lessons Learned
One check after the walk replaces a check at each place where the walk can lose an entry.
