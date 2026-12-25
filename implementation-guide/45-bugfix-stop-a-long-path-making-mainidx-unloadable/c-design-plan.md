# Stop a long path making main.idx unloadable - Design
**Task**: 45 (bugfix)

## Task Reference
- **Tracker ID**: internal-45
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/45-stop-a-long-path-making-mainidx-unloadable
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Stop a long path making main.idx unloadable.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `pkg/format` (the limit): changes. The size of an entry follows from a new constant for the longest path
- `pkg/entry_serialiser.go`: stays. The check goes into the writer below it, see D2
- `pkg/fix_entry_workflow.go`: changes, its two copies of the number become the constant
- found since a-: `pkg/fix_validated_entry.go` (4000) and `MaxPathLength` in `pkg/recovery.go` go, see D3; `ValidateEntry`, `pkg/walker_wire.go` and `pkg/wire_client.go` change

### D1: Raise the limit to the longest path that Linux opens
- **Decision**: `MaxPathLen` is 4095, and `MaxEntrySize` is the fixed part of an entry, `MaxPathLen` and the NUL byte: 4240. Both are plain numbers in `pkg/format`, without a type as now. An assertion next to the present ones for the layout stops the build if 4240 is not that sum, or not a multiple of 8.
- **Rationale**: a local scan passes whole paths to the system, so it never sees a file with a longer one. The files that made an index unloadable become ordinary files, and an index that was written with them loads.
- **Rejected**: to skip the file with a warning. It needs a rule for `status`, and leaves out a file that can be hashed. No limit at all: the size field of a damaged entry would then be trusted.
- **Trade-offs**: an older `dcfh` cannot load an index with such a file, as today (`Useful`, small). The constant is a number, and not `unix.PathMax`: what an index may hold should not depend on the machine that builds the program (`Correct` over `Simple`, small).

### D2: Check in the writer, not in the serialiser
- **Decision**: `TempIndexWriter.WriteSerialised` refuses an entry of more than `MaxEntrySize` bytes, before it writes any of the batch. It judges the length of the bytes that it was given. The error quotes the path, which it cuts from the bytes behind the fixed part, without the NUL bytes at the end. It does not call `RelativePath`, which panics above 65535; `dcfhfix` can append such a path.
- **Decision**: `WriteIoVecBatch`, the only other way to write entries, goes. It has no caller. The four methods in `pkg/skiplist.go` that make its argument have none either, and go too. Three comments in `pkg/index.go` then name `WriteSerialised`, and `docs/ARCHITECTURE.md` no longer speaks of vectored writes from the skip list. `CLAUDE.md` has the same words, and names `validateLayout`; it holds the owner's instructions, so the owner is told and it stays as it is.
- **Rationale**: `update`, `status` and `dcfhfix` all write through this function, and all of them already remove the temporary file, or leave `main.idx` alone, when it fails. The serialiser has three branches, and tests call it by itself.
- **Trade-offs**: `WriteIoVecBatch` is exported, so its removal can break another program; the changelog names it (`Simple` over compatibility, small). The helper that tests use to write an index can no longer write one that is too large. The test of the loader puts such a file together from a header without the clean flag, for which no checksum is compared, and the bytes of the entry.

### D3: One limit, so the other checks go
- **Decision**: remove the check for 4000 bytes in `NewValidatedEntry`, and `MaxPathLength` from `ValidationConfig` with its check. `NewSafeEntry` and `validateEntryStructure` check the size of the entry just before them.
- **Trade-offs**: `MaxPathLength` is an exported field, so a program that sets it no longer compiles. Nothing in this repository does, and no command uses the group of functions it belongs to, whose removal is in the backlog (`OW8XC_xV8eqit-8O0H_s3g`). `Simple` over compatibility, small; the changelog names it.
- `ValidationConfig` can switch the structural checks off. No code does. Without them the length is unchecked, which is what that setting says.

### D4: `ValidateEntry` returns what is wrong
- **Decision**: `validateLayout` goes, and with it the deferred `recover`. `ValidateEntry` already checks the size, and `validateEntryChaining`, which runs before it at both places that call it, the address. The third check compared the offset of a field with itself.
- **Trade-offs**: none for loading, which does not change. `ValidateEntry` called by itself now refuses a wrong size. The present test loses its part for `validateLayout`; it calls `ValidateEntry` on the same entry anyway.

### D5: Long names from a remote side become unread places
- **Decision**: `checkReplyName` loses the case for the length, so all its other checks apply to long names too. After `addReplyUnread`, `Walk` takes all names over `MaxPathLen` out of the reply in one step, and adds those of files inside the paths of the update to the unread places. The later loops stay as they are.
- **Decision**: `WireClient.ScanMetadata`, which refuses unread places with U+FFFD, also refuses such files if they are too long. Shell mode has a client of its own, so it is not affected.
- **Rationale**: places have to be known before the first file is sent. `addReplyUnread` still sees the long names, so it can refuse one that is listed and unread. The rules of Task 43 do the rest: warning, JSON, limit of ten lines, old entries.
- **Trade-offs**: `Correct` over `Simple`, by one step in `Walk` and one condition. The alternative, to go on refusing the reply, leaves the fault in place on ssh repositories.

## System Design
### Every place that judges the size or the length
| Place | Now | Then |
|---|---|---|
| `format.MaxEntrySize` | 4096 | 4240, checked against `MaxPathLen` |
| `ValidateEntry`, with `validateLayout` | `MaxEntrySize` twice, error lost | `MaxEntrySize` once, error returned |
| `NewSafeEntry`, `TranscodeLegacyIndex` | `MaxEntrySize` | the same |
| `validateEntryChaining` in `pkg/index.go` | `MaxEntrySize` | the same |
| `validateEntryStructure` | `MaxEntrySize` | the same |
| `validateEntryLogical` | path of 4096 | no check |
| `NewValidatedEntry` | path of 4000 | no check |
| `trySkipToNextEntry`, twice | below 4096 | up to `MaxEntrySize` |
| `checkReplyName` | `MaxEntrySize` | no check; `Walk` uses `MaxPathLen` |
| `RelativePath` | 65535 | the same, guards memory |
| `WriteSerialised` | none | `MaxEntrySize` |

An old format has a smaller fixed part, so an entry of 4240 bytes there can hold a path of up to 4103 bytes. No scan can have written one that is longer than 4095. The loader refuses it after the conversion, and `dcfhfix` when it writes.

### Data Flow
1. Local: a path up to 4095 bytes in all is scanned, hashed and written as any other. A longer one fails in `lstat` and is an unread place already.
2. ssh: reply → names checked → places noted → long names taken out and noted → the other files sent on → as local.
3. `dcfhfix`: entries read → changed → `WriteSerialised` refuses one that is too large → temporary file removed, index as it was.

## Interface Design
- New: `format.MaxPathLen`
- Changed: `format.MaxEntrySize` is 4240, still without a type
- Removed: `ValidationConfig.MaxPathLength`, `TempIndexWriter.WriteIoVecBatch`, and four methods of the unexported `skiplistWrapper`
- The index format, its version, the wire format, options and messages stay

## Constraints
- As in b-

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Validation
- [x] The fault, and the number at which it starts, tried with the built tool
- [x] Every check of a size or a length found by a search for the numbers and for the constant
- [ ] Design review completed

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed: one limit, one check in the writer, and one function for long names in a reply

## Lessons Learned
A limit that is copied into five places is not one limit. Tying the number to the struct size in a build-time assertion keeps it one
