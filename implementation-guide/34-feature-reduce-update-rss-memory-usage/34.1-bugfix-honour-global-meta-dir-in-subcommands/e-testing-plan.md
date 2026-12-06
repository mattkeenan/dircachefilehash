# Honour global --meta-dir in subcommands - Testing Plan
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Template Version**: 2.1

## Goal
Prove that `--meta-dir` selects the repo for `update` (and stays honoured by `status`/`dupes`), and that the cwd repo is never written.

## Test Strategy
### Test Levels
- **System (CLI)**: `TestGlobalMetaDirHonoured` in `cmd/dcfh/meta_dir_cli_test.go`, running the built binary (`buildDcfhBinary` + `runDcfhIn`). The bug is in cobra argv routing, so it needs the real binary; an in-process call would bypass the route under test.
- **Regression**: the full `go test ./pkg/... ./cmd/...` suite and the pre-commit gate.
- No unit tests: the change is a statement reorder with no new function.

### Coverage Targets
- Each of TC-1 to TC-3 must fail on the baseline (`update.go` before the reorder) and pass after. This is the test's acceptance check, recorded in f/g exec.
- No line-coverage target (one reordered block).

## Test Cases
Fixture (shared, under `t.TempDir()`): repo `a` (init + update, then pending `a-only.txt`) and external tree `e` with meta dir `e.dcfh` (init `--external` + update, then pending `e-only.txt`). cwd is `a` unless stated. Every case also asserts that `a/.dcfh/main.idx` and `a/.dcfh/cache.idx` bytes are unchanged.

### Functional Test Cases
- **TC-1**: flag before `update`
  - **Given**: the fixture
  - **When**: `dcfh --meta-dir <e.dcfh> update`
  - **Then**: exit 0; stdout contains `Updating entire repository in <e>`; `e.dcfh/main.idx` bytes changed
- **TC-2**: flag after `update`
  - **When**: `dcfh update --meta-dir <e.dcfh>`
  - **Then**: exit 0; stdout names `<e>`
- **TC-3**: cwd outside any repo
  - **Given**: cwd = an empty temp dir
  - **When**: `dcfh --meta-dir <e.dcfh> update`
  - **Then**: exit 0, no "not a dcfh repository"; stdout names `<e>`
- **TC-4**: `--meta-dir` that doesn't resolve
  - **When**: `dcfh --meta-dir <tmp>/missing.dcfh update`
  - **Then**: non-zero exit; output contains `repository not found: <path> does not exist`; `a` unchanged. (Amended in f: planned text `failed to resolve --meta-dir` was wrong, and the baseline wrote `a` and exited 0.)
- **TC-5**: `status` and `dupes`, flag before and after (4 runs)
  - **When**: `dcfh --json --meta-dir <e.dcfh> <cmd>` and `dcfh --json <cmd> --meta-dir <e.dcfh>`
  - **Then**: exit 0; JSON `repository` == `<e>`. `status` still writes `cache.idx`, so the "`a` bytes unchanged" check also shows it wrote `<e>`'s cache, not `a`'s. `diff` is covered through the shared `runDiffLike` route.

### Non-Functional Test Cases
- **Data integrity**: the "`a` bytes unchanged" assertion in every case is the core check: the bug was a write to the wrong repo.
- **Security**: all repos and meta dirs under `t.TempDir()`, so a failing test can't write outside the sandbox. `--meta-dir` validation (`file` scheme, `*.dcfh` name) is unchanged; covered by existing tests.
- **Performance**: n/a (no hot-path change).
- **Usability**: TC-4 pins the error text a user sees for a bad `--meta-dir`.

## Test Environment
### Setup Requirements
- Go toolchain (the test builds the binary); no network, no real repos.

### Automation
- Runs in `go test ./cmd/...` and the pre-commit `-race` gate (`-d=checkptr=0`).

## Validation Criteria
- [ ] TC-1 to TC-3 fail on the baseline (output recorded) and pass after the fix
- [ ] TC-4 and TC-5 pass
- [ ] `go test ./pkg/... ./cmd/...` passes
- [ ] Pre-commit gate (golangci-lint incl. gosec, `-race`) passes

## Decomposition Check
0 signals. No decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 34.1
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
*To be filled upon completion*

## Lessons Learned
*To be captured during implementation*
