<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 40
     Window start: 29fd0c2bc95bb866490f032373ed22aafdced87d   Run key: 29fd0c2bc95b-1798050491
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; same fix as improvements-1, and the new test loops on `Next` (Correct)

I reviewed `./implementation-guide/40-feature-bound-the-update-reorder-buffer/d-implementation-plan.md` for robustness (implementation, round 2), together with the new decision D8 in `c-design-plan.md`. I read the filesystem iterator and its tests, both walkers, `hwangLin`, the pool, the buffer, the sink, both pipelines, `status.go`, and the signal and interruption tests. I ran nothing. I did not read the source histories, because no point here depends on them.

**Fixes from round 1**
- **robustness-1 (walk read as complete):** repaired by D8.
  - There are two `Walk` implementations. Local goes through `scanPath`, and wire is `walker_wire.go`. Both close the channel with a `defer` at the top, on every path, so waiting for the close and then for the return cannot hang on an early error.
  - The wait is short, because after the close only a debug exit trace can still run.
  - If the closed channel and the cancelled context are both ready, either choice is safe. The walk returned its error, or it really was complete and `RunStatusPipeline` returns the caller's context error.
- **robustness-2 (cancelled pool returns nil):** repaired. `Run` returns `ctx.Err()` after it closes the output. The buffer may then see a gap, but its error is suppressed because the context is already cancelled.

**Other points checked**
- **Failed walk without a cancel:** `hwangLin` returns the error and the stage records it. Entries already sent were compared against a true prefix of the walk, so the kept file holds no false deletion.
- **Pool start-up error with the output open:** the recorded error cancels the pipeline context. The buffer, writer and sink all watch that context after this change.
- **Merged Step 2:** it removes the broken intermediate state, as the plan says.

## Findings

1. **Step 3 removes `scanComplete` but does not say what happens to `HasNext`, which uses it and loses entries**
   - **Where:** Step 3, "`scanComplete` goes", and the `pkg/iterator_filesystem.go` line under Primary Changes. D8 mentions only the reader in `getNextScannedFile`.
   - **What is wrong:** `FilesystemScanIterator.HasNext` (`pkg/iterator_filesystem.go:228-237`) also reads the flag. When the walk is complete, it receives from the scan channel to see whether anything is there, and throws that entry away. On a closed channel the receive always succeeds, so it also returns true at the end. This is the same class of defect that D8 repairs: entries dropped once the walk has finished.
   - **Effect:** no production caller uses this method on the filesystem iterator, since `hwangLin` only calls `Next`. The existing iterator tests do loop on `HasNext`, so they can lose entries without noticing. The removal forces an edit here. Swapping the flag for a "walk returned" channel would compile and keep the defect, and new D8 tests that copy the existing loop could then fail now and then.
   - **Fix:** add to Step 3 that the `HasNext` override is deleted, so the iterator uses `iteratorBase.HasNext` (not exhausted and not closed). The existing tests already handle a nil entry after a true `HasNext`. The `nextScanned` field can go in the same edit, because nothing ever assigns it an entry. The new D8 tests should loop on `Next` until it returns nil or an error.
   - **Also:** `pkg/iterator_filesystem_test.go` already exists, so the plan's "new, unless a test file for the iterator exists" can simply say that the tests are added to it.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the plan removes the filesystem iterator's walk-complete flag without covering its HasNext method, which also reads that flag and discards a scanned entry when it checks for more; deleting that override in favour of the base version repairs it, and only tests call it today
```