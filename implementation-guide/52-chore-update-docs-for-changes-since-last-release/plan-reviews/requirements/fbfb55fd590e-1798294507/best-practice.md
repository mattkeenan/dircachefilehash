<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: requirements   Task: 52
     Window start: fbfb55fd590e55a5091fe225f22650b31f3db6be   Run key: fbfb55fd590e-1798294507
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; the second fix offered: the reason is corrected and FR6 names the exception. Running the examples would reverse improvements-3 of round 1 (Correct)
- best-practice-2: applied — minor; FR6 and AC5 ask for commit, date and scope (Correct)
- step-back: no — the findings correct wording, and the shape of the plan stands; reversal: best-practice-1 and misalignment-1 would have reversed improvements-3 of round 1, and the fix chosen does not

# Best-practice review: requirements plan, Task 52 (fix round)

I read the plan, the changeset, last round's report for this lens (its marker names best-practice) and `docs/README.md`. I also read parts of `cmd/dcfhfind/main.go` and searched `pkg/`, `cmd/dcfh/root.go`, the current docs, and the `d-` to `g-` files of Tasks 47 to 51.

**Sources read in full:**
- requirements: `quality-criteria.md`, `precision.md`, `requirements-versus-design.md`, `software.md`
- claude-code: `claude-md-requirements.md`
- agentic-saas: `documentation-conventions.md`
- software-design: `validation.md`

**Not opened:** the other files of those directories, and the golang, perl, postgres and product-development sets. I listed the golang and product-development files but not perl or postgres. This task changes only docs, so I judged these sets not applicable and make no claim of compliance with them.

**Previous round:** all five findings are applied in the current text.
- AC3 now asks for effect, not only existence.
- FR6 separates the full check from the partial one.
- NFR3 allows no growth of `CLAUDE.md`.
- FR3 gives the `--dry-run` list one home, `README.md`.
- AC2 accepts "added", or a reason for adding nothing.

The new rule that a feature is called planned only with a backlog entry fits "Mark Planned and Superseded Content Explicitly".

## Findings

1. **FR5 skips the `dcfhfind` examples because "its code has not changed", which is not so**
   No file in `cmd/dcfhfind/` changed, but the tool is a thin layer over `pkg/`. `executeFind` calls `OpenRepo` (`pkg/repo.go`), and `discoverRepository` calls `DiscoverRepository` (`pkg/metastore.go`). The implementation plan of Task 50 lists `pkg/repo.go`, `pkg/repo_local.go`, `pkg/metastore.go` and `pkg/ignore.go` among the files it changes. The Baseline line "none belongs to `dcfhfind`" has the same gap. I found no sign that an example broke; the point is that the stated reason does not support the exemption. FR6 would then stamp "names and commands" as checked at `0f7970fa` with this part not run.
   Conflicts with `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/documentation-conventions.md`, "Re-Audit Authoritative Documents on Triggers and on a Schedule" (check claims against the code at HEAD; "A partial census with no qualifier reads as exhaustive").
   Fix: drop the exemption from FR5 and AC4 and run the `dcfhfind` examples too. The usage section of `cmd/dcfhfind/DESIGN.md` has only seven, and the throwaway repository exists anyway. This also makes the requirement shorter. Otherwise, correct the reason and have FR6 name the exception.
   Grade: Correct, minor

2. **FR6 lost the date, and AC5 does not check what the stamp says**
   The previous FR6 asked for the commit "with the date"; the new text asks only for commits. `docs/README.md` carries a date today (2026-12-25), so a stamp without one would satisfy the plan and still be a step back. AC5 only checks that both commits are on `main`. A stamp that names both but omits which check was full and which partial would pass, although that distinction is the purpose of the new FR6.
   Conflicts with the same section of `documentation-conventions.md` ("Record `Verified at <commit>, <date>`"), and with `~/analysis/requirements-best-practice/best-practice-analysis/precision.md` ("nothing you would reject satisfies it either").
   Fix: FR6 asks for commit, date and scope of each check; AC5 checks that all three are there.
   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: dcfhfind examples are skipped as unchanged code, yet the shared package code that dcfhfind calls did change; the docs' last-checked stamp lost its date and no criterion checks that it states full versus partial scope
```