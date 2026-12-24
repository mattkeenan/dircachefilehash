# Stop update dropping files from main.idx - Design
**Task**: 42 (bugfix)

## Task Reference
- **Tracker ID**: internal-42
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/42-stop-update-dropping-files-from-mainidx
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Stop update dropping files from main.idx.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
In short: `update` scans once, limited to the paths, and compares the result with `main.idx` alone. The comparison knows the paths too: outside them it writes the old entry again, as nothing there was looked at. The cache supplies hashes, and is written again without its entries inside the paths.

Revised with b-, as the owner decided. The first version scanned the whole tree twice.

### Existing code (from a-)
- `pkg/comparison_sink.go`: changes. It gets the paths and applies the rule. Trades nothing: this is where each entry's fate is decided already. The comments on the canonical policy and on `hashLookup` change with it, and so does the one on `newScanWriteSink`, which speaks of a second scan
- `pkg/update.go`: changes. It reads the path arguments once, loads the cache once, stops laying it over `main.idx`, and writes the new cache in place of the second scan
- `pkg/pipeline_update.go`: changes. It passes the paths and the cache on to the comparison
- `pkg/scan.go`: changes, and gets shorter. The walk always starts at the root, and queues only what can matter for the paths. The conversion of its path arguments, `deduplicatePaths` and `isPathUnder` go
- tests that expect the present behaviour: change where b- contradicts them, or where they call removed code

Not named in a-:
- `pkg/walker_wire.go`: changes. It sends no paths, and gets the check of the reply. `pkg/walker.go`, `pkg/walker_local.go` and `pkg/iterator_filesystem.go` stay, and pass the paths on as now
- `pkg/wire_client_shell.go`: changes. The `find` command no longer takes paths, so none can be read as an expression there
- `pkg/wire_handler.go`, `pkg/wire.go`: stay. `ScanRequest.Paths` is part of the protocol, and older clients send it
- `pkg/pipeline_status.go`: stays. `status` gets FR4 through the comparison they share with `update`
- `pkg/status.go`: changes. The renaming of the cache becomes a function of its own (D6), without a change for `status`. `refreshFsScanCache` is then called by the `fs-scan` view only
- `pkg/index_loading.go`: `overlayCache` is folded into `mainCacheIterator`, the only production caller that is left. The tests that rebuild the old left side of `update` with it get the new one
- `cmd/dcfh/update.go`: the help text changes, and the comment on when the tree is not shown
- `pkg/repo_local.go`: changes only in the name of the type that carries a warning (D6)
- `pkg/format/entry.go`: gets a constant for the largest entry, 4096 bytes, next to `BESizeFromPathLen`. The loader (`pkg/index.go`) and D5 use it, and so do the other places that refuse a larger entry with a bare number: `pkg/format/entry.go`, `codec.go` and `transcode.go`, and `pkg/recovery.go`. The value stays the same. The two tests for `< 4096` in `pkg/fix_entry_workflow.go` mean something else, and stay
- `CLAUDE.md` (two lines, "Hwang-Lin against the existing main+cache merge") change, as they give the merged comparison as the rule. `docs/ARCHITECTURE.md` gains a sentence on it, and says that an update with a path writes `cache.idx` too, by copying (index table and section 8). `docs/architecture-v0.7.md` is historical, and stays

