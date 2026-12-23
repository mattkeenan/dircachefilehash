<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: testing-exec   Task: 40
     Window start: aa2ebc1aaedacbe666a1a33ce174344389744c36   Run key: aa2ebc1aaeda-1798053451
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: declined — minor; both functions return the bare context error, and `.golangci.yml` allows the comparison in tests. What remains: the checks need a change if either function wraps it. Another round costs more than that (Simple)
- best-practice-2: declined — minor; both cases block at one select, so the name of the case would not help to find the defect. What remains: a deadlock does not name it (Simple)
- best-practice-3: declined — minor; the message names the state that the test needs, and it has not been seen to fail. What remains: a failure there needs one more look (Simple)

# Best-practice review: task 40, testing-exec changeset

The changeset adds three tests and no production lines. I found three minor divergences from the Go sources and nothing important.

## What I checked

**Files under review**
- `./pkg/hash_pool_test.go`
- `./pkg/iterator_sorted_refs_test.go`
- `./pkg/reorder_buffer_test.go`

I read each test against the code it exercises (`hash_pool.go`, `comparison_sink.go`, `iterator_sorted_refs.go`) and its helpers in `index_residency_test.go`.

**Sources**
- All nine listed directories could be enumerated.
- **Golang**: I read the testing files, `coding-best-practices.md`, `concurrency-fundamentals-implementation.md` and `concurrency-requirements.md`. I also read the context and error-handling sections that cover cancellation and `errors.Is`.
- **Agentic-saas**: I read `testing-conventions.md`, `go-conventions.md` and `pitfalls.md`.
- **Software-design**: I read `simplicity.md` and `validation.md`.
- **Perl**: I read `testing-debugging.md`.
- **Not opened**: the postgres, requirements, product-development and claude-code files. From their titles, they do not apply to three Go unit tests.

**Consistent with the sources**
- **Determinism** (`testing-requirements.md`, Anti-Pattern 3; `concurrency-requirements.md`, Anti-Pattern 2): the two cancellation tests use `synctest.Wait` instead of sleeps. `testing-implementation.md` calls `synctest` a poor fit for code that waits on real I/O, because the fake clock does not advance. The hash-pool test does read a real file, but it does not depend on the clock, and `Wait` does not return while the read is in progress. I do not count this as a divergence.
- **Goroutine leaks** (`concurrency-requirements.md`, "Testing must verify goroutines don't leak"): a worker that stays behind deadlocks the bubble. That is stronger than the `NumGoroutine` comparison the source shows.
- **Falsifiable guards** (agentic-saas `testing-conventions.md`, "Watch Every New Guard Fail"): `g-testing-exec.md` records that each new test failed on 20 of 20 runs with its code broken. I did not re-run this. The page-drop test also checks that pages really came back before it asserts that they go.
- **Fixture size**: the drops happen near 16 MiB and 24 MiB, and the test reads to 20 MiB and 25 MiB. 26000 entries with paths of about 1 KB cover that range.

## Findings

1. **New cancellation checks compare the error with `!=` instead of `errors.Is`**

   Where: `hash_pool_test.go:281` and `reorder_buffer_test.go:320`, both `err != context.Canceled`.

   Source: `~/analysis/golang-best-practice/best-practice-analysis/error-handling-implementation.md`, § "errors.Is - Checking Error Identity", which prefers `errors.Is` over direct comparison. `go-conventions.md` in the agentic-saas set also says sentinels are matched with `errors.Is`.

   Both checks are correct today, because `Run` and `emit` return `ctx.Err()` unwrapped. They would fail falsely if either function later wrapped the error with `%w`. The package is mixed: older checks in these two files use `!=`, while `iterator_filesystem_test.go:393`, `reorder_limit_test.go:287` and `status_interrupt_test.go` use `errors.Is`. `context-implementation.md` shows both forms, so this is a preference and not a defect.

   Grade: Correct, minor

2. **The two sink cases are not named subtests, so the failure they guard against does not say which case failed**

   Where: `TestScanWriteSinkSendCancelled`, `reorder_buffer_test.go:311-324`. It loops over `hash` true and false and calls `synctest.Test` directly.

   Source: `~/analysis/golang-best-practice/best-practice-analysis/testing-implementation.md`, § "Table-Driven Tests" ("Use t.Run() to create named subtests").

   The `hash %v` text in the `Errorf` helps only when `emit` returns the wrong error. If the send ignores the cancel, `<-got` never returns and the bubble panics with a deadlock before that line runs. Both cases block at the same `select` in `emit`, so the stack does not separate them either. Wrapping each iteration in `t.Run(fmt.Sprintf("hash=%v", hash), ...)`, outside the bubble, would name the case.

   Grade: Useful, minor

3. **The precondition failure in the hash-pool test drops the values it checked**

   Where: `hash_pool_test.go:277-279`. The condition covers both `err != nil` and `hashType == 0`, but the message is a fixed string.

   Source: `~/analysis/golang-best-practice/best-practice-analysis/testing-implementation.md`, § "Error Message Best Practices", which gives a message without the values as its BAD example.

   A reader cannot tell a failed `HashType` call from a hash that was never set. Adding both values with `t.Errorf` fixes it, for example `(hash type %d, error %v)`.

   Grade: Useful, minor

```cwf-review
state: findings
findings: 3
summary: three minor test-style gaps: cancel errors compared with != not errors.Is, a two-case sink test without named subtests so a deadlock hides which case failed, and a hash check whose message omits the values
```