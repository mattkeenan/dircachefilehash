# Bound the update reorder buffer - Requirements
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Bound the update reorder buffer.

## Standing Requirements
<!-- These come first, in every task, and outrank this task's own requirements.
     Don't reword, reorder or delete them; your own go below, from FR1. A task
     may state different weighting factors, with a reason, in its own
     requirements; it does not edit this block.
     They belong to the project. To change them everywhere, edit
     .cwf/docs/conventions/standing-requirements.md, which also says how to
     apply them (existing code, goal ownership, security). Changing them here
     is reported at review as a difference from that file.
     They are the standard the work is judged against, not steps to carry out. -->
Four objectives, in order. Each is roughly 3–30× less important than the one
before; the factors cannot be measured, so treat them as fudge factors and salt
to taste. A decision says which objectives it trades against which, and roughly
by how much.
**Useful** — Is it worth having at all? Ask it of what exists, not only of what is added.
**Correct** — Does it work and give the right result? Security is part of this.
**Simple** — Is it simple to understand, and simple to use?
**Efficient** — Least code, least maintenance, least run time.

## Trade-offs
- **Useful over Efficient**: a lower and predictable memory peak is worth some update time, but only while one very long hash runs. NFR1 limits the price.
- **Correct over Efficient**: a pipeline that can hang is worse than one that uses too much memory, so FR5 and FR6 outrank the memory target.
- **Waiting is decided**: the owner chose backpressure on the scan. The two alternatives that a- lists, a compact form for unchanged entries and filling in hashes later, are closed.
- **Added scope, decided by the owner**: FR7 repairs an existing defect of `status`. Today an interrupted run counts as a success, and its partial file replaces `cache.idx`. The owner chose to fix it in this task.

## Terms
- **Waiting entry**: an entry that has its place in the write order and that the reorder buffer has not yet passed on to the writer. It may be in the buffer, in a channel, or being hashed. This is not today's `Pending()`, which counts only the entries in the buffer's map.
- **Scan**: here, the comparison stage, which gives entries their place in the order. The walk of the filesystem that feeds it has its own small channel, and stops soon after.
- **Limit**: the greatest number of waiting entries allowed.
- **Baseline**: the code at `9306db33`. **Test tree**: 500k small files, and two 24 GiB sparse files, one that sorts first and one that sorts last.

## Functional Requirements
### Core Features
- **FR1**: The number of waiting entries never exceeds the limit, whatever the size of the repository and however long a hash takes.
- **FR2**: The limit belongs to the reorder buffer. `update` and `status` both get it by using the buffer, and neither holds a rule of its own.
- **FR3**: At the limit the scan stops adding entries, changed and unchanged alike. When the buffer passes entries on, the scan starts again, without waiting until all of them are gone.
- **FR4**: While the scan waits, files already queued go on being hashed by the workers that are not busy with the long hash.
- **FR5**: A run at any limit of 1 or more finishes. No combination of changed and unchanged entries stops the pipeline for good.
- **FR6**: A run that is waiting at the limit ends promptly when it is interrupted or when a stage fails, and reports an error.
- **FR7**: An interrupted or failed pass reports an error and leaves the index that it was building as it was, whether or not the scan was waiting. `update` deletes its partial file. A pass that builds the cache keeps its partial `cache-<timestamp>.idx`, which the next run merges: this is the rule in `docs/architecture-v0.7.md`, "Completion and Error Handling". So after an interrupt, the hashes already written to that file are not lost. Those of waiting entries, and of the writer's last incomplete batch, are lost and done again. The kept file holds no entry whose hash the interrupt cut short. After a failed write the kept file does not match its checksum, and the next run skips it, as today. `update` with paths has two passes. When the second one, which refreshes the cache, is interrupted, the first has already put its `main.idx` in place. That file holds only the entries inside the given paths, as today. The next `status` brings the others back.
- **FR8**: For a run that finishes, the index and the output are the same, byte for byte, as the baseline's for the same tree, apart from what differs between two runs of the baseline.

### User Stories
- **As a** user with a large home directory **I want** `update` to stay small in memory when a disk image or a video has changed **so that** it can run beside my other programs.

