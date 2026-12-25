<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation-exec   Task: 49
     Window start: b9d6ffc97d071ebfeeff83b83fa19b13d47ed288   Run key: b9d6ffc97d07-1798216891
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; the test is skipped if there is a .dcfh folder above it (Correct)

# Robustness review: Task 49, implementation-exec changeset (first round)

I read the changeset and the present state of these files:
- `pkg/fix_entry_workflow.go`, `pkg/fix_run.go`, `pkg/fix_recovery.go`, `pkg/fix_header.go`
- `pkg/fix_backup.go`, `pkg/fix_promote.go`, `pkg/fix_validated_entry.go`, `pkg/temp_index_writer.go`
- `pkg/format/codec.go`, `pkg/format/transcode.go`
- the entry commands in `cmd/dcfhfix/main.go`

This was a review by reading. I ran no test, and nothing below says that the suite passes.

## What I checked

**The comparison after the walk** (`collectForEdit`)
- Each step of the walk adds at most one entry, and `end` moves only after an entry that was read. So "count equal and `end` at the end of the file" cannot hold if an entry was skipped, covered by a neighbour, cut off or left uncounted.
- `collectEntryRefs` and `TranscodeLegacyIndex` apply the same rule, so an index that they load is not refused here.
- The empty index from `createEmptyIndex` (count 0, header only) passes.

**Short files** (`readIndexForFix`)
- The size check for the file's version comes before the slice, so a v3 or v4 file of 88 to 103 bytes is now an error and not a panic. This covers `header edit`, and recovery skips such a source.
- An unknown version is let through on purpose. Its entries then fail one by one.

**Memory**
- The count in the header no longer sizes an allocation for `append`.

**Order of effects** (`runEntryRewrite`)
- The order is parse, read, compare, `checkWritable`, confine and back up, write. A strict refusal returns before `backupSubject`, so it leaves no backup, `.pre-fix` file or temp file.
- `checkWritable` covers both refusals that `writeRepairedIndex` can raise from its input: the checksum type and the path length. It also covers v3 paths that are too long for v4.

**Strict dry run**
- It uses the same route as the real command, and its error text for a missing `.dcfh` is the same. Failures while writing are excluded by the requirements.

**Recovery**
- The option is cleared in a copy of the flags, so a damaged source is not skipped as a whole.

**Guards that could never fire**
- I found none in the new code. The writer keeps its own length check for the other pipelines, and the JSON check in the command is needed for a plain dry run.

## Findings

1. **A new test can write a backup into a real repository above the temp folder**

   Location: `pkg/fix_strict_test.go`, `TestStrict_DryRunLooksForTheBackupFolder`.

   - The test assumes that no `.dcfh` folder exists anywhere above `t.TempDir()`. `BackupDir` walks up to the root of the file system, so a stray `/tmp/.dcfh`, or a `TMPDIR` inside a repository, breaks that assumption.
   - The test then does more than fail. Its real run (`req.DryRun = false`, `Backup: true`, no write root) puts the four-entry fixture on that repository's `fixes/main` stack.
   - `ListBackups` accepts any metadata whose backup file lies in the stack folder and does not compare `IndexFile`. A later `dcfhfix main fixes pop` there would restore the fixture over the real `main.idx`.
   - `assertFolder` looks only at the test's own folder, so it does not report the write.
   - `TestDiscoverRepository_NotFound` in `pkg/dircache_test.go` already allows for a host with such a folder.
   - Fix: skip the test before the first run if `BackupDir(subject)` succeeds.

   Grade: Correct, minor

## Noted, not counted as findings

- `header edit` still makes its backup before `ApplyHeaderEdit` finds a file that is too small or has a wrong signature. The requirements list this as a constraint, and the backup is a true copy of the index.
- `entry append` accepts a JSON path with a NUL character. That is existing behaviour of `ParseEntryFromJSON`. A path that starts with NUL is written as an entry that reads back as empty, so the next strict command would refuse an index that `dcfhfix` itself wrote. `checkWritable`, or the JSON parser, would be a natural place to refuse it.

```cwf-review
state: findings
findings: 1
summary: production error paths are sound; one new test, if a .dcfh folder exists above the temp folder, fails and leaves a fixture index on that real repository's backup stack
```