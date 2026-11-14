# Unify status onto the generic diff engine - Implementation Execution
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met (blocked once on govulncheck; resolved by the toolchain bump, user-approved)
- [x] Execute implementation steps sequentially
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status when complete

## Implementation Steps (from d-implementation-plan.md)

Seven sequenced commits as planned, plus one prerequisite:

| Step | Commit | Subject |
|---|---|---|
| pre | `5bb69b0d` | Bump toolchain to go1.27.4 and x/net to v0.60.0 |
| 0 | `c8f67f2e` | Fix use-after-munmap in diff against an index file |
| 1 | `6990d9e2` | Add filesystem alias, CanonicalName and selector guards |
| 2 | `ec964ba1` | Guard Diff against double fs-scan and order its opens |
| 3 | `66a3b29c` | Add parseRefArgs for diff's range and pair forms |
| 4 | `784262d9` | Give diff the scope-marker surface and a right-ref tree |
| 5 | `4d6b6eb7` | Route status through the shared diff path |
| 6 | `2eb61cfb` | Document diff vocabulary and file task 32 follow-ups |

Every commit passed the pre-commit gate (go fmt, go fix, gopls, golangci-lint 0
issues, govulncheck, tests). `go test -race -gcflags=all=-d=checkptr=0 ./pkg/...`
green at step 0.

## Actual Results

### Prerequisite: toolchain bump (`5bb69b0d`)
- **Planned**: none.
- **Actual**: the pre-commit govulncheck gate failed on go1.26.6 stdlib advisories
  (GO-2026-6859, -6809, -6617 …), `golang.org/x/net` v0.47.0, then
  GO-2026-5496 in `go-git/v5` v5.18.0 — none caused by this task. User approved
  bumping to the latest go1.27 (go1.27.4, for its GC improvements). `x/net`
  v0.60.0 needs go 1.26, so the module floor rose 1.25.0 → 1.26.0 (CLAUDE.md,
  README updated); go-git → v5.19.1. govulncheck and golangci-lint were rebuilt
  with go1.27.4 (`~/go/bin`; golangci-lint 2.11.2 → 2.15.0). The newer linter and
  the hook's go1.27 `go fix` produced small rewrites in existing code
  (`slices.Backward`, `atomic.Int64`, `new(expr)`, two test lint fixes), committed
  here per the tool-produced-changes rule.

### Step 0 — use-after-munmap (KD12) (`c8f67f2e`)
- **Planned**: Part 1 memo routing + non-regular guard + fd-sourced Stat; Part 2
  clone at `Diff`'s return; invariant comments; G304 reword.
- **Actual**: as planned. `openFileRef` → `loadIndexShared` + `noopCloser`;
  `O_NONBLOCK` open, fd-based `!IsRegular` reject (closes fd, plain non-ENOENT
  error shared with the pre-open early-out in `loadIndexShared`); `idx.Stat`
  from the fd's fstat at both return sites; `detachResult` clone pass. Retention
  bound + DecRef prohibition on `loadIndexShared`; lifetime invariant +
  `skiplistWrapper.DecRef` hazard on `OpenRef`; `sanitiseLabel`-is-not-a-copy and
  the `scanWriteSink`/`UpdateResult` asymmetry recorded; four stale ownership
  comments corrected; G304 rationale reworded (provenance-based, cites 5.15).
- **Evidence**: on the baseline pkg code the CLI crash test reproduces
  `unexpected fault address … SIGSEGV`, and the FIFO case hangs to the 30s
  timeout; with the clone mutated out, both Part 2 tests fail (provenance names
  every slice; the subprocess child faults). Full baseline capture is
  g-testing-exec's job (TC15).
- **Deviations**: `statForMemo` lost its unused bool return (unparam). The
  outlives-`Close` child builds its own fixture instead of receiving paths via
  env/file: either handoff made gosec's taint analysis raise 20 G703s on
  untouched production code.

