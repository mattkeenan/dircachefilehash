<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 52
     Window start: 0f7970fa160e3f23b596240b84497d0371667192   Run key: 0f7970fa160e-1798294384
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; AC3 looks up names, but runs each command and asks for the effect of each option (Correct)
- improvements-2: applied — important; FR1 and AC1 cite Task 47's list for 41 to 46, and a- has the new mitigation (Efficient)
- improvements-3: applied — minor; FR5 and AC4 cover dcfh, dcfhfix and the pipelines into it (Efficient)
- improvements-4: applied — minor; the story is gone, and FR3 says that ARCHITECTURE.md gets no text (Simple)

Improvements review of `./implementation-guide/52-chore-update-docs-for-changes-since-last-release/b-requirements-plan.md`.

**Read**
- In full: the plan, `a-task-plan.md` (the only prior phase file supplied, "written") and the changeset. The changeset also shows d- and e-, which are still templates; I treated them as context only.
- Prior-round review: none, first round. Prior lens review: absent, no previous reviewed phase.
- Not opened: the supplied source histories. I checked the claims against the repository instead: `git diff 4d677099 0f7970fa`, Task 47's b-, d-, f- and g- files (f- in full, the others by search), `cmd/dcfh/root.go`, `cmd/dcfh/subrepo.go`, `docs/README.md` and `BACKLOG.md`.

**Premise**
- The task should be done. The owner asked for it, and there is real drift: `CLAUDE.md:100` lists `--dry-run` as global, while `cmd/dcfh/root.go:39-41` refuses it for every command not in `dryRunCommands`.
- The baseline claims I checked are right: 21 non-test Go files; `subrepo add` always fails.
- Comparing in full only what changed since Task 47 is the right size. The findings are about places where the requirements ask for more than that, and one check that misses the fault it was written for.

## Findings

1. **AC3 passes the very fault that FR4 was written to catch**

   FR4 asks that each name "exists and has an effect", and the Baseline gives `subrepo add` as the reason. AC3 only asks that the name "is found in the code outside comments and tests". `subrepo add` is found there: it is a registered cobra command in `cmd/dcfh/subrepo.go:107-114` whose body only returns "not yet implemented". So the full name sweep would pay its cost and still pass the known miss. Task 47's AC2 was stricter ("a place where it takes effect, not only where it is read") and missed it too, so a lookup of names is the wrong tool for this half.

   Fix: split AC3. Names of functions, files and config keys are looked up, as now. For commands and options, search the non-test Go source for "not yet implemented", and run each documented subcommand once. That search has three kinds of hit today: `subrepo add` and the two `dcfhfix` JSON edits. It costs less than widening the lookup. It would not find an option that is accepted and ignored; the one known case, `--index-lock-timeout`, is already described in `CLAUDE.md` and in backlog entry `5qZX3O8MfIiFTYjstO8gYw`.

   Grade: Correct, important

2. **The change-list rows for Tasks 41 to 46 repeat a list that exists**

   FR1, AC1 and AC2 ask for all eleven tasks to be compared with the docs, each row with a passage and a source. Task 47's `d-implementation-plan.md:65-70` already has a row for each of 41 to 46, with what changed and the docs affected. Its AC4 required each such row to point at the corrected or confirmed passage, and its f- holds the section-by-section record. This also conflicts with the plan's own Trade-offs ("only what changed since is compared in full"), and with a-, which prices the list at "reading four task diffs".

   Fix: FR1 and AC1 give Tasks 48 to 51 full rows, and one line for 41 to 46 that cites Task 47's table. AC2 applies to the new rows. The owner's "since the last public release" is still answered, because the list still reaches back to `v0.13.40`.

   What this loses: a second look at Task 47's work on those six commits. a- names that as a risk ("Task 47 missed something") and chose the re-check as its mitigation, so the author should amend that line too. The one known miss, `subrepo add`, came from no row of that table, so repeating the rows would not have found it; FR4 covers that kind.

   Grade: Efficient, important

3. **FR5 re-runs `dcfhfind` examples whose code has not changed**

   Task 47 ran the examples one day earlier (52 checks, no failure). Its scripts were throwaway and are not in the repository, so they must be written again. Since `4d677099` nothing in `cmd/dcfhfind` changed except `DESIGN.md`, and no `pkg/filter*.go` file changed.

   Fix: limit FR5 and AC4 to examples that run `dcfh` or `dcfhfix`, including the `dcfhfind … | xargs dcfhfix` pipelines, plus any example this task edits. Cite Task 47's run for the rest.

   Trade-off: this skips about a dozen plain `dcfhfind` lines. If the harness is rebuilt anyway, the saving is small, and keeping them is defensible.

   Grade: Efficient, minor

4. **The first user story is already met, and the `ARCHITECTURE.md` gap needs no text**

   `README.md:154` and `:166` already say that only `dupes`, `snapshot forget`, `snapshot remove` and `update` take `--dry-run`, and that all other commands refuse it. The story therefore asks for nothing, yet reads as work to do. "Seen so far" also lists `docs/ARCHITECTURE.md` having "no word of a dry run" as a gap. By the plan's own FR3 test it is not one: `dcfh update --help` says that a dry run changes nothing in the meta dir, and no reader acts wrongly for lack of it there.

   Fix: drop the first story or mark it as met by the README. Settle a-'s open decision here: no dry-run text in `docs/ARCHITECTURE.md`. The remaining known edits are then about two lines in `CLAUDE.md` (which commands take `--dry-run`, and that a new one must be added to `dryRunCommands`) and the `subrepo add` mentions at `README.md:82` and `CLAUDE.md:96`.

   Grade: Simple, minor

**Weighed and not raised**
- Keeping Task 47's name-check script in the repository would make this repeatable, but backlog entry `Seecr5YsOzctS3-CUFIX4A` already puts that choice to the owner. It should not be decided here.
- FR6, FR7 and the five-line cap on `CLAUDE.md` are small and useful.

```cwf-review
state: findings
findings: 4
summary: The name check would still pass a command that exists but always fails "not yet implemented", the fault it was added for; the change list for Tasks 41-46 and the dcfhfind example runs repeat work done a day earlier; the docs already say which commands accept --dry-run.
```