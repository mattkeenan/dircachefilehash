# Honour global --meta-dir in subcommands - Testing Execution
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Template Version**: 2.1

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status when all pass

## Test Results

### Functional Tests
`go test -count=1 ./cmd/dcfh -run TestGlobalMetaDirHonoured -v`. Baseline column from f-implementation-exec (test run against the unfixed `update.go`).

| Test ID | Subtest | Baseline | After fix | Notes |
|---------|---------|----------|-----------|-------|
| TC-1 | update/before | FAIL | PASS | baseline modified `a/.dcfh/main.idx`, named `a` |
| TC-2 | update/after | FAIL | PASS | baseline named `a` |
| TC-3 | update/outside | FAIL | PASS | baseline exit 1 "not a dcfh repository" |
| TC-4 | update/bad-meta-dir | FAIL | PASS | baseline exit 0, updated `a`. Asserts `repository not found: <path> does not exist`, not the planned `failed to resolve --meta-dir` (see f deviation) |
| TC-5 | status, dupes × before/after | PASS | PASS | JSON `repository` == `<e>` |

Every subtest asserts that `a`'s `main.idx`/`cache.idx` bytes are unchanged.

### Non-Functional Tests
- **Data integrity**: covered by the per-case `a` bytes check. PASS.
- **Security**: fixtures under `t.TempDir()`; changeset review below.
- **Regression**: `go test -count=1 ./pkg/... ./cmd/...`: 7 packages ok, 0 FAIL. Pre-commit gate (golangci-lint incl. gosec, `-race`) passed at the f checkpoint commit.

## Test Failures
None after the fix.

## Coverage Report
No line-coverage target (one reordered block), per the e-plan.

## Validation Criteria
- [x] TC-1 to TC-3 fail on the baseline and pass after the fix
- [x] TC-4 and TC-5 pass (TC-4 also failed on the baseline)
- [x] `go test ./pkg/... ./cmd/...` passes
- [x] Pre-commit gate passes

## Security Review

**State**: no findings

The changeset is the reviewed `update.go` reorder plus the g/j templates. `--meta-dir` validation (`root.go:150-164`) is unchanged, and the fix removes the mixed-repo config and the wrong-index writes. Test fixtures are under `t.TempDir()` with 0700/0600 permissions. Pattern note (not a finding): a future `DisableFlagParsing` command that calls `findDcfhRepo` early would bring the bug back; this is documented at `common.go:320`.

```cwf-review
state: no findings
summary: Testing-exec diff adds only unfilled g/j templates to the reviewed reorder; --meta-dir validation unchanged, no new injection, secret, env-var or prompt-injection surface.
```

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 34.1
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
*To be captured during retrospective*
