<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: design   Task: 40
     Window start: c77ebe7dd26b15f0c4fa0ecc034e51db2558be8d   Run key: c77ebe7dd26b-1798050206
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- step-back: yes — the finding is again about an existing defect of deletion marks, not about this design; the design only has to describe it correctly; reversal: none
- robustness-1: applied — minor; D6 will give `status` the same exception, and the backlog entry names the lookup as a second cause (Correct)

I reviewed `./implementation-guide/40-feature-bound-the-update-reorder-buffer/c-design-plan.md` for robustness (design, round 3). I checked the changed text against the hash pool, reorder buffer, both pipelines, sink, cache loader, serialiser, `needsHash`, `update.go`, `status.go` and the two backlog items it refers to. I read code only and ran nothing. I did not read the supplied source histories, because no point here depends on them.

**Round 2 finding:** applied. D6 no longer claims that `update` always repairs the state. The new sentence about `status` is still slightly too strong (finding 1). In round 2 I said that `status` does repair it; I had not followed the cache lookup, so this corrects my own statement.

**What holds up in the changed text**
- **D5, one read of the buffer size:** `getHashBufferSize` is the only worker error besides cancellation, so the error channel can go. With the output left open after a failure, the buffer cannot see a false gap. The recorded error cancels the run, which ends the sink's sends and the buffer's wait.
- **D5, cancellation without the error channel:** the pool may close its output and return nil after a cancel, and the buffer may then see a gap. The pipelines record stage errors only while the context is live, so that gap error is dropped, and D6 returns the context's error instead.
- **Component overview:** the hash pool line now agrees with D5 and D6.

## Findings

1. **D6 says `status` repairs the state after an interrupted second pass, but its cache lookup can bring a deletion mark back**
   - `status` compares `main.idx` alone with the files, but it then looks up each new file in the old cache. `emitHashed` (`pkg/comparison_sink.go:134-149`) does not check whether the cached entry is marked as deleted. If size, owner, mode and times match, it sends the cached entry on. `serialiseSkiplistEntry` copies the entry's bytes, including the deletion flag.
   - This needs a file that comes back with the same metadata, change time included. Two examples are an ignore pattern that is added and later removed, and a parent directory that is moved away and back. A file that is really created again has a new change time, so `status` does repair that case.
   - Sequence: `status` records such a file as deleted, the file comes back, and `update <other path>` drops it from `main.idx` in its first pass. The next `status` finds it only on disk, hits the deletion mark, and writes the file to the new cache as deleted. It is then not reported as untracked. The next full `update` also skips it (`OnMatch`, lines 91-93).
   - The interrupt is not the cause: an uninterrupted second pass uses the same lookup. So this is an existing defect, and AC7's comparison with an uninterrupted run still holds. The backlog item "A recreated file is missing from main.idx after update" names only `OnMatch` as the cause.
   - Fix: in D6, give `status` the same kind of exception: a file that the old cache marks as deleted and that is back with unchanged metadata. Add the `emitHashed` lookup to that backlog item as a second cause. Task 40 need not fix the code.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the design says a following status run repairs the state left by an interrupted cache refresh, but the status hash lookup does not check deletion marks, so a file that returns with unchanged metadata (for example after an ignore pattern is removed) is written as deleted again; this is an existing defect that the backlog item only half describes
```