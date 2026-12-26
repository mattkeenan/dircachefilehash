# Make every dcfh command honour or refuse --dry-run - Testing Plan
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Make every dcfh command honour or refuse --dry-run.

## Test Strategy
### Test Levels
- **System tests** with the built tool: what is refused, what still works, which files change
- **Tests in the process** of the test, where a stub or a made-up command is needed

### Test Coverage Targets
- Every command of the tool, taken from the tool itself
- The new lines of `root.go`: 100%

## Test Cases
### Functional Test Cases
In `cmd/dcfh/dry_run_cli_test.go`. Home and cache directory of the user are temporary ones, and the files under all of them are compared by path, size, time of change and content.

- **TC-1** (AC1): refusal
  - **Given**: a table with valid arguments for each command that refuses, `init --external`, bare `config` and bare `subrepo` among them; the commands of the tool, from its own tree
  - **When**: each runs with the option in front and at the end, in a repository, outside one, and with a `--meta-dir` that does not exist
  - **Then**: exit 1, nothing on stdout, on stderr exactly the error of d- with the command's name, which the test spells out, and no file changed. A command that can run, takes no dry run and has no row in the table fails the test
- **TC-2** (AC2): `update`, `snapshot forget` and `snapshot remove`
  - **Given**: a repository with a new file and three snapshots, of which `snapshot forget` removes at least one even when midnight falls between them
  - **When**: each runs with the option in front and at the end, then without it
  - **Then**: with it exit 0 and no file changed; without it a file changes
- **TC-3** (AC2): `dupes --fs-dedupe`
  - **Given**: two files with the same content, and a stub for the step that dedupes
  - **When**: it runs with and without the option
  - **Then**: the stub gets a dry run in the first case only
- **TC-4** (AC3): a new command
  - **Given**: two commands made up in the test, one that leaves its options to the library and one that reads them itself, as `status` does
  - **When**: each runs with the option
  - **Then**: each is refused
- **TC-5** (AC4): what must go on working
  - **Given**: `help init`, `init --help`, `status --help`, `--version`, a bare `dcfh` and a bare `dcfh snapshot`
  - **When**: each runs without the option, and with it in front and at the end
  - **Then**: exit 0 and the same output each time. `__complete --dry-run upd` prints `update`
- **TC-6** (AC7): `status --dry-run=false` exits with 0 and writes `cache.idx`
- **TC-7** (AC5): `dcfh --help` names the four commands; `README.md` is read by eye

### Non-Functional Test Cases
- **Reliability** (NFR5): the parts of TC-1 outside a repository and with a missing `--meta-dir`
- **Security** (NFR4): TC-1 compares the whole error, which so holds no argument
- **Regression** (AC6): the whole suite, with no present test changed

## Test Environment
### Setup Requirements
- Temporary directories only

### Automation
- `go test ./...`, and the hook's `make -k fix-check lint vulncheck test-race`

## Validation Criteria
- [ ] TC-1 and TC-4 fail on the code without the check
- [ ] All test cases pass
- [ ] The whole suite passes with the race detector

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All seven cases run and pass.

## Lessons Learned
A test that writes runs the built tool in a temporary directory.
