<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 36
     Window start: 34c59d4f35892ccb96971ebb1573444657c190c4   Run key: 1a3beb4f2eaf-1797768713
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; AC5 now uses the hook's all-files mode (improvements-1), which runs every step without a stray Go change, and requires its output to show the scan ran (Correct)
- robustness-2: applied — important; AC7 allows at most 15 failures in 200 runs, all with the known error; the run takes under a second (Correct)
- robustness-3: applied — minor; same change as security-1 (Correct)
- robustness-4: applied — minor; AC1 also requires both CI jobs to take their version from `go.mod` (Correct)
- robustness-5: applied — minor; a constraint states that a newly published vulnerability goes to the owner and AC5 stays open (Correct)

I reviewed the requirements plan for robustness. I checked it against `go.mod`, `.githooks/pre-commit`, `.github/workflows/ci.yml`, the BACKLOG entry for the flaky test, the local Go environment, and the task plan as it appears in the changeset.

FR2, FR3 and FR4 have testable criteria. AC1 works on this host: the Go environment is in auto-switch mode, so `go.mod`'s toolchain line decides the version. The gaps are in how AC5, AC6 and AC7 would be judged, and in FR1's CI half.

I did not read the plan-source history of `phases.md`, because no finding depends on it. I ran no builds, scans or tests.

## Findings

1. **AC5's hook half has no natural trigger in this task, so it can pass without testing anything**
   - Where: AC5, and the user story.
   - Problem: the task changes `go.mod`, `go.sum` and `CLAUDE.md`, and no Go source. `.githooks/pre-commit` (lines 31-35) exits early with "No staged Go files, skipping checks" unless a `*.go` file is staged. The task's own commits will therefore be accepted whether or not the problem is fixed. The plan does not say where the staged Go file comes from.
   - Fix: say how the check is made without leaving a stray Go change. One way is to run the hook with a harmless Go edit staged, then unstage and revert it. Also require that the output shows the govulncheck step ran, because the hook skips that step silently when the tool is not installed (line 98). `--all` is not an exact substitute: it lints the whole repository, not just new issues.

   Grade: Correct, important

2. **The flaky-test limit cannot be tested, and AC7 drops it**
   - Where: NFR5 and AC7.
   - Problem: "must not fail more often than that by a clear margin" gives no run count or threshold. AC7 then exempts the test altogether. A regression that made it fail 30 % of the time would pass AC7. The test covers the wire path, which the task plan names as the area at risk from `encoding/json` and `net/http` changes.
   - Fix: put a number in AC7. The BACKLOG entry already has a reproduction command and a baseline of 7 failures in 200 runs, measured twice. For example: at most 15 failures in 200 runs, all with the known error ("wire client closed"). Any other failure message counts as a regression.

   Grade: Correct, important

3. **AC6 does not verify what NFR4 requires**
   - Where: NFR4 second bullet, and AC6.
   - Problem: NFR4 requires module and toolchain downloads to be checked against the public checksum database. `go mod verify` only compares the local module cache with its recorded hashes. It does not consult the database, and it does not cover the toolchain selected by `go.mod`. AC6 could pass with the database turned off.
   - Fix: add to AC6 that the checksum database is enabled, with no exemptions, when the new versions are fetched. This host already meets that: `GOSUMDB` is `sum.golang.org`, and `GONOSUMDB` and `GOPRIVATE` are empty. The added check is one `go env` call.

   Grade: Correct, minor

4. **FR1's CI half has no acceptance criterion**
   - Where: FR1 ("locally and in CI") and AC1.
   - Problem: AC1 covers only "a build in the repository". CI runs only on a push or pull request to `main`, so it may not run before the task closes. As written, FR1 could be marked met with its CI half unchecked.
   - Fix: add a criterion that can be checked within the task: both CI jobs still take their Go version from `go.mod` (`ci.yml` lines 19 and 49) and nothing in the workflow overrides it. Then say that the first CI run after landing confirms the version used.

   Grade: Correct, minor

5. **There is no defined outcome if a new vulnerability is published mid-task**
   - Where: NFR4 first bullet, AC5 and Constraints.
   - Problem: "0 vulnerabilities reached" depends on a live database. A new entry would make AC5 impossible to meet, because the versions are fixed and suppression is forbidden. The task plan covers this (report to the owner, do not widen the task), but the requirements do not, so AC5 and that mitigation conflict.
   - Fix: add one line to AC5 or Constraints. The four baseline vulnerabilities must be gone. Any newly published one that dcfh reaches is reported to the owner, who decides, and AC5 stays open until then.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 5
summary: the commit-hook check can pass without running because the task stages no Go file, and the known flaky wire test has no numeric failure limit, so a regression there would go unnoticed
```