## Non-Functional Requirements
### Performance (NFR1)
On the test tree, same machine and build settings, two hash workers, warm file cache, runs of the baseline and the new code taking turns. A **peak** is the kernel's maximum resident size for the process, which includes mapped index pages; the baseline figures use it too. Medians of at least three runs for memory and ten for time.
- **Memory**: updating after a change to the large file that sorts first peaks at most 64 MiB above updating after a change to the one that sorts last. Baseline: 308 against 57 MiB.
- **Time, no long hash**: a Go benchmark decides. All the work that this task adds for an unchanged entry, without disk or hashing, costs at most 100 ns for each entry, medians of ten runs each. The times of whole updates with nothing changed are reported beside it: in tasks 34.3 and 34.4 they varied too much between runs to decide anything.
- **Time, one long hash**: with the large file that sorts first changed, an update takes at most the baseline's time plus the time of an update with nothing changed. The rest of a stopped scan has to run after the hash, so a percentage would only test the size of the file.
- **Time, worst case**: with many smaller changed files behind the large one, the time lost is measured and reported. It is not bounded here, because it follows from the wait itself.

### Usability (NFR2)
- No new option or message. The user has nothing to set.

### Maintainability (NFR3)
- The rule for the limit can be tested without running a pipeline.

### Security (NFR4)
- No new input, file or permission. The content of a scanned tree can no longer make an update's memory grow with the number of files behind a slow one.

### Reliability (NFR5)
- No busy-waiting.
- A run that finishes normally leaves no goroutine of the pipeline behind. After an interrupt or a failure, none is left in a wait that this task adds or changes. The hash pool's rule stays: it gives up on a worker that is stuck in a read.
- The race detector reports nothing.

## Constraints
- Entries are written in path order, and the index format and its atomic replacement stay as they are.
- No new dependency.

## Out of Scope
- The other memory items in the backlog: streaming `cache.idx`, the `--json` peak, and the garbage collector's setting.
- The memory of a first update. FR1 limits the part of it that is waiting entries.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: no
- [ ] **People**: no
- [ ] **Complexity**: no, one concern
- [ ] **Risk**: no
- [ ] **Independence**: no

## Acceptance Criteria
- [x] AC1 (FR1): with the first hash held, the highest number of waiting entries seen equals the limit and never passes it
- [x] AC2 (FR2, NFR3): `update` and `status` both stop at the limit in a test, neither pipeline's code names a limit, and the buffer's own tests cover the rule without a pipeline
- [x] AC3 (FR3): the scan goes on after the first entries are passed on, before the rest are
- [x] AC4 (FR4): with two workers, the first hash held and the scan stopped, the other queued files are hashed
- [x] AC5 (FR5): runs with a limit of 1, of the channel size and of one more than that each finish within 30 seconds, for three mixes: only the oldest entry needs hashing, only the oldest does not, and both kinds in turn
- [x] AC6 (FR6): an interrupt and a failed write, each while the scan waits, end `update` and `status` within 5 seconds with an error
- [x] AC7 (FR7): after an interrupt while the scan waits, an interrupt at another moment, and a failed write, `main.idx` and `cache.idx` are unchanged. When `status` is interrupted after at least one batch is written, the partial file loads and is not empty, and the next `status` does not hash its files again and gives the same result as without the interrupt. When a hash is interrupted midway, every entry in the partial file has its correct hash. A test that interrupts the `dcfh status` command itself sees it exit with an error and leave `cache.idx` unchanged. `update` with paths, interrupted in its second pass, leaves the first pass's `main.idx`, and the next `status` gives the same result as without the interrupt
- [x] AC8 (FR8): index and output compare equal with the baseline's, for runs of `update` and `status` in which the scan stopped at the limit and started again
- [x] AC9 (NFR1): the memory and time targets are met, and the worst case is reported
- [x] AC10 (NFR5): the existing tests and the new ones pass under the race detector, and the number of goroutines returns to its starting value after a normal run, an interrupted one and a failed one, with the hash held by something that ends on cancellation. Two existing tests expect the defect that FR7 repairs, and change: the `status` half of `TestStreamingInterruption`, and the "status with signal" case in `cmd/dcfh/signal_test.go`. That case is skipped today, so it is no evidence; AC7's test of the command is

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All requirements are met; AC1 to AC10 pass in g-.

## Lessons Learned
NFR1 and AC9 name one long hash. Several, far apart, needed a target of their own.
