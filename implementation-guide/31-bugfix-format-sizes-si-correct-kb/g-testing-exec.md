# Format sizes with SI-correct kB not KB - Testing Execution
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Template Version**: 2.1

## Goal
Execute the tests in e-testing-plan.md and verify the implementation.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status to "Finished" when all pass

## Test Results

### Functional Tests

| Test ID | Test Case | Expected | Actual | Status | Notes |
|---------|-----------|----------|--------|--------|-------|
| TC-1 | `FormatHumanSize(9400)` | contains `kB`, not `KB` | `9.2 kB` | PASS | `TestFormatHumanSize_UsesLowercaseKilo` |
| TC-2 | `formatFileSize(9400)` | contains `kB`, not `KB` | `9.2 kB` | PASS | `TestFormatFileSize_UsesLowercaseKilo` (pkg main) |
| TC-3 | `formatSize(9400)` | contains `kB`, not `KB` | `9.2 kB` | PASS | `TestFormatSize_UsesLowercaseKilo` |
| TC-4 | boundary: `1024`→`kB`, `1048576`→`MB` (all 3) | k lower, M upper | as expected | PASS | embedded in TC-1/2/3 tables |
| TC-5 | `ParseHumanSize` accepts `1kB`/`1KB`/`1k`/`1K` | all → 1024 | all 1024 | PASS | `TestParseHumanSize_KilobyteSpellingsDecoupled` |

Commands:
- `go test -v ./pkg/ -run 'FormatHumanSize_UsesLowercaseKilo|ParseHumanSize_KilobyteSpellings|FormatSize_UsesLowercaseKilo'` → all PASS
- `go test -v ./cmd/dcfh/ -run 'FormatFileSize_UsesLowercaseKilo'` → PASS
- Full suite (pre-commit gate, `-race`): `go test ./pkg/... ./cmd/...` all `ok`

### Non-Functional Tests
- **Regression**: full `-race` suite green in the pre-commit gate; existing
  TUI render/sort tests (which render `FormatHumanSize`) still pass.
- **Static gate**: `golangci-lint run ./...` → `0 issues`; `govulncheck` → 0.
- **Stale-spelling sweep**: no `_test.go` asserts `KB` as *expected* output.
  The three `strings.Contains(got, "KB")` hits are the intentional negative
  assertions ("must not contain KB"), not stale pins.
- **End-to-end (usability)**: `dcfh snapshot create -vv` on a 60-file repo
  rendered `Copying main.idx (9.0 kB)` — the SI-correct label live from the
  CLI, not just the unit layer.

## Test Failures
None. (Pre-fix, TC-1/2/3/4 failed red on `"KB"` as designed; all green
after the three one-letter edits.)

## Coverage Report
All three changed lines exercised by an assertion; the `k`→`M` boundary and
both unit algorithms (divide-loop, `bits.Len64`) pinned. 100% of the critical
path covered.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
See `j-retrospective.md`.

## Security Review

**State**: no findings

Reviewing the testing-exec changeset against the five threat categories.

The changeset consists of: three one-character edits to display formatters (`KB` → `kB`; `KMGTPE` → `kMGTPE`), three new/extended Go test files pinning the `kB` spelling, and CWF process markdown docs.

**(a) Bash injection** — No shell commands constructed. Pure Go `fmt.Sprintf` display changes with a fixed format string; tests call formatters with hard-coded `int64` literals. Nothing to flag.

**(b) Perl helpers consuming git/user output** — None added or touched. N/A.

**(c) Prompt injection** — Changed Go code takes an `int64`, returns a display string; no untrusted string flows into LLM context. Markdown docs are author-written static prose with no `{arguments}` surface. Nothing to flag.

**(d) Env-var handling** — None read or handled. N/A.

**(e) Pattern-based risks** — `fmt.Sprintf("%.1f %cB", ..., "kMGTPE"[exp])`: `%c` indexes a constant 6-byte string by `exp`, bounded by the divide-loop (unchanged by this diff); `FormatHumanSize` clamps `unitIndex` to `len(units)-1`. Safe here because the index is loop-/clamp-bounded; audit any future reuse where the index could be externally driven. No actionable finding.

Conclusion: display-only relabel plus regression tests and process docs. Clean.

```cwf-review
state: no findings
summary: Display-only kB relabel plus Go tests and CWF process docs; no injection, secrets, auth, env-var, or prompt-injection surface introduced.
```
