<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation   Task: 40
     Window start: beba5436a29ad83b3ba20254428d4c3100584c10   Run key: beba5436a29a-1798050323
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; same fix as improvements-1 (Simple)
- best-practice-2: applied — minor; the command test is run by name at the end of its step, and skipped tests are counted in the last one (Correct)
- best-practice-3: applied — minor; each test for a repaired defect must first be seen to fail, and the one for empty hashes works at the pool, with repeats (Correct)

## What I checked

I reviewed the implementation plan (d-) against c-, b-, the changeset and the current code: `reorder_buffer.go`, `comparison_sink.go`, `hash_pool.go`, both pipelines, `hwang_lin.go`, `iterator_sorted_refs.go`, `signal_test.go` and `TestStreamingInterruption`.

**Sources read**
- `golang-best-practice/best-practice-analysis/`: `concurrency-design.md`, `concurrency-requirements.md` and `context-implementation.md` in full. I read the relevant parts of `testing-implementation.md` and `performance-design.md`.
- `software-design-best-practice/best-practice-analysis/`: `existing-systems.md` and `simplicity.md`.
- `agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/`: `go-conventions.md`, `testing-conventions.md` and `process-conventions.md`.

**Sources listed but not opened**
- Perl, Postgres and Claude Code: the plan touches none of them.
- Requirements and product development: they concern earlier phases.
- All of these directories could be listed. None was unreadable.

**Consistent with the sources**
- Blocking backpressure on an internal producer matches the decision framework in `concurrency-design.md`.
- Every new wait also watches the context, and the wake-up channel has size 1 with no busy-wait.
- The limiter's ordering is sound: send, then raise the total, then signal.
- The baseline is captured before any change, and the old form (`emitPipelineEntry`, `Pending`) is removed in the same change.
- The context held as a struct field departs from `context-implementation.md` ("Never store context in structs"). c- records the reason (the callbacks carry no context) and the package already does this in its iterators, so `existing-systems.md` supports it. This is not a finding.
- The changeset's late edit to c- (the "exception, for both" sentence) raises nothing for this lens.

## Findings

1. **Steps 2 and 3 cannot be separate commits, but the plan leaves it as an "if"**
   - **Plan:** Step 2 makes `Run` end with a `Validate` that compares the numbers given out with the total passed on. The sink only starts calling `Reserve` in Step 3. Between the steps, both pipelines still number entries from the sink's own `seqNum`. So `reserved` is 0 while `nextSeqNum` is the entry count, and every non-empty `update` or `status` run fails with a reorder error. The answer to the "if" is therefore already known.
   - **Practice:** `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/go-conventions.md` says to land a changed contract and every call site in one plan step. The project's own rule is that every commit passes its tests.
   - **Fix:** say that Steps 2 and 3 are one commit. Alternatively, move the `Validate` change to Step 3; Step 2 can then stand alone. Drop the conditional sentence either way.

   Grade: Simple, minor

2. **The per-step gate does not run the command test that Step 4 adds**
   - **Plan:** each step ends with `go test -race -short ./pkg/...`. Step 4 adds and edits tests in `cmd/dcfh/signal_test.go`, which is outside `./pkg/...`. The two existing tests there that start and interrupt the real binary also skip under `-short`. If the new test follows them, a `-short` run over `./...` would skip it too, and the package would still print `ok`. The new test would then first run in Step 6. b- AC7 and AC10 name this test as the evidence for the command, because the older case is skipped.
   - **Practice:** `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/testing-conventions.md`. Its database-test section warns that a skipped test hides behind a package-level `ok`, that evidence should be run with `-count=1`, and that skipped counts should be recorded. The same trap applies here.
   - **Fix:** end Step 4 by also running the new command test by name, without `-short` and with `-count=1 -v`. In Step 6, record passed, skipped and failed counts, not only "full suite".

   Grade: Correct, minor

3. **The "no empty hash" test can pass on the unfixed code**
   - **Plan:** Step 4 writes the test first but does not say it must be seen to fail. In today's worker, after a cancelled hash, `select` chooses at random between `ctx.Done()` and the send. The buffer and the writer then choose at random too, as D6 itself notes. A single pipeline run on the old code would therefore often contain no bad entry. A single pool-level run with room in the output channel would miss the defect about half the time.
   - **Practice:** the same `testing-conventions.md`, "Watch Every New Guard Fail Against Broken Code Before Trusting It", which singles out negative assertions as the ones that pass trivially.
   - **Fix:** add to Step 4 that the test is seen failing before the worker is changed. Make that reliable by testing at the pool: cancel during the hash, leave room in the output channel, and repeat enough times that the random choice cannot hide the defect. Carry this into e-.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 3
summary: the buffer's new end-of-run check breaks both pipelines until the sink reserves numbers, so those two steps must be one commit; the per-step test gate omits the new interrupted-status command test; and the test for cut-short hashes can pass on unfixed code because the worker's choice after a cancel is random
```