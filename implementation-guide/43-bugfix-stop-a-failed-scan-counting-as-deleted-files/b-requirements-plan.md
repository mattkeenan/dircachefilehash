# Stop a failed scan counting as deleted files - Requirements
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Stop a failed scan counting as deleted files.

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
`Correct` leads: `main.idx` must not lose a file that nobody could look at. It costs some `Simple`: the scan has to say what it could not read, for a local repository and on two kinds of remote side. Failing the whole command on any unread place would be simpler. We do that only where nobody can tell what was missed (FR7), as otherwise one directory of another user would stop every update, in shell mode as much as elsewhere.

## Baseline
Seen on `5fb7750a` with the built tools, as an ordinary user, in a repository of `in/a.txt`, `in/sub/s.txt` and `out/b.txt`, all in `main.idx`:
- with `in` made unreadable, `dcfh update` leaves only `out/b.txt` in `main.idx`. It exits with 0 and prints no warning. So it does when `in` can be listed but not entered (mode 444)
- `dcfh update in/a.txt` drops `in/a.txt` in the same way
- `dcfh status` reports both files below `in` as deleted, and exits with 0
- `find`, as shell mode runs it, skips `in` and exits with 1. The command that shell mode builds throws away both the message and the exit code

By reading the code:
- `dcfh remote` skips a directory that it cannot list. A file whose metadata it cannot read fails the whole scan, also when the file has only just been deleted
- a root that cannot be listed looks like an empty tree on a local repository and through `dcfh remote`, so an update empties `main.idx`

## Functional Requirements
### Core Features
**Gone** means that the look succeeded in showing that nothing is there: the path does not exist, or a part of it is no longer a directory. A symlink that leads nowhere, or round in a circle, counts as gone too, as now.

**Unread** is a place where looking failed in any other way: no permission, an input or output error, a mount that returns errors. The place is the path that the look was at, with one exception: if a path cannot be looked at because the directory it is in may not be entered, that directory is the place. For a symlink whose target cannot be looked at, the place is the symlink. Every path below an unread place is unread.

**What was seen wins.** A path that the scan did see is judged by what it saw, also below an unread directory. An unread directory was itself seen to be a directory, so an old entry for a file with that name is gone.

What the ignore file names is neither gone nor unread: it is not looked at on purpose. The same goes for what `--ignore` names, where name and path are enough to tell. Below an unread place that is not ignored itself, every entry stays, also one that the ignore rules name. It leaves with the first update that can read the place.

- **FR1**: An unread entry of the old `main.idx` is in the new one exactly as it was: same path, metadata and hash. This holds for an update with and without a path.
- **FR2**: A comparison with the file system reports nothing about an unread path: not added, not modified, not deleted. Nor does the scan write anything about it to `cache.idx`, so that `dupes` and `diff main..cache` take it as `main.idx` has it. This holds for `status`, `diff` and `snapshot status`, whichever index is on the other side, and also for a change there that an earlier `status` had seen, as nobody can say whether it still holds. The next one that can look reports it again. Against another index than `main.idx`, everything below an unread place counts as unread, also what was seen there: `main.idx` with the cache does not say which of its entries the scan saw.
  - Author finding 1 (round 0fdd6ea9c0ab-1798119192): security: no; minor; "what was seen wins" cannot hold against a snapshot, as the view that is compared does not say what was seen; resolved by the sentence above, the warning covers what is left out
