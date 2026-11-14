# Unify status onto the generic diff engine - Maintenance
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Keep the single status/diff route, the KD12 lifetime fix and the ref vocabulary correct as the code changes.

## Monitoring Requirements
### System Health
- **Uptime**: N/A. This is a one-shot CLI and a library.
- **Performance**: There is no new hot-path cost. Memoised opens re-stat rather than re-mmap.
- **Resource Usage**: A file ref keeps its mapping and one fd open for the `MetaStore`'s lifetime. For the CLI that is bounded by argv. For long-lived library users it is unbounded (BACKLOG: bound memo/fd retention).

### Application Metrics
- **Error Rates**: CI on `main`. The sentinel tests are:
  - the KD12 lifetime tests (`pkg/lifetime_test.go`, `cmd/dcfh/diff_lifetime_cli_test.go`)
  - five-spelling equivalence (`diff_equivalence_test.go`)
  - wire surface (`wire_surface_test.go`)
  - `TestResolveSnapshotID_RejectsPathEscape`

### Alerting Rules
- **Critical**: SIGSEGV from `dcfh diff`/`status` on a file ref, which would mean the KD12 fix has regressed.
- **Warning**: An equivalence test fails, which means `status` and bare `diff` have drifted apart.
- **Info**: A new ref keyword or alias is added without updating the vocabulary checks (`CanonicalName`, `--vs` allow-list, `parseRefArgs`).

## Maintenance Tasks
### Regular Maintenance Schedule
- **Per change**: The pre-commit gate (test, race with `checkptr=0`, lint, govulncheck) runs on every commit.
- **Per toolchain bump**: Rebuild `golangci-lint` and `govulncheck` with the new toolchain. A stale binary built with older Go blocks the gate.

### Preventive Maintenance
- **New index-reading code paths**: Open through `loadIndexShared` (via `openFileRef`). Do not map directly and unmap on return. Results that outlive the mapping must be detached (`detachResult`).
- **Adding a ref keyword**: Update `CanonicalName`, `vsVocabulary`/`checkVsRef`, `parseRefArgs`'s keyword set and the help text together. The equivalence and `--vs` tests catch omissions only for keywords they already list.
- **Toolchain floor**: The floor is 1.26.0 because of `golang.org/x/net` v0.60.0. Record the dependency that forces any future raise.
- **Dead-code audit**: See `.cwf/docs/dead-code-audit.md`. A candidate is the unreachable fs-scan backstop in `repoCore.PostRunTree`, which was kept deliberately as defence in depth.

## Incident Response
### Common Issues
- **`dcfh diff <tag-with-/>` treated as a path**: by design. The range form is keyword-only, so use `dcfh diff snapshot:<tag> main`.
- **A file named `filesystem` resolves to fs-scan**: by design, since it is an alias. Use `./filesystem`.
- **Terminal left raw after `--interactive-tree`**: a SIGBUS from an `.idx` truncated in place while it was mapped. Run `reset`. This is a known residual (BACKLOG).
- **`dcfhfind cache+main` errors**: by design. Virtual refs are rejected with a clear error.
- **External `Repo` implementer fails to compile**: add `...TreeOption` to `PostRunTree`.

### Troubleshooting Guide
- **Symptom**: `status` and bare `diff` print different output.
- **Diagnosis**: Both must go through `runDiffLike`. Check for a command-specific branch added ahead of it, and compare with `diff_equivalence_test.go`.
- **Resolution**: Move the divergence into `runDiffLike` or `renderStatusLike`, then rerun the equivalence tests.

### Escalation Procedures
- **Level 1**: Reproduce with `$(git rev-parse --show-toplevel)/dcfh diff …` on a test repo.
- **Level 2**: Re-open the task with `/cwf-implementation-exec 32`.
- **Level 3**: `git revert` the squash commit (see h-rollout).

## Performance Optimisation
### Optimisation Areas
- MADV_COLD on retained read-only mappings (BACKLOG, Low).
- `detachResult` clones result strings. Revisit only if profiling shows it on large diffs.

### Scaling Strategy
- N/A for a local CLI.

## Documentation
### Runbooks
- CLAUDE.md (diff vocabulary), `docs/ARCHITECTURE.md`, and the `status`/`diff`/`snapshot status --vs` help text.

### Knowledge Base
- The CHANGELOG `## Task 32` entry records the behaviour changes and accepted residuals.
- BACKLOG holds the nine follow-ups.

## Success Criteria
- [x] Monitoring and alerting operational and validated: the CI gate and the sentinel tests.
- [x] Maintenance procedures documented and automated where possible.
- [x] Team trained on support and incident response procedures: N/A for a single-maintainer repo. The procedures are documented above.
- [x] Performance consistently within acceptable ranges.
- [x] Incident response times meet SLA requirements: N/A, there is no SLA.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
No new operational surface. Maintenance relies on CI, the sentinel tests, and the requirement to update the vocabulary checks together when a keyword is added. Long-lived library users are the open risk, through memo/fd retention and the override leak. Both are backlogged.

## Lessons Learned
The vocabulary is spread across four places: `CanonicalName`, the `--vs` allow-list, `parseRefArgs` and the help text. That spread is the most likely source of future drift. Consolidating them is not justified yet.
