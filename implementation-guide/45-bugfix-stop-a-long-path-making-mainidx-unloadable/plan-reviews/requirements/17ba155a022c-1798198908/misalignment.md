<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 45
     Window start: 17ba155a022ced13232a182eb616a21de50d7288   Run key: 17ba155a022c-1798198908
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; as improvements-1 (Correct)
- misalignment-2: applied — minor; NFR3 allows no second limit, so the check in the recovery goes (Simple)
- misalignment-3: applied — minor; FR3 and NFR4 name what is replaced, and AC9 names the test (Correct)

I judged the requirements plan against existing code, Task 43's requirements and the alignment set.

**Alignment set:** 13 entries, 0 dropped, 1 defect. The `applies-when` of `.cwf/docs/abstractions/central-template-pool.md` is truncated, so that entry's condition could not be read in full. The plan touches no template, so I see no effect. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`; its block is present and the trade-offs cite it by name.

**What aligns:**
- FR3 reuses Task 43's unread-place rules (warning text, JSON list, exit code, path filtering) instead of adding a new category.
- FR2 fits the existing single write path.
- The arithmetic holds. With the current layout (144-byte fixed part, NUL, padding to 8), a 4095-byte path gives an entry of 4240 bytes and a 4096-byte path gives 4248. So AC2 and AC3 agree with `BESizeFromPathLen`.
- The remote-reply baseline matches `checkReplyName` in `pkg/walker_wire.go`.

## Findings

1. **The limits on path length are not covered, and one makes `dcfhfix` discard valid entries**

   NFR3 asks for one statement of the largest *entry size*. The code also has separate limits on *path length*, which neither NFR3 nor the baseline mentions:
   - `pkg/fix_validated_entry.go:37` refuses a path over 4000 bytes. The current entry limit hides this, as no loadable path exceeds 3951 bytes. Once the limit is raised, `dcfhfix` would treat a sound entry with a path of 4001 to 4095 bytes as corrupt and drop it.
   - `pkg/recovery.go:97` sets `MaxPathLength: 4096`, which differs from the 4095 this plan defines.

   FR1 ("every command accepts") covers the first case in principle, but no criterion would catch it. AC6 says only "a long path", so a test at 3952 bytes passes. AC2 tests `dcfhfix` only for refusing the oversized entry.

   What to do:
   - Extend NFR3: the longest path is stated once, and the largest entry size and every path-length check follow from it.
   - Name 4095 bytes in AC6.
   - Add to AC2 that `dcfhfix` and the validation keep a sound entry with a 4095-byte path.

   Grade: Correct, important

2. **The path-length check in the validation would be redundant**

   In `pkg/recovery.go`, `validateEntryStructure` already refuses an entry above `format.MaxEntrySize`. If that size is derived from the longest path, as NFR3 asks, any path over 4095 bytes already fails there. The later `MaxPathLength` check then repeats it. The field is set in one place and read in one place; I found no other use in `pkg` or `cmd`.

   What to do: let the design consider removing the field and its check instead of correcting the number. The loss is a second, path-worded message for an entry that is already refused, and a field on the exported `ValidationConfig` that an outside caller of the library could set.

   Grade: Simple, minor

3. **FR3 changes a Task 43 rule while saying it follows "the rules of Task 43"**

   Task 43's NFR4 says an unread name from a remote side must be a clean path below the root and that anything else fails the command. `checkReplyName` applies the same check, including the length refusal added in Task 42, to files and to unread places. FR3 and AC5 now turn an over-long name into a warning in both lists. NFR4 here keeps only the clean-path refusal, so the change has to be inferred.

   What to do: say in FR3 or NFR4 that only the refusal for length is replaced, and that these still fail the command: a name that is not clean, one with a NUL byte, one repeated or out of order, and one listed both as a file and as unread. This also tells AC9 which existing test expectation may change (the "too long" case in `pkg/walker_wire_test.go`).

   Grade: Correct, minor

```cwf-review
state: findings
findings: 3
summary: dcfhfix has its own 4000-byte path limit that the plan misses, so raising the entry limit would make it discard sound entries with paths of 4001 to 4095 bytes; the single-source rule should cover path length as well as entry size
```