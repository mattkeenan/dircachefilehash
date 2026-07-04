# Format sizes with SI-correct kB not KB - Retrospective
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Template Version**: 2.1
- **Retrospective Date**: 2026-07-04

## Executive Summary
- **Duration**: ~1 session (estimated: <1 hour; within estimate)
- **Scope**: Grew from "one formatter" (the reported fs-dedupe path) to
  **three** byte-identical formatters once plan-review surfaced the extra
  copies. No scope creep beyond the defect boundary — all three produce the
  same buggy `KB` label.
- **Outcome**: Success. `kB` now emitted everywhere; regression tests pin it;
  a follow-up chore captures the underlying duplication.

## Variance Analysis
### Time and Effort
- **Estimated**: <1 hour total (Low complexity).
- **Actual**: roughly on estimate. The workflow ceremony (7 phases, two
  4-agent plan reviews, two security reviews) dominated wall-clock over the
  3-line code change — expected for a bugfix run through full CWF.
- **Variance**: None material.

### Scope Changes
- **Additions**: Two extra formatters (`formatFileSize`, `formatSize`) added
  to the fix set after plan-review. Rationale: the defect is "we print `KB`",
  which was true in three places; fixing one would re-invite the report.
- **Removals**: Consolidation of the three duplicate formatters into one —
  deferred to a BACKLOG chore. Rationale: not a no-op (divide-loop vs
  `bits.Len64` differ at 1024-boundaries), so it needs its own parity check;
  out of scope for a one-letter bugfix.
- **Impact**: Marginal extra effort (two more one-letter edits, two more
  tests); materially better correctness (no lingering `KB` in TUI/snapshot).

### Quality Metrics
- **Test Coverage**: 100% of the three changed lines asserted; k→M boundary
  and both unit algorithms pinned.
- **Defect Rate**: 0 post-fix. Pre-fix, tests went red on `KB` as designed.
- **Performance**: N/A (constant-time string formatting, unchanged).

## What Went Well
- Plan-review subagents caught the third formatter (`formatSize`) that the
  manual survey missed — three independent reviewers flagged it. This is the
  single highest-value moment of the task.
- Test-first: all three `kB` assertions went red before the fix, green after.
- Gotcha #2 honoured: source grep + a real generated artefact (`snapshot -vv`
  → `9.0 kB`) both confirmed the fix, not just the unit layer.
- Static gates (golangci-lint, govulncheck, `-race`) clean on first commit.

## What Could Be Improved
- The initial manual survey stopped at two formatters. A grep for the shared
  pattern (`%cB` / units-slice) up front would have found all three before
  plan-review — cheaper than discovering it mid-design.
- I began editing code before invoking CWF and was correctly pulled back.
  Reflex-to-edit on a "trivial" fix is the exact failure the workflow guards.

## Key Learnings
### Technical Insights
- Three near-identical byte-size formatters exist in the tree; they drift.
  This bug is a direct symptom of that duplication (fixed in two-thirds of
  the copies historically, presumably). Rule-of-Three met → consolidation
  chore recorded.
- `ParseHumanSize` case-folds input, so the parse path was immune to the
  format relabel — a clean decoupling worth a pin, not a change.

### Process Learnings
- On "one-line" bugfixes, the highest-leverage step is still the pattern
  sweep: find every site that shares the buggy idiom before deciding scope.
- Full CWF ceremony on a 3-line fix is heavy but caught a real omission;
  the cost bought correctness here.

### Risk Mitigation Strategies
- Boundary probes (1024, 1048576) guard the `"kMGTPE"[exp]` indexing against
  a future off-by-one — cheap insurance for a hand-indexed unit table.

## Recommendations
### Process Improvements
- For relabel/rename bugfixes, add "grep the shared idiom across the tree" as
  an explicit first design step, before enumerating call sites.

### Tool and Technique Recommendations
- Keep running plan-review even on trivial-looking fixes; the marginal cost
  found a real bug here.

### Future Work
- BACKLOG chore (Low): consolidate `FormatHumanSize` / `formatFileSize` /
  `formatSize` into one, with a 1024-boundary parity check first.

## Status
**Status**: Finished
**Next Action**: Task complete — suggest merge to main
**Blockers**: None identified
**Completion Date**: 2026-07-04
**Sign-off**: Matt Keenan (via Claude Code)

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Planning: `a-task-plan.md`, `c-design-plan.md`, `d-implementation-plan.md`,
  `e-testing-plan.md`
- Execution: `f-implementation-exec.md`, `g-testing-exec.md`
- Code: `pkg/human_size.go`, `cmd/dcfh/common.go`, `pkg/snapshot.go` (+ tests)
- Follow-up: BACKLOG "Consolidate three duplicate byte-size formatters"
