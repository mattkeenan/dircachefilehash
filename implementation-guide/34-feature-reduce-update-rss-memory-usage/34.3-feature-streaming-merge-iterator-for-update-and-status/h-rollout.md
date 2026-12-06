# Streaming merge-iterator for update and status - Rollout
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
Land 34.3 on the parent branch `feature/34-reduce-update-rss-memory-usage` (tip `57be8bc5`, Task 34.2). Update and status compare against a cursor merge over the mapped main+cache, with drop-behind, instead of materialising a skiplist.

## Deployment Strategy
### Release Type
- **Strategy**: Fast-forward squash onto the parent branch; Task 34 lands on `main` later. CLI and library repo: ships in the next tagged build, no service to canary.
- **Rationale**: Production Go is 14 files, +483/−137 (20 files, +1884/−138 with tests and docs). No on-disk format change, no migration. Library surface: one additive exported field (`Sorted bool`); the rest is unexported. Behaviour changes users may notice:
  - `PopBackup` now restores via temp + rename instead of copying in place, and refuses backup metadata naming a file outside the stack.
  - Temp index writers remove-then-`O_EXCL` instead of `O_TRUNC`.
- **Rollback Plan**: `git revert` the 34.3 squash on the parent branch. Nothing persisted depends on the new code.

### Pre-Deployment Checklist
- [x] Code review completed and approved. f and g changeset security reviews (cap raised to 1000 lines at the user's request) both end "no findings" after three fix rounds. The user reviews before landing.
- [x] All tests passing. vet, `golangci-lint` (0 issues), `go test ./pkg/... ./cmd/...` and the `-race` gate (`-d=checkptr=0 -short`) pass at g Pass 4; HEAD differs from it only in workflow docs.
- [x] Security scan completed with no critical issues. gosec 0; every new G304 suppression cites the real guard (`inBackupDir`, fixed suffix + `O_EXCL`).
- [x] Performance testing validated against requirements. NFT-1 on the Task 33 corpus: incremental update RSS 1647 → 162 MiB (0.30× `main.idx`); status 10 % changed 2962 → 407 MiB; status clean 2642 → 176 MiB. Incremental wall time 7.3 → 8.1 s median is inside the run-to-run spread (6.2–9.5 s), recorded as noise. `main.idx` entry regions and status JSON are byte-identical to the baseline.
- [x] Documentation updated. The rename-only invariant is stated where it matters (`dropPages`, `restoreByRename`, `NewTempIndexWriter`). The CHANGELOG entry is written at retrospective, as for 34.1 and 34.2.
- [x] Monitoring and alerting configured. N/A: the CI gate is the monitor.
- [x] Rollback plan tested and ready. Single `git revert`.

## Rollout Plan
### Phase 1: Limited Release
- **Scope**: The user fast-forwards the squash onto `feature/34-reduce-update-rss-memory-usage`. The workflow never runs that merge.
- **Duration**: Immediate, gated by pre-commit.
- **Success Metrics**: build, test, `-race` and lint pass on the parent branch.

### Phase 2: Gradual Rollout
- N/A: Task 34 reaches `main` as one unit after its remaining subtasks.

### Phase 3: Full Release
- **Scope**: Next tagged build after Task 34 lands on `main`.
- **Monitoring**: CI on `main`; RSS re-measured by the later Task 34 subtasks.

## Monitoring
### Key Metrics
- **Performance**: peak RSS of `dcfh update` / `dcfh status` against `main.idx` size (target stays well under 1×).
- **Errors**: CI. Sentinels: the drop-behind pagemap tests, the merge-iterator ordering/duplicate tests, the status/diff byte-equivalence tests, `TestPopBackupRefusesBackupOutsideStack`.
- **Business**: N/A.

### Alerting
- A red CI run is the alert.
- A SIGBUS or wrong entries after a refault in the field would mean something rewrote an index in place.

## Rollback Plan
### Triggers
- Any status/update output differing from the pre-task output for the same tree.
- SIGBUS or checksum errors on a loaded index.
- RSS regression back towards the skiplist plateau.
- A sentinel test fails or becomes flaky (the pre-existing `TestWireRepoDiffAndApplyAgainstInProcessRemote` flake is tracked in BACKLOG and excluded).

### Procedure
1. **Immediate**: Identify the failing invariant from CI output.
2. **Rollback**: `git revert` the 34.3 squash.
3. **Communication**: Reason in the revert commit; no external users to notify.
4. **Analysis**: Re-open with `/cwf-implementation-exec 34.3`.

## Success Criteria
- [x] Deployment completed without issues: all phase checkpoints committed, gates pass.
- [x] All monitoring metrics within acceptable ranges: RSS ≤ 0.75× `main.idx` on every NFT-1 run.
- [x] User feedback positive or neutral: pending the user's review before landing.
- [x] Business objectives met: incremental update plateau cut ~10×, status ~7–15×.
- [x] No rollbacks required.

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Rollout means squash-landing on the parent branch, not deploying a service. All pre-deployment checks pass. The user runs the landing.

## Lessons Learned
`MADV_DONTNEED` drop-behind turns "indices are only ever replaced by rename" from a convention into a correctness invariant. Rolling out meant hunting down the in-place writers (`PopBackup`, temp-writer `O_TRUNC`) and recording the invariant beside each writer.
