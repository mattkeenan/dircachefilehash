# Stop update dropping files from main.idx - Requirements
**Task**: 42 (bugfix)

## Task Reference
- **Tracker ID**: internal-42
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/42-stop-update-dropping-files-from-mainidx
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Stop update dropping files from main.idx.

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
`Correct` leads: `main.idx` must not lose a file that nobody looked at. It costs a little `Efficient`: an update with a path writes the whole index again, not only the part inside the path. That is a copy, without hashing. `Simple` gives up nothing, as one rule replaces three special cases.

Revised after the first closing of this phase, as the owner decided: an update with a path walks the tree once, limited to the paths, and no longer looks for changes elsewhere. The first version allowed two walks of the whole tree. Over ssh the listing is still of the whole tree, but there is one instead of two (NFR1).

The owner then asked for a manual review of the revision, as the round limit was reached. Six lenses ran; their findings are applied here, and no sealed round covers them.

## Baseline
Seen on `f8e90aa6` with the built tools, in a repository of `c.txt`, `in/a.txt` and `in2/b.txt`, all in `main.idx`:
- `dcfh update in` leaves only `in/a.txt` in `main.idx`. So do `in/` and the absolute path. `dcfh update .` keeps all three
- `dcfh update nothere` leaves `main.idx` empty, and reports success. So does `dcfh update a.txt` from inside `in/`, because a path argument is read from the repository's root
- `dcfh update` with a path outside the repository stores the file as `../out/o.txt`, and drops the rest
- remove `in/a.txt`, `dcfh status`, create it again, `dcfh update`: `in/a.txt` is not in `main.idx`. The same happens when its directory is moved away and back

By reading the code:
- `update` compares the disk with main and cache merged. So it counts a change that `status` has already put in the cache as no change, and leaves it out of the change list that the interactive tree shows
- with two paths, such as `in` and `in.txt`, the scan sends `in/a.txt` before `in.txt`. The index order is the reverse, and the comparison relies on it. `in in` scans everything twice
- over ssh the two kinds of remote side read a path in their own ways: `dcfh remote` puts an absolute path below its root, and shell mode hands the text to `find` as it is. There an absolute path gives entries with absolute names, and `-delete` would be an instruction to `find` to delete the remote tree
- a path below a symlinked directory is scanned also when `--symlinks` does not follow the link, even out of the repository, and `.dcfh/config` can be indexed by its name. A scan of the whole local repository skips both. An empty path means the whole repository on the local side
- after an update with a path, a second pass scans the whole repository to renew `cache.idx`, and hashes every changed file that the cache does not hold. By then `main.idx` has been replaced. So `update in` walks more than `update`, and `update .` walks everything twice

## Functional Requirements
### Core Features
A path argument names a place in the repository, judged by its text and not by where a symlink leads. "Inside" means that the entry's path is one of those places, or lies below one. Without a path, every entry is inside. "On disk" means that a scan of the whole repository with the same options finds the file. "Modified" means what it means to `update` now: size, owner, mode or times differ from the old `main.idx`, also when the content is the same.

- **FR1**: An entry outside the paths is in the new `main.idx` exactly as it was in the old one: same path, metadata and hash. What the cache or the disk says about it makes no difference: a pending change, a pending deletion and a pending new file all stay out of `main.idx`.
- **FR2**: After the update, `status` reports those pending changes as it did before.
- **FR3**: Inside the paths, an update gives what an update without a path would give there: a file on disk is in `main.idx`, and any other is left out. So updating a removed file or directory by its name removes its entries. So a file that is ignored, or lies below a symlink which is not followed, counts as not on disk, and so do the files of `.dcfh` in a local repository. An ssh scan follows no symlink, and what else it finds that a local one skips stays as it is. Outside the paths, entries of ignored files are kept.
- **FR4**: A file on disk is never treated as deleted because the cache says so, by `update` or by `status`.
- **FR5**: The change list of an update names what changed between the old and the new `main.idx`: added, modified and deleted files. It names nothing outside the paths.
- **FR6**: The meaning of a path argument is decided once, and is the same for a local and an ssh repository. It covers every way to write a path: with a trailing slash or `./`, with `..` that stays inside, absolute, repeated, one inside another, and several in any order. `in` does not include `in2` or `in.txt`. For an ssh repository, absolute means on the remote machine. A path that names the root, such as `.`, is the same as no path.
- **FR7**: A path that names no place in the repository is refused, before anything is scanned or changed: an empty one, and one outside by its text. That includes an absolute path that reaches the repository through a symlink above it. The message names the repository's root, so that the user can see why.
- **FR8**: The help text of `update` says what happens to files outside the paths, and that changes there reach the cache with the next `status`. What it says already about ignored files and about the cache agrees with FR3 and FR9.
- **FR9**: After an update with a path, the cache holds its old entries outside the paths, unchanged, and none inside. Nothing is scanned or hashed for it. So `dupes` and the other readers of the cache know changes outside the paths as the last `status` saw them.
  - "The cache" is what its readers see: `cache.idx` with the timestamped `cache-*.idx` files of an interrupted `status` laid over it.
  - A cache that cannot be loaded counts as empty, and the update warns that it was dropped. That also loses the hashes of a sound file that could not be read, which the next `status` makes again.
  - If `main.idx` could not be replaced and the new index is kept beside it, the cache stays as it was, as now.

