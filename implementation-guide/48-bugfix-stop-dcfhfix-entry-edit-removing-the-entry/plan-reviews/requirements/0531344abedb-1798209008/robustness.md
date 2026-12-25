<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 48
     Window start: 0531344abedbaab5465b8ace9defdd8321541a28   Run key: 0531344abedb-1798209008
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: backlog fz3C0v_tLZSO2hBxr0FRoA — important; as best-practice-1
- robustness-2: applied — minor; FR3 and FR5 are split as proposed (Correct)
- robustness-3: applied — minor; the limit is named in FR4, and the error says that the index was not changed (Correct)
- robustness-4: applied — minor; FR5 excepts both options, the constraints name the dry run without a match (Correct)
- robustness-5: applied — minor; the json form still fails, but without a backup, and leaves the entry help (Correct)

I read the plan and checked it against `pkg/fix_run.go`, `fix_entry_workflow.go`, `fix_validated_entry.go`, `fix_parse.go`, `fix_backup.go`, `fix_promote.go`, `fix_recovery.go`, `time_encoding.go`, `cmd/dcfhfix/main.go`, `DESIGN.md` and the existing fix tests. I ran no code and did not open the supplied source histories; the findings rest on the current code.

The baseline claims hold:
- The two field lists disagree.
- `ApplyFieldFix` failures drop the entry.
- The backup is taken before the read.
- A no-match command still writes the index.

Refusing the four fields is sound, and the main loss path is covered by testable criteria. The gaps are at the edges.

## Findings

1. **"A value that the field cannot hold" is undefined, and the present parsers do not enforce it for times**

   Where: FR1, AC3. `ParseTimeValue` accepts any int64 as Unix seconds. `timeWall` then shifts it into a 34-bit seconds field with no range check, so an out-of-range value wraps silently to a wrong time. The most likely such value is a nanosecond timestamp, which the present help tells users to give ("Unix nanoseconds"). `entry edit mtime 1700000000000000000 f` therefore reports success and stores garbage. ISO dates before 1885 or after about 2429 wrap too. `file_size` also accepts negative numbers.

   As written, an implementer can reuse the parsers, test AC3 with `abc`, and pass while FR1 is unmet.

   Fix: state the limits in FR1. Times must fit the range of the index format (1885 to about 2429), and `file_size` must be 0 or more. Have AC3 name the cases: unparsable text, a nanosecond timestamp, a date outside the range, a negative size, and a `uid` above 32 bits. Note that `ParseTimeValue` is shared with `entry append`, which NFR5 says must behave as before, so say whether the check applies there too.

   Grade: Correct, important

2. **FR3 promises more than can be met, and contradicts the Constraints**

   Where: FR3, against FR5 and the first Constraint.
   - "Fails for any other reason … before anything is written" cannot hold for a failure during the write, such as a full disk or a failed rename. By then FR5 has already made the backup, and `PromoteRepairedIndex` may have left a `.pre-fix` file.
   - "It never drops the entry that it was asked to change" is false when two paths are named, one matches, and the other's entry is unreadable. The accepted `tw79jSm…` behaviour then drops the second one.

   Fix: split FR3. A failure to apply the edit to a matched, readable entry ends the command before the backup and the write. A failure while writing leaves the index as it was and removes the temp file; a backup or `.pre-fix` file may remain. Limit "never drops" to entries that can be read, and add an acceptance criterion for the write failure.

   Grade: Correct, minor

3. **The no-match case on a damaged index leaves the messages and the counts undefined**

   Where: FR4, AC4.
   - The walk prints "entry N unfixable, discarding" and raises `EntriesDiscarded` as it goes. Under FR4 nothing is discarded in this case, so a user of a repair tool is told that entries were dropped when they were not.
   - With more than 100 unreadable entries the walk ends with "too many unfixable entries", not "no matching entries found". `TestRunFix_CapTripsOnAllThreeLoops` pins that error for a path that matches nothing, so FR4 read literally conflicts with AC7.

   Fix: say in FR4 that the cap error takes precedence and also writes nothing. Say what the warning and `EntriesDiscarded` mean when nothing is written; for example, the final error could state that the index was not changed. Add the over-the-cap index to AC4.

   Grade: Correct, minor

4. **`--dry-run` and `--backup=false` are not covered by FR4 and FR5**

   Where: FR4, FR5, AC4, AC5. The CLI's `--dry-run` never reads the index: it prints "Would edit …" and exits 0 even if no path matches. FR4 says without exception that the command fails when no path matches. FR5 says without exception that a backup is made on a match, which is wrong for `--dry-run` and `--backup=false`.

   Fix: state either that `--dry-run` stays a preview that does not check the paths, or that it must report no match. Add "unless `--dry-run` or `--backup=false` is given" to FR5.

   Grade: Correct, minor

5. **`entry edit json` is left out in a way that conflicts with FR6 and the user story**

   Where: FR1 ("not touched"), FR6, AC6. The help offers `json` as a field, with examples, but the command always fails with "not yet implemented", and it adds a backup first. Two things follow:
   - FR6 ("name the fields of FR1 … and no others") means the `json` help goes, while FR1 reads as if it stays.
   - A failed `json` edit still puts a backup on the stack, so the next `fixes pop` restores that copy and not the state before the last real edit. The user story and AC4 want to rule out this fault.

   Fix: say in FR6 whether the `json` lines leave the help. Then either include the `json` form in FR2 (refused before the backup), or record the leftover backup as a known limit, so that `DESIGN.md` does not lose its warning about failed `entry` commands while one case remains.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 5
summary: out-of-range time values, such as the nanoseconds the old help asks for, wrap silently to a wrong time and the plan sets no limits; smaller gaps in write-failure, damaged-index, dry-run and json-edit behaviour
```