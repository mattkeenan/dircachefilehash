<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 42
     Window start: 78f610529eddd008fd00beb1f25d25ac28589c9e   Run key: 78f610529edd-1798103337
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; FR3 and the definition of "on disk" follow a scan of the whole repository, FR7 decides by text, AC4 tests the symlink (Correct)
- misalignment-2: applied — minor; FR8 and AC11 cover the present paragraph on ignored files (Correct)
- misalignment-3: applied — minor; the backlog entry is narrowed to what remains, and the last exclusion names its UID (Simple)

I reviewed the plan against the alignment set and against the existing scan, wire, symlink and comparison code. The review was by reading only; nothing was run.

**Alignment set:** `dropped: 0`, `defects: 1`. The defect is the truncated `applies-when` of `.cwf/docs/abstractions/central-template-pool.md`. This plan touches no template, so it does not affect the result. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`. The plan carries its block and names its trade-offs in those terms.

**Previous round:** all five earlier findings are answered in the current text (FR6, FR7, the "Modified" definition, the empty NFR3, the narrowed exclusion). I do not raise them again.

**What aligns:**
- "Modified" is the present `needsHash` rule (size, owner, mode, times).
- FR4 matches how `diffComparisonSink` already handles a deleted left entry with a live right one.
- NFR1 can be met with the `hashLookup` that `scanWriteSink` already has.
- "Starts from an empty one, as now" matches `loadMainIndexShared`.
- The three baseline claims I checked by reading are correct: path order, the two remote readers, and the second pass.

**Sources:** the plan's code claims rest on files that were not among the supplied histories. I read their current state directly, and no finding depends on their history.

## Findings

1. **FR6 and FR7 do not say how a path that goes through a symlink is read, although the code already has a symlink policy**

   Location: FR6, FR7, AC6, AC7.

   "Inside the repository" can mean the text of the path or the place it leads to. Two cases differ:
   - **A directory symlink in the middle of the path.** With `--symlinks none`, a full scan skips `link/`. `dcfh update link/sub` does not: `scanPathRecursive` checks only the path it starts from, and `Lstat` on `link/sub` follows `link`. So the files are indexed against the policy, also when `link` leads outside the repository. By text the path is inside, so FR7 does not refuse it, and the next `status` would list those files as deleted. `shouldIndex` (`pkg/scan.go`) already checks parent symlinks against the policy, but only tests call it.
   - **An absolute path written through a symlinked parent of the repository.** `DiscoverRepository` resolves the root with `EvalSymlinks`, while the argument stays as typed. If `/home/me/work` is a symlink to `/data/work`, then `dcfh update /home/me/work/in` compares as outside and FR7 refuses it, although FR6 promises that absolute paths work.

   What to do: state in FR6 that a path argument follows the same `--symlinks` policy as a full scan, so a place that a full scan would not reach counts as not there. State whether an absolute path through a symlinked parent is accepted. Add both cases to AC6 or AC7 for a local repository. The design can then reuse the parent check in `shouldIndex` instead of adding a new one.

   Grade: Correct, important

2. **The present help text contradicts FR3, and FR8 only asks for an addition**

   Location: FR8, AC11.

   The "Push-down side effect" paragraph in `cmd/dcfh/update.go` says that an entry skipped at scan time is dropped from the rewritten main index. After this task that is true only inside the paths, because FR3 keeps ignored files outside them. AC11 passes if a new sentence is added and the old paragraph stays, so the help would say both.

   What to do: extend FR8 and AC11 so that the existing paragraph on ignored entries also agrees with FR3.

   Grade: Correct, minor

3. **The backlog entries no longer match the scope**

   Location: Constraints, the "Not in this task" list; FR7.

   - `JrU1x-sqeDknF76jgjK4GA` still lists the path outside the repository as open work and says that Task 42 does not refuse such a path. FR7 now does. Left as it is, a later task would plan it again.
   - The last excluded item, the second pass, has no UID, unlike the other three. Its entry exists: `QEtUXE192Ozx9Cvy_Vvt0w`.

   What to do: narrow the first entry to the two cases that remain, and add the UID to the last item.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: the path-argument rules ignore the existing symlink policy, so an update of a path through a directory symlink can index files a full scan skips, and an absolute path via a symlinked parent would be wrongly refused
```