<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 50
     Window start: 3cb46107628cba3f3b696fd7f32061c98a637517   Run key: 3cb46107628c-1798223649
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; as misalignment-2 (Correct)
- robustness-2: applied — minor; AC3 has the case (Correct)
- robustness-3: applied — minor; as improvements-1 (Simple)

I reviewed the current requirements plan, checked my round 1 findings against it, and traced the update path in the code: pipeline, index loader, path check, collector and ssh handler. This was by reading only; I ran nothing. I did not open the two `plan_source_history` artefacts; I read the current `cmd/dcfh/update.go` instead.

All eight round 1 findings are addressed in the text: a missing or damaged `main.idx`, the exact entry comparison, the JSON message, the empty lists, no file written, the cache warning, and all failures in AC3. One of the edits left a contradiction (finding 1).

These points hold up in the code:
- **Entry comparison:** AC2's "differ in any byte" fits. An entry the comparison counts as unchanged is written again as it was, and unreadable files are taken out of the lists.
- **ssh repositories:** they use the same `Apply` on the invoker's meta dir. I found no client code that asks for the remote hash cache, so FR1 needs no extra case.

## Findings

1. **AC5 contradicts FR5 on the JSON message**
   Where: AC5, "the JSON has the keys, the message and the totals of the real run after it". FR5 says `message` states that the index was not changed. The real run says "Successfully updated index" or "Updated with warnings" (`./cmd/dcfh/update.go:157-160`). Read literally, AC5 passes only if the dry run makes the false claim that FR5 forbids. "The keys … of the real run" also leaves out the four new ones.
   Do: reword it, for example: "the JSON has the keys of a real run plus `dry_run`, `added`, `modified` and `deleted`; `message` says that the index was not changed; the totals are those of the real run after it".
   Grade: Correct, important

2. **A path that names nothing, with no `main.idx`, is not covered**
   Where: FR1, FR3, AC3. The real run creates the empty `main.idx` first, so `checkNamed` then reports that the path "names nothing". It loads the index with `loadIndexShared`, which does not create one (`./pkg/update.go:119-122`). A dry run that leaves the file missing would report "failed to load main index" instead. That breaks both "counts as empty" and "fail as they do without the option". AC1 varies a missing `main.idx` and AC3 a path that names nothing, but no criterion combines them.
   Do: add to AC3 that a path that names nothing gives the same error when there is no `main.idx`, and that the file stays missing.
   Grade: Correct, minor

3. **The Baseline section is there twice**
   Where: the two `## Baseline` sections. The fix round added a new one and left the old one in place. Three bullets are the same. The older one lacks the facts about missing and damaged index files, and only it has the bullet on the `[snapshot] dry_run` config key. A later edit can change one and miss the other, and a lookup by heading is ambiguous.
   Do: keep the first, move the `[snapshot] dry_run` bullet into it, and delete the second.
   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the JSON criterion demands the real run's message although a dry run must say the index was not changed; a path naming nothing with no main.idx would give a different error than the real run and is untested; the baseline section is duplicated
```