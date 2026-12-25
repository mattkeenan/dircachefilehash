<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation   Task: 48
     Window start: 67f8dd78de0b83c16207e6943f35f36fbf27fecb   Run key: 67f8dd78de0b-1798209575
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; the whole case for entry edit goes, as the default gives the same name (Simple)
- improvements-2: applied — minor; on an error only the discarded count is added, on a dry run both (Correct)

## What I checked
- **Read in full:** the d-, a-, b- and c- plans, the changeset, `pkg/fix_run.go`, `pkg/fix_entry_workflow.go`, `pkg/fix_validated_entry.go`, `pkg/fix_parse.go`, `pkg/fix_header.go` and `cmd/dcfhfix/DESIGN.md`.
- **Read in part:** `cmd/dcfhfix/main.go` (lines 95-469 and 580-794).
- **Not read:** the seven source-history artefacts. The current source settled every point below, and I base no claim on history. Two of the plan's cited paths were not supplied to me because of the path cap; I needed neither.
- **First round:** there is no earlier review of this file.

## Assessment
The plan is close to the smallest one that meets b-.

- **Reuse of the edit code:** `ValidateEntryEdit` as a trial run of `ApplyFieldFix` is smaller than copying the validate/apply pairs of `headerFieldEditors`, and the check cannot drift from the edit.
- **Deletions:** a repo-wide search of Go files finds no caller of `ProcessEntriesWithAppend` or `ProcessEntriesWithRemoval`. `ProcessEntriesWithWorkflow` is used by tests and rightly stays. `ParseUint16` and `ParseHashValue` keep live callers once `entryFieldValidators` goes.
- **Merging edit and remove:** `runEntryEdit` and `runEntryRemove` differ only in the collector, so one function is justified.

Alternatives I weighed and rejected:
- **Put `entry append` in `runEntryRewrite` too.** This saves one `backupSubject` call, but it moves the backup of `append` behind its parse and read. NFR5 says `append` behaves as before, so this loses.
- **Drop the check in the command and rely on `RunFix`.** The command's dry run returns before it calls `RunFix`, so FR1 needs the check there. It also matches `headerEdit`.

## Findings

1. **`backupOperationName` keeps a case that does nothing**

   Step 4 removes only the `json` branch of `entry edit`. What is left is `case FixOpEntryEdit: return "entry-edit"`. That equals the `default`, `string(cmd.Op)`, because `FixOpEntryEdit` is `"entry-edit"`. The plain `header-edit` return is redundant in the same way.

   Fix: remove the whole `FixOpEntryEdit` case. The function then reduces to one test (header edit with field `json` gives `"header-edit-json"`) and otherwise `string(cmd.Op)`. The stored tags do not change. `backupDescription` does need its `entry edit` case, so only the `json` branch goes there. The only loss is the explicit listing of the tag strings.

   Grade: Simple, minor

2. **"Error or dry run: add the counts" joins two cases that differ today**

   This is step 4, `runEntryRewrite`, item 2. On an error, `runEntryEdit` and `runEntryRemove` now add only `EntriesDiscarded`; `RepairsApplied` is added only on success or on a dry run. The collectors do return a partial `entriesFixed` or `entriesRemoved` with the error over the limit. Read literally, item 2 would therefore report repairs for a command that wrote nothing. c- names only `EntriesDiscarded` for the error over the limit.

   Fix: split the item. On an error, add the discarded count and return the error. On a dry run, add both counts and return. This costs one line and keeps the present behaviour.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: plan is near minimal; the backup-name function keeps a redundant entry-edit case, and the merged edit/remove step as worded would count repairs when the read fails and nothing is written
```