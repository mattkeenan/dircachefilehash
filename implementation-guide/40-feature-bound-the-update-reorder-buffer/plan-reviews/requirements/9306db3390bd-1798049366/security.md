<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: security   Phase: requirements   Task: 40
     Window start: 9306db3390bdee54976e0735f9d1759d8ba146d0   Run key: 9306db3390bd-1798049366
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- security-1: applied — important; FR6 and AC6 now cover `cache.idx` and `status`, and an interrupted run must report an error; one check like `update`'s, against a silently partial index (Correct)

I checked the requirements against threat categories FR4(a-e), and against the pipeline source: `pkg/pipeline_update.go`, `pkg/pipeline_status.go`, `pkg/comparison_sink.go`, `pkg/reorder_buffer.go`, `pkg/hash_pool.go`, `pkg/hwang_lin.go` and `pkg/status.go`.

**Sound**
- Shell or command construction, git-output parsing, prompt injection and environment variables: the plan adds none of these. NFR4 ("no new input, file or permission") and NFR2 (no new option) say so.
- Resource exhaustion by a hostile tree: FR1 and NFR4 cover the waiting entries. Path length is capped by the operating system, so an entry limit also bounds the bytes held.
- A hash that never returns already stops a run from finishing today. The limit makes the scan stop earlier but adds no new way to hang, and FR5 covers the interrupt.
- `update` on interrupt: `performPipelineScan` checks `ctx.Err()` before promoting the temp index (`pkg/pipeline_update.go:291`), so FR5's `main.idx` promise already has a guard.

I read the code only and ran nothing.

## Findings

1. **An interrupted `status` can replace `cache.idx` with a partial index, and FR5 and AC5 protect only `main.idx`**

   **Where:** FR5, AC5. FR2 puts `status` under the same limit.

   **What is wrong:**
   - In `RunStatusPipeline` every stage suppresses its error once the context is cancelled, so an interrupted run returns `nil` (`pkg/pipeline_status.go:51-87`).
   - Its caller treats `nil` as success. `refreshFsScanCache` calls `finaliseStatusCache(..., scanErr == nil)`, which renames the temp file over `cache.idx` and cleans up the timestamped cache files (`pkg/status.go:71-72`, `89-107`).
   - There is no `ctx.Err()` check there like the one in the update path. The write stage has closed a file holding only the entries that reached it.
   - The result is an integrity false negative: changed files after the interruption point are missing from `cache.idx`, so readers of the cache view can take them as unchanged. Work cached by an earlier run is lost too.

   This defect predates the task. It belongs here because the task adds a wait that must end on cancellation, and that makes this return path the specified behaviour for `status`. As written, AC5 would pass with a truncated `cache.idx`.

   **What to do:**
   - Extend FR5 to say that an interrupted or failed run of either command promotes no partial index: `main.idx` and `cache.idx` are both left as they were.
   - Extend AC5 to test `status` as well as `update`, comparing `cache.idx` before and after.
   - The likely fix is the same check `update` has. If the owner prefers a separate task, name the gap under Out of Scope.

   Grade: Correct, important

```cwf-review
state: findings
findings: 1
security: 1
summary: an interrupted status run returns success and renames a partial cache.idx into place, hiding later changes; the cancellation requirement and its test protect only main.idx
```