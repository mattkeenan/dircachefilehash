# Stop a long path making main.idx unloadable - Implementation Plan
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
- **Template Version**: 2.2

## Goal
Implement Stop a long path making main.idx unloadable following the approved design and requirements.

## Trade-offs
- **Spends / buys**: buys `Correct` (every file that can be opened is recorded, and nothing is written that cannot be loaded) and `Simple` (one limit in place of five, and about 90 lines of unused code less). Spends one more step in the walk of a remote tree
- **Expected size**: 120
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/format/entry.go` - `MaxPathLen`, `MaxEntrySize`, the assertion of both; `validateLayout` and the deferred `recover` go
- `pkg/temp_index_writer.go` - the check in `WriteSerialised`; `WriteIoVecBatch` goes
- `pkg/walker_wire.go` - long names in a scan reply
- `pkg/wire_client.go` - a long file name with U+FFFD
- `pkg/fix_validated_entry.go`, `pkg/fix_entry_workflow.go`, `pkg/recovery.go` - their own limits go

### Supporting Changes
- `pkg/skiplist.go` - the four methods without a caller go, and the two imports that only they use
- `pkg/index.go` - three comments
- `docs/ARCHITECTURE.md` - "and vectorio integration" goes from the line on `pkg/skiplist.go`
- `pkg/format/entry_test.go`, `pkg/walker_wire_test.go`, `pkg/update_paths_test.go` - present tests that change, see Steps 2 to 4
- `pkg/long_path_test.go` - new, all other tests of this task

- **Deletes**: validateLayout, WriteIoVecBatch, ToIovecSlice, ToContextIovecSlice, ToNotContextIovecSlice, CallbackToIovecSlice, MaxPathLength

Hits of that search which stay: `CLAUDE.md` (the owner's file, reported to them), `docs/architecture-v0.7.md` (historical), `BACKLOG.md` and `CHANGELOG.md` (about earlier tasks).

## Implementation Steps
### Step 1: See the fault
- [ ] Write the tests of e- that need no new name, and see them fail for the reason that a- gives. `dcfh-before` in the scratch directory of the task is the tool as it was; keep an index that it writes at 3952 bytes there too, for AC7

### Step 2: One limit (D1, D3, D4)
- [ ] `pkg/format/entry.go`: `MaxPathLen = 4095` and `MaxEntrySize = 4240`, both untyped. Two more lines in the block of assertions: the size of `Entry`, `MaxPathLen` and 1 make `MaxEntrySize`, and it is a multiple of 8. The comment says where 4095 comes from: Linux counts the NUL byte in its limit of 4096
- [ ] Remove `validateLayout`, and in `ValidateEntry` its call and the deferred function. The comment of `calculatePathLength` stays true. In the same step `TestEntry_PathLength_MatchesRelativePath` loses the block that calls `validateLayout`, and the comment that explains it
- [ ] `NewValidatedEntry`: remove the check for 4000
- [ ] `trySkipToNextEntry`: both comparisons with 4096 become `<= format.MaxEntrySize`
- [ ] `ValidationConfig`: remove `MaxPathLength`, the line that sets it, and its check in `validateEntryLogical`

### Step 3: The writer (D2)
- [ ] `WriteSerialised`: before the header is written, go through the batch. For an entry with `len(data) > format.MaxEntrySize` return an error of the form `path %q is too long for the index: %d bytes, at most %d`. The path is `data[format.MinEntrySize():]` without the NUL bytes at its end, and the two numbers are its length and `format.MaxPathLen`
- [ ] `TestLongestNameLoads`: the writer refuses the entry that is a byte too long. For the loader, `clearClean(layHeaderBytes(1))` and the bytes of an entry make a file. With the longest path it has to load; with one byte more the error has to be the one about the size
- [ ] Remove `WriteIoVecBatch`, the four methods in `pkg/skiplist.go`, and the imports `syscall` and `unsafe` there. The comments in `pkg/index.go` name `WriteSerialised`

### Step 4: Replies from a remote side (D5)
- [ ] `checkReplyName`: remove the case for the length. The comment of `checkScanReply` no longer says that a name fits into an entry. In `TestCheckScanReply`, "too long" is accepted
- [ ] `Walk`: after `addReplyUnread`, a new function `takeTooLong(unread, files, paths)` returns the files without those whose path is longer than `format.MaxPathLen`. It adds each of these that is not a directory and lies inside the paths to the unread places, with `placeNotSeen`
- [ ] `WireClient.ScanMetadata`: a listed file, not a directory, with a path longer than `format.MaxPathLen` that holds U+FFFD is refused with `badReplyName`. The comment of the function gives the reason
- [ ] `parseFindOutput` and the scan on the remote side need no change: shell mode names long paths as they are, and `dcfh remote` reports what it cannot open as unread

### Step 5: Tests
- [ ] `longestName()` goes, its two users take `format.MaxPathLen`
- [ ] A new fuzz test of a scan reply, through `checkScanReply`, `addReplyUnread` and `takeTooLong`: if they accept a reply, every file that is left and is no directory fits into an entry, and every one that was taken out, lies inside the paths and is no directory is an unread place. Its seeds are accepted replies with paths of 4095 and 4096 bytes, as a file and as a directory with a file below it, inside and outside the paths. See it fail once with a `takeTooLong` that returns its input
- [ ] New tests as in e-. Trees with paths over 4095 bytes are made with `unix.Mkdirat` and `unix.Openat`, one step at a time. `os.RemoveAll`, which `t.TempDir` uses, also goes step by step, so it can remove them

### Step 6: Validation
- [ ] `make lint`, `go test -race ./...`, and the new fuzz test, `FuzzParseFindOutput` and `FuzzParseFindOutputRaw` for 30 seconds each
- [ ] `repro.sh` from the scratch directory with the new tool, at 3951, 3952 and the longest path
- [ ] The search of AC10

## Code Changes
None that need more than the steps say.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
Nothing of the design is left out. If something has to be, the owner decides.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All six steps done. 62 production lines added and about 150 removed

## Lessons Learned
The size of a removal has to be counted, not guessed
