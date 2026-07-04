# Format sizes with SI-correct kB not KB - Implementation Plan
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Template Version**: 2.1

## Goal
Change the kilobyte unit label from `KB` to `kB` in all three byte-size
formatters, and add regression tests pinning `kB` for each.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes (the fix — one letter each)
- `pkg/human_size.go:84` — `FormatHumanSize` units table:
  `[]string{"B", "KB", ...}` → `[]string{"B", "kB", ...}`
- `cmd/dcfh/common.go:367` — `formatFileSize` prefix source:
  `"KMGTPE"[exp]` → `"kMGTPE"[exp]`
- `pkg/snapshot.go:609` — `formatSize` prefix source:
  `"KMGTPE"[exp]` → `"kMGTPE"[exp]`

### Supporting Changes (tests)
- `pkg/human_size_test.go` (**new**) — assert `FormatHumanSize(9400)`
  contains `kB`; assert `ParseHumanSize` still accepts `kB`/`KB`/`k`/`K`
  (round-trip guard).
- `cmd/dcfh/common_test.go` — add/extend to assert `formatFileSize(9400)`
  yields `kB` (locate existing test file; create if absent).
- `pkg/snapshot_test.go` — assert `formatSize(9400)` yields `kB`
  (locate existing test file; extend).

## Implementation Steps
### Step 1: Confirm patterns
- [ ] Re-read the three call sites; confirm line numbers unchanged
- [ ] Locate existing test files for `common.go` / `snapshot.go`; note the
      package name and table-test style already in use

### Step 2: Tests first (red)
- [ ] Add `kB` assertion for each of the three formatters at `9400` bytes
- [ ] Add boundary probes to each: `1024`→`kB`, `1048576`→`MB` — pins the
      `k`→`M` transition (`"kMGTPE"[exp]` / units-table index) so a future
      off-by-one in `exp`/`unitIndex` can't silently reintroduce a wrong
      prefix. (The two `%cB` formatters use a divide-loop; `FormatHumanSize`
      uses `bits.Len64` — probing both boundaries pins both algorithms.)
- [ ] Add `ParseHumanSize` decoupling pin (`kB`→1024, `KB`→1024). Note in
      the test comment: parse case-folds input (`human_size.go:17`) so it
      is independent of the format fix — this asserts the two paths stay
      decoupled, it is not expected to go red in Step 2.
- [ ] Run `go test ./pkg/... ./cmd/...` — the `kB`/`MB` format assertions
      fail (red); the parse pin passes

### Step 3: Apply the fix (green)
- [ ] `pkg/human_size.go:84`: `"KB"` → `"kB"`
- [ ] `cmd/dcfh/common.go:367`: `"KMGTPE"` → `"kMGTPE"`
- [ ] `pkg/snapshot.go:609`: `"KMGTPE"` → `"kMGTPE"`
- [ ] Re-run `go test ./pkg/... ./cmd/...` — all green

### Step 4: Sweep for stale `KB` assertions
- [ ] `grep -rn 'KB' --include=*_test.go` — fix any test that pinned the
      old spelling (none found in design survey; re-verify)
- [ ] Check `golangci-lint run ./...` clean (gosec floor)

### Step 5: Docs / backlog
- [ ] BACKLOG follow-up chore: fold `formatFileSize` + `formatSize` into
      `FormatHumanSize` (three→one). **Not a no-op**: the two `%cB` copies
      use a divide-loop while `FormatHumanSize` uses `bits.Len64`, so the
      chore must first verify output parity across the 1024-boundary before
      deleting the duplicates — which is exactly why it is out of scope for
      this one-letter bugfix. Added in rollout/maintenance phase.

## Code Changes
### Before
```go
// pkg/human_size.go:84
units := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}

// cmd/dcfh/common.go:367  and  pkg/snapshot.go:609
return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
```

### After
```go
// pkg/human_size.go:84
units := []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}

// cmd/dcfh/common.go:367  and  pkg/snapshot.go:609
return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "kMGTPE"[exp])
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
All three formatters fixed and tested in this task. No deferral except
the consolidation chore (explicitly out of scope per design, tracked in
BACKLOG).

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Executed as planned — three one-letter edits + three regression tests, all
green. Full detail in `f-implementation-exec.md`.

## Lessons Learned
See `j-retrospective.md`.
