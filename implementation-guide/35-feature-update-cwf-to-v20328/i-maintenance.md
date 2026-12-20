# Update CwF to v2.0.328 - Maintenance
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Keep the vendored CwF v2.0.328 install and our hook integration working.

## Monitoring
There is no service to monitor. The checks run as part of normal work:
- **Every checkpoint**: `cwf-checkpoint-commit` runs `cwf-manage validate`. A permission violation is fixed on sight; a sha256 violation is reported, never re-recorded.
- **Every commit**: `.githooks/pre-commit` runs the CwF dispatcher and, for Go files, our gate.

## Maintenance Tasks
- **After switching branches**: `.cwf/scripts/cwf-manage fix-security`.
- **At the next CwF upgrade**: follow the "Upgrading an existing install" section of the CwF `INSTALL.md`, in a task of its own. The owner runs the update in a terminal with Claude Code closed. Then:
  - check that both dispatcher calls are still in `.githooks/pre-commit`;
  - check `.claude/settings.json` for hook entries whose script the release no longer ships;
  - check whether the four defects logged below are fixed.

## Common Issues
| Symptom | Cause | Resolution |
|---|---|---|
| `validate` reports many permission violations | a branch switch reset CwF's file modes | `cwf-manage fix-security` |
| A commit with Go files is refused by govulncheck | four vulnerabilities in go1.27.4 | backlog: "Move to Go 1.27.5 and x/net v0.64.0 for four vulnerabilities" |
| govulncheck fails with a network error | sandboxed command | run the commit outside the sandbox |
| Lint reports 0 issues on bad staged code | `golangci-lint --new` ignores staged code when the tree is dirty | commit from a clean tree; backlog: "Pre-commit lint misses staged Go code when the tree is dirty" |
| Unstaged parts of a Go file get committed | the hook re-stages whole files | do not partly stage Go files; backlog: "Pre-commit commits unstaged hunks of partly staged Go files" |
| `control` says g- is "not yet committed" though it is | CwF wants a g- review seal, which an empty changeset never gets | check for the g- checkpoint commit and carry on; backlog: "Report CwF v2.0.328 defects found in Task 35" |
| `cwf-manage update` stops on `.cwf/task-stack.lock` | v1.1.201 does not expect the file | confirm it is empty and no CwF command is running, then remove it |
| "privacy: the scanner is not configured" | the privacy gate is not set up, so nothing is scanned | backlog: "Enable the privacy gate" |

## Follow-up Work
All in `BACKLOG.md`: the five entries named above, "Migrate task docs to v2.2" and "Refresh stale sections of CLAUDE.md". The Go upgrade comes first.

## Success Criteria
- [x] Recurring checks identified and already automated
- [x] Common issues documented with resolutions
- [x] Follow-up work logged

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
No new automation was needed: `validate` and the hooks cover the recurring checks.

## Lessons Learned
Most of the known problems here were in our own hook before the upgrade; testing the CwF integration exposed them.
