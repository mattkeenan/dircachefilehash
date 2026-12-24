# Remove JavaScript actions from CI - Requirements
**Task**: 41 (chore)

## Task Reference
- **Tracker ID**: internal-41
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/41-remove-javascript-actions-from-ci
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Remove JavaScript actions from CI.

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
`Useful` leads: the owner does not want npm near the project. It costs some `Simple` (shell lines in place of three names) and some `Efficient` (a checksum to change with each linter version). `Correct` gives up nothing: CI must check all that it checks today, and it gains a check of what it downloads.

Sharing the checks buys `Correct` (a fault that a shared check can see is found before the push, and CI gains the race detector) and `Simple` (one definition in place of two, and a shorter hook). It costs up to 10 s per commit, and a longer lint job. Passing the hook does not promise that CI passes: the limits are under Constraints.

## Baseline
CI run of 2026-12-23 on `a4c2afba`, both jobs green, on GitHub's Ubuntu 26.04 image:
- lint took 45 s and test 4 min 17 s. Neither job found a saved cache
- the vulnerability scan ran even when an earlier step had failed, by a condition that Task 37 added on purpose
- the lint action downloaded the release archive of golangci-lint v2.15.0 without a checksum of ours, then ran `config verify` and `run --timeout=5m`
- `setup-go` chose Go 1.27.5 from the `toolchain` line in `go.mod`, and switched off Go's own choice of toolchain
- nine lines of the version generator's normal output were marked as errors, three in lint and six in test
- the checkout holds one commit and no tags, so the version reads `v0.0.0-<commit>`

The pre-commit hook, at the same commit:
- it repairs formatting and applies `go fix`, then runs gopls, the linter, the vulnerability scan and the short tests under the race detector. CI has no race detector and no `go fix` check
- it lints only new issues, and misses them when the tree has other changes (`8FPC32hCuYTeRJeZD9NG5Q`)
- it runs nothing for a commit that only deletes or renames Go files, and only the vulnerability scan for one that changes only `go.mod` or `go.sum`
- it commits hunks that were left out with `git add -p` (`ge64QpiJf10o4xEYFFQsZg`), and its `--all` mode stops at gopls (`8fbBzcbkgQjJGL3L-vCdZg`)
- it leaves out the linter and gopls without a word when they are not installed, and the vulnerability scan with a warning
- the whole project has no lint issue and no `go fix` repair waiting. In a scratch copy on the owner's machine, the linter took 3 s and the race tests 14 s, nothing cached

## Functional Requirements
### Core Features
- **FR1**: The workflow runs no action at all: none written in JavaScript, in a container or as a list of steps. It installs no npm package.
- **FR2**: Every job works on exactly the commit that started the run: the pushed commit, or a pull request's merge commit.
- **FR3**: Everything that runs Go in any job uses exactly the version on the `toolchain` line of `go.mod`, the vulnerability scan included, whether the runner's own Go is older or newer. Without that line the job fails. The line stays the one place that states the version.
- **FR4**: The jobs check what they check today, and what FR8 adds: module verification, build, tests, the CLI check, the small benchmark, the vulnerability scan, and the linter's two commands on the whole project.
- **FR5**: No failure is hidden: a command that fails inside a pipe or a substitution fails its step too.
- **FR6**: The backlog entry on CI enhancements (`FiNAuoQYCjQeG_dbAe_rSQ`) no longer proposes to tune the cache of `setup-go`, or takes the lint action as its example.
- **FR7**: A check that both the hook and CI run is defined once, with its options. Both call that definition.
- **FR8**: The hook and CI each have one list of the shared checks. Turning a check on or off for one of them changes its list, and nothing else. In CI every check on the list runs and reports, also after one has failed, and the job fails if any did. The hook may stop at the first failure. The lists to start with:

| Check | Commit that touches a Go file, `go.mod` or `go.sum` | CI |
|---|---|---|
| Linter on the whole project, formatting included | on | on |
| Vulnerability scan | on | on |
| Short tests under the race detector | on | on |
| No `go fix` repair waiting | on: after the hook's own repairs, so it can fail only when no Go file was staged | on |
| The linter's configuration is valid | off | on |

  Module verification, the build, all tests, the CLI check and the benchmark stay steps of CI alone: they are slow, or for releases.
