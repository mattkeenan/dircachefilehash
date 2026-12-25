<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 46
     Window start: d7250b999b24989fcada8f78df3bcc69dc31ac91   Run key: d7250b999b24-1798202457
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; the external root case leaves out the real absolute path, and names the spelling that works

# Improvements review: b-requirements-plan.md, Task 46 (round 2)

**Context read**
- In full: the plan, a-task-plan.md, the changeset file, my round 1 report, `pkg/update.go`, `cmd/dcfh/update.go`, `pkg/walker_wire.go` and `pkg/unread.go`.
- In part: `pkg/scan.go`, `pkg/metastore.go`, `pkg/config.go`, `pkg/update_paths_test.go`, `BACKLOG.md`, and the glossary entry on weights.
- I did not open the supplied `pkg/update.go` history. My questions were about the current code, which I read directly.
- `prior_lens_review` was given as absent. I ran no code; everything below comes from reading.

**Round 1 findings**
- 1 (NFR4 against paths behind a symlink): settled. NFR4 now covers paths that lead outside by name, and states what the check learns through a symlink.
- 2 (absolute path through a symlink): settled for a directory entered through a symlink. The new text creates the same conflict for an external root; see finding 1.
- 3 (local root is not always the real path): settled for relative paths. The corrected baseline matches `ResolveRepository` and `ResolveExternalRoot`.
- 4 (`dupes` has a second resolver): settled. The difference is stated, and the backlog entry exists and names the shared helper.
- 5 (form of the path in the error): settled. FR3 shows the path relative to the root, so no mapping back to the typed text is needed.
- 6 (repeated requirements): settled.

**Additions I weighed and would keep**
- *Refusing when the current directory cannot be found out (FR1, AC1a).* It is the error branch of a call the command has to make anyway.
- *The root together with other paths under a damaged `main.idx` (NFR5, AC9).* It follows from looking on disk first and in `main.idx` only when that does not settle it. Always loading `main.idx` would be a simpler rule, but it would break `update .`, which is the way to rebuild a damaged index.
- *Accepting names that are too long on a local repository.* Refusing them would need a second definition of "not there" beside `isGone`. The stated difference costs less.

## Findings

1. **AC1 asks for an absolute path that FR1 refuses, when an external meta directory names the root through a symlink**
   - Where: AC1, "the real absolute path updates `in/a.txt`" with "The same holds ... when an external meta directory names the root through a symlink"; FR1, "An absolute path is read as now, by its name".
   - What is wrong: in this setup `ms.RootDir` holds the path as written in the config, symlink included. `normaliseUpdatePaths` compares an absolute argument with it by name, through `filepath.Rel`. So today the spelling through the config's symlink is accepted, and the real absolute path is refused as outside. FR1 keeps that; AC1 demands the opposite. Both cannot pass.
   - What to do: in AC1, limit the external-root case to the relative paths, `.` and `..`. If absolute paths should be covered there, the accepted spelling is the one below the root as the config writes it. No extra code is needed.
   - Alternative that should lose: accept both spellings by also comparing with the resolved root. It helps a user who pastes a real path in this rare setup. But it adds a second base for absolute paths in the library, and changes "as now" for all its callers.
   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the acceptance test wants the real absolute path to work when an external meta directory names the root through a symlink, but absolute paths stay compared by name with the root as configured, which refuses it; limit that case to relative paths
```