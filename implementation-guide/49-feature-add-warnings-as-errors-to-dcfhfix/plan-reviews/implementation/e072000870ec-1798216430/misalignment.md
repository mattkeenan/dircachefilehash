<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation   Task: 49
     Window start: e072000870ec1c42173335ff5e21c99b85df5bdf   Run key: e072000870ec-1798216430
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; as improvements-1 (Correct)
- misalignment-2: applied — minor; runEntryCommand gives the same error in both runs (Correct)

I checked the plan against the code it changes: `pkg/fix_entry_workflow.go`, `fix_run.go`, `fix_header.go`, `fix_recovery.go`, `fix_options.go`, `fix_backup.go`, `temp_index_writer.go` and `cmd/dcfhfix/main.go`. I also checked it against the design, the requirements and the alignment set.

**Reuse is sound**
- The walk of `entry edit` serves all three commands, and recovery already uses `collectForEdit` with an empty path set the same way.
- `newFixMetaStore` does no I/O and already carries the error text for an unknown checksum type, so reusing it in `checkWritable` is right.
- `BackupDir`, `confineBackupDir`, `CreateBackup`, `ParseEntryFromJSON`, `runFixWrite` and `errNoMatch` are reused, not rebuilt.
- `readIndexForFix` has two live callers and replaces the size check repeated in the collectors and in `ApplyHeaderEdit`.
- `checkWritable` has one caller. It is still justified, because it must run before the backup and the writer's own check runs after it. It repeats the writer's path-length message once, which is below the Rule of Three.

**Mechanical findings**
- The two path advisories are new test files.
- In Go files, the symbols under **Deletes** are referenced only in `pkg/fix_entry_workflow.go` and `pkg/fix_run.go`, both of which the plan changes. The other hits are task history and `BACKLOG.md`.

**Alignment set**
- It has one defect: `central-template-pool` has a truncated `applies-when`. That entry is about workflow templates and does not bear on this plan. Nothing was dropped.
- The only entry whose condition is met is `.cwf/docs/conventions/standing-requirements.md`, and the trade-offs follow it.

## Findings

1. **`backupSubject` checks confinement on a dry run without the option, against the design**
   Step 3 says: nothing without `Backup`, then `confineBackupDir`, then on a dry run `BackupDir`, "whose error is returned with the option only". Only the `BackupDir` error depends on the option.
   - So a plain dry run through `RunFix` with a write root would now fail if the `fixes` folder leads outside it. Today `backupSubject` returns at once on any dry run.
   - The design says that in a dry run without the option, `backupSubject` "does nothing". FR5 does not list this as a change for everybody.
   - `TestRunFix_DryRunWritesNothing` would not catch it, because it passes an empty write root.
   - Fix: return early if `!req.Backup`, or if `req.DryRun` and not `WarningsAsErrors`. Then confine; on a dry run return the error of `BackupDir`, else call `CreateBackup`. This is also simpler, as the error no longer needs its own condition.

   Grade: Correct, important

2. **The dry-run helper does not say where the `failed to process entries: ` prefix comes from**
   Step 4 has one helper for all three commands that "calls `runFixWrite` and returns its error, or `errNoMatch`".
   - The design's Messages section says the command puts that prefix in front for `edit` and `remove`. Step 2 removes it from `collectForEdit`.
   - As written, a strict dry run of `edit` or `remove` prints the refusal without the prefix, while the real run prints it.
   - The caller cannot simply wrap what the helper returns, because `errNoMatch` is not prefixed in the real run.
   - Fix: state in Step 4 that `edit` and `remove` prefix the `runFixWrite` error but not `errNoMatch`, and `append` prefixes neither. For example, the helper can return the result and the error, and each command then uses the same handling as its real run.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: a dry run without the new option would start failing on a backup folder outside the write root, though the design says it does nothing there; and the shared dry-run helper leaves out the error prefix that real edit and remove runs print
```
