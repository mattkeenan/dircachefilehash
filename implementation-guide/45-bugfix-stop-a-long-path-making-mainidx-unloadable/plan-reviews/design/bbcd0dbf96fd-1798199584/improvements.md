<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: design   Task: 45
     Window start: bbcd0dbf96fd2b934286c6dad492dbb898be1420   Run key: bbcd0dbf96fd-1798199584
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- step-back: yes — D4 is about removing a check that repeats others, so nothing takes its place; reversal: part of improvements-1 of round f49a298669a9-1798199482, by the same reviewer, who found that the check cannot fail
- improvements-1: applied — minor; ValidateEntry gets no check of the alignment, and D4 says that loading does not change (Simple)

## Improvements review: design, task 45 (third round)

**Read in full:** `c-design-plan.md`, `a-task-plan.md`, `b-requirements-plan.md`, the changeset, and my previous report (its marker names this lens). I opened none of the seven supplied source histories, because no question here depended on them. The eighth path was withheld by the path cap, and I did not need it. The code claims come from reading and searching the source. I ran no program or test.

**Previous finding:** applied in D4 and in the table. However, one part of what I proposed was wrong; see finding 1.

**Premise: still sound.** Raising the limit is smaller than skipping the file. D1, D2, D3 and D5 have no step that I would cut.

**D2, documentation:** `docs/architecture-v0.7.md` still names `WriteIoVecBatch`, but its header marks it as historical, so leaving it alone is right.

**b-:** the changeset has no further change to it. I have no finding there.

## Findings

1. **The alignment check that D4 moves into `ValidateEntry` can never fire**

   Where: D4, "gets the check that an entry starts at a multiple of 8", and its first trade-off.

   This corrects my own advice of the last round. I said that this was the only check `ValidateEntry` lacks, but I did not look at what runs before it. `ValidateEntry` has two production callers, `validateSingleEntry` (`pkg/index.go:485`) and `parseTrackedEntries` (`pkg/index.go:819`). Both call `validateEntryChaining` on the same entry just before, and return on its error. That function already refuses an entry pointer that is not a multiple of 8 (`pkg/index.go:1068-1072`), always and not only with the debug option.

   So the trade-off is also wrong: an entry at a wrong address stops the load today, with or without `extravalidation`.

   Do:
   - Remove `validateLayout` and the deferred `recover`, and add nothing to `ValidateEntry`.
   - Say in D4 that `validateEntryChaining` already checks the alignment.
   - Drop the sentence that a wrong layout "now stops the load".
   - `CLAUDE.md` line 276 names `validateLayout`. Add it to what the owner is told under D2.

   Keep the two size checks in `ValidateEntry`. The loader makes them first too, but `calculatePathLength` relies on them for its access to memory, and AC2 tests them there.

   Cost: a future caller that skips `validateEntryChaining` would have no alignment check. `ValidateEntry` is exported, but no such caller exists in this repository.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: the alignment check to be added to the single-entry validator can never fire, because both of its callers first run the loader's own check, which already refuses a misaligned entry; the old layout check can go with nothing added
```