### User Stories
- **As a** user with a large tree **I want** to update only the part I have worked on **so that** the rest of the index stays as I last accepted it.
- **As a** user who restores a deleted file **I want** the next update to record it **so that** the index matches the disk.

## Non-Functional Requirements
### Performance (NFR1)
- A file is hashed only if neither `main.idx` nor the cache holds a hash for its present metadata. In particular, `update` right after `status` hashes nothing.
- An update scans once. On a local repository, one with a path reads only the directories inside the paths and those that lead to them. Of anything else in those leading directories it uses the name only, without a `stat`. An ssh repository lists the whole remote tree, once: `dcfh remote` fails on a path that does not exist, which an update of a removed directory needs, and one request for both kinds of remote side is simpler than two.
- An update with a path hashes nothing outside the paths.
- No second copy of `main.idx` in memory: it is still streamed.

### Usability (NFR2)
- No new option. The only new messages are the errors for FR7 and for a bad scan result (NFR4), and the warning for a dropped cache (FR9). Otherwise the output changes only in its totals and in the change list.

### Maintainability (NFR3)
- None beyond the standing requirements. How FR6 is met is for the design.

### Security (NFR4)
- No path argument can be read as an option, an expression or a command on a remote machine, whatever characters it holds.
- A remote side that answers wrongly, by fault or on purpose, cannot change an entry outside the paths.
- Every name in a remote scan result is a clean path relative to the repository: not empty, not absolute, and without `.` or `..` parts. It holds no NUL byte, and is short enough for an index entry that can be loaded again. The names are in path order without repeats, after the sorting that shell mode does on the local side. Any other result fails the command, with or without a path. If it is the scan that `main.idx` is built from, `main.idx` stays as it was.

### Reliability (NFR5)
- `main.idx` is in path order with one entry per path, for every combination of paths.
- `main.idx` is replaced in one step, and only by a complete index. An update with a path below the root that is interrupted before that, or whose `main.idx` is damaged, leaves it as it was.
- One that is interrupted or fails later, while it renews the cache, reports the error. `main.idx` is then the complete new one, and the next `status` or `update` gives the same result as without the interrupt.
- `status` itself still fails on a damaged cache (`XK8Bw8u6nd47nP2fkkePxA`). An update clears it.
- On a local repository, a fault outside the paths, such as a dead mount, does not affect an update with a path. Only a fault in reading a directory that leads to a path does; a faulty neighbour in it, such as a dead mount below the root, does not.
- A repository that has no `main.idx` yet starts from an empty one, as now.

## Constraints
- The index format does not change
- The rule holds for ssh repositories too, where the remote side does the scan
- The remote program can be an older version, so nothing here may depend on a change to it
- The second pass over the whole repository goes, which settles `QEtUXE192Ozx9Cvy_Vvt0w`
- Not in this task, and in the backlog:
  - a path or directory that cannot be read, and a failed `find` in shell mode: the files still count as deleted (`B2zncaxt_na-alnrACpvZQ`)
  - files that are left without a hash (`Mq7VI6gjUT1peZ0JrsFNww`)
  - a path that names nothing on disk or in `main.idx`, or is meant from the current directory. After this task it changes nothing in `main.idx`, but still reports success (`JrU1x-sqeDknF76jgjK4GA`)
  - what an ssh scan finds and a local one skips: `--ignore` matches and a `.dcfh` in the remote tree (`3n3TljbguIxB0dq4x2DH7Q`)

