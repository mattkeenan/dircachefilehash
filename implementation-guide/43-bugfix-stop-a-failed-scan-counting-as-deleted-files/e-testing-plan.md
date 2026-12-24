# Stop a failed scan counting as deleted files - Testing Plan
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Stop a failed scan counting as deleted files.

## Test Strategy
### Test Levels
- **Unit tests**: `unreadPlaces`, the judgement of errors, the check of a reply, the `find` command and its parser, `parseHashOutput`, `printWarnings`
- **Integration tests**: a repository in a temporary directory, through `Apply` and `DiffRefs`. The remote cases use the two fakes that exist: `dcfh remote` in the same process (`newInProcessWireRepo`), and shell mode through a local `sh` (`localShRunner`)
- **System tests**: the built `dcfh`, for the baseline runs, stdout and stderr, exit codes, the viewer and the help
- **Acceptance tests**: AC1 to AC14 of b-, each named below

### How the results are judged
- "Kept" compares the serialised bytes of each entry, read back by path. `checkIndex` checks the order and the set of paths
- "Unchanged" for `main.idx` and `cache.idx` compares the bytes of the files
- A new test for a fault is seen to fail on the old code first, and f- records how. Tests that hold already today are named there too
- Tests that take away permissions give them back in `t.Cleanup`, so that the temporary directory can be removed. As root they are skipped. f- and g- say that they ran
- The tests of shell mode need GNU `find` and are skipped without it, as now. f- and g- say that they ran

### Test Coverage Targets
- Each clause of D1 to D8 and every AC
- The whole present suite passes. The tests that change are those which d- lists; any other is named in f- with the requirement that contradicts it

## Test Cases
### Functional Test Cases
The base tree is that of b-: `in/a.txt`, `in/sub/s.txt` and `out/b.txt`, all in `main.idx`. A, B and C are the cases of b-.

- **TC-1** (AC1): an update keeps what it cannot read
  - **Given**: A, B and C, each with a change in `out/b.txt`, and in C one in `in/a.txt`
  - **When**: `update`. In A also `update in`, `update in/a.txt` and `update out`
  - **Then**: the entries below the place are kept, and the changes that lie inside the paths are recorded. One warning names the place, and none comes for `update out`
- **TC-2** (AC1): the place itself
  - **Given**: `out/b.txt` is replaced by an unreadable directory. In a second run, a symlink leads into a directory outside the tree that may not be entered
  - **When**: `update`
  - **Then**: the entry `out/b.txt` is gone. The entry of the symlink is kept, and the warning names the symlink
- **TC-3** (AC2): `status` says nothing about what it cannot read
  - **Given**: A, B and C, with and without a `status` before that saw a changed, a new and a deleted file below the place
  - **When**: `status`, then `dupes` and `diff main..cache`
  - **Then**: exit code 0, a warning, and no path below the place in any list. `dupes` finds the files there. After the permissions are back, `status` names the three changes
- **TC-4** (AC2): `diff main..filesystem` and `status` give the same bytes on stdout and on stderr, in A
- **TC-5** (AC2): a snapshot on the other side
  - **Given**: a snapshot that has one more, one fewer and one other file below `in` than `main.idx`, then A. In a second run `in` can only be listed in part (a fake walker adds the place, and sends `in/a.txt`)
  - **When**: `diff` with the snapshot on the left and on the right, and `snapshot status --vs filesystem`
  - **Then**: nothing below `in` is named, a change in `out` is, and there is a warning
- **TC-6** (AC3): what is gone
  - **Given**: a removed file, a removed directory, a directory replaced by a file, a symlink whose target is removed, and one that leads round in a circle
  - **When**: `status` and `update`
  - **Then**: they are reported and dropped, without a warning
- **TC-7** (AC3): a file that disappears after the listing
  - **Given**: a filter for `--ignore` that removes `in/z.txt` when the walk asks it about `in/a.txt`
  - **When**: `update`
  - **Then**: `in/z.txt` is dropped, without a warning
- **TC-8** (AC5): the root, with an external `.dcfh`
  - **Given**: a root that is unreadable, listable only, missing, a file, and enterable only
  - **When**: `update`, `update in/a.txt` and `status`
  - **Then**: all fail, and both index files are unchanged. A cache file that stays behind holds no deletion. With the root that is enterable only, `update in/a.txt` works. An error from `add` for the root ends the scan (unit test)
- **TC-9** (AC4): twelve places give ten names, in order, and `2 more; --json lists them all`. The JSON of `update`, `status`, `diff` and `snapshot status` has all twelve, and nothing goes to stderr there. Ten places give no line for the rest. Without places the output has no new key
- **TC-10** (AC9): ignored places
  - **Given**: A, with `in` in the ignore file. In other runs `--ignore --name in`, and `in/a.txt` in the ignore file
  - **When**: `update`
  - **Then**: in the first two, no warning, and the entries leave. In the third they all stay with a warning, and `in/a.txt` leaves with the first update after the permissions are back
