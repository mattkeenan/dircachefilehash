<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation   Task: 47
     Window start: 4c451f70feb2b846b89bd9a3ea014a0cddd84f7c   Run key: 4c451f70feb2-1798207077
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; as robustness-3 (Correct)
- misalignment-2: applied — minor; as robustness-4, and metaphor 7 is in Step 3 (Correct)
- misalignment-3: applied — minor; scan.go is in the list of roles (Correct)
- step-back: no — the same corrections reach the second doc; reversal: none

## What I checked

I read the plan as it stands now, the round changeset, my lens's previous report, the requirements, the alignment set, and the docs and code that the new text refers to.

The alignment set header shows `defects: 1` (`central-template-pool`, truncated `applies-when`). That entry concerns workflow templates, which this plan does not touch. `.cwf/docs/conventions/shell-hygiene.md` applies to the documented command lines, and I found no conflict with it.

All seven findings of the previous round are in the plan. These new statements agree with the code or the docs:
- `ApplyFieldFix` and `writeHeaderAndEntries` are in the files the plan names.
- `algorithmHashManager` and `hashJobStart` have no user outside `pkg/algorithm_hash_manager.go` and tests, so deleting the two `CLAUDE.md` sections is right.
- `indexLockTimeout` is only assigned, never read.
- dcfh sets no `ControlPath`.
- The backlog entries the plan names exist. The colocated wrapper is in `1V1eycSTpAESDEnTJFhp8Q`.
- `CLAUDE.md` is at 651 lines now, so the "At most 651 lines" limit leaves no room to grow.

I did not re-run the `dcfhfix` experiments that the plan marks "all tried", and I did not check the owner's decision of 2026-06-09 against a source in the repository.

## Findings

1. **The lock contradiction is corrected in `CLAUDE.md` but not in `docs/ARCHITECTURE.md`**
   Step 2 now corrects "Memory Protection and Locking Mechanism", which says that the write side of the lock is unused and then that `Cleanup()` uses it. `docs/ARCHITECTURE.md` §3, metaphor 6, says the same in nearly the same words ("the writer side of the lock has no producer in production code", then "`mmapIndexFile.Cleanup()` takes the write lock"). Step 3 and "Files to Modify" list only metaphors 2, 3 and 5. FR5 says that where both docs say the same thing, both are corrected in place. Fix: add metaphor 6 to Step 3 and to the "Files to Modify" line.
   Grade: Correct, minor

2. **The "Critical Constraints" exception leaves out a second writer, and `docs/ARCHITECTURE.md` makes the same claim**
   Step 2 names `dcfhfix header edit` as the exception to constraints 1 and 3. `createEmptyIndex` in `pkg/index.go` is another one. It opens `main.idx` itself with `os.Create`, maps it `PROT_READ|PROT_WRITE`, and writes the header there, with no temp file and no rename. It is called from `pkg/metastore.go` and `pkg/index_loading.go`. It writes no entries, so constraint 1 holds for it, but constraint 2 ("Main/Cache: Read-only mmap") and constraint 3 do not. In `docs/ARCHITECTURE.md`, metaphor 7 says "Writes never mutate `main.idx` or `cache.idx` in place" and that the pipeline drains through `TempIndexWriter`. Step 3 plans no change there. Fix: name the empty index in Step 2 as the exception to constraints 2 and 3, and add metaphor 7 to Step 3 with both exceptions (the empty index is written directly; `header edit` uses its own writer, then a rename).
   Grade: Correct, minor

3. **The `scan.go` row in `docs/ARCHITECTURE.md` will contradict the new `scan_types.go` row**
   Step 3 adds a row for `scan_types.go`, `scan_symlinks.go` and `scan_context.go`. The existing row for `pkg/scan.go` claims "symlink traversal + scan-supporting types (`scannedPath`, `hashJobStart`)". `scannedPath` is in `pkg/scan_types.go`, and `hashJobStart` is in `pkg/algorithm_hash_manager.go`, whose row the plan deletes. `scan.go` is not in the list of roles to correct. Fix: add `scan.go` to that list, cut its row to the directory walk, and drop `hashJobStart`.
   Grade: Correct, minor

One remark outside my lens, not counted: Step 5 suggests an alias with its own `ControlPath`. ssh takes the first value it finds, so the alias block must stand before the `Host *` block that the same doc recommends. The new text should say so.

```cwf-review
state: findings
findings: 3
summary: Earlier findings are fixed, but the architecture doc keeps a lock contradiction and a wrong scan file description that the plan corrects or creates elsewhere, and the index-writing rules omit that a new empty main index is written directly without temp file or rename
```