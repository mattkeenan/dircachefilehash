# Stop files without a hash passing as success - Testing Plan
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Stop files without a hash passing as success.

## Test Strategy
### Test Levels
- **Unit tests**: `unreadPlaces`, `judgeLocal`, `hasNoHash`, the hash pool, `parseHashOutput`, `decodeHash`, `errorText`
- **Integration tests**: a repository in a temporary directory, through `Apply`, `DiffRefs` and `Groups`, for the three kinds of the tests of Task 43 (`eachUnreadKind`): local, `dcfh remote` in the same process, and shell mode through a local `sh`
- **System tests**: the built `dcfh`, for stdout and stderr, exit codes, the help and the baseline runs
- **Acceptance tests**: AC1 to AC15 of b-, each named below

### How the results are judged
- "Kept" compares the serialised bytes of each entry, read back by path (`entriesOf`), which checks the order too
- "Unchanged" for `main.idx` and `cache.idx` compares the bytes of the files
- A new test for a fault is seen to fail on the old code first, and f- records how. Tests that hold already today are named there too
- Files that cannot be read have mode 000. Those tests are skipped as root, and those of shell mode without GNU `find`. f- and g- say that they ran
- Errors that a file system does not give on request (EIO, EMFILE, a lost connection) come from a fake `Hasher` or `WireDriver`

### Test Coverage Targets
- Each clause of D1 to D7 and every AC
- The whole present suite passes. The tests that change are those which d- lists; any other is named in f- with the requirement that contradicts it

## Test Cases
### Functional Test Cases
The base tree holds, all in one directory: `old`, which has an entry and has changed since; `new`, which has no entry; `bare`, whose entry has no hash; `good`, which has changed too. The first three cannot be read.

- **TC-1** (AC1, AC8): an update keeps what it had
  - **Given**: the base tree, for each kind of repository. For the fault itself also a file that was only made unreadable
  - **When**: `update`
  - **Then**: no error. `old` and `bare` are kept, `new` has no entry, `good` has its new hash. The change lists name `good` only, and the warnings name the other three, in order. Each of the three is tried once
- **TC-2** (AC2, AC8): `status` leaves them out
  - **Given**: the base tree, for each kind. Also a snapshot in which `old` has another hash
  - **When**: `status`, then `diff` and `snapshot status --vs filesystem` against the snapshot
  - **Then**: only `good` is named, there are three warnings, and `cache.idx` holds none of the three. For the built tool, `diff main..filesystem` and `status` give the same bytes
- **TC-3** (AC1a, AC8): a file in the place of a directory
  - **Given**: the directory `dir` with entries is replaced by an unreadable file `dir`. The hashing runs ahead of the comparison, and behind it (`editedWalker` with `trickle`)
  - **When**: `status`, `diff` against a snapshot, `update`
  - **Then**: the entries below `dir` are reported as deleted, and dropped by the update. `dir` is in the warnings and in no list
- **TC-4** (AC3, AC8): once the files can be read
  - **When**: `status`, then `update`
  - **Then**: `new` is added, `old` and `bare` are modified, and each gets its hash. No warning. The file that was only made unreadable keeps its hash throughout and is not reported
- **TC-5** (AC3): an entry without a hash is never up to date
  - **Given**: entries with no hash type, and with a type and only zeros, in `main.idx` and in `cache.idx`. The metadata of the files is the same
  - **When**: `update`, `update in`, `status`
  - **Then**: each gets its hash. With the path only those inside, the one outside stays in `main.idx`, and one of `cache.idx` outside is dropped. A deletion mark in `cache.idx` outside stays, although it has no hash
- **TC-6** (AC7): `dupes` leaves out two entries without a hash, and still finds two files with the same content, and two empty files
- **TC-7** (AC10, AC8): a file that disappears before it is hashed
  - **Given**: a file with an entry and a change, and a new one. For the local side `hashPreReadHook` removes them, for the remote kinds the driver does so before it passes the request on
  - **When**: `update`, twice
  - **Then**: the first keeps the entry with a warning, and writes none for the new file. The second drops it without a warning. The two present tests on this (`pkg/scan_edge_cases_test.go`) expect the same
- **TC-8** (AC5): the connection ends
  - **Given**: for `dcfh remote` a transport that closes, and for shell mode a runner that fails with exit code 255, each after two files are hashed
  - **When**: `update`, `status`
  - **Then**: both fail, the error names the file and the cause, and both index files are unchanged. A cache file that stays behind has a hash in every entry that is not a deletion