### D1: One walk from the root, limited to the paths
- **Decision**: the local walk starts at the root. A directory that only leads to a path is not listed: the walk queues the next part of each path below it, by name, and each name once. A directory inside a path is listed, as now. Without paths that is every directory.
- **Rationale**: FR3 defines the right answer inside a path as what a whole scan gives there. A walk from the root meets every directory above the path, so the present code applies its rules for symlinks, ignored directories and `.dcfh` to them. The queue is sorted already, so several paths come out in index order, and repeated ones once. NFR1 and NFR5 follow too: nothing beside the way to a path is touched, a dead mount below the root included.
- Not listing matters for `Correct` as well. The walk ignores a directory that cannot be listed (`B2zncaxt_na-alnrACpvZQ`). A parent that can be entered but not listed would then make every entry inside the path look deleted, which does not happen today.
- **Trade-offs**: `Efficient` and `Simple` gain. `Correct` holds because the comparison knows the paths as well (D3): what the walk leaves out is never taken for deleted. Two places use the paths, with the same reading (D4) and the same test for "inside". `runUpdatePipeline` makes the scan from the paths that it gives to the sink, so that one argument feeds both. A limited walk with a sink that knows no paths would drop everything outside.
- A file may lie where a path expects a directory, as with `c.txt/x`. The walk then sends `c.txt`, which leads to the path but is outside, and the comparison keeps the old entry.
- **Remote**: `wireWalker` asks for the whole tree, once, and the comparison selects. `dcfh remote` fails on a start path that does not exist, and an update of a removed directory needs one. Shell mode could start `find` further down, but the two would then get different requests.
- **Rejected**:
  - *start the walk at each path, as now*: it needs its own checks of everything above the path, and its own sorting and removal of repeated paths. It saves nothing but a `stat` of each directory above the path
  - *scan the whole tree and select afterwards*: the first version of this design. Its cost grows with the tree, not with the path
  - *one whole scan that renews the cache first*: the same cost, and it hashes changes that nobody asked for

### D2: Compare with `main.idx` alone, and use the cache for hashes
- **Decision**: the left side of the comparison is `main.idx`. The cache goes to the sink as `hashLookup`, as `status` does it. A cache that does not load counts as empty (FR9).
- **Rationale**: deletion marks then never stand in for an entry of `main.idx`, so FR4 holds without a rule for merging. An entry outside the paths can only come from `main.idx`, so FR1 holds too. The change list becomes the difference from the old `main.idx` (FR5).
- **Trade-offs**: `Simple` gains, as `update` and `status` now work the same way. `Efficient` is even: a changed file with a cached hash takes one lookup, and no hashing.
- **Rejected**: *keep the merged view and treat deletion marks in it as gaps*, as an overlay filesystem does. It fixes the recreated file, but outside the paths the cached changes would still have to be told apart from the entries of `main.idx`

### D3: What the comparison does
| Old `main.idx` | Scan | Inside the paths | Outside |
|---|---|---|---|
| has it | has it, same metadata | old entry | old entry |
| has it | has it, other metadata | scanned entry, modified | old entry |
| has it | not there | left out, deleted | old entry |
| not there | has it | scanned entry, added | left out |

On a local repository the scan has next to nothing outside, so the third row decides there. The others matter for a remote reply.

- Only the inside column is recorded in the change list. `status` always works in the inside column, with its own rule for what it writes.
- An entry in the cache that is marked as deleted is no source for a hash: the file is hashed, or its entry in `main.idx` is used. This covers `status` as well.
- An old entry that carries a deletion mark counts as not there. A sound `main.idx` holds none.

### D4: One reading of the path arguments
- **Decision**: one function turns the arguments into clean paths relative to the repository, or an error. `runUpdateCollecting` calls it before anything is scanned. An argument that names the root gives an empty list, which means the whole repository and takes the route without paths.
- **Rationale**: it needs no list of special cases. An absolute path is made relative to the root with `filepath.Rel`, and `filepath.IsLocal` then refuses an empty path, and one that leads out, by text (FR7). For an ssh repository the root is the path part of its address.
- **Trade-offs**: `Simple` gains. A user who types an absolute path through a symlink above the repository is refused, and told the root.
- Every argument is checked, also after one that names the root: `. ../x` is an error.
- `normaliseDupePaths` in `cmd/dcfh/dupes.go` does a similar job for `dupes`, and stays separate. It reads a path from the current directory, accepts an empty one, stops at the first that names the root, and knows no ssh address. The new function uses its error text, `path %q is outside repository %q`. `ParseRepoURI` gives the path part of an address.

