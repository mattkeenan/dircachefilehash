# Stop update dropping files from main.idx - Testing Plan
**Task**: 42 (bugfix)

## Task Reference
- **Tracker ID**: internal-42
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/42-stop-update-dropping-files-from-mainidx
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Stop update dropping files from main.idx.

## Test Strategy
### Test Levels
- **Unit tests**: `normaliseUpdatePaths`, `checkScanReply`, the text of the `find` command
- **Integration tests**: a repository in a temporary directory, updated through `Apply` or `runUpdateCollecting`. The remote cases use the two fakes that exist: `dcfh remote` in the same process (`newInProcessWireRepo`), and shell mode through a local `sh` (`localShRunner`)
- **System tests**: the built `dcfh`, for the baseline runs and the help text
- **Acceptance tests**: AC1 to AC14 of b-, each named below

### How the results are judged
- "Unchanged entries" compares the serialised bytes of each entry, read back by path. Counting files is not enough
- `checkIndex` reads an index back, and checks its order and its set of paths
- "Hashes nothing" counts the calls of `withHashPreReadHook`. Over ssh, it counts the `HashFiles` requests
- "Not looked at" is judged with a recording `--ignore` filter on the `ScanRun`: the walk asks it about each path that it gave a `stat`, unless the ignore file names that path
- Every new test for a fault is seen to fail on the old code first, and f- records how it failed. TC-10, TC-13, TC-18, TC-19, the first half of TC-21, TC-24 and TC-26 hold today already, and guard against a step back. For TC-24, f- records that it fails when `nextParts` is swapped for a listing of the directory. TC-14 is a reading, and TC-16 tests a new function

### Test Coverage Targets
- Each row and column of the table in D3, each clause of D1, D4, D5 and D6, and every AC
- The whole present suite passes. The tests that change are those which d- lists; any other is named in f- with the requirement that contradicts it

## Test Cases
### Functional Test Cases
The base tree is `c.txt`, `in/a.txt`, `in/sub/d.txt`, `in2/b.txt` and `in.txt`, all in `main.idx`.

- **TC-1** (AC1): what is outside stays
  - **Given**: outside `in`, one file changed, one deleted, one new, one newly ignored. Inside, one file changed. Run once with a `status` before, and once without
  - **When**: `update in`
  - **Then**: the entries outside `in` have the bytes that they had. `status` names the same changes outside as before. The totals are those of the new file
- **TC-2** (AC2): a file that comes back
  - **Given**: `in/a.txt` is removed, `status` runs, and the file is created again with other content. In a second run it is moved away and back unchanged
  - **When**: `update`, and `update in`
  - **Then**: it is in `main.idx`, with the hash of its content
- **TC-3** (AC3): a deletion mark for a file that exists
  - **Given**: `main.idx` lacks the file, and the cache marks it as deleted, with the metadata that it has on disk and a wrong hash (made with `rewriteIndex` and `synthEntry`). In a second run it is `main.idx` that holds the mark
  - **When**: `status`, and `update`
  - **Then**: `status` reports it as added, and `update` records it, both with the hash of its content and without the mark
- **TC-4** (AC4): inside the path, what is not on disk goes
  - **Given**: a removed file, a removed directory, and a directory with a file that the ignore file names
  - **When**: an update of each by name, on a local repository and through both remote sides
  - **Then**: those entries are gone, and no others
- **TC-5** (AC4): what a scan does not reach
  - **When**: `update link/x` below a symlinked directory that is not followed, on all three. On a local repository also `update .dcfh/config`, and `update link/x` with `--symlinks all`
  - **Then**: nothing is recorded, except `link/x` in the last case
- **TC-6** (AC5): the change list
  - **Given**: one file added, one changed, one deleted, one only touched
  - **When**: `update` with a collector, with and without a `status` before
  - **Then**: the lists are the same, and the touched file is among the modified ones. With a path, nothing outside it is named
- **TC-7** (AC6): the ways to write a path
  - **When**: `in`, `in/`, `./in`, `in2/../in`, the absolute path, `in in.txt`, `in.txt in`, `in in`, `in in/sub`, `in/sub in`, `in/a.txt in/sub`
  - **Then**: exactly the changed files inside are updated, `in2` and `in.txt` only where they are named. The index is in order without repeats, and no unchanged file is hashed. `.` and the absolute root give the index of an update without a path, and remove the cache
- **TC-8** (AC6): the same through each remote side, with `in` and an absolute path in one call
- **TC-9** (AC7): refused paths
  - **When**: `""`, `..`, `../x`, `in/../../x`, `. ../x`, an absolute path outside, and an absolute path through a symlink above the repository. For an ssh repository all but the last
  - **Then**: an error that names the argument and the root. Every file in the meta directory has the same bytes
