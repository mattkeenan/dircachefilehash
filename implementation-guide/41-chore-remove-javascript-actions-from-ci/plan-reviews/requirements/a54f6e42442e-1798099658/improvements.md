<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 41
     Window start: a54f6e42442e3c53b5e7c10128256b09c044b8bf   Run key: a54f6e42442e-1798099658
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: declined — important; go run of a fixed version looks the module up in Go's checksum records on each run. Tried here, it failed where those records cannot be written, so it would refuse commits for a reason that has nothing to do with the code. The installed scanner stays, and the reason is now in the constraints (Useful)
- improvements-2: applied — minor; with misalignment-1 (Correct)
- step-back: no — the findings settle details of one list per use and do not change its shape; reversal: none

## What I read

- **In full:**
  - `b-requirements-plan.md` (the subject) and `a-task-plan.md`
  - my lens's previous report; its marker names improvements
  - the changeset file, `.github/workflows/ci.yml`, `.githooks/pre-commit` and `Makefile`
- **In part:** searches of `.golangci.yml`, `BACKLOG.md`, `go.mod`, `CLAUDE.md` and Task 37's plans, and the start of the `phases.md` history (one CwF update commit, nothing that bears on this plan).
- **Inputs not given:** `prior_lens_review` is absent, as the caller says.
- **Not run:** no check, hook or workflow step was run or timed.

## Previous round

improvements-1 is applied. AC7 now says "within the times of NFR1", so it can no longer be read as the job cut-off.

## Assessment

The task should be done, and sharing the checks is the owner's own request. I weighed the new text:

- **FR7 and FR8, one definition and two lists:** this needs no new mechanism. The `Makefile` already has a `lint` target, so each check can be a target and each list a line of target names.
- **FR11, any Go or module change runs the whole list:** simpler than today's three-way choice in the hook.
- **FR12, refuse a partly staged file:** simpler than the alternative, which is to stash or check out the index and restore it afterwards. The backlog entry proposes the same fix.
- **FR13, no gopls and no `--all`:** a sound removal. It also settles the `--all` entry without code.
- **The `go fix` check, on in CI only:** right. In the hook it would run just after the repair and could never fail.
- **The race tests beside `make test` in CI:** not redundant. The race run is `-short`, and `make test` runs all tests.

Two findings remain.

## Findings

1. **The scanner needs no install, no second version and no "missing" case**

   Where: the first accepted difference under Constraints, NFR3 ("the vulnerability scanner that CI installs"), FR10, and AC10 ("missing linter or scanner").
   - The plan has the hook use whatever `govulncheck` is on the machine, while CI installs its own version. That needs a new CI install step, allows the two versions to differ, and adds a missing-tool case to test.
   - **The alternative already exists:** `ci.yml:42` runs `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...`, and the hook's own warning prints the same command. As the shared definition, it states the version once for both uses and needs no install step. Go's checksum database verifies the download.
   - **The reason against it is weak here.** The plan says "a commit does not download tools". This would download once per scanner version, then use Go's module cache. The scan also normally fetches its vulnerability data over the network. The reason still holds for the linter, which is a large build and has the agreed checksum.
   - **Trade-offs:**
     - It reverses Task 37's choice that the hook uses the installed scanner. The plan already reverses the other half of that choice, "missing gives a warning".
     - `go run` prints the tool's exit status but itself exits with 1. The hook could no longer tell "found" from "could not finish" by exit code. FR10 already accepts the tool's own messages for that.
     - The first commit after a version change is slower. I did not measure the normal cost, so check it against NFR1's 10 s. If it does not fit, keep the installed scanner and give that as the reason.
   - **Fix:** require the shared scan to be the pinned `go run` command. Limit the accepted difference to the linter, change NFR3 to "the scanner's version is stated once", and drop the missing-scanner case from AC10.

   Grade: Simple, important

2. **Moving the scan can lose "it runs even when an earlier step failed"**

   Where: FR4, AC4 and the Baseline.
   - Today the scan has `if: ${{ !cancelled() }}` (`ci.yml:41`). Task 37 added it on purpose, so that a failed step does not hide a vulnerability. The Baseline does not record this, and AC4 describes the change only as a move.
   - In a shared list that stops at the first failure, a lint issue would hide the scan and the race tests. The owner would then need one push for each fault.
   - **Fix:** add to FR8 that CI's list runs every check and fails at the end if any failed, and that the hook may stop at the first. Add a case with two faults to AC10. If the checks are make targets, `make -k` does this with one flag, and no step per check is needed.
   - **Trade-off:** a failing CI run takes a little longer. A passing run costs nothing extra.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: the vulnerability scanner gets a CI install step, a separate hook version and a missing-tool case, though the pinned go run command CI already uses could serve both; moving the scan into a shared list can also stop it running after an earlier check fails
```