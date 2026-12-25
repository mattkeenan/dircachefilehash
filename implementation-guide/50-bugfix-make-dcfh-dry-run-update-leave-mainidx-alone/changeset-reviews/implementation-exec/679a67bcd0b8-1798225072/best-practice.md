<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 50
     Window start: 679a67bcd0b83fb90cf26447ae177de686d64102   Run key: 679a67bcd0b8-1798225072
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; UpdateResult states it, the sentence in StatusResult is gone (Correct)
- step-back: no — comments and a test helper, the change itself holds; reversal: none

# Best-practice review: Task 50, implementation-exec changeset, round 2

## What I checked

I read the whole changeset and the previous best-practice report. I also read the current `pkg/update.go`, `pkg/comparison_sink.go`, `pkg/pipeline_update.go`, `cmd/dcfh/update.go` and both dry-run test files. Of `pkg/repo.go`, `pkg/repo_local.go`, `pkg/status.go`, `pkg/index.go`, `pkg/lifetime_test.go` and `pkg/streaming_ab_test.go` I read the relevant parts.

All nine listed source directories could be listed. I read these documents in full:

- **golang**: coding-best-practices, testing-implementation, testing-requirements, error-handling-implementation, api-design-implementation
- **software-design**: abstraction, interfaces, existing-systems, simplicity
- **agentic-saas**: go, testing, documentation and process conventions
- **requirements**: precision

I only listed the claude-code, perl, postgres and product-development directories. The changeset has no agent configuration, Perl or SQL. I ran no tests, as I have no tool for that.

## Findings of the previous round

- **Dry-run branches in `performPipelineScan`:** the temp name and its deferred removal are now one block, so the deferred call can no longer run with an empty name. The author's reason for not using an early return, that it would repeat the run and the cancel check, is sound.
- **Tests that accepted any error:** fixed. TC-7 uses `errors.Is(err, context.Canceled)`, and TC-5 compares with the error of the real update.
- **Subtests and the unclosed store:** fixed with `t.Run`, and with a named repository and a deferred `Close`.

## Where the new code follows the sources

- **The clone:** `strings.Clone` is the library routine for this. It is made once for both the list and the map key, as `diffComparisonSink.recordDeleted` does.
- **The claim about added and modified paths:** it holds. `record` gets the scan entry for these, and `BEScanEntry` keeps its path as a heap string.
- **The new guard was seen to fail:** `f-implementation-exec.md` records that TC-17 ends with a segmentation fault without the clone. `testing-conventions.md` asks for that check.
- **`updateOutput`:** it removes a repeated struct literal without a mode flag; the dry run sets its own fields afterwards.
- **Test helper:** `damageFile` gave way to the existing `corruptAt`.

## Considered and not raised

- **TC-17 reads the result in the test process.** `pkg/lifetime_test.go` runs the same kind of read in a child process, because a fault ends the whole test binary. A regression would still be caught, and the crash trace would name the test. A child process would cost more code than it saves.
- **`cloneCollector` and its comment "paths alias the mapping"** (`pkg/streaming_ab_test.go:247` and `:289`) are out of date after the clone. TC-14 forbids changing present test files in this task. A search of the task folder also showed me that this round's improvements review raises it, so I do not count it again.
- **`corruptions[0].fn`** picks a table row by position. Any row of that table gives an index that does not load, so a reorder would do no harm.

## Findings

1. **The exported documentation still says that an `UpdateResult` must not outlive the store**

   `pkg/status.go:40-41`, the comment on `StatusResult.DeletedSizes`: "Unlike an UpdateResult, a StatusResult from Diff may outlive MetaStore.Close." The clone in `changeCollector.add` makes this false. The changeset corrected the matching comment on `scanWriteSink` in `pkg/comparison_sink.go:40-42`, but not this one, so the two now contradict each other.

   The new guarantee is also written only on the unexported `scanWriteSink`. `UpdateResult` in `pkg/repo.go:153` says nothing about it, although f- gives callers of the library as a reason for the change.

   Sources:
   - `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/process-conventions.md`, "Remove the Old Form in the Change That Adds the New One"
   - `~/analysis/software-design-best-practice/best-practice-analysis/interfaces.md`, "Comment an Interface With What It Does, and an Implementation With Why"

   Fix: in `status.go`, change the sentence to say that both results may outlive `MetaStore.Close`, or delete it. Then add one sentence with the guarantee to the comment on `UpdateResult`. Only comments change.

   Grade: Correct, minor

This finding shows no wrong behaviour in the shipped code.

```cwf-review
state: findings
findings: 1
summary: the earlier findings are fixed and no wrong behaviour was found; the public comment on the status result still says an update result must not be used after the store is closed, which the new copy of deleted paths makes false, and the update result itself does not state the new guarantee
```