# Update docs for changes since last release - Implementation Plan
**Task**: 52 (chore)

## Task Reference
- **Tracker ID**: internal-52
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/52-update-docs-for-changes-since-last-release
- **Template Version**: 2.2

## Goal
Implement Update docs for changes since last release following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends nothing of note: four lines of docs change and one backlog entry is added. Buys `Correct`: two docs stop offering a command that always fails, and `CLAUDE.md` says which commands refuse `--dry-run`
- **Expected size**: 0
- **Existing code (from a-)**: none touched

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `CLAUDE.md` - the rule for `--dry-run`; `subrepo add` goes
- `README.md` - `subrepo add` goes
- `docs/README.md` - what was checked when

### Supporting Changes
- `BACKLOG.md` - an entry for `subrepo add`, through `backlog-manager`

## Change List
For Tasks 41 to 46, the change list in `d-implementation-plan.md` of Task 47 stands: a row for each, checked against the docs there. The docs commits of Tasks 42 to 45 and of Task 47 itself are part of what that task checked.

| Task | What a doc could mention | Docs |
|---|---|---|
| 48 | `entry edit` refuses `dev`, `ino`, `hash` and `hash_type`; a command without a match writes nothing, no backup either; which time formats are read | `cmd/dcfhfix/DESIGN.md`: stated ("Entry Commands", "Path Handling"), to confirm by a run |
| 48 | `RunFix` checks every edit of a request first; `ValidateEntryEdit` is new, two exported functions are gone | none: `docs/ARCHITECTURE.md` and `cmd/dcfhfix/DESIGN.md` name `RunFix`, and what they say of it is still true; no current doc names the other three |
| 49 | `--warnings-as-errors`, also with `--dry-run` | `cmd/dcfhfix/DESIGN.md` and `CLAUDE.md`: stated, to confirm by a run |
| 49 | a refused `entry append` or `header edit` leaves no backup, but for an unusable header; an index shorter than its header gives an error | none: the bullet in `cmd/dcfhfix/DESIGN.md` that said otherwise is gone, and nobody acts wrongly without the rest |
| 50 | `dcfh --dry-run update` lists the changes and writes nothing | `README.md`: stated in "Global options", to confirm by a run. The details are in `dcfh update --help` |
| 50 | only `dcfh init` creates `.dcfh/ignore` | none: no current doc says who creates it, and a missing file means no patterns |
| 50 | an `UpdateResult` stays valid after `Close` | none: `docs/ARCHITECTURE.md` says so of `Diff` only, which is still true |
| 50 | the write stage of a dry run only counts | none, by FR3: `docs/ARCHITECTURE.md` describes a real update |
| 51 | every command but four refuses `--dry-run`, a new one too | `README.md`: stated. `CLAUDE.md`: **lacks it**, lists the option as global |
| - | `subrepo add` always fails; `subrepo find` lists git repositories only | `README.md`, `CLAUDE.md`: **wrong** |

## Implementation Steps
### Step 1: `CLAUDE.md`
- [ ] In "CLI Usage", the `subrepo` line becomes: ``- `dcfh subrepo find` - List the directories in the tree that contain a `.git` directory``. Submodules and linked worktrees have a `.git` file and are not listed
- [ ] The line "Global options" gets, at its end: ``. `--dry-run` is refused by every command that is not in `dryRunCommands` (`cmd/dcfh/root.go`)``. No line is added

### Step 2: `README.md`
- [ ] The `subrepo` row becomes: ``| `subrepo find` | List the directories in the tree that contain a `.git` directory. |``

### Step 3: `BACKLOG.md`
- [ ] New entry, discovery, Low: "Decide whether to build `dcfh subrepo add` or remove it". The tool offers the command and its help says "not yet implemented"

### Step 4: Validation
- [ ] The checks of e-. A fault they find in a current doc is corrected in this task; one in a Go file goes to the backlog

### Step 5: `docs/README.md`
Last, because it reports what Step 4 did.
- [ ] The paragraph on the last check becomes: "The current documents, the root `README.md` and `CLAUDE.md` included, were last checked in full against the code of `main` at `4d677099`, on 2026-12-25. What changed after that, and the names and commands in them, were checked at `0f7970fa`, on 2026-12-26, except for the examples of `dcfhfind` and what needs an ssh server, a terminal or reflinks." The two links stay. The date and the exceptions are those of the runs in f-

## Code Changes
None. The new text of each line is in the steps.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

Checked while planning, on the tools built from this branch:
- Names, files, options and links in the current docs: all misses are in the record of finished work in `docs/ARCHITECTURE-IMPROVEMENTS.md`, or are names of git, ssh and libc, or are given as gone
- Commands, in a throwaway repository: all but `subrepo add` do what the docs say, and those outside the four refuse `--dry-run`. Not run yet: `dcfhfix … entry append` and `remove` on a damaged index, `snapshot remove`, `snapshot forget` with a valid policy

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

## Decomposition Check
As in a-: no signal, no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Done as planned. The runs found no further fault.

## Lessons Learned
The date of a check goes in last, or it claims what is still open.
