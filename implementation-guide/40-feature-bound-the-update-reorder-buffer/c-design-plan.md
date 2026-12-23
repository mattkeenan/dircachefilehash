# Bound the update reorder buffer - Design
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Bound the update reorder buffer.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `pkg/reorder_buffer.go`: changes — it gains the limit and gives out the sequence numbers. `Pending()` goes, because nothing calls it. `Validate()` gets a stronger rule, and `Run` ends with it (D5).
- `pkg/comparison_sink.go`: changes — the sink asks the buffer for a place instead of counting, and its sends end on cancellation. `emitPipelineEntry` has one caller left, so it is folded into it.
- `pkg/pipeline_update.go`: changes — the buffer is made before the stages start, so that the sink can hold it.
- `pkg/pipeline_status.go`: changes — the same, and an interrupted run returns its error (D6).
- Tests: change — the two that b- AC10 names, and the buffer's own.

Not named in a-:
- `pkg/hash_pool.go`: changes in two places (D5, D6).
- `pkg/iterator_sorted_refs.go`: changes in one place (D7).
- `pkg/iterator_filesystem.go`: changes in one place (D8).
- `docs/ARCHITECTURE.md` and `pkg/doc.go`: their descriptions of the pipeline gain the limit.

### D1: The buffer owns the limit, and the scan waits in it
- **Decision**: a new method `Reserve(ctx)` on the reorder buffer. It waits until fewer entries than the limit are waiting, then returns the next sequence number. The sink calls it for every entry, changed or not, before it sends the entry to a channel.
- **Rationale**: both pipelines use the sink and the buffer, so both get the limit and neither knows of it (FR2). Giving out the number and taking the place are one act, so no entry can have a number without a place.
- **Rejected**: the buffer stops reading its input at the limit. If it stopped reading both channels, the entry it needs could be stuck in one of them. If it stopped reading only the unchanged ones, changed entries would have no limit, and `status` sends almost nothing else.
- **Trade-offs**: `Useful` over `Efficient`: part of the scan now runs after a long hash (NFR1).

### D2: A running total and a wake-up signal
- **Decision**: the buffer already counts the entries it has passed on: that is its `nextSeqNum`. This becomes atomic, and goes up after the send to the writer instead of before it. The number of waiting entries is the next number to give out minus this total. After it passes an entry on, the buffer first updates the total, then sends to a wake-up channel that holds one signal, without ever blocking. A scan with no room waits for the signal, then checks the total again, in a loop.
- **Rationale**: it is exact, because entries in channels and in the hash pool are counted. The buffer never blocks on the scan. No wake-up is lost: the total is set before the signal, and a signal that nobody has read yet stays in the channel. An old signal only causes one more check.
- **Against a counting semaphore**: a buffered channel with one slot for each entry is about five lines shorter. Measured outside the project, where an entry's way through a channel costs 36 ns today: the total adds 6 ns, the semaphore 51 ns. A send that also watches the context adds 24 ns to either. That is 30 ns against 75 ns, of the 100 ns that NFR1 allows: a difference of about 22 ms for 500k entries. So speed alone would not decide it. The total also leaves room under the target, it uses a counter that is there already, and D5 needs both counts, which a semaphore does not have.
- **Trade-offs**: `Efficient` and `Correct` (D5) over `Simple`, slightly. The owner proposed this form, and can still choose the semaphore at the design review.

### D3: The total is updated for each entry, inside the flush
- **Decision**: the update and the signal come right after each entry is sent to the writer.
- **Rationale**: when a long hash ends, one flush can pass on as many entries as the limit. Updating only at the end of the flush would keep the scan idle all that time (FR3). Updating before the send would count an entry that the buffer still holds as passed on (FR1).
- **Trade-offs**: `Correct` over `Efficient`, within the 30 ns of D2.

### D4: The limit counts entries, and is fixed
- **Decision**: 65,536 entries. It is a package variable next to the buffer that only tests assign, like the ones in `pkg/io_seam.go`. The constructor reads it once, before the stages start, so tests can run whole pipelines at a small limit. Another value is tried only if a target of NFR1 is missed.
- **Rationale**: an unchanged entry takes the same memory whatever its path, because it refers to the mapped index. A changed one also holds its path, at most 4 KiB. At the measured 0.5 kB for each entry the limit is about 32 MiB, half of what NFR1 allows.
- **Rejected**: measuring several sizes. Neither time target depends on the limit, so the smallest would always win. A limit in bytes needs a size for each entry and protects only against very many very long paths. An option gives users something to set that they cannot judge (NFR2).
- **Trade-offs**: `Simple` over `Efficient`: with every path at its greatest length, all of them changed, the limit is about 280 MiB.

### D5: A gap at the end of a run is an error
- **Decision**: when both inputs are closed, `Run` compares the numbers given out with the total passed on, and returns an error if they differ. This is `Validate()`'s new rule. It replaces the flush at the end of `Run`, which never has anything to send. The hash pool reads its buffer size once, before it starts any worker. If that fails, it returns the error with its output left open, and the error cancels the run. That was the only way a worker could fail, apart from cancellation, so the pool's error channel goes.
- **Rationale**: today such a run would write an index without those entries and report success. The new numbers come from the buffer, so a number that never arrives is a defect that must show. Today's `Validate()` only looks for entries that are held back, so it would miss a gap at the very end. The change to the pool keeps the buffer from seeing the gap, and reporting it, before the real cause is recorded.
- **Trade-offs**: `Correct`, at the cost of one comparison for each run; the pool gets shorter.

