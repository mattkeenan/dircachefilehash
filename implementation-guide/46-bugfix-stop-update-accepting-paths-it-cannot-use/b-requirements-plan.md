# Stop update accepting paths it cannot use - Requirements
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Stop update accepting paths it cannot use.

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
`Correct` over compatibility: a script that relied on paths from the root while it ran in a subdirectory breaks. It mostly breaks with an error, which is better than the silent success of today. The owner approved this.

`Correct` over `Efficient`: one lookup for each path given, against a silent success.

## Baseline
Tried on `b802443f` with the built tool: the three faults in a-. By reading the code:
- `normaliseUpdatePaths` in `pkg/update.go` joins relative paths to the root, for local and ssh repositories. It drops all other paths when one of them is the root, so `dcfh update . nothere` reports success too
- the root of a local repository is the real path, without symlinks, unless an external meta directory names it: that path is taken as it is written, and can hold a symlink. `$PWD` need not be the real path either, if the user came through a symlink
- an ssh repository is scanned as a whole, and the reply also names directories and the places that could not be read. `update` already refuses a remote side that is too old to name those. The remote side applies the ignore rules, so an ignored file is not in the reply
- with `-v`, `update` prints its arguments without escaping them

## Functional Requirements
### Core Features
- **FR1**: On a local repository, `dcfh update` reads a relative path from the current directory. Both the current directory and the root are compared by their real paths, without symlinks. `.` is the current directory, not the root of the repository. An absolute path is read as now, by its name: it has to start with the root as `dcfh` shows it, and any other spelling through a symlink stays refused. An empty path stays refused too. A path that leads outside the repository by its name is refused, also when the current directory itself is outside it (`--meta-dir`). If the current directory cannot be found out, a relative path is refused with the reason; absolute paths and runs without paths do not need it.
- **FR2**: On an ssh repository a relative path is read from the root of the remote tree, as now: the current directory is on another machine.
- **FR3**: `dcfh update` fails if one of the paths names nothing, whatever the other paths are, the root included. The error names that path as it was looked up, relative to the root, so in a subdirectory the user sees where dcfh looked. A path names something if at least one of these holds:
  - it is on disk. What counts is the path itself: a symlink is there even if its target is not. On a local repository a path counts as on disk unless the system says that it is not there; "permission denied" is no such answer. On an ssh repository it is on disk if the scan reply lists it, lists something below it, or says that the path or a directory above it could not be read
  - `main.idx` has an entry for it, or one below it, that is not marked as deleted. If `main.idx` cannot be loaded and the answer depends on it, the run fails with that reason, not with "names nothing"
- **FR4**: A run that FR3 refuses hashes no file and changes no file in the meta directory. One exception: a missing `main.idx` or `ignore` can appear, as with other commands that open the repository.
- **FR5**: What the accepted paths do stays the same: a file that is gone from disk loses its entry, an ignored one too, and a place that cannot be read gives a warning.
- **FR6**: The library keeps its rule: `ApplyRequest.Paths` are absolute or relative to the root. FR3 and FR4 hold there too.
- **FR7**: `dcfh update --help` says where relative paths are read from, for both kinds of repository, and that a path that names nothing is an error.

### Differences that stay
- An ignored file that has no entry is accepted on a local repository, and refused on an ssh one, where nothing shows that it exists. The same goes for a path behind a symlink, and for a FIFO, socket or device. The error for an ssh repository says that the scan did not find the path, not that it does not exist.
- A name that is too long to exist is accepted on a local repository: the system does not say that it is not there. The scan gives a warning for it, as now. On an ssh repository it is refused.
- A path that is only in `cache.idx` (a file that `status` saw and that is gone since) is refused. The next `status` clears it.
- With `--symlinks`, a file below a followed symlink is recorded under the name of the symlink. In a directory that was entered through that symlink, a relative path names the file of the real directory instead. The help says to name such a file from outside the symlink. The other reading would record nothing without `--symlinks`, which is the default.

### User Stories
- **As a** user in a subdirectory **I want** to name files as I see them **so that** the file I mean is updated.
- **As a** writer of a script **I want** a mistyped path to fail **so that** I notice.

