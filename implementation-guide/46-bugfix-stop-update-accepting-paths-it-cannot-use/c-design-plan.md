# Stop update accepting paths it cannot use - Design
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Stop update accepting paths it cannot use.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `cmd/dcfh/update.go`: changes. It turns its arguments into paths below the root before it calls the library, and its help changes
- `cmd/dcfh/dupes.go`: stays. It can take over the new function later (backlog, `gEcHm-UwKFRy_fkOmvWRjA`)
- `pkg/update.go`: changes. It keeps all paths for the check, also when one of them is the root
- `pkg/walker_wire.go`: changes. It makes the check for ssh repositories
- found since a-: `pkg/scan.go` makes the check for local ones, and `ScanRun` carries the paths there. `pkg/iterator_sorted_refs.go` changes in its comment only, which asks for a sorted index: it gives the entries as they are stored, and a caller that needs them in path order has to check `Index.Sorted`

### D1: The command reads the current directory, the library does not
- **Decision**: a function in `cmd/dcfh/common.go` takes the root and the arguments. For a local repository it joins each relative argument to the real path of the current directory, and makes the result relative to the real path of the root. It passes on unchanged: absolute arguments, the empty one, and all arguments of an ssh repository. It looks up the current directory and the real path of the root only if there is a relative argument. If one of them cannot be found out, or the path cannot be made relative to the root, it fails with the reason, and quotes the root if that is at fault; it never falls back to a path that is not resolved. A path that leads outside stays one that begins with `..`; the library refuses it.
- **Rationale**: a caller of the library, such as a server, has no meaningful current directory (FR6). The rule for what is outside keeps its one place, `normaliseUpdatePaths`.
- **Trade-offs**: a refusal names `../x` as seen from the root, not as typed. That is what b- asks for in FR3, and spares a way back to the typed text (`Simple` over convenience, small). The command keeps the typed arguments for its own output.

### D2: The walk makes the check
- **Decision**: `runUpdateCollecting` gives the paths, less the root itself, to `ScanRun`. Each kind of walk looks them up when it first can, and before it sends a file: the local one after it has checked the root, the remote one when it has the reply, before `takeTooLong` drops long names from it. `status` and `dupes` give no paths, so nothing is looked up for them.
- **Rationale**: only the walk knows what is on disk on an ssh repository, and only from the one reply. Nothing is hashed before the first file is sent, and a walk that fails already leaves `main.idx` and `cache.idx` alone and removes the temporary file. With the check at the same point for local repositories there is one path through the code.
- **Rejected**: a check before the scan for local repositories only. The error would come a little earlier, but there would be two places and two orders of events. Also rejected: to ask the remote side for each path, which takes more requests, and fails on old remote programs.
- **Trade-offs**: an ssh run fails only after the remote scan (`Simple` over `Efficient`, small: it needs the scan anyway).

### D3: One function decides, and each walk brings its own lookup
- **Decision**: a function on `MetaStore` takes the paths and a lookup "is it on disk". Paths that are not on disk are looked for in `main.idx`: one pass with `newSortedRefsIterator`, less the entries marked as deleted, with `hasPathPrefix` as everywhere else. It stops when all are found. If all are on disk, `main.idx` is not touched, so a damaged one does no harm (NFR5).
- **Lookup, local**: `os.Lstat` below the root; not on disk only if `isGone` says so.
- **Lookup, ssh**: a binary search in the reply for the path, and for the first name below it; or `unreadPlaces.covers`. The reply is checked for order before.
- **Index**: `loadIndexShared`, which hands out the index that the run has loaded already. If it does not load, the error says "failed to load main index", as elsewhere, and quotes the path that needed it. `loadMainIndexShared` would say so by itself, but it writes a field of `MetaStore` without a lock, and the check runs in the goroutine of the walk.
- **Iterator**: it reads paths of 256 bytes and more in full, which another way to read an entry does not, gives back the memory of the pages behind it, and stops if the run is cancelled. It takes the entries as they are stored, so the index need not be sorted.
- **Trade-offs**: the pass costs the number of missing paths times the number of entries, in the worst case. The comparison does the same for each path today, so it is at most as much again (`Simple` over `Efficient`, small). A binary search would need a second way for an index that is not sorted.

### D4: The error comes without the names of the stages
- **Decision**: an error of the check, be it the refusal or an index that does not load, has a type of its own, not exported. `runUpdateCollecting` finds it in the error of the pipeline and returns it alone. The refusal quotes the first path that names nothing, and says that `main.idx` has no entry for it and that it is not on disk, or that the scan of the remote side did not find it.
- **Rationale**: without this the user reads "update interrupted: comparison stage: …" before the reason. `updateWarningError` is carried in the same way.
- **Trade-offs**: one small type (`Simple` to use over `Efficient`, small). Several wrong paths are reported one at a time, as paths outside the repository are.

## System Design
### Component Overview
- **Command**: arguments → paths below the root; output with the arguments as typed, escaped in verbose output with `SanitiseLabel`
- **`normaliseUpdatePaths`**: refuses what is outside, cleans the rest, and no longer drops the other paths if one is the root
- **`runUpdateCollecting`**: gives the paths to `ScanRun`; if one is the root, it updates everything
- **Walks**: call the check with their lookup
- **Check**: lookup, then `main.idx`, then the refusal

### Data Flow
1. `dcfh update a.txt nothere` in `in/` → `in/a.txt`, `in/nothere` → cleaned, noted in `ScanRun`
2. The walk starts → lookup → `in/nothere` is not on disk → `main.idx` has no entry → the walk returns the refusal, no file is sent
3. The pipeline stops, the temporary file is removed → the refusal is returned

### Where the cases of b- end
| Case | Local | ssh |
|---|---|---|
| on disk, also a FIFO, ignored, or behind a symlink | lookup | FIFO, ignored and behind a symlink: only by `main.idx` |
| gone from disk, has an entry | `main.idx` | `main.idx` |
| cannot be read | lookup: no answer that it is gone | `covers` |
| name too long | lookup: no answer that it is gone | refused |
| `main.idx` damaged, all on disk, root given | works | works |
| `main.idx` damaged, one not on disk | fails: the index does not load, needed for that path | the same |
| `main.idx` damaged, without the root | refused before the scan, as now | the same |

## Interface Design
- `ApplyRequest.Paths`: the same form; its comment says that a path that names nothing is an error
- `ScanRun`: one new field, not exported. The comment at `Walker` says that a walker has to make the check
- The index format, the wire format and the options stay

## Constraints
- As in b-. A missing `main.idx` is created empty before the walk, as now; FR4 allows it

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Validation
- [x] Both walks, the pipeline and the loader read for what happens when a walk fails before its first file
- [ ] Design review completed

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed: the command turns relative paths into paths from the root, and the walk checks the names before it hashes

## Lessons Learned
None
