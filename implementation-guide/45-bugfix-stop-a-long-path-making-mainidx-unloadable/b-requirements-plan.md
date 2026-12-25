# Stop a long path making main.idx unloadable - Requirements
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Stop a long path making main.idx unloadable.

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
`Correct` and `Simple` agree here: recording a file that the system can open is right, and needs no new message, no exception in `status` and no text in the help. The price is paid by older programs, which cannot load an index with such a file. They cannot today either, so nothing is lost.

The check of what is written (FR2) should never fire on a scan. It is there because this fault came from a writer and a reader that disagreed, and costs one comparison for each entry (`Efficient`, too small to measure).

## Baseline
Tried on `17ba155a` with the built tool:
- a file with a path of 3951 bytes, relative to the repository, works in every command
- with 3952 bytes `update` says "Updated index" and exits with 0. Then `status` and `update <path>` fail with "entry size 4104 unreasonably large (maximum 4096)", and `update` without a path starts from nothing and writes the same index again

By reading the code:
- a scan reply from a remote side that names such a path is refused as a whole, so one file stops every command on that repository
- a path that is too long for the system to open counts as a place that could not be read (Task 43) on a local repository. On an ssh repository it can stop the command, by the same refusal
- `dcfhfix` has a limit of its own, 4000 bytes for a path. No index that loads can reach it today. If only the size of an entry were raised, `dcfhfix` would drop intact entries with longer paths
- `ValidateEntry`, which checks single entries on request, calls an entry that is too large valid: it turns a panic into no error at all

## Functional Requirements
### Core Features
The **length** of a path is counted in bytes, relative to the root of the repository. Linux opens a path of at most 4095 bytes, so no file that a local scan can look at has a longer one.

- **FR1**: `update` records every file that the system can open, however long its path is. Every index in which no path is longer than 4095 bytes can be loaded, and every command that reads, copies or repairs an index accepts it.
- **FR2**: No command writes an entry that the loader refuses for its size. If it would have to, it fails, says which path is too long, and leaves the index that it was about to replace as it was.
- **FR3**: A file whose path is longer, or that the system cannot open because of the length of its path, counts as a place that could not be read, with the rules of Task 43: a warning, an old entry stays as it is and is not reported as deleted, the rest of the tree is handled as usual, exit code 0. This holds for local and for ssh repositories, through `dcfh remote` and in shell mode. An `update` with paths warns only about places that matter to them, as now.
- **FR3b**: A directory that a remote side lists is passed over, as now, and its length no longer refuses the reply. The files below it are judged one by one.
- **FR3c**: One case still fails the command: a file name from `dcfh remote` that is too long and holds U+FFFD. JSON puts three bytes for one that is not UTF-8, so the real name can be shorter and have an entry, which would then be taken for deleted. In shell mode names are exact, so there such a name only gives the warning, also with bytes that are not UTF-8.
- **FR4**: An entry larger than one with the longest path needs is still refused as damaged, by everything that checks entries.
- **FR5**: `dcfhfix` keeps an intact entry whatever the length of its path. Behind a damaged entry whose size field is intact, it finds the next one when either of them has a long path, as it does with short ones.

### User Stories
- **As a** user of a tree that others write to **I want** one oddly named file not to disable the index **so that** the changes to all other files are still found.

## Non-Functional Requirements
### Performance (NFR1)
- No extra system call or allocation for a file.

### Usability (NFR2)
- No new option and no new kind of message.

### Maintainability (NFR3)
- The longest path is stated in one place, and the largest size of an entry follows from it. There is no other limit on either. `RelativePath` keeps its bound of 65535: it guards an access to memory, and lies far above what any index can hold.

### Security (NFR4)
- A path in an error is quoted and escaped. A path that a remote side sends is not trusted. Of the reasons to refuse a scan reply, only the length goes. These stay, also for names that are too long: a name that is not a clean path below the root or holds a NUL byte, names of files that are repeated or out of order, one that is listed both as a file and as unread, and an unread one from `dcfh remote` that holds U+FFFD. FR3c treats a long name more strictly than a short one with U+FFFD, which is recorded under the changed name (backlog, `3n3TljbguIxB0dq4x2DH7Q`): the long one could not be recorded at all.

