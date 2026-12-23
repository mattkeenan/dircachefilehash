<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: design   Task: 40
     Window start: 6b6d0b805e44f2b7a333521d8c4e834e997c058e   Run key: 6b6d0b805e44-1798049880
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — important; the same change as robustness-1 (Correct)
- best-practice-2: applied — minor; a pool with a failed worker leaves its output open, so the hash stage's error is recorded first (Correct)
- best-practice-3: applied — minor; D2 now gives the 22 ms and the other reasons; the owner can still choose the semaphore at the design review (Simple)

I reviewed the design plan and the last requirements fixes in this round's changeset. The design follows the applicable best practices on the main points. Three points need action, two of them on the end-of-run check (D5).

**What I read**
- Go sources, under `~/analysis/golang-best-practice/best-practice-analysis/`:
  - in full: `concurrency-requirements.md`, `concurrency-design.md`, `context-implementation.md`, `error-handling-requirements.md`, `error-handling-design.md`, `performance-requirements.md`, `performance-design.md`
  - in part: `concurrency-fundamentals-implementation.md`, `concurrency-patterns-implementation.md`
- Design sources, under `~/analysis/software-design-best-practice/best-practice-analysis/`: `decisions.md`, `interfaces.md`, `simplicity.md`, `validation.md`
- Code, to check the plan's claims:
  - in full: `pkg/reorder_buffer.go`, `pkg/comparison_sink.go`, `pkg/pipeline_update.go`, `pkg/pipeline_status.go`, `pkg/hash_pool.go`, `pkg/iterator_sorted_refs.go`, `pkg/hwang_lin.go`, `pkg/status.go`
  - in part: `pkg/index.go`, `pkg/index_loading.go`, `docs/ARCHITECTURE.md`, `docs/architecture-v0.7.md`

**What I did not read**
- No read failed.
- I did not open the claude-code, postgres, perl, product-development and agentic-saas sources. I judged them not applicable by subject.
- I listed the requirements sources but did not reopen them this round.
- I did not open the source-history files, because the current source answered my questions.
- I ran no code. The timing figures below are the plan's own.

**What holds**
- Blocking the producer is the recommended form of backpressure for an internal goroutine that can safely slow down.
- One atomic for one counter, written before the signal, is sound with a single waiter. Every wait has a stated exit.
- The decisions record alternatives, trade-offs and measurements, as `decisions.md` asks.
- `Pending()` has no caller, and `emitPipelineEntry` has only one, as the plan says.
- D6 matches the existing failure path in `refreshFsScanCache`, and the loader does merge timestamped cache files.
- Keeping the context as a sink field goes against "Never store context in structs" (`concurrency-design.md`). The plan says so in effect and gives its reason: the callbacks carry no context, and this package's iterators already do it. The sink lives for one run, so I raise no finding.
- The requirements fixes resolve both of my lens's points from the requirements phase: the skipped signal test, and the limit on which hashes survive an interrupt.

## Findings

1. **D5's check misses a missing entry when nothing is waiting behind it**

   D5 says a number that never arrives "is a defect that must show". It relies on `Validate()`, which only tests whether the pending map is non-empty. If the missing entry is the last one, or everything after it is missing too, the map is empty. `Run` then returns nil, and the index is written without those entries and reported as a success. This matters most for `status`, where almost every entry goes through the hash workers.
   - Source: `error-handling-requirements.md`, "Anti-Pattern 3: Swallowing Errors"; `validation.md`, "Trace the Highest-Priority Scenarios Through the Design".
   - Fix: when both inputs are closed, compare the number reserved with the number passed on, and return an error if they differ. This is still one comparison, and the buffer now holds both numbers. Reading `reserved` there is race-free, because the sink closes the channels after its last `Reserve`, and the buffer has seen them closed. The Data Models line "used by the comparison goroutine only" then needs that exception. `Validate()` can take the new rule, or go if only tests would call it. Add a test in which the last number never arrives.

   Grade: Correct, important

2. **D5 can hide the real cause of a hash-stage failure**

   Both pipelines return `errs[0]`, the first error recorded. When its workers fail, `hashPool.Run` closes its output before it returns the error. The caller records that error only after `Run` returns. If the scan has already finished, the reorder buffer can see both inputs closed, find the gap and record D5's error first.

   A small tree with an invalid `hash_buffer` setting could do this, since every worker then fails in `getHashBufferSize`. The user might see "reorder buffer has N unflushed entries" instead of the setting that is wrong. Today the buffer reports nothing here, so D5 introduces the race, and finding 1's fix would make it more likely.
   - Source: `error-handling-requirements.md`, "Anti-Pattern 4: Generic Errors Without Context"; `error-handling-design.md`, "Error Collection Strategy" (fail fast returns the first error, so the first must be the cause).
   - Fix: in `pkg/hash_pool.go`, which D6 already changes, leave the output open when a worker failed. The recorded error cancels the run, and that ends the buffer. The pool's cancellation branch already works this way. State this in D5 or D6, and test that the hash stage's error is the one reported.

   Grade: Correct, minor

3. **D2 chooses a hand-made limiter over the standard Go semaphore for a saving too small to notice**

   The buffered-channel semaphore is the documented Go pattern for this, and the plan says it is about five lines shorter. By the plan's own figures it costs 75 ns per entry against 30 ns, and both are inside the 100 ns allowed. The difference is 45 ns, or about 22 ms on the 500k-file test tree. The standing requirements rank `Simple` above `Efficient`, and D2 trades the other way.

   The semaphore also needs no wake-up argument, no re-check loop and no atomic. In its favour, the chosen form leaves more room under the 100 ns target, and finding 1's check needs both counts, which a semaphore would not supply by itself.
   - Source: `concurrency-patterns-implementation.md`, "Semaphore Pattern"; `performance-requirements.md`, "When Performance Doesn't Matter" and "Performance vs Readability Trade-offs".
   - Fix: the owner proposed the chosen form, so this is the owner's decision. Put the 22 ms figure in D2 so that it can be confirmed or changed at the design review. If it stays, record the margin under the target as the reason.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the end-of-run gap check only looks for entries still held, so a missing last entry still reports success; that check can also race ahead of a hash worker's error and hide the real cause; and the hand-made limiter saves only about 22 ms per 500k files over a standard channel semaphore
```