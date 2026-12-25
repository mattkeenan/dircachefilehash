<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 46
     Window start: b802443f438be6910681318ae4b0a28720480181   Run key: b802443f438b-1798202311
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; NFR4 now speaks of a path that leads outside by its name
- improvements-2: applied — minor; AC1 says the real absolute path; the spelling through the symlink stays refused
- improvements-3: applied — minor; the baseline is corrected, and FR1 compares real paths on both sides
- improvements-4: backlog — the owner approved a change to update only; the difference is stated and the new resolution must be usable by dupes
- improvements-5: applied — minor; FR3 says that the error shows the path as it was looked up
- improvements-6: applied — minor; the repetition in NFR2 and in the trade-offs is gone

# Improvements review: b-requirements-plan.md, Task 46 (round 1)

**Context read**
- In full: the plan, a-task-plan.md, the changeset file, and the current `pkg/update.go`, `cmd/dcfh/update.go`, `pkg/walker_wire.go`, `pkg/unread.go`, `pkg/scan.go`, `pkg/comparison_sink.go` and `pkg/pipeline_update.go`.
- In part: `cmd/dcfh/dupes.go`, `pkg/metastore.go`, `pkg/update_paths_test.go`. Of the supplied `pkg/update.go` history I read only the first 60 lines.
- Source derivation: 9 cited, 8 in scope, 1 supplied. I read the other files I needed directly, so no missing path blocked a check.
- There is no earlier round for this lens. I ran no code; everything below comes from reading.

**Premise**
The task should be built. The silent success is visible in the code: `normaliseUpdatePaths` checks only that a path is inside the root, and returns "whole repository" as soon as one argument is `.`. No existing mechanism covers this.

**Simpler options I weighed that should lose**
- *Refuse from the comparison's result, with no separate lookup.* The comparison sees both sides, but hashing runs at the same time, so FR4 would fail.
- *Look at the disk only.* This drops the main.idx clause of FR3, but breaks updating a deleted file, which a- requires to keep working.
- *Drop the "not marked as deleted" clause and AC5.* The canonical sink never writes marks to main.idx, so this state is rare. But `scanWriteSink` already treats a marked entry as absent, and an existing test puts marks in main.idx. One condition is cheaper than two rules that disagree.
- *Leave ssh out of FR3.* a- names ssh explicitly. It is also cheap: `wireWalker.Walk` holds the whole reply before it sends the first file, and `unreadPlaces.covers` already answers most of the "could not be read" part.

## Findings

1. **NFR4 forbids a look that "Differences that stay" requires**
   - Where: NFR4, "No path outside the repository is looked at"; "Differences that stay", first bullet; a- "Out of scope".
   - What is wrong: a local path behind a symlink that is not followed must stay accepted because it is on disk. `TestUpdatePathNotReached` covers this with `link/x`, where `link` leads outside the repository. The only way to know that `link/x` is on disk is an lstat that passes through `link`, which looks outside. Taken literally, NFR4 needs a component-by-component symlink check that nothing else asks for, and that check would then refuse the path.
   - What to do: narrow NFR4 to what FR1 gives, for example "a path that leads outside the repository by its name is refused before it is looked at". The existing `filepath.IsLocal` check in `normaliseUpdatePaths` already does that. What this gives up is a claim that never held; the look reveals only whether a name exists, to the user who typed it. It narrows a security requirement's wording, so I list it under `security:`.
   Grade: Correct, important

2. **FR1 and AC1 disagree on an absolute path typed through a symlink**
   - Where: FR1, "An absolute path is read as now"; AC1, "the absolute path ... The same holds when `in/` was entered through a symlink from outside the repository".
   - What is wrong: "as now" is a lexical `filepath.Rel` against the real root. So `$PWD/a.txt`, typed in a directory entered through a symlink, is refused as outside, while `a.txt` in the same place works. AC1 can be read as requiring both to work.
   - What to do: say in AC1 that the absolute path is the real one, and keep "as now". That is the smaller option. Resolving symlinks in the argument itself is worse: it would turn a tracked symlink into its target, and it fails for deleted files.
   Grade: Correct, minor

3. **The baseline says a local root is always the real path, but one route does not ensure it**
   - Where: Baseline, second bullet; FR1.
   - What is wrong: `DiscoverRepository` and the internal `.dcfh` branch of `ResolveRepository` call `EvalSymlinks`. The external `*.dcfh` branch returns `[repository] root` from the config unchanged, or `filepath.Dir(metaDir)`. If that value goes through a symlink (edited by hand, or a directory later replaced by a link), comparing it with the real current directory refuses every relative path as outside.
   - What to do: correct the bullet, and have FR1 compare the real current directory with the real root. That is one more `EvalSymlinks`, as `scan_symlinks.go` already does for `ms.RootDir`. The path relative to the root then goes to the library, so FR6 needs no change.
   Grade: Correct, minor

4. **`dupes` is left with a second resolver that follows a different rule**
   - Where: Constraints, "It has its own resolution, which reads from the current directory already"; a- Open Decisions, "Does `dupes` share the resolution of paths?"
   - What is wrong: the constraint answers the question without stating the difference. `normaliseDupePaths` uses `filepath.Abs`, which takes `$PWD`, against the real root. In a directory entered through a symlink, `dcfh dupes .` would be refused as outside while `dcfh update .` works. After this task there are two resolvers for the same kind of argument.
   - Named alternative: put the "real current directory, relative to the root" step in one small helper in `cmd/dcfh`, which `normaliseDupePaths` can call in place of `filepath.Abs`. Trade-off: about one changed line and one test in `dupes`, against a known fault and a second rule to maintain.
   - What to do: this widens the scope, so it is the owner's decision. If the answer is no, state the difference in the constraint and put it in the backlog.
   Grade: Simple, minor

5. **It is not said which form of the path the error shows**
   - Where: FR3, "The error names that path"; NFR2, which settles only the JSON and verbose output; a- success criterion, "names the argument"; a- Open Decisions, last item.
   - What is wrong: under FR1 and FR6 the command resolves the argument and the library refuses it, so the library knows only the resolved form. If the error must show the typed text, the design needs a mapping from resolved to typed paths across the library boundary, or a second check in the command.
   - What to do: state that the error may show the resolved path. This needs no extra part, and in a subdirectory it tells the user more: `in/nothere` shows where dcfh looked. The cost is that a script cannot match the error against its own argument text.
   Grade: Simple, minor

6. **Some requirements are stated twice**
   - Where: NFR2, "The error comes before any hashing", repeats FR4. NFR1, "no extra request to the remote side", repeats the a- constraint and follows from "The wire format does not change" plus the single scan in FR3. The second Trade-offs paragraph repeats NFR1's cost and also fixes a design step ("looked up in `main.idx` before the scan"), which cannot hold as worded for ssh, where only the scan reply shows whether the path is on disk.
   - What to do: remove the NFR2 sentence, and reduce the Trade-offs paragraph to the trade itself, "one lookup per path, against a silent success". Nothing is lost, as FR4 and AC3 carry the testable part.
   Grade: Efficient, minor

```cwf-review
state: findings
findings: 6
security: 1
summary: the rule that nothing outside the repository is looked at contradicts accepting local paths behind a symlink; also, dupes keeps a second path resolver that fails in a directory entered through a symlink, and the form of the path in the error is left open
```