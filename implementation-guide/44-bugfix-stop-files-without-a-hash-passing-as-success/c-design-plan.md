# Stop files without a hash passing as success - Design
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Stop files without a hash passing as success.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
In short: the hasher says whether a failure belongs to the file. If it does, the file goes into the list of Task 43, and the old entry takes its place in the pipeline. If not, the hash stage fails, and with it the run.

### Existing code (from a-)
- `pkg/hash_pool.go`: changes (D1, D2, D5). It no longer drops an error
- `pkg/binary_entry_interface.go` (`needsHash`): changes (D4)
- `pkg/comparison_sink.go`: changes. The sink hands the old entry along (D2). `diffComparisonSink` stays, as it asks the list already
- `pkg/pipeline.go`, `pkg/pipeline_update.go`: change (D2). `pkg/pipeline_status.go`, `pkg/status.go` and `pkg/diff.go` stay
- `pkg/reorder_buffer.go`: stays. A dropped entry still passes through it
- `pkg/unread.go`: changes (D3). `pkg/scan_context.go`: gets the link targets (D5), and its comment on what goroutines share says so. The warnings stay as they are
- `pkg/update.go`: changes. `writeCacheOutside` leaves out live entries without a hash (FR1)
- `pkg/dupes.go`: changes. An entry without a hash is passed over, beside the check for a deleted one (FR6)
- `pkg/walker.go`: changes. `Hasher` gets a method for symlinks (D5), and the comments of `Hasher` and `Walker` say what is new in their contracts
- `pkg/walker_local.go`, `pkg/hash.go`: change (D1, D5)
- `pkg/algorithm_hash_manager.go`: stays. It is a second pool that drops errors too, but only its own tests use it. `hashSymlinkTargetToBytes`, which it calls, keeps its signature. Removing it is in the backlog (`t3VoKnf8GJSx_qPLLmn9gg`)
- `pkg/walker_wire.go`, `pkg/wire_client_shell.go`: change (D1, D5, D6)
- `pkg/wire_client.go`: changes, only the text of `WireRemoteError` (D7)
- `pkg/wire.go`, `pkg/wire_handler.go`, `pkg/wire_transport.go`: stay
- `pkg/format/entry.go`: stays. `IsHashEmpty` is the rule for "no hash"
- `cmd/dcfh/dcfh.go`: changes (D7). The help of `update`, `status`, `diff`, `snapshot` and `dupes`, and `docs/ssh-shell-mode.md`, change with it

### D1: The hasher says whose failure it is
- **Decision**: `HashOne` returns an error that wraps `errUnhashed` if the failure belongs to the file. Every other error belongs to the run, so an error that nobody has thought of fails the run.
- **Local**: the error holds a `syscall.Errno` other than `EMFILE`, `ENFILE` and `ENOMEM`. One function says so, for files and for symlinks.
- **`dcfh remote`**: the digest has `Err`.
- **Shell mode**: no line for the file, but proof that the tool ran to its end (D6). It arrives as `Err` in the digest too, so `wireHasher` has one rule for both.
- **Refused answers** (NFR4), for both: another number of digests than asked for, another path, a hash that is not hexadecimal or is all zeros. `SetHash` refuses a wrong length already.
- **Trade-offs**: `Correct` gains, and `Simple` over a second return value, which each caller would have to pass on.

### D2: The old entry takes the place of an unhashed file
- **Decision**: `PipelineEntry` gets the field `Old`. The sink sets it when it sends an entry to the hash stage, but only for `main.idx`, and only if the old entry is neither deleted nor a directory. For an unhashed file the pool puts the path into the list, and then `Old` in the place of the entry. If there is none, the entry goes on empty, and the write stage passes over it.
- **Why there**: the sequence number stays in use, so order and the reorder buffer need no change (NFR5). The old entry is written as those outside the paths of an update are, so its bytes are the same.
- **`cache.idx`** never gets an old entry: nothing in it means "as in `main.idx`", as in Task 43. So `status` and `diff main..filesystem` name nothing, without a rule of their own.
- **The change lists of `update`** are written during the comparison, before the result of the hashing is known. After the pipeline has ended, the paths of unhashed files are taken out of "added" and "modified". One that is unhashed can never be in "deleted".
- **A failure of the run**: the worker that meets it ends the pool. The pool returns that error at once, does not wait for the other workers, and leaves its output open, as after a cancel. So the entry never gets to the writer (FR5), and the reorder buffer cannot report a missing number first. If the run is being cancelled, the error is one of the cancel, and nothing is put into the list.
- **Rejected**:
  - *record the changes in the write stage*: exact at once, but the collector would then have two writers, and deletions never get there
  - *read the old entry again from `main.idx`*: a search for each unhashed file, where the sink has the entry in its hand

