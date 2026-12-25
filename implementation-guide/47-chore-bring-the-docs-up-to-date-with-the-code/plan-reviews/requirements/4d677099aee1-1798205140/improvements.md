<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 47
     Window start: 4d677099aee1e0be429cc4f6ccefc1874bac9798   Run key: 4d677099aee1-1798205140
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; closed items count as historical and keep their text, so only the open items and the metaphor are checked; cheaper than rewriting them and loses nothing (Simple)
- improvements-2: backlog — a restructuring beyond the request; what is false in the history section is removed here
- improvements-3: applied — important; FR6: options that are not implemented leave the reference lists for one list of planned ones, and code sketches that match no code go (Simple)
- improvements-4: applied — minor; FR1 names the changelog as the source and the changed files as the cross-check (Efficient)

Improvements review of the requirements plan for Task 47.

**Read in full:**
- the plan and `a-task-plan.md`
- `docs/README.md`, `docs/ARCHITECTURE.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md`
- both `DESIGN.md` files

**Read in part or by search:** the changeset (first 60 lines; the rest not read), `CLAUDE.md` headings, `CHANGELOG.md` headings, `pkg/` and `cmd/`. I did not read the eight plan-source histories, because the current files answered this lens's questions. `c-design-plan` is absent from the enumeration.

**Premise:** sound. The owner asked for the change list, the search and the update, and the errors are real. FR1 to FR3 are justified. The 30-commit count matches `git log 35718304..4d677099`. The findings below are about correcting text that would be cheaper and more useful to remove.

## Findings

1. **`docs/ARCHITECTURE-IMPROVEMENTS.md` is kept as a current doc to correct, but nearly all of it is history**
   - Where: "Which docs" table, FR2, FR7, AC2, AC6.
   - Ten of its 12 items are marked resolved, and item 11 partially resolved.
   - The last open one, item 12 "No `Repo.Fix` primitive", is also obsolete. `Fix` is on the `Repo` interface (`pkg/repo.go:219`) and implemented on `repoCore` (`pkg/repo_local.go:407`). Its comment says `wireRepo` inherits it.
   - As a current doc, its long lists of deleted function names must each be checked or excepted under AC2. Its `file.go:NN` references inside resolved items must be rewritten under FR7.
   - Alternative: require it to be cut to what is still open (item 11 stages 3 and 4, and any broader observation that still holds) plus the metaphor and taxonomy section. Delete the resolved items, which git keeps.
   - Second choice: move it to the Records set and retag it in `docs/README.md`. That costs less but leaves the live metaphor section in a historical file.
   - What is lost: the in-place account of how each item was closed.
   - Grade: Simple, important

2. **The plan does not settle whether duplicated or historical `CLAUDE.md` text is corrected or removed**
   - Where: NFR3, AC8. `a-task-plan.md` lists this as an open decision ("corrected in place or replaced by a link?") and the requirements do not answer it.
   - "At most 651 lines" allows every duplicate to be refreshed in place, so each stays a second copy that goes stale again.
   - Two blocks stand out:
     - "Recent Development Work" (lines 558-651, about 94 lines) is a changelog of v0.0.10 to v0.6.5. Its Recovery System part presents modes and strategies as existing. A search finds no `AutoRecover` or `RecoverFrom*` in `pkg` or `cmd`, and no `recover` command string in `cmd/dcfh`.
     - "Layered Architecture Overview" and "Layer 1: Foundation Components" (lines 215-309) cover the same ground as `docs/ARCHITECTURE.md` section 2, which calls itself the one-stop document.
   - Fix: add a requirement that history goes, and that a section `docs/ARCHITECTURE.md` already covers becomes a link. Keep the rules and warnings, such as the status-hashes reminder and the critical constraints, in `CLAUDE.md`. The line cap then follows, with room for the reviewer and hook text that backlog entry `L2ishs89WDnnFwn_Nfn-Sw` needs.
   - Trade-off: an agent needs one more read for the file map, but every session loads less and there is one copy to maintain. If the owner prefers the inline copy, record that as the decision.
   - Grade: Simple, important

3. **FR6 and AC5 steer towards marking unimplemented `dcfhfind` options one by one, where deletion is simpler**
   - Where: FR6, AC5.
   - From a search of the parser's option strings, `cmd/dcfhfind/DESIGN.md` lists about 18 options the tool lacks. Examples are `--regex`, `--missing`, `--perm`, `--type`, `--xdev`, `--in-index`, `--delete`, `--export`, `--extract`, `--prune`, `--quit`, `--mindepth` and `--follow`.
   - Several of its examples use them (`--in-index`, `--export`, `--missing`), so FR3 already forces those examples out.
   - Its "Key Classes/Structures" and "Required Exports from pkg/" sections are pre-implementation design. They cite `util.go`, which `docs/ARCHITECTURE-IMPROVEMENTS.md` says was deleted.
   - Inline marks leave a reader to filter a reference that is one-third absent.
   - Fix: reword FR6 so that an unimplemented option leaves the reference lists. The ones still wanted go in one short list under the existing "Future Extensions" section. Say that design-only sections which match no code are deleted rather than rewritten.
   - What is lost: the grouping of planned options by category.
   - Grade: Simple, important

4. **FR1 does not say that `CHANGELOG.md` is the starting source for the change list**
   - Where: FR1, AC1. `a-task-plan.md` prices this step as "reading a diff of 156 files".
   - `CHANGELOG.md` has an entry for every task from 18 to 46, including the subtasks of 28 and 34.
   - Several of the 30 commits look like "none" rows from their titles, for example the CwF upgrades, the CI fixes and the changelog heading fix.
   - Fix: say that the list is built from the changelog entries, and that the diff is read only for commits that touch `pkg/`, `cmd/`, build or CI files. Statements in the docs are still checked against the source, as the plan's risk section requires.
   - Trade-off: a changelog entry can omit a change, so the changed-file list per commit should be the cross-check.
   - Grade: Efficient, minor

**Weighed and kept:**
- FR7 (no line numbers) is the right cut. `docs/README.md` line 13 advertises "a specific file/line" and will need to change with it.
- FR2 overlaps FR1, but it catches errors older than the baseline, so it stays.

```cwf-review
state: findings
findings: 4
summary: the plan would refresh text better removed: a rough-edges doc whose items are nearly all closed, changelog and duplicate architecture sections in CLAUDE.md, and about 18 dcfhfind options that were never built
```