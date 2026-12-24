# Stop a failed scan counting as deleted files - Design
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Stop a failed scan counting as deleted files.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
In short: the scan keeps a list of the places that it could not read, and the comparison asks that list before it calls a missing file deleted. An unread entry is written again by `update`, and left alone by `status`. The remote sides send the same list.

### Existing code (from a-)
- `pkg/scan.go`, `pkg/scan_symlinks.go`: change. An error is judged (D1), and either means "gone", as now, or adds a place to the list. The ignore rules are asked before the error is
- `pkg/comparison_sink.go`: changes. Both sinks ask the list (D3, D4)
- `pkg/iterator_filesystem.go`: stays. It already reports a failed walk as an error (Task 40)
- `pkg/scan_context.go`: changes. `ScanRun` carries the list, as it carries the other state of one scan. Its comment says that nothing in it is shared between goroutines. That changes: the list is shared, and guards itself
- `pkg/pipeline_update.go`, `pkg/pipeline_status.go`, `pkg/update.go`, `pkg/status.go`: the pipelines hand the list to the sink. `StatusResult` gets the field `Warnings`, as `UpdateResult` has it
- `pkg/diff.go`, `pkg/repo_local.go`: change. They put the warnings into the results, and `Diff` hands the list to its sink where it is needed (D4)
- `pkg/openref.go`: stays
- `pkg/wire.go`, `pkg/wire_handler.go`, `pkg/walker_wire.go`, `pkg/wire_client_shell.go`: change (D5, D6)
- `cmd/dcfh/common.go`, `update.go`, `snapshot.go`: change. One function prints the warnings, after the viewer (D7). The help of `update`, `status`, `diff` and `snapshot status`, and `docs/ssh-shell-mode.md`, change with it

### D1: One function judges an error
- **Decision**: `ENOENT`, `ENOTDIR` and `ELOOP` mean gone. Every other error means unread. The function matches with `errors.Is`. The local walk and `dcfh remote` call the same one (NFR3).
- **Which place**: the path that the look was at, with one exception. If `lstat` of a path fails with `EACCES`, the function looks at the directory with `/.` added, which needs the right to enter it. If that fails with `EACCES` too, the directory is the place, and with any other error the path is. Its other files then fail in the same way, are covered already, and need no second look. If it works, the path is the place: the mount point of another user's FUSE file system gives `EACCES` in a directory that can be entered. `EACCES` from listing a directory, or from following a symlink, belongs to the path itself.
- **Ignored paths**: the ignore file and the name part of `--ignore` are asked first. They need the path only, so an ignored path is never unread, and a path costs no more than now.
- **Partial listing**: `os.ReadDir` returns what it read before an error. These names are looked at, and the directory is a place.
- **Symlinks**: `os.Stat` on the link is judged. The later checks of the chain, for the `internal` and `external` modes, return their error too. It always counts as unread, with the link as the place: `os.Stat` has just reached the target, so it is not gone. Today it counts as "do not follow". `checkSymlinkChain` joins link targets as text, which below a followed link can lead elsewhere than the kernel goes, and so report a loop or a missing file that is none. The modes without `strict` need only the final target, so they now ask `filepath.EvalSymlinks` at once and skip that part. The `strict` modes need each step. They now resolve the directory of each step with the same function, without cleaning the path before, as cleaning takes `..` away as text. So each step is judged by where the kernel goes: an error that is left is a real one, and a link cannot leave the root through another link in the middle of its target, which `internal,strict` allows today. All modes compare with the resolved root. Otherwise every link inside a root that is reached through a symlink would count as external, and `update` would drop what is below it without a word. `shouldFollowSymlink` calls the check too, for `shouldIndex`. Only tests reach these two, and they stay as they are (`tKcdOeqXZRGvBWtRN_qNtw`).
- **Trade-offs**: `Correct` gains. An unknown error is on the careful side: too much is kept, never too little.

