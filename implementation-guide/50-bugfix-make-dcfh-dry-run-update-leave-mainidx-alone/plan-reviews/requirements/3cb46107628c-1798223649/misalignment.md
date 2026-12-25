<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 50
     Window start: 3cb46107628cba3f3b696fd7f32061c98a637517   Run key: 3cb46107628c-1798223649
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; as improvements-1 (Simple)
- misalignment-2: applied — minor; AC5 names the message apart from the totals (Correct)

I reviewed the current `b-requirements-plan.md` as round 2, using the corrected input file. I read the round 1 misalignment report, the fix-round changeset, the alignment set and `a-task-plan.md`. I checked the plan's claims against `cmd/dcfh/update.go`, `cmd/dcfh/common.go`, `cmd/dcfh/snapshot.go`, `cmd/dcfh/dupes.go`, `pkg/repo.go`, `pkg/repo_local.go`, `pkg/update.go`, `pkg/pipeline_update.go`, `pkg/comparison_sink.go`, `pkg/index_loading.go`, `pkg/binary_entry_interface.go` and `BACKLOG.md`. I ran no tests. I did not open the two source-history files, as no conclusion here rests on them.

**Round 1 findings**: all six are resolved in the current text.
- AC2 now compares the entries of `main.idx` before and after the real update, not `dcfh diff`.
- FR2 defines a change by what the update does to the entry.
- `status` is described as listing content changes only.
- The backlog entry `ySDqq0U4Jb-Cm84hX4KYgw` is cited, and the plan retires it with this task.
- FR5 requires a truthful `message` and empty lists as `[]`, as `StatusOutput` has them.
- A dry run writes no temp index, in line with the dry run in `pkg/fix_recovery.go`.

**Fit with the codebase**: the plan reuses what exists.
- `CollectChanges` supplies the three lists, and `ApplyRequest` carries the option.
- There is one comparison for both runs.
- `SanitiseLabel` covers terminal output.
- The `dry_run` JSON key matches `snapshot forget` and `snapshot remove`.
- The new baseline statements on `loadMainIndexShared` and on damaged `main.idx` and `cache.idx` match the code.

**Alignment set**: `dropped: 0`, `defects: 1` (`central-template-pool`, applies-when truncated). The visible part of that condition concerns templates and phase sets, which this plan does not touch. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`; the plan names its trade-offs as that file asks.

## Findings

1. **The Baseline section is in the plan twice**
   - Where: the two `## Baseline` sections, lines 38-46 and 48-54.
   - What is wrong: the fix round inserted a new Baseline above the old one and did not replace it. Four bullets are repeated word for word. Each copy also has facts the other lacks: only the first has the missing and damaged index cases, and only the second says that the `[snapshot] dry_run` config key is for `snapshot forget` alone. A design author who reads one copy misses part of the baseline, and a heading lookup by title is ambiguous.
   - What to do: keep the first section, move the `[snapshot] dry_run` bullet into it, and delete the second.

   Grade: Simple, minor

2. **AC5 can be read as asking for the real run's message, which FR5 forbids**
   - Where: AC5, "the JSON has the keys, the message and the totals of the real run after it".
   - What is wrong: "of the real run after it" can apply to all three items. `renderUpdateResult` gives a real run "Successfully updated index" or "Updated with warnings", while FR5 requires a `message` that says the index was not changed. A test written from AC5 alone could assert the false message that round 1 asked to remove.
   - What to do: split the clause, for example: "the JSON has the keys and the totals of the real run after it, and a `message` that says the index was not changed".

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: the plan fits existing code and all six earlier misalignment findings are resolved; what remains is a baseline section left in twice with different facts in each copy, and a JSON acceptance test worded so that it could demand the real update's success message from a dry run
```