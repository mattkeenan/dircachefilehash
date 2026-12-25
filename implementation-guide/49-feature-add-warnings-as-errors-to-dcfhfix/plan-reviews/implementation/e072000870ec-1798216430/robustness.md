<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 49
     Window start: e072000870ec1c42173335ff5e21c99b85df5bdf   Run key: e072000870ec-1798216430
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; as improvements-1, and the condition on the write root is named; TC-10 has the dry run without the option (Correct)
- robustness-2: applied — minor; as misalignment-2 (Correct)

I read the plan against b-, c- and the current code: the entry walk, `RunFix`, the backup stack, header edit, recovery, the CLI, `NewSafeEntry`, and the present tests for dry runs and long paths. I ran no tests.

These parts hold:
- **Count and end check**: every loop pass uses up one counted entry, so any discarded entry makes `len(collected)` smaller than the header count. A covered neighbour, a cut file and a count that is too low are caught too.
- **`checkWritable`**: `newFixMetaStore` does no I/O. A path of `format.MaxPathLen` fills `MaxEntrySize` exactly, so the check and the writer agree.
- **Short files**: `readIndexForFix` closes the slice panic for files shorter than their header, in recovery too.
- **Order of steps**: only failures while writing can come after the backup.
- **Mechanical findings**: the live Go references to the deleted symbols are all in the two files the plan edits.

## Findings

1. **The `backupSubject` step confines the folder where the design says it does nothing, and omits the guard for an empty write root**

   Where: Step 3, "`backupSubject`: nothing without `Backup`. Then `confineBackupDir`. On a dry run `BackupDir`, whose error is returned with the option only".

   - **Dry run without the option**: as written, `confineBackupDir` runs on every dry run, and only the `BackupDir` error depends on the option. A library dry run without the option would then newly fail if `fixes` leads outside the write root. c- says that in a dry run without the option `backupSubject` "does nothing". `TestRunFix_DryRunWritesNothing` would not notice, as it passes an empty write root.
   - **Empty write root**: the step does not mention the present `writeRoot != ""` condition. The CLI always passes `""`, and `resolveRoot("")` resolves to the current directory. Taken literally, `dcfhfix` would refuse any index whose `.dcfh` is not below the current directory.

   Fix: word the step as "nothing without `Backup`, nor on a dry run without the option. Then `confineBackupDir` if there is a write root. On a dry run return the error of `BackupDir`; else `CreateBackup`". Add a test to e- for a library dry run without the option and with an escaping `fixes` folder.

   Grade: Correct, important

2. **A strict dry run would word its error differently from the real command**

   Where: Step 4, "One helper for the dry run of the three commands … returns its error".

   c- says that for `edit` and `remove` the command puts `failed to process entries: ` in front of the error. The real path does this in `entryEdit` and `entryRemove`, after `runFixWrite`. Step 2 removes the prefix from `collectForEdit`, so an error the helper returns unchanged has none, and the same refusal reads differently with `--dry-run`.

   Fix: say that `entryEdit` and `entryRemove` add the prefix to the helper's error too, but not to `errNoMatch`.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: the backup step as worded would check the backup folder on dry runs without the option and drops the guard for an empty write root, which could make the command line refuse valid indexes; strict dry-run errors also lose their usual prefix
```