### Step 1 — vocabulary and guards (KD1, KD2) (`6990d9e2`)
- **Actual**: `filesystem` alias; `CanonicalName` (alias-only) beside the
  `RefType*` constants; `ResolveIndexSelectors` errors naming a virtual
  selector (checked per selector, so the error names the user's spelling); the
  dead virtual-dedupe branch removed; `confineWriteDest("")` rejected; FR3
  byte-identity test for `../backups/a..b.idx` and `rel.idx`. Manual:
  `dcfhfind main --print` works; `dcfhfind main filesystem` now errors.
- **Deviations**: `CanonicalName` tests live in the new `pkg/filter_run_test.go`
  with the alias tests rather than `diff_test.go`.

### Step 2 — engine guards (KD6, KD7) (`ec964ba1`)
- **Actual**: fs-scan×2 rejected before any open; `rightOpensFirst` implements the
  open-order rule (`os.SameFile` for a `RefTypeFile` right, stat once before
  either open, stat error keeps given order). Tests: double-scan leaves
  `cache.idx`'s inode; `snapshot:bogus` leaves inode + content; hand-written
  sets for `cache`, `cache+main` and the by-path cache (different spelling) with
  the exception branch asserted directly; `diff cache filesystem`; fresh repo
  with `t.Chdir`. Mutation (`rightOpensFirst` always false) fails the bad-right
  test.

### Step 3 — `parseRefArgs` (KD3, KD4) (`66a3b29c`)
- **Actual**: pure, total parser in `cmd/dcfh/diff_args.go`; table tests cover
  every planned case.
- **Deviations**: wired into `diffCmd` in step 4 (it has no caller until the
  scope-marker preamble exists), so the hand verification moved to step 4.

### Step 4 — scope-marker surface and tree source (KD9, KD10) (`784262d9`)
- **Actual**: `cmdDiff` + tree-group allow-list; residual-args message improved;
  root persistent flags rejected in tail segments; `diffCmd` on
  `DisableFlagParsing` + `resolveScopes` + `parseRefArgs` following the Fixed CLI
  Sequence; `openRefSkiplist` (no closer); variadic
  `PostRunTree(ctx, cs, ...TreeOption)` + `WithTreeRef(IndexRef)`; fs-scan →
  cache+main with a nil-ScanRun backstop; `StatusResult.DeletedSizes` (ungated,
  lazy) with the detach pass rebuilding the map and the provenance/subprocess
  tests extended to its keys; diff tree title `left -> right`; negative size
  clamp + saturating `aggregate`; `Long` delegates the grammar to
  `status --help`.
- **Manual**: `status`, bare `diff`, `diff main..filesystem`, `diff main fs-scan`,
  `diff main filesystem` byte-identical bare and under `--name '*.go'`; JSON
  labels identical; `--print … --ignore …` with refs in segment zero works;
  `a..b..c`, refs-after-marker and `diff .. main` fail with clear, ref-naming
  messages.
- **Deviations**:
  1. `runDiffLike` (planned for step 5.11) landed here, since `diffCmd` needed it;
     step 5 moved `status` onto it.
  2. `TestResolveScopes_PersistentFlagInTailSegment` asserted the old silent
     discard that step 4.10 removes; rewritten to assert the rejection. This is
     a **second** modified existing test beyond the one the validation criteria
     allowed — flagged for review.
  3. Wire enforcement point (4.12f) is structural rather than a `wireRepo`
     override: `repoCore.PostRunTree` opens with a nil `ScanRun` and rejects
     fs-scan after mapping, so it never reaches the walker/hasher. Named in a
     `wireRepo` doc comment and pinned by `TestPostRunTree_FsScanRefDoesNotScan`.
  4. Tree tests are in the new `pkg/treeview_ref_test.go`.
  5. Design KD8's claim "existing implementers compile unchanged" is **false**:
     a variadic parameter changes the interface method's signature, so external
     `Repo` implementers must add it. Callers are unchanged. Record correctly in
     the CHANGELOG.

### Step 5 — route convergence (KD5, KD11) (`4d6b6eb7`)
- **Actual**: `status` delegates to `runDiffLike` and keeps its positional
  rejection; `repoCore.Diff` is a thin alias over `DiffRefs`; `VerboseEnter` +
  `CleanStatus` fold into `DiffRefs`; `runStatus` moved verbatim to
  `pkg/status_helpers_test.go` (28 callsites untouched); `DiffRequest.Paths`
  dropped; renderer keyed on parsed refs; `displayLabel`; both human renderers
  sanitise entry paths; `--vs` positive allow-list with a vocabulary error,
  usage and `Long` updated, redundant fallback dropped. Stale comments fixed in
  `scan_context.go`, `diff_test.go`, `repo.go`, `doc.go`.
- **Tests**: five-spelling equivalence bare and filtered; status-hashes-into-cache
  on both routes (new inode + non-empty hashes); exact JSON key sets (no
  `clean_status`, no `deleted_sizes`); canonical labels; `--vs` typo/scan/all/
  `..`-scan/path/empty rejected and the vocabulary accepted; `status a.idx`
  rejected; `diff .. main` names the ref; `--hash-workers=abc`; `DiffRefs` -v
  fold; RemoteHandler op set (5.15).
- **Findings**:
  1. **Override leak confirmed** (5.9): per-call `--hash-workers` persists on a
     reused `Repo` because `ms.config.ApplyOverrides` mutates the handle's config.
     Pinned as observed by `TestDiffRefs_OverridesPersistOnHandle`; backlogged.
  2. **Config-vs-flag precedence (5.10) did not reproduce.** An explicit
     `--hash-workers=7` survives `finaliseRootFlags` on both scope-marker
     commands — apparently because `.dcfh/config` defaults never apply at all
     (`[output] format = json` is ignored even with no flag). Test pins the
     correct precedence; the inert-config defect is backlogged (Medium).
- **Deviations**: `runStatus` carries `//nolint:unparam` (every test passes a nil
  filter; moved verbatim so callsites compile untouched).

### Step 6 — documentation (FR10) (`2eb61cfb`)
- **Actual**: CLAUDE.md, `docs/ARCHITECTURE.md` (incl. the stale `dc.Status`
  references), `status --help`; `diff` and `snapshot status --vs` help were done
  in steps 4–5. Nine BACKLOG items via `backlog-manager` (override leak,
  swallowed override error, inert config defaults, deprecate `DiffRequest`,
  memo/fd retention, OpenRef closer, `LoadIndexFileMmap`, SIGBUS raw terminal,
  `RefTypeScan` containment).
- **Deviations**:
  1. **CHANGELOG deferred to rollout.** This repo writes one CHANGELOG entry per
     task at completion (`## Task N` + `### Status: Complete`); writing it
     mid-task would pre-empt h-/j-. The content is design § Known Behaviour
     Changes 1–9, with item 8 corrected (see step 4 deviation 5).
  2. BACKLOG items the plan listed but this task **fixed** were not filed: tree
     from an arbitrary right ref (KD10, step 4) and sanitising both renderers
     (step 5.9c).
  3. **CleanStatus verdict (6.6)**: kept as advertised library surface —
     `StatusResult` is exported with a `clean_status` tag, `pkg/doc.go` names it,
     and `DiffRefs` -v populates it. It reaches no CLI envelope (pinned).

## Blockers Encountered
- govulncheck gate on stdlib/x-net/go-git advisories — resolved by the
  user-approved toolchain bump (`5bb69b0d`). The first `go get` was denied by the
  permission classifier before approval.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met (subject to g-testing-exec)
- [x] All requirements from b-requirements-plan.md addressed
- [x] All design guidance in c-design-plan.md followed (deviations above)
- [x] No planned work deferred without user approval — **except** the CHANGELOG
      entry (moved to rollout, convention) and the two backlogged defects; flagged
      for the user's review
- [x] If work deferred: follow-up recorded (BACKLOG)

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
- A gosec taint finding can originate in a test file and surface only on
  production lines: env and file reads in a re-exec'd child marked every
  downstream `os` call in the package.
- Two planned "pin the bug" tests split: one bug reproduced (override leak), one
  did not, because a different, deeper defect (inert config defaults) masks it.
  Run the pin before writing its assertion.

## Security Review

**State**: error

error: cap exceeded: 1016 production lines > 500