## Decomposition Check
No new signal (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes, without gain

## Acceptance Criteria
- [x] AC1 (FR1, FR2): in a repository where, outside the path, one file is changed, one deleted, one new and one newly ignored, an update of the path leaves the entries of the old `main.idx` outside it byte for byte the same. `status` names the same changes before and after. This holds whether or not `status` ran before the update. The reported totals match the new file
- [x] AC2 (FR3, FR4): a file that was removed, seen by `status` and created again is in `main.idx` after one update, both with other content and moved back unchanged, for an update with and without a path. Its hash is that of its content
- [x] AC3 (FR4): with a cache that marks a file as deleted, a `main.idx` without it, and the file on disk with the metadata that the cache holds, `status` reports it as new and `update` records it
- [x] AC4 (FR3): an update of a removed file, of a removed directory, and of a directory with a file that the ignore file names drops those entries and no others. An update of `link/x`, below a symlinked directory that is not followed, records nothing. Both run on a local repository and through both remote sides. On a local repository only, an update of `.dcfh/config` records nothing, and one of `link/x` with `--symlinks all` records `link/x`
- [x] AC5 (FR5): `status` and then `update` gives a change list with the added, modified and deleted files, a file that was only touched among the modified ones. The list is the same without the `status`
- [x] AC6 (FR6, NFR5): with `in`, `in2` and `in.txt` side by side, every way to write a path from FR6, `in in.txt`, `in in` and `in in/sub` among them, updates the right files and keeps the rest. The index is in order without repeats, the change list is right, and no unchanged file is hashed. All of this runs on a local repository; each remote side runs one case with several paths, one of them absolute. `.` gives the same as no path
- [x] AC7 (FR7): an empty path and a path outside the repository give an error that names the root, and every index file stays the same, for a local and an ssh repository. So does an absolute path to a local repository through a symlink above it
- [x] AC8 (NFR4): the command built for shell mode is the same for the paths `-delete`, `!`, `(` and `in` in everything that `find` could take for an option or expression, checked as text and never run on a real tree. When a remote side returns a changed and a new file outside the path, the entries of `main.idx` outside it stay byte for byte the same. When it returns `in/../c.txt`, `../x`, an absolute or an empty name, a name with a NUL byte or one too long for an index entry, a repeated name or, from `dcfh remote`, two names out of order, the update fails with `main.idx` unchanged, with and without a path
- [x] AC9 (NFR1): an update right after a `status` hashes no file, with and without a path
- [x] AC10 (NFR5): an update with a path that is interrupted before the replacement, and one on a damaged `main.idx`, leave `main.idx` byte for byte the same. One that is interrupted after it, or cannot write or rename the new cache, reports the error and leaves the complete new index, and the next `status` or `update` is right
- [x] AC11 (FR8): `dcfh update --help` says that files outside the paths keep their entries, and nowhere the opposite. It no longer says that the cache is always refreshed from the disk, or keeps the entry of an ignored file inside the paths
- [x] AC12: the whole test suite passes under the race detector. Of the present tests, only those change whose expectation a requirement here contradicts, or that call code which is removed or gets another signature, each named in f-. That `main.idx` is not copied into memory (NFR1) is checked by reading the change
- [x] AC13 (FR9, NFR1): with changed files inside and outside the path, an update of the path hashes only those inside, and nothing if a `status` ran before it. The cache entries outside the path are byte for byte the old ones, deletion marks included, and none is left inside. That also holds for entries that are only in a timestamped `cache-*.idx`. On a local repository nothing outside the path is read or given a `stat` but the directories that lead to it. A remote side gets one scan request. If the rename onto `main.idx` fails, the cache stays as it was
- [x] AC14 (FR9): with a damaged `cache.idx`, an update succeeds with and without a path, `main.idx` is right, and the next `status` works. The one with a path warns. If the update fails before `main.idx` is replaced, the damaged file is still there

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
FR1 to FR9 are implemented, and AC1 to AC14 are proved by the tests in g-.

## Lessons Learned
Running the built tool before writing requirements gave exact cases. One was missed: `--ignore` with a size, which was found only in the review of f-.
