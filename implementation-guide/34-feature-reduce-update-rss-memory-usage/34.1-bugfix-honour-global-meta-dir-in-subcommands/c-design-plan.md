# Honour global --meta-dir in subcommands - Design
**Task**: 34.1 (bugfix)

## Task Reference
- **Task ID**: internal-34.1
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: bugfix/34.1-honour-global-meta-dir-in-subcommands
- **Template Version**: 2.1

## Goal
Make `update` resolve its repository only after the root persistent flags (incl. `--meta-dir`) are finalised, as `status`, `diff` and `dupes` already do.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Key Decisions
### Architecture Choice
- **Decision**: reorder `update`'s `RunE` preamble to the sequence the other three scope-marker commands use: `resolveScopes` → `finaliseRootFlags` → `findDcfhRepo`. The "Run 'dcfh init <dir>'…" hint stays attached to the `findDcfhRepo` error.
- **Rationale**: Consistency. `status.go:58–71`, `diff.go:49–61` and `dupes.go:82–90` already use this order; `update.go:48–60` is the odd one out. No new code.
- **Trade-offs**: an invalid flag or scope error is now reported before "not a dcfh repository", the same as in the other three commands.

### Rejected alternatives
- **Guard in `findDcfhRepo`** (error if called before root flags are finalised). It would add package state that every caller and test must satisfy (`applyViperDefaults` calls `findDcfhRepo` from inside `finaliseRootFlags`; `diff_equivalence_test.go` resets the cache directly). The four-command CLI test is the regression guard instead.
- **Making `finaliseRootFlags` invalidate a stale cache.** It already overwrites `cachedRepoRoot`/`cachedMetaDir`. The bug is that `update` holds copies taken before that, so cache invalidation would not fix it.

### Side effect of the current bug, fixed by the same change
Today `update` uses the cwd repo for root/meta, while `applyViperDefaults` (run inside `finaliseRootFlags`, after `--meta-dir` replaced the cache) loads `<ext>/config`. A single run mixes two repos' settings. After the reorder, both come from `<ext>`.

## System Design
### Component Overview
- **`cmd/dcfh/update.go` `RunE`**: the only production change (statement order).
- **`cmd/dcfh/root.go` `finaliseRootFlags`**: unchanged; applies `--meta-dir` via `ResolveRepository` and populates the cache.
- **`cmd/dcfh/common.go` `findDcfhRepo`**: unchanged; returns the cache, or discovers from cwd.

### Data Flow (after fix)
1. cobra routes `dcfh [root flags] update [args]` to `update.RunE` with raw args (`DisableFlagParsing`).
2. `resolveScopes` parses segment zero, writing the root flag globals (incl. `flagGlobalMetaDir`).
3. `finaliseRootFlags` resolves `--meta-dir` and sets `cachedRepoRoot`/`cachedMetaDir`; `applyViperDefaults` reads that repo's config.
4. `findDcfhRepo` returns the cached `<ext>` pair; the pipeline reads and writes `<ext>`.

`--meta-dir` placement: before the subcommand, cobra passes it in through the raw args (verified working for `status` in the a-plan repro); after the subcommand it is parsed in segment zero. After a `--print`/`--ignore` marker it is rejected (`scope_markers_test.go:203`, unchanged).

## Interface Design
No CLI, API or data-model change. User-visible: `--meta-dir` now takes effect for `update`.

### Test interface
A CLI test using the existing `buildDcfhBinary` (`symlink_cli_test.go:442`) + `runDcfhIn` (`diff_lifetime_cli_test.go:16`) helpers: two repos, cwd in one, `--meta-dir` at the other (an external `*.dcfh`), and all paths under `t.TempDir()`.
- **Fixture:** each repo has a distinct pending file and its own duplicate pair, so a no-op `update` can't pass and `dupes` output shows which repo was used.
- **Cases:** `update` with the flag before and after the subcommand; `status` and `dupes` with the flag before and after (`diff` is covered through `status`'s shared `runDiffLike` route); `update` from a cwd outside any repo; `update --meta-dir <nonexistent>` exits non-zero with "failed to resolve --meta-dir", and neither repo changes.
- **Assertions:** the cwd repo's `main.idx`/`cache.idx` bytes are unchanged; `<ext>`'s index gains `<ext>`'s pending file (`update`) or its output names `<ext>` (`status`, `diff`, `dupes`).
- **The `update` cases must fail on the baseline.** That is what makes them a regression guard.

## Constraints
- Root-flag dialect, `resolveScopes` and marker rules unchanged.
- How `update [paths...]` interprets path arguments is unchanged. `--meta-dir` with paths from another repo's cwd now reaches `<ext>`; it isn't tested here because path resolution isn't part of this fix.
- After the reorder, a bad `--meta-dir` fails in `finaliseRootFlags` without the "Run 'dcfh init <dir>'" hint, as `status` already does.
- Status still hashes and writes `cache.idx`; the test asserts it writes `<ext>`'s cache, not the cwd repo's.

## Decomposition Check
- [ ] **Time**: No
- [ ] **People**: No
- [ ] **Complexity**: No
- [ ] **Risk**: No
- [ ] **Independence**: No

## Validation
- [x] Design review completed (plan-review subagents)
- [ ] Architecture approved by team
- [x] Integration points verified (`findDcfhRepo` callers: `config`, `snapshot`, `subrepo` run after cobra's `PersistentPreRunE` finalise, so they are unaffected)

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 34.1
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
*To be filled upon completion*

## Lessons Learned
*To be captured during implementation*
