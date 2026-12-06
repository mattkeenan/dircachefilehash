# Re-measure idle heap after streaming merge - Requirements
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1

## Goal
Find out how much of the remaining peak memory of `dcfh update` and `dcfh status` is freed Go heap not yet given back to the OS, so that Task 34 milestone 5 is built only if it pays for itself. Also attribute the largest remaining peak (status, 10 % changed), and re-check milestone 6 from the same data.

**Baseline**: 34.3 NFT-1, medians of 3, on the Task 33 corpus (2,245,322 entries; `main.idx` = 569,792,080 B = 543.4 MiB). Kernel max RSS from `getrusage`, without the profiler:

| run shape | peak RSS |
|---|---|
| fresh update | 24.4 MiB |
| incremental update (10 % changed) | 161.9 MiB |
| status, clean | 175.6 MiB |
| status, 10 % changed | 407.2 MiB |

The idle heap has not been measured since Task 33, which found 0.6–0.75 GB at the incremental peak. That was before 34.3 removed the skiplists that produced it.

## Functional Requirements
### Core Features
- **FR1 Peak breakdown**: for each of the four run shapes, the peak is split using the Task 33 attribution model (`33-.../c-design-plan.md`, "Attribution Model"):
  - (a) Go heap in use;
  - (b) Go heap idle and not returned to the OS (`HeapIdle − HeapReleased`);
  - (c) resident pages of the index mappings;
  - (d) runtime and other, including non-index file pages.

  The parts must account for ≥ 95 % of the sampled RSS at that moment. A run that falls short is reported with the gap; it does not count towards FR3.
- **FR2 Valid peak**:
  - **Peak caught**: the sampled peak RSS is within 5 % of the kernel high-water mark.
  - **Breakdown from the peak**: it comes from the peak sample or the one next to it. A missing runtime sample there invalidates the run.
  - **Sampling the right process**: the profiling endpoint is confirmed to belong to the measured process.
  - **Retries**: an invalid run is repeated. After 3 invalid runs of a shape, the sample rate is raised once. If that still fails, the shape is recorded as a limitation and is not counted.
- **FR3 Milestone 5 decision**: the rule is fixed here, before measuring.
  - **Close** milestone 5 if (b) at the peak is ≤ 0.1× `main.idx` (54.3 MiB) in every valid run.
  - Otherwise, apply FR4.
- **FR4 Runtime-setting trial** (only if FR3 does not close): a bounded set of settings that need no code change. These are `GOGC=50`, the point Task 33 measured, and one memory limit, each run against the unset run on all four shapes.
  - **Recommend a code change** only if a setting:
    - cuts peak RSS by ≥ 10 % on the shape where (b) exceeded the threshold;
    - does not raise peak RSS on any shape;
    - keeps median wall time within +5 % of the unset run on every shape.
  - **Inconclusive**: if the unset run's wall-time range is wider than 5 %, the result is marked inconclusive. Further runs may be added.
  - **GC thrashing**: a run that thrashes GC counts as a failure, not as a discard.
- **FR5 Status attribution**: for status at 10 % changed, name the allocation sites that together account for ≥ 80 % of `inuse_space` in the heap profile nearest the peak.
  - If 80 % is not reached, report the coverage achieved and the reason.
- **FR6 Milestone 6 re-check**:
  - First, from the code at the baseline commit, state whether the update, status and diff entry points can reach a skiplist built from a loaded index.
  - Then use the profiles to confirm this and to size the heap taken by keys.
  - Recommend close, defer or keep. The recommendation covers the remaining skiplist users (cache load, `openRefSkiplist` refs, dcfhfind, dupes) as well as update and status.
- **FR7 Outcome recorded**:
  - Findings and both decisions are in this task's workflow files.
  - BACKLOG reflects them. "Return freed heap to the OS between update phases" and "Zero-copy skiplist keys for mmap-backed entries" are each closed, re-scoped or re-prioritised. Any new contributor worth fixing gets its own item.
  - The parent plan's milestone-to-subtask mapping says whether 34.5 and 34.6 are still needed, or are closed by this task. The parent plan is changed through its workflow skill.

