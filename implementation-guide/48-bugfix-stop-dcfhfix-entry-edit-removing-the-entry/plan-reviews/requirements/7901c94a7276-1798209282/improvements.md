<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 48
     Window start: 7901c94a72762ee37134891dcc10c21bb4aa5e0e   Run key: 7901c94a7276-1798209282
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: backlog _QjvUQgA78X4_NqRe-I6Wg — minor; the output of entry show is another matter than the owner's request; the sentence in the design document stays, and AC6 checks it
- step-back: no — one finding, on the size of the task; reversal: none

I reviewed the requirements as they stand now for a smaller way to the same goal. I checked claims against the code by reading only, and ran no build or test.

**Context read**
- In full: the plan, `a-task-plan.md`, the changeset, last round's report for this lens, `pkg/fix_entry_workflow.go`, `pkg/fix_run.go`, `pkg/fix_parse.go`.
- In part, by search: `cmd/dcfhfix/main.go`, `cmd/dcfhfix/DESIGN.md`, `pkg/dcfhfind_support.go`, `pkg/filter.go`, and the `_QjvUQgA78X4_NqRe-I6Wg` entry in `BACKLOG.md`.

**Last round**
- The `json` finding and the AC8 finding are in the current text.
- The whole-batch finding was declined with a reason. FR2 now says that it covers `entry edit` only, which removes the ambiguity, so I do not raise it again.

**What holds**
- **Premise:** the task should be done. Refusing the four fields is smaller than making them work.
- **NFR3:** my search of `pkg/fix_*.go` and `cmd/dcfhfix` shows no caller of `ProcessEntriesWithAppend` or `ProcessEntriesWithRemoval`. One list of fields replaces two.
- **FR4, FR5 and NFR1:** they need only a new order of existing steps: collect, stop if nothing matched, back up, write. No new component is needed.
- **`ProcessEntriesWithWorkflow`:** keeping it is right, as `pkg/fix_writer_test.go` calls it with an empty path set and expects a write.

## Findings

1. **The `ino` caution documents a fault that a few lines would remove**

   Where: FR2 (the error that names `remove` and `append`) and FR6, last sentence.

   The new error sends the user to `remove` and `append`. `DESIGN.md` tells them to build the `append` JSON from what `entry show --format=json` prints. That output has no `ino`, so the entry comes back with inode 0, without a message. FR6 answers this with a sentence in `DESIGN.md`. But `a-task-plan.md` rejects that kind of remedy for the main fault, as nobody reads the document first. The backlog entry also says that the sentence must be taken out again later.

   Simpler overall: print `ino`. From the code this takes:
   - an `Ino` field in `EntryInfo` (`pkg/dcfhfind_support.go`)
   - its assignment in the constructor there, and in the second one in `pkg/filter.go` if the entry type there offers it (not checked)
   - one line in each of `displayEntriesJSON` and `displayEntriesHuman`

   `EntryJSON` already accepts `ino`. The caution and the backlog entry would then both go.

   Trade-off: this touches one or two more files in `pkg/` and changes the output of `entry show`, which the owner did not ask for. It is a scope change, so it is the owner's decision. The present text is acceptable if the owner keeps the split.

   Do: ask the owner whether to take `_QjvUQgA78X4_NqRe-I6Wg` into this task. If not, keep the sentence and add it to AC6, which does not check it now.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: Plan is near minimal; the new refusal error sends users to remove and append, which silently resets the inode to 0 because entry show omits it, and printing the inode is a few lines against a doc caution to be removed later (owner's scope decision)
```