- **FR9**: A check changes no tracked file. Repairs (formatting, `go fix`) are made only by the hook, before its checks, and only when a Go file is staged. The hook shows each repair with its file, also in a file that is not part of the commit. What it has formatted passes the linter's formatting check, which simplifies code as `gofmt -s` does. CI fails on code that the hook would have repaired.
- **FR10**: A check that is on, but whose tool is missing or cannot finish, fails. The output tells a missing tool, an unfinished check and a finding apart; the tools' own messages are enough.
- **FR11**: In the hook, CwF's parts still run first, and again after repairs. A commit that touches no Go or module file runs no check. Deleting or renaming such a file counts as touching it.
- **FR12**: The hook refuses a commit in which a staged Go file also has unstaged changes, before it repairs anything, and names the file.
- **FR13**: The hook has no gopls step and no `--all` mode. gopls reports compile errors, which the linter and the tests report too. The shared checks cover the whole project already.
- **FR14**: What this makes untrue is corrected: the backlog no longer lists what is settled (`cqKPtmBLsj8KCn2Kq-1DhQ`, `8FPC32hCuYTeRJeZD9NG5Q`, `ge64QpiJf10o4xEYFFQsZg`, `8fbBzcbkgQjJGL3L-vCdZg`), and neither it nor `CLAUDE.md` or a comment describes the old hook or `setup-go`.

### User Stories
- **As the** maintainer **I want** CI to run only GitHub's machine, Go, the linter and my own commands **so that** no npm package can touch my project.
- **As the** maintainer **I want** my commits and CI to run the same checks, each with the ones that suit it, **so that** CI seldom surprises me after a push.

## Non-Functional Requirements
### Performance (NFR1)
- `test` takes at most one minute longer than in the baseline run. The job with the shared checks takes no longer than `test`, so CI as a whole does not wait for it. Nothing is saved between runs.
- A commit of a one-line change to a Go file takes at most 10 s longer than with the old hook, on the same machine with warm caches.

### Usability (NFR2)
- The run shows no error annotation unless something is wrong. The log names the commit and the Go version in use.

### Maintainability (NFR3)
- The linter's version and checksum stand next to each other, each stated once. So does the version of the vulnerability scanner that CI installs.

### Security (NFR4)
- The linter's archive is compared with a SHA-256 kept in the workflow before anything in it is unpacked or run. A mismatch fails the job.
- That SHA-256 comes from the release's published checksum file, and is confirmed on a separate download. A comment beside it says so, for the next change of version.
- No command in the workflow contains a `${{ }}` expression, because GitHub pastes its value into the script, and a pull request's author chooses some of them.
- The job token can read the repository's contents and nothing else, and no step uses it.
- Go's own checks of downloaded toolchains and modules stay on.

### Reliability (NFR5)
- When the archive cannot be downloaded, the job fails with a message. A fault in the network is not retried by the workflow; the owner runs the job again.
- Each job is stopped after at most 15 minutes, so that a stalled download does not hold it for GitHub's six hours.

## Constraints
- The versions of Go (1.27.5) and golangci-lint (v2.15.0), and the lint rules, do not change.
- The linter comes from the release archive, as now. `go run` would be simpler to write, but it builds the linter on every run and drops the checksum that was agreed with the owner.
- The repository is public, so its commits can be fetched without a login.
- GitHub's runner and image are given. They contain Node.js, which nothing of ours starts.
- Accepted differences between the hook and CI:
  - the hook uses the linter and scanner that are installed on the machine, and their versions can differ from CI's; a commit does not download tools. Running the scanner from its source at a fixed version would remove the difference for it, but Go then needs the network and its checksum records on every commit
  - the hook checks the working tree, CI the commit. So an unfinished file that is not staged can refuse a commit for a lint issue, as it already can for a failing test, and a file that was forgotten can hide a fault
  - the hook applies `go fix` to the whole project, but stages only the files of the commit. A repair elsewhere is shown, stays in the working tree, and makes CI's check fail until it is committed
  - a commit of only the `Makefile` or `.golangci.yml` runs no check in the hook