- **FR3**: What is gone is dropped by `update` and reported as deleted by `status`, as now. So is a file that disappears after the scan has started and before it looks at the file.
- **FR4**: `update` and the commands of FR2 warn when something was unread, one warning for each unread place. They do so as `update` does now: `Warning:` lines on stderr, or the optional `warnings` list in the JSON output. The text has at most ten of these lines and one more that says how many places are left. The JSON has them all. An update with a path warns only about places that lie inside its paths or that its paths lie below. Without unread places the output does not change.
- **FR5**: The command fails if the root is missing, is no directory, cannot be entered, or cannot be listed when the scan has to list it. This holds for an update with a path too, which does not have to list the root. So the root is never an unread place. `main.idx` and `cache.idx` do not change. A partial cache file may stay behind, as now after a failed scan, but it holds no deletion that comes from the failure.
- **FR6**: FR1 to FR5 hold for ssh repositories, through `dcfh remote` and in shell mode. Two things stay as they are there: a symlink is recorded as itself, wherever it leads, and `--ignore` has no effect.
- **FR7**: If a remote side can tell that it missed something, but not what, the command fails as in FR5.
- **FR8**: An older `dcfh` on the remote side does not say whether it missed something. `update` then fails as in FR5, and says that the remote `dcfh` has to be upgraded. `status`, `diff` and `snapshot status` work as now, and warn that what the remote side could not read counts as deleted.
- **FR9**: A new `dcfh remote` leaves something out only for a caller that has said it understands the list of unread places. For an older caller an unread place fails the scan. That is so now for a file, and new for a directory that cannot be listed, which it skips now without a word.

### User Stories
- **As a** user with a failing disk **I want** the index to keep the hashes of what cannot be read **so that** I can check the files against them after I restore them.
- **As a** user with a directory of another user in my tree **I want** `update` to do the rest **so that** one directory does not stop me.

## Non-Functional Requirements
### Performance (NFR1)
- One walk and, for a remote side, one scan request, as now. The local scan and `dcfh remote` make no extra system call for a path that can be read, except for a symlink to a directory with `--symlinks internal` or `external`, whose check has to resolve paths.
- The memory used grows with the number of unread places, not with the size of the tree. Deciding about one entry does not search through all of them.

### Usability (NFR2)
- The exit code stays 0 when the only trouble is unread places, as for the present warnings of `update`.
- A user who does not want to hear about a place can name it in the ignore file. Its entries then leave `main.idx`, as now.
- With `--interactive-tree` the viewer opens in spite of a warning, and the warning is printed after it closes. This holds for `update`, `status` and `diff`. Otherwise a user with one foreign directory would never see the viewer.
- The help of the commands and `docs/ssh-shell-mode.md` say what happens to unread places, and when a command fails instead.

### Maintainability (NFR3)
- The local scan and `dcfh remote` judge the same error the same way.

### Security (NFR4)
- What a remote side names as unread is checked like the names of its files: a clean path below the root. Anything else fails the command. So does a reply that lists a path as a file and names the same path as unread. A place named twice counts once.
- Nothing in the tree, neither a name nor the target of a symlink, can be taken for the record of a file or of an unread place, or change which path a record names. Anybody who may create files somewhere in the tree could otherwise hide changes elsewhere, or replace an entry that has to stay.
- Every message that holds the name of a place shows it quoted and escaped, so that control characters do nothing, and two names that differ in characters that do not print never look the same.

### Reliability (NFR5)
- `main.idx` stays in path order, with one entry per path, and is replaced in one step.
- The result does not depend on which of the scan and the comparison runs ahead.

## Constraints
- The index format does not change
- An older `dcfh` on either end of the wire still works with a new one on the other, apart from `update` in FR8 and from a tree with an unread place in FR9
- Shell mode needs no more on the remote side than it does now: a POSIX shell, GNU `find` and coreutils
- Known limit: the empty mount point of a disk that is not mounted can be read, so what was below it is gone. Nothing here can tell that from a real deletion
- Not in this task, and in the backlog:
  - a file that can be seen but not opened, or that disappears between the look and the hashing, and so gets no hash (`Mq7VI6gjUT1peZ0JrsFNww`)
  - what else an ssh scan does differently (`3n3TljbguIxB0dq4x2DH7Q`)
- `dupes` does not scan, so nothing changes there