### D5: Check a remote reply once, before it is used
- **Decision**: `wireWalker.Walk` checks the whole list before it sends the first entry on. Each name must be a clean local path other than `.`, hold no NUL byte, fit into an index entry, and be greater than the one before.
- **Fit**: `BESizeFromPathLen` of the name is within the limit that the loader applies, 4096 bytes. Nothing that writes an index checks this, so one longer name would make the whole `main.idx` unloadable. A NUL byte at the end is cut off on reading, so two names would become one. A real remote path of about 3950 bytes or more therefore fails the command. A local scan still accepts one (`h8dKO4dp-oUROShDLHEEww`)
- **Rationale**: both kinds of remote side go through this function, for `update` and for `status`. One comparison covers order and repeats. Shell mode has sorted its list by then.
- **Trade-offs**: `Correct` gains for one walk over a list that is in memory anyway. An honest `dcfh remote` can fail the check too (see Constraints).
- `shellClient.ScanMetadata` answers a request that names paths with an error. Ignoring them silently would give a wrong answer to a future caller, and passing them to `find` is the danger that NFR4 names.

### D6: Carry the cache over
- **Decision**: after `main.idx` is replaced, an update with a path writes the entries of the loaded cache that lie outside the paths to a new file, and renames it to `cache.idx`. The timestamped files are removed afterwards, as `status` does it.
- **Writing**: `ForEachRef` goes through the loaded cache, `EntrySerialiser` copies each entry that stays, and one call of `TempIndexWriter.WriteSerialised` writes them, as it splits long writes itself. So there is no third copy of the loop in `runWriteStage`. The copies take as much memory as the cache outside the paths, which is small as a rule. `CallbackToIovecSlice` is not used, as it writes from mapped memory past the serialiser.
- **Renaming**: the rename and the removal come out of `finaliseStatusCache` into a function that returns the error. `finaliseStatusCache` calls it and treats an error as now, and this step reports it.
- **Rationale**: outside the paths neither `main.idx` nor the disk was looked at, so the old difference between them still holds. Inside them `main.idx` is now what the scan saw, so there is no difference. FR9 follows without a scan.
- The cache is loaded once, before the scan, with the timestamped files laid over it. That matters: `promoteMainIndex` deletes those files. The loaded entries stay readable, as their mappings live until the `MetaStore` is closed.
- **Failures**: an error while writing or renaming removes the new file and is reported. So does an interrupt: `ForEachRef` watches the context, and it is asked once more before the rename. `cache.idx` is then the old one, whose entries inside the paths are out of date until the next `status` or `update`. Neither of those trusts it for more than hashes, so both are right. `dupes` is not, until then: that is as now when the second pass fails.
- **Retained index**: if `main.idx` cannot be replaced, the update returns before this step, as now, and the cache stays.
- **Cache that does not load**: it counts as empty, so the new file replaces it. The update then succeeds with a warning in `UpdateResult.Warnings`, which reaches `--json` too. It travels as the retained index does, in the same type: `indexRetainedError` becomes `updateWarningError`, an error that means "the update succeeded, but warn", with the totals and the cause. The path of the retained file moves into its message. `Apply` and `runUpdate` keep their one branch each. Only an update with a path returns it for a dropped cache. As with any warning, the interactive tree is not shown, as it would cover the message.
- **Trade-offs**: `Efficient` gains the whole second scan and its hashing. `Useful` loses a little: changes outside the paths that came after the last `status` are not in the cache. The owner accepts that.
- **Rejected**:
  - *remove `cache.idx`*, as an update without a path does: it loses the hashes made outside the paths, and `dupes` forgets those changes
  - *leave it as it is*: its entries inside the paths would hide the new `main.idx` from `dupes`

### Technology Stack
Go and its standard library, as now. No new dependency.

