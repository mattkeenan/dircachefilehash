<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 40
     Window start: 9306db3390bdee54976e0735f9d1759d8ba146d0   Run key: 9306db3390bd-1798051943
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — important; TC-1 and TC-3 run in a synctest bubble and wait until Run is blocked on the writer. With the total raised before the send, the test now fails.
- best-practice-2: applied — minor; The wait for the walk also watches the context, and reports an interrupt, never the end.
- best-practice-3: applied — minor; The branch is gone. The test counts as skipped in f-.

# Best-practice review: task 40, implementation-exec

## What I checked

I read the whole changeset and checked it against the code as it stands: `reorder_buffer.go`, `hash_pool.go`, `iterator_filesystem.go`, `pipeline_update.go`, `hwang_lin.go`, the walkers and the tests.

**Sources read in depth**
- `golang-best-practice`: concurrency (requirements, design, patterns, fundamentals), context, error handling, testing, performance requirements, coding best practices.
- `software-design-best-practice`: simplicity, interfaces, existing-systems, validation, decisions, abstraction.
- `requirements-best-practice`: quality-criteria, precision.
- `agentic-saas-…`: go, testing, process and documentation conventions, pitfalls.

**Listed but not read.** I listed every source directory, and all were accessible. I judged these inapplicable to a Go pipeline change and did not read their files:
- postgres, perl, claude-code and its explainers, product-development;
- the remaining files of the four directories above, such as API design, web and LLM conventions.

This was read-only. I ran no tests, so finding 1 rests on reading the code.

## Where the change follows the sources

- **Backpressure.** An internal producer that can safely slow down is blocked, not shed (`concurrency-design.md`, "Choosing Backpressure Mechanism"). Every send in the sink now also watches the context.
- **Total and signal instead of a semaphore.** The buffered-channel semaphore is the sources' stock pattern. The design records the alternative, the measurements and the trade-off, as `decisions.md` asks. A typed atomic for one counter matches `concurrency-fundamentals-implementation.md`.
- **Errors.** The caller's context error is returned. The pool's start-up error is wrapped with `%w`, and is no longer hidden behind a missing-entry error.
- **Removal.** `Pending`, the `HasNext` override, `scanComplete`, `nextScanned`, `errCh` and `emitPipelineEntry` go in the same change that replaces them.
- **Goroutine leaks** are tested by count, with polling instead of a fixed sleep.

**Divergences I looked at and do not raise**
- `scanWriteSink` stores a context in a struct, which `context-implementation.md` and `concurrency-design.md` say never to do. The comparison callbacks carry no context, the package's iterators already do the same, and the design records the reason. `existing-systems.md` supports matching that pattern.
- Tests compare with `err != context.Canceled` instead of `errors.Is`. `.golangci.yml` allows this in tests by a stated project decision.

## Findings

1. **The unit test for the exact limit can pass when the limit is broken**

   In `TestReorderBufferLimit` (`./pkg/reorder_buffer_test.go`, lines 277-286), the test starts `Run` in a goroutine and puts three entries into a buffered channel. It then does a non-blocking check that the fourth `Reserve` has not returned. Nothing makes `Run` handle those entries before the check.

   Suppose `flush` raised `nextSeqNum` before the send to the writer, which is the defect that design decision D3 exists to prevent. The check would usually run too early to see it, and every later step of the test would still pass. The other tests do not cover this order either: in TC-6 the oldest entry's hash is held, so `flush` passes nothing on.

   - **Sources:** `agentic-saas-…/testing-conventions.md`, "Watch Every New Guard Fail Against Broken Code Before Trusting It", which singles out negative assertions; `golang-best-practice/…/testing-implementation.md`, "Make tests deterministic" and its `testing/synctest` section.
   - **Fix:** run this test in a `synctest.Test` bubble and call `synctest.Wait()` after the three sends, before the check. `Run` is then certainly blocked on the writer. The toolchain (go1.27.5) has the package, and this test uses only channels, so it suits it. In TC-1 and TC-3 this would also replace the search for `Reserve` in the runtime's stack text (`scanParked`). The pipeline tests do real file I/O, which that source lists as a poor fit for `synctest`, so they would keep the helper.
   - Then move the `Add` before the send once, and see the test fail.

   Grade: Correct, important

2. **The new wait for the walk to return ignores cancellation, and depends on a rule that `Walker` does not state**

   `getNextScannedFile` (`./pkg/iterator_filesystem.go`, line 107) does a bare `<-ufsi.walkDone`. It is safe with today's two production walkers, because each closes the channel in its first or outermost deferred call. The `Walker` comment in `./pkg/walker.go` requires closing the channel, but does not say that `Walk` must then return at once. A later walker that cleans up after the close, for example by waiting for an ssh process, would hang the scan, and an interrupt would not end it. The task plan also says that every wait this task adds ends on cancellation.

   - **Sources:** `golang-best-practice/…/context-implementation.md`, "Respect cancellation promptly"; `concurrency-requirements.md`, on explicit exit strategies; `software-design-best-practice/…/interfaces.md`, "Comment an Interface With What It Does".
   - **Fix:** use a `select` on `walkDone` and `ufsi.ctx.Done()`, returning the same interrupted error as the branch below it. This is still safe for D8, because it reports an error and never the end. The smaller alternative is one sentence in the `Walker` comment.

   Grade: Correct, minor

3. **The rewritten signal test keeps a branch that no case can reach**

   In `TestSignalHandlingTiming` (`./cmd/dcfh/signal_test.go`, lines 301-305), the new code keeps `if tc.signalDelay <= 0` with its "main.idx not found" error. All three remaining cases have a positive delay. The whole function is also skipped on its first line, so the rewritten checks have not run.

   - **Sources:** `software-design-best-practice/…/simplicity.md`, "The Best Part Is No Part"; `golang-best-practice/…/coding-best-practices.md`, "favour removal over abstraction".
   - **Fix:** drop the inner `if`, and check the file only when `os.Stat` succeeds. This loses nothing today; a future case without a signal would need the check again. Whether to keep the skipped function at all is outside this task's plan.
   - When recording results, count this test as skipped, not passed (`testing-conventions.md`, "Never record 'no failures' as the result").

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the unit test for the exact entry limit checks too early to catch the counter being raised before the write; also a new wait for the directory walk that ignores cancellation, and an unreachable branch in a skipped signal test
```