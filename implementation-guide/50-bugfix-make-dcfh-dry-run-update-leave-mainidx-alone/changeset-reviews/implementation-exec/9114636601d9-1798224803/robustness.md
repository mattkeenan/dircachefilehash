<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation-exec   Task: 50
     Window start: 9114636601d9b04b36ed434e4a1a6417ac038d43   Run key: 9114636601d9-1798224803
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; as security-1 (Correct)
- robustness-2: applied — minor; the warning says that main.idx would be replaced, and the last line speaks of entries (Correct)

# Robustness review: Task 50, implementation-exec

I read the whole changeset and the code it relies on: index loading and its memo, the mapping life cycle, the comparison sink, the hash pool, the temp writer, the ignore manager, opening and creating a store, the ssh path, and the command. I ran no tests. Both findings come from reading the code.

**Sound**

- **Writes in the meta dir.** I checked each write on the update path.
  - The empty `main.idx`, the temp file and its deferred removal, the rename, the `cache.idx` removal and rewrite, and the clean-up are all skipped in a dry run.
  - Not generating a temp name avoids deleting the file of a real update that runs in the same second.
- **Missing `main.idx`.** `os.IsNotExist` does not unwrap errors, but `loadIndexShared` returns the raw `os.Stat` error, so both new checks work.
- **`runWriteStage` / `drainRetired` split.** The writer is closed exactly once on every path, and the `Close` error is still returned with the totals.
- **Cancellation.** The `ctx.Err()` check comes before the dry-run return, so a partial preview is never reported as success.
- **Unreadable files.** They are dropped from the lists after all stages have ended, as for the interactive tree.
- **Ignore file.** Opening first and testing the error replaces a stat-then-open race. A dangling symlink no longer causes a write when a repository is opened.
- **JSON lists.** They are normalised to `[]`. In the command, the paths are rendered before the deferred `repo.Close()`.

## Findings

1. **Deleted paths are read after their mapping is unmapped**

   Location: `pkg/update_dry_run_test.go`, helper `dryRun`, and its use in `TestDryRunForetellsUpdate`.

   - **Cause.** `dryRun` calls `repo.Close()` and then returns `res`. `UpdateResult.Deleted` and the `DeletedSizes` keys are zero-copy strings into the `main.idx` mapping. The comment on `scanWriteSink` says they "must not outlive MetaStore.Close". `Close` drops the only reference, which unmaps the file.
   - **Effect.** The test then sorts and compares `got.Deleted`, which reads unmapped memory in every "main sound" case. If it passes, the likely reason is that the real `Apply` in between maps the same file at the same address again. If the address is not reused, the result is a fatal fault that ends the whole `pkg` test binary, or a comparison against other bytes. `Added` and `Modified` are heap strings and are not affected.
   - **Wider exposure.** `ApplyRequest.DryRun` makes these lists the main result of a public library call. Neither its comment nor that of `UpdateResult` mentions the lifetime, so a library caller can make the same mistake.
   - **Fix.** Clone the path for `OpDeleted` where it is recorded (`scanWriteSink.record` or `changeCollector.add`). `diffComparisonSink.recordDeleted` already does this, for this reason. It costs one small copy per deleted file, only when changes are collected, and it fixes the test and the library together. The `scanWriteSink` comment then needs an update. Cloning only in the test helper would leave the library exposed.

   Grade: Correct, important

2. **"Nothing would change in main.idx" is wrong for a damaged index and an empty tree**

   Location: `cmd/dcfh/update.go`, `renderDryRun`, the zero-changes branch, together with the damaged-index branch in `updateFullRepository`.

   - **Cause.** With an unreadable `main.idx` and no paths, the base counts as empty. If the scan finds no files, for example at the empty mount point the help text mentions, all three lists are empty.
   - **Effect.** The command prints "Nothing would change in main.idx". The real update would replace the damaged file with a valid empty index, and so discard entries that `dcfhfix` might still recover. The warning says only that every file counts as new, not that the file would be replaced.
   - **Fix.** Make the warning say so, for example "main.idx cannot be read and would be replaced; every file counts as new: …". The case is rare, so a wording change is enough. The test looks for "every file counts as new", which this keeps.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: deleted paths returned by a dry run point into the main.idx mapping and the new test reads them after the store is closed, which can crash the test binary; with a damaged index and an empty tree the preview wrongly says nothing would change
```