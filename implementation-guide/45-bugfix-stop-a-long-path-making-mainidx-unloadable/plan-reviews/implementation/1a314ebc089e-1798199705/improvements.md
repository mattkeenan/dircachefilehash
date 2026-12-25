<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation   Task: 45
     Window start: 1a314ebc089ee4816220d20cce18362ebc22ef32   Run key: 1a314ebc089e-1798199705
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; both numbers of the error will be lengths of a path (Correct)

## Improvements review: implementation plan, task 45 (first round)

**Read in full:** `d-implementation-plan.md`, `a-task-plan.md`, `b-requirements-plan.md`, `c-design-plan.md`, the changeset, and my lens's report on the design (its marker names this lens). I did not open the eight supplied source histories, because no question here depended on them. The path cap withheld eight more, and I needed none of those. The code claims come from reading and searching the source. I ran no build or test.

**Previous finding:** applied. D4 in `c-design-plan.md` now removes `validateLayout` and the `recover` and adds nothing. It says why, and it lists `CLAUDE.md` for the owner. For the claim that `validateEntryChaining` already checks the address, I relied on my previous report and did not re-read that code.

**What I weighed, with no change needed:**
- **Removals.** A search of the Go code finds no caller of `WriteIoVecBatch`. The three `To...IovecSlice` methods have none either, and `CallbackToIovecSlice` is called only by them. In `pkg/skiplist.go` only these four use `syscall` and `unsafe`, so both imports can go. In `pkg/temp_index_writer.go` both imports stay in use, and the plan does not say otherwise.
- **`MaxPathLength`.** Only its default and its one check use it. Removing the whole validation group would be a larger cut, but it is already in the backlog, so leaving it out is right.
- **`takeTooLong`.** The alternative is to put the test into the two loops that `Walk` already has. The unread places must be complete before the first file is sent, so the test would appear twice, once to note the file and once to skip it. One function is clearer for about the same code.
- **U+FFFD check in `WireClient.ScanMetadata`.** It belongs beside the check for unread places. Moving it into `Walk` would need a way to tell the two clients apart.
- **`MaxEntrySize` as a number with assertions.** An expression with `unsafe.Sizeof` would give the constant a type, and the uses rely on it having none. The assertion that it is a multiple of 8 can fire if `MaxPathLen` is changed later, so it is not redundant.
- **Tests.** Reusing `layHeaderBytes` and removing `longestName()` is the smaller way.

No step produces something that nothing reads.

## Findings

1. **The error in the writer calls the path too long, but does not say which length its two numbers are**

   Where: Step 3, first item: `path %q is too long for the index: %d bytes, at most %d`.

   The condition just before it compares `len(data)` with `format.MaxEntrySize`. Taken from there, a path of 4096 bytes would be reported as "4248 bytes, at most 4240". Those are sizes of the entry, while the sentence is about the path, and `b-requirements-plan.md` gives the limit as 4095 bytes of path.

   Do: say in the step that the numbers are the length of the path that was just cut out and `format.MaxPathLen`. Keep the condition on `len(data)`. This needs no more code, because the path is already at hand.

   Cost: none for entries made by the serialiser, where the size follows from the path. For bytes from elsewhere with extra NUL padding, the numbers could look inconsistent. No command produces such bytes.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the plan is already the smaller option and its removals have no callers; only the new too-long-path error leaves open whether its numbers are path lengths or entry sizes, and entry sizes would mislead the user
```