### D2: The list, and why the comparison sees it in time
- **Decision**: a small type `unreadPlaces`, held by value in `ScanRun`: a map from path to one flag, behind a mutex. The flag says whether the place itself was seen, as an unreadable directory was, or not, as with a file whose metadata gives an input error. `covers(path)` looks up the path and then each directory above it, so its cost depends on the depth of the path and not on the number of places (NFR1). Without places it returns at once.
- **What was seen wins** needs no rule of its own: the comparison asks the list only about an old entry that the scan did not name. The flag settles the one case that is left: a directory was seen where the old entry has a file.
- **In time**: the walk goes through the paths in index order. It adds a place before it goes on, so before it sends any path that sorts after the place. The comparison judges an old entry only once it holds a later path from the scan, or the end of the scan. A place that covers the entry sorts before the entry, or is found while looking at a path below that directory which sorts before the later path. Either way it is in the list by then. Only a directory whose permissions change during the scan can be added after some of its files were judged. That is accepted, as either answer was true at some moment of the scan. The channel between the two orders the writes and reads. The mutex is needed because the walk adds later places while the comparison reads (NFR5).
- **Trade-offs**: `Simple` gains over sending places through the channel. That would give the comparison a third kind of entry, and `hwangLin` would have to know it.
- **Rejected**:
  - *a second look in the comparison*, `lstat` for each missing file: a system call for each deleted file, a round trip over ssh, and a different moment than the scan
  - *collect all places before comparing*: the scan would no longer be streamed

### D3: What the comparison does with an old entry that the scan did not name
| Policy | Gone | Unread |
|---|---|---|
| `update` (`main.idx`) | left out, recorded as deleted | written again as it was, not recorded |
| `status` (`cache.idx`) | written with a deletion mark | nothing written |

- The entry in the unread column takes the route that entries outside the paths of an update take already, so the same bytes are written.
- Nothing in `cache.idx` means "as in `main.idx`". So `status`, `dupes` and `diff main..cache` need no rule for it (FR2).
- An earlier cached change below the place is not carried over. Its hash is lost, and the next `status` that can look hashes the file again. **Trade-off**: `Efficient` loses a little, in a rare case. Carrying it over would need the cache as a third input to the comparison, only to report something that nobody has checked.
- An entry below an unread place stays even if the ignore rules name it (b-). An ignored place itself never gets into the list, so its entries leave as now.
- A timestamped cache file of a failed scan holds only what the scan had really seen (FR5): a failed walk ends the comparison with an error, and never with "no more files".

### D4: Comparing the file system with something other than `main.idx`
- **Decision**: `Diff` gives the list to `diffComparisonSink` if one side is `fs-scan` and the other is not `main`. The sink then passes over every path that the list covers. `covers` is asked for paths that the scan may have seen as well, so everything below a place is left out, as FR2 says.
- **Rationale**: the `fs-scan` side is read as the cache laid over `main.idx`. For a snapshot, or an old cache, that view answers with the entry of `main.idx`, which nobody has looked at.
- Against `main.idx` the sink gets no list, so what was seen below a place is still reported.

### D5: `dcfh remote`
- **Decision**: `ScanRequest` gets `WantUnread`, and `ScanResponse` gets `Unread`, a list of paths. `WireVersion` stays 1, as both are optional fields.
  - The request has the flag: the remote side leaves unread places out and names them. The list is present even when it is empty (`omitzero`), so the caller can tell "nothing was missed" from "does not say"
  - The request has no flag, so it comes from an older caller: an unread place fails the scan (FR9)
  - The reply has no list, so it comes from an older remote side: `update` fails, and the others warn (FR8). `ScanRun` says which it is, with a field that `performPipelineScan` sets. The walk fails before it sends anything