## Decomposition Check
No new signal (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes: local first, then ssh, within this task

## Acceptance Criteria
"Kept" means that the entry in the new `main.idx` is byte for byte the same as in the old one. "Unreadable" means that a directory can be neither listed nor entered. The cases:
- **A**: `in` is unreadable. The place is `in`
- **B**: `in` is listable but not enterable. The place is `in`
- **C**: `in/sub` is unreadable. The place is `in/sub`

- [x] AC1 (FR1, FR4, NFR2): an update exits with 0 and
  - in A, B and C keeps every entry below the place, records a change elsewhere (in C one to `in/a.txt`), and warns with the name of the place
  - with the path `in` or `in/a.txt` does the same in A, and with the path `out` gives no warning
  - drops the old entry `out/b.txt` when an unreadable directory has taken that name
  - keeps the entry of a symlink whose target lies in a directory that may not be entered, and names the symlink
- [x] AC2 (FR2, FR4, NFR2): in A, B and C `status` exits with 0, warns, and names no file below the place as added, modified or deleted, also when an earlier `status` had seen such a change there. Afterwards `dupes` still finds the files there, and `diff main..cache` shows nothing below the place. `diff main..filesystem` gives the same as `status` on stdout and stderr, byte for byte. With a snapshot on the left that has other files there, `diff` and `snapshot status --vs filesystem` name none of them. Once the place is readable again, `status` reports what `update` would record
- [x] AC3 (FR3): a removed file, a removed directory, a directory replaced by a file, a symlink whose target is removed, and a file that disappears between the listing and the look at it are dropped by `update` and reported by `status`, without a warning
- [x] AC4 (FR4): twelve unread places give ten names and "2 more" in the text, and twelve warnings in the JSON. The JSON has no new key when there is nothing to warn about
- [x] AC5 (FR5): with an external `.dcfh`, and a root that is unreadable, listable but not enterable, missing or a file, `update`, `update in/a.txt` and `status` fail. With a root that is enterable but not listable `update in/a.txt` works, as now. `main.idx` and `cache.idx` stay the same, and a partial cache file holds no deletion
- [x] AC6 (FR6), for `dcfh remote` and for shell mode each: A, B and C with `update` and with `status`, `update in/a.txt` in A, `update out` in A (no warning), a removed file, a file that disappears during the scan (dropped, no warning, no failure), a root that is unreadable, listable but not enterable, missing or a file, a root given through a symlink (works), an unread place that the ignore file names (no warning), an unreadable root with `.*` in the ignore file (fails), a root that is listable but not enterable and holds only ignored names (fails), and a warning in the JSON output
- [x] AC7 (FR7, FR8, FR9): a `find` that fails without saying where fails the command. A reply that does not say whether anything was missed fails `update` and gives `status` a warning. A request from an older caller is answered with an error in A and in B
- [x] AC8 (NFR1): by reading: the system calls per path that can be read are as before for the local scan and `dcfh remote`, apart from the exception in NFR1, and deciding about an entry does not search through all unread places
- [x] AC9 (NFR2): a place that the ignore file names, or locally `--ignore --name`, gives no warning, and its entries leave `main.idx`. In A, an entry below `in` that the ignore file names stays with its neighbours, and the warning is given. It leaves with the first update after `in` can be read again
- [x] AC10 (NFR4): in a remote reply, an unread place named `../x`, `/x`, an empty name, one with a NUL byte, and one that is also listed as a file each fail the command with `main.idx` unchanged. A file listed below an unread place is judged as seen. In shell mode, a file whose name holds tabs, and a symlink whose target holds tabs and newlines, with what looks like the record of an unread place, or of a file below one, change nothing about either. A file name with a newline fails the command, as now. A place with an escape sequence in its name is shown with the sequence escaped
- [x] AC11 (NFR3, FR3): the decision is tested with error values, so also as root. Gone: ENOENT, ENOTDIR, ELOOP. Unread: EACCES, EPERM, EIO, ESTALE, ENOTCONN and an unknown error
- [x] AC12 (NFR5): the tests pass under the race detector, and one makes the comparison wait for the scan and the other way round
- [x] AC13 (NFR2): the help and `docs/ssh-shell-mode.md` are up to date, and with `update`, `status` and `diff` the viewer opens in spite of a warning, which is printed after it closes
- [x] AC14: the whole test suite passes. Of the present tests, only those change whose expectation a requirement here contradicts, or that call code with another signature, each named in f-

The tests that take away permissions cannot run as root. They are skipped there, and f- and g- say whether they ran.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
FR1 to FR9 are met; g- names the test for each case.

## Lessons Learned
The three answers "there", "gone" and "could not look" had to be defined first. Most findings of the first review round came from cases where that was not yet clear.
