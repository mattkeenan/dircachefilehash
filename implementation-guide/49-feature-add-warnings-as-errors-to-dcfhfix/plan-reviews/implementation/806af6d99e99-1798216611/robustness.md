<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 49
     Window start: 806af6d99e992128d6cce6a090130fe1086b0049   Run key: 806af6d99e99-1798216611
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; the same, and append checks the JSON once for both runs (Correct)

I read the plan as it stands now against b- and c-, the round 2 changeset and the current code: the entry walk, `RunFix`, the backup stack, header edit, recovery, the writer's length check and the command handlers. I ran no tests.

**Round 1 fixes**
- robustness-1 is fixed. `backupSubject` now returns at once without `Backup`, and on a dry run without the option. `confineBackupDir` stays conditional on a write root.
- robustness-2 is fixed for the `failed to process entries: ` prefix. `runEntryCommand` adds it for `edit` and `remove` on both kinds of run. Two smaller cases of the same kind remain, see finding 1.

**Parts that hold**
- **Count and end check**: every pass of the walk uses up one counted entry. A discarded entry, a covered neighbour, a cut file and a wrong count therefore all show in the two numbers. An empty index gives 0 entries and an end at 0, so it passes.
- **Order in `runEntryRewrite`**: every refusal over input or index comes before the backup. Only failures while backing up or writing can follow.
- **`checkWritable`**: its limit agrees with the size check in `WriteSerialised`.
- **Recovery**: `mergeSourcesIntoEntries` skips a source when `collectForEdit` returns an error. Clearing the option in the copy of `req.Flags` is therefore needed, and it is enough.
- **Moved prefix**: only two tests expect `failed to process entries`, both in `cmd/dcfhfix/main_test.go`, and the command still adds it.
- **Mechanical findings**: the Go references to the deleted symbols are all in `pkg/fix_entry_workflow.go` and `pkg/fix_run.go`, which the plan edits. The two missing paths are the new test files.

## Findings

1. **Two dry-run errors still read differently from the real run, though Step 4 says they are the same**

   Where: Step 3, "On a dry run the error of `BackupDir`; else `CreateBackup`", and Step 4, "`entryAppend`: `ParseEntryFromJSON` before the dry-run message".

   - **Missing `.dcfh` folder**: the real run gives `failed to create backup: failed to find backup directory: could not find .dcfh directory`, as `backupSubject` and `CreateBackup` each add a prefix. A strict dry run that returns the error of `BackupDir` as it is says only `could not find .dcfh directory`. That does not tell the user that the backup is the problem, or that `--backup=false` would help.
   - **Unusable JSON for `append`**: `RunFix` puts `failed to parse JSON entry: ` in front. The new check in `entryAppend` has no prefix in the plan. If it runs only for a dry run, the two runs differ.

   Both runs still refuse in both cases, so only the text is affected.

   Fix: in `backupSubject`, wrap the dry-run error in the same text as the real one. In `entryAppend`, add the prefix that `RunFix` uses, or do the check for both kinds of run, as `entryEdit` does with `ValidateEntryEdit`.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: a strict dry run words two refusals differently from the real run (missing backup folder, unusable JSON for append), although the plan says both runs give the same error; the refusals themselves are correct
```