- **TC-10** (AC10): an update with a path on a damaged `main.idx` fails and leaves it as it was. This is `TestCorruptMainIndex`, which exists
- **TC-11** (AC11): `dcfh update --help` says that files outside the paths keep their entries, and that `status` finds changes there. It no longer says that the cache keeps the entry of an ignored file, or is always refreshed against the disk
- **TC-12**: the documented limit. `update nothere` changes no entry of `main.idx`, and reports success

### Non-Functional Test Cases
- **TC-13** (AC9, NFR1): `update` and `update in` right after a `status` hash no file
- **TC-14** (NFR1): that `main.idx` is not copied into memory is checked by reading the change, as AC12 says
- **TC-15** (AC8, NFR4): the text of the `find` command holds no path but the root. `ScanMetadata` with `-delete`, `!`, `(` or `in` as path returns an error, and the runner is never called. The real `find` is never given such a path
- **TC-16** (AC8): `checkScanReply` in a table. Refused: an empty name, `.`, `..`, `../x`, `/x`, `in/../c.txt`, `in/`, `a//b`, a name with a NUL byte, one that is one byte too long for an entry, a repeated name, two out of order. Accepted: an empty list, the longest name that fits, `in.txt` before `in/a.txt`, `-delete`, a name with a line break. The message quotes the name, and mentions UTF-8 for one with U+FFFD only
- **TC-17** (AC8): a fake remote side that returns `in/../c.txt`. `update` and `update in` fail, and `main.idx` keeps its bytes. One name is enough, as TC-16 covers the kinds and there is one call. With a changed and a new file outside the path, `update in` succeeds, and the entries outside keep theirs
- **TC-18** (NFR4): an entry with the longest accepted name is written, and the index loads again
- **TC-19** (AC10, NFR5): an update with a path that is interrupted before the replacement leaves `main.idx` as it was (`TestStreamingInterruption`, exists)
- **TC-20** (AC10, NFR5): after `main.idx` is replaced. The context is cancelled in the rename of `main.idx`, through `fsRename` (`TestPathUpdateInterruptedInRefresh`, changed). In a second run the rename to `cache.idx` fails
  - **Then**: the update returns the error, `main.idx` is the complete new one, no `cache-*.idx` is left behind, and the next `status` gives the same as without the fault
- **TC-21** (NFR5, D2): an update with a path on a repository without `main.idx` records what is inside the path. An update without a path succeeds on a damaged `cache.idx`, and records every file with its hash (`TestCorruptCacheIndex`, which only checks for errors today, gets the check of `main.idx`)
- **TC-22** (AC13, FR9): the cache is carried over
  - **Given**: inside and outside `in`, one file changed, one deleted and one new, seen by a `status`. In a second run, a change outside is only in a timestamped `cache-*.idx`. In a third, no `status` ran after the changes
  - **When**: `update in`
  - **Then**: the cache holds the entries outside with the bytes that they had, deletion marks included, and none inside. No timestamped file is left. `dupes` sees the new content inside. Nothing outside is hashed, and nothing at all in the first two runs. In the third, the changes outside are not in the cache until the next `status`
- **TC-23** (AC13, NFR1, NFR5): the walk is limited
  - `update in/sub` gives a `stat` to the root, `in`, `in/sub` and what is below it, and to nothing else. An update without a path looks at everything, as now
  - each remote side gets one scan request per update, without paths
- **TC-24** (D1): the parent directory of the path can be entered but not listed (mode 0311). `update` of the path keeps and updates the entries inside it. Skipped for root. A cleanup restores the mode, as the temporary directory could not be removed otherwise
- **TC-25** (AC14, FR9): `update in` on a damaged `cache.idx` succeeds, with one warning in `UpdateResult.Warnings` and in `--json`. The totals are right, `main.idx` is right, and the next `status` works. With a damaged `main.idx` as well, the update fails, and the damaged cache is still there
- **TC-26** (AC13, FR9): if the rename onto `main.idx` fails, an update with a path leaves the cache as it was (`TestApplyRenameFaultWarns`, exists)

## Test Environment
### Setup Requirements
- Go as in `go.mod`. The shell mode cases need GNU `find` and `sha256sum`, and are skipped without them (`requireShellFixture`). g- records that they ran
- Temporary directories only. No network, no ssh and no database

### Automation
- `go test -race -short ./...` in the commit hook and in CI, and `make lint`

## Validation Criteria
- [ ] TC-1 to TC-26 pass
- [ ] The whole suite passes under the race detector, and `make lint` is clean
- [ ] The runs of b-, "Baseline", give the right result with the built tools
- [ ] No test of the present suite changed that d- or f- does not name

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 26 test cases pass. Three tests were added during the review of f-.

## Lessons Learned
Test cases for paths should also combine them with the filter options: that is where the two faults were that the plan missed.