### D6: An interrupted `status` fails, and keeps only sound entries
- **Decision, the error**: `RunStatusPipeline` returns the context's error when no stage reported anything, as `performPipelineScan` already does for `update`. The caller then takes its existing failure path: it does not replace `cache.idx`, and it leaves the timestamped file for the next run to merge. That covers `status`, `diff` against the filesystem, and the second pass of `update` with paths, which all share the caller.
- **Decision, the entries**: a hash worker checks the context after each hash and, when it is cancelled, ends without passing the entry on.
- **Rationale**: a hash that is cut short counts as a failed hash, and a failed hash does not stop the run: the entry goes on with an empty hash. After a cancel, the worker's choice between ending and sending is random, and so are those of the stages behind it. The kept file could then hold an entry with no hash, and later runs would trust it, because they compare only size, owner, mode and times.
- **After a failed write**: the kept file does not match its checksum, and the next run skips it. That is today's behaviour. It is safe, and the next run that succeeds removes the file.
- **`update` with paths, interrupted in its second pass**: the first pass's `main.idx` holds only the entries inside the paths, and the old `cache.idx` lies over it, together with the partial file. Until the next `status` succeeds, `dupes` can show older entries. `status` repairs this, because it compares `main.idx` alone with the files. `update` repairs it too. The exception, for both, is a file that the old cache marks as deleted and that exists again: `update` leaves it out, and so does `status` when its metadata has not changed. That is another existing defect in the backlog, and it needs no interrupt. That the first pass drops the other entries is existing behaviour, and is in the backlog.
- **What is lost**: the hashes of waiting entries and of the writer's last incomplete batch, as FR7 says. Saving them would need a file with gaps in its order.
- **Trade-offs**: `Correct`, at the cost of two checks.

### D7: Pages that late writes bring back are dropped again
- **Decision**: when the streaming reader of `main.idx` drops pages, it drops everything behind it, instead of only the part since its last drop. How often it drops stays the same, once every 8 MiB.
- **Rationale**: entries that waited are written after the reader has gone past and dropped their pages, so the write brings those pages back. The limit bounds that for one long hash, but many of them in one run would add up to the whole index.
- **Trade-offs**: `Useful` over `Efficient`, by nothing that could be measured: one pass over a 416 MiB mapping took 26 ms either way.

### D8: A walk that ended early is never read as a complete one
- **Decision**: when the walk's channel is closed, the iterator waits until the walk has returned, and then reports its error, or the end if there is none. The separate flag that says the walk is complete goes, and with it the iterator's own `HasNext`, which reads the flag and throws away the entry that it finds. Nothing but tests calls it, and the shared base method serves them.
- **Rationale**: every walker closes the channel before it returns its error. Today the iterator can look in between, see no error, and report the end. The comparison then takes every file that is left for deleted. After an interrupt, those false deletions can reach the partial file that `status` keeps (D6), and a later `update` leaves the files out of `main.idx`. The same can happen without an interrupt, when a local or remote walk fails. The flag has a race of its own: the walk can put its last entries in the channel and set the flag between two looks of the iterator, which then drops those entries.
- **Trade-offs**: `Correct`, and less code. The wait is short, because closing the channel is the walker's last act.

## System Design
### Component Overview
- **Sink** (comparison stage): decides what an entry is, reserves a place, sends it on.
- **Reorder buffer**: gives out places and numbers, holds the limit, puts entries in order, reports how many it has passed on.
- **Hash pool**: fills in hashes as today, with the changes of D5 and D6.
- **Writer**: unchanged.

### Data Flow
1. The sink calls `Reserve` and gets a number, or waits.
2. The entry goes to the hash pool or straight to the buffer.
3. The buffer passes entries on in order. For each: send to the writer, update the total, signal.
4. A waiting scan wakes, finds room, and goes on.

### Why it cannot deadlock
Take the oldest entry that has not been passed on, while the scan waits for room.
- It has been sent: the scan sends each entry before it asks for the next place.
- The buffer always reads both of its inputs, except while it hands an entry to the writer. The writer always takes the next entry, or fails, which cancels the run.
- So the entry is on its way through a channel or a hash worker, and every worker sends its entry on, also when the hash fails. It arrives, the total goes up, and the scan wakes.
- With a limit of 1 this still holds, because the argument needs only that one entry.

When a run is cancelled, every wait in the scan ends: `Reserve` and both sends watch the context. Today the sends do not, so a scan that waits on a full channel could stay there after the buffer has gone.

## Interface Design
```
newReorderBuffer(output) *reorderBuffer
(rb) Reserve(ctx) (seq uint64, err error)   // comparison goroutine only
(rb) Run(ctx, bypassCh, hashedCh) error     // as now, plus D5
```
The sink's constructor takes the context and the buffer in addition to what it takes now. It keeps the context as a field, as the iterators in this package do, because the comparison callbacks carry none. All of this is internal to the package.

### Data Models
- `limit`: set once, before the stages start.
- `reserved`: the next number to give out. Used by the comparison goroutine, and read by the buffer once both inputs are closed, which comes after the last `Reserve`.
- `nextSeqNum`: exists already, now atomic. It is the total passed on; written by the buffer's goroutine, read by the scan.
- `room`: a channel that holds one signal.

## Constraints
- No busy-waiting: the scan sleeps on the signal or the context.
- The index format, the order of entries and the replacement by rename do not change.
- A walk that is stuck on a slow filesystem after an interrupt is existing behaviour, and stays.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: no
- [ ] **People**: no
- [ ] **Complexity**: no; the limit, and the small repair of `status`
- [ ] **Risk**: no
- [ ] **Independence**: no

## Validation
- [x] Design review completed
- [x] The owner has reviewed the design, before any code is written
- [x] Every wait has a stated way to end

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
D1 to D8 are built as designed.

## Lessons Learned
The limit also bounds how far apart two long hashes can overlap, which no decision mentions.
