# Streaming merge-iterator for update and status - Maintenance
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
Keep the streaming compare, drop-behind and the rename-only index invariant correct as the code changes.

## Monitoring Requirements
### System Health
- **Uptime**: N/A, one-shot CLI and library.
- **Performance**: wall time unchanged within noise (NFT-1).
- **Resource Usage**: peak RSS of update/status should stay well under 1× `main.idx` (NFT-1: 0.30× incremental update, 0.75× status with 10 % changed). Re-measure with the Task 33 corpus when the remaining Task 34 subtasks land.

### Application Metrics
- **Error Rates**: CI. Sentinels: drop-behind pagemap tests, merge-iterator ordering/duplicate tests, status/diff byte-equivalence tests, `TestPopBackupRefusesBackupOutsideStack`.

### Alerting Rules
- **Critical**: SIGBUS or checksum/validation errors on a loaded index: something rewrote an index in place while mapped.
- **Warning**: RSS creeping back towards the skiplist plateau: a new path is materialising the index or holding refs that refault dropped pages.
- **Info**: `TestWireRepoDiffAndApplyAgainstInProcessRemote` flakes (~3.5 %, pre-existing, BACKLOG).

## Maintenance Tasks
### Regular Maintenance Schedule
- **Per change**: pre-commit gate (test, race with `checkptr=0`, lint, govulncheck).

### Preventive Maintenance
- **New writers of `.dcfh/*.idx`**: write a temp and rename. Never `O_TRUNC`, `os.Create`, `os.WriteFile`, `O_RDWR`/`WriteAt` or a `MAP_SHARED` write on a live index; a dropped page refaults from the file and would read unvalidated bytes or SIGBUS.
- **Releasing pages**: go through `mmapIndexFile.dropPages` only. `madviseDrop` on heap, anonymous or written private memory zero-fills it.
- **Results that outlive a run**: clone strings taken from the mapping (as `recordAdded`/`recordDeleted`/`OnMatch` do).
- **Backup directories**: `inBackupDir` compares `filepath.Abs` without resolving symlinks; revisit if backups ever cross a trust boundary.
- **Dead-code audit**: see `.cwf/docs/dead-code-audit.md`. Candidate: skiplist loaders now unused by update/status.

## Incident Response
### Common Issues
- **Two runs in the same second clash on a temp index name**: no repository lock; same as baseline. Re-run.
- **A backup is missing from the stack, or pop/discard skips it**: its metadata names a file outside `.dcfh/fixes/<type>/`. Restore manually after checking the file.
- **Out-of-order or duplicate index**: falls back to the skiplist path (`Sorted` false); correct but uses the old RSS.

### Troubleshooting Guide
- **Symptom**: high RSS on update/status.
- **Diagnosis**: check whether the index loaded `Sorted` (a malformed index disables the shortcut) and whether a caller keeps `binaryEntryRef`s past the drop window.
- **Resolution**: repair the index with `dcfhfix`, or keep the caller within the streaming contract.

### Escalation Procedures
- **Level 1**: reproduce on a copy of the repo with `$(git rev-parse --show-toplevel)/dcfh`.
- **Level 2**: re-open with `/cwf-implementation-exec 34.3`.
- **Level 3**: `git revert` the squash (see h-rollout).

## Performance Optimisation
### Optimisation Areas
- Remaining Task 34 BACKLOG items: path-scoped `refreshFsScanCache` reload, returning freed heap between phases, zero-copy keys where the skiplist remains.

### Scaling Strategy
- N/A for a local CLI. RSS now scales with the drop window and changed entries, not index size.

## Documentation
### Runbooks
- The rename-only invariant is documented at `dropPages`, `restoreByRename` and `NewTempIndexWriter`.

### Knowledge Base
- CHANGELOG `## Task 34.3` (written at retrospective) and the BACKLOG follow-ups.

## Success Criteria
- [x] Monitoring and alerting operational and validated: CI gate and sentinel tests.
- [x] Maintenance procedures documented and automated where possible.
- [x] Team trained on support and incident response procedures: N/A, single maintainer; documented above.
- [x] Performance consistently within acceptable ranges.
- [x] Incident response times meet SLA requirements: N/A, no SLA.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
No new operational surface. The main ongoing risk is a future in-place index writer; the invariant is written beside each writer and enforced by review.

## Lessons Learned
An invariant enforced only by comments is fragile. A test that fails if any `.dcfh/*.idx` writer opens without `O_EXCL` + rename would be cheaper than relying on the reviewer to remember it.
