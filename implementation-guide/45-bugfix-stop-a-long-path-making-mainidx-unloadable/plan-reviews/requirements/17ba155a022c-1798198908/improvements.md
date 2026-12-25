<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 45
     Window start: 17ba155a022ced13232a182eb616a21de50d7288   Run key: 17ba155a022c-1798198908
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; NFR3 now covers the length of a path too, FR5 says that an intact long entry survives, and AC6 uses 4095 bytes; costs nothing, against lost entries (Correct)
- improvements-2: applied — minor; AC6 says that the size field of the damaged entry is intact, so no rewrite of the search is asked for (Simple)
- improvements-3: applied — minor; AC5 tests the cases once at the shared check, with one real tree for each kind of remote side, as best-practice-4 asks (Efficient)

## Improvements review: requirements, task 45

**Read in full:** `b-requirements-plan.md`, `a-task-plan.md` (the only prior phase) and the changeset. First round, so there is no previous report for this lens. I did not open the supplied history of `.cwf/docs/workflow/phases.md`, because no finding depends on it. Code claims come from reading the source; I ran nothing.

**Premise: sound.** I weighed these alternatives:
- **Skip or refuse the file.** This needs a new message, a `status` exception and help text, and it leaves out a file that the system can open. Raising the limit is smaller and more correct.
- **Drop FR2, since the raised limit removes the fault.** This loses. The owner's backlog entry asks for the writer check, and `dcfhfix` append takes a path from JSON with no length check (`ParseEntryFromJSON`, `pkg/fix_entry_workflow.go`). So the guard can fire. All production writers I found go through `TempIndexWriter.WriteSerialised`, so one check there can cover them.
- **Keep refusing over-long remote names, and drop that part of FR3.** This loses. `find` descends by directory and can print names longer than the system opens by full path, so one file would still stop every command.

The 4095-byte limit fits: the entry is 144 + 4095 + 1 = 4240 bytes, and a 4096-byte path needs 4248.

## Findings

1. **Two separate path limits should be deleted, and the plan does not name them**

   Where: NFR3, FR1, FR5. NFR3 puts only the largest *entry size* in one place. The code also has two hand-written *path length* limits:
   - `NewValidatedEntry` in `pkg/fix_validated_entry.go:37` refuses paths over 4000 bytes. Every `dcfhfix` edit, append and removal walk uses it. If it stays, `dcfhfix` discards valid entries with paths of 4001 to 4095 bytes and writes the index without them. FR5 speaks only of finding the *next* entry, so it does not point here.
   - `ValidationConfig.MaxPathLength` in `pkg/recovery.go:75,97,266` is 4096. Only the default sets it.

   Both repeat the entry size check. `NewSafeEntry` runs before the first. `validateEntryStructure` runs alongside the second, and every config built here enables both.

   Do: extend NFR3 to "no other limit on the size of an entry or the length of a path", and prefer removing these two checks to changing their numbers. Add to AC6 that `dcfhfix` on an undamaged index keeps an entry with a 4095-byte path. The cost is that the message names the entry size instead of the path length. `MaxPathLength` is an exported field, so removing it changes the package's API. If that matters, derive it from the one constant.

   Grade: Correct, important

2. **AC6 promises more than FR5 asks for, and could cause a rewrite of the resync search**

   Where: AC6, against FR5's "as it does with short ones". `trySkipToNextEntry` works reliably only while the size field of the damaged entry is intact. If that field is damaged, the search takes any aligned 4-byte value in the plausible size range. The GID is at offset 48 of an entry, so a GID of 1000 already looks like an entry start, whatever the path length. "Keeps all other entries" therefore cannot be promised for that kind of damage, even with short paths.

   Do: say in AC6 that the size field of the damaged entry is intact, as in the existing tests in `pkg/fix_writer_test.go` and `pkg/fix_run_test.go`. FR5 is then met by replacing the two `< 4096` comparisons with the shared limit (`<=`). What is lost is any claim about a damaged size field. That is an existing weakness and belongs in the backlog, not in this task.

   Grade: Simple, minor

3. **AC5 asks for every case twice, though both transports share one check**

   Where: AC5. `dcfh remote` and shell mode both reach `checkScanReply` and `addReplyUnread` through `wireWalker.Walk` (`pkg/walker_wire.go`). The full matrix is two transports, by file or unread place, by the update of another path, by the 4095-byte case. Also, a `dcfh remote` that opens files by full path should not report a *file* with a 4096-byte path, only an unread place. I did not trace the remote handler to confirm that.

   Do: test the cases once at the shared reply check, plus one end-to-end case in shell mode with a real over-long tree. FR3 stays as it is. The loss is small: a later split of the two paths would not be caught by this criterion.

   Grade: Efficient, minor

No other requirement looks unnecessary. NFR1, NFR2 and the format constraint add no parts.

```cwf-review
state: findings
findings: 3
summary: raising the limit is the simplest fix, but dcfhfix has its own 4000-byte path limit that would discard valid long-path entries and should be deleted; the dcfhfix resync criterion over-promises when a size field is damaged, and the ssh criterion tests one shared check twice
```