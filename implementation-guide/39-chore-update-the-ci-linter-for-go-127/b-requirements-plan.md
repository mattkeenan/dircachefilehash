# Update the CI linter for Go 1.27 - Requirements
**Task**: 39 (chore)

## Task Reference
- **Tracker ID**: internal-39
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/39-update-the-ci-linter-for-go-127
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Update the CI linter for Go 1.27.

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
<!-- See `requirements.md`, "Trade-off statement". -->
None of weight: the task restores `Correct` (CI checks what it claims to check) at almost no cost to `Simple` or `Efficient`. A pinned version buys `Correct` (the same code gives the same result) for a little `Efficient` (someone has to raise it when Go moves).

## Baseline
The first push with Go 1.27.5 (2026-12-23): the test job passed. The lint job stopped with exit code 3 before it looked at any code, because "the Go language version (go1.26) used to build golangci-lint is lower than the targeted Go version (1.27.5)". Both jobs carried a warning: `actions/setup-go@v5` and, in the lint job, `golangci/golangci-lint-action@v7` "target Node.js 20 but are being forced to run on Node.js 24".

## Functional Requirements
### Core Features
- **FR1**: The CI lint job checks this project's code on its Go 1.27.5 toolchain, and passes when there is nothing to report.
- **FR2**: The CI lint job fails when the code breaks a rule the project has switched on.
- **FR3**: The project's lint configuration stays as it is: the rules, their exclusions and the set of files they cover. The checks inside each rule come with the linter's version. A real issue that the new version reports gets a small fix, or goes to the owner if it needs more.
- **FR4**: Every action that CI uses targets a Node.js version that GitHub still supports. Both jobs otherwise do what they did before, on Go 1.27.5.

### User Stories
- **As the** maintainer **I want** a red CI to mean that something is wrong with the code **so that** I can trust it after a push.

## Non-Functional Requirements
Performance (NFR1), usability (NFR2), maintainability (NFR3): none of its own.

### Security (NFR4)
- The linter comes from its project's own published releases, as now. A copy that is run here is first checked against the checksums published with that release.
- The security rules (gosec) run in CI again; FR3 covers their settings.

### Reliability (NFR5)
- One exact version, stated once in the CI configuration, so that a new linter release cannot change CI's result by itself.

## Constraints
- The Go toolchain stays at 1.27.5, and the language floor at 1.26.0.
- What CI itself does can be proved only by a push, which is the owner's.

## Decomposition Check
No signal applies (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1, NFR4): the published build of the chosen version matches its published checksum. It exits with 0 under CI's conditions: a clean checkout, the generate step first, Go 1.27.5 and the workflow's arguments
- [ ] AC2 (FR2, NFR4): on such a checkout with one planted gosec breach, in a non-test file that compiles, the same build reports that rule and file, and exits with the code for "issues found" (1), not the baseline's 3
- [ ] AC3 (FR3, NFR5): the change touches no rule, exclusion or file selection, adds no suppression, and names one exact version
- [ ] AC4 (FR1): before the merge, the CI step that installs the linter is shown, from its source, to accept the chosen version
- [ ] AC6 (FR4): each action that the workflow uses declares Node.js 24 in its own definition
- [ ] AC7 (FR4): before the merge, the differences between the old and new action versions that affect this workflow are listed from their source, and the jobs' Go steps pass under them
- [ ] AC5 (FR1, FR4): both CI jobs pass on the first push after the merge, with no Node.js deprecation warning. This is checked after the task closes, so it does not hold it open; a failure becomes a new task

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC4, AC6 and AC7 are met. AC5 waits for the owner's push.

## Lessons Learned
A baseline taken from the real CI run gave the tests an exact fault to reproduce (exit code 3).