- `walkOne` judges its errors by D1. What is gone below the start of the walk is passed over. A start path of an older caller that does not exist fails, as now. The root itself fails if it cannot be read (D8).
- **A root behind a symlink**: `walkOne` looks at the root with `lstat`, so it takes a symlink for an empty tree, and the reply would say that nothing was missed. It now looks at the root as the local walk does (D8), which goes through the symlink.
- **The error for an older caller** names the first place relative to the root with `%q`, and says that a newer caller can go on without it. It wraps no error, as a `*PathError` repeats the raw path, and the older caller prints it as it comes.
- **Checks** (NFR4): a place goes through the checks on names in `checkScanReply`, without the ones for size and order. A reply that has the same path as a file or symlink and as a place fails. A place that holds U+FFFD fails in `WireClient`, with the hint that is there already, as JSON may have changed the name and the wrong files would be protected. Shell mode reads the bytes as they are, so there the character is really in the name, and is accepted. A directory may be both listed and unread: it was seen, and its entry is judged as such.
- An update with a path takes from the list only the places that lie inside its paths or that its paths lie below (FR4).

### D6: Shell mode
- **Decision**: one `find`, in one walk, prints a record for every path, and a second one for each directory that may not be listed or entered. It does not go into such a directory:
  `find . -ignore_readdir_race -printf FILE -type d '(' -not -readable -o -not -executable ')' -printf UNREAD -prune`
- **Records**: ten fields as now, each ended by a NUL byte. The record of an unread place has the word `unread` in the field for the type. No name and no target of a symlink can hold a NUL byte, so none can start a field or a record (NFR4). A number of fields that is not a multiple of ten fails the scan. As a gain, names with tabs and link targets with either now work.
- **A file name with a newline** still fails the scan, with a message of its own. Such a name would go into the command for hashing, and csh ends a quoted word at a newline, so the rest could be read as a command. `docs/ssh-shell-mode.md` keeps that half of its limit.
- **The root as a place** (`.`) fails the scan while the output is parsed. Later would be wrong: the pattern `.*` in the ignore file matches it.
- **Ignore rules**: the client filters the places as it filters the files, so an ignored place gives no warning.
- **Exit code**: `2>/dev/null` and `| LC_ALL=C sort` go. The client sorts the list anyway. The exit code of the command is then that of `find`, and the messages of `find` reach the user. Whatever `find` could not read apart from the directories above makes it exit with 1, and the command fails (FR7).
- **What was tried** with GNU `find`: a directory of mode 000 and one of 444 each give both records and exit code 0. A file that is removed during the scan gives a message and exit code 1 without `-ignore_readdir_race`, and neither with it. A *directory* that is removed after `find` has looked at it still gives exit code 1. The command then fails with the message of `find`, and can be run again. That is the careful side, and rare.
- **Root**: `cd` fails for one that is missing, a file, or not enterable. One that cannot be listed is named as the place `.`, see above.
- **Hashing**: `sha1sum` and the others put a backslash before the line of a name with a backslash or, in newer versions, a carriage return, and escape the name. `parseHashOutput` undoes these two on such a line. A name with any other escape matches no request, which is an error for that file, as now.
- **Trade-offs**: `Correct` and `Simple` gain. `find` makes two more system calls for each directory, on the remote side.
- **Rejected**:
  - *read the messages of `find`*: they change with version and language, and a name can hold what looks like one
  - *`sha1sum --zero`*, which does not escape names: it came with a later coreutils than the plain command, and shell mode may need no more than now
  - *give `sha1sum` the file on stdin*, so that it prints no name: a request with several files then needs a command for each, and a reply that marks the failed ones

### D7: Warnings
- **Decision**: one warning for each place, sorted, with the name in the form of `%q`: `could not read "in": what is there counts as unchanged`. An older remote side gives one warning of its own. `Apply` puts them after a warning that is there already.
- `DiffRefs` sets `StatusResult.Warnings`. `StatusOutput` and the JSON of `diff` get the key `warnings`, only if there are any.
- One function in `cmd/dcfh` prints the warnings to stderr, at most ten, and then one line that says how many are left and that `--json` names them all. It counts every kind of warning, as the others come first and are few. `update`, `status`, `diff` and `snapshot status` call it. With JSON output it is not called.
- It is called after the viewer has closed. `renderUpdateResult` no longer decides whether the viewer opens, so the viewer now opens after the older warnings too.
- `%q` escapes every character that does not print, and quotes and backslashes. Letters of other scripts stay readable, so two letters that look alike still do. The lines go through `SanitiseLabel` as now.
- **Trade-offs**: `Useful` gains. The reason for the error is not shown: a remote side would have to send it, and `ls` tells.