### D3: Unhashed files in the list of Task 43
- **Decision**: `unreadPlaces` gets a second set, for files. `covers` finds a path in it only by the path itself, and never for what lies below (FR1a). `places` gives both, sorted, so the warning, its limit and the JSON need no change (FR4).
- **Order**: the comparison of `update` and `status` asks `covers` only about an old entry that the scan did not name. The scan did name an unhashed file, and an entry below it is not covered. So it does not matter when a worker adds to the set (NFR5). `diffComparisonSink` asks after the scan has ended.
- **Trade-offs**: `Correct` over `Simple`: one set with a flag more would do, but each place that adds a directory would have to name one of three cases.

### D4: No hash is never up to date
- **Decision**: `needsHash` is true if the old entry has no hash. Both callers get it: the comparison with `main.idx`, and the search for a known hash in the cache. So `status` puts the file into `cache.idx` with its hash, and the comparison of the hashes then calls it modified (FR2).
- One small function, `hasNoHash`, asks `HashType()` and `Hash()`, which every `BinaryEntryInterface` has. `needsHash` and `writeCacheOutside` call it. `dupes` holds the raw entry and calls `IsHashEmpty`. `Hash()` gives only the first 20 bytes. A longer hash that starts with 20 zero bytes would be taken for none, which costs a needless hash and nothing else.
- **Trade-offs**: `Efficient` loses a comparison of a few bytes for each file. No system call.

### D5: Symlinks and directories of a remote side
- **Decision**: `wireWalker` puts the target of each symlink into a map in `ScanRun` before it sends the first file, as it does with the unread places. From then on the map is only read, so it needs no lock.
- **Who hashes a symlink**: `Hasher` gets the method `HashLink`, beside `HashOne`. `localHasher` reads the link, and `wireHasher` takes the target from the map and never looks at the local machine. The pool only chooses between the two methods. One function hashes a target for both.
- **A target that is not to be trusted** (FR9) is not put into the map, and a symlink that is not in the map is unhashed. That is one that is empty, or that holds the three bytes of U+FFFD and has another length than the size of the symlink. JSON puts three bytes for each bad one, so a changed target is always longer.
- **Directories** are passed over when the files are sent, after the list of unread places has been checked against them (FR8).
- **Trade-offs**: `Efficient` holds the targets until the run ends. They are in memory during the scan anyway.
- **Rejected**:
  - *the target in the entry*: each entry of each file would carry the field, and the pool would have to ask for the type behind the interface
  - *the pool looks whether there is a map*: a map that somebody forgot to make would send a remote repository back to the local links

### D6: Shell mode: proof that the tool ran
- **Decision**: the command hashes `/dev/null` as its last file: `cd <root> && sha256sum -- <paths> /dev/null`. The tool goes through its files in order, so a line for `/dev/null` says that the root could be entered, that the tool was there, and that it got to its end.
  - no such line: the request fails, with the error of ssh and stderr
  - the line is there: a file without a line has failed by itself. The exit code adds nothing, and is not judged
  - any line that is not a hash and a path that was asked for: the request fails
- **How a line is read**: the hash, then a space, then a space or `*` for the mode, then the name. Nothing else is taken off the name, apart from the escapes, as now. Today a `*` at the start of the name is taken off too, so `*x` is read as `x`. With the new rule, one such file would fail every run.
- **What was tried** with bash and dash: a file of mode 000 gives the line of `/dev/null` and exit code 1. A missing root and a missing tool give no line, with exit code 1 or 2, and 127.
- **stderr**: the runner gets a parameter for where stderr goes. The scan gives the terminal, as now. Hashing gives none, and `exec.Cmd.Output` then keeps the first and the last 32 KiB in the error. If the request fails, the last 1024 bytes go into the error. The end is what tells: a banner comes first. If it does not fail, nothing is shown (FR4). If the exit code is 0 and the line of `/dev/null` is missing, there is no error to wrap, and it says `the hash tool did not run to its end`. ssh asks for passwords on the terminal itself, not on stderr.
- **Waiting**: with stderr in a pipe, `Wait` also waits for every process that still holds the pipe, as the master of a shared ssh connection may in the background. So the command gets a `WaitDelay` of two seconds after its end. The output is judged as above then, as the line of `/dev/null` says whether it is whole.
- **Trade-offs**: `Correct` and `Simple` gain. `/dev/null` is needed on the remote side, and a login over ssh needs it already.
- **Rejected**:
  - *judge the exit code*: a missing root and an unreadable file both give 1
  - *a second command that prints a mark*: exit codes and `;` work differently in csh and fish

