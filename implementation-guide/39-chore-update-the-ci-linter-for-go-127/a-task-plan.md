# Update the CI linter for Go 1.27 - Plan
**Task**: 39 (chore)

## Task Reference
- **Tracker ID**: internal-39
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/39-update-the-ci-linter-for-go-127
- **Baseline Commit**: 184c01a6ff949bce1507d205600a48d1c0a9f307
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Update the CI linter for Go 1.27

**Why (intent):** CI's lint job fails on every push. Its pinned golangci-lint (v2.11.2) was built with Go 1.26 and refuses a project whose toolchain is Go 1.27.5. Until it runs, no push to `main` gets the lint and gosec checks, and a red CI hides new failures.
**Explicit request:** "yes, create the chore task for the CI linter version". Widened by the owner after the first plan review, about the two actions that GitHub warns target Node.js 20: "ok, update those two as well"
<!-- Useful? and Existing code touched: see `planning.md`, "Objectives prompt".
     Leave the Explicit request line as written; answer each item below it. -->
**Useful?** Yes: it costs a one-line change. The alternatives are a permanently red CI, or going back to a Go toolchain that Task 36 left for its security fixes.
- "the chore task for the CI linter version": as above; no cheaper way keeps the lint check in CI.
- "update those two as well": three more lines. GitHub already runs both actions on Node.js 24, which they were not released for, and warns about it on every run.
**Existing code touched:** both jobs in `.github/workflows/ci.yml`. No Go code is expected to change.

<!-- The goal is owner-owned. Do not unilaterally narrow or widen it. Surface any
     scope change (either direction) or goal/why tension to the owner as a decision. -->

## Success Criteria
<!-- Criteria must be outcome-shaped (observable results), never named after a
     not-yet-chosen mechanism. See `planning.md`, "Open-decisions gate & outcome-shaped
     criteria", for the definition and worked examples. -->
- [ ] The linter that CI uses loads this project's configuration on its Go 1.27.5 toolchain and reports no issues
- [ ] CI still lints the whole project with the project's own rules: nothing is switched off to get a pass
- [ ] After the merge and the owner's push, both CI jobs on `main` pass, with no Node.js deprecation warning

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: n/a · d Implementation plan: 0.1 h
- e Testing plan: 0.1 h · f Implementation: 0.1 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.7 h
**Complexity**: Low
**Dependencies**: a published golangci-lint release built with Go 1.27

## Major Milestones
1. **Version chosen**: a release binary is shown to accept the project
2. **CI changed**: the lint job uses it
3. **CI green**: seen on the first push after the merge

## Risk Assessment
### High Priority Risks
- **The release binary behaves differently from the linter installed here**: the local copy was built from source, so its pass proves nothing about the release CI downloads.
  - **Mitigation**: run the official release binary on this project before choosing it.

### Medium Priority Risks
- **A newer linter finds new issues**: CI would stay red for another reason.
  - **Mitigation**: the same run shows them before the change is made. Real issues are fixed, or put to the owner if that is more than a small change; no rule is switched off to get a pass.
- **The CI step that installs the linter cannot handle the new version**: it is older than the release.
  - **Mitigation**: check how it installs a version; the push proves it.

## Dependencies
- golangci-lint's published releases and the GitHub action that installs them
- The final proof needs the owner's push

## Constraints
- The version stays pinned, so that a new linter release cannot turn CI red by itself
- The Go toolchain stays at 1.27.5

## Open Decisions
List every surface/mechanism/constraint choice not yet made (transport, storage, layout,
licensing-class, …), each as a question to resolve in requirements/design. Naming ≠ choosing.
- Which linter version: the one installed here (v2.15.0), or the newest (v2.16.0)?
- Which versions of the lint action and `actions/setup-go`: the first that target Node.js 24, or the newest?

## Decomposition Check
No signal applies: it is one small change with one concern.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The linter loads the project's configuration on Go 1.27.5 and reports no issues, with every rule still on. Both actions moved to versions that target Node.js 24. The third criterion, a green CI, waits for the owner's push.

## Lessons Learned
The estimate held (0.6 of 0.7 h), although the scope grew from one line to four after the first plan review.
