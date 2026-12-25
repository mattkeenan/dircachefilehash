# Add --warnings-as-errors to dcfhfix - Requirements
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Add --warnings-as-errors to dcfhfix.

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
`Simple` over `Correct` in the default: a repair tool that goes on past damage, warns, and keeps the old index is normal for Unix. The owner decided so. The option is for those who need the stricter way.

`Simple` over a literal reading of the name: the notice of `--force --edit-in-place` is not turned into an error. It is about what the user has just asked for twice, not about the index, and the two options together would otherwise never work.

`Correct` over a narrow reading of the name: with `--dry-run`, the option also reports a path without a match. A dry run that has read the index knows it, and would otherwise promise an edit that the real command refuses. Without the option a dry run still does not read the index, as agreed.

## Functional Requirements
### Core Features
- **FR1**: `dcfhfix` has the option `--warnings-as-errors`, off by default, without a short form.
- **FR2**: With it, `entry edit`, `entry append` and `entry remove` fail if they cannot read the whole index, whether a path matches or not. The whole index is read if every entry that the header counts was read, and the last one ends where the file ends. This also catches an entry whose damaged size covers its neighbours, a file that is cut off between two entries, and a header with a wrong count. The refused command writes nothing: no index, no `.pre-fix` file, no backup. Earlier commands of the same request to `RunFix` stay done.
- **FR3**: The error says how many entries were read, how many the header counts, whether data is left after the last one that was read, and that the index was not rewritten. It goes to stderr, with `-q` too; the exit status is 1. The warnings come before it, unless `-q` is given. Above the limit of 100 unreadable entries, the error is "too many unfixable entries", as now.
- **FR4**: With `--dry-run` as well, the three commands read the index and fail wherever the real command would refuse because of its input, the index or, unless `--backup=false` is given, a backup folder that is missing or outside the write root. A failure while writing, such as a full disk, is not foreseen. Otherwise they print what `--dry-run` prints now. Nothing is written.
- **FR5**: Without the option, the three commands write the same index as before and end with the same exit status, on a damaged index too. What changes for everybody:
  - a warning with the numbers of FR3 if the header and the entries that were read do not agree, since the option turns warnings into errors and there is none for this case now
  - the entry commands make their backup only after everything that can be checked in the input and the index, so a refused one leaves none. That includes the length of every path to be written, and a checksum type in the header that is not known; both are refused after the backup now. `header edit` makes its backup after the check of field and value, and its unfinished `json` form makes none, so the code that names backups of that form goes (`A5SVt3aTwvA3UJTMVdgtkQ`)
  - `entry append --dry-run` refuses JSON that cannot be used, as `entry edit` and `header edit` refuse a bad value
  - NFR2 and FR9
- **FR6**: The other commands accept the option, and it does nothing there. Recovery (`recovery-rebuild`, library only) ignores it, as leaving out what is damaged is its purpose.
- **FR7**: `dcfhfix --help`, `cmd/dcfhfix/DESIGN.md` and the list of options in `CLAUDE.md` name the option. `DESIGN.md` says that a dry run reads the index only with it. Its warning about dropped entries names the option as the way to prevent the loss, and its sentence about the backup of a refused `append` goes.
- **FR8**: `TecwlB9cSMWOtfHO6xmmjw` is retired under Task 28; `tw79jSmDuZd7503NCT1riw` and `A5SVt3aTwvA3UJTMVdgtkQ` under this task.
- **FR9**: An index that is shorter than its own header gives an error, not a crash, in the three commands and in `header edit`, and a damaged count in the header does not make `entry append` reserve memory for it.

### User Stories
- **As a** user with a damaged index **I want** to be stopped before entries are dropped **so that** I can choose between repair and a new scan.

## Non-Functional Requirements
### Performance (NFR1)
- None.

### Usability (NFR2)
- "Removing entry: …" is printed only if the index is about to be written, not in a dry run or a refused run. The warnings about single entries stay as they are: the error after them says that nothing was written.

### Maintainability (NFR3)
- One check for all three commands, in the library, so that a caller of `RunFix` can use it too. `EntriesDiscarded` counts the unreadable entries of a refused run, as at the limit of 100. No caller needs to tell this refusal from other errors, so there is no error value for it.

### Security (NFR4)
- The path of the index is confined before it is read, and the backup folder before anything is created in it, for `append` and `header edit` too.

### Reliability (NFR5)
- The present tests pass unchanged.

## Constraints
- `header edit` still makes a backup before it finds that the file is too small or has a wrong signature. The backup is then a copy of the index as it is, and nothing else is written.
- A damaged field inside an entry, such as a wrong hash or time, is not noticed: each entry has no checksum of its own.

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR2, FR3): each of the three commands with the option exits 1 on an index with a damaged path, with a damaged size in the middle, with a size that covers the next entry, cut off between two entries, and with a count that is too low. The error gives both numbers, with `-q` too, and for the count that is too low it says that data is left; the warnings appear only without `-q`. The `.dcfh` folder is the same afterwards, byte for byte. So does `RunFix`. With more than 100 unreadable entries the error stays "too many unfixable entries"
- [ ] AC2 (FR2): the same holds if no path matches
- [ ] AC3 (FR4, NFR2): with `--dry-run` as well, the three commands fail on a damaged index, `edit` and `remove` for a path without a match, `append` for unusable JSON and for a path that is too long, and all three for an unknown checksum type and for an index of version 3 with a path that is too long for version 4; on a sound index they succeed. On an index without a `.dcfh` folder above it they fail, and succeed with `--backup=false`. "Removing entry" does not appear. The folder stays as it was in every case
- [ ] AC4 (FR5): without the option, the three commands with a matching path succeed on each of the five damaged indexes of AC1 as before, with one backup, and warn. The folder stays as it was after an `append` with unusable JSON or a path that is too long, after all three on an index with an unknown checksum type, after `header edit json`, and after a `header edit` through `RunFix` with a bad field; `append --dry-run` refuses unusable JSON
- [ ] AC5 (FR2): with the option, the three commands on a sound index do the same as without it, with `--force --edit-in-place` too
- [ ] AC6 (FR6): `header show`, `header edit` and `fixes list` work with the option on a damaged index, and so does recovery
- [ ] AC7 (FR7): the help, `DESIGN.md` and `CLAUDE.md` name the option
- [ ] AC8 (NFR5, FR9): the whole test suite passes with no present test changed. An index of version 4 with 96 bytes gives an error in the three commands and in `header edit`. `append` works on a small index whose header has the largest count, with a warning, and is refused with the option; neither run allocates more than a few MiB
- [ ] AC9 (NFR4): with a write root and a `fixes` folder that leads outside it, `entry append` and `header edit` fail and change neither folder

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC9 hold; g- has the test for each.

## Lessons Learned
What changes for everybody had to be listed one by one; the reviewers found most of the gaps there.
