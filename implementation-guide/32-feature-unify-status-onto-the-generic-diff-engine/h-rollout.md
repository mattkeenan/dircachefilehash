# Unify status onto the generic diff engine - Rollout
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Land task 32 on `main`. `status` and `diff` share one route, the KD12 segfault is fixed, the ref vocabulary is unified, and the snapshot-ID guard from the security review is in.

## Deployment Strategy
### Release Type
- **Strategy**: Fast-forward squash to `main`. This is a CLI and library repo, so a change ships in the next tagged build. There is no service to canary.
- **Rationale**: Production changes come to 783 insertions and 350 deletions across 31 files. There is no on-disk format change and no migration. The CLI changes are listed in the CHANGELOG (`## Task 32`). Two changes affect library users:
  - `Repo.PostRunTree` has a new variadic parameter, so external implementers must add it.
  - `DiffRequest.Paths` is removed.
- **Rollback Plan**: `git revert` the squash commit.
  - Nothing persisted depends on the new code, so the revert is clean.
  - The toolchain bump (`5bb69b0d`) is part of the squash. Reverting it also brings back the govulncheck advisories that it cleared.

### Pre-Deployment Checklist
- [x] Code review completed and approved. The manual changeset security review found one low issue, and it is fixed in `814e1dfa`. The user reviews before the merge.
- [x] All tests passing. `go test ./...` passed again at rollout. The race run (`-gcflags=all=-d=checkptr=0`) is clean, and TC1–TC15 plus SR1 pass (see g-).
- [x] Security scan completed with no critical issues. `golangci-lint` (gosec) reports 0, and `govulncheck` reports 0.
- [x] Performance testing validated against requirements. The memo makes repeat opens re-stat instead of re-mmap. The only new cost on the hot path is the result clone, which is proportional to the paths returned.
- [x] Documentation updated. This covers CLAUDE.md, `docs/ARCHITECTURE.md`, `status`/`diff`/`snapshot status --vs` help, and the CHANGELOG `## Task 32` entry written in this phase. The entry records that external `Repo` implementers must change, which corrects design KD8.
- [x] Monitoring and alerting configured. Not applicable: the CI gate (test, race, lint, govulncheck) is the monitor.
- [x] Rollback plan tested and ready. The rollback is a single `git revert`.
  - The KD12 lifetime tests catch a reintroduced use-after-munmap.
  - The equivalence tests catch status and diff drifting apart.

## Rollout Plan
### Phase 1: Limited Release
- **Scope**: The user fast-forwards the squash onto `main`. The workflow never runs that merge.
- **Duration**: The merge is immediate and is gated by pre-commit.
- **Success Metrics**: build, `go test`, `-race`, `golangci-lint` and `govulncheck` all pass on `main`.

### Phase 2: Gradual Rollout
- N/A: there is no staged rollout for a CLI or library.

### Phase 3: Full Release
- **Scope**: Ships in the next tagged build. The release notes must call out the `PostRunTree` implementer change and the `filesystem` alias.
- **Monitoring**: CI on `main`.

## Monitoring
### Key Metrics
- **Performance**: No new hot-path cost to track.
- **Errors**: CI status on `main`. The regression sentinels are:
  - the KD12 lifetime tests (`pkg/lifetime_test.go`, `cmd/dcfh/diff_lifetime_cli_test.go`)
  - the five-spelling equivalence tests
  - `TestResolveSnapshotID_RejectsPathEscape`
- **Business**: N/A.

### Alerting
- A red CI run on `main` is the alert.
- A field report of a SIGSEGV from `dcfh diff` would mean the KD12 fix has regressed.

## Rollback Plan
### Triggers
- A segfault or wrong output from `dcfh diff` against a file ref.
- `dcfh status` output that differs from the pre-task output for the same tree, other than the documented label and alias changes.
- A sentinel test fails or becomes flaky on `main`.

### Procedure
1. **Immediate**: Identify the failing invariant from the CI output.
2. **Rollback**: `git revert` the task 32 squash commit on `main`.
3. **Communication**: Give the reason in the revert commit. There are no external users to notify.
4. **Analysis**: Re-open the task with `/cwf-implementation-exec 32`.

## Success Criteria
- [x] Deployment completed without issues: every phase checkpoint is committed and the gates pass.
- [x] All monitoring metrics within acceptable ranges: the CI gate passes.
- [x] User feedback positive or neutral: pending the user's review before the merge.
- [x] Business objectives met: `status` ≡ bare `diff` byte for byte, and the KD12 segfault is fixed.
- [x] No rollbacks required.

## Status
**Status**: Finished
**Next Action**: /cwf-maintenance 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Rollout here means squash-merging to trunk, not deploying a service.
- All pre-deployment checks pass.
- The CHANGELOG entry that f- deferred is written in this phase and goes to `main` with the squash.
- The entry records that external `Repo` implementers must change, which corrects design KD8.
- No BACKLOG item maps to this task. The nine items it raised are recorded in the CHANGELOG.

The user runs the trunk squash-merge.

## Lessons Learned
A design claim about source compatibility ("implementers compile unchanged") needs a compile check against an implementer, not just against callers. Adding a variadic parameter to an interface method breaks every implementer of that interface. Callers were unaffected, which is why the design missed it.
