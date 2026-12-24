# Remove JavaScript actions from CI - Testing Plan
**Task**: 41 (chore)

## Task Reference
- **Tracker ID**: internal-41
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/41-remove-javascript-actions-from-ci
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Remove JavaScript actions from CI.

## Test Strategy
### Test Levels
- **Static checks** of the workflow file: TC-1, TC-2, TC-8
- **Each job run here**, step by step, as GitHub's runner would do it: TC-3 to TC-7
- **The hook and the shared checks, in a scratch clone**, with planted faults: TC-10 to TC-13. Each fault gets a new clone, so that nothing has to be reset
- **On GitHub**, after the merge and the owner's push: TC-9

No Go code changes, so there are no new Go tests. CI itself runs the existing ones, and so does TC-3.

### Test Coverage Targets
- Every acceptance criterion in b- has a test case, named in brackets below
- Every new command that can fail is made to fail once

## Test Cases
### Functional Test Cases
- **TC-1 (AC1)**: what the workflow must not hold, and must hold once
  - **Given**: the committed `ci.yml`, and the scripts it calls (`Makefile`, `run_benchmarks.sh`)
  - **When**: they are searched, and the workflow is read as data
  - **Then**: no `uses:`, npm or Node.js; no `${{ }}` in a command; no token or secret; no Go setting but `GOTOOLCHAIN`; `contents: read` and no other permission; a cut-off of at most 15 minutes on both jobs; the Go version nowhere; the linter's version and checksum once each, with the comment, and the checksum equal to the published one and to that of a separate download

- **TC-2 (AC4)**: nothing else changed in the workflow
  - **Given**: `ci.yml` on `main` and on the task branch
  - **When**: the comparing script reads both
  - **Then**: every step that used no action is there, unchanged and in order, except the vulnerability scan, which left `test`; the only new ones are checkout, Go, the two installs and the list of checks. The scanner's version is the same

- **TC-3 (AC2, AC3, AC4)**: both jobs pass
  - **Given**: an empty directory, a bare environment without a login, Go 1.26.12 as the runner's Go, and the head of the task branch, fetched from this repository, as the commit. The checkout step alone also runs against github.com, for the head of `main`
  - **When**: all steps of `test` and `checks` run in order with `bash -e`
  - **Then**: all pass; the log shows the commit's id and Go 1.27.5; `go env GOVERSION` run after the Go step says go1.27.5 in both jobs, and the vulnerability scan finishes

- **TC-4 (AC2)**: a commit that no branch or tag holds
  - **Given**: the merge commit that GitHub made for an open pull request of a public project
  - **When**: the checkout step runs with that repository and commit
  - **Then**: it gets and prints that commit

- **TC-5 (AC3)**: the runner has a newer Go
  - **Given**: a Go newer than the `toolchain` line as the runner's Go (go1.28rc1 today)
  - **When**: `checks` runs in full, and in `test` the Go step and the build
  - **Then**: Go 1.27.5 is used throughout, and all pass

- **TC-6 (AC3, AC6)**: no `toolchain` line
  - **Given**: a pattern in the Go step that matches no line, which is what the step sees when the line is missing
  - **When**: the step runs
  - **Then**: it fails, and nothing is written to `GITHUB_ENV`

- **TC-7 (AC5, AC6)**: a bad download of the linter
  - **Given**: a `curl` placed first on the `PATH`: once it changes one byte of the archive it fetched, once it asks for a file that does not exist
  - **When**: `checks` runs
  - **Then**: the install step fails, no `golangci-lint` was unpacked, and the checks still run: `lint` and `lint-config` fail for the missing linter, and the vulnerability scan reports its result. The job fails

- **TC-8 (AC8)**: the backlog
  - **Given**: the two reworded entries, `CLAUDE.md`, and the comments in the hook, `Makefile` and `.golangci.yml`
  - **When**: they are read, and `backlog-manager validate` runs
  - **Then**: coverage and actionlint are there, nothing names a removed action, `go-version-file`, `--new`, `--all` or gopls, and the file is valid

- **TC-10 (AC9)**: one definition, and one list for each use
  - **Given**: the committed `Makefile`, hook, workflow and the scripts they call
  - **When**: they are searched for the linter, scanner, race test and `go fix -diff` commands, for gopls and `--all`, and for the `make` lines
  - **Then**: each command is there once, in the `Makefile`; gopls and `--all` nowhere; the hook and the workflow have one list each. With a file named after each target in the root of a scratch clone, `make -n` still prints every command

