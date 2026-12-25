<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: design   Task: 50
     Window start: bf750617f1d40b47aaa04f122c2915d34eba3ab0   Run key: bf750617f1d4-1798223933
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; renderDryRun makes the empty list (Correct)
- misalignment-2: applied — minor; the verbs of status and the marker of snapshot forget; 'entry' stays, with its reason (Simple)

I checked the design against the alignment set, the update, status and index-loading code, and the repo's other dry-run outputs (`snapshot forget`, `snapshot remove`, `dupes --fs-dedupe`, `dcfhfix`).

**Alignment set.** 13 entries, none dropped. One defect: `central-template-pool` has a truncated `applies-when`. The legible part concerns workflow templates and phase sets, which this plan does not touch. Of the conventions, only `.cwf/docs/conventions/standing-requirements.md` applies, and the decisions name the objectives they trade.

**Reuse is sound:**
- The dry run keeps the present comparison, hash pool and reorder buffer, so there is no second comparison.
- It reuses `changeCollector`, including its `drop` of unreadable files, and `updateWarningError`, which `Apply` already unpacks into warnings.
- `ScanRun` already carries per-run state such as `named` and `needUnreadList`, so a dry-run field fits there.
- `updateBase` serves two callers and `checkEntrySize` two stages. Neither duplicates an existing helper: `loadMainIndexShared` always creates the file, and the other `MaxEntrySize` checks are for loading or repair.
- `runCountStage` repeats only the receive loop, provided it calls the existing `serialiseForWrite` (`pkg/pipeline_update.go`), which already serialises and counts. The plan does not name that function; the implementation plan should.

## Findings

1. **The JSON decision does not yet give `[]` for an empty list**

   Where: "Key Decisions", "JSON", and `ApplyRequest.DryRun` under "Interface Design".

   What is wrong: the embedded pointer decides whether the four keys appear, not whether a list is `[]` or `null`. `Apply` makes the collector as `&changeCollector{}`, so a list with no paths stays nil. `Apply` copies it to the result as it is, and `encoding/json` writes `null`. The requirement is `[]`. The repo already has a pattern for this: `newDiffComparisonSink` (`pkg/comparison_sink.go`) starts its three lists with `make([]string, 0)`, which is why `status` prints `[]`.

   What to do: say in the JSON decision where nil becomes an empty list, preferably by following that pattern when `Apply` makes the collector, or else in `renderDryRun`.

   Grade: Correct, minor

2. **The output for people uses other words than the rest of `dcfh`**

   Where: "Interface Design", "Output for people".

   What is wrong: `status`, `diff`, the interactive tree, `UpdateResult` and this plan's own JSON all say added, modified, deleted. The new text says add, change, remove, so one command names the same list "change" for people and `modified` in JSON. The dry-run marker differs too: `snapshot forget` prints "DRY RUN: No snapshots will be removed", while the plan has "Dry run of an update in …" for people and "Dry run: …" in JSON. The "Would …" form itself does match `snapshot` and `dcfhfix`.

   What to do: use "Would add", "Would modify" and "Would delete", with the same words in the last line, and take the marker from `snapshot forget`. If "entry" wording is wanted because no file is touched, "Would modify entry" keeps both; otherwise record the reason for the difference as a trade-off.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 2
summary: the dry run reuses the update pipeline well, but empty change lists would print as JSON null because the collector's lists start nil, and the human output says change/remove where the rest of dcfh says modified/deleted
```