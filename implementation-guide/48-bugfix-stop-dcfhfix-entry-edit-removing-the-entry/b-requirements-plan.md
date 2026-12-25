# Stop dcfhfix entry edit removing the entry - Requirements
**Task**: 48 (bugfix)

## Task Reference
- **Tracker ID**: internal-48
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/48-stop-dcfhfix-entry-edit-removing-the-entry
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Stop dcfhfix entry edit removing the entry.

## Standing Requirements
<!-- These come first, in every task, and outrank this task's own requirements.
     Don't reword, reorder or delete them; your own go below, from FR1. A task
     may state different weighting factors, with a reason, in its own
     requirements; it does not edit this block.
     They belong to the project. To change them everywhere, edit
     .cwf/docs/conventions/standing-requirements.md, which also says how to
     apply them (existing code, goal ownership, security). Changing them here
     is reported at review as a difference from that file.
     They are the standard the work is judged against, not steps to carry out. -->
Four objectives, in order. Each is roughly 3–30× less important than the one
before; the factors cannot be measured, so treat them as fudge factors and salt
to taste. A decision says which objectives it trades against which, and roughly
by how much.
**Useful** — Is it worth having at all? Ask it of what exists, not only of what is added.
**Correct** — Does it work and give the right result? Security is part of this.
**Simple** — Is it simple to understand, and simple to use?
**Efficient** — Least code, least maintenance, least run time.

## Trade-offs
`Simple` over a wider feature: the four fields are refused, not made to work. `remove` and `append` together already set them. An edited hash hides a changed file, and a hash and its type have to change together, which one field at a time cannot do.

`Correct` over compatibility: a command that names one of the four fields now fails before it starts. Until now it failed after it had removed the entry.

## Baseline
From the backlog entry `d11ORcBnUKr-i0RX5Ou5-A`, tried in Task 47, and from the code:
- `entryFieldValidators` in `cmd/dcfhfix/main.go` accepts `dev`, `ino`, `hash` and `hash_type`; `ApplyFieldFix` in `pkg/fix_validated_entry.go` does not. `processSingleEntry` in `pkg/fix_entry_workflow.go` then drops the entry as damaged
- a caller of the library gets no check at all: an unknown field, or a value that cannot be read, drops the entry in the same way
- `RunFix` in `pkg/fix_run.go` takes the backup before it reads the index, and writes the index even if no path matches
- the help names `size`, `flags` and `hashtype`, which no code knows under these names, and says that times are in nanoseconds; they are in seconds

## Functional Requirements
### Core Features
- **FR1**: `entry edit` accepts the fields `ctime`, `mtime`, `mode`, `uid`, `gid`, `file_size` and `flag_is_deleted`. Every other field is refused, and so is a value that the parser of the field refuses. This holds for the command, with `--dry-run` too, and for `RunFix`.
- **FR2**: A refused edit reads and writes no index, leaves no `.pre-fix` file and adds no backup. If one `entry edit` in a request to `RunFix` is refused, none of its commands runs; the other commands are checked when they run, as now. The error names the field. For `dev`, `ino`, `hash` and `hash_type` it also says that `remove` and `append` can replace the entry. `json` is one of the refused fields; its error still says "not yet implemented".
- **FR3**: The walk over the entries never drops an entry because an edit of it failed. It stops with an error, and nothing is written.
- **FR4**: If no path matches, `entry edit` and `entry remove` write nothing: no index, no `.pre-fix` file, no backup. This holds for a damaged index too. The command fails with "no matching entries found", as now, and says that the index was not changed; `RunFix` reports 0 repairs and no error, as now. With more unreadable entries than the limit of 100, both end with "too many unfixable entries", as now, and write nothing either.
- **FR5**: If a path matches, the backup is made before the index is replaced, unless `--dry-run` or `--backup=false` is given. The command stops if the backup fails. If the write fails after that, the index stays as it was, byte for byte; the backup and the `.pre-fix` file can remain.
- **FR6**: What `dcfhfix --help`, `dcfhfix help entry` and `cmd/dcfhfix/DESIGN.md` say about `entry edit`, examples and notes included, names the fields of FR1 and no others; `json` stays only where it is about the header. They give a time as Unix seconds or as UTC in the form `2006-01-02T15:04:05Z`. The warnings about faults that this task mends are taken out. `DESIGN.md` says that `append` stores 0 for an `ino` that is left out, and that `entry show` does not print it (`_QjvUQgA78X4_NqRe-I6Wg`).

