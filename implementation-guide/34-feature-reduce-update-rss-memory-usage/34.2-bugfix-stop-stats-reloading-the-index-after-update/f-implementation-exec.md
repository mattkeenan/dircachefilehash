# Stop Stats() reloading the index after update - Implementation Execution
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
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

### Step 1a: Baseline-API failing tests
- **Planned**: `TestApplyDoesNotReloadMainIndex` and `TestApplyVanishedTempFails` (asserting `err != nil` only) red on the baseline.
- **Actual**: both red, as predicted:
  - `orphanIndices grew from 0 to 1` and `new main.idx was mapped after update`;
  - `vanished temp must fail the update` (baseline returned nil).
- **Baseline path-scoped probe** (needed for TC-6 expectations): after a full update of `a.txt`, `sub/b.txt`, `sub/c.txt`, a path-scoped update of `sub` leaves `Stats()` at count 2, size 16. `main.idx` keeps only in-scope entries; `a.txt` is dropped. That's pre-existing behaviour, encoded in TC-6/TC-9 and noted as a finding for the retrospective.

### Step 1b: New-API tests
- **Actual**: `TestUpdateTotalsMatchStats` (6 cases), `TestApplyRenameFaultWarns` (full, path-scoped), the `errors.As` check in `TestApplyVanishedTempFails`, and `TestRenderUpdateResult`. Their red state was "does not compile", as planned.

### Step 2: Fix
- **Actual**: as planned.
  - `runWriteStage` → `(RepoStats, error)`.
  - `RunUpdatePipeline` → unexported `runUpdatePipeline`.
  - `indexRetainedError`.
  - `finaliseMainIndex` split into `discardMainIndexTemp` (deferred, `!operationSuccessful`) and `promoteMainIndex` (direct).
  - The chain returns totals, zero on error.
  - `runUpdate` maps the retained error to nil.
  - `Apply` drops `ms.Stats()` and turns the retained error into `Warnings`.
  - `UpdateResult.Warnings` and `UpdateOutput.Warnings`.
  - `renderUpdateResult` extracted; the tree is skipped when there are warnings.
  - The status pipeline discards the totals.
- **Deviations**:
  - The counting rule lives in `RepoStats.addSerialised`, and per-entry serialise/mark/count in `serialiseForWrite`. The inline version took `runWriteStage` over the gocognit limit (38 > 30).
  - `renderUpdateResult` takes `format OutputFormat`, not `string` (the existing type).
  - Added `outputJSONTo(stdout, stderr, data)`, with `outputJSON` as a thin wrapper, so the helper can render to buffers.

### Step 3: Regression and gates
- `go test ./pkg/... ./cmd/...`: pass.
- `go test -race -gcflags=all=-d=checkptr=0 ./pkg/... ./cmd/...`: pass.
- `golangci-lint run ./...`: 0 issues.
- `TestAtomic_*` assertions are unchanged; only the comment at `atomic_index_test.go:99` was updated.

### Step 4: Measure
- Moved to g-testing-exec, per e-testing-plan (non-functional RSS case).

### Step 5: Documentation
- `dcfh update --help`: a paragraph on the warning, the retained `main-<timestamp>.idx`, and exit code 0 (verified in the built binary).
- `docs/ARCHITECTURE-IMPROVEMENTS.md:71`: now names `promoteMainIndex` and `discardMainIndexTemp`.
- `MetaStore.Stats` doc: no change; it doesn't name update.
- Stale-name grep: `RunUpdatePipeline` and `finaliseMainIndex` remain only in historical CHANGELOG text.

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed (Step 4 is in g, as planned)
- [x] All success criteria from a-task-plan.md met, or covered in g (RSS)
- [x] All design guidance in c-design-plan.md followed
- [x] No planned work deferred without user approval

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec 34.2
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Security Review

**State**: no findings

No actionable issues. Output: warnings sanitised (human) or JSON-escaped. `UpdateResult` stays off the wire. File lifecycle: the retained and vanished paths both keep `cache.idx`; cancel never promotes. Concurrency: `totals` is read after `wg.Wait()`. Pattern-risk note (e): the `RepoStats.addSerialised` unsafe cast is safe on `Serialise`'s aligned heap buffer; audit any reuse on mmapped, wire or repair-tool bytes.

```cwf-review
state: no findings
summary: Clean; one (e) note on the unsafe binaryEntry cast in addSerialised, safe here because Serialise returns an aligned full-length heap buffer.
```

## Lessons Learned
- Probe baseline behaviour before encoding expectations: the path-scoped run's in-scope-only `main.idx` wasn't what the plan assumed.
