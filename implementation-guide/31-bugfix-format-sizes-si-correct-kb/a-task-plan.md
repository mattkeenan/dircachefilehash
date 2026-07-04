# Format sizes with SI-correct kB not KB - Plan
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Baseline Commit**: de61a821c8b3aa3bea7dffaeeafc1ee24164f88f
- **Template Version**: 2.1

## Goal
`FormatHumanSize` should print the kilobyte unit as `kB` (lowercase SI
prefix `k`), not `KB`, so dedupe/status output reads e.g. `9.4 kB`.

## Success Criteria
- [ ] `FormatHumanSize` emits `kB` for the 1024–1048575 byte range
- [ ] Larger units (`MB`, `GB`, …) and the `B` base unit are unchanged
- [ ] `ParseHumanSize` still accepts `k`/`K`/`kB`/`KB` input (no regression)
- [ ] Tests assert the `kB` spelling; `go test ./pkg/...` passes

## Original Estimate
**Effort**: <1 hour
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Fix**: Lowercase the `k` in the `FormatHumanSize` units table
2. **Verify**: Add/adjust unit tests asserting `kB`

## Risk Assessment
### Medium Priority Risks
- **Risk**: A test or downstream consumer greps for the literal `KB`.
  - **Mitigation**: Search the tree for `KB` assertions before committing;
    fix any that pin the old spelling.

## Dependencies
- None

## Constraints
- Display-only change: the divisor stays 1024-based (binary sizes with an
  SI-style label, matching existing behaviour). No maths change.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: >1 week? No
- [ ] **People**: >2 people? No
- [ ] **Complexity**: 3+ concerns? No — single string literal
- [ ] **Risk**: high-risk components? No
- [ ] **Independence**: separable parts? No

0 signals triggered — no decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All success criteria met. `kB` now emitted by all three formatters; larger
units and `B` unchanged; `ParseHumanSize` still accepts both spellings; full
`-race` suite + golangci-lint + govulncheck green. Scope grew from one to
three formatters (plan-review found the third); consolidation deferred to a
BACKLOG chore. See `j-retrospective.md`.

## Lessons Learned
The reported symptom named one output path, but the defect ("we print `KB`")
lived in three byte-identical formatters. Pattern-sweeping the shared idiom
up front — rather than enumerating call sites — is the cheapest way to scope
a relabel bugfix. See `j-retrospective.md` for the full write-up.
