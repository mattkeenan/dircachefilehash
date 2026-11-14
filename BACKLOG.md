# Backlog

Open work for dircachefilehash. Managed with the CWF `backlog-manager` helper.

## Task: Phase 1b-2: Fix primitive + dcfhfix restructure

### Task-Type: feature
### Priority: Medium

Phase 1b landed the Filter primitive and moved the find DSL behind
`Repo.Filter`. The symmetric Fix primitive (`Repo.Fix(FixRequest) → FixResult`)
and the dcfhfix migration were deferred.

Why deferred: dcfhfix is analogous to `fsck`. The rest of dcfh trusts the
on-disk format — parse errors are fatal — whereas dcfhfix explicitly assumes
an index may be corrupt and must still make forward progress (bounds-checked
field reads via `pkg/format.SafeEntry`, entry-by-entry validation via
`ValidatedEntry`, backup-stack rollback). Reshaping that around a batch-mode
`FixRequest{commands}` primitive is a different workflow from the Diff/
Apply/Filter path and warrants its own design pass.

Why medium, not high: given dcfh's scan speed, the pragmatic recovery in
most situations is `rm -rf .dcfh && dcfh init . && dcfh update` (or `dcfh
status` for a dry view). That short-circuits the need for targeted repair
in the common case. `dcfhfix` remains useful for forensic/audit scenarios
where the index is the evidence and reinitialising would destroy state,
but that's a narrower use case than daily operation.

Scope when picked up:
- Define `FixRequest{IndexSelector, Commands, DryRun, Backup}` and
  `FixResult{RepairsApplied, EntriesDiscarded, BackupID}` as batch-mode
  encodings of the current interactive subcommands (header show/edit,
  entry show/edit/append/remove/resort, fixes list/pop/discard/clear).
- Move the fsck-shape helpers (`ValidatedEntry`,
  `processEntriesWithWorkflow`, backup stack) from cmd/dcfhfix into
  pkg/ so the Repo implementation can drive them. (The bounds-checked
  accessor is already done — Task 3.1 moved it to `pkg/format.SafeEntry`.)
- Add `Repo.Fix` to the interface; `localRepo.Fix` delegates to the
  moved helpers. Interactive dcfhfix subcommands translate CLI input
  into one or more `FixRequest` batches.
- Two operating modes, mirroring the historical evolution of `fsck`:
  per-entry interactive (ask once per change, the legacy default) and
  auto-fix (apply all safe repairs in one shot). Auto-fix is safe by
  default *because* the entry below makes `dcfhfix` write to a new
  index file rather than overwriting — there is no in-place mutation
  to roll back, so "auto" doesn't carry the historical risk it had
  with on-disk filesystems.
- Land the v0.7 recovery write path here too. Rebuilding `main.idx`
  from whatever combination of `main.idx` / `cache.idx` /
  timestamped-cache files is readable is conceptually a Fix batch
  with a multi-source `IndexSelector`. The orchestration shell in
  `pkg/recovery.go` was deleted in the ARCHITECTURE-IMPROVEMENTS
  item #4 cleanup; the validation/processor and snapshot helpers
  that survived are reusable from this work.
- Preserve existing dcfhfix tests (main_test.go, options_test.go).

Dependency: none blocking — Phase 2 (audit mode) does not need Fix since
the remote host holds no dcfh state to repair.

## Task: Implement dry-run mode for `dcfh update`

### Task-Type: feature
### Priority: Medium

The global `--dry-run` flag is honoured by `snapshot` and `dupes` but `cmd/dcfh/update.go` has no dry-run plumbing. Wiring `update` to preview effects without writing would close the consistency gap.

## Task: Add progress reporting for long-running operations

### Task-Type: feature
### Priority: Medium

Long scans/updates currently appear silent — no spinner, no entries-processed counter, no ETA. Progress reporting would improve UX on large trees.

## Task: Handle edge cases in ignore pattern matching

### Task-Type: bugfix
### Priority: Medium

`pkg/ignore_test.go` covers only basic transitions, deindex, and suppress; no negation (`!`), directory-only (trailing `/`), or symlink-target coverage. Likely fixes follow once the gaps are exercised.

## Task: Implement coloured output for better readability

### Task-Type: feature
### Priority: Medium

Status output (modified/added/deleted) and diagnostics would benefit from terminal colour, gated on TTY detection. No `isatty`/`IsTerminal` check exists today.

## Task: Add `dcfh config validate` subcommand

### Task-Type: feature
### Priority: Medium

`cmd/dcfh/config.go` exposes `get`/`set`/`--list` but no `validate`. The validators in `pkg/config.go` exist; surfacing them as a subcommand lets users check `.dcfh/config` without running a full operation.

## Task: Clean up stale scan temp files at startup

### Task-Type: feature
### Priority: Low

`scan-*.idx` files left behind by SIGINT or unexpected exit are not swept on startup — `pkg/recovery.go` only cleans up after a recovery run, and `pkg/filter_run.go` globs scan files only inside filter operations. A startup sweep of stale temp files is overdue.

## Task: Add metrics collection for performance monitoring

### Task-Type: feature
### Priority: Low

No prometheus/expvar/metrics hooks exist anywhere. Optional metrics (timings, throughput, lock contention) would aid both library consumers and our own benchmarking work.

## Task: Test on additional Unix variants

