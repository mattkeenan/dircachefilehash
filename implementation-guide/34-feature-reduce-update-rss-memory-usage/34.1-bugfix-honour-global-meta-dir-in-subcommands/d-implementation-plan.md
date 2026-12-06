# Honour global --meta-dir in subcommands - Implementation Plan
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Template Version**: 2.1

## Goal
Reorder `update`'s `RunE` preamble so `--meta-dir` is applied before the repo is resolved, with a CLI regression test.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `cmd/dcfh/update.go` (`RunE`, lines 45–62): move the `findDcfhRepo` block after `resolveScopes` and `finaliseRootFlags`.

### Supporting Changes
- `cmd/dcfh/meta_dir_cli_test.go` (new): `TestGlobalMetaDirHonoured`, using `buildDcfhBinary` (`symlink_cli_test.go:442`) and `runDcfhIn` (`diff_lifetime_cli_test.go:16`).
- `CHANGELOG.md`: a `## Task 34.1: …` section in the existing per-task shape (Status/Impact/Changes/Notable), written at retrospective with the BACKLOG retirement.

## Implementation Steps
### Step 1: Failing test
- [ ] Fixture under `t.TempDir()`:
  - repo `a` (`dcfh init .`, then `update`), then pending file `a-only.txt`, so a buggy `update` would change `a`'s index;
  - tree `e` initialised with `dcfh init --external <e> --meta-dir <tmp>/e.dcfh`, then `update` from cwd `e.dcfh`, then pending file `e-only.txt`.
- [ ] Snapshot `a/.dcfh/main.idx` and `a/.dcfh/cache.idx` with `os.ReadFile` (missing = nil) before each case; compare with `bytes.Equal` after.
- [ ] Subtests (cwd `a` unless stated), run in this order:
  1. `update/before`: `--meta-dir <ext> update`. stdout contains `Updating entire repository in <e>`; `e.dcfh/main.idx` bytes changed (it picked up `e-only.txt`).
  2. `update/after`: `update --meta-dir <ext>`. stdout names `<e>`.
  3. `update/outside`: cwd = a fresh empty `t.TempDir()`, `--meta-dir <ext> update`. Exit 0, stdout names `<e>`.
  4. `update/bad-meta-dir`: `--meta-dir <tmp>/missing.dcfh update`. Non-zero exit; output contains `repository not found: <path> does not exist`. (Amended in f: the planned `failed to resolve --meta-dir` was wrong, and the baseline wrote `a` and exited 0.)
  5. Table over `status` and `dupes` × flag before/after the subcommand (`--json --meta-dir <ext> <cmd>` and `--json <cmd> --meta-dir <ext>`); the JSON `repository` field equals `<e>`. (`diff` is left out: bare `diff` shares `status`'s `runDiffLike` route.)
- [ ] Every case: `a`'s index bytes unchanged.
- [ ] Run `go test ./cmd/dcfh -run TestGlobalMetaDirHonoured`. Cases 1–3 must **fail** on the baseline; record the output in f-implementation-exec.

### Step 2: Fix
- [ ] In `update.go`, order the preamble as `resolveScopes` → `finaliseRootFlags` → `findDcfhRepo` (with the existing "Run 'dcfh init <dir>'" hint), matching `status.go:58–77`.
- [ ] Add a why-comment to `findDcfhRepo` (`common.go:320`): `DisableFlagParsing` commands must call it only after `finaliseRootFlags`, because the first call caches cwd discovery and callers keep copies, so a later `--meta-dir` can't take effect.
- [ ] Re-run the test: all subtests pass.

### Step 3: Regression and gates
- [ ] `go test ./pkg/... ./cmd/...`
- [ ] Pre-commit gate (golangci-lint incl. gosec, `-race` with `-d=checkptr=0`).

### Step 4: Documentation
- [ ] No help-text change: `--meta-dir` help already describes the intended behaviour.

## Code Changes
### Before (`cmd/dcfh/update.go:45–62`)
```go
RunE: func(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	repoRoot, metaDir, err := findDcfhRepo()
	if err != nil { /* init hint */ return err }
	state, prints, ignores, paths, noIgnoreFile, err := resolveScopes(args, cmdUpdate)
	if err != nil { return err }
	if err := finaliseRootFlags(cmd); err != nil { return err }
```

### After
```go
RunE: func(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	state, prints, ignores, paths, noIgnoreFile, err := resolveScopes(args, cmdUpdate)
	if err != nil { return err }
	if err := finaliseRootFlags(cmd); err != nil { return err }
	repoRoot, metaDir, err := findDcfhRepo()
	if err != nil { /* init hint */ return err }
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

**If you must defer work**:
1. Get user approval with clear rationale
2. Update success criteria to reflect descoped work
3. Create follow-up task immediately
4. Document deferral in Actual Results section

## Decomposition Check
0 signals (one statement reorder plus one test file). No decomposition.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 34.1
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
*To be filled upon completion*

## Lessons Learned
*To be captured during implementation*
