<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 48
     Window start: 0531344abedbaab5465b8ace9defdd8321541a28   Run key: 0531344abedb-1798209921
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; the return without a match comes before the check for a dry run; c- and d- say so (Correct)
- misalignment-2: applied — minor; the test uses recoveryMetaDir (Simple)

# Misalignment review: task 48, implementation-exec

First round; no prior report.

## What I checked

**Alignment set.** 7 entries, 0 dropped, **1 defect**: `central-template-pool`, `applies-when-truncated`. I read that entry's full condition in `.cwf/docs/abstractions/central-template-pool.md`. It covers templates, task types and phase-set consumers, so it does not apply here. The truncation therefore hides nothing for this change.

- `.cwf/docs/conventions/standing-requirements.md` applies, because the change adds a requirements file. The spliced block in `b-requirements-plan.md` matches the source text, and the task's own requirements start below it at FR1.
- `.cwf/docs/conventions/shell-hygiene.md` applies to the edited help and `DESIGN.md` examples. They are single short commands with no heredoc or continuation.
- `.cwf/docs/glossary.md`: no term is misused.
- The conditions of the session-hygiene, subagent-tool-selection and worktree entries are not met.

**Reuse and project patterns in the production code.**
- `ValidateEntryEdit` follows `ValidateHeaderEdit` in name, signature and place of call: before the dry-run preview in the command, and again in the library. It does not copy the two-closures-per-field table in `pkg/fix_header.go`. It tries the edit through `ApplyFieldFix` instead, so there is one field list. That fits the project's rule against parallel implementations.
- `backupSubject` is the old inline block moved out. It reuses `confineBackupDir` and `CreateBackup`.
- `runEntryRewrite` merges two near-identical functions. Entries are still written only through `writeRepairedIndex` and `TempIndexWriter`, so the single entry writing path in `CLAUDE.md` holds.
- The failed edit uses the existing `entryOutcome.fatal` channel, not a new one.
- The six deleted names are gone from all Go files. They remain only in `BACKLOG.md` and possibly in history text (one long `CHANGELOG.md` line was not shown to me).
- `docs/ARCHITECTURE.md` section 7 is still accurate.

**Considered and not raised.**
- `ProcessEntriesWithWorkflow` now has only test callers (`pkg/fix_writer_test.go`, `pkg/long_path_test.go`), like the two functions that were removed. The Constraints of `b-` keep it on purpose, so that no present test changes.
- `folderState` in the new test resembles `snapMeta` in `pkg/streaming_ab_test.go`. That file is built on Linux only, and `snapMeta` reads through links and leaves out folders. It could not serve the test with the linked backup folder, so a separate helper is justified.

## Findings

1. **A dry run without a match reports discards that the real run would not make**

   Location: `pkg/fix_run.go`, `runEntryRewrite` (lines 334-346). The `matched == 0` return sits inside `if !req.DryRun`. On a damaged index with no matching path, a dry run therefore returns `EntriesDiscarded: N`, while the real run returns 0.

   This differs from two things:
   - The existing convention that a dry-run result is the would-be count, which `TestRunFix_DryRunWritesNothing` states in `pkg/fix_run_test.go` line 175.
   - The new comment on `FixResult`, which says that an edit or remove that matches nothing "drops nothing either", with no exception for a dry run.

   Only library callers can see it, as the command prints its preview without calling `RunFix`. `c-design-plan.md` says that a dry run still reports the count, so this follows the plan; the plan is what differs from the convention.

   Fix: move `if matched == 0 { return nil }` above `if !req.DryRun`. That adds no line and removes a level of nesting. If the present behaviour is wanted, name the dry-run exception in the `FixResult` comment.

   Grade: Correct, minor

2. **`fixSubject` repeats the existing `recoveryMetaDir` helper**

   Location: `pkg/fix_entry_edit_test.go`, lines 19-25. The first half creates an empty `.dcfh` folder under `t.TempDir()`. `recoveryMetaDir` in `pkg/fix_recovery_test.go` (line 20) does the same in the same package, with the same mode and no build tag.

   Fix: `metaDir = recoveryMetaDir(t)`, which replaces four lines and changes no present test file. Nothing is lost.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 2
summary: Production code reuses the existing fix helpers well; two minor points: a library dry run of an entry edit or remove that matches nothing on a damaged index reports discarded entries although the real run discards none, and a new test helper repeats an existing one that creates an empty .dcfh folder.
```