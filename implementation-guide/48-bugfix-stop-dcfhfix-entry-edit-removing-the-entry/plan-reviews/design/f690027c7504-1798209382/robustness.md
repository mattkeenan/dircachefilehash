<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: design   Task: 48
     Window start: f690027c750450c849f371a47519a6a628f7695a   Run key: f690027c7504-1798209382
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; ApplyFieldFix wraps the error of the parser with the name of the field, and an unknown name is escaped (Correct)
- robustness-2: applied — minor; without a match the count is not added, as nothing was dropped (Correct)

I read the design against b-, `pkg/fix_run.go`, `pkg/fix_entry_workflow.go`, `pkg/fix_validated_entry.go`, `pkg/fix_parse.go`, `pkg/fix_backup.go`, `cmd/dcfhfix/main.go` and the existing fix tests. I ran no tests and did not open the two source-history artefacts, because the current source answered every question.

These parts hold:
- **Check by trial**: every parser in `ApplyFieldFix` depends only on the value, never on the entry. A trial on an empty entry therefore gives the same answer as the real edit.
- **Order of a write**: read, backup, write is sound. If the index vanishes or cannot be copied after the read, `CreateBackup` fails and nothing is written. The "too many unfixable entries" error is now raised before any backup.
- **`fatal` in the walk**: `processAllEntriesWorkflow` already passes it on, and `collectForEdit` then returns no entries. The recovery and the conversion pass an empty path set, so they never reach `ApplyFieldFix`.
- **Removed functions**: `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval` have no caller in `pkg/` or `cmd/`, tests included.
- **Dry run**: `TestRunFix_DryRunWritesNothing` expects `RepairsApplied` 1. `writeMatched` must still let the would-be count through; the Data Flow allows this.

## Findings

1. **The field name can drop out of the error for a bad value**

   Location: "Existing code" (`errWrap` goes) and "Refused fields".

   FR2 says the error names the field. Today only `errWrap` in `cmd/dcfhfix/main.go` adds "invalid <field> value". The seven editable cases of `ApplyFieldFix` return the bare parser error, for example `strconv.ParseUint: parsing "x": invalid syntax`, or the time-format text. The design moves the messages for refused fields into the library, but does not say that this wrapping moves too. If it is missed, a `RunFix` request with several edits gives an error that does not show which one was wrong. AC3 only asks for "an error", so its test would not catch it.

   Fix: state that `ApplyFieldFix` wraps each parser error with the field name. State also that the "unknown entry field" message quotes the name with `%q`. The design mentions escaping only for `ParseBoolValue`, while NFR4 asks for it on the field name too.

   Grade: Correct, minor

2. **`EntriesDiscarded` reports losses that did not happen when nothing matched**

   Location: "Interface Design", the `RunFix` bullet and the bullet on the "discarding" warning.

   Without a match, `RunFix` returns no error but a non-zero `EntriesDiscarded`, although nothing was dropped. The field is documented as "entries dropped as unfixable during a walk". The design says "the final error corrects it", but only the command has that error; a library caller gets none. In a request with several commands the counts add up. A non-matching edit followed by a matching one on a damaged index counts the same entries twice, and the caller cannot tell which were lost. A dry run differs, because there the caller knows that nothing is written.

   Fix: do not add the count when nothing matched and nothing was written. Keep it on the limit error, which `TestRunFix_CapTripsOnAllThreeLoops` requires, and on a dry run. If the present choice stays, change the comment on `FixResult` to "could not be read; dropped only if the command wrote", and limit the "final error corrects it" rationale to the command.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: design is sound on write order and failure paths; two minor gaps: value-parse errors may lose the field name once the command's wrapper is deleted, and the library reports discarded entries although an edit or remove without a match wrote nothing
```