### User Stories
- **As a** user who repairs an index **I want** a command that cannot be done to change nothing **so that** I do not lose entries to a mistyped field or path.

## Non-Functional Requirements
### Performance (NFR1)
- No extra read of the index.

### Usability (NFR2)
- No new option. Messages for edits that work stay as they are.

### Maintainability (NFR3)
- What can be edited is defined once, for the command and the library, as `ValidateHeaderEdit` in `pkg/fix_header.go` does for the header. The second list in `cmd/dcfhfix/main.go` goes.
- `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval` go: they write an index past `RunFix`, and nothing calls them.

### Security (NFR4)
- `confineWriteDest` is checked before the index is read, as now, and `confineBackupDir` before the backup and the write. A field name or a value is escaped in the error.

### Reliability (NFR5)
- `entry append`, `header edit` and the `fixes` commands behave as before, their backups included.

## Constraints
- Entries that cannot be read are still dropped when a path does match: `tw79jSmDuZd7503NCT1riw`, not in this task
- The recovery and the conversion of old indices use the same walk with no path and no field. They must keep working

- A dry run still does not read the index, so it does not notice that no path matches: `5qZX3O8MfIiFTYjstO8gYw`
- A time or a size out of range is still accepted, by `append` too: `fz3C0v_tLZSO2hBxr0FRoA`
- `ProcessEntriesWithWorkflow` keeps writing without a match: the tests of the conversion rely on it

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1, FR2): with the built tool, `entry edit` of each of `dev`, `ino`, `hash`, `hash_type`, `path`, `size`, `json` and an unknown field exits 1 with an error that names the field. For the first four it names `remove` and `append`. The whole `.dcfh` folder is the same afterwards, byte for byte. With `--dry-run` it fails in the same way. The same calls through `RunFix` give an error and change nothing, also as the second command after a valid edit. A control character in the field name is shown escaped
- [ ] AC2 (FR1): each of the seven fields can be edited, and only that field changes
- [ ] AC3 (FR1): for each field a value that its parser refuses, through the command and through `RunFix`, gives an error and changes nothing. A control character in the value is shown escaped
- [ ] AC3a (FR3): the walk, called with a field that it does not know, returns an error
- [ ] AC4 (FR4): `entry edit` and `entry remove` with no matching path exit 1, say that the index was not changed, and leave the `.dcfh` folder as it was: on a sound index, on one with an entry that cannot be read, and on one with more of them than the limit. `fixes pop` afterwards takes back the last real edit
- [ ] AC5 (FR5): with a matching path there is one new backup, equal to the index before the edit. If the backup or the write fails, the index stays as it was
- [ ] AC6 (FR6): both help screens and `DESIGN.md` name the seven fields and neither `json` nor a refused field as one to edit, and give times in seconds. `DESIGN.md` no longer says that an edit removes the entry, that a command without a match adds a backup, or that it drops entries of a damaged index (two places). It still warns of that loss when a path matches, and it holds the sentence about `ino`
- [ ] AC7 (NFR5): the whole test suite passes with no present test changed
- [ ] AC8 (NFR4): `RunFix` with a write root refuses a backup folder that leads outside it, with nothing written. `TestRepoFix_ThroughInterface` already covers an index outside it

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC8 hold; g- has the test for each.

## Lessons Learned
Keeping `append` out of scope left it with the fault that `edit` and `remove` lost; it is in the backlog.
