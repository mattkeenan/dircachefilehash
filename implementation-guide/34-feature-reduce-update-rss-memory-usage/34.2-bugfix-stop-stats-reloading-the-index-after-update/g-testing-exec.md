# Stop Stats() reloading the index after update - Testing Execution
**Task**: 34.2 (bugfix)

## Task Reference
- **Task ID**: internal-34.2
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.2-stop-stats-reloading-the-index-after-update
- **Template Version**: 2.1

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status

## Test Results

### Functional Tests
| Test ID | Test case | Status | Notes |
|---|---|---|---|
| TC-1 | `TestUpdateTotalsMatchStats/empty` | PASS | `{0, 0}` |
| TC-2 | `…/fresh` | PASS | `{3, 12}` |
| TC-3 | `…/incremental` | PASS | `{4, 22}` |
| TC-4 | `…/deletion` | PASS | `{2, 6}` |
| TC-5 | `…/cache-tombstone` | PASS | `{2, 6}`; tombstone not counted |
| TC-6 | `…/path-scoped` | PASS | `{2, 16}`, matching the baseline probe (main.idx keeps only in-scope entries) |
| TC-7 | `TestApplyDoesNotReloadMainIndex` | PASS | baseline red, recorded in f |
| TC-8 | `TestRenderUpdateResult` (4 subtests) | PASS | ESC stripped; "Updated with warnings"; `showTree` false |
| TC-9 | `TestApplyRenameFaultWarns/full`, `/path-scoped` | PASS | one warning naming the temp, no wrap prefix; both indices byte-identical |
| TC-10 | `TestApplyVanishedTempFails` | PASS | baseline red (nil error), recorded in f; now a hard, non-retained error |
| TC-11 | `TestAtomic_MainRenameFault_PreservesIndex` | PASS | assertions unchanged |

Regression:
- `go test ./pkg/... ./cmd/...` passes.
- `-race` (`-d=checkptr=0`) passes.
- `golangci-lint` reports 0 issues.
- The pre-commit gate passed on the f checkpoint (822c6da7).

### Non-Functional Tests
**RSS.** Task 33 synthetic corpus (`rssprobe gen --seed 33 --entries 2245322`, `main.idx` 569,792,080 B, identical to Task 33), 10 % `mutate --seed 33` (179,626 / 22,453 / 22,453, identical to Task 33).
- **Method:** A/B of a baseline build (be0aaecb) against the branch build (822c6da7), in-tree meta dir, 2 runs each, interleaved. Peak is the child's Maxrss from `getrusage`.
- **Why not `rssprobe run`:** it is pinned to `/usr/bin/dcfh` and a fixed version string, and `/usr/bin/time` isn't installed.

| run | baseline Maxrss | 34.2 Maxrss | ×idx (34.2) | file_count / total_size |
|---|---|---|---|---|
| fresh | 1205 / 1165 MiB | 24.8 / 24.2 MiB | 0.04× | identical: 2,245,322 / 4,601,170,682 |
| incremental 10 % | 2362 / 2343 MiB | 1651 / 1652 MiB | 2.9× | identical: 2,245,322 / 4,600,035,974 |

- **Fresh:** the whole Stats() peak is gone. Fresh update now runs at the pipeline's own ~25 MB, which matches Task 33's attribution. The target was "well under 1×"; the result is 0.04×.
- **Incremental:** the post-rename spike is gone. The peak is now the pipeline plateau, about 1.65 GB, which matches Task 33's 1.65–1.72 GB plateau. That's −30 % against the baseline. The rest is 34.3/34.4/34.5 territory: retained mappings, the skiplist, and idle heap.
- **Concurrency:** the `-race` run covers the totals hand-off.
- **Security:** all fixtures are under `t.TempDir()`, and the corpus is under `/var/tmp/dcfh-t33` (0700).

## Test Failures
None.

During authoring, one expected constant in `TestApplyRenameFaultWarns/full` was wrong: it omitted the rewritten `sub/b.txt`. That was fixed in f before the checkpoint.

## Coverage Report
`go test -cover ./pkg/` on the changed functions:

| function | coverage |
|---|---|
| `performPipelineScan`, `runUpdate`, `runUpdateCollecting`, `indexRetainedError.Error` | 100 % |
| `runUpdatePipeline` | 92.7 % |
| `Apply` | 84.8 % |
| `updateFullRepository` | 84.6 % |
| `discardMainIndexTemp` | 83.3 % |
| `addSerialised` | 83.3 % |
| `promoteMainIndex` | 80 % |
| `updateSpecificPaths` | 78.6 % |
| `serialiseForWrite` | 77.8 % |
| `runWriteStage` | 76.5 % |
| `indexRetainedError.Unwrap` | 0 % |

The uncovered lines are error paths that `Serialise`/`TempIndexWriter` cannot produce in tests: the short-slice error (noted in e as untested), plus debug-gated logging. `Unwrap` is untested.

## Security Review

**State**: no findings

No security problems. Output is sanitised in human mode and escaped in JSON, and `UpdateResult` stays local. Lifecycle:
- a failed or cancelled run discards the temp;
- a failed rename keeps the temp and `cache.idx` and suppresses the tree;
- a vanished temp is a hard error.

Concurrency: the totals are read after `wg.Wait()`.

One pattern-risk note, (e): the unsafe cast in `RepoStats.addSerialised` is safe on `Serialise`'s aligned, full-length heap buffer. Validate alignment and entry validity if the cast is ever reused on mmapped, wire or repair-tool bytes.

```cwf-review
state: no findings
summary: Clean; only a pattern-risk note on the unsafe binaryEntry cast in addSerialised, safe here because Serialise returns an aligned full-length heap buffer.
```

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 34.2
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
- An A/B of two builds on the same corpus is cheaper than adapting the pinned `rssprobe run`. It's enough for a peak comparison; it doesn't attribute (a)–(d).
- For retrospective: the synthetic corpus at `/var/tmp/dcfh-t33/synth` (about 2.25M files) and the baseline worktree in the scratchpad are kept for 34.3–34.6 re-measurement.
