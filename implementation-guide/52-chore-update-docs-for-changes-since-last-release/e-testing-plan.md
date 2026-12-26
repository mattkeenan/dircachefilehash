# Update docs for changes since last release - Testing Plan
**Task**: 52 (chore)

## Task Reference
- **Tracker ID**: internal-52
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/52-update-docs-for-changes-since-last-release
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Update docs for changes since last release.

## Test Strategy
### Test Levels
No Go file changes, so there are no unit tests to write. The docs are checked against the source and against the tools built from this branch.

### Test Coverage Targets
- Every current doc, by name lookup and link check
- Every command and example of `dcfh` and `dcfhfix` in them, by a run, or listed with the reason why not

## Test Cases
### Functional Test Cases
- **TC-1** (AC1, AC2): change list
  - **Given**: the table in d-
  - **When**: each row is compared with the docs after the change
  - **Then**: each doc named has the passage, corrected or confirmed, and a source or run that shows it; `CLAUDE.md` says that commands outside `dryRunCommands` refuse `--dry-run`

- **TC-2** (AC3): names
  - **Given**: the current docs after the change
  - **When**: a throwaway script looks up each identifier, file and option in the Go code without comments and tests, and in the list of files
  - **Then**: each miss is on the list of exceptions with a reason; "not yet implemented" in the code belongs to nothing that a current doc offers

- **TC-3** (AC3, AC4): commands of `dcfh`
  - **Given**: a throwaway repository with its own `HOME`, holding duplicates, names with spaces and a leading dash, a directory with a `.git` directory and one with a `.git` file
  - **When**: each documented command and example is run once, and each command outside the four with `--dry-run`
  - **Then**: each does what the doc says; `subrepo find` lists the first directory and not the second; the commands outside the four fail with the error that names the four

- **TC-4** (AC3, AC4): commands of `dcfhfix`
  - **Given**: the same kind of repository, then one with a damaged index
  - **When**: each documented command and both pipelines are run; on the damaged index `entry edit`, `append` and `remove`, with `--warnings-as-errors` and `remove` without
  - **Then**: they do what `cmd/dcfhfix/DESIGN.md` says: a command without a match changes neither index nor backups, the option leaves the damaged index alone, the plain run drops entries, and `fixes pop` brings the index back

- **TC-5** (AC5): the last check
  - **Given**: `docs/README.md`
  - **When**: its paragraph is compared with the runs in f- and g-, and the relative links of all current docs are resolved
  - **Then**: commit, date and scope of both checks are there, the exceptions are the real ones, both commits are on `main`, and no link is broken

- **TC-6** (AC6): scope of the diff
  - **When**: `git diff --stat main` is read
  - **Then**: it shows the three docs, the two records, this task's directory and at most the version file of CwF

### Non-Functional Test Cases
- **TC-7** (AC7): `CLAUDE.md` has at most 473 lines; the privacy check passes
- **TC-8**: `make test` passes, as nothing it reads changed

## Test Environment
### Setup Requirements
- Tools from `make build`; repositories below the temporary directory, never this checkout, which has a `.dcfh` of its own
- Not run: what needs an ssh server, a terminal (`--interactive-tree`) or reflinks (`dupes --fs-dedupe` with an effect), and the examples of `dcfhfind` alone (FR5)

### Automation
- The scripts stay outside the repository; whether to keep one is the owner's decision (`Seecr5YsOzctS3-CUFIX4A`)

## Validation Criteria
- [x] TC-1 to TC-8 pass

## Decomposition Check
As in a-: no signal, no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-8 pass.

## Lessons Learned
A damaged index is quickly made by overwriting the size field of one entry.
