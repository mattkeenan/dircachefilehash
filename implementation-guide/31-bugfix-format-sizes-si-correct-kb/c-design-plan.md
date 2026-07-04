# Format sizes with SI-correct kB not KB - Design
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Template Version**: 2.1

## Goal
Emit the kilobyte unit as `kB` (lowercase SI prefix), not `KB`, wherever
`dcfh` prints human-readable byte sizes.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Key Decisions

### Three independent formatters all emit `KB`
Investigation (plus plan-review subagents) found the byte-size label is
produced in **three** places, all 1024-based and byte-for-byte identical
in output:

1. `pkg/human_size.go:84` — `FormatHumanSize`, units table
   `[]string{"B", "KB", "MB", ...}`. Used by the TUI (`render.go`,
   `sort.go`) and hash progress (`pkg/hash.go`).
2. `cmd/dcfh/common.go:367` — `formatFileSize`, `"%.1f %cB"` with the
   prefix letter taken from `"KMGTPE"[exp]`. **This is the one the
   reported `fs-dedupe` output flows through** (`cmd/dcfh/dupes.go`).
3. `pkg/snapshot.go:609` — `formatSize`, character-identical to
   `formatFileSize`. Live on the `dcfh snapshot` verbose output path
   (`pkg/snapshot.go:136`).

- **Decision**: Fix the unit letter in **all three** formatters in this
  task (`KB`→`kB`; `"KMGTPE"`→`"kMGTPE"` for sites 2 and 3). Fixing only
  the dedupe path would leave the TUI and snapshot output inconsistent
  and invite the same bug to be re-reported — the exact drift these three
  copies caused in the first place.
- **Rationale**: The reported symptom is one call site, but the defect
  is "we print `KB`" — it must be corrected everywhere for consistency
  (a core design priority). Both edits are display-only, one letter each.
- **Trade-offs**: Two files touched instead of one; still a minimal,
  reversible change with no logic or maths impact.

### Consolidation deferred (not this task)
`formatFileSize` (`cmd/dcfh/common.go`) and `formatSize`
(`pkg/snapshot.go`) are byte-identical re-implementations of the library
`FormatHumanSize` — three copies of one primitive, a textbook
Rule-of-Three signal, and exactly the drift that let this bug hide in two
of them. Folding **both** CLI copies into `FormatHumanSize` (deleting
`formatFileSize` and `formatSize`) is the right long-term move but is
**out of scope** for a bugfix (behavioural-drift risk, separate concern).
Flagged as a follow-up chore in BACKLOG, scoped to all three call sites.

### Divisor unchanged
Output stays 1024-based (binary magnitude with an SI-style label),
matching current behaviour. Only the label letter changes; no maths.

## System Design
### Component Overview
- **`FormatHumanSize`** (`pkg/human_size.go:84`): library formatter —
  units table `"KB"`→`"kB"`.
- **`formatFileSize`** (`cmd/dcfh/common.go:367`): CLI formatter — prefix
  source `"KMGTPE"`→`"kMGTPE"`.
- **`formatSize`** (`pkg/snapshot.go:609`): snapshot formatter — prefix
  source `"KMGTPE"`→`"kMGTPE"`.
- **`ParseHumanSize`** (`pkg/human_size.go`): unchanged. It uppercases
  input before matching, so `k`/`kB`/`K`/`KB` all still parse. No
  round-trip regression.

### Data Flow
1. `dcfh dupes --fs-dedupe` → `printGroupOutcome` → `formatFileSize` →
   `"9.4 kB"`.
2. `dcfh status/update --interactive-tree` → TUI render → `FormatHumanSize`
   → `"9.4 kB"`.
3. `dcfh snapshot` (verbose) → `formatSize` → `"9.4 kB"`.

## Interface Design
No public signature changes. `FormatHumanSize`/`formatFileSize` keep the
same `(int64) string` shape; only literal output changes.

## Constraints
- Display-only. No on-disk format, config, or flag change.
- `ParseHumanSize` must keep accepting the old and new spellings.

## Decomposition Check
- [ ] **Time**: >1 week? No
- [ ] **People**: >2 people? No
- [ ] **Complexity**: 3+ concerns? No — one label letter in three files
- [ ] **Risk**: high-risk components? No
- [ ] **Independence**: separable parts? No

0 signals — no decomposition.

## Validation
- [x] Design review completed (plan-review subagents, task 31 — surfaced
  the third formatter `formatSize`)
- [ ] Regression test asserts `kB` output for **each** of the three
  formatters (`FormatHumanSize`, `formatFileSize`, `formatSize`) so a
  future edit to any one can't silently regress
- [ ] `go test ./pkg/... ./cmd/...` passes

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Design held: all three formatters fixed, consolidation deferred. The
plan-review-surfaced third formatter (`formatSize`) was the key design delta.
See `j-retrospective.md`.

## Lessons Learned
See `j-retrospective.md`.
