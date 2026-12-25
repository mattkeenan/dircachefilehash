# Make dcfh --dry-run update leave main.idx alone - Design
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Make dcfh --dry-run update leave main.idx alone.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `cmd/dcfh/update.go`: changes. Hands the option on, and has an output of its own for a dry run
- `cmd/dcfh/common.go`: changes. `UpdateOutput` gets the keys of FR5
- `pkg/repo.go`: changes. `ApplyRequest` gets `DryRun`; the comments on `UpdateResult` say when the lists are filled, and what the totals of a dry run are
- `pkg/repo_local.go`: changes. `Apply` hands the option to the run, and makes the collector for it
- `pkg/scan_context.go`: changes. `ScanRun`, which holds the state of one run, gets the option
- `pkg/update.go`: changes. A missing `main.idx` is not created, the cache is left alone, two warnings
- `pkg/pipeline_update.go`: changes. The loop of the last stage moves out of `runWriteStage`
- `pkg/temp_index_writer.go`, not named in a-: changes. The check of the size of an entry becomes a function, as both last stages need it
- `pkg/ignore.go` and `pkg/metastore.go`, not named in a-: change. Only `init` creates the `ignore` file

### One pipeline, another last stage
- **Decision**: a dry run takes the update pipeline as it is: comparison, hash pool, reorder buffer. The loop of the last stage becomes a function, `drainRetired`: it reads the entries, serialises and counts them with `serialiseForWrite`, and gives them in batches to a function that it is handed. `runWriteStage` opens the file, hands on `WriteSerialised` and closes the file; a dry run hands on the check of the size alone
- **Rationale**: what the real update would change is what this pipeline finds. The collector drops the files that turned out unreadable, which only the hash stage knows
- **Trade-offs**: `Simple` over `Efficient`: the changed files are hashed, and a real update hashes them again. `runWriteStage` also serves `status`, so both real runs take the moved loop; it closes the file in one place now, on success and on an error as before. A second loop beside the present one was weighed: it leaves the real run untouched, but has the rules for what is skipped, counted and refused twice
- **Limit**: an index of an older version can hold entries of directories. If a file that cannot be read now has such a name, the real update drops the entry and the dry run does not name it. Accepted, as no present version writes such an entry

### The option travels in `ScanRun`
- **Decision**: a field beside `named` and `needUnreadList`, set by `Apply`
- **Trade-offs**: `Simple`: no signature changes. The zero value is the real run, so all other callers stay as they are

### No name for a temporary index
- **Decision**: `performPipelineScan` makes no name in a dry run, removes nothing, and returns after its check for a cancelled run
- **Rationale**: the names have a resolution of one second. The deferred removal of a dry run could hit the file of a real update that runs at the same time

### A missing `main.idx`
- **Decision**: the two update routes ask for the entries through one function, which gives an empty list in a dry run if the file is missing. `checkNamed` takes a missing file for one without entries
- **Trade-offs**: `loadMainIndexShared` keeps creating the file for all other commands (`Simple` over a wider clean-up). A real run never sees the second change, as it has created the file by then

### A missing `ignore` file
- **Decision**: loading takes a missing file for one without patterns, and `CreateMetaStore`, which `init` uses, creates the default file
- **Rationale**: opening the repository loads the patterns before any option of the command is known, and creates the file today, also through a symlink that points to nothing
- **Trade-offs**: `Simple` over an option for the loading. No other command puts back a deleted `ignore` file any longer. It has only comments, so no result changes

### Warnings about damaged index files
- **Decision**: `updateWarningError`, which already carries totals and a warning out of an update. The two texts are "main.idx cannot be read and would be replaced, every file counts as new: …" and "the update would drop the unreadable <file>: …"
- **Trade-offs**: the real update of everything still says nothing about a damaged `main.idx`: a- asks that a real run prints what it did before

### JSON
- **Decision**: `UpdateOutput` gets four fields with `omitzero`. `renderDryRun` makes an empty list of a list that is `nil`
- **Rationale**: `omitzero` drops a list that is `nil`, as in a real run, and keeps an empty one, which `omitempty` would drop as well. The lists of the collector start as `nil`
- **Trade-offs**: `Simple` over a second output type. A list that stays `nil` by mistake would lose its key; the test of AC5 sees that

## System Design
### Component Overview
- `ApplyRequest.DryRun`: the question; `UpdateResult` answers with the paths as for `CollectChanges`
- `drainRetired`: the loop of the last stage, for a real and a dry run
- `checkEntrySizes`: the check that `WriteSerialised` has now
- `updateBase`: the entries of `main.idx` for both update routes
- `renderDryRun`: the paths and counts for people, or the JSON, beside `renderUpdateResult`

### Data Flow
1. `update` prints the first line, in the place of "Updating …", before the scan; it sets `ApplyRequest.DryRun` from `--dry-run`; the tree is off
2. `Apply` makes the collector and sets the option in the `ScanRun`
3. `updateFullRepository` or `updateSpecificPaths`: `updateBase`, then `performPipelineScan`
4. `performPipelineScan`: the pipeline with `drainRetired` alone as the last stage; an error if the run was cancelled
5. The update route returns before it touches the cache, with a warning if an index file is damaged
6. `renderDryRun`, then the warnings as now

## Interface Design
- New in the library: `ApplyRequest.DryRun`. With it `Added`, `Modified`, `Deleted` and `DeletedSizes` of the result are filled. The collector copies the deleted paths, which point into the mapping of `main.idx`, so the result can be read after the repository is closed
- Output for people:
  - first line "DRY RUN: update in <root>", with the marker of `snapshot forget`
  - a line for each path: "Would add entry: <path>", "Would modify entry: <path>", "Would delete entry: <path>". The verbs are those of `status`; "entry" stays, as no file is touched
  - last line "Would add 1, modify 2 and delete 1 entries; main.idx was not changed", or only "No entry in main.idx would change"; with `-v` also the path arguments, the time and the totals, as in a real run
  - `<root>` and each `<path>` pass through `dcfh.SanitiseLabel`, as the names come from the scanned tree. The JSON has the real names (NFR4)
- JSON: `dry_run`, `added`, `modified`, `deleted`; `message` is "DRY RUN: main.idx was not changed"
- Help: a paragraph in `dcfh update --help`, and `--dry-run` beside `--json` where it says when the tree is off
- Exit status and errors: those of the real run

## Constraints
- An ssh repository takes the same way: `Apply` runs on this side, and the remote side only walks and hashes. Nothing on the wire changes
- `runUpdatePipeline` keeps its parameters; the path of the temporary index is empty in a dry run

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Validation
- [ ] Each FR and NFR of b- has a place in a decision, the data flow or the interface
- [ ] Every write on the way of an update is either not reached or replaced: the empty `main.idx`, the temporary index, the rename, the clean-up, `cache.idx`, the `ignore` file

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed, with a copy of the deleted paths added in f-.

## Lessons Learned
For each result, ask who owns its strings and how long they live.
