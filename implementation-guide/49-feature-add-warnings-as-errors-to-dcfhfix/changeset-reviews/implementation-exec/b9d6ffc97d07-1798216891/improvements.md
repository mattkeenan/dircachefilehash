<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation-exec   Task: 49
     Window start: b9d6ffc97d071ebfeeff83b83fa19b13d47ed288   Run key: b9d6ffc97d07-1798216891
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: declined — minor; whether the json form is to be built or removed is a question of its own, and this task only took its backup away (Simple)
- improvements-2: applied — minor; the variables go (Simple)
- improvements-3: applied — minor; two plain functions (Simple)
- improvements-4: applied — minor; corruptAt is used (Efficient)
- improvements-5: applied — minor; runFixRequest is used (Efficient)

I read the whole changeset, then compared the new and changed code with what already exists in `pkg/fix_*.go`, `pkg/temp_index_writer.go`, `cmd/dcfhfix/main.go` and the test helpers of both packages. I ran no build or tests; everything here comes from reading.

**What is done well**
- The production diff mostly consolidates. Three walks become one, and `readIndexForFix` replaces the three hand-written read-and-size checks in `collectForEdit`, `collectForAppend`, `collectForRemoval`, plus the one in `ApplyHeaderEdit`.
- `checkWritable` reuses `newFixMetaStore`, and `pathTooLongError` is shared with the writer.
- `backupSubject` reuses `BackupDir` and `confineBackupDir`.
- `runEntryCommand` replaces three copies of the same error handling in the command.
- None of the deleted functions I searched for is still named in a Go file.

**Checked, and not raised**
- `ProcessEntriesWithWorkflow` is called by tests only. The design keeps it on purpose, because the present tests must not change.
- `capExceeded` now has one production caller, but `TestCapExceeded_Boundary` pins it, so the same constraint applies.
- `checkEntryRegionAccess` cannot replace `readIndexForFix`, because it refuses unknown versions, which `header edit` must be able to repair.
- `raiseCount` in `cmd/dcfhfix/strict_test.go` is in another package, so it cannot use the helpers of `pkg`.
- The `pathsDesc` and `jsonDesc` logic repeated in `main.go` is older than this task.

## Findings

1. **The `header edit json` stub needs only one table entry**

   The changeset takes the backup away from this form, so all that is left of it is a fixed error. That error still has its own code in four places:
   - the branch at the top of `runHeaderEdit` (`pkg/fix_run.go:296`)
   - `headerEditJSON` (`cmd/dcfhfix/main.go:607`)
   - the branch in `headerEdit` (`main.go:580`)
   - the branch in `handleHeaderCommand` (`main.go:405`)

   `headerFieldEditors` in `pkg/fix_header.go` already has validate-only entries for fields that always fail: `entry_count`, `checksum` and `byte_order`. `entry edit json` is refused in the same way, inside its validator (`pkg/fix_validated_entry.go:145`).

   A `"json"` entry whose `validate` returns "header edit JSON not yet implemented" would replace all four. `headerEdit` and `runHeaderEdit` both call `ValidateHeaderEdit` before anything else, so the error text, the dry run and the absence of a backup stay the same. The new "header json" test would still hold. What is lost is a ready place to hook in a later JSON implementation.

   Grade: Simple, minor

2. **`field` and `value` in `runEntryRewrite` are not needed**

   `pkg/fix_run.go:321` declares two variables, and only the edit case fills them. `processSingleEntry` reads field and value only for a path that is in `pathSet`, and `pathSet` is nil for append and remove. `collectForEdit(dest, pathSet, cmd.Field, cmd.Value, req.Flags)` therefore gives the same result. The edit case shrinks to `pathSet = makePathSet(cmd.Paths)`, and the comment on `pathSet` already explains why this is safe.

   Grade: Simple, minor

3. **`setup` in `TestRefusedBeforeTheBackup` builds maps that nothing needs**

   In `pkg/fix_strict_test.go:217-231`, `setup` returns a map that holds the same function under every command name. So `unknownType[name]`, `longInV3["edit"]` and `longInV3["append"]` always give the one function that was passed in. Assign the two functions directly to `unknownType` and `longInV3`, and pass them to `check`. The helper and its loop (7 lines) go, and no coverage is lost.

   Grade: Simple, minor

4. **`changeIndex` duplicates `corruptAt`**

   `changeIndex` (`pkg/fix_strict_test.go:42`) reads an index, applies a function to its bytes and writes it back. `corruptAt` (`pkg/index_drop_test.go:94`) does the same in the same package. `named_paths_test.go`, `streaming_ab_test.go` and `update_paths_test.go` already use it.

   The only difference is that the callback of `corruptAt` returns the bytes. The three callers here (`setEntrySize`, `setEntryCount` and the unknown checksum type) would each add `return data`. The file mode passed to `os.WriteFile` differs too, but it has no effect on a file that exists.

   Grade: Efficient, minor

5. **`TestAppend_LargestCount` repeats `runFixRequest`**

   `pkg/fix_strict_test.go:373` builds the `IndexRef` slice and calls `RunFix` with an empty write root and `io.Discard`. That is what `runFixRequest(subject, "", req)` does (`pkg/fix_entry_edit_test.go:90`), and the rest of the file uses it. The only difference is `t.Context()` instead of `context.Background()`, which does not matter here. With the helper, the `io` import of the file goes too, as this is its only use.

   Grade: Efficient, minor

```cwf-review
state: findings
findings: 5
summary: production code mostly consolidates; the unfinished JSON form of header edit keeps four special cases where one validate-only table entry would do, two variables in the entry rewrite are redundant, and the new tests duplicate two existing helpers and build needless maps
```