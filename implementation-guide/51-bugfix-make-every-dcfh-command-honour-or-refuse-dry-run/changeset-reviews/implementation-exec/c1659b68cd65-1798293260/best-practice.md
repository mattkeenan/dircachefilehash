<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 51
     Window start: c1659b68cd6581aa4daeb126d73a3bb6d1089786   Run key: c1659b68cd65-1798293260
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; the test goes through dryRunCommands and fails for a name without a case (Correct)
- best-practice-2: applied — minor; the test looks for the spelt-out names in the output of dcfh --help (Correct)
- best-practice-3: applied — minor; failures name the command and the paths, and the refusal test compares after each command (Simple)

# Best-practice review: task 51, implementation-exec

**Coverage.** I read the changeset, `cmd/dcfh/root.go`, the test helpers it uses, and `f-implementation-exec.md`. First round, so there was no prior report.

Sources read in full, under `~/analysis/`:
- `golang-best-practice/best-practice-analysis/`: testing and error-handling (requirements, design, implementation), `coding-best-practices.md`, and the abstraction, api-design and security requirements
- `agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/`: `testing-conventions.md`, `go-conventions.md`, `pitfalls.md`, `documentation-conventions.md`, `process-conventions.md`, `abstractions.md`
- `software-design-best-practice/best-practice-analysis/`: `simplicity.md`, `interfaces.md`, `design-for-change.md`, `existing-systems.md`, `validation.md`, `abstraction.md`, `decisions.md`
- `requirements-best-practice/best-practice-analysis/`: `quality-criteria.md`, `precision.md`, `requirements-versus-design.md`, `software.md`
- `product-development-best-practice/best-practice-analysis/ai-assisted-development.md`

All nine source directories could be listed. I did not open the perl, postgres and claude-code files, because the changeset has no Perl, SQL or agent configuration. I also did not open the remaining Go, design, requirements and product files (concurrency, performance, hexagonal architecture, estimation and similar), judging by title that they do not bear on this change.

**What is consistent**
- **Allow list:** refusing by default matches `abstractions.md` § "Fail Closed by the Absence of an Opt-In Marker". A new command is safe without any action.
- **Placement:** the check runs before `--meta-dir` is resolved. That matches `interfaces.md` § "Be Strict at an Interface" (check the whole input before acting).
- **Plain `fmt.Errorf`, no sentinel:** `go-conventions.md` prefers a sentinel per refusal. `error-handling-requirements.md` calls inspection overkill where an error is only displayed, which is the case here, and the neighbouring errors in the function are plain too. Not a finding.
- **Tests:** the refusal test finds commands from the cobra tree. `f-` records five deliberately broken versions that each failed the tests, as `testing-conventions.md` § "Watch Every New Guard Fail" asks. Helpers use `t.Helper()`, and `slices`, `maps` and `strings` are used instead of hand-written loops.
- **Requirements:** they state observable behaviour and record a baseline.

**Not measured.** `TestDryRunRefused` starts 114 processes (19 argument sets, 2 positions, 3 places), and the file builds the binary 7 times. `testing-requirements.md` suggests putting slow integration tests behind `-short`. I could not run the tests, so I have no time for them and raise no finding. Several existing CLI tests that use `newCLIRepo` do not skip either.

## Findings

1. **Nothing requires a test that a command on the allow list really honours the option**

   Location: `cmd/dcfh/dry_run_cli_test.go`, `TestDryRunHonoured` and the walk in `TestDryRunRefused`.

   The refusal side is exhaustive. The honouring side is a hand-kept list of three names, plus `dupes` in `TestDryRunReachesDedupe`. The walk skips any command in `dryRunCommands`. The literal text in `refusal()` does fail when the list changes, so an addition is not silent. But the obvious repair is to edit that string, and no failure asks for a no-write test. A command could be put on the list while it still writes, which is the defect this task fixes.

   Suggested fix: range over `dryRunCommands` in `TestDryRunHonoured`, send `dupes` to its own test, and fail with "no case" for any other unknown name.

   Source: `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/testing-conventions.md` § "Replace Hand-Kept Lists and Hard-Coded Counts With Exhaustive Invariants".

   Grade: Correct, minor

2. **The help test takes its expected names from the list that builds the help text**

   Location: `cmd/dcfh/dry_run_cli_test.go`, `TestDryRunHelpNamesCommands`.

   The usage string is made with `strings.Join(dryRunCommands, ", ")`, and the test checks that it contains each member of `dryRunCommands`. It can fail only if the join is removed. With an empty list it passes. It also reads the flag's `Usage` field, while TC-7 in `e-testing-plan.md` and AC5 speak of the output of `dcfh --help`.

   Suggested fix: run `dcfh --help` and look for the four names spelled out, as `refusal()` already does. Sharing one literal between the two keeps it short.

   Sources: the same `testing-conventions.md` § "Watch Every New Guard Fail Against Broken Code Before Trusting It" (tests that recompute their expected value), and `~/analysis/requirements-best-practice/best-practice-analysis/software.md` § "Derive Tests From the Requirement, Not From the Code".

   Grade: Correct, minor

3. **The "changed a file" failures do not say which file, or in the refusal test which command**

   Location: `cmd/dcfh/dry_run_cli_test.go`, the end of `TestDryRunRefused`, and the `t.Fatalf("%v changed a file", argv)` in `TestDryRunHonoured`.

   `TestDryRunRefused` compares the files once, after all 114 runs, and reports only "a refused command changed a file". This is the test's main safety assertion, and a failure would leave the reader to bisect the table by hand. `TestDryRunHonoured` names the command but not the path. `fileState` is keyed by path, so the information is already there.

   Suggested fix: a small helper that returns the paths that differ, printed in both messages. Comparing once per command name in the refusal test would also identify the command.

   Source: `~/analysis/golang-best-practice/best-practice-analysis/testing-implementation.md` § "Informative Error Messages".

   Grade: Simple, minor

**Observation, not counted.** `./CLAUDE.md` still lists `--dry-run` among the global options without a limit, while `README.md` was corrected. The line is not false, and the error text explains itself. `documentation-conventions.md` does stress that agents act on such files, so a few words there could save a failed call.

```cwf-review
state: findings
findings: 3
summary: the dry-run refusal code follows the cited practices; its tests do not require a no-write check for commands on the allow list, derive the expected help names from the list under test, and do not name the changed file on failure
```