### D8: The root
- **Decision**: both walkers first look at the root with `/.` added, through one function, and fail on an error. The suffix is added as text, as `filepath.Join` would remove it. One system call finds a root that is missing, a file, or not enterable. The walk fails too if listing the root fails, or if a place would name the root, which needs a change during the scan. That covers all of FR5 for a local repository, and for `dcfh remote`.
- A root that can be entered but not listed does not matter to an update with a path, as the walk does not list it then.

### Technology Stack
Go and its standard library, as now. No new dependency.

## System Design
### Component Overview
- **The judging function** (D1): from a path and an error to "gone", or to a place. Its tests hold the case of `EACCES` for one path in a directory that can be entered, also directly below the root
- **`unreadPlaces`** (D2): `add`, `covers`, and the sorted list for the warnings
- **Walkers**: the local one adds places as it goes, the wire one adds the whole list before it sends the first path
- **`scanWriteSink`, `diffComparisonSink`**: ask `covers`
- **`repoCore.Apply`, `DiffRefs`**: turn the list into warnings
- **The printing function** in `cmd/dcfh` (D7)

### Data Flow
1. A verb makes a `ScanRun` with an empty list
2. The walk looks at each path, adds what it cannot read to the list, and sends what it sees
3. The comparison meets an old entry that the walk did not name, and asks the list
4. `update` writes the unread entry again, `status` writes nothing
5. After the scan the verb reads the list and returns the warnings, and the command prints them

## Interface Design
- `ScanRequest.WantUnread bool` (`want_unread,omitempty`), `ScanResponse.Unread []string` (`unread,omitzero`): paths below the root, with forward slashes, as in `FileMeta.Path`
- `StatusResult.Warnings []string` (`warnings,omitempty`), as in `UpdateResult`
- JSON output of `status`, `diff` and `snapshot status`: the optional key `warnings`, a list of strings

### Messages
- `could not read "in": what is there counts as unchanged`
- `the remote dcfh does not say what it could not read: such files count as deleted here. Upgrade it`
- update, as an error: `the remote dcfh does not say what it could not read; upgrade it to update this repository`
- `cannot read the root of the repository "/x": <error>`
- from a new remote side to an older caller: `could not read "in"; upgrade the calling dcfh to go on without it`
- after ten warnings: `Warning: 2 more; --json lists them all`

## Constraints
- The scan stays streamed for a local repository, and the index is written in one pass
- `find` has to be GNU, as now. `-readable`, `-executable` and `-ignore_readdir_race` are GNU tests and options of the same age as `-printf`, or close to it
- `-readable` and `-executable` ask the kernel, as the user of the ssh session. Where the kernel allows and the file server refuses, `find` fails, and so does the command
- In shell mode `find` goes through ignored directories too. An error there that `find` cannot name in a record, or a directory that is removed there during the scan, fails the command, and the ignore file does not help. Today such an error is hidden. `docs/ssh-shell-mode.md` says so
- In shell mode, and through `dcfh remote`, a directory that can be entered but not listed is unread as a whole. An update with a path below it keeps the entry and warns, where a local one can look at the file

## How the requirements are met
- FR1: D2, D3. FR2: D3, D4. FR3: D1. FR4: D7, D5 for the paths. FR5: D8, D3 for the cache file, D5 and D6 for remote sides
- FR6: D5, D6. FR7: D6 for shell mode. `dcfh remote` always knows the place, as it judges each error itself. FR8, FR9: D5
- NFR1: D2, D8. NFR2: D7. NFR3: D1. NFR4: D5, D6, D7. NFR5: D2, and D3, as the entry takes the present route through the pipeline

## Decomposition Check
No new signal (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes: local first, then ssh, within this task

## Validation
- [ ] Design review completed
- [x] Integration points verified: read in the code, and GNU `find` 4.9.0 and `sha1sum` 9.4 tried

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed, D1 to D8.

## Lessons Learned
The order of the walk already guarantees that the comparison knows an unread place in time, so nothing had to go through the channel.