- **TC-11** (AC11): the judgement, with error values
  - **Then**: gone for ENOENT, ENOTDIR and ELOOP, also wrapped in a `*PathError`. Unread for EACCES, EPERM, EIO, ESTALE, ENOTCONN and an unknown error
  - EACCES for a path in a directory that can be entered makes the path the place, also directly below the root. In a directory that cannot be entered it makes the directory the place
- **TC-12**: `covers`: the place itself when seen and when not, what is below, a neighbour whose name starts with that of the place (`in2`), an empty list, a nil list, an absolute path (ends), and a place that is added twice
- **TC-13**: the check of link chains
  - **Given**: the four links of d-, step 1, each with a plain root and with a root reached through a symlink
  - **When**: `update` with `internal` and with `internal,strict`
  - **Then**: what is below the followed ones is recorded, what is below the one that leads out is not, and there is no warning
- **TC-14** (AC6), for `dcfh remote` and for shell mode each:
  - TC-1 and TC-3 in A, B and C
  - a removed file. A file that disappears during the scan is dropped, without a warning: for `dcfh remote` a context removes it when the walk asks for its error, in shell mode the runner adds an `-exec` to `find`
  - the roots of TC-8, a root given through a symlink (works), an unreadable root with `.*` in the ignore file (fails), and one that is listable only and holds only ignored names (fails)
  - an unread place that the ignore file names gives no warning
  - a warning in the JSON output
- **TC-15** (AC7): a remote side that knows less
  - **Given**: `find` that fails (the runner returns an error after output that is complete), and a fake reply without a list
  - **When**: `update`, `status`
  - **Then**: the first fails both, with the index files unchanged. The second fails `update` before anything is hashed, and gives `status` a warning
- **TC-16** (AC7): a request without `WantUnread`
  - **When**: it reaches a new `dcfh remote` in A, in B, and without unread places
  - **Then**: an error that names the place with `%q`, and no path of the machine. In the third case a reply as before, which an older caller can read
- **TC-17** (AC13): the viewer opens with a warning, and the warning comes after it. The order of the calls is tested, and g- tries `update`, `status` and `diff` in a terminal

### Non-Functional Test Cases
- **TC-18** (AC10, security): bad places in a reply: `../x`, `/x`, an empty name, `.`, one with a NUL byte, and one that is listed as a file or symlink too. Each fails `update` with `main.idx` unchanged. A place that is listed as a directory was seen, and one named twice gives one warning. A file listed below a place is judged as seen. A place with U+FFFD fails through `WireClient`, with the hint, and is accepted in shell mode
- **TC-19** (AC10, security): shell mode with hostile names
  - **Given**: a file name with tabs, and the target of a symlink with tabs and newlines, each with what looks like a record of `in` as unread and one of a file below it. A file name with a newline. File names with a backslash and with a carriage return
  - **Then**: the first two are recorded as they are, and nothing else changes. The newline fails the scan, with the name in `%q`. The last two get the hash of their content
  - `FuzzParseFindOutput`: one record from a fuzzed name and link target, both without NUL, gives back that one file, or an error for a newline in the name, and never a place. Its seeds run with `go test`
- **TC-20** (AC10, security): an escape sequence in the name of a place reaches neither stderr nor the JSON raw
- **TC-21** (AC12, reliability): the order of scan and comparison
  - **Given**: a fake walker that waits before each path, and one that sends all before the comparison starts
  - **Then**: the same `main.idx` in A, B and C. The whole suite passes with `-race`
- **TC-22** (AC8, performance): by reading, and with `strace -c` on a scan before and after: the same number of `lstat`, `open` and `getdents` calls, and one more call for the root

### Regression
- **TC-23** (AC14): `go test ./...`, `go test -race -short ./...` and `make lint`
- **TC-24**: the baseline runs of b-, with the built tools
- **TC-25** (AC13): the help of the four commands and `docs/ssh-shell-mode.md` say what b- asks for

## Test Environment
### Setup Requirements
- Temporary directories, an ordinary user, GNU `find` and coreutils. No network, no ssh and no real remote host
- No database

### Automation
- `go test`, run by the pre-commit hook and by CI. TC-17 in a terminal, TC-22, TC-24 and TC-25 by hand, with the output in g-

## Validation Criteria
- [ ] All test cases pass, or a failure is explained in g-
- [ ] Every AC of b- is covered by at least one test case
- [ ] The tests with permissions and those of shell mode ran, and were not skipped
- [ ] No present test is changed beyond the list in d-, or f- names it

## Decomposition Check
No new signal (see a-).

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 25 test cases pass. g- added one test, for deletions on remote sides.

## Lessons Learned
The plan had cases for what cannot be read on remote sides, but was thin on what is really gone there.
