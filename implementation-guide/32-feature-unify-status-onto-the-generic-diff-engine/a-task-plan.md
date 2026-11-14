# Unify status onto the generic diff engine - Plan
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Baseline Commit**: 9c1797c417d1959ca98e4b6cee0f536ab2920685
- **Template Version**: 2.1

## Goal
Make `dcfh status` a true synonym for a diff of `main` against the filesystem, so
there is one comparison surface with one set of semantics, reachable by an
ergonomic `left..right` ref syntax.

## Starting Position (verified against the baseline commit)

The generic engine already exists — this task closes the remaining gap, it does
not build the feature. Verified by reading the source and exercising the CLI:

- `pkg/diff.go` — `Diff(ctx, ms, sr, leftRef, rightRef, filter)` materialises both
  sides via `OpenRef` and drives `hwangLin` into a `diffComparisonSink`.
- `pkg/openref.go` — ref vocabulary: `main`, `cache`, `cache+main`, `fs-scan`,
  `snapshot:<id|tag>`, arbitrary `<path>.idx`.
- `pkg/status.go:49` — `runStatus` is **already** a thin wrapper over
  `Diff(main, fs-scan)`. The cache refresh is a structural side-effect of opening
  `fs-scan` (`openFsScanRef` → `refreshFsScanCache`), not a Status-only behaviour.
- `cmd/dcfh/diff.go` — `dcfh diff <left> <right>` with `--json`, already
  byte-identical to `status` on the canonical case (confirmed live).

Three divergences remain, all shallow:
1. **Override paths differ**: `repoCore.Diff` → `runStatus` calls
   `ms.applyOverridesToScanRun(sr, flags)`; `repoCore.DiffRefs`
   (`pkg/repo_local.go:237`) calls `r.applyConfigOverrides(flags)` instead. Same
   engine, two different flag-application routes.
2. **`CleanStatus` is Status-only**: attached by `runStatus` under `--v`; absent
   from the `DiffRefs` path.
3. **Renderer chosen by string compare**: `cmd/dcfh/diff.go:64` tests
   `left == "main" && right == "fs-scan"` to pick `renderStatusHuman`. Byte
   equivalence is maintained by a literal, which drifts the moment an alias or
   range form names the same pair differently.

## Success Criteria
- [ ] `dcfh status` and `dcfh diff main fs-scan` produce byte-identical stdout in
      both human and `--json` form, with **no ref-string special case** left in
      `cmd/dcfh/diff.go` — the renderer is selected by resolved ref identity.
- [ ] `dcfh diff main..fs-scan` is accepted and equivalent to the two-arg form;
      the two-arg form still works; malformed ranges fail with a clear error.
- [ ] `filesystem` is accepted wherever `fs-scan` is, resolving to the identical
      `IndexRef`; `fs-scan` continues to work unchanged.
- [ ] Flag/override application and `--v` `CleanStatus` are identical regardless
      of whether the user typed `status`, `diff main fs-scan`, or
      `diff main..filesystem`.
- [ ] Docs updated: CLAUDE.md command list, `diff` and `status` help text, and
      CHANGELOG; build, `go test ./...`, and `golangci-lint run ./...` all clean.

## Original Estimate
**Effort**: <1 day
**Complexity**: Low–Medium
**Dependencies**: None external. Builds on the generic Diff engine landed in
commit `fb757b8a`.

## Major Milestones
1. **Ref vocabulary**: `filesystem` alias + `left..right` range parsing, resolved
   in one place so every consumer inherits both.
2. **Convergence**: `status` and `diff` reach the engine through a single route;
   overrides and `CleanStatus` unified; the string special-case deleted.
3. **Docs + verification**: help text, CLAUDE.md, CHANGELOG; byte-equivalence
   pinned by test rather than by hand-checking.

## Risk Assessment
### High Priority Risks
- **Silent output regression**: `status` output is the most-used surface in the
  tool; unifying renderers could change spacing, ordering, or the `since` line in
  ways unit tests miss.
  - **Mitigation**: pin byte-equivalence with a test that captures both
    `status` and `diff main fs-scan` stdout and asserts equality, covering human
    and `--json`. This replaces the hardcoded special case with an enforced
    invariant — the test is the deliverable, not just a check.

### Medium Priority Risks
- **Override-path divergence is load-bearing**: `applyOverridesToScanRun` and
  `applyConfigOverrides` may not be interchangeable; collapsing them could
  silently drop a flag (e.g. `--hash-workers`) on one path.
  - **Mitigation**: establish what each actually applies before changing either;
    if they are not equivalent, unify deliberately and note the behaviour change
    rather than assuming the names imply sameness.
- **`..` ambiguity with file refs**: a ref may be a filesystem path, and `..` is a
  legal path component (`../foo.idx`), so naive splitting misparses.
  - **Mitigation**: decide the precedence rule in design (e.g. only split when
    both sides resolve, or require the two-arg form for paths containing `..`)
    and cover it with a test case.

### Low Priority Risks
- **Alias surface creep**: adding `filesystem` invites `fs`, `worktree`, `disk`.
  - **Mitigation**: one alias only, documented as such; no alias table.

## Dependencies
- None external. No on-disk format, config, or index-format change expected.

## Constraints
- **Backwards compatibility**: existing `fs-scan` spelling and the two-arg form
  must keep working — this is additive.
- **No new output modes**: this task unifies existing surfaces; it does not
  redesign the status/diff rendering.
- Existing CLAUDE.md constraints apply unchanged (single entry-writing path,
  main/cache read-only mmap, British spelling in prose).

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No — estimated <1 day.
- [ ] **People**: Does this need >2 people? No — single-developer changeset.
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No — the four scope
      items are shallow variations on one surface (ref resolution + CLI wiring),
      sharing one changeset and one test file.
- [ ] **Risk**: High-risk components needing isolation? No — no format, storage,
      or concurrency change; the engine itself is untouched.
- [x] **Independence**: Can parts be worked on separately? Yes — the alias, the
      range syntax, and the status convergence are separable.

**Signals triggered: 1 of 5** (independence only). Below the 2-signal threshold;
proceed as a single task. Independence alone argues for sequenced commits within
the task, not for subtasks — the parts share a test surface and splitting them
would duplicate the byte-equivalence fixture three ways.

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All success criteria are met. The `filesystem` alias, the range form, a single `runDiffLike` route and byte-equivalence are pinned by test.

The task grew past its scope:
- The KD12 use-after-munmap segfault found during design
- The KD6/KD7 engine defects
- `--vs` widening
- The tree for arbitrary refs
- A toolchain bump forced by govulncheck

Two sessions of execution against a `<1 day` estimate.

## Lessons Learned
- **Survey before scoping**: the task was requested as "create a diff command",
  but `dcfh diff` already shipped in `fb757b8a` and `runStatus` was already a
  wrapper over `Diff(main, fs-scan)`. An initial reading that stopped at the
  command list would have re-specified an existing feature. Reading
  `pkg/status.go` before writing the plan cut the scope from "build the engine"
  to "close three shallow gaps" and removed the headline risk (cache-refresh
  equivalence) entirely — it was already handled structurally by `openFsScanRef`.
