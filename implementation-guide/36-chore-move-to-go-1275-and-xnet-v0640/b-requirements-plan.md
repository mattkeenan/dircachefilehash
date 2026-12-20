# Move to Go 1.27.5 and x/net v0.64.0 - Requirements
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Move to Go 1.27.5 and x/net v0.64.0.

## Standing Requirements
<!-- These come first, in every task, and outrank this task's own requirements.
     Don't reword, reorder or delete them; your own go below, from FR1. A task
     may state different weighting factors, with a reason, in its own
     requirements; it does not edit this block.
     They belong to the project. To change them everywhere, edit
     .cwf/docs/conventions/standing-requirements.md, which also says how to
     apply them (existing code, goal ownership, security). Changing them here
     is reported at review as a difference from that file.
     They are the standard the work is judged against, not steps to carry out. -->
Four objectives, in order. Each is roughly 3–30× less important than the one
before; the factors cannot be measured, so treat them as fudge factors and salt
to taste. A decision says which objectives it trades against which, and roughly
by how much.
**Useful** — Is it worth having at all? Ask it of what exists, not only of what is added.
**Correct** — Does it work and give the right result? Security is part of this.
**Simple** — Is it simple to understand, and simple to use?
**Efficient** — Least code, least maintenance, least run time.

## Trade-offs
Correct over Efficient, by a wide margin: the full regression run costs minutes, and it is the only check that a standard library change has not altered dcfh's behaviour. No objective is given up to meet these requirements.

## Functional Requirements
### Core Features
- **FR1**: dcfh builds with Go 1.27.5 by default, locally and in CI.
- **FR2**: dcfh uses `golang.org/x/net` v0.64.0. Other modules move only as far as that version requires.
- **FR3**: A Go version of 1.26.0 remains enough to satisfy the module's declared minimum.
- **FR4**: The project's description of its dependencies names the versions in use.

### User Stories
- **As a** dcfh developer **I want** the commit hook to accept Go changes again **so that** work can land without bypassing it

## Non-Functional Requirements
### Performance (NFR1)
None. No dcfh code changes, and no speed target depends on the Go patch release.

### Usability (NFR2)
None beyond NFR5: commands, options and output do not change.

### Maintainability (NFR3)
- The versions are stated only where they already are. The task adds no new place to keep in step.

### Security (NFR4)
- None of the code dcfh reaches has a vulnerability listed in the Go vulnerability database. Baseline: four.
- Modules and toolchains the `go` command downloads are verified against the public checksum database. How CI's setup action fetches Go does not change and is out of scope.

### Reliability (NFR5)
- Every test that passes at baseline passes after the move. The one exception is `TestWireRepoDiffAndApplyAgainstInProcessRemote`, which fails about 3.5 % of runs at baseline (7 in 200) with "wire client closed"; AC7 sets its limit.

## Constraints
- The owner named both versions, so neither is open to choice.
- `github.com/go-git/go-git/v5` stays at v5.19.1. Its two known vulnerabilities are not reached by dcfh's code.
- No hook is bypassed, no test is disabled and no scan finding is suppressed.
- If a newly published vulnerability is reached by dcfh's code, it is reported to the owner, who decides. AC5 stays open until then.

Decision (author): AC5 uses a real commit and not the hook's all-files mode, which an earlier version of this plan named. That mode fails at its gopls step with the old versions too, for a reason unrelated to this task, so it cannot show whether the task worked. It has its own backlog entry, "pre-commit --all fails at gopls on the non-Linux fsdedupe files" — context for reviewers; does not settle a security or privacy finding.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1): a build in the repository, with no version override, reports Go 1.27.5, and both CI jobs still take their Go version from `go.mod`. The first CI run after the push confirms it there
- [ ] AC2 (FR2): the resolved module list shows x/net v0.64.0, every other changed module is one x/net v0.64.0 requires, directly or through another, and the module files need no further tidying
- [ ] AC3 (FR3): the declared minimum Go version is still 1.26.0
- [ ] AC4 (FR4): no current documentation names the old toolchain or x/net version as the one in use
- [ ] AC5 (NFR4): the vulnerability scan reports 0 vulnerabilities reached, and the pre-commit hook accepts a commit that stages a Go file, with output showing that the scan ran. The commit is made in a throwaway clone, so no stray Go change reaches this repository
- [ ] AC6 (NFR4): the checksum database is on, with no module exempted, when the new versions are fetched, and module verification passes
- [ ] AC7 (NFR5): the full test suite and lint pass. Only the known flaky test may fail, at most 15 times in 200 runs and always with "wire client closed"

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC7 are met. For AC1, the first CI run after the push is still to come.

## Lessons Learned
Run a proposed acceptance check on the old state before making it a requirement.
