# Move to Go 1.27.5 and x/net v0.64.0 - Plan
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Baseline Commit**: 34c59d4f35892ccb96971ebb1573444657c190c4
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Move to Go 1.27.5 and x/net v0.64.0

**Why (intent):** govulncheck finds four vulnerabilities that dcfh's code reaches: GO-2026-7052, GO-2026-7039, GO-2026-7038 and GO-2026-7037. While they stand, `.githooks/pre-commit` refuses every commit that stages a Go file, so no Go work can land.
**Explicit request:** "Move to Go 1.27.5 and x/net v0.64.0"
**Useful?** Yes: the cost is a version bump and one regression run. The alternatives are to stop all Go work or to bypass the hook, which the project forbids.
- "Move to Go 1.27.5": fixes all four in the standard library. No Go 1.27.x release before it does.
- "x/net v0.64.0": GO-2026-7052 is also in `golang.org/x/net`, and v0.64.0 is the first fixed version. It brings three sibling `golang.org/x` modules up with it.

**Existing code touched:** `go.mod`, `go.sum` and the Dependencies section of `CLAUDE.md`. No Go source.

## Success Criteria
- [ ] A vulnerability scan of the repository reports none that its code reaches (four at baseline)
- [ ] A commit that stages a Go file is accepted by the pre-commit hook again
- [ ] Build, tests and lint give the same results as at baseline, apart from the known flaky wire test
- [ ] The lowest Go version that can build dcfh is unchanged (1.26.0)
- [ ] The documentation names the versions in use

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.2 h · b Requirements: 0.2 h · c Design: n/a · d Implementation plan: 0.2 h
- e Testing plan: 0.1 h · f Implementation: 0.3 h · g Testing: 0.3 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.4 h · **Total**: 1.7 h

**Complexity**: Low
**Dependencies**: the Go module proxy, checksum database and vulnerability database

## Major Milestones
1. **Versions moved**: the toolchain and modules resolve at the new versions
2. **Verified**: scan, build, tests and lint pass, and the hook accepts a Go commit
3. **Closed**: documentation and backlog match

## Risk Assessment
### High Priority Risks
None. A trial in a scratch copy applied both moves, and the scan then found nothing reachable.

### Medium Priority Risks
- **A behaviour change in `encoding/json` or `net/http`**: the wire protocol and the JSON output use the first.
  - **Mitigation**: the full test suite, which covers both.
- **The flaky wire test fails in the hook**: `TestWireRepoDiffAndApplyAgainstInProcessRemote` fails about 3.5 % of runs, before and after the move, and has its own backlog entry.
  - **Mitigation**: record the failure and re-run. Any other failure stops the task.
- **A new vulnerability is published during the task**.
  - **Mitigation**: report it to the owner; do not widen the task.

## Dependencies
- Go 1.27.5 and `golang.org/x/net` v0.64.0, both published
- No team dependencies

## Constraints
- The `go 1.26.0` floor in `go.mod` stays. x/net v0.64.0 itself declares 1.26.0.
- No hook is bypassed and no test is disabled.
- `github.com/go-git/go-git/v5` v5.19.1 has two vulnerabilities that dcfh's code does not reach (GO-2026-6213 and GO-2026-6214, fixed in v5.19.2). Moving it is outside the request, so this task does not do it.

## Open Decisions
- Should go-git move to v5.19.2 in a later task? The owner decides; nothing in this task depends on it.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No: GO-2026-7052 needs both moves

No signals, so no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All five success criteria are met; g- holds the evidence.

## Lessons Learned
A trial in a scratch copy while planning removed most of the risk before exec began.
