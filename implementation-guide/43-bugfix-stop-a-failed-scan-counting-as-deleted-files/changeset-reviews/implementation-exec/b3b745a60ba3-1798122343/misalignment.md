<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 43
     Window start: b3b745a60ba32139b603d56715414b05a5af8c54   Run key: b3b745a60ba3-1798122343
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- step-back: no — the finding is on a sentence that round 1 added, and the code is right. The order test now holds the case; reversal: none
- misalignment-1: applied — minor; "after something the place covers", and TestUnreadWhicheverRunsAhead has a file that sorts between a directory and what is below it (Correct)

## What I checked

I read the whole changeset, the alignment set and the previous round's report for this lens (its marker names misalignment). I then compared the diff with the current sources.

**Degradation:** the alignment set's header shows `defects: 1`, `dropped: 0`. The `applies-when` of `.cwf/docs/abstractions/central-template-pool.md` was truncated. Its visible part concerns workflow-file templates and phase sets, which this diff does not touch, so I do not think anything is hidden here.

**Alignment entries**
- `.cwf/docs/conventions/shell-hygiene.md`: the diff changes how the output of `find` is parsed, not the command line. Nothing diverges.
- `.cwf/docs/conventions/standing-requirements.md`: no requirements are edited in this diff.
- Session hygiene, subagent tools, tmp paths, worktrees and the template pool: their conditions are not met.

**Previous findings, as the code now stands**
- The CLI test runner: `runSplit` and `runDcfhIn` now both go through `runDcfhTo`, which has the 30-second timeout. Fixed.
- `docs/ARCHITECTURE.md`: metaphor 8 has the rule for unread places, and the layer 3 table has a row for `pkg/unread.go`. Both match the code. Fixed.
- The `Walker` contract: it now states the duty, but the order it gives is too strict. See finding 1.

**Reuse: good**
- `filterIgnored` is replaced by `slices.DeleteFunc` with the existing `pathIgnored`. That function already accepts a nil matcher, so dropping the nil check is safe.
- Shell mode now reports an unreadable root through `rootError`, as `checkRoot` and `listingFailed` do. The separate message in the parser is gone.
- `OnLeftOnly` calls `insidePaths` directly, because it needs the path anyway. `inside` still has two callers.
- The shorter help texts of `diff` and `snapshot status` point to `dcfh status --help`. `diff`, `dupes` and `update` already do so, and the full text is there.
- `FuzzParseFindOutputRaw` reuses `findRecord` and tests arbitrary bytes, which the existing fuzz test does not.

**Considered, not a finding:** `unreadPlaces.add` keeps its own root message without the path, next to `rootError`. The local walk calls `checkRoot` first, and `checkReplyName` refuses "." in a reply. It can therefore appear only if the root changes during the scan.

## Findings

1. **The new order rule in the `Walker` contract is stricter than what the local walker does**

   `pkg/walker.go` lines 18-21 say that a walker has to add a place to `sr.unread` before it sends any path that sorts after that place. The local walker does not always do this:
   - Take a directory `dir` that may be listed but not entered, next to a file `dir-x`.
   - `enqueueNext` lists `dir` without an error and queues its children.
   - `dir-x` sorts before `dir/a`, because `-` comes before `/`, so `dir-x` is sent first.
   - Only then does the look at `dir/a` fail, and `lstatFailed` in `pkg/unread.go` adds `dir`.

   So `dir` is added after a path that sorts after it was sent. The behaviour is safe: with `placeSeen` the place covers only what is below `dir/`, and all of that sorts after `dir-x`. Only the wording is wrong. It follows the wording that this lens proposed in the previous round, which was too strict as well. The risk is that someone reads the local walker as faulty, or changes it to meet a rule that the comparison does not need.

   Fix: name what the comparison needs, for example "before it sends any path that sorts after something the place covers".

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: helpers are reused well and earlier findings are addressed, but the Walker interface comment now demands that an unreadable directory be recorded before any later-sorting path is sent, which the local walker safely does not do for a listable directory it cannot enter
```