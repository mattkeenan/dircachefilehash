<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 50
     Window start: 38b76dbc49a66847c7fcd098f6ec19697410d3b4   Run key: 38b76dbc49a6-1798224416
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; the help speaks of the meta dir only (Correct)
- step-back: no — one sentence of the help, the plan holds; reversal: none

# Robustness review: Task 50, implementation plan, round 2

I read the plan, b- and c- as they stand now, my round 1 report, and the changeset. I followed the update path in the source: index loading, comparison sink, last stage, repository opening, ignore manager and the ssh side. I did not open the `plan-source-*` history files, because the current source answered my questions. I ran no tests.

Both findings of round 1 are fixed in the plan:
- **`ignore` file:** `LoadIgnorePatterns` takes a missing file for no patterns, and `CreateMetaStore` creates the default file before it loads. All callers go through one of these two: opening, `scanPath`, `Reload`, and creation for local and ssh repositories. An empty matcher is already handled.
- **Compile order:** `ApplyRequest.DryRun` and the four JSON fields come in step 1.

The changed steps also hold up:
- **`performPipelineScan`:** the check for a cancelled run stays before the dry-run return. A cancel that the stages do not record therefore still gives an error.
- **Last stage:** the writer is closed once on success and once on an error, as before. The size check still comes before any byte is written.
- **Other writes:** on this side I found none in the meta dir that the plan misses. `LoadConfig` and `loadCacheIndex` only read.
- **`omitzero`:** Go 1.26 supports it, and it keeps an empty list that is not `nil`.

One note, not a finding: `updateBase` should decide "missing" from the not-exist error of `loadIndexShared`, as `checkNamed` does. A separate `os.Stat` before `mainIterator` leaves a gap in which `mainIterator` could still create the file.

## Findings

1. **The help would be wrong about the hashes for an ssh repository**

   Where: Step 4, "Help: the paragraph on `--dry-run`". It has to say what happens to the hashes (FR7, AC6). The Trade-offs of b- say the hashes are not kept, and those of d- say the real update hashes again.

   What is wrong: this holds for local repositories only. With the wire transport, `dcfh remote` on the server stores each hash in its own cache. `RemoteHandler.Close` saves that cache to a JSON file, by default in the user's cache directory under `dcfh-remote` (`./pkg/wire_handler.go:62-65`, `./cmd/dcfh/remote.go:61-79`). A dry run there writes a file on the server, and the real update after it can reuse the hashes. FR1 is not broken, as the file is outside the meta dir and holds nothing but a speed-up. But a help text taken from b- would tell the user something untrue.

   What to do: limit the sentence in the help to what is always true, for example that no hash is stored in the meta dir, so an update after it hashes the files again unless the server of an ssh repository has them cached. No code needs to change.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the planned help text on dry-run hashes would be untrue for ssh repositories, where the server keeps computed hashes in its own cache file and a later real update can reuse them; the earlier ignore-file and test-compile problems are fixed in the plan
```