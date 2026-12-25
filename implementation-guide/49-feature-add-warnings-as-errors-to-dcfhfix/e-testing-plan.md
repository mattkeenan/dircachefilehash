# Add --warnings-as-errors to dcfhfix - Testing Plan
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Add --warnings-as-errors to dcfhfix.

## Test Strategy
### Test Levels
- **Unit Tests**: `pkg/fix_strict_test.go`, through `RunFix`
- **Integration Tests**: `cmd/dcfhfix/strict_test.go`, through `dispatchCommand`
- **System Tests**: a script in g- with the built tools of this branch and of `main`

### Test Coverage Targets
- Each acceptance criterion of b- has a test
- No present test changes

## Test Cases
The five damaged indexes: a path that cannot be read; an entry whose size covers its neighbour; a file cut between two entries; a header count that is too high; one that is too low.

### Functional Test Cases
- **TC-1** (AC1, AC2): strict commands
  - **Given**: each damaged index, one with 101 unreadable entries, and a sound one
  - **When**: `entry edit`, `append` and `remove` run with the option and `Quiet`, `edit` and `remove` also for a path without a match
  - **Then**: on a damaged index an error with both numbers and the name of the index, `data is left` for the low count, and a folder that did not change; on the sound one success with one backup
- **TC-2** (AC1): the last entry cannot be read, so the message says that data is left
- **TC-3** (AC3): strict dry run
  - **Given**: the indexes of TC-1, unusable JSON, an appended path that is too long, an unknown checksum type, an index of version 3 with a path that is too long for version 4, a path without a match, an index without `.dcfh`
  - **When**: the commands run with the option and `--dry-run`
  - **Then**: each fails with the error of the real command and prints no "Removing entry"; the sound index succeeds; the one without `.dcfh` succeeds with `--backup=false`; no folder changes
- **TC-4** (AC4): default
  - **Given**: the damaged indexes
  - **When**: the commands run without the option
  - **Then**: they succeed with one backup, and stderr has the new warning; with `Quiet` it has none
- **TC-5** (AC4): refusals that leave no backup: the unusable inputs of TC-3 without `--dry-run`, `header edit json`, a bad field of `header edit`
- **TC-6** (AC5): an earlier command of the same request stays done when a later one is refused
- **TC-7** (AC6): recovery from a damaged source gives the same index with and without the option; `header edit` in a dry run with the option and without `.dcfh` succeeds
- **TC-8** (AC7): the help names the option
- **TC-9** (AC8): an index of version 4 with 96 bytes gives an error in the three commands and `header edit`; `append` on a header with the largest count allocates less than 16 MiB
- **TC-10** (AC9): a `fixes` folder that leads outside the write root, for `append` and `header edit`, and in a strict dry run; a dry run without the option does not look there

### Non-Functional Test Cases
- **System**: the built tools on a damaged repository: exit status, stderr with `-q`, folder unchanged; without the option the index is byte for byte the one that the tool of `main` writes, time stamp aside

## Test Environment
### Setup Requirements
- Temporary folders only; the helpers of `fix_entry_edit_test.go`, `long_path_test.go` and `entry_edit_test.go`

### Automation
- `go test`, run by the commit hook and by CI

## Validation Criteria
- [ ] TC-1 to TC-10 pass
- [ ] `go test -race ./...` and `make lint` pass
- [ ] The system script passes

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All cases run and pass.

## Lessons Learned
Say for each damaged index what the message must not say, too.
