# Honour global --meta-dir in subcommands - Implementation Execution
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Template Version**: 2.1

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status when complete

## Actual Results

### Step 1: Failing test
- **Actual**: `cmd/dcfh/meta_dir_cli_test.go` `TestGlobalMetaDirHonoured` with 8 subtests, as planned. On the baseline, `update/before`, `update/after` and `update/outside` fail:
  - before: `a/.dcfh/main.idx` modified; stdout names `a`.
  - after: stdout names `a`.
  - outside: exit 1 ("not a dcfh repository").
  - `status`/`dupes` × before/after pass.
- **Deviation**: `update/bad-meta-dir` also failed on the baseline. The baseline exited 0 having updated `a`, so the case is a real regression guard, not error-path-only. The plan's expected text `failed to resolve --meta-dir` was wrong too: `ResolveRepository` doesn't stat the directory, so a missing dir fails later in `NewMetaStore` with `repository not found: <path> does not exist`. The test asserts that text, and plan files d/e are superseded on this point.

### Step 2: Fix
- **Actual**: `cmd/dcfh/update.go` preamble reordered to `resolveScopes` → `finaliseRootFlags` → `findDcfhRepo`, keeping the init hint. Why-comment added to `findDcfhRepo` (`cmd/dcfh/common.go:320`). All 8 subtests pass.

### Step 3: Regression and gates
- **Actual**: `go test ./pkg/... ./cmd/...` passes; `golangci-lint run ./cmd/dcfh/...` reports 0 issues. The pre-commit gate runs at the checkpoint commit.

### Step 4: Documentation
- **Actual**: no help-text change. CHANGELOG is deferred to the retrospective, as planned.

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met (the CHANGELOG/BACKLOG milestone is at the retrospective, as planned)
- [x] All design guidance in c-design-plan.md followed
- [x] No planned work deferred without user approval

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec 34.1
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Security Review

**State**: no findings

Production change is one statement reorder in `update.go`. `--meta-dir` still passes `ParseRepoURI`, the file-only scheme check and `ResolveRepository` (`root.go:150-164`). There is no new shell, env-var, secret or prompt-injection surface, and the test uses `t.TempDir()` paths with 0700/0600 perms. Pattern note (not a finding): a future `DisableFlagParsing` command that calls `findDcfhRepo` before `finaliseRootFlags` would reintroduce the bug; this is documented at `common.go:320`. Non-security: the TC-4 expected text in the e-plan differs from the test (see the Step 1 deviation).

```cwf-review
state: no findings
summary: Statement reorder makes update honour validated --meta-dir; no new injection, secret, env-var or prompt-injection surface.
```

## Lessons Learned
- Assert error text against a real run, not a reading of the code: `failed to resolve --meta-dir` only fires on parse/scheme errors, not on a missing directory.
