<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 41
     Window start: 0293eebf5545a303689e6f4f241cf9b8cf7d3d03   Run key: 0293eebf5545-1798095765
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; same as robustness-1 (Correct)

## What I read

- **In full:** `b-requirements-plan.md` (the subject), `a-task-plan.md`, my lens's previous report (its marker names improvements), the changeset file and `.github/workflows/ci.yml`.
- **In part:** `BACKLOG.md` lines 213-240, and the `go` and `toolchain` lines of `go.mod`.
- **Inputs not given:** the `plan_source_*` inputs were not supplied. `prior_lens_review` was given as absent.
- **Not run:** no workflow step was run or timed.

## Previous round

improvements-1 is applied. AC1 now has one rule, "no Go setting except the choice of toolchain", in place of the list of seven variables. The current workflow sets no Go variable, and a search of the workflow, Makefile, hooks and `scripts` for `GOFLAGS`, `GOTOOLCHAIN` and `GOENV` found nothing, so the rule conflicts with nothing there.

## Assessment

The task should be done, and I found no simpler set of requirements that delivers it. I weighed the text added this round:

- **NFR5, a time limit on each job:** worth keeping. It is GitHub's built-in `timeout-minutes`, one line per job. It replaces per-command timeouts or a retry loop, which would cost more to maintain.
- **AC1, permission, time limit, comment and checksum:** these are single-line checks of requirements already stated. No new mechanism is needed.
- **NFR4, removing the sentence on where the commit and repository come from:** right. It described a means, and d- can choose it.
- **AC7, first run again, revert only if the failure repeats:** proportionate, and it adds no code.

One wording problem follows from the new time limit.

## Findings

1. **"Within the time limit" in AC7 now points at the wrong limit**

   Where: AC7, "both jobs pass within the time limit".
   - Before this round the plan had one limit, NFR1's: at most a minute longer than the baseline. NFR5 and AC1 now use "time limit" for the job's cut-off.
   - Read that way, AC7's condition can never fail separately, because a job that passes has always finished before its cut-off. NFR1, which AC7 is the only criterion to cover, would then go unchecked. A job several minutes slower than the baseline would be accepted.
   - **Fix:** in AC7, write "both jobs pass, each at most one minute longer than in the baseline run". This is the wording of NFR1 and of a-'s last success criterion.
   - **Trade-off:** a few more words, and no extra work. The times are in the run already.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the new job cut-off is also called "time limit", so the final check on the first push can be read as testing only the cut-off, leaving the rule that jobs run at most a minute longer than the baseline unchecked; the rest is already minimal
```