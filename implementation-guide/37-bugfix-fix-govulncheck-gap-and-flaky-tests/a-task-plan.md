# Fix govulncheck gap and flaky tests - Plan
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Baseline Commit**: 1f39fb38e64673a5c83a4d05487a528bed3ebda6
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Fix govulncheck gap and flaky tests

**Why (intent):** a dependency change can bring in a known vulnerability without any check noticing, and tests that fail at random teach people to rerun failures instead of reading them. Planning showed that one flaky test was pointing at real bugs in how dcfh handles ssh repositories.
**Explicit request:** "clean up two things; 1) the `govulncheck` gap when only updating go.mod and/or go.sum and 2) the flakey tests"
**Useful?** Yes. The alternative is to run the scan by hand for each module change, as Task 36 did, and to rerun commits that fail at random.
- "the `govulncheck` gap when only updating go.mod and/or go.sum": costs a few seconds on commits that change those files. CI gains the same scan (owner's decision, see Scope).
- "the flakey tests": two causes found, below. Each costs a small fix.

**Existing code touched:** `.githooks/pre-commit`, `.github/workflows/ci.yml`, the ssh client (`pkg/wire_client.go`, `pkg/wire_transport.go`, `pkg/walker_wire.go`), the parser for repository addresses (`pkg/repo.go`) and the viewer's tests (`cmd/dcfh/internal/tui/render_test.go`).

### Flaky tests found
| Test | Fails | Cause |
|---|---|---|
| `TestWireRepoDiffAndApplyAgainstInProcessRemote` | about 3 % of runs | A bug in dcfh: a finished request can still close the connection when its context is cancelled just afterwards |
| `TestRunScreen_QuitAndTeardown`, `TestRunScreen_CtrlCQuits` | rarely, and only with the race detector, which the commit hook uses | A bug in the test: it sends keys to the screen while the screen is still starting |

The second row is new. It came from repeated runs of the whole suite: 60 of `pkg` and 5 of the rest, then 15 and 4 with the race detector. No other test failed.

### Scope
Three decisions by the owner on 2026-12-20 widen the request:
- **Fix ssh updates too.** `dcfh update` on an `ssh://` repository always fails: the ssh process is stopped when the file scan ends, before hashing. It failed in all 4 trials with a local stand-in for ssh. It is the same kind of mistake as the flaky test's, in the same code.
- **Scan in CI as well as in the hook.**
- **Close a security hole in ssh addresses.** The review of d- found it. A repository's config can name an `ssh://` root, and a crafted one makes `dcfh status` run a command: on the user's machine when the host or user starts with `-`, on the remote machine when the path contains shell characters. The hole is older than this task and sits in the code being changed.

Left out, with a backlog entry: "A failed filesystem scan can be mistaken for an empty tree", found on the way. It makes no test fail.

## Success Criteria
- [x] A commit that changes only `go.mod` or `go.sum` is refused when it brings in a vulnerability that dcfh's code reaches
- [x] CI fails when dcfh's code reaches a known vulnerability (the command is proved; the step first runs in CI at the owner's push)
- [x] The tests above pass every time in enough runs to have shown the old failure rate many times over
- [x] An update of an ssh repository completes and records a hash for every file
- [x] Commits that touch neither Go nor module files are as fast as before
- [x] No part of a repository's ssh address can make dcfh run a command

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.5 h · b Requirements: 0.2 h · c Design: 0.2 h · d Implementation plan: 0.2 h
- e Testing plan: 0.1 h · f Implementation: 0.4 h · g Testing: 0.3 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.3 h · **Total**: 2.2 h

**Complexity**: Medium
**Dependencies**: the Go vulnerability database, for the scan

## Major Milestones
1. **Scan gap closed**: the hook and CI both scan module changes
2. **ssh connection fixed**: it lasts as long as the repository is open, and the wire test is stable
3. **Suite stable**: the viewer's tests no longer race

## Risk Assessment
### High Priority Risks
- **An ssh process outlives dcfh or makes it hang**: once ssh no longer stops with the scan, something else must stop it.
  - **Mitigation**: closing the repository ends the process within a fixed time, and a test covers a process that refuses to exit.

### Medium Priority Risks
- **No test against a real ssh server**: trials use a local stand-in.
  - **Mitigation**: the stand-in runs the real `dcfh remote`, and dies when killed, as ssh does. The results say what was not tested.
- **CI fails because of a vulnerability published after the last commit**: correct, but surprising.
  - **Mitigation**: the owner accepted this. The scan is the last step, so the test results still show.
- **Other flaky tests are too rare to have been seen**.
  - **Mitigation**: g- repeats the whole suite with and without the race detector.

## Dependencies
- `golang.org/x/vuln`, run in CI at a fixed version
- No team dependencies

## Constraints
- No test is disabled, skipped or made to retry to hide a failure.
- The wire format and the commands do not change.
- `.githooks/pre-commit` keeps the call to CwF's hook parts above every early exit.

## Open Decisions
- What ends the ssh process, and how long may it take?
- Does the hook run only the scan for a commit of module files, or the tests as well?
- How does CI get the scanner: a third-party action, or the Go toolchain?

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [x] **Complexity**: Does this involve 3+ distinct concerns? Yes: the scan, the ssh connection and the viewer's tests
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes

Two signals, which would normally suggest subtasks. Each part is a few lines and already rehearsed, and the owner asked for one task, so it stays whole.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The request and the three additions by the owner are done. The criteria are met and proved in g-. One is proved only in part: the CI command fails on a vulnerable tree, but the step has not yet run in CI.

## Lessons Learned
One of the "flaky tests" was a true report of a bug. The cause came out only by asking what the test had caught, not how to make it pass.
