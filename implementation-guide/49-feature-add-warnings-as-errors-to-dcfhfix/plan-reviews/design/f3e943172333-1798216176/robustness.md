<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: design   Task: 49
     Window start: f3e943172333edffaf87ba631ce659c51c6dbb97   Run key: f3e943172333-1798216176
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; as misalignment-1 (Correct)
- robustness-2: applied — minor; checkWritable looks at every entry to be written (Correct)
- robustness-3: applied — minor; the prefix goes from the library and not from the command, as a present test wants it there (Simple)

I read the design and the requirements, and checked them against `pkg/fix_entry_workflow.go`, `pkg/fix_run.go`, `pkg/fix_header.go`, `pkg/fix_recovery.go`, `pkg/fix_backup.go`, `pkg/fix_promote.go`, `pkg/temp_index_writer.go`, `pkg/format/codec.go`, `cmd/dcfhfix/main.go` and the existing fix tests. I did not read the supplied source histories. All of this is from reading; I ran no tests.

The core decision holds. Comparing the entries read, the header count and the end of the file catches each kind of damage that the requirements name:
- A discarded entry uses up one step of the count, so "read" cannot equal the count after any discard, even when the resync lands on a false entry.
- A damaged `version` field also shows up in the numbers.
- The limit of 100 still ends the walk when the count is the largest possible.
- Dropping the pre-allocation in `collectForAppend` removes the memory risk.
- The merged walk fits the existing limit test and the long-path tests.

Both points of the earlier requirements review are now in the requirements. Three gaps remain in the design.

## Findings

1. **The strict dry run has no stated point at which the backup folder is checked, and the check could leak into `header edit`**
   Where: Component Overview, `runEntryRewrite`, `backupSubject` and `runHeaderEdit`.
   - `runEntryRewrite` is described as "dry run, counts only; else backup, …". In that order a dry run never reaches `backupSubject`. The new dry-run branch there would be dead code, and AC3's index without a `.dcfh` folder would still pass.
   - `backupSubject` is shared with `runHeaderEdit`, described as "checks field and value, then makes the backup, then writes". The dry-run exit is not mentioned. If `backupSubject` runs before that exit, a library `header edit` with `DryRun`, `Backup` and the option fails for a missing `.dcfh` folder. FR6 says that the option does nothing there.
   - `confineBackupDir` returns nil when `.dcfh` is missing, so the new branch must report the `BackupDir` error itself.
   - Fix: state the order for the entry commands as checks, then `backupSubject` (which only looks in a strict dry run), then the dry-run exit, then the write. State that `runHeaderEdit` returns on a dry run before `backupSubject`.

   Grade: Correct, minor

2. **An existing entry that is too long is still refused only after the backup, and a strict dry run misses it**
   Where: Component Overview, `ParseEntryFromJSON` and `runEntryRewrite`.
   - The length check is planned only for the appended path. A version 3 index can hold a path of `MaxPathLen+1` bytes. The walk reads it without a warning, and the writer then refuses it because entries grow by 8 bytes in version 4. `TestLongPathInOldFormat` shows this case.
   - With the planned order, all three commands on such an index make a backup and then fail in `WriteSerialised`. That breaks FR5, by which a refusal that the index already shows leaves no backup. With the option, `--dry-run` succeeds where the real command refuses, which breaks FR4.
   - Fix: check the path length of all collected entries in `runEntryRewrite`, next to the check of the checksum type and before the backup and the dry-run exit. That also covers the appended entry on that path. The check in `ParseEntryFromJSON` is then needed only if `append --dry-run` without the option should refuse a long path too. Add a version 3 case to the tests.

   Grade: Correct, minor

3. **The error prefix would be printed twice for `edit` and `remove`**
   Where: Interface Design, Messages.
   - The design says that `dcfhfix` puts `failed to process entries: ` in front. `collectForEdit` already wraps errors of the walk with that text, and `entryEdit` and `entryRemove` in `cmd/dcfhfix/main.go` wrap them again. The user would see `failed to process entries: failed to process entries: read 2 of the 6 …`.
   - `entryAppend` does not wrap, so it shows the prefix once. The three commands would differ, and the documented message would be wrong for two of them.
   - Errors that do not come from the walk, such as a failed backup, get the same misleading prefix from the CLI.
   - Fix: keep the prefix in one place. The simplest is to drop the CLI wrap in `entryEdit` and `entryRemove`, since `RunFix` errors already say what failed.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the strict dry run is described as ending before the backup folder check, which could also leak into header edit; an over-long path already in a version 3 index is refused only after a backup is made, and a strict dry run misses it; the edit and remove errors would carry the same prefix twice
```