### Reliability (NFR5)
- An index without paths of 3952 bytes or more is the same, byte for byte, as before.
- An index that an older version wrote with such a path, and could not load, loads.

## Constraints
- The version of the index format and the wire format do not change
- Not in this task: that `update` without a path starts from nothing when `main.idx` does not load

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1): in a tree with paths of 3951, 3952 and the longest length that the system opens there, `update` exits with 0 without a warning, `status` then reports a clean tree, `update <path>` works, a change to a long file is reported as modified, and its removal as deleted. `dupes`, `dcfhfind` with its validation, and a comparison with a snapshot show the long files
- [ ] AC2 (FR1, FR4): an index with a path of exactly 4095 bytes loads, also one in an old format that is converted on loading. In the present format, one with an entry that is 8 bytes larger is refused, and the same two sizes are accepted and refused by each check of a single entry: `ValidateEntry`, `NewSafeEntry`, `validateEntryStructure` and `NewValidatedEntry`. An index in an old format with a path of 4096 bytes is refused by the loader, and `dcfhfix` does not write that path
- [ ] AC3 (FR2): appending an entry with a path of 4096 bytes, or of 70000, with `dcfhfix` fails with an error that quotes the path. The index stays the same, byte for byte, and no temporary file stays behind
- [ ] AC4 (FR3), local: with a file that the system cannot open because of the length of its path, `update` exits with 0, warns, and records the other files. When a repository with long paths is moved to where they cannot be opened any more, `update` keeps their entries, byte for byte, and `status` warns and does not report them as deleted
- [ ] AC5 (FR3, FR3b), for ssh: a reply with a path of 4096 bytes, as a file, as a place that could not be read, or as a directory with a file below it, gives one warning for each file or place and none for the directory, and the other files are recorded. An `update` of another path does not warn. A path of 4095 bytes is recorded
- [ ] AC5a (FR3c): a file name of 4096 bytes with U+FFFD in it fails the command through `dcfh remote`. In shell mode the same name, and one with a byte that is not UTF-8, only gives the warning
- [ ] AC5b (FR3): for `dcfh remote` and for shell mode, a real tree with a file that cannot be opened because of the length of its path gives a warning, and the other files are recorded. Through `dcfh remote`, an old entry of a file that can no longer be opened for that reason stays, and `status` does not report it as deleted
- [ ] AC6 (FR5): `dcfhfix` edits, appends and removes another entry in an index with an intact path of 4095 bytes, and keeps that entry. An index with a damaged entry in front of one with such a path, and one in which the damaged entry itself has it, keep all other entries. The size field of the damaged entry is intact
- [ ] AC7 (NFR5): the index of a tree with short paths is the same as one that the version before this task wrote, apart from the time in the header and the checksum. The index that this version wrote at 3952 bytes loads
- [ ] AC8 (NFR4): an escape sequence in a path that is too long is shown escaped. A reply is still refused for each of the reasons in NFR4 when the name is too long as well, for files and for unread places, whichever the reason applies to
- [ ] AC9: the whole test suite passes. Of the present tests, only those change whose expectation a requirement here contradicts, or that call something this task changes, each named in f-. Known are "too long" in `TestCheckScanReply`, `TestLongestNameLoads` and `TestEntry_PathLength_MatchesRelativePath`
- [ ] AC10 (NFR1 to NFR3): the diff has no new option or kind of message, and no new system call or allocation for a file. A search of the production code for 4000, 4095, 4096 and 65535 finds one limit on the length of a path or the size of an entry, and the guard in `RelativePath`. Other hits, such as the smallest file size of `dupes`, are no such limits

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC10 are met, see g-

## Lessons Learned
The count of bytes has to say whether the NUL byte is in it: Linux opens 4095 bytes, not 4096