- **TC-9** (AC5): shell mode, real commands through `localShRunner`
  - **Given**: a tool that does not exist (an empty `PATH` for it), one that kills itself after its first line, and a root that is moved away after the scan
  - **When**: `update`
  - **Then**: as in TC-8, and the error holds the end of stderr. `HashFiles` for one unreadable and one good file gives `Err` for the first and the hash of the second, with exit code 1
- **TC-10** (AC6): whose failure it is
  - **Given**: a fake `Hasher` that gives EACCES, ENOENT, EIO, ESTALE, EMFILE, ENFILE, ENOMEM and an unknown error through `judgeLocal`. An algorithm in the configuration that does not exist. A configured hasher for which a symlink cannot be read
  - **When**: `update`
  - **Then**: the first four and the symlink leave the file unhashed. All others fail the update, with `main.idx` unchanged. The error is the one that happened, not that of the reorder buffer
- **TC-11** (AC9): the tree of a remote side
  - **Given**: directories, files, one of them `*x` in the root, and symlinks to a file, to a directory and to nothing, for both remote kinds
  - **When**: `update`
  - **Then**: the same paths, hashes and hash types as a local update of the tree, and no warning. There is one hash request for each file, and none for a symlink or a directory. A local file at the path of a remote symlink changes nothing
- **TC-12** (AC9): an old index that holds directories
  - **When**: `status` and `update`, with the directory readable, unreadable, and below an unreadable one
  - **Then**: the directory is reported as deleted and dropped in the first two cases, and the files below an unreadable one are kept. In the third the directory is kept
- **TC-13** (AC9): targets of symlinks
  - **Given**: a target with a byte that is not UTF-8, one with a real U+FFFD, and an empty one (in an edited reply)
  - **Then**: the first has the right hash in shell mode and is unhashed through `dcfh remote`. The second has the right hash in both. The third is unhashed

### Non-Functional Test Cases
- **TC-14** (AC4): twelve unhashed files give ten names and `2 more`, and twelve warnings in the JSON. Without any, there is no new key. In shell mode the stderr of the hash tool is given to nobody: the runner gets no writer for it, and the error is dropped
- **TC-15** (AC11, security): answers that are refused
  - **Given**: a hash that is too short, too long, not hexadecimal, empty, and all zeros. No digest, two digests, and one for another path. In shell mode also the first five from the output of the tool
  - **Then**: `update` fails, and `main.idx` is unchanged
- **TC-16** (AC11, security): escape sequences
  - **Given**: a name with one, in a warning and in the error of a failed update. A message of `dcfh remote` with one, and a reply whose kind holds one. A hash tool that writes one to stderr, and one that writes 5000 bytes and then fails
  - **Then**: none reaches stderr of `dcfh` raw. The last error holds the last 1024 bytes and not those before. `errorText` keeps the newlines and the tabs of the suggestions of cobra (`dcfh statsu`)
- **TC-17** (security): `parseHashOutput`
  - **Given**: a bad line before the line of `/dev/null`, an empty line, a banner, half a line at the end, no output, and names with `*`, a backslash and a carriage return
  - **Then**: `whole` depends only on the line of `/dev/null`, and the first bad line is the one in the error
  - `FuzzParseHashOutput`: it never panics. Without an error there is one digest for each path, in the order of the request. Output made as the tool makes it, from any names without a newline, gives each name its own hash
- **TC-18** (AC12, reliability): 200 files, every third unreadable, with eight workers and a hasher that waits for a different time for each. `main.idx` is in order, and holds what one worker gives. A failure in the middle ends the update, and no worker is left waiting (`synctest`)
- **TC-19** (reliability): a cancel while a file is hashed gives `context.Canceled` and puts nothing into the list. The present tests of the pool stay
- **TC-20**: the list: a file covers its own path and nothing below, before and after a place is added. `places` is sorted, with a path that is in both sets named once. A file that is seen in a partly read directory stays in the change lists
- **TC-21** (AC15, performance): by reading, and with `strace -c` on an `update` of readable files before and after: the same numbers of `openat`, `read`, `newfstatat` and `readlinkat`

### Regression
- **TC-22** (AC14): `go test ./...`, `go test -race -short ./...` and `make lint`
- **TC-23**: the baseline runs of b-, with the built tool
- **TC-24** (AC13): the help of the five commands and `docs/ssh-shell-mode.md` say what b- asks for

## Test Environment
### Setup Requirements
- Temporary directories, an ordinary user, GNU `find` and coreutils. No network, no ssh and no real remote host
- No database

### Automation
- `go test`, run by the pre-commit hook and by CI. TC-21, TC-23 and TC-24 by hand, with the output in g-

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
All 24 test cases pass. TC-11 wanted too much: a remote side also lists symlinks that a local scan leaves out.

## Lessons Learned
A comparison of a remote with a local update finds differences that nobody planned for.
