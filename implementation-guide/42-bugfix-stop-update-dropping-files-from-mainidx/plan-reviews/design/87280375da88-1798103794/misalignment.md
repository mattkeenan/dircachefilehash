<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: design   Task: 42
     Window start: 87280375da88f64b876fe641fee37c199f3b46be   Run key: 87280375da88-1798103794
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; D4 names `normaliseDupePaths`, says why it stays separate, and uses its error text and `ParseRepoURI` (Simple)
- misalignment-2: applied — minor; both documents are listed as changes, limited to these lines (Correct)
- misalignment-3: backlog — minor; it was unused before this task, and the setting behind it needs a decision, `tKcdOeqXZRGvBWtRN_qNtw` (Simple)

I reviewed the design against the alignment set and the current update, scan, wire, shell-mode and dupes code. This was by reading only; nothing was run.

**Alignment set:** `dropped: 0`, `defects: 1`. The defect is the truncated `applies-when` of `.cwf/docs/abstractions/central-template-pool.md`. The plan touches no template, so the result is unaffected. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`, and the plan follows it: each decision names its trade-offs in those terms.

**Requirements-phase report:** its marker names my lens. All three findings are answered in the current b- file (FR3 and AC4, NFR5 "below the root", NFR4 and AC8 on shell-mode sorting). I do not raise them again.

**Sources:** 8 of 16 cited histories were supplied. I did not read the history files. I read the current source directly, and no finding depends on history.

**What aligns with existing code:**
- D2 reuses `hashLookup` and `mainIterator` the way `refreshFsScanCache` (`pkg/status.go`) already does. `update` and `status` then compare in one way.
- D3 puts the rule in `scanWriteSink`, where each entry's fate is already decided.
- `hasPathPrefix` (`pkg/wire_handler.go`) does mean "at or below", and it is already reused in `pkg/fix_run.go`.
- `wireWalker.Walk` is the common point for both remote sides, and `parseFindOutput` has sorted by then.
- `overlayCache` keeps a live caller, `mainCacheIterator`, so keeping it is right.
- The whole-tree local walk already gives index order through `insertSorted`.

## Findings

1. **D4 adds a second path-argument reader without naming the one that exists**

   Location: D4; Component Overview, "Path reading (new)".

   `normaliseDupePaths` (`cmd/dcfh/dupes.go:369`) already does most of this job for `dupes`. It turns arguments into clean paths relative to the root, refuses one that leads out, and treats the root as the whole repository. Its error is `path %q is outside repository %q`, which already names the argument and the root as "Messages" asks. This is the "parallel implementation" case of `.cwf/docs/dead-code-audit.md`, where the plan has to say which one stays.

   There are good reasons not to share it as it is:
   - it reads relative paths from the current directory, and `update` reads them from the root
   - it cannot handle an ssh root
   - it accepts an empty argument, as the current directory
   - it returns at the first argument that names the root, so `. ../x` passes, which D4 forbids

   What to do: name `normaliseDupePaths` in D4 and say why it stays separate, in one line. Reuse its error wording, so that both commands refuse a path in the same words. For the ssh root, name `ParseRepoURI` (`pkg/repo.go`), which already gives the path part, so that no new address parsing is written.

   Grade: Simple, minor

2. **The project documents that describe the comparison become wrong, and the plan does not list them**

   Location: "Existing code", "Not named in a-"; D2.

   D2 ends the rule that `update` compares with main and cache merged. The plan updates the comment on `overlayCache` and the help text, but these state the old rule as the current architecture:
   - `CLAUDE.md:339` and `CLAUDE.md:368`: "Hwang-Lin against the existing main+cache merge"
   - `docs/architecture-v0.7.md:1011-1012`: main includes cache entries because the two are merged before the comparison

   `CLAUDE.md` guides later work on this code, so the old line invites someone to put the merge back, and with it the bug.

   What to do: add both files to the list as "changes", limited to these lines. `docs/design.md` (from line 153) describes an older design throughout and can stay.

   Grade: Correct, minor

3. **`shouldIndex` in `pkg/scan.go` has no production caller**

   Location: "Existing code", the `pkg/scan.go` item.

   The plan removes `deduplicatePaths` and `isPathUnder` from this file, but does not mention `shouldIndex` beside them. A search of `pkg` and `cmd` finds calls only in `pkg/scan_filter_test.go`. Its own comment refers to the "legacy callback pipeline". It is unexported, so it is no published surface. D1 makes the whole scan the only rule for what counts as on disk, and an unused second version of that rule misleads the reader. The comment on `scanWriteSink.OnMatch` mentions it too.

   Removing it loses the tests that call it. It also leaves `ignoreIsDeindex` set from the configuration but read by nothing in production, which is already the case in effect. That configuration question is outside this task.

   What to do: record it in the backlog together with `ignoreIsDeindex`. If the author prefers to remove it here, list it in the `pkg/scan.go` item.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the new update path-argument reader does not mention the similar one the dupes command already has; CLAUDE.md and the architecture document would still say update compares against main and cache merged; an index-filter function used only by tests stays unmentioned in the scan file being trimmed
```