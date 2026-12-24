# Remove JavaScript actions from CI - Plan
**Task**: 41 (chore)

## Task Reference
- **Tracker ID**: internal-41
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/41-remove-javascript-actions-from-ci
- **Baseline Commit**: a4c2afbaa2d8a82c6634ed07d005d651977b767f
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Remove JavaScript actions from CI

**Why (intent):** The owner does not want npm near any project they write. Every CI job runs three actions that are JavaScript programs with npm packages bundled in. They run inside the job, beside our code and its token, and we follow them by tags that can move.
**Explicit request:** "i really don't like having npm anywhere near any projects i write. does GH have any way to avoid npm in CI / actions?", then "yes, create the chore task with no saved cache". Agreed in the same discussion:
- all three actions go: `checkout`, `setup-go` and `golangci-lint-action`
- no saved cache between runs
- the linter's download is checked against a SHA-256 kept in the workflow
- `permissions: contents: read` on the job token. Offered as an addition; the owner saw it in the scope and went on

Added by the owner after the first plan review: "shouldn't we share our local pre-commit hooks with the GH CI/CD? i.e. run exactly the same tests?", then "re-run the b- through e- phases to roll in the "shared test / CI structure" then we can "toggle on/off" the right parts for the right use":
- the pre-commit hook and CI share one definition of each check
- each use turns on the checks that suit it

Agreed after the reviews of that revision: the hook loses its gopls step and its `--all` mode, any commit that touches a Go or module file runs the hook's whole list, and the hook no longer commits hunks that were left unstaged.

**Useful?** Yes: it removes third-party code from CI, for a few lines of shell. The alternative is to pin the actions to commits, which stops them from moving but keeps npm.
- "all three actions go": about ten lines of shell to maintain. As long as one stays, npm stays.
- "no saved cache": little. The last run (Task 40's push) found no cache in either job, so its times are what we will have: 45 s for lint, 4 min 17 s for test.
- "the linter's download is checked": a second line to change with each new linter version. Without it, we would run whatever the download returns.
- "`permissions: contents: read`": one line. The jobs only read.
- "share one definition of each check": the two lists differ today, and nobody chose the differences. CI has no race detector, so it could not have caught the unreliable tests that Task 37 fixed.
- "each use turns on the checks that suit it": a commit should not wait for CI's slow checks, and CI must not repair files.

**Existing code touched:** `.github/workflows/ci.yml`, `.githooks/pre-commit` and `Makefile`, a comment in `.golangci.yml`, and what `CLAUDE.md` says about the hook. No Go code is expected to change.

## Success Criteria
- [x] No step in CI runs JavaScript that this project chose: no action, and no npm package
- [x] CI checks at least what it checks today: the pushed commit, on the Go version that `go.mod` names, with the same tests, linter version and rules, benchmark and vulnerability scan
- [x] A changed or damaged linter download stops the job before it runs
- [x] A check that the hook and CI both run is the same check, with the same options, and is written once
- [x] Turning a check on or off for the hook or for CI changes one list, and not the check
- [ ] After the merge and the owner's push, both jobs pass, `test` takes no more than a minute longer than the last run and the other job no longer than `test`, and no false error annotation shows

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: n/a · d Implementation plan: 0.2 h
- e Testing plan: 0.1 h · f Implementation: 0.1 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.8 h
- The shared checks, added later: about 0.6 h more, over b to g
**Complexity**: Low
**Dependencies**: git, curl and a recent Go on GitHub's Ubuntu runner

## Major Milestones
1. **Replacements proved here**: each new step's commands run on this machine from an empty directory
2. **CI changed**: the workflow has no `uses:` line
3. **Checks shared**: the hook and CI call the same definitions
4. **CI green**: seen on the first push after the merge

## Risk Assessment
### High Priority Risks
- **The runner is not this machine**: a command that works here can fail there, and only the owner's push shows it.
  - **Mitigation**: read the runner image's published list of software. Run the steps here in a bare environment, as the runner would. Going back is one `git revert`.

### Medium Priority Risks
- **A check that silently does less**: for example, the wrong commit is fetched, or another Go version builds it.
  - **Mitigation**: the steps stop on an error, and the log shows the commit and the Go version.
- **Pull requests**: they run on a merge commit that no branch holds, which a plain clone does not fetch.
  - **Mitigation**: fetch by the commit's id, and test that with a commit that is on no branch.

- **The hook guards every commit**: a mistake in it blocks commits, or lets bad ones through.
  - **Mitigation**: try it in a scratch clone, with a planted fault for each check, before it is committed here.

## Dependencies
- GitHub's runner image, and golangci-lint's published releases
- The final proof needs the owner's push

## Constraints
- No JavaScript action, and no container or self-hosted runner in its place
- The versions of Go and of the linter do not change
- GitHub's own runner still contains Node.js. That is outside our reach

## Open Decisions
- How does the job get the Go version that `go.mod` names: from the Go on the runner, or from a download of our own?
- How is the linter installed: from the release archive, or built from source?
- Where do the shared steps live: twice in the workflow, or once in a script?
- Where are the shared checks defined, and how does each use name the ones it wants?

## Decomposition Check
No signal applies: there are two concerns, in one small change. They touch the same lines of the workflow, and the owner asked for them together.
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
Five of the six criteria are met. The last needs GitHub's runner, so it waits for the owner's push.

## Lessons Learned
The shared checks came up only after the first plan review. Asking at the start where else the same checks run would have saved planning b-, d- and e- twice.
