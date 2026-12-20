<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: requirements   Task: 37
     Window start: 51c6fc5cfeae7c28f5366d02b5340c392bcc5d78   Run key: b7eec3d381ec-1797773357
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; AC9 now asks the old tests to fail at least 5 times (Correct)

I checked the current requirements plan against the listed best-practice sources, the changeset for this round, the pre-commit hook, the CI workflow (by search) and `./pkg/wire_client.go`.

**What I read**
- In full:
  - `quality-criteria.md`, `precision.md`, `requirements-versus-design.md` and `software.md` (requirements)
  - `pre-commit-hooks.md` and `context-implementation.md` (golang)
  - `process-conventions.md` and `testing-conventions.md` (agentic-saas)
  - `validation.md` (software-design)
- By search: the golang set, for scanner and flaky-test guidance.
- By heading or file name only: the rest of those sets, plus product-development, Postgres, Perl and claude-code. Nothing in those headings or names bears on this change.
- Not opened: the two source-history files. No point below depends on them.

**Last round's seven findings**
All seven are dealt with in the current text:
- FR3 and FR4 now agree about a cancelled request, and AC7 checks the state afterwards.
- AC7 and AC8 must be seen to fail with their guard removed.
- FR1 and NFR2 agree about a missing scanner, and AC2 separates a scanner error from a vulnerability.
- NFR4 accepts different scanner versions and makes CI the authority.
- The first CI run is recorded as pending, with the owner named.
- NFR3 and the viewer requirement no longer prescribe a solution.
- AC9 now compares old and new tests under one setup. One gap remains in its threshold, below.

## Findings

1. **AC9 can pass on evidence too weak to show the race is gone**
   AC9 accepts the setup if the old viewer tests race "at least once in 600 runs", then asks for no race in 600 runs of the new ones. If the old tests race exactly once, the rate is about 1 in 600. At that rate, unchanged tests would still pass 600 runs cleanly about 37% of the time. The plan's own baseline (1 in 4 runs alongside other tests) suggests many more races, but the criterion does not require them. `~/analysis/requirements-best-practice/best-practice-analysis/precision.md` ("Constrain to the Cusp") says nothing you would reject should satisfy a requirement.
   Fix: require the old tests to race at least 5 times in the 600 runs. A clean 600 would then happen by chance less than 1% of the time at the observed rate. If they race less often, increase the load or the number of runs.
   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the viewer race check accepts a setup where the old tests race only once in 600 runs, so 600 clean runs of the new tests could be luck about a third of the time; require at least 5 old races
```