## Non-Functional Requirements
### Performance (NFR1)
- The cost of the check grows with the number of paths and at most the size of `main.idx`, not with the tree. Without paths there is none. An ssh repository gets no more requests than now.

### Usability (NFR2)
- No new option. The JSON and verbose output show the paths as they were typed, as now, the verbose output escaped.

### Maintainability (NFR3)
- The check and the scan agree on what is inside a path, on which system errors mean "not there", and on which places could not be read: each has one definition.
- What turns an argument into a path below the root can be used by `dupes` later.

### Security (NFR4)
- A path in an error or in the verbose output is escaped. A path that leads outside the repository by its name is refused before it is looked at. One that is inside by its name can pass through a symlink that leads outside; the check then learns whether something is there, and opens nothing.

### Reliability (NFR5)
- `dcfh update` without a path, and `dcfh update .` at the root, still work with a damaged `main.idx`. So does the root together with paths that are on disk.

## Constraints
- The wire format does not change, and every remote program that `update` accepts now keeps working
- Not in this task: the paths of `dupes`. It reads them from the current directory already, but refuses them in a directory entered through a symlink, and on an ssh repository (backlog, `gEcHm-UwKFRy_fkOmvWRjA`)

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1), built tool, local: in `in/`, each of `a.txt`, `./a.txt`, `../in/a.txt` and the real absolute path updates `in/a.txt` and nothing else; `.` updates all of `in/` and nothing outside; `..` updates the whole repository. The same holds when `in/` was entered through a symlink from outside the repository. When an external meta directory names the root through a symlink, it holds for all but the real absolute path, and the absolute path spelt with that symlink works. `../../x` is refused, and so are the empty path, the absolute path spelt through the first symlink, and `a.txt` from a directory outside the repository with `--meta-dir`
- [ ] AC1a (FR1): in a current directory that has been removed, with `--meta-dir`, `a.txt` fails with the reason, and an absolute path and a run without paths work
- [ ] AC2 (FR2): on both kinds of ssh repository a relative path is read from the remote root, wherever the command runs
- [ ] AC3 (FR3, FR4), local and both kinds of ssh: `nothere`, `in/nothere`, `in/a.txt/x`, and each of them together with `in` or with the root, fail with an error that names the path relative to the root. With the built tool in `in/`, `nothere` is reported as `in/nothere`. For ssh the error says that the scan did not find it. No file is hashed and the meta directory stays the same, byte for byte
- [ ] AC4 (FR3, FR5), local and both kinds of ssh: accepted are a file, a directory, an empty directory, a deleted file and a deleted directory that have entries, an ignored file that has one, a new symlink without a target, and a path that cannot be read or lies below a directory that cannot. Repeating the update of a deleted file fails. A FIFO, and a name of 300 bytes, are accepted on a local repository and refused on an ssh one; for the name the local run gives a warning
- [ ] AC5 (FR3): a path whose only entry is marked as deleted is refused if it is not on disk
- [ ] AC6 (FR6): a caller of the library in another directory gets paths read from the root
- [ ] AC7 (FR7): the help holds both statements
- [ ] AC8 (NFR4): an escape sequence in a refused path is shown escaped, with and without `-v`
- [ ] AC8a (NFR1, NFR2): in `in/`, `update --json a.txt` reports `a.txt`. An ssh update with paths sends one scan request, as before
- [ ] AC9 (NFR5, FR3), local and ssh: with a damaged `main.idx`, `update`, `update .` at the root, and the root together with a path that is on disk succeed as before. The root together with a path that is not on disk fails with the reason why `main.idx` does not load, and changes no file
- [ ] AC10: the whole test suite passes. Of the present tests, only those change whose expectation a requirement here contradicts, each named in f-. Known are `TestUpdatePathNamesNothing`, and `TestUpdatePathNotReached` for the ssh kinds

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC10 are met, see g-

## Lessons Learned
A relative path has two real spellings as soon as a symlink is involved; three rounds of review were mostly about which one counts
