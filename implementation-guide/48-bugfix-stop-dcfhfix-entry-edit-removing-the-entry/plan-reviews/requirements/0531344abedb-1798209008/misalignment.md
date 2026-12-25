<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 48
     Window start: 0531344abedbaab5465b8ace9defdd8321541a28   Run key: 0531344abedb-1798209008
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; NFR3 names the header editor as the pattern (Simple)
- misalignment-2: backlog fz3C0v_tLZSO2hBxr0FRoA — important; as best-practice-1
- misalignment-3: applied — minor; with best-practice-3 (Correct)
- misalignment-4: applied — minor; with improvements-2 (Simple)
- misalignment-5: applied — minor; with robustness-5 (Correct)
- misalignment-6: applied — minor; FR6 covers the accepted forms of a time (Correct)

I checked the requirements plan against the alignment set, its six cited sources, `pkg/fix_header.go`, `pkg/fix_parse.go`, `pkg/fix_recovery.go`, the time encoding, and the existing `RunFix` tests.

**Alignment set:** the header shows `defects: 1`. The `applies-when` text of `central-template-pool` is truncated. The visible part concerns workflow templates, so it does not apply here. Of the 13 entries, only `.cwf/docs/conventions/standing-requirements.md` clearly applies. The plan's Trade-offs section follows it.

**Overlap:** none with existing functionality. The baseline claims match the code. Refusing the four fields instead of implementing them reuses `remove` and `append`, and the backlog entry allows it. `append` puts the entry at the end of the index; the loader has explicit handling for an unsorted index.

## Findings

1. **NFR3 does not name the pattern that already solves this**
   - **Where:** NFR3, FR1, FR2.
   - **What:** "Defined once, for the command and the library" already exists for the header. `headerFieldEditors` in `pkg/fix_header.go` is one table with a `validate` and an `apply` per field. `ValidateHeaderEdit` reads it for the CLI preview, `RunFix` and `ApplyHeaderEdit`. Its nil-`apply` rows are fields that are always refused with a specific message, which is what FR2 wants for `dev`, `ino`, `hash` and `hash_type`. The entry side is the odd one out, with a table in `cmd/` and a switch in `pkg/`.
   - **Do:** Have NFR3 say that entry fields follow the `headerFieldEditors` / `ValidateHeaderEdit` shape, and that `entryFieldValidators` in `cmd/dcfhfix/main.go` goes. Do not copy one part: `runHeaderEdit` validates only after `runOneFixCommand` has made the backup, which FR2 forbids for entries.

   Grade: Simple, important

2. **The existing value parsers do not meet "a value that the field cannot hold"**
   - **Where:** FR1, AC3.
   - **What:** The natural reuse is `ParseTimeValue`, but it accepts any int64 as seconds. `timeWall` (`pkg/time_encoding.go`) then shifts it into 34 bits with no range check. A time outside 1885 to about 2429 is therefore stored as a different time, with no error. A value in nanoseconds, as the present help advises, falls in this range. `ParseInt64` also accepts a negative `file_size`.
   - **Do:** State the limits in FR1 (the time range, and whether a negative size is refused). Add an out-of-range time to AC3, for example a nanosecond value. Otherwise reusing the parsers looks compliant and is not.

   Grade: Correct, important

3. **FR4 contradicts an existing test that AC7 says must not change**
   - **Where:** FR4 against AC7.
   - **What:** FR4 says that with no match, on a damaged index too, the library reports 0 repairs and no error. `TestRunFix_CapTripsOnAllThreeLoops` (`pkg/fix_run_test.go`) runs `edit` and `remove` with the unmatched path `none` on 101 unreadable entries. It requires the error "too many unfixable entries" and the discard count.
   - **Do:** Add the exception to FR4: above the limit of unreadable entries the command still ends with that error, and nothing is written.

   Grade: Correct, minor

4. **"Callers of the library" does not say which entry points are meant**
   - **Where:** FR1, FR4, Constraints.
   - **What:** `RunFix` is not the only exported route that writes. `ProcessEntriesWithWorkflow`, `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval` in `pkg/fix_entry_workflow.go` collect and write by themselves.
     - A check placed in `RunFix` alone leaves the last two unguarded, and `ProcessEntriesWithRemoval` would still write when nothing matches.
     - A no-match check placed in the shared write path would break `ProcessEntriesWithWorkflow` with an empty path set, which `pkg/fix_writer_test.go` and `pkg/long_path_test.go` rely on.
     - In this repository's Go code, the `Append` and `Removal` wrappers have no caller at all, tests included. `Workflow` is called by tests only.
   - **Do:** Say that FR1 to FR5 apply to `RunFix`, and decide on the wrappers. Removing `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval` is the simplest way to have no unguarded route. The loss is two exported functions that a user of the package outside this repository might call.

   Grade: Simple, minor

5. **`json` is both left alone and ruled out**
   - **Where:** FR1 against FR2, FR6 and AC6.
   - **What:** FR1 leaves `entry edit json` as it is: a stub that makes a backup and then fails with "not yet implemented". FR2 says a refused edit adds no backup. FR6 says the help names the seven fields "and no others", but `showHelp` and `showEntryHelp` offer `json` as a field, with examples.
   - **Do:** State the exception in FR2, and say in FR6 whether the `json` lines leave the entry help. AC6 as written ("a field that `entry edit` refuses") suggests they do. Implementing the stub is a separate backlog item (`BACKLOG.md` line 768) and should stay out.

   Grade: Correct, minor

6. **FR6 takes `DESIGN.md` as correct on time formats, but it is not**
   - **Where:** FR6, Baseline.
   - **What:** `cmd/dcfhfix/DESIGN.md` says `ctime` and `mtime` take "Unix seconds or RFC 3339". `ParseTimeValue` accepts only the UTC form ending in `Z`; an RFC 3339 time with an offset such as `+01:00` is refused.
   - **Do:** Have FR6 cover accepted formats as well as units, and correct both texts to "Unix seconds, or UTC as `2006-01-02T15:04:05Z`". Do not add a parser for this.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 6
summary: entry-field checks should follow the header editor's existing single validate/apply table; the time parser to be reused silently stores out-of-range times; and the no-match rule contradicts an existing test on badly damaged indices
```