- **TC-11 (AC10)**: planted faults are caught by the hook and by CI's list
  - **Given**: a scratch clone with the committed hook on, and one fault: a lint issue in a staged file while another tracked file has changes; a test with a data race; a scanner that reports a vulnerability (exit 3); a scan that cannot reach its database; no linter on the `PATH`; no scanner on the `PATH`
  - **When**: a commit is tried, and CI's list is run on the same files
  - **Then**: both fail, and the output names the fault, the missing tool or the unfinished scan. With the old hook, the first fault is committed: this proves that the plant is right

- **TC-12 (AC10)**: repairs, configuration, and two faults at once
  - **Given**: a scratch clone in which a badly formatted file, a loop that `go fix` would rewrite and an unknown key in `.golangci.yml` are committed. The clone's hook is not switched on
  - **When**: CI's list runs
  - **Then**: it fails and names all three, and `git diff --exit-code` finds no changed file, also after the checks that pass
  - In another clone with a lint issue and a scanner that reports a vulnerability, one run of CI's list names both

- **TC-13 (AC11)**: the rest of the hook
  - **Given**: scratch clones with the committed hook on
  - **When**: one of these is committed in each: (a) a badly formatted Go file, with a line that only `gofmt -s` changes; (b) a text file; (c) a change to `go.mod`; (d) a pure rename of a Go file; (e) the deletion of a Go file that others need; (f) a Go file with one hunk staged and one not; (g) a Go file while another, committed one has a `go fix` repair waiting; (h) a change to `go.mod` with the same repair waiting; (i) a badly formatted Go file with a space and a non-ASCII letter in its name; (j) a badly formatted Go file together with one that does not compile, then the same with the second one mended
  - **Then**: (a) and (i) are committed as repaired; (b) runs no check; (c) and (d) run the whole list and pass; (e) is refused; (f) is refused, names the file, and leaves both hunks as they were; (g) passes, shows the repair with its file, and leaves it unstaged; (h) is refused and names the file; (j) is refused with no unstaged change left, and passes after the mend
  - A one-line change to a Go file is committed three times each with the old and the new hook, with warm caches; the new one takes at most 10 s longer

- **TC-14 (AC12)**: retired entries. Checked in j-, where they are retired: all four are in the changelog under Task 41 and no longer in the backlog

- **TC-9 (AC7)**: the first push
  - **Given**: the merge to `main`, pushed by the owner
  - **When**: the agent reads the run on GitHub, after the owner says that the push is done
  - **Then**: both jobs pass without an error annotation; `test` takes at most one minute longer than in the baseline run (4 min 17 s), and `checks` no longer than `test`; the log shows the pushed commit, Go 1.27.5 and a token with `contents: read`. PENDING until then

### Non-Functional Test Cases
- **Performance**: TC-9 for CI, TC-13 for the hook. Other times here only show that no step is unexpectedly slow
- **Security**: TC-1, TC-7 and TC-11
- **Reliability**: TC-5 to TC-7

## Test Environment
### Setup Requirements
- Network access to GitHub, Go's module proxy and checksum database, and the vulnerability database
- Go 1.26.12 and go1.28rc1, downloaded by Go itself
- The scratch scripts that run a job, compare the steps and plant the faults. They are not committed
- Independent parts run at the same time: the two jobs of TC-3, the static checks, and clones in twos or threes

### Limits
- The runs here use the scratch script, not GitHub's runner. How GitHub reads the YAML anchors and carries `GITHUB_ENV` over is shown only by TC-9
- The pull-request path is tested up to the checkout (TC-4). On GitHub it stays unproved until someone opens a pull request

### Automation
- None is added. The workflow is its own test on each push

## Validation Criteria
- [ ] TC-1 to TC-8 and TC-10 to TC-13 pass on the committed files; TC-14 passes in j-
- [ ] TC-9 is recorded as pending, with the owner's push as what it waits for

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
13 of the 14 test cases pass. TC-9 waits for the first push.

## Lessons Learned
Planting one fault for each check tests the list and the check together, and showed that the old hook let a lint issue through.
