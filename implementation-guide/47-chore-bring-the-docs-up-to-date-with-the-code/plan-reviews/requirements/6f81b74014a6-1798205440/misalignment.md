<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 47
     Window start: 6f81b74014a627fd4c8f8d0321565b5253949f96   Run key: 6f81b74014a6-1798205440
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; as robustness-2; the colocated wrapper counts as architecture, so its text only has to be true (Correct)

I judged the requirements plan as it stands now against the alignment set, `docs/README.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md`, both tool `DESIGN.md` files, `BACKLOG.md` and the path handling behind `dcfhfix`.

**Alignment set:** slightly degraded. The header shows `defects: 1` (the `applies-when` text of `central-template-pool` is truncated). Its visible part concerns workflow templates and phase sets, which this task does not touch. Two entries apply:
- `.cwf/docs/conventions/standing-requirements.md`: followed. The trade-offs name the objectives and give a factor.
- `.cwf/docs/conventions/shell-hygiene.md`: the NUL-separation rule in FR3 fits it.

**Previous round:** both findings are resolved.
- `docs/ARCHITECTURE-IMPROVEMENTS.md` is now split by passage, and AC7 says so.
- FR9 now corrects the Historical definition and the banner claim.

**New text checked against what exists:**
- FR3's `./` prefix works with the existing tool: `makePathSet` in `pkg/fix_run.go` and the lookup in `pkg/dcfhfind_support.go` both run `filepath.Clean` on paths. The underlying defect already has a backlog entry (`I6fG0X7o_kvXJztMUMxjbQ`), so the plan does not duplicate a fix.
- FR6's single backlog entry for unbuilt features exists (`1V1eycSTpAESDEnTJFhp8Q`).
- `4d677099` is the tip of `main`, as FR9 needs.

## Findings

1. **The "planned only with a backlog entry" rule does not fit the architecture docs**
   - **Where:** FR6 and the last sentence of AC5, against the "Which docs" paragraph on `docs/ARCHITECTURE-IMPROVEMENTS.md`.
   - **What is wrong:** AC5 requires a backlog entry for work described as planned in all current docs. "Which docs" makes the deferred and outstanding text of `docs/ARCHITECTURE-IMPROVEMENTS.md` current. That doc says it is not a plan, and that its items are candidate seeds for `BACKLOG.md`, so items without an entry are its normal state. Item 11 lists Stage 3 (verbs still on `MetaStore`) and Stage 4 (a first-class `Index` type) as outstanding. I found no backlog entry for either. The future colocated wrapper ("Phase 3") in `docs/ARCHITECTURE.md` (line 255) has none either. The entry that collects "the rest" covers only `dcfhfind` and `dcfhfix` features. As written, AC5 either fails or pushes the author to delete open findings that are still true.
   - **Fix:** limit the backlog-entry rule to features that a doc promises to users. For `docs/ARCHITECTURE-IMPROVEMENTS.md`, require only that an open item is still true of the code, and that any backlog entry it cites is open. For the colocated wrapper, either add it to the owner's keep-or-drop entry or say in FR6 that it goes there. No separate entry per stage is needed.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: Requiring a backlog entry for all planned work in current docs clashes with the architecture improvements doc, which lists open items as seeds for the backlog; its two outstanding MetaStore/Index stages and the future colocated wrapper have no entry, so true open findings could be deleted
```