### User Stories
- **As** the dcfh maintainer **I want** to know whether idle heap still costs measurable RSS after 34.3 **so that** I build release-to-OS code only if the saving is real.
- **As** a dcfh user with a large tree **I want** status at 10 % changed to use less memory **so that** it runs comfortably alongside other work; FR5 shows where that memory goes.

## Non-Functional Requirements
### Performance (NFR1)
- No product performance requirement; this task changes no product code.
- **Profiler overhead**: compare the kernel max RSS of the profiled runs with the baseline table. If the difference is more than 10 % on a shape, run that shape unprofiled to tell profiler overhead apart from drift, and state the overhead beside every figure it affects.

### Usability (NFR2)
- Every figure is given in MiB and as a multiple of `main.idx`.
- The commands used are recorded, so that a later re-measure can repeat them.

### Maintainability (NFR3)
- **Comparable with 34.3 NFT-1**:
  - the same corpus and the four run shapes;
  - at least 3 interleaved runs per shape;
  - the median and range reported.
- **Same starting state as 34.3 NFT-1** for every run:
  - incremental update and status at 10 % start from the pre-mutation index;
  - status clean starts from the index after a fresh update of the mutated tree;
  - the meta directory is restored before each run.
- **Rebuilt corpus**: if the corpus has to be regenerated, use the Task 33 generator parameters. The result must match 2,245,322 entries and a 569,792,080 B `main.idx`, or the comparison with 34.3 is void.
- **Worst run decides**: the FR3 decision uses the worst valid run, not the median.

### Security (NFR4)
- **Disposable corpus only**: runs touch only the copy at `/var/tmp/dcfh-t33`, never real data. The harness refuses any target outside that path.
- **Existing profiler only**: profiling uses the existing opt-in `DCFH_PPROF` endpoint, which listens on localhost only. No new listener or product code is added.
- **Aggregates only**: only aggregate figures enter the repository. These stay in the scratchpad or under `/var/tmp`:
  - raw heap profiles;
  - harness CSV/JSON;
  - run output;
  - command-line captures;
  - goroutine dumps;
  - path lists.

### Reliability (NFR5)
- The Task 33 directory, including its tools, is left unchanged. That task's audit trail stays intact. Any harness adaptation lives under this task's directory or the scratchpad.

## Constraints
- A change recommended by FR4 becomes a BACKLOG item or a later subtask; it does not ship from this task.
- Measurement uses the binary built at the baseline commit (`d51a0f33`).
- Status still hashes and writes `cache.idx`. The status shapes measure that real work and must not be swapped for a read-only proxy.

## Decomposition Check
- [ ] **Time**: no (≈ 0.5 day)
- [ ] **People**: no
- [ ] **Complexity**: no; one measurement set with two decisions read from it
- [ ] **Risk**: no
- [ ] **Independence**: no; FR5 and FR6 reuse the FR1 profiles

0 signals triggered.

## Acceptance Criteria
- [ ] AC1: FR1 breakdowns exist for all four run shapes, each from at least 3 valid runs (FR2), or the shape is recorded as a limitation.
- [ ] AC2: The milestone 5 decision is recorded and follows the FR3 rule. If milestone 5 is not closed, the FR4 figures support the recommendation.
- [ ] AC3: Status at 10 % changed is attributed per FR5, with the coverage achieved.
- [ ] AC4: The milestone 6 recommendation is recorded with its code-path finding and supporting figure (FR6).
- [ ] AC5: BACKLOG and the parent plan are updated per FR7, and `backlog-manager validate` passes.
- [ ] AC6: `git diff d51a0f33 --stat` lists only files under this task's directory, the parent plan, `BACKLOG.md` and `CHANGELOG.md` (NFR4, NFR5).

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 34.4
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
FR1–FR7 met. FR2 holds for two of four shapes; fresh and status10 are recorded limitations. FR4's wall-time criterion could not be decided because unset-run spread exceeds 5 %.

## Lessons Learned
- A ±5 % wall-time criterion needs a baseline whose own spread is below 5 %; check that before fixing the rule.