## System Design
### Component Overview
- **Path reading** (new, `pkg/update.go`): arguments in, clean relative paths or an error out
- **Walkers**: send files in path order. The local one is limited to the paths. The remote one asks for everything and checks the reply
- **`scanWriteSink`**: knows the paths, and applies the table in D3. No paths means that everything is inside
- **`performPipelineScan`**: takes the loaded cache, and passes it and the paths to `runUpdatePipeline`
- **Cache writer** (new, `pkg/update.go`): writes the cache without its entries inside the paths
- **Hash, reorder and write stages**: unchanged

### Data Flow
1. `runUpdateCollecting` reads the arguments: an error, no paths, or a list of paths
2. The cache is loaded. The walker sends what is inside the paths, or a remote side everything. `main.idx` is streamed next to it
3. The sink decides for each path by the table, and sends the entry on: to be hashed, or as it is
4. The new index is written, and replaces `main.idx` in one step
5. Without paths, `cache.idx` is removed. With paths, it is written again from the loaded one

## Interface Design
Nothing changes for callers of the library, on the wire, or in the index format. Inside `pkg`:
- `runUpdatePipeline` makes the scan itself, and takes no iterator for it
- `Walker.Walk` and `NewFilesystemScanIterator` keep `paths`, which are now clean and relative to the root. A walker may send more than was asked for, and never less
- `runUpdatePipeline` takes the paths and the cache. `performPipelineScan` takes the cache as well. `runUpdatePipeline` sets the paths as a field of the sink, so `newScanWriteSink` and its other callers stay as they are
- whether an entry is inside is asked with `hasPathPrefix`, which exists and means "at or below". No paths means inside

### Messages
- a dropped cache: names the file and the cause, and says that the next `status` makes it again
- a refused argument: names the argument and the root of the repository
- a bad remote reply: names the offending entry, quoted, as the remote side chose its text. If the name holds U+FFFD, the message adds that the remote tree probably has names which are not valid UTF-8, and that shell mode can read them

## Constraints
- An older remote program must work: it gets a request without paths, which `status` has always sent
- `dcfh remote` sends names as JSON, which replaces each byte that is not valid UTF-8 with U+FFFD. Two such names can become the same, or change their order, and then every `update` and `status` of that tree fails. Until now they ran, and recorded such names wrongly. Failing is right, as `main.idx` cannot hold two entries under one name. Shell mode is not affected. The cure is in the backlog (`3n3TljbguIxB0dq4x2DH7Q`)
- A damaged `cache.idx` still fails `status`, until an update clears it. That is in the backlog (`XK8Bw8u6nd47nP2fkkePxA`)
- Memory: `main.idx` is still streamed. The cache is loaded as a skiplist, as now
- Over ssh, a scan that stalls or fails outside the paths still stops an update with a path, before `main.idx` is replaced. Two cases need no fault: `dcfh remote` fails when a file vanishes while it scans, and running the update again cures that. Shell mode fails on a name with a tab or a line break, until the file is renamed or `dcfh remote` is used. The update reported an error in both cases before this task too
- On a file system that ignores case, a path that is typed in another case, as `IN` for `in`, is found under the typed name, and its files get a second entry. That is as now, and an update without a path cures it. Listing the directories above would prevent it, but would bring back the parent that cannot be listed (D1)

## How the requirements are met
- FR1, FR2: D2 and D3, outside column
- FR3: D1 and D3. FR4: D2 and D3, for `status` too. FR5: D2
- FR6, FR7: D4. FR8: help text. FR9: D6
- NFR1: D2 for hashing, D1 for the walk, D6 for the one scan. NFR4: D1 and D5. NFR5: D1 for the order and for faults elsewhere, D3 as each path occurs once, D6 for a failure after the replacement

## Decomposition Check
No new signal (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes, without gain

## Validation
- [ ] Design review completed
- [x] Integration points verified, by reading the code

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed: one walk limited to the paths, a comparison that knows them, and a cache carried over without a scan.

## Lessons Learned
The limited walk starts at the root, so whatever judges a directory now judges the root too. The design did not follow that through to `--ignore`.
