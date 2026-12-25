# Bring the docs up to date with the code - Testing Plan
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Bring the docs up to date with the code.

## Test Strategy
### Test Levels
- **Script checks**: names, options, links, line references, lengths. They find what is wrong, not what is right
- **System tests**: every example of the docs, run with the built tools in a throwaway repository
- **Reading**: each doc as a whole against the code, recorded by section in f-

### Test Coverage Targets
- Every acceptance criterion of b- has a test case below
- Every example in a current doc is run, or listed with the reason why not
- Regression: `make test` once, though no Go file changes

## Test Cases
### Functional Test Cases
- **TC-1** (AC1): the change list
  - **Given**: the commits on `main` after `35718304`
  - **When**: a script compares them with the rows in d-
  - **Then**: each commit has one row, and each row names docs or "none"

- **TC-2** (AC2): names
  - **Given**: the eight current docs
  - **When**: `checknames.py` looks up functions, types, files and options; then the options, fields, directives and starting points are compared one by one with the tool they are given for
  - **Then**: each exists and has the effect described, or stands on the list of exceptions with a reason

- **TC-3** (AC3): plain examples
  - **Given**: a throwaway repository with files that the examples match, and built tools
  - **When**: a script runs each example as written in `README.md`, `CLAUDE.md` and both `DESIGN.md`
  - **Then**: exit status 0 and the result that the doc describes. Not run: the interactive tree, `ssh://` addresses, reflinks; their source is named instead

- **TC-4** (AC3): examples that pass names on
  - **Given**: files whose names hold a space, a quote and a newline, and a top-level file named `--backup=false`
  - **When**: each piped example runs, then `fixes pop`
  - **Then**: only the matching entries change, and the pop puts every entry back

- **TC-5** (AC3, AC4): the warnings about `dcfhfix`
  - **Given**: an index with several entries
  - **When**: `header edit flags 3`; an edit of `hash`; two edits in one second and one with `--backup=false`, each followed by `fixes pop`
  - **Then**: the result is the one that the doc warns of

- **TC-6** (AC4): the reading record
  - **Given**: f-
  - **When**: its section lines are compared with the top-level headings of the eight docs by script
  - **Then**: no heading is missing, and each row of the change list that names a doc points at a passage

- **TC-7** (AC5): reference tables of both `DESIGN.md`
  - **Given**: the flag and directive lists in the sources
  - **When**: compared in both directions
  - **Then**: the same sets; nothing described as planned is in the code, and each planned feature has a backlog entry

- **TC-8** (AC6, AC8): text rules
  - **Given**: the eight docs
  - **When**: searched for `file:123`, a bare `:123` and line counts; links resolved; lines of `CLAUDE.md` counted
  - **Then**: none found in current text, all resolve, at most 651

- **TC-9** (AC7): scope
  - **Given**: the diff against `main`
  - **When**: its files are listed and the diff of `docs/ARCHITECTURE-IMPROVEMENTS.md` is read whole
  - **Then**: no historical doc, no Go file, no change to the record of finished work other than item 8's reference

- **TC-10** (AC10, AC11): `CLAUDE.md` and `docs/README.md`
  - **Given**: `.claude/agents/`, `.githooks/`, `.golangci.yml`
  - **When**: compared with the security section, and the tags with their definitions
  - **Then**: reviewers, hooks and rules agree; each row has a tag; `4d677099` is on `main`

### Non-Functional Test Cases
- **Security** (AC9): each statement about a security control has its line with a source. The ssh alias block, tried with `ssh -G`, gives the alias its own `ControlPath`, and `-o ControlPath=none` switches sharing off. The added lines hold no private name, home path or host (privacy check and reading)
- **Reliability**: `make test` passes
- **Performance, usability**: nothing to test; British spelling is checked in the reading

## Test Environment
### Setup Requirements
- Tools built from this branch with `make build`
- Throwaway repositories under the scratch directory; never the repository's own `.dcfh`

### Automation
- Scripts in scratch. Whether a check like `checknames.py` is kept is the owner's decision (`Seecr5YsOzctS3-CUFIX4A`)

## Validation Criteria
- [ ] TC-1 to TC-10 pass
- [ ] Each example that was not run is listed with its reason
- [ ] Security lines complete
- [ ] `make test` passes

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-10 run and pass.

## Lessons Learned
Scripted checks could be repeated after each review round at no cost.