### D7: What the error that ends a run shows
- **Decision**: three places, each for what it knows:
  - the pool names the file with `%q`. `localHasher` takes the reason out of a `*PathError`, which repeats the raw path. `rootError` does the same today, so the two share that step. The pool does not, as a failed start of ssh is a `*PathError` too
  - text of a remote side goes through `SanitiseLabel`: that of `WireRemoteError`, and stderr of the hash tool. Newlines are escaped too
  - `main` in `cmd/dcfh` puts each line of the error through `SanitiseLabel`, for every error that nobody has thought of. Line by line, as cobra writes its suggestions for a mistyped command on lines of their own
- **Trade-offs**: `Correct` gains. In an error from elsewhere than hashing, a name with a newline can still start a new line, but not send an escape sequence.

### Technology Stack
Go and its standard library, as now. No new dependency.

## System Design
### Component Overview
- **`localHasher`, `wireHasher`**: hash one file, and say whose failure it is (D1)
- **`shellClient`**: turns the output of the tool into digests, or into a failed request (D6)
- **`hashPool`**: chooses between hash, old entry and failure (D2)
- **`scanWriteSink`**: hands the old entry along (D2)
- **`unreadPlaces`**: holds unhashed files beside unread places (D3)
- **`wireWalker`**: sends files and symlinks only, and leaves the targets of the symlinks in `ScanRun` (D5)

### Data Flow
1. The comparison sends a new or changed file to the pool, with the old entry if there is one to keep
2. The pool hashes it. The entry goes on with its hash
3. If the file cannot be read, its path goes into the list, and the old entry or nothing goes on
4. If the run cannot go on, the pool returns the error, the pipeline stops, and no index is replaced
5. After the run, `update` takes the listed files out of its change lists, and the command prints the list as warnings

## Interface Design
- `Hasher.HashOne`: same signature. Its comment says what `errUnhashed` means
- `Hasher.HashLink(sr *ScanRun, relPath string) ([]byte, uint16, error)`: new, with the same rule for errors
- `PipelineEntry.Old BinaryEntryInterface`: new
- `ScanRun.linkTargets map[string]string`: new, filled for a remote repository only
- `shellRunner`: a parameter `stderr io.Writer` more; nil puts stderr into the error
- The wire format, the index format, the options and the JSON keys do not change

### Messages
- as a warning, unchanged: `could not read "a": what is there counts as unchanged`
- as an error: `hash "a": too many open files`
- in shell mode: `hash "a": ssh shell pipeline: exit status 127: bash: line 1: sha256sum: command not found`

## Constraints
- A path with a newline still fails the scan of shell mode, so each line of the output is one file
- An older `dcfh remote` gives `Err` for each file as now, and needs no change
- An error of a remote file is only text, and is not shown. `ls` on the remote side tells more

## How the requirements are met
- FR1, FR1a: D2, D3, and `writeCacheOutside`. FR2: D4. FR3: D2, D3. FR4: D3, D6. FR5: D1, D2. FR6: `dupes`. FR7: D1, D6. FR8, FR9: D5
- NFR1: D4, D5, D6. NFR2: the help texts. NFR4: D1, D7. NFR5: D2, D3

## Decomposition Check
No new signal (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes: local first, then ssh, within this task

## Validation
- [ ] Design review completed
- [x] Integration points verified: read in the code, and the command of D6 tried with bash and dash

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed, D1 to D7, except that `pkg/wire_handler.go` changed after all.

## Lessons Learned
The design gave the error field of a remote hash a meaning without checking what the remote side puts into it.
