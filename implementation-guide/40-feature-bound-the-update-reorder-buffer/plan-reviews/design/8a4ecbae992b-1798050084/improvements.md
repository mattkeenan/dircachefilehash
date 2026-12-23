<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: design   Task: 40
     Window start: 8a4ecbae992b6fb06788fc306bad9190a87cec69   Run key: 8a4ecbae992b-1798050084
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- step-back: yes — all three findings are small corrections to round 1's fixes, and none questions the limit, the total or the wait; reversal: none
- improvements-1: applied — minor; the pool reads the buffer size once before it starts workers, so its worker-error channel goes and no condition is added (Simple)

**Inputs read.**
- In full: the c- plan, the a- and b- plans (both prior files, declared written), my lens's requirements report, my round-1 report and the changeset.
- Not opened: the eight `plan_source_history` files. I read current source instead, and no finding rests on history.
- Source read in full: `reorder_buffer.go`, `comparison_sink.go`, `pipeline.go`, `pipeline_update.go`, `pipeline_status.go`, `hash_pool.go`, `iterator_sorted_refs.go`, `status.go`.
- Source read in part: `index.go` (page dropping), `hash.go` (`getHashBufferSize`), `hwang_lin.go` (searched for its `OnComplete` calls).
- I ran no tests or measurements. The plan's nanosecond, millisecond and megabyte figures are its own claims.

**Round 1.** All three findings are applied in the current text: `nextSeqNum` is the only passed-on counter (D2), the limit is fixed (D4), and the check replaces the last flush (D5).

**Premise.** It is still sound. `pending` in `Run` has no bound, and one `Reserve` in the shared sink is the smallest place that covers both pipelines.

**Weighed, and no change proposed**
- **Counting semaphore (D2):** it is about five lines shorter, but D5 needs both counts, so it would need a counter as well. The running total should stay.
- **The limit as a constructor parameter instead of a package variable (D4):** both pipelines would then have to name it, against FR2. The variable is better.
- **Cancel check in `refreshFsScanCache` instead of `RunStatusPipeline` (D6):** the same size, but the exported function would still report success on a cancel.
- **D7:** it changes one argument of an existing call and is needed when a run has many long hashes. It earns its place.
- **Removals:** I found no caller of `Pending()` and only one of `emitPipelineEntry` in `pkg/` or `cmd/`, so both cuts are right.

## Findings

1. **The hash pool can lose its worker-error path, instead of gaining a condition**
   - **Where:** D5, "A hash pool whose worker failed no longer closes its output", and its trade-off "one condition in the pool".
   - **What is wrong:** D5 adds a rule to handle a failed worker. Apart from cancellation, a worker can fail in only one way: `getHashBufferSize()` at the top of `worker` returns an error. That call parses one configuration value, the same for every worker, before any entry is read. Failed hashes are already non-fatal. So the condition would guard a start-up error that need not occur inside a worker.
   - **What to do:** read the buffer size once at the top of `hashPool.Run`, before any worker starts. On error, return it with the output left open, and pass the size to the workers. The hash stage then records the real cause and cancels the run, which is what D5 wants. Workers can then end only on closed input or on cancellation, so `errCh` and the loop that drains it can go. When the workers are done, `Run` closes the output and returns `ctx.Err()`. A gap that the buffer sees after a cancel is already ignored, because the stages record errors only while the context is live.
   - **Trade-off:** the diff in `hash_pool.go` touches a few more lines than one condition would, but the result is shorter and has one failure path fewer. If a worker later gains a fatal error of its own, the error channel would have to come back. I see no such error planned.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: The design is close to minimal; the one cut left is in the hash pool, where the only non-cancellation worker error is a configuration value that can be read once before the workers start, which removes the worker-error channel instead of adding a condition for when to leave the output open.
```