- What CI itself does can be proved only by a push, which is the owner's.

## Decomposition Check
No signal applies (see a-). Two concerns, in one small change.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1, NFR3, NFR4): a check of the workflow file, and of any script it calls, finds:
  - no `uses:`, and no `npm`, `npx` or `node` command
  - no `${{ }}` in a command, and no mention of the token or of a secret
  - no Go setting except the choice of toolchain, so Go's checks keep their defaults
  - the permission `contents: read` and no other, and a cut-off of at most 15 minutes on every job
  - the Go version nowhere, and the linter's version and checksum once each, with the comment. The checksum equals the published one and that of a separate download
- [ ] AC2 (FR2, NFR2): run here in an empty directory, without a login, the checkout step gets from github.com exactly the commit asked for, and prints it: once for the head of `main`, once for a commit that no branch or tag holds
- [ ] AC3 (FR3, NFR2): started from an older Go (1.26, the runner's default) and from one newer than the `toolchain` line, every Go command in every job uses the version on that line, the log shows it, and the vulnerability scan finishes. Without the line, the step fails
- [ ] AC4 (FR4): the steps of every job, run here in order from an empty directory with the shell command that GitHub uses, all pass. Compared with the old workflow, only these differ: the steps that replace the three actions, and the vulnerability scan, which moves to the job with the other shared checks. `lint` is renamed to `checks`
- [ ] AC5 (NFR4, NFR5): with one byte of the archive changed, and with a download that fails, the install step fails, and no linter is there to run
- [ ] AC6 (FR5): a failure inside each pipe or substitution that the workflow contains fails its step
- [ ] AC8 (FR6, FR14): the backlog entry keeps coverage and actionlint. No entry, comment or sentence of `CLAUDE.md` describes a removed action, `go-version-file` or the old hook
- [ ] AC9 (FR7, FR8, FR13): a search of the files that run checks (`Makefile`, hook, workflow and the scripts they call) finds the command of each shared check once, one list in the hook and one in the workflow, and no gopls or `--all`
- [ ] AC10 (FR8, FR9, FR10): in a scratch clone, each of these makes the hook refuse the commit: a lint issue in a staged file while another file has changes, a data race that a test reaches, a vulnerability reported by the scanner, a scan that cannot finish, and a missing linter or scanner. The same faults, and also bad formatting, a waiting `go fix` repair and an invalid linter configuration, each make CI's list fail. The output names the fault. With a lint issue and a reported vulnerability at once, one run of CI's list names both. No check changes a tracked file
- [ ] AC11 (FR9, FR11, FR12, NFR1): in a scratch clone, the hook repairs and re-stages a badly formatted file, one that only `gofmt -s` would change included; shows a `go fix` repair in a file outside the commit, and refuses a commit of `go.mod` while one is waiting; runs no check for a commit of a text file; runs its whole list for a commit of `go.mod`, of a deletion and of a pure rename, and refuses a deletion that breaks the build; and refuses a partly staged Go file, whose unstaged part is untouched. A commit of a Go file is timed with the old and the new hook
- [ ] AC12 (FR14): the four entries are retired in the changelog under this task
- [ ] AC7 (FR1, FR2, FR3, NFR1, NFR2, NFR4): on the first push after the merge, both jobs pass within the times of NFR1 and without an error annotation, and the log shows the pushed commit, Go 1.27.5 and a token with contents: read. The agent checks this when the owner says the push is done; until then it is recorded as pending, and does not hold the task open. A network fault or a slow job is first run again. If a failure repeats, the way back is to revert the commit, then a new task. The pull-request path stays unproved on GitHub until someone opens one

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Every requirement is implemented. AC1 to AC6 and AC8 to AC12 are proved; AC7 waits for the first push.

## Lessons Learned
The old hook's behaviour had to be listed before it could be replaced. That list showed what nobody had chosen, such as gopls and `--all`, and the owner removed both.
