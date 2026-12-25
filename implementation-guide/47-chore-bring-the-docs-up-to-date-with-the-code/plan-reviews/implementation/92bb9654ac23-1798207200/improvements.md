<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation   Task: 47
     Window start: 92bb9654ac23608da83e273e1705fe417f356e68   Run key: 92bb9654ac23-1798207200
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; the constraints stay general: an existing index is only replaced by rename, and the exceptions to `TempIndexWriter` are named once in `CLAUDE.md` (Correct)
- improvements-2: applied — minor; the limits of `fixes pop` stand once under "Backup Management", and the header warning is one sentence (Simple)
- step-back: yes — the per-pipeline limit from round 2 was too narrow; the general rule is shorter and holds for every writer; reversal: the wording of best-practice-1 of round 2, whose point (name the other writers) stays

Improvements review of the Task 47 implementation plan, round 3.

**Read in full:** the d- plan, a-, b-, the changeset, my round 2 report and `cmd/dcfhfix/DESIGN.md`.
**Read in part:** the relevant sections of `CLAUDE.md`, `docs/ARCHITECTURE.md` and `docs/ssh-shell-mode.md`, the cited `BACKLOG.md` entries, and the writer code in `pkg/`.
**Not read:** the `plan_source_history` artefacts, because the current files settled my questions.
**Prior context:** c-design-plan is absent from the enumeration (a chore has none).

**Round 2 findings:** both are applied. Step 5 now recommends the alias instead of adding warnings around the `Host *` block. Step 8 files only faults that no entry covers, and `5qZX3O8MfIiFTYjstO8gYw` exists with the help and comment texts.

**Weighed and not raised:**
- Metaphor 6 and the role of `scan.go` are corrections of existing text and add nothing.
- The `ssh -G <alias>` check is one line and lets a reader confirm the block order.

## Findings

1. **Step 2 narrows a rule that holds everywhere, and lists more exceptions than there are**

   The "Critical Constraints" bullet limits the constraints to the pipelines of `status` and `update`, then names three other writers. Step 3 repeats the three for metaphor 7. The code supports a shorter and stronger statement:
   - **An existing index is only ever replaced by rename.** This holds for every writer I found. `restoreByRename` in `pkg/fix_backup.go` says in its comment why it matters: a loaded mapping may drop and refault pages. The plan's own change list says the same for Task 34.
   - **`createEmptyIndex` is not an exception to that.** Both production callers (`pkg/metastore.go`, `pkg/index_loading.go`) run it only when `main.idx` does not exist. It also writes no entries, so constraint 1 is not affected.
   - **`dcfhfix entry` edits do use `TempIndexWriter`** (`writeRepairedIndex` in `pkg/fix_entry_workflow.go`). Limiting constraint 1 to the two pipelines would wrongly leave them out.

   Do this instead: keep the constraints general.
   - Constraint 1: entries are written through `TempIndexWriter`, except that `dcfhfix header edit` and `fixes pop` copy existing bytes with plain writes.
   - Constraint 3: every replacement of an existing index is a rename; only a missing `main.idx` is created in place.
   - Name the exceptions once in `CLAUDE.md`, under "Critical Constraints". "I/O Design and File Access Patterns" then needs only its wrong names corrected.
   - In metaphor 7 the claim about never writing in place stays true for an existing index. Only "via `TempIndexWriter`" needs the exception.

   Trade-off: the rule is no longer worded per pipeline, so a future writer has to be checked against it. That is what a constraint is for. As planned, a contributor could read the rename rule as optional outside `status` and `update`.
   Grade: Correct, important

2. **Step 6 puts the same `dcfhfix` limits in two places, and describes header fields one by one**

   The rewritten warnings bullet now covers the backup overwritten in the same second and the extra backup step after a run without a match. The next two bullets ask for the same two facts again. The warnings bullet also gives each header field its own consequence, for a command that the doc will show no example of and whose purpose `w2_W0Hb2KSJsCycedrlB4g` leaves undecided.

   Do this instead:
   - State the limits of `fixes pop` once, under "Backup Management", and drop the repeats from the other two bullets.
   - Reduce the header warning to one sentence: `header edit` can leave an index that no command loads, or one that is loaded without a checksum check, and it cannot repair a damaged signature (`w2_W0Hb2KSJsCycedrlB4g`).

   Trade-off: a reader no longer sees which field causes which result. The backlog entry holds the detail for `version`, `checksum_type` and `flags`. The checksum warning stays, so no security statement is lost, and there is less to remove once that entry is decided.
   Grade: Simple, minor

```cwf-review
state: findings
findings: 2
summary: the plan limits the index-writing rules to status and update, though replacing an existing index only by rename holds for every writer and dcfhfix entry edits use the same writer; it also states the dcfhfix backup limits twice
```