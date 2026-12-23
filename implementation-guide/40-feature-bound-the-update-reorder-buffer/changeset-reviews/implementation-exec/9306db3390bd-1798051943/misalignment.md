<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 40
     Window start: 9306db3390bdee54976e0735f9d1759d8ba146d0   Run key: 9306db3390bd-1798051943
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; The comment names both ways to choose the next start.

# Misalignment review: task 40, implementation-exec changeset

**Degradation of the alignment set:** its header shows `dropped: 0`, `defects: 1` (`central-template-pool`, `applies-when-truncated`). I read that entry's full condition in `./.cwf/docs/abstractions/central-template-pool.md`. It concerns wf templates and consumers of `phase_set`, and this change touches neither, so the truncation hides nothing here.

## What I checked

**Alignment entries**
- `.cwf/docs/conventions/standing-requirements.md` applies, because the change writes requirements and trade-offs. The spliced block in b- matches the source by eye, and the decisions name the objectives they trade.
- Session hygiene, shell hygiene, subagent tool selection, tmp paths and worktrees: their conditions are not met.

**Reuse in production code**
- The limit sits in the existing `reorderBuffer`, so both pipelines get it through the shared sink and there is no second rule.
- `Reserve` replaces the sink's own counter instead of adding another. `emitPipelineEntry`, `Pending`, `scanComplete`, `nextScanned` and the `HasNext` override are gone, with no caller left in `pkg/` or `cmd/`. `iteratorBase.HasNext` serves the filesystem iterator.
- Keeping `ctx` as a field of the sink matches the three iterators in the package.
- `wg.Go` matches the pipelines. No `select` busy-waits; the one `default` is a non-blocking signal send.
- `reorderLimit` follows the test-only assignment rule of `pkg/io_seam.go` and says so.
- Dropping pages from 0 has a precedent in `parseTrackedEntries`.
- `RunStatusPipeline` returns the cancel itself, while `update` checks for it in `performPipelineScan`. That difference is stated in design D6, and the new comment explains it. `RunStatusPipeline` also has a second direct caller (`referenceRefresh`), so I do not count it as a finding.
- The interrupt behaviour matches "Completion and Error Handling" in `docs/architecture-v0.7.md`: the `main` temp is deleted and the `cache` temp is kept.

**Reuse in tests**
- They use the existing helpers: `swapFn`, `withHashPreReadHook`, `errInjected`, `seedMainRepo`, `withMS`, `mustUpdate`, `mustRefresh`, `snapMeta`/`restoreMeta`, `entryRegion`, `cacheTempFiles`, `buildDcfhBinary` and `runDcfhIn`.
- I found no existing helper that does what `checkIndex`, `eventually` or `scanParked` do.
- `scanParked` departs from e-, and f- records the departure and the reason.
- Direct comparison with `context.Canceled` in tests is allowed by `.golangci.yml`.

**Documents**
- Metaphor 4 is updated in both `docs/ARCHITECTURE.md` and `pkg/doc.go`, and so is the table row for the buffer.

## Findings

1. **The contract comment on `madviseDrop` no longer describes the streaming reader**

   Where: the changeset edits `./pkg/iterator_sorted_refs.go` (line 55). The comment is in `./pkg/index.go`, lines 63-66, and is unchanged.

   The comment says callers use the returned end "as their next start so no resident page is left between two windows". `sortedRefsIterator.Next` was one of those callers. It now always starts from 0 and uses the returned value only to decide when the next drop is due. The rule still holds for `parseTrackedEntries` (line 808) and the loop at line 887. A reader who trusts the comment could "correct" the iterator back to incremental drops, which would undo D7. The comment at the call site makes that less likely.

   Fix: say in the `madviseDrop` comment that a caller may pass the returned end as its next start, or start from 0 again when pages behind it may have come back. No code changes.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: the page-drop helper's comment still says callers resume from the returned end, but the streaming index reader now always drops from the start of the mapping; reword the comment so the reader is not "corrected" back
```
