<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation   Task: 52
     Window start: 568d928df929dbf9412c930847f630c09507b1ca   Run key: 568d928df929-1798294739
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — important; all exceptions are named, and FR6 asks for that (Correct)
- best-practice-2: applied — minor; the step comes after the validation (Correct)
- best-practice-3: applied — minor; the text now says what the command looks for (Correct)

I read the plan, the changeset, `b-requirements-plan.md`, the docs it targets, and `cmd/dcfh/subrepo.go` and the `dryRunCommands` lines of `cmd/dcfh/root.go`.

**Sources.** All nine listed directories were enumerated.
- Read in full, as the ones that bear on a docs-only change: the three `claude-md-*.md` files (claude-code), `documentation-conventions.md` and `process-conventions.md` (agentic-saas), `traceability.md` (software-design) and `documentation.md` (perl).
- The rest covers Go, Postgres, Perl code, product and requirements topics. I searched file contents by keyword but did not open these files. Nothing in the plan touches them: no code, schema or requirement changes.

**Consistent with the sources:**
- Dropping `subrepo add` from the docs follows "Stale instructions" (`claude-md-requirements.md`) and "Mark Planned and Superseded Content Explicitly" (`documentation-conventions.md`). The gap goes to a backlog entry.
- The `--dry-run` text in `CLAUDE.md` is a non-obvious gotcha. It cites a symbol rather than a line number and leaves the list of four commands to `README.md`, so each fact keeps one home. It matches `cmd/dcfh/root.go`.
- Recording commit and date in `docs/README.md` follows "Re-Audit Authoritative Documents".

`CLAUDE.md` is far over the 200-line ceiling of `claude-md-requirements.md`. That predates this task, and the plan adds no line, so I do not count it as a finding.

## Findings

1. **The check stamp in `docs/README.md` claims more than was checked**
   - Plan: Step 3 says the names and commands "were checked at `0f7970fa` … without the examples of `dcfhfind`". That reads as the only exclusion. AC4 of `b-requirements-plan.md` also says commands that need an ssh server are listed, not run. `docs/ssh-shell-mode.md`, tagged Current, is about exactly those.
   - Conflict: `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/documentation-conventions.md`, "Re-Audit Authoritative Documents…", quotes "A partial census with no qualifier reads as exhaustive".
   - Fix: name both exclusions, for example "without the examples of `dcfhfind` and the commands that need an ssh server". FR6 names only the first, so note the difference or amend it.

   Grade: Correct, important

2. **The stamp is written before the checks it reports**
   - Plan: Step 3 writes the completed-check statement, and Step 5 runs the checks. The plan itself lists commands "Not run yet" (`dcfhfix … entry append`, `remove` on a damaged index, `snapshot remove`, `snapshot forget`). Step 5 may also turn up further exceptions that the fixed wording would miss.
   - Conflict: `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/process-conventions.md`, "Every Deferral Names a Landing Phase…": tick a validation checkbox only after its evidence exists.
   - Fix: move Step 3 after Step 5, or have Step 5 end by confirming or correcting the stamp's scope and date.

   Grade: Correct, minor

3. **"List the git repositories inside the tree" is broader than the code**
   - Plan: Steps 1 and 2 put this wording in `CLAUDE.md` and `README.md`. `subrepo find` reports a directory only when its `.git` is itself a directory (`info.IsDir()` in `cmd/dcfh/subrepo.go`). Submodules and linked worktrees normally have a `.git` file, so they are left out, although a reader would expect them in such a list.
   - Conflict: `documentation-conventions.md` (path as in finding 1), same section: never state a rule "broader than the code". FR2 asks for the same.
   - Fix: "List the directories in the tree that contain a `.git` directory", in both files. It still fits on one line.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 3
summary: the new "last checked" note in the docs index omits that ssh commands were not run and is written before the checks; the new subrepo find wording wrongly implies submodules and worktrees are listed
```