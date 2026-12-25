<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 50
     Window start: 9114636601d9b04b36ed434e4a1a6417ac038d43   Run key: 9114636601d9-1798224803
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; updateOutput builds the shared part (Simple)
- misalignment-2: applied — minor; -v gives the paths, the time and the totals (Useful)
- misalignment-3: applied — minor; corruptAt with a case of the shared table (Simple)

# Misalignment review: Task 50 changeset (implementation-exec)

First round, so there is no prior report. I read the changeset, the alignment set and the touched source as it stands.

**Alignment set.** The header shows `dropped: 0` and `defects: 1`: the `applies-when` of `central-template-pool` is truncated. I read the full condition in `.cwf/docs/abstractions/central-template-pool.md`. It covers workflow-file templates and consumers of `phase_set`. This change touches neither, so the defect hides nothing here.

- `standing-requirements` applies. The block in `b-requirements-plan.md` matches `.cwf/docs/conventions/standing-requirements.md`, and the trade-offs name the objectives they trade.
- Session hygiene, shell hygiene, subagent tool selection and worktree process: their conditions are not met.

**What matches the project:**
- **One pipeline.** The dry run reuses `runUpdatePipeline`, and `drainRetired` is extracted from `runWriteStage` instead of adding a second loop. `TempIndexWriter` stays the only writer of a new index, as CLAUDE.md requires.
- **Reused parts.**
  - `changeCollector` supplies the lists.
  - `updateWarningError` carries the warnings.
  - `NewBinaryEntrySkiplistIterator(ctx, nil, "empty")` is the existing idiom for an empty base.
  - `SanitiseLabel` and `outputJSONTo` do the output.
- **State of a run.** `ScanRun.dryRun` sits beside `needUnreadList`, which is where per-run state already lives.
- **Size check.** `checkEntrySizes` is moved, not copied.
- **`ignore` file.** `CreateMetaStore` creates it with the same stat-then-create-with-warning shape as `main.idx`. That fits the documented split between `CreateMetaStore` and `OpenMetaStore`.
- **Wording.** The `DRY RUN:` marker and the "Would ..." lines follow `cmd/dcfh/snapshot.go` and `cmd/dcfhfix/main.go`. `omitzero` with a never-nil list has a precedent in `pkg/wire.go` and `pkg/wire_handler.go`.
- **Tests.** They mostly use the present helpers (`baseRepo`, `entriesOf`, `folderState`, `assertFolder`, `unreadSide`, `recordHashes`).

There are three divergences, all minor.

## Findings

1. **The JSON envelope of `update` is built twice**

   `renderDryRun` (`cmd/dcfh/update.go:203`) repeats the `UpdateOutput` literal of `renderUpdateResult` (`cmd/dcfh/update.go:175`). Seven fields are the same: `Success`, `Repository`, `PathsUpdated`, `FileCount`, `TotalSize`, `TimeElapsed` and `Warnings`. The project's precedent is `outputDiffJSON` (`cmd/dcfh/common.go:512`), which exists so that two paths do not drift on field names. FR5 also defines the dry-run JSON as that of `update` plus four keys. A field added to one literal later would be missing from the other. Fix: build the shared part once and let the dry run set `Message` and its four fields. With only two copies, leaving it is defensible under the Rule of Three.

   Grade: Simple, minor

2. **`-v` loses its details in a dry run**

   With `-v`, a real update lists the path arguments (`cmd/dcfh/update.go:104`) and prints the elapsed time, file count and total size (`cmd/dcfh/update.go:191`). The dry run prints none of these for people, although `result` has the totals and the JSON shows them. Only "Scanning directory..." remains. The design keeps that line on purpose but does not say that the rest is dropped. Fix: print the totals under `flagVerbose > 0` in `renderDryRun`, or record the omission as intended.

   Grade: Useful, minor

3. **`damageFile` repeats a present test helper**

   `damageFile` (`pkg/update_dry_run_test.go:82`) overwrites an index with bytes that do not load. `corruptAt` (`pkg/index_drop_test.go:94`) already rewrites an index file through a function. The sibling tests on damaged index files use it with the shared `corruptions` table (`pkg/update_paths_test.go:876`). Fix: call `corruptAt` with one of those cases. That removes a helper and tests a realistic damaged index instead of a 7-byte file.

   Grade: Simple, minor

I ran no build or tests, as this lens has no Bash. No finding depends on one.

```cwf-review
state: findings
findings: 3
summary: the dry run reuses the update pipeline well; minor: the update JSON envelope is built in two places and can drift, -v details are missing in a dry run, and a test helper repeats the existing index-corruption one
```