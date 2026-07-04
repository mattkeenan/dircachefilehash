# Format sizes with SI-correct kB not KB - Testing Plan
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Template Version**: 2.1

## Goal
Prove each of the three byte-size formatters emits `kB` (not `KB`), that
the `k`→`M` boundary is pinned, and that size parsing still accepts both
spellings.

## Test Strategy
### Test Levels
- **Unit Tests**: Direct table-tests on the three formatters and the
  parser. No integration/system/acceptance layer — this is a
  display-string relabel with no I/O, config, or cross-component surface.

### Test Coverage Targets
- **Critical path**: 100% of the three changed lines exercised by an
  assertion.
- **Regression**: `go test ./pkg/... ./cmd/...` fully green; existing TUI
  tests (which render `FormatHumanSize` output) still pass.

## Test Cases
### Functional Test Cases

- **TC-1**: `FormatHumanSize` emits `kB` (`pkg/human_size_test.go`, new)
  - **Given**: the library formatter
  - **When**: `FormatHumanSize(9400)`
  - **Then**: result contains `kB` and not `KB` (`"9.2 kB"`)

- **TC-2**: `formatFileSize` emits `kB` (`cmd/dcfh/common_test.go`, new, package main)
  - **Given**: the CLI formatter (the reported `fs-dedupe` path)
  - **When**: `formatFileSize(9400)`
  - **Then**: result contains `kB` and not `KB`

- **TC-3**: `formatSize` emits `kB` (`pkg/snapshot_test.go`, extend)
  - **Given**: the snapshot formatter
  - **When**: `formatSize(9400)`
  - **Then**: result contains `kB` and not `KB`

- **TC-4**: unit-boundary pin (each of the three formatters)
  - **Given**: a formatter
  - **When**: called with `1024` and with `1048576`
  - **Then**: `1024` → `kB` (lower prefix), `1048576` → `MB` (upper). Pins
    the `"kMGTPE"[exp]` / units-table index so an `exp`/`unitIndex`
    off-by-one can't reintroduce a wrong prefix. Covers both algorithms
    (divide-loop and `bits.Len64`).

- **TC-5**: parse decoupling pin (`pkg/human_size_test.go`)
  - **Given**: `ParseHumanSize`, which case-folds input (`human_size.go:17`)
  - **When**: `ParseHumanSize("kB")` and `ParseHumanSize("KB")`
  - **Then**: both return `1024`. Asserts the parse path stays independent
    of the format relabel. Comment must note this is expected to pass
    before the fix too (parse is untouched).

### Non-Functional Test Cases
- **Performance**: N/A — constant-time string formatting, no change.
- **Security**: N/A — plan-review security agent returned no findings
  (display literals, no new surface).
- **Usability**: the visible win — `kB` matches SI convention in
  dedupe/status/snapshot output. Verified by TC-1..TC-4 assertions.

## Test Environment
### Setup Requirements
- Standard `go test`; no test database, no fixtures, no external services.
  (No DB interaction anywhere in this change.)

### Automation
- `go test ./pkg/... ./cmd/...` locally and via `.githooks/pre-commit`.
- `golangci-lint run ./...` (gosec floor) clean.

## Validation Criteria
- [ ] TC-1..TC-5 present and passing
- [ ] No `_test.go` still asserts the literal `KB` (grep sweep clean)
- [ ] `go test ./pkg/... ./cmd/...` green
- [ ] `golangci-lint run ./...` clean

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
TC-1..TC-5 executed and passed; results in `g-testing-exec.md`.

## Lessons Learned
See `j-retrospective.md`.