### Task-Type: chore
### Priority: Low

`.github/workflows/ci.yml` runs only on `ubuntu-latest`. Portability claims need exercising on at least one BSD and macOS.

## Task: Test with various Go versions

### Task-Type: chore
### Priority: Low

CI now resolves the toolchain from `go-version-file: go.mod` (single version, no matrix) after Task 19. A Go-version matrix across supported versions would catch toolchain-specific issues earlier. See also the consolidated CI-enhancements item below.

## Task: Fix stale 'see CHANGELOG' reference in pkg/ignore.go

### Task-Type: chore
### Priority: Low
### Identified in: Task 1 retrospective (j-retrospective.md)

`pkg/ignore.go:106` prints "dcfh now uses gitignore syntax — see CHANGELOG." The
referenced gitignore-syntax note is in neither the current `CHANGELOG.md` nor the
archived `docs/changelog-old.md` (confirmed by grep during Task 1). Pre-existing
staleness — left untouched in Task 1 to keep that docs-conformance chore free of any
Go change. Either repoint the message at concrete docs or drop the "see CHANGELOG"
clause.

## Task: Configure security.review.test-paths to exclude upstream-shipped CWF directories

### Task-Type: chore
### Priority: Low
### Status: Follow-up from Task 5
### Identified in: Task 5 retrospective (j-retrospective.md)

The exec-phase security-review changeset helper (T168 in CWF v1.1.168) caps the review at 500 production-weighted lines, where "production" means added+deleted lines outside any `security.review.test-paths` glob in `cwf-project.json`. This repo currently declares no `test-paths` patterns, so every line counts as production — including upstream-shipped CWF content laid down by `cwf-manage update`. Task 5's f-exec and g-exec both recorded `error: cap exceeded: 1632 production lines > 500` for this reason, even though the actually-new-in-task surface was tiny (settings.json hook entries + .cwf/version + workflow MD). **Task 9 (v1.1.169→v1.1.177 upgrade) is a second data point** — f-exec `1759` / g-exec `1906` production lines, an even-purer case where the *only* consumer-authored surface was `.cwf/version` + the task's own workflow MD.

**Caveat surfaced by Task 9 (weigh before implementing):** the (renamed) `security.review.max-lines-exclude-paths` only discounts paths from the *cap count* — the **full changeset is always emitted to the subagent regardless of the cap**. So adding `.cwf/**` et al. to the exclude list would, for a *pure* CWF-upgrade task, flip its disposition from "cap exceeded → error → subagent skipped" to "cap not reached → subagent **invoked on the entire vendored delta**" (reviewing all of upstream's source change). For a pure upgrade the current error/skip outcome — backed by the deterministic `cwf-manage validate` (sha256 + perms) integrity gate — may be preferable to spending a subagent pass on upstream-vetted code. The config fix is best-aimed at *mixed* tasks where CWF laydown is incidental to consumer-authored work; the two cases deserve separate consideration.

**Task 14 (v1.1.177→v1.1.183 upgrade) empirically confirms the caveat.** This repo *already* lists `implementation-guide/**` in `max-lines-exclude-paths`, yet both exec phases still tripped the cap (1302 / 1305 production lines) on the vendored `.cwf/` delta alone. The user chose to raise the cap once per phase (`--max-lines=5000`, no persistent config) and let the `cwf-security-reviewer-changeset` subagent review the full delta — outcome `no findings` both phases, at ~95–100k subagent tokens each. So the Task-9 prediction is now observed fact: excluding `.cwf/**` would route every CWF self-upgrade through a full subagent pass over upstream-vetted code at real token cost. Decision still pending: for *pure* upgrades the cheap deterministic `cwf-manage validate` gate may be preferable; reserve the exclude for *mixed* tasks.

**Task 29 (v1.1.189→v1.1.201 upgrade) is the fourth data point.** Both exec phases exited 2 (`1384 production lines > 500`) on the relaid `.cwf/**` delta — consistent with Tasks 5/9/14. Handling differed from Task 14: rather than raise the cap and spend a full subagent pass on upstream-vetted code, Task 29 built a **55-line inter-repo-only changeset** (`.claude/settings.json` + `.gitignore` + `CLAUDE.md`) and reviewed *that* with `cwf-security-reviewer-changeset` → `no findings`, recording the mechanical exit-2 verbatim alongside the scoped verdict. This is the cheapest defensible option for a *pure* upgrade (it reviews exactly the consumer-authored surface) and reinforces the standing decision: reserve any `.cwf/**` exclude for *mixed* tasks; pure upgrades are better served by the scoped review + the deterministic `cwf-manage validate` integrity gate than by routing the whole vendored delta through a subagent.

Scope when picked up:
- Add `security.review.test-paths` to `implementation-guide/cwf-project.json` covering upstream-shipped CWF directories (candidate patterns: `.cwf/**`, `.cwf-skills/**`, `.cwf-rules/**`, `.cwf-agents/**`, `.claude/skills/**`, `.claude/agents/**`).
- Verify the cap measures only consumer-authored code by re-running `security-review-changeset --max-lines=500` against a CWF-upgrade-shaped changeset.
- Document the conscious decision that consumer overrides under `.claude/` (if any) are reviewed only when they sit *outside* these prefixes.

Rationale: the cap is a useful gate for consumer-authored code, but tripping it on upstream-vetted laydown content is noise that masks signal. The fix is configuration, not code.

Identified in: Task 5 retrospective.

## Task: Remove stale tracked root debris cache.idx and cache-2.idx

### Task-Type: chore
### Priority: Low
### Status: Follow-up from Task 3
### Identified in: Task 3 retrospective (j-retrospective.md)

Two stale index files are tracked at the repository root: `./cache.idx` and `./cache-2.idx`
(13 MB each, dated 2025-07). They are an unloadable legacy `cache.idx` and a `convert-index-v1-to-v2`
conversion-tool artefact — both superseded by the byte-exact goldens under `pkg/format/testdata/`.
They are not referenced by any test or tool and bloat every checkout.

Scope: `git rm cache.idx cache-2.idx` and confirm no code path references them (grep), then verify the
full suite still passes.

Identified in: Task 3 retrospective (j-retrospective.md); first flagged in subtask 3.3's e-testing-plan
robustness review and deferred.

## Task: dcfhfix: .pre-fix-* sibling retention/GC

### Task-Type: feature
### Priority: Low
### Status: Follow-up from Task 8
### Identified in: Task 8 retrospective (j-retrospective.md)

`dcfhfix` now preserves the pre-repair index at a `<index>.pre-fix-<UTC>`
sibling on every default-path repair (task 8). There is no automatic pruning,
so repeated repairs against the same index accumulate `.pre-fix-*` files next to
it. Operators currently prune them by hand.

Scope: add an optional cleanup/retention subcommand mirroring the existing
`fixes` stack (e.g. keep-newest-N, or age-based), so preserved siblings can be
garbage-collected without manual `rm`. Low priority — only worth doing if the
accumulation becomes a real annoyance in practice.

## Task: Fault-injection seam for dcfhfix preserveOriginal

### Task-Type: chore
### Priority: Low
### Status: Follow-up from Task 8
### Identified in: Task 8 retrospective (j-retrospective.md)

`preserveOriginal` in `cmd/dcfhfix/promote.go` is 75.8% covered; the residual
uncovered lines are the `Sync`/`Close`/`Lstat`-error defensive branches, which
need a fault-injection seam to exercise. The copy-error branch is already
covered.

Scope: introduce a small injectable failure seam (interface or test hook) so the
Sync/Close/Lstat error paths can be driven from a unit test, lifting
`preserveOriginal` to 100%. Low priority — these are defensive branches with no
known live trigger.

## Task: Wide-rune (CJK) column width in interactive-tree viewer

### Task-Type: bugfix
### Priority: Low
### Identified in: task 11

The tcell viewer (cmd/dcfh/internal/tui) treats every rune as one display column in drawText/truncation. Wide runes (CJK, some emoji) therefore under-count width and can misalign or overlap the size column / stats-pane divider. Cosmetic only — the sanitiser already guarantees no escape bytes reach the terminal. Fix: account for rune width (tcell vendors rivo/uniseg) in drawText and the rune-aware truncation.

## Task: CI enhancements deferred in Task 19 (coverage, caching, actionlint)

### Task-Type: chore
### Priority: Low
### Identified in: Task 19 retrospective (j-retrospective.md)

Task 19 scoped strictly to "make the existing two CI jobs pass on the cleaned
v0.7 tree" and deliberately deferred all CI feature additions. Candidate
enhancements, none load-bearing for correctness:
- **Coverage upload** — emit `go test -coverprofile` and publish (e.g. Codecov or
  a job-summary artefact).
- **Module/build caching** — `actions/setup-go@v5` cache or an explicit
  `actions/cache` keyed on `go.sum` to cut CI wall-clock.
- **Local `actionlint`** — add to the toolchain (and optionally the pre-commit
  gate) so GitHub-Actions syntax errors (like the `golangci-lint-action` `version`
  input rejecting a `v2.x` wildcard, caught by plan review in Task 19) surface
  before a PR run rather than on GitHub.

Related: the Go-version-matrix item above ("Test with various Go versions") is the
matrix half of the same theme; fold together if picked up. Scope is
`.github/workflows/` + toolchain only — no Go change.

## Task: Reconcile ValidateIndexHeader checksum with production writer

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 23 retrospective (j-retrospective.md), deviation D1

The repair/dcfhfind path validator validateHeaderChecksum (via ValidateIndexHeader) diverges from the production verifyHeaderChecksum: a normally-promoted main.idx fails ValidateIndexHeader even though it loads cleanly via loadIndexFromFileWithTracking. Reconcile the two so the repair and dcfhfind paths can validate a normally-written index. Surfaced when Task 23 had to switch its "loads clean" test oracle off ValidateIndexHeader onto the production loader.

## Task: Retire stale skipped pkg/shutdown_test.go

### Task-Type: chore
### Priority: Low
### Identified in: Task 23 retrospective (j-retrospective.md), Risk-3 deferral

pkg/shutdown_test.go is skipped pending pipeline migration and is structurally stale against the v0.7 channel pipeline. Task 23 wrote a fresh focused cancellation test (TC-9 in scan_edge_cases_test.go) rather than un-skipping it, so the v0.7 mid-scan-cancel invariant is now covered. Remove the obsolete skipped test.

## Task: Fix non-conformant Task 14 (round 2) CHANGELOG heading

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 23 retrospective (j-retrospective.md), backlog-manager validate --all

The CHANGELOG entry "## Task 14 (round 2): Upgrade CWF subtree to v1.1.185" violates the heading grammar ^## Task N: (Backlog.pm parser regex requires a colon immediately after the digits). The (round 2) parenthetical means the heading is not recognised as an entry boundary, so the preceding entry Notable subsection bleeds in and backlog-manager validate --all reports CHANGELOG-003 (subsections out of order) against that entry Changes line. Pre-existing on HEAD; the lighter cwf-manage validate used by the checkpoint hook does not catch it. Two entries currently share Task number 14 (the v1.1.183 round and this v1.1.185 round 2), so the fix needs a disambiguation the grammar accepts.

## Task: Audit recover()-and-swallow sites for latently-dead logic

### Task-Type: discovery
### Priority: Low
### Status: Follow-up from Task 24
### Identified in: Task 24 retrospective (j-retrospective.md)

Task 24 found that ValidateEntry wrapped its body in a deferred recover() that discards the panic value (`_ = r`), silently converting validateLayout's always-panic into an always-nil pass — the validator had been dead for an unknown period. Other recover-and-swallow sites may hide similarly dead logic. Scope: grep for `recover()` blocks that drop the recovered value without re-surfacing it as an error/log, audit whether the protected body can panic on normal input, and add a test (or remove the dead guard) where one does. Low priority — investigative.

## Task: Reject "## Task N (...):" CHANGELOG headings at write time

### Task-Type: chore
### Priority: Low
### Identified in: Task 25 retrospective (j-retrospective.md)

The CHANGELOG entry regex (CWF/Backlog.pm) requires the colon immediately after the task digits; a parenthetical between the number and the colon (e.g. "## Task 14 (round 2):") silently fails to parse and is absorbed into the preceding entry, surfacing only as a downstream CHANGELOG-003 one entry later. Task 25 fixed one instance by hand. Add a backlog-manager check (or lint rule) that rejects "## Task N (...):" headings at write time so the trap cannot recur. Low priority — the validator already catches the downstream symptom; this would catch the cause at the source and give a clearer error.

## Task: Walk-phase lstat-ENOENT race test for the scan walker

### Task-Type: chore
### Priority: Low
### Identified in: Task 27 retrospective (j-retrospective.md)

Task 27 covered the discovery→hash boundary races (grow/shrink/file→dir) via the existing `hashPreReadHook` seam, but the earlier readdir→lstat mid-walk race in `statAndFilter` (`pkg/scan.go:224`) has no test because there is no seam: `io_seam.go` exposes only `fsRename`/`fsOpenFile`/`fsSync`/`hashPreReadHook`, not lstat. Testing the case where a path is returned by readdir but disappears (ENOENT) before `os.Lstat` deterministically needs a small production walk-phase hook mirroring `hashPreReadHook`. The current handling (silent skip) is arguably correct and low-risk, which is why Task 27 deferred this rather than add production surface for one narrow test. Take it only if the minimal seam is justified.

## Task: dcfhfix: implement Manual (interactive) fix mode

### Task-Type: feature
### Priority: Low
### Identified in: Task 28.2 retrospective (j-retrospective.md)

RunFix currently returns ErrManualModeUnimplemented for FixMode == Manual (deferred in 28.2). Implement per-entry interactive prompting (ask once per change, the legacy fsck default) atop the existing collect/write split in pkg/fix_run.go. Auto-fix and dry-run already work; Manual is the remaining mode. Pick up when there is a concrete user need — the typed error is a clean placeholder until then.

## Task: dcfhfix: widen backup filename timestamp to sub-second granularity

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 28.2 retrospective (j-retrospective.md)

Backup stack filenames are second-granularity (<unix>-<YYYYMMDDTHHMMSS>.idx), so two edits to the same index within the same wall-clock second collide into a single stack entry rather than stacking. Pre-existing (predates 28.2); surfaced by TestRunFix_FixesDiscardAndClear. Acceptable today. If sub-second backup stacking is ever required, widen the filename timestamp (e.g. append a monotonic counter or nanoseconds) in pkg/fix_backup.go. Low priority — the common recovery path is rm -rf .dcfh && dcfh init.

## Task: dcfhfix: suppress misleading "original is NOT preserved" warning on the recovery-rebuild path

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 28.3 retrospective (j-retrospective.md)

PromoteRepairedIndex prints a hardcoded "original is NOT preserved" warning to stderr even when the recovery-rebuild op took a pre-recovery snapshot that did preserve the original (the write uses EditInPlace+Force). Harmless but misleading on the recovery path. Refine the message to reflect the snapshot, or suppress it when a snapshot exists. Library-only; no behaviour change beyond the message. See pkg/fix_recovery.go runRecoveryRebuild + PromoteRepairedIndex.

## Task: Refresh stale dcfhfix example syntax in CLAUDE.md

### Task-Type: chore
### Priority: Low
### Identified in: Task 28 retrospective (j-retrospective.md)

CLAUDE.md still documents the pre-28.2 dcfhfix surface (scan/header example syntax). The shipped surface is the header|entry|fixes families. Update the examples to match dcfhfix --help. Doc-only; surfaced at the Task 28 parent integration smoke test.

## Task: Refine PromoteRepairedIndex stderr message for snapshot-backed recovery

### Task-Type: chore
### Priority: Very Low
### Identified in: Task 28 retrospective (j-retrospective.md)

runRecoveryRebuild writes with EditInPlace/Force, so PromoteRepairedIndex prints a hardcoded "original is NOT preserved" stderr line even though the pre-recovery snapshot did preserve the original. Cosmetic message refinement for the library-only recovery path; no correctness impact (28.3 LD).

## Task: Implement manual interactive fsck mode (currently ErrManualModeUnimplemented)

### Task-Type: feature
### Priority: Low
### Identified in: Task 28 retrospective (j-retrospective.md)

The per-entry interactive fsck mode is deferred by design: RunFix returns the typed ErrManualModeUnimplemented fail-closed (no write) when FixMode==Manual. Implement it as a FixRequest mode if user demand warrants. Auto-fix mode is fully shipped.

## Task: Chunked index writes with fsync barriers

### Task-Type: feature
### Priority: Medium
### Identified in: live incident triage 2026-06-21

Add a config knob that caps the volume of dirty data written between `fdatasync` barriers when writing an index file, so a budget/DRAM-less drive is fed metered commits instead of one oversized burst.

**Problem**: `TempIndexWriter` accumulates the whole index (e.g. a ~181 MB `cache.idx` from `dcfh status`) and issues a single `fsSync` at `Close` before the atomic rename (`pkg/temp_index_writer.go:205`). On a DRAM-less SSD that one commit is a thundering herd the controller cannot absorb; on btrfs it lands as one transaction/log commit. Observed 2026-06-21 on an SPCC SATA SSD: `btrfs-transacti` parked in `wbt_wait` (block-layer writeback throttle) under `btrfs_submit_dev_bio`, with the whole box's fsync traffic (sqlite, grafana, thunderbird, plus dcfh) serialised behind it past the 120 s `hung_task` threshold. SMART clean — write-latency, not media failure.

**Knob** (`[performance]` config + flag), approx bytes between fsync barriers:
- `-1` = current behaviour: no intermediate sync, single `fsSync` at `Close` (default).
- `X` (> 0) = `fdatasync` the temp fd every ~X bytes during the write. Boundary lands on whole-entry/whole-batch granularity.
- `0` = sync after each `writev` batch (gentlest).

**Active ingredient is the fsync barrier, not the writev granularity.** Smaller `writev` calls alone change nothing — same dirty pages, same single commit. The barrier is what (a) bounds the peak dirty set so the drive never gets the full burst, (b) bounds the worst-case single-commit duration — the difference between a multi-second D-state and a multi-minute one, which is what trips `hung_task` — and (c) self-paces the whole pipeline: while the writer fsyncs a chunk, the bounded channels stall the hash workers, rate-limiting the operation to what the drive sustains.

**Compatible with the atomic-rename design**: intermediate `fdatasync` hits the *temp* file (not yet live); the final `fsSync` at `Close` still provides whole-file durability before the rename, so crash-safety is unchanged. Implementation: thread a byte counter through `runWriteStage` / `WriteSerialised`, `fdatasync(fd)` when it crosses X.

**Scope — best with the hand we're dealt, not a free lunch**:
- Does NOT break btrfs's "fsync commits the world" coupling — each barrier is still a transaction commit that can drag in other apps' dirty metadata (trades one big stall for several smaller ones). That coupling is owned by the operator via FS/mount choice (`data=ordered`, btrfs log/commit, `discard=async`).
- Cannot rescue a genuinely wedged bio — owned by the operator via drive choice. The knob just stops dcfh from being the straw.
- Trades throughput for burst-politeness; pairs with `ionice -c3 dcfh ...` and the task-30 graceful-interrupt work (shorter D-state windows → ^C lands sooner).

**Kernel note (verified)**: the durability unit on Linux is the *file* (`fsync`/`fdatasync`); there is no safe per-page durable sync (`sync_file_range` writes no metadata, doesn't flush write caches, documented-dangerous on CoW/btrfs). So intermediate barriers must be real `fdatasync`, and the residual stall is filesystem-transaction-granularity with no userspace I/O-isolation lever on btrfs.

**Priority**: Medium. **Source**: live incident triage 2026-06-21.

## Task: Consolidate three duplicate byte-size formatters into one

### Task-Type: chore
### Priority: Low
### Identified in: Task 31 (kB fix)

Three near-identical byte-size formatters exist: FormatHumanSize (pkg/human_size.go, canonical, exported), formatFileSize (cmd/dcfh/common.go), and formatSize (pkg/snapshot.go). formatFileSize and formatSize are byte-identical; both re-implement FormatHumanSize. This duplication let the KB->kB bug (task 31) hide in two copies after the third was noticed. Fold both private copies into FormatHumanSize and repoint their ~11 call sites, deleting the duplicates.

NOT a no-op: the two private copies use a divide-loop while FormatHumanSize uses bits.Len64. Verify output parity across the 1024-boundary (e.g. 1023/1024/1048575/1048576) BEFORE collapsing, since the two algorithms can differ at power-of-1024 edges.

## Task: Repo handle leaks per-call config overrides

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

DiffRefs applies Options via ms.config.ApplyOverrides, which mutates the handle's config, so a per-call --hash-workers persists into later Diff/DiffRefs/Apply calls on the same Repo. runStatus used a throwaway ScanRun and did not leak; routing Diff through DiffRefs extends the pre-existing DiffRefs behaviour to it. Irrelevant to the one-shot CLI, real for library callers. Pinned by pkg TestDiffRefs_OverridesPersistOnHandle (flip its final assertion when fixed).

## Task: Propagate applyConfigOverrides error from DiffRefs

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

DiffRefs discards the applyConfigOverrides error (`_ = r.applyConfigOverrides(flags)`), so an out-of-range Options.HashWorkers or IndexLockTimeout is silently ignored. Since task 32 the blast radius is two commands (status and diff) plus snapshot status and library callers. argv junk such as --hash-workers=abc is still caught by pflag. Do not pin --hash-workers=0 in a test: the swallowed override can send 0 workers into newHashPool and hang.

## Task: Config defaults from .dcfh/config appear inert in the CLI

### Task-Type: bugfix
### Priority: Medium
### Identified in: Task 32 (unify status onto the generic diff engine)

Observed in task 32: `dcfh config output.format json` then `dcfh status` still prints human output, and [performance] hash_workers never overrides the flag default. applyViperDefaults likely returns early because viper.ReadInConfig fails on the repo config (unconfirmed). When fixed, note that on DisableFlagParsing commands cobra never marks segment-zero flags Changed, so the Changed() guard cannot protect an explicit flag; cmd TestExplicitHashWorkersBeatsConfigOnScopeMarkerCommands pins the required precedence.

## Task: Deprecate DiffRequest in favour of DiffRefsRequest

### Task-Type: chore
### Priority: Very Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Since task 32 repoCore.Diff is a thin alias over DiffRefs with the default (main, fs-scan) pair; DiffRequest is advertised-surface-only (pkg/doc.go, example_repo_test). Decide whether to deprecate it. The unused DiffRequest.Paths field was dropped in task 32.

## Task: Bound memo/fd retention for long-lived library consumers

### Task-Type: feature
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Task 32 routes arbitrary .idx refs through loadIndexShared. Each retained set is a mapping, a Refs slice and an fd; loadedIndices holds one per path spelling, orphanIndices adds one per stat change, neither drains before Close. The fd is the ceiling: exhaustion surfaces as EMFILE process-wide. Bounded by argv for the one-shot CLI; a long-lived library consumer running many DiffRefs over distinct files accumulates. Related: "Consider MADV_COLD for retained read-only index mappings".

## Task: OpenRef closer return is advertised-surface-only

### Task-Type: chore
### Priority: Very Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Since task 32 every OpenRef arm returns noopCloser (the memo owns every mapping until Close). The closer stays in the exported signature for compatibility. Decide whether to drop it in a future API revision.

## Task: LoadIndexFileMmap is exported with no in-tree callers

### Task-Type: chore
### Priority: Very Low
### Identified in: Task 32 (unify status onto the generic diff engine)

pkg/binary_entry_index_file_mmap.go LoadIndexFileMmap is the only non-memo caller of loadIndexFromFileWithTracking, whose contract is now memo-only (task 32). It has zero in-tree callers; remove or document it. Made visible by task 32, not created by it.

## Task: SIGBUS on in-place-truncated .idx leaves the TUI terminal raw

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Accepted residual from task 32 (design 7a(b)): a mapped .idx truncated in place faults with SIGBUS on the next read; the fault is fatal and skips defers, so under --interactive-tree tcell Fini never runs and the terminal stays in raw/alt-screen mode (`reset` recovers). dcfh replaces main/cache only by rename (createEmptyIndex truncates only after a not-exists stat); an external in-place cp is the trigger. Candidate remedy to evaluate: debug.SetPanicOnFault on the goroutine(s) that dereference mapped entries during the session, so Fini runs.

## Task: RefTypeScan selector can resolve outside MetaDir

### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

resolveOneSelector builds RefTypeScan via filepath.Join(metaDir, sel); Join cleans "..", so scan-x/../../../tmp/scan-y.idx passes the base-name re-check yet points outside MetaDir (pkg/filter_run.go). Argv-scoped, so low impact, but since task 32 RefTypeScan is a memoised arbitrary-path open and the resolved type crosses Repo via WithTreeRef. snapshot status --vs now uses a positive allow-list, but dcfhfind is still affected. One condition (filepath.Dir(joined) != metaDir) fixes it, or record explicitly that RefTypeScan carries no containment guarantee.

## Task: Global --meta-dir ignored by update, status, diff and dupes

### Task-Type: bugfix
### Priority: Very High
### Identified in: Task 33

`update`, `status`, `diff` and `dupes` set `DisableFlagParsing: true`, so a global `--meta-dir` given before the subcommand (`dcfh --meta-dir X.dcfh update`) is never applied: `findDcfhRepo()` falls back to `DiscoverRepository(cwd)`. The command then reads and **writes** whichever `.dcfh` the cwd discovers. From a cwd outside any repo it fails with "not a dcfh repository".

Reproduced on v0.13.32 (Task 33). An external copy at `X.dcfh` stayed unchanged, while the cwd repo's `main.idx` was replaced and its `cache.idx` consumed. `status` writes `cache.idx`, so it has the same write hazard.

Workaround until fixed: run from inside the external `*.dcfh` dir. `DiscoverRepository` resolves a `*.dcfh` cwd via `ResolveRepository`, which honours `[repository] root`.

Fix: apply the global persistent flags (at least `--meta-dir`) before the subcommand's manual arg parsing, or have `resolveScopes` consume them. Add a CLI test that runs `dcfh --meta-dir <ext> update|status` from a cwd inside a *different* repo and asserts that only `<ext>` changes.

## Task: Stats() after update reloads the new index

### Task-Type: bugfix
### Priority: High
### Identified in: Task 33

After the pipeline renames the new `main.idx` into place, `repo_local.go` calls `ms.Stats()`, which does `LoadMainIndex()`. That maps the new index, verifies its checksum (touching every page) and builds a full skiplist, only to count non-deleted entries and sum `FileSize`.

Measured in Task 33 on 2.25M entries (`main.idx` ≈ 570 MB), v0.13.32:
- **Fresh update**: the walk/hash pipeline runs at about 25 MB RSS. The entire 1.19 GB peak (2.2× index size) is `Stats()`: the new mapping (1.0×) plus a skiplist (≈0.85×, about 0.5 GB heap).
- **Incremental (10% changed)**: peak 2.34 GB (4.2×) against a pre-`Stats` plateau of about 1.65–1.72 GB. At the peak, both the old (deleted) and new mappings are resident (2.0×), with the new skiplist on top of about 0.7 GB of freed-but-unreleased heap.
- **Real home dir (2.31M entries)**: peak 2.43 GB against a 1.72 GB plateau.

Fix (S, low risk): accumulate count and total size in the write stage (`runWriteStage` already sees every retired entry), or read the entry count from the header and the size from the writer. Never reload the index just written. Expected saving: about 0.6–0.7 GB (≈27–30%) on incremental runs and about 98% of the fresh-run peak.

## Task: Release or drop-behind retained read-only index mappings

### Task-Type: feature
### Priority: Medium
### Identified in: Task 33

Supersedes "Consider MADV_COLD for retained read-only index mappings" (Task 32 planning), now that Task 33 has profiling evidence.

Read-only index mappings (`unix.Mmap(..., PROT_READ, MAP_PRIVATE)`, `pkg/index.go` `loadIndexFromFileWithTracking`) are retained by the `loadIndexShared` memo until `MetaStore.Close`. Checksum verification reads the whole file, so the mapping is fully resident from load onwards.

Measured in Task 33 (2.25M entries):
- The old `main.idx` mapping is 1.0× index size for the whole run (570 MB of the 1.65–1.72 GB incremental plateau).
- At the incremental peak, the old `main.idx (deleted)` and the new `main.idx` are both resident (2.0×, 1.09 GB). The new one comes from `Stats()`, see "Stats() after update reloads the new index".

Clean file-backed pages are reclaimable under cgroup pressure, so they don't cause an OOM, but they do inflate RSS and `memory.peak`, which is what users and monitoring see.

Options, by effect on RSS:
- `MADV_COLD` only moves pages to the inactive LRU; without pressure, RSS is unchanged. Low value, as the original entry suspected.
- `MADV_DONTNEED` drops the pages from RSS immediately. On an unmodified `MAP_PRIVATE` file mapping this is **correctness-safe**: the next access refaults the same bytes from the page cache (a minor fault, or a major one only if the page has since been evicted). The file is immutable while mapped; replacement is by rename, so the old inode persists. No proof that "no live ref points into it" is needed; the cost is refault performance only. The earlier "do NOT use DONTNEED" note overstated this.
- Apply it after checksum verification and parsing, then as a drop-behind window behind the in-order merge cursor (compare walks entries in file order), so residency stays at a small window instead of 1.0×.
- After the rename, release the old main mapping (munmap via the memo, or `DONTNEED`) instead of holding it until `Close`.

Expected saving: up to 1.0× index size during the run, and 1.0× at the post-rename peak (redundant if `Stats()` stops reloading). Size: M.

`Refs []binaryEntryRef` (16 B/entry) measured at 41–44 MB (0.07×) per loaded index. That is real but under 5% of peak, so low priority on its own.

## Task: Return freed heap to the OS between update phases

### Task-Type: feature
### Priority: Low
### Identified in: Task 33

The Go heap retained but idle (`HeapIdle − HeapReleased`) measured 0.6–0.75 GB (1.1–1.3× `main.idx`) at the incremental peak in Task 33 (2.25M entries). It is freed comparison-side skiplist and pipeline garbage that the background scavenger has not yet returned to the OS when `Stats()` allocates again. With `GOGC=50`, kernel max RSS fell from 2340 to 2033 MiB (−13%, ≈0.54× index size).

Options (S):
- `debug.FreeOSMemory()` at phase boundaries (after the pipeline, before any post-write work).
- A default soft limit via `debug.SetMemoryLimit` derived from index size, overridable by `GOMEMLIMIT`.

Re-measure after "Stats() after update reloads the new index" lands, because most of the idle heap overlaps with that spike.

## Task: Zero-copy skiplist keys for mmap-backed entries

### Task-Type: feature
### Priority: Low
### Identified in: Task 33

`NewSkiplistWrapper`'s key extractor copies every `RelativePath()` onto the heap (`string([]byte(path))`), commenting "to avoid mremap invalidation". mremap-grown scan indices were removed in v0.7. Measured in Task 33: 250 MB of heap for 2.25M entries (≈111 B/entry, 0.44× `main.idx`) per skiplist built from a loaded index.

Demoted to Low. "Sorted-slice iterator instead of skiplist for read-only loaded indices" removes the skiplist, and with it these keys, from the update/status path, so this only matters for the remaining (mutable or random-access) skiplist users.

Not safe as a drop-in `unsafe.String` over the mapping:
- **Lifetime.** Go strings escape easily (map keys, collector path lists, errors, JSON, logs). A key that outlives the `munmap` (memo `Close`, orphan release, or releasing the old mapping after a rename) faults in non-Go memory, which is a fatal runtime error. This also conflicts with unmapping early. `MADV_DONTNEED` is fine, because the mapping remains.
- **In-place file changes.** dcfh never writes a loaded index in place (rename replacement; `dcfhfix` uses `O_EXCL`), but external writers can (`cp` over the same inode, NFS). Linux `MAP_PRIVATE` pages that are not yet copied-on-write show those writes. Entry data is already read zero-copy today, so it is already exposed. The heap key copy is what keeps the skiplist's *ordering* self-consistent; zero-copy keys would mutate inside a sorted structure, giving silent misbehaviour rather than odd entry data.

If ever pursued: store keys as an (offset, length) pair with a comparator that reads the mapping, so keys never become escapable Go strings, and copy only explicitly at API boundaries.

## Task: Sorted-slice iterator instead of skiplist for read-only loaded indices

### Task-Type: feature
### Priority: Medium
### Identified in: Task 33

A loaded `main.idx` is already sorted by path and already parsed into `Refs []binaryEntryRef`, yet `buildSkiplistFromRefs` inserts every ref into a skiplist. Each insert costs a node (≈80 B) plus a forward array and a heap key copy, and allocates a garbage `update` slice.

Measured in Task 33 (2.25M entries): 208–219 MB of node heap (≈0.38× `main.idx`) plus 250 MB of key copies (0.44×). `Insert` accounts for about 0.5–0.8 GB of cumulative allocation per run, which drives GC headroom.

**Rule: a sorted-ref view is used only when the consumer is read-only for its whole lifetime.** If there is any possibility of a write to the list, use the skiplist. A sorted slice must never take inserts or deletes:
- a single insert into 2.25M refs is about an 18 MB memmove (~1–2 ms), against ~µs for a skiplist;
- 76k inserts (the test bed's adds) take about 2 min;
- built entirely by inserts it is O(n²).

Batched rebuilds are excluded too.

**Design (Hwang-Lin code unchanged).** `hwangLin()` already consumes only `BinaryEntryIterator` (`pkg/iterator.go`), implemented today by the skiplist and filesystem-scan iterators. Add:
- `SortedRefsIterator`: a read-only, immutable view over `[]binaryEntryRef` with no `Insert`/`Delete`/`Merge`, so the compiler enforces read-only use.
- `MergeIterator(base, overlay)`: merges two sorted iterators, with the overlay winning on equal paths (the same rule as `MergeTheirs`). Both inputs stay read-only; the merge happens only on read.
- **The caller declares its intent.** The loader takes an access mode, e.g. `LoadMainIndex(ReadOnlySequential)` or `LoadMainIndex(Mutable)`, and only `ReadOnlySequential` returns the sorted view. `Mutable` is the default, so a new or unsure caller gets the skiplist.
  - **update/status comparison side** (load, apply the cache delta, iterate once): `ReadOnlySequential`, giving `MergeIterator(SortedRefs(main), SortedRefs(cache))`;
  - **every other caller** (build-then-`Find`/`Insert`: `dcfhfind_support`, `openref`, `FilterNotByContext`, anything mutable): `Mutable`, which returns the skiplist as now;
  - a holder of a sorted view that later needs to mutate converts explicitly with `ToSkiplist()` (one O(n log n) build); the view itself never mutates.
- The open flags can't make this decision for the caller. Every loaded index is already opened `O_RDONLY` and mapped `PROT_READ|MAP_PRIVATE`, `update` included, which writes through a temp file and a rename. So the flags are identical for read-only and mutating callers. They also don't stop an external writer changing the file in place.

**Conditions:**
- **Sortedness check.** Do an O(n) "is sorted" check during `parseTrackedEntries` before building a `SortedRefsIterator`. On failure, fall back to the skiplist. HL silently gives wrong results on unsorted input, so this check is load-bearing.
- **Context.** Merge-iterator entries carry their context (main/cache) themselves; `BESkiplistEntry.GetContext()` currently does a skiplist `Find`. Confirm that nothing on the update path depends on that lookup.
- **Random-read cost.** A binary-search lookup compares paths read from the mapping (≈21 scattered pages per lookup at 2.25M entries), whereas the skiplist compares heap keys. That is cheap while pages are resident, but pathological combined with drop-behind (`MADV_DONTNEED`, see "Release or drop-behind retained read-only index mappings"). So:
  - apply drop-behind only to views consumed purely sequentially;
  - if a read-only view must also serve `Find`, add a sparse heap fence index (every 64th key, ≈4 MB at 2.25M) so searches touch one or two mapped pages.

**Measure before committing to it** (scratch build):
- a Go benchmark of `Find` for skiplist / slice / slice+fence at 2.25M entries, with pages resident and with pages dropped;
- a full `update` per variant under the Task 33 harness, recording RSS and `ru_minflt`/`ru_majflt`.

Expected saving on update/status: ≈0.8× index size of heap (nodes + keys), plus the allocation churn. Size: L.
