<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 52
     Window start: 0f7970fa160e3f23b596240b84497d0371667192   Run key: 0f7970fa160e-1798294384
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; AC3 is split into names that are found and commands and options that have an effect (Correct)
- robustness-2: applied — important; the two files are records, apart from the historical docs, and AC6 names them (Correct)
- robustness-3: applied — important; a "none" gives its reason, AC2 takes "added" or a reason, and names the text for CLAUDE.md. The list of commands stays in README.md alone (Correct)
- robustness-4: applied — minor; FR5 defines "works" and the build (Correct)

I read the requirements plan, the task changeset and `docs/README.md`. I checked the baseline claims against the repository, the built `dcfh` and `BACKLOG.md`. I did not read the seven plan-source history artefacts; the current files and `git diff 4d677099 0f7970fa` answered what I needed.

These claims hold:
- Tasks 48 to 51 touch 21 non-test Go files.
- `0f7970fa` is the Task 51 commit.
- `subrepo add` always fails (`cmd/dcfh/subrepo.go:112`).
- The list of current docs matches the tags in `docs/README.md`.

The scope and the exceptions mechanism are sound. The weak spot is the acceptance criteria: two of them do not test their requirement, and one contradicts a constraint.

## Findings

1. **The name check would pass the defect it was written for**
   FR4 requires that each name "exists and has an effect". AC3 only requires that the name "is found in the code outside comments and tests". `subrepo add` is found in `cmd/dcfh/subrepo.go`, so AC3 passes it, although the Baseline gives it as the reason for FR4. `--index-lock-timeout` is the same kind of case: it is parsed and stored, but nothing reads it (`BACKLOG.md:782`).
   Fix: split AC3.
   - Functions and files: found in the code.
   - Commands, options and config keys: a run or a reader of the value shows the effect, or the doc says there is none.

   Grade: Correct, important

2. **AC6 forbids the backlog entries that the Constraints require**
   "Historical: all others" includes `BACKLOG.md`, which has no tag in `docs/README.md`. AC6 then allows no historical doc to change but `CHANGELOG.md`. The Constraints say a fault found in a Go file becomes a backlog entry. `BACKLOG.md` has no mention of `subrepo`, so the fault already found may need one, and AC6 would then fail. FR7 has a similar problem: it says the text of historical docs does not change, yet `CHANGELOG.md` gains an entry.
   Fix: take both files out of "Historical" as records that change only through `backlog-manager`, and name both in AC6. Limit FR7 to existing text.
   Grade: Correct, important

3. **A missed omission passes AC1 and AC2**
   AC1 accepts "none" with no reason. AC2 checks only rows that name a doc and point at a passage, "corrected or confirmed". A change that no doc mentions has no passage, and a wrong "none" is never examined. That is the case FR3 exists for. The two user stories (where `--dry-run` works, and what a new command must do) also have no criterion of their own.
   Fix:
   - Each "none" gives a short reason: not visible, or `--help` covers it.
   - AC2 also accepts "added".
   - Add one criterion: `CLAUDE.md` names the commands that take `--dry-run`, and says that a new command refuses it until it is added to `dryRunCommands` (`cmd/dcfh/root.go`).

   Grade: Correct, important

4. **"Works" is not defined for the examples**
   FR5 says each example "works" and AC4 says it "is run", so an example that runs and fails still meets AC4. Some examples also need a setup that a plain throwaway repository lacks, such as `dcfh dupes --fs-dedupe --dry-run` (`README.md:107`), a corrupt index or an ssh host.
   Fix: say that an example passes when it exits as expected and does what the doc says beside it. Say also that the tools are built from the commit named in FR6, or from one with the same Go code.
   Grade: Correct, minor

```cwf-review
state: findings
findings: 4
summary: the check that documented names exist would pass commands that always fail, the no-other-doc-changes check forbids required backlog entries, and a wrongly judged "no doc affected" is never examined
```