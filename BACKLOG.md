# Backlog

Open work for dircachefilehash. Managed with the CWF `backlog-manager` helper.

## Task: Phase 1b-2: Fix primitive + dcfhfix restructure

### UID: TecwlB9cSMWOtfHO6xmmjw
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

### UID: ySDqq0U4Jb-Cm84hX4KYgw
### Task-Type: feature
### Priority: Medium

The global `--dry-run` flag is honoured by `snapshot` and `dupes` but `cmd/dcfh/update.go` has no dry-run plumbing. Wiring `update` to preview effects without writing would close the consistency gap.

## Task: Add progress reporting for long-running operations

### UID: U8GuxHcIHlF1PtVju8z9Wg
### Task-Type: feature
### Priority: Medium

Long scans/updates currently appear silent — no spinner, no entries-processed counter, no ETA. Progress reporting would improve UX on large trees.

## Task: Handle edge cases in ignore pattern matching

### UID: 2z8kdFYvIAsQ5xuRVeJiAA
### Task-Type: bugfix
### Priority: Medium

`pkg/ignore_test.go` covers only basic transitions, deindex, and suppress; no negation (`!`), directory-only (trailing `/`), or symlink-target coverage. Likely fixes follow once the gaps are exercised.

## Task: Implement coloured output for better readability

### UID: 5cx5neGZz9ViFvvTbhp5Vw
### Task-Type: feature
### Priority: Medium

Status output (modified/added/deleted) and diagnostics would benefit from terminal colour, gated on TTY detection. No `isatty`/`IsTerminal` check exists today.

## Task: Add `dcfh config validate` subcommand

### UID: 1K_8efLE3603M8hZ82l9Vg
### Task-Type: feature
### Priority: Medium

`cmd/dcfh/config.go` exposes `get`/`set`/`--list` but no `validate`. The validators in `pkg/config.go` exist; surfacing them as a subcommand lets users check `.dcfh/config` without running a full operation.

## Task: Clean up stale scan temp files at startup

### UID: pg_7Jn7frWayODmiHjlo5Q
### Task-Type: feature
### Priority: Low

`scan-*.idx` files left behind by SIGINT or unexpected exit are not swept on startup — `pkg/recovery.go` only cleans up after a recovery run, and `pkg/filter_run.go` globs scan files only inside filter operations. A startup sweep of stale temp files is overdue.

## Task: Add metrics collection for performance monitoring

### UID: 1MIYKtNtW6TgaGyw0zClFw
### Task-Type: feature
### Priority: Low

No prometheus/expvar/metrics hooks exist anywhere. Optional metrics (timings, throughput, lock contention) would aid both library consumers and our own benchmarking work.

## Task: Test on additional Unix variants

### UID: oH4LfksjRTvo3EtZ8NYuJg
### Task-Type: chore
### Priority: Low

`.github/workflows/ci.yml` runs only on `ubuntu-latest`. Portability claims need exercising on at least one BSD and macOS.

## Task: Test with various Go versions

### UID: UiLDgMItkzLjl2jRzyOv2w
### Task-Type: chore
### Priority: Low

CI uses the one Go version on the `toolchain` line of `go.mod` (no matrix). A Go-version matrix across supported versions would catch toolchain-specific issues earlier. See also the consolidated CI-enhancements item below.

## Task: Fix stale 'see CHANGELOG' reference in pkg/ignore.go

### UID: OWZLA_nr31gxkHKKoRMb_g
### Task-Type: chore
### Priority: Low
### Identified in: Task 1 retrospective (j-retrospective.md)

`pkg/ignore.go:106` prints "dcfh now uses gitignore syntax — see CHANGELOG." The
referenced gitignore-syntax note is in neither the current `CHANGELOG.md` nor the
archived `docs/changelog-old.md` (confirmed by grep during Task 1). Pre-existing
staleness — left untouched in Task 1 to keep that docs-conformance chore free of any
Go change. Either repoint the message at concrete docs or drop the "see CHANGELOG"
clause.

## Task: Remove stale tracked root debris cache.idx and cache-2.idx

### UID: FyXn20pXSWoJTZ21HC_hKA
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

### UID: i9xFFN8Iyi0E-eNYVBewQQ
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

### UID: k3dU1PYpbyWnifE2Rm1U0A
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

### UID: jVOUOkGmOUREiMmdwoH1yQ
### Task-Type: bugfix
### Priority: Low
### Identified in: task 11

The tcell viewer (cmd/dcfh/internal/tui) treats every rune as one display column in drawText/truncation. Wide runes (CJK, some emoji) therefore under-count width and can misalign or overlap the size column / stats-pane divider. Cosmetic only — the sanitiser already guarantees no escape bytes reach the terminal. Fix: account for rune width (tcell vendors rivo/uniseg) in drawText and the rune-aware truncation.

## Task: CI enhancements deferred in Task 19 (coverage, actionlint)

### UID: FiNAuoQYCjQeG_dbAe_rSQ
### Task-Type: chore
### Priority: Low
### Identified in: Task 19 retrospective (j-retrospective.md)

Task 19 scoped strictly to "make the existing two CI jobs pass on the cleaned
v0.7 tree" and deliberately deferred all CI feature additions. Candidate
enhancements, none load-bearing for correctness:
- **Coverage upload** — emit `go test -coverprofile` and publish (e.g. Codecov or
  a job-summary artefact).
- **Local `actionlint`** — add to the toolchain (and optionally as one more shared
  check in the `Makefile`) so GitHub-Actions syntax errors surface before a push
  rather than on GitHub.

Related: the Go-version-matrix item above ("Test with various Go versions") is the
matrix half of the same theme; fold together if picked up. Scope is
`.github/workflows/` + toolchain only — no Go change.

## Task: Reconcile ValidateIndexHeader checksum with production writer

### UID: _4D6MTwY8HBoVX2rYbnL0g
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 23 retrospective (j-retrospective.md), deviation D1

The repair/dcfhfind path validator validateHeaderChecksum (via ValidateIndexHeader) diverges from the production verifyHeaderChecksum: a normally-promoted main.idx fails ValidateIndexHeader even though it loads cleanly via loadIndexFromFileWithTracking. Reconcile the two so the repair and dcfhfind paths can validate a normally-written index. Surfaced when Task 23 had to switch its "loads clean" test oracle off ValidateIndexHeader onto the production loader.

## Task: Retire stale skipped pkg/shutdown_test.go

### UID: 2yW5pt2fFNdH5AptSOwNfw
### Task-Type: chore
### Priority: Low
### Identified in: Task 23 retrospective (j-retrospective.md), Risk-3 deferral

pkg/shutdown_test.go is skipped pending pipeline migration and is structurally stale against the v0.7 channel pipeline. Task 23 wrote a fresh focused cancellation test (TC-9 in scan_edge_cases_test.go) rather than un-skipping it, so the v0.7 mid-scan-cancel invariant is now covered. Remove the obsolete skipped test.

## Task: Fix non-conformant Task 14 (round 2) CHANGELOG heading

### UID: 6qGAvc2CfOQg2ksXIkflEg
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 23 retrospective (j-retrospective.md), backlog-manager validate --all

The CHANGELOG entry "## Task 14 (round 2): Upgrade CWF subtree to v1.1.185" violates the heading grammar ^## Task N: (Backlog.pm parser regex requires a colon immediately after the digits). The (round 2) parenthetical means the heading is not recognised as an entry boundary, so the preceding entry Notable subsection bleeds in and backlog-manager validate --all reports CHANGELOG-003 (subsections out of order) against that entry Changes line. Pre-existing on HEAD; the lighter cwf-manage validate used by the checkpoint hook does not catch it. Two entries currently share Task number 14 (the v1.1.183 round and this v1.1.185 round 2), so the fix needs a disambiguation the grammar accepts.

## Task: Audit recover()-and-swallow sites for latently-dead logic

### UID: 9R6bdvRXSFaSPTYOTf48tw
### Task-Type: discovery
### Priority: Low
### Status: Follow-up from Task 24
### Identified in: Task 24 retrospective (j-retrospective.md)

Task 24 found that ValidateEntry wrapped its body in a deferred recover() that discards the panic value (`_ = r`), silently converting validateLayout's always-panic into an always-nil pass — the validator had been dead for an unknown period. Other recover-and-swallow sites may hide similarly dead logic. Scope: grep for `recover()` blocks that drop the recovered value without re-surfacing it as an error/log, audit whether the protected body can panic on normal input, and add a test (or remove the dead guard) where one does. Low priority — investigative.

## Task: Reject "## Task N (...):" CHANGELOG headings at write time

### UID: y4aEqiSKzngHdDdI9kJegw
### Task-Type: chore
### Priority: Low
### Identified in: Task 25 retrospective (j-retrospective.md)

The CHANGELOG entry regex (CWF/Backlog.pm) requires the colon immediately after the task digits; a parenthetical between the number and the colon (e.g. "## Task 14 (round 2):") silently fails to parse and is absorbed into the preceding entry, surfacing only as a downstream CHANGELOG-003 one entry later. Task 25 fixed one instance by hand. Add a backlog-manager check (or lint rule) that rejects "## Task N (...):" headings at write time so the trap cannot recur. Low priority — the validator already catches the downstream symptom; this would catch the cause at the source and give a clearer error.

## Task: Walk-phase lstat-ENOENT race test for the scan walker

### UID: aA-LKJKGHc1CKXQECtn4yQ
### Task-Type: chore
### Priority: Low
### Identified in: Task 27 retrospective (j-retrospective.md)

Task 27 covered the discovery→hash boundary races (grow/shrink/file→dir) via the existing `hashPreReadHook` seam, but the earlier readdir→lstat mid-walk race in `statAndFilter` (`pkg/scan.go:224`) has no test because there is no seam: `io_seam.go` exposes only `fsRename`/`fsOpenFile`/`fsSync`/`hashPreReadHook`, not lstat. Testing the case where a path is returned by readdir but disappears (ENOENT) before `os.Lstat` deterministically needs a small production walk-phase hook mirroring `hashPreReadHook`. The current handling (silent skip) is arguably correct and low-risk, which is why Task 27 deferred this rather than add production surface for one narrow test. Take it only if the minimal seam is justified.

## Task: dcfhfix: implement Manual (interactive) fix mode

### UID: xLGgG7J8kmZwYUbZlFEjcA
### Task-Type: feature
### Priority: Low
### Identified in: Task 28.2 retrospective (j-retrospective.md)

RunFix currently returns ErrManualModeUnimplemented for FixMode == Manual (deferred in 28.2). Implement per-entry interactive prompting (ask once per change, the legacy fsck default) atop the existing collect/write split in pkg/fix_run.go. Auto-fix and dry-run already work; Manual is the remaining mode. Pick up when there is a concrete user need — the typed error is a clean placeholder until then.

## Task: dcfhfix: widen backup filename timestamp to sub-second granularity

### UID: TVTZXyxCmPazvVJ_pr8mEg
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 28.2 retrospective (j-retrospective.md)

Backup stack filenames are second-granularity (<unix>-<YYYYMMDDTHHMMSS>.idx), so two edits to the same index within the same wall-clock second collide into a single stack entry rather than stacking. Pre-existing (predates 28.2); surfaced by TestRunFix_FixesDiscardAndClear. Acceptable today. If sub-second backup stacking is ever required, widen the filename timestamp (e.g. append a monotonic counter or nanoseconds) in pkg/fix_backup.go. Low priority — the common recovery path is rm -rf .dcfh && dcfh init.

## Task: dcfhfix: suppress misleading "original is NOT preserved" warning on the recovery-rebuild path

### UID: 6HYNngoxx7Flau8XAHPjRA
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 28.3 retrospective (j-retrospective.md)

PromoteRepairedIndex prints a hardcoded "original is NOT preserved" warning to stderr even when the recovery-rebuild op took a pre-recovery snapshot that did preserve the original (the write uses EditInPlace+Force). Harmless but misleading on the recovery path. Refine the message to reflect the snapshot, or suppress it when a snapshot exists. Library-only; no behaviour change beyond the message. See pkg/fix_recovery.go runRecoveryRebuild + PromoteRepairedIndex.

## Task: Refine PromoteRepairedIndex stderr message for snapshot-backed recovery

### UID: YTPgLjDz79pIMbF_RygNIQ
### Task-Type: chore
### Priority: Very Low
### Identified in: Task 28 retrospective (j-retrospective.md)

runRecoveryRebuild writes with EditInPlace/Force, so PromoteRepairedIndex prints a hardcoded "original is NOT preserved" stderr line even though the pre-recovery snapshot did preserve the original. Cosmetic message refinement for the library-only recovery path; no correctness impact (28.3 LD).

## Task: Implement manual interactive fsck mode (currently ErrManualModeUnimplemented)

### UID: dQ6EVjDal7wQrlBvMJ3z1g
### Task-Type: feature
### Priority: Low
### Identified in: Task 28 retrospective (j-retrospective.md)

The per-entry interactive fsck mode is deferred by design: RunFix returns the typed ErrManualModeUnimplemented fail-closed (no write) when FixMode==Manual. Implement it as a FixRequest mode if user demand warrants. Auto-fix mode is fully shipped.

## Task: Chunked index writes with fsync barriers

### UID: 8rkIN0PZLSAumay4awlPRA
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

### UID: -UKYvorI3bhqLc5qZLffoQ
### Task-Type: chore
### Priority: Low
### Identified in: Task 31 (kB fix)

Three near-identical byte-size formatters exist: FormatHumanSize (pkg/human_size.go, canonical, exported), formatFileSize (cmd/dcfh/common.go), and formatSize (pkg/snapshot.go). formatFileSize and formatSize are byte-identical; both re-implement FormatHumanSize. This duplication let the KB->kB bug (task 31) hide in two copies after the third was noticed. Fold both private copies into FormatHumanSize and repoint their ~11 call sites, deleting the duplicates.

NOT a no-op: the two private copies use a divide-loop while FormatHumanSize uses bits.Len64. Verify output parity across the 1024-boundary (e.g. 1023/1024/1048575/1048576) BEFORE collapsing, since the two algorithms can differ at power-of-1024 edges.

## Task: Repo handle leaks per-call config overrides

### UID: -yfdJCNiqtenvc02PQ-OtQ
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

DiffRefs applies Options via ms.config.ApplyOverrides, which mutates the handle's config, so a per-call --hash-workers persists into later Diff/DiffRefs/Apply calls on the same Repo. runStatus used a throwaway ScanRun and did not leak; routing Diff through DiffRefs extends the pre-existing DiffRefs behaviour to it. Irrelevant to the one-shot CLI, real for library callers. Pinned by pkg TestDiffRefs_OverridesPersistOnHandle (flip its final assertion when fixed).

## Task: Propagate applyConfigOverrides error from DiffRefs

### UID: ZocfzYS0siSDAjq7zDs2sg
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

DiffRefs discards the applyConfigOverrides error (`_ = r.applyConfigOverrides(flags)`), so an out-of-range Options.HashWorkers or IndexLockTimeout is silently ignored. Since task 32 the blast radius is two commands (status and diff) plus snapshot status and library callers. argv junk such as --hash-workers=abc is still caught by pflag. Do not pin --hash-workers=0 in a test: the swallowed override can send 0 workers into newHashPool and hang.

## Task: Config defaults from .dcfh/config appear inert in the CLI

### UID: VKVYYltDD7UlYL7fLqE8bA
### Task-Type: bugfix
### Priority: Medium
### Identified in: Task 32 (unify status onto the generic diff engine)

Observed in task 32: `dcfh config output.format json` then `dcfh status` still prints human output, and [performance] hash_workers never overrides the flag default. applyViperDefaults likely returns early because viper.ReadInConfig fails on the repo config (unconfirmed). When fixed, note that on DisableFlagParsing commands cobra never marks segment-zero flags Changed, so the Changed() guard cannot protect an explicit flag; cmd TestExplicitHashWorkersBeatsConfigOnScopeMarkerCommands pins the required precedence.

## Task: Deprecate DiffRequest in favour of DiffRefsRequest

### UID: dX0h-1j7CD9GSYsnPFPODg
### Task-Type: chore
### Priority: Very Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Since task 32 repoCore.Diff is a thin alias over DiffRefs with the default (main, fs-scan) pair; DiffRequest is advertised-surface-only (pkg/doc.go, example_repo_test). Decide whether to deprecate it. The unused DiffRequest.Paths field was dropped in task 32.

## Task: Bound memo/fd retention for long-lived library consumers

### UID: TmTY0Z0bIn76wa86Fx8aqQ
### Task-Type: feature
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Task 32 routes arbitrary .idx refs through loadIndexShared. Each retained set is a mapping, a Refs slice and an fd; loadedIndices holds one per path spelling, orphanIndices adds one per stat change, neither drains before Close. The fd is the ceiling: exhaustion surfaces as EMFILE process-wide. Bounded by argv for the one-shot CLI; a long-lived library consumer running many DiffRefs over distinct files accumulates. Related: "Consider MADV_COLD for retained read-only index mappings".

## Task: OpenRef closer return is advertised-surface-only

### UID: FPHIBY8dbGUY8mhvFQbQXA
### Task-Type: chore
### Priority: Very Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Since task 32 every OpenRef arm returns noopCloser (the memo owns every mapping until Close). The closer stays in the exported signature for compatibility. Decide whether to drop it in a future API revision.

## Task: LoadIndexFileMmap is exported with no in-tree callers

### UID: 3Wm_-bX0S5S21XwxQCaHuA
### Task-Type: chore
### Priority: Very Low
### Identified in: Task 32 (unify status onto the generic diff engine)

pkg/binary_entry_index_file_mmap.go LoadIndexFileMmap is the only non-memo caller of loadIndexFromFileWithTracking, whose contract is now memo-only (task 32). It has zero in-tree callers; remove or document it. Made visible by task 32, not created by it.

## Task: SIGBUS on in-place-truncated .idx leaves the TUI terminal raw

### UID: RPYCg9Q37FQ0a8fyk6URgQ
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

Accepted residual from task 32 (design 7a(b)): a mapped .idx truncated in place faults with SIGBUS on the next read; the fault is fatal and skips defers, so under --interactive-tree tcell Fini never runs and the terminal stays in raw/alt-screen mode (`reset` recovers). dcfh replaces main/cache only by rename (createEmptyIndex truncates only after a not-exists stat); an external in-place cp is the trigger. Candidate remedy to evaluate: debug.SetPanicOnFault on the goroutine(s) that dereference mapped entries during the session, so Fini runs.

## Task: RefTypeScan selector can resolve outside MetaDir

### UID: TRpW4DJuztNbphOPWT1ghg
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 32 (unify status onto the generic diff engine)

resolveOneSelector builds RefTypeScan via filepath.Join(metaDir, sel); Join cleans "..", so scan-x/../../../tmp/scan-y.idx passes the base-name re-check yet points outside MetaDir (pkg/filter_run.go). Argv-scoped, so low impact, but since task 32 RefTypeScan is a memoised arbitrary-path open and the resolved type crosses Repo via WithTreeRef. snapshot status --vs now uses a positive allow-list, but dcfhfind is still affected. One condition (filepath.Dir(joined) != metaDir) fixes it, or record explicitly that RefTypeScan carries no containment guarantee.

## Task: Status swallows a failed cache.idx rename

### UID: 3KHZdcvSxZqnR5UmCBlojw
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 34.2

`finaliseStatusCache` (`pkg/status.go:116`) logs a failed temp → `cache.idx` rename only under debug, and returns success. The hashing work is kept in the timestamped file for the startup merge, so no data is lost, but the user is not told. Consider surfacing it as a warning, as `update` now does through `indexRetainedError`.

## Task: Distinct exit code for "succeeded with warnings"

### UID: 3JobZQqklon2APCpN_zd_g
### Task-Type: feature
### Priority: Low
### Identified in: Task 34.2

`dcfh update` exits 0 when the main rename fails and the new index is retained (Task 23 FR3). Scripts can only detect this from `--json` `warnings` or from stderr. A distinct non-zero exit code would let callers detect it. Decide whether the compatibility cost is worth it.

## Task: Zero-copy skiplist keys for mmap-backed entries

### UID: iXUJ-R-3Sg4phRvpoq99mw
### Task-Type: feature
### Priority: Very Low
### Identified in: Task 33

`NewSkiplistWrapper`'s key extractor copies every `RelativePath()` onto the heap (`string([]byte(path))`), commenting "to avoid mremap invalidation". mremap-grown scan indices were removed in v0.7. Measured in Task 33: 250 MB of heap for 2.25M entries (≈111 B/entry, 0.44× `main.idx`) per skiplist built from a loaded index.

Demoted to Low. "Sorted-slice iterator instead of skiplist for read-only loaded indices" removes the skiplist, and with it these keys, from the update/status path, so this only matters for the remaining (mutable or random-access) skiplist users.

Not safe as a drop-in `unsafe.String` over the mapping:
- **Lifetime.** Go strings escape easily (map keys, collector path lists, errors, JSON, logs). A key that outlives the `munmap` (memo `Close`, orphan release, or releasing the old mapping after a rename) faults in non-Go memory, which is a fatal runtime error. This also conflicts with unmapping early. `MADV_DONTNEED` is fine, because the mapping remains.
- **In-place file changes.** dcfh never writes a loaded index in place (rename replacement; `dcfhfix` uses `O_EXCL`), but external writers can (`cp` over the same inode, NFS). Linux `MAP_PRIVATE` pages that are not yet copied-on-write show those writes. Entry data is already read zero-copy today, so it is already exposed. The heap key copy is what keeps the skiplist's *ordering* self-consistent; zero-copy keys would mutate inside a sorted structure, giving silent misbehaviour rather than odd entry data.

If ever pursued: store keys as an (offset, length) pair with a comparator that reads the mapping, so keys never become escapable Go strings, and copy only explicitly at API boundaries.

## Task: Test that no .dcfh index writer rewrites in place

### UID: PZu_1aM5nIoAOSOFHFAqJg
### Task-Type: chore
### Priority: Medium
### Identified in: Task 34.3

Drop-behind (MADV_DONTNEED on MAP_PRIVATE index mappings) is only safe while every index replacement is a rename: an in-place write (O_TRUNC, os.Create, os.WriteFile, O_RDWR/WriteAt, MAP_SHARED write) lets a refault read unvalidated bytes or SIGBUS. Today the rule lives in comments at dropPages, restoreByRename and NewTempIndexWriter. Add a test or lint check that fails when a writer of .dcfh/*.idx skips temp + O_EXCL + rename.

## Task: Concurrent runs can collide on one-second temp index names

### UID: A9zXCMz2LFG2ru_1MDDjog
### Task-Type: bugfix
### Priority: Low
### Identified in: Task 34.3

GenerateTimestampedFileName has one-second resolution and there is no repository lock. Two update/status runs started in the same second pick the same temp name; NewTempIndexWriter removes the other run's file before its O_EXCL open. Same exposure as the pre-34.3 O_TRUNC. Fix with a finer-grained or random suffix, or a repository lock.

## Task: Evaluate a lower default GOGC for update and status

### UID: o99s2UMGTO40LtXnSoTyUw
### Task-Type: discovery
### Priority: Low
### Identified in: Task 34.4

Re-scoped from "Return freed heap to the OS between update phases" by Task 34.4. After Task 34.3, idle-not-released heap (`HeapIdle − HeapReleased`) at the peak is still above 0.1× `main.idx` (worst valid run 96.5 MiB incremental, 92.2 MiB status clean; 2.25M entries, `main.idx` 543 MiB). It is not freed garbage left at a phase boundary: (a)+(b) stays at ≈145–150 MiB across runs while the split moves with the GC cycle, so it is GC headroom on the live heap during walk/compare. `debug.FreeOSMemory()` at phase boundaries would not reach it.

Runtime trial (Task 34.4, medians of 3; fresh n=9):
- `GOGC=50`: peak RSS −26 % incremental, −20 % status 10 %, −15 % status clean, −8 % fresh; wall time +3.5 %, +3.2 %, +1.4 %, but +9.1 % on fresh update (GC count ×2.7).
- `GOMEMLIMIT=320MiB`: −8.9 % on status 10 % only; others unchanged or higher.

Inconclusive under the Task 34.4 rule because unset wall time varies by more than 5 % between runs of a 7 s workload. Next step if pursued: a lower default `debug.SetGCPercent` for update/status only above some index size, measured on a longer-running tree where the wall-time cost can be resolved.

## Task: Stream cache.idx through the sorted-refs iterator

### UID: r1PoAVNo8h1pl_LC4r42ag
### Task-Type: feature
### Priority: Medium
### Identified in: Task 34.4

`loadCacheIndex` still inserts every cache.idx entry into a skiplist, reached from status/diff via `overlayCache` and from update via `updateFullRepository`. Task 34.4 measured it in the status-at-10 %-changed heap profile: 47.5 MB of 121.5 MB in use (39 %), of which 19 MB are cloned keys, for a 224k-entry cache (≈212 B/entry). Main is already streamed by the sorted-refs iterator (Task 34.3).

Streaming a sorted cache.idx through the same iterator (falling back to the skiplist when unsorted or when timestamped caches must be merged) removes the whole structure, not just the key copies, and supersedes zero-copy keys for this path. Grows with cache size, so it matters most after an interrupted update or many changes.

## Task: Find and remove the status --json end-of-run memory spike

### UID: i_iDFS0QH7Mxj7QEqsyTAg
### Task-Type: feature
### Priority: Medium
### Identified in: Task 34.4

In Task 34.4 the status-at-10 %-changed peak (≈400–420 MiB, 0.75× `main.idx`) is not reached during compare (≈300 MiB) but in the last ≈100 ms of the run, after the compare goroutines have finished, while the 23.6 MB `--json` result (224k paths) is produced. Live heap profiling cannot sample that moment, so it is unattributed; the likely cause is building and encoding the full result in memory.

Confirm with a heap profile taken just before output (or by comparing `--json` against plain output), then stream the JSON arrays instead of materialising them. Expected saving ≈100 MiB at 10 % changed, growing with the number of changes.

## Task: Migrate task docs to v2.2

### UID: 72aIPtikcC5O4RX_W7KlYA
### Task-Type: chore
### Priority: Medium
### Identified in: Task 35

CwF v2.0.328 reports the 34 tasks before Task 35 as the deprecated v2.1 format (Task 35 migrated itself). Follow INSTALL.md, "Format v2.2: migrating phase files", with .cwf/scripts/migrations/migrate-v2.1-to-v2.2. Also consider .cwf/scripts/migrations/record-phase-sets to backfill phase sets (validate reports 35 tasks without one).

## Task: Report CwF v2.0.328 defects found in Task 35

### UID: F6Rp1tIksyKSjmmzt3XYxA
### Task-Type: chore
### Priority: Low
### Identified in: Task 35

For the CwF repository. (1) CHANGELOG 324 implies v2.1 tasks still close, but Seal::task_context refuses them at the f- round-open, at f-/g- closure and at the squash. (2) The settings merge writes ${CLAUDE_PROJECT_DIR} unquoted in hook commands. (3) The settings merge removes the verdict-guard permission but leaves its SubagentStop registration, whose script is no longer shipped; re-running the merge, as validate suggests, does not remove it.

(4) Seal::phase_closed counts a g- phase as closed only if it has its own passing review seal. When testing changes nothing under review, the testing-exec changeset is empty and no seal can be made, so workflow-manager control says "Finished but not yet committed" for good, although cwf-checkpoint-commit closed the phase.

## Task: Move go-git to v5.19.2

### UID: M50tEdX3pbFI1ZWUhkrUyw
### Task-Type: chore
### Priority: Low
### Identified in: Task 37

go-git v5.19.1 has two known vulnerabilities, GO-2026-6213 and GO-2026-6214. Both are fixed in v5.19.2. govulncheck reports that dcfh's code does not reach either of them, so no command is at risk today and the scans in the commit hook and in CI pass.

The move removes the risk that a later change starts to use the vulnerable code, and takes the two entries out of the scan's output.

Work: `go get github.com/go-git/go-git/v5@v5.19.2`, `go mod tidy`, then the full tests. `pkg/ignore.go` and its tests cover the part dcfh uses (gitignore patterns). Check that the update does not raise the minimum Go version.

## Task: Option to keep scans on one filesystem

### UID: O_KmXDWTVIbGfpIomax2tA
### Task-Type: feature
### Priority: Medium

The walk descends into mount points like any other directory (`pkg/scan.go`, the `info.IsDir()` case): there is no device check and no equivalent of `find -xdev` or rsync's `--one-file-system`. Today the only ways to keep a scan off another filesystem are `.dcfhignore` patterns by path, or leaving `--symlinks` at `none` for symlinked directories.

Add both:
- a global flag, `--one-file-system`, that stops the walk at any directory whose device differs from the repository root's;
- a config file option for the same, set with `dcfh config` and seeded in `defaultKeys` (`pkg/config.go`), with the flag overriding it as other options do.

To settle in the task: the default (off keeps today's behaviour); whether a directory reached through a followed symlink is held to the same rule; whether a skipped mount point is reported (verbose, or in `status`); and that `dcfh remote` and `dcfhfind` scan the same way.

## Task: Make the reorder buffer limit configurable

### UID: EqO4aN6KK1T3zf5ErsESNQ
### Task-Type: hotfix
### Priority: Medium
### Identified in: Task 40

Task 40 fixed the limit at 65,536 entries (`reorderLimit` in `pkg/reorder_buffer.go`). Large files that lie further apart than that are no longer hashed at the same time: with six of them spread over 500k small files, `update` went from 8.3 s to 14.0 s, and its peak from 275 MiB to 80 MiB. A higher limit trades memory for that time.

- Setting: `[performance] reorder_limit`, in entries, default 65536. It covers `update` and `status`.
- Values: any whole number from 1 up. Zero, a negative or a non-numeric value is an error. There is no "unlimited".
- The value reaches the buffer when it is created. No command-line flag.
- The config help and documentation state the cost: about 0.5 kB for each waiting entry, so 65,536 entries are about 32 MiB and 1 million about 500 MiB. Changed files with very long paths take more.

## Task: make fmt does not simplify code as the linter expects

### UID: ZOIJT5dEbPCa8MHexCqG5A
### Task-Type: hotfix
### Priority: Low

`make fmt` runs `go fmt ./...`. The linter's `gofmt` formatter also simplifies code (`gofmt -s`), and so does the pre-commit hook since Task 41. So `make lint` can still report a file that `make fmt` has just formatted. `golangci-lint fmt` would use the linter's own configuration.

## Task: An ssh scan finds files that a local scan skips

### UID: 3n3TljbguIxB0dq4x2DH7Q
### Task-Type: bugfix
### Priority: Medium

Found in Task 42 by reading the code, not tried:

- `--ignore`: `wireWalker.Walk` sends the lines of the ignore file only. The `--ignore` expression is read by the local scan alone, so `dcfh update --ignore --name '*.tmp'` on an ssh repository still records the `.tmp` files.
- `.dcfh`: neither `dcfh remote` nor shell mode skips a `.dcfh` directory in the remote tree. There is one when the remote tree is a local dcfh repository too.
- `--symlinks`: neither side follows a symlink, whatever the option says. `ScanRequest.Symlinks` is sent, and marked as reserved.

Seen in Task 44: symlinks that lead to a directory or to nothing are recorded on an ssh repository, and a local scan leaves them out. `TestRemoteTreeMatchesLocal` in `pkg/unhashed_test.go` states the difference.

The first two can be filtered where the reply is read (`pkg/walker_wire.go`), which covers both kinds of remote side and older remote programs. For the third, say in the help text that it has no effect over ssh, or refuse it there.

Names that are not valid UTF-8, with `dcfh remote` only: the reply is JSON, and Go's encoder replaces each invalid byte with U+FFFD. The name is then recorded wrongly and cannot be hashed, so since Task 44 an update leaves the file out and warns about the wrong name. Two such names can become the same one, or change their order, and Task 42 makes the command fail on such a reply. Shell mode passes the bytes on as they are. A cure needs a new field in the protocol, which older remote programs do not send.

## Task: A damaged cache.idx makes every status fail

### UID: XK8Bw8u6nd47nP2fkkePxA
### Task-Type: bugfix
### Priority: Medium

Found in the design review of Task 42 by reading the code. `TestCorruptCacheIndex` expects the present behaviour.

`refreshFsScanCache` (`pkg/status.go`) returns an error when `cache.idx` does not load, and nothing removes the file. So `status` fails until an update without a path deletes it. An update with a path replaces `main.idx` and then fails, each time.

For both commands the cache only supplies hashes, and the refresh writes a new one anyway. So it can start from an empty cache, with a warning. `diff` with `cache` on one side must still fail, as it was asked for that file.

The plan of Task 42 settles this for `update`: with a path it takes a damaged cache as empty, warns, and writes a new one. What is left for this entry is `status`.

## Task: Remove shouldIndex, which only tests call

### UID: tKcdOeqXZRGvBWtRN_qNtw
### Task-Type: chore
### Priority: Low

Found in the design review of Task 42. `shouldIndex` in `pkg/scan.go` is called by `pkg/scan_filter_test.go` alone. The scan and the comparison decide by other code, so it is a second version of the rule that nothing follows.

`ignoreIsDeindex` is set from the configuration, and only `shouldIndex` reads it. Decide whether the setting should work again or go too. The comment on `scanWriteSink.OnMatch` mentions `shouldIndex`.

## Task: Shell mode hashes a file named - from stdin

### UID: ZYE-pxCIOzkUAXdVP2Y7Dw
### Task-Type: bugfix
### Priority: Low

Found by a reviewer of Task 43, who tried it with coreutils but not with dcfh:

- `ssh+shell://` hashes with `sha256sum -- '-'` if a file at the root of the repository is named `-`. The tool takes that for stdin, also after `--`. The entry then gets the hash of empty input, whatever the file holds.

Give the names to the tool with `./` before them, and cut it off again in `parseHashOutput` (`pkg/wire_client_shell.go`). The hash of a file that is recorded wrongly stays until its metadata changes.

## Task: dcfh init cannot create a repository for an ssh address

### UID: hIoaQpLqArxuVMLu8p4Nng
### Task-Type: bugfix
### Priority: Medium

Seen in Task 43 with the built tool: `dcfh init --external --meta-dir m ssh://host/path` fails with "failed to access directory <current directory>/ssh:/host/path". `cmd/dcfh/init.go` puts the argument through `filepath.Abs` before `CreateRepo`, which does accept ssh addresses.

The only way found was to create a repository for a local directory, and then to set `root` in its `config` to the ssh address by hand.

## Task: Remote stderr reaches the terminal unescaped

### UID: tUbhZ_7EnsIUsXahAhVlUA
### Task-Type: bugfix
### Priority: Low

What the remote side of an ssh repository writes to stderr goes to the user's terminal as it is: that of `dcfh remote` (`pkg/wire_transport.go`), and in shell mode that of `find` during the scan (`sshShellRunner` in `pkg/wire_client_shell.go`). A file name or a hostile remote side can put escape sequences there.

Task 44 deals with the hash tool of shell mode only: its text is not shown for an unreadable file, and is escaped in the error that ends a run.

ssh writes its own messages, such as the one about a changed host key, to the same stream. They have to stay visible.

## Task: Remove the unused algorithm hash manager

### UID: t3VoKnf8GJSx_qPLLmn9gg
### Task-Type: chore
### Priority: Low

`pkg/algorithm_hash_manager.go` is a second hash pool that only its own tests use. It still drops the errors of hashing, which Task 44 stops in `pkg/hash_pool.go`. Remove it with its tests, and check `docs/ARCHITECTURE.md` and `docs/architecture-v0.7.md`, which name it. Look for helpers that only it calls.

## Task: Remove the validation processors that no command uses

### UID: OW8XC_xV8eqit-8O0H_s3g
### Task-Type: chore
### Priority: Low

`pkg/recovery.go` holds `ValidationConfig`, `ValidationProcessor` and the wrappers `RecoveryValidationProcessor`, `IdxckValidationProcessor` and `DiagnosticValidationProcessor`. No command calls them; the only caller is `TestRecoveryValidationProcessor`. They keep a second set of checks for an entry, about 280 lines, that has to follow every change of the format (found in the design review of Task 45).

Remove the group with its test. It is exported, so name it in the changelog.

## Task: Remove the skiplist wrapper methods that nothing calls

### UID: bVZGUBV7SYFRzYYwvO8eMA
### Task-Type: chore
### Priority: Low

Found in the code review of Task 45. In `pkg/skiplist.go`, nothing in the repository calls these methods of `skiplistWrapper`, not even a test: `Delete`, `ForEachContext`, `Copy`, `First`, `Last`, `Stats`, `UpdateContext`, `FilterNotByContext`. That is about 60 lines.

`Copy` is also wrong: it leaves `referencedIndices` nil, so an `Insert` into the copy would panic.

`NewSkiplistWrapper` is exported, so another program could reach them. Name them in the changelog, as Task 45 did for the four that it removed.

## Task: dupes refuses paths in a symlinked directory and over ssh

### UID: gEcHm-UwKFRy_fkOmvWRjA
### Task-Type: bugfix
### Priority: Low

Found by the reviewers of Task 46 by reading the code, not tried. `normaliseDupePaths` (`cmd/dcfh/dupes.go`) takes the current directory from `filepath.Abs`, and compares it with a root whose symlinks are resolved:

- In a directory entered through a symlink from outside the repository, `dcfh dupes a` is refused as outside the repository.
- On an ssh repository the root is a URI, so every path argument fails.

Task 46 gives `update` a helper that reads paths from the real current directory. Use it in `dupes` too, and read the paths from the remote root on an ssh repository, as `update` does.

## Task: Give each architecture fact one home and shorten CLAUDE.md

### UID: OmPc7973SU9ZSXd4Rdog9g
### Task-Type: chore
### Priority: Low

CLAUDE.md repeats much of docs/ARCHITECTURE.md: the file layers, the index file lifecycles, the pipeline and the locking section. Both copies have to be corrected each time, and Task 47 found both out of date. Every session loads the whole of CLAUDE.md, about 600 lines, where the usual advice is 200 at most.

Task 47 corrected both copies in place, because it was asked to update the docs and not to restructure them.

Decide: replace the repeated sections of CLAUDE.md with a link to docs/ARCHITECTURE.md, and keep in CLAUDE.md only what every session needs (commands, constraints, anti-patterns)? The cost is one more file to read for a session that needs the file map. The rest of "Recent Development Work", a history of v0.0.10 to v0.6.5, could go at the same time.

Since Task 47 the file has fewer than 500 lines, and "Recent Development Work" is gone. The question of the repeated sections stands.

## Task: dcfhfix: a path that starts with a dash is read as an option

### UID: I6fG0X7o_kvXJztMUMxjbQ
### Task-Type: bugfix
### Priority: Medium

`ParsedOptions.Parse` (cmd/dcfhfix/options.go) reads every argument that starts with `-` as an option, wherever it stands, and has no `--` terminator (`--` itself is an unknown option). A file in the root of a scanned tree can therefore set options when its name comes from `dcfhfind --print0 | xargs -0 dcfhfix ...`: `--backup=false` switches the backup off, `--force` with `--edit-in-place` drops the `.pre-fix` copy, and `-n` turns the repair into a dry run (seen in Task 47).

Accept `--` as the end of the options. Until then the docs put `./` in front of each name, which `dcfhfix` accepts. Check whether `dcfh update` and `dcfhfind` have the same gap.

## Task: dcfhfind, dcfhfix: decide which designed features to build

### UID: 1V1eycSTpAESDEnTJFhp8Q
### Task-Type: discovery
### Priority: Low

The two DESIGN.md files listed these as if they existed. Task 47 took them out of the docs; no backlog entry asked for any of them. Keep what is wanted as its own entry and drop the rest.

`dcfhfind`, not accepted by the tool: tests `--regex --missing --perm --type --xtype --xdev --dev --in-index --index-clean`; actions `--fls --delete --update-hash --export --extract`; `--prune --quit --mindepth --follow`; printf directives `%P %b %k %M %U %G %T@ %Tk %C@ %Ck %F %D %n %Z`. Further ideas: `--interactive`, `--batch FILE`, `--stats`, `--export-csv`, `--export-json`, index merging, plugins for tests, actions and formats.

`dcfhfind`, accepted without effect: `--maxdepth N` is parsed and ignored, and `--fix` only prints what it would do.

`dcfhfind --help` still offers `--missing`, `--perm`, `--type`, `--maxdepth` and `--fix`. The first three end in "unknown expression". Correct the help whatever is decided.

`dcfhfix`: `header edit json` and `entry edit json` answer "not yet implemented", though its help gives examples of them. Further ideas: paths from stdin, JSON arrays, transactions, field templates, conditional edits, an audit trail.

### Colocated repositories
`docs/ARCHITECTURE.md` and the metaphor text in `docs/ARCHITECTURE-IMPROVEMENTS.md` announced a third kind of repository ("Phase 3"), one that keeps its metadata beside the files on the remote host and passes the whole `Repo` interface over ssh. Nothing in the code or the backlog asks for it. Task 47 takes it out of both docs. Keep it as a feature request or drop it.

## Task: dcfhfind crashes when a global option comes before a test

### UID: 1ERkPANfC0ifZkHn9H5A7Q
### Task-Type: bugfix
### Priority: Medium

`dcfhfind main --warn --name f` and `dcfhfind main --repo DIR --name f` stop with a nil pointer panic in `AndExpression.Evaluate` (`pkg/filter.go`). `dcfhfind main --name f --repo DIR` works.

The likely cause: in `cmd/dcfhfind/main.go` the parser returns a nil expression for a global option, and the implicit "and" then joins that nil with the test that follows. `--maxdepth`, `--nowarn` and `--tz` return nil by the same route and were not tried in front of a test, except `--tz` before `--start-date`, which worked in one run; check each of them.

`--tz` has to come before the date tests that it applies to, so an order that avoids the crash is not always open to the user.

Fix: leave the option out of the expression tree. Test each global option before a test, between two tests, after a test and next to `--not`, `--or` and brackets.

Found in Task 47 while checking the docs.

An action in front of a test crashes in the same way, tried in Task 47: `dcfhfind main --print --name a` and `dcfhfind main --name a --print --or --name b`. So does `--tz UTC --name a --start-date 2026-01-01`. Leave actions out of the tree too.

`isTestExpression` in `cmd/dcfhfind/main.go` does not list `--min-size`, `--max-size`, `--start-date` and `--end-date`, so the implicit "and" does not bind them: `--name a --or --name b --min-size 1M` means "(a or b) and size", and `\( --name a --min-size 1 \)` fails with "expected ')'". Add them, then remove the cautions from `cmd/dcfhfind/DESIGN.md`.

Test `--tz` next to `--and` as well. By the parser, `--name a --or --name b --and --tz UTC --start-date D` means "(a or b) and date", and `--tz UTC --and --start-date D` crashes. A zone in the date itself (`2026-01-01Z`) works everywhere, so `--tz` could also be read before the expression is parsed.

## Task: dcfhfix cannot repair a damaged index header

### UID: w2_W0Hb2KSJsCycedrlB4g
### Task-Type: bugfix
### Priority: Medium

Tried in Task 47 on throwaway repositories:

- `dcfhfix main header edit version 3`, or `checksum_type 1`, on a good index: the command reports success, and afterwards every command refuses the index with "checksum mismatch". `ApplyHeaderEdit` in `pkg/fix_header.go` does not compute the checksum again; the help text says that the checksum is "auto-calculated on save". `flags 0` works only because it clears the clean flag, which switches the check off.
- With a damaged signature in the file, `header edit signature dcfh` refuses: "invalid signature: xxxx". So the one edit that would repair it is not possible.
- After that, `dcfhfix main header show` on the same file crashed with SIGSEGV ("unexpected fault address"). A repair tool has to read a damaged file safely; find out which access is not checked.

What header editing is for has to be decided first: a repair writes the right value for the file at hand, so most fields leave the user nothing to choose. The writer in `pkg/fix_header.go` is also a second one beside `TempIndexWriter`, which `CLAUDE.md` calls the only one.

`fixes pop` restores the index in the first case.

## Task: A shared ssh connection bypasses dcfh's own known_hosts

### UID: 6f42lfcZMAqaxF9tpY8UbA
### Task-Type: bugfix
### Priority: Medium

`docs/ssh-shell-mode.md` recommends `ControlMaster auto` with a `ControlPath` for all hosts. `sshAuthOpts` in `pkg/ssh_auth.go` sets `UserKnownHostsFile` and `StrictHostKeyChecking`, but no `ControlPath`. So dcfh uses the socket that the user's own ssh sessions use. While such a connection is open, ssh makes no new key exchange, and dcfh's own `known_hosts` is not looked at. The other way round, a connection that dcfh opened, with a host key accepted at first contact, serves the user's own ssh.

Both keep the host keys of dcfh and of interactive ssh less apart than the doc promises. Found by reading (Task 47), not tried against a host.

Possible fix: give dcfh its own `ControlPath`, for example below its config directory, which also makes the ssh setting in the doc unnecessary for speed. Consider the length limit of socket paths and who removes old sockets. Task 47 corrects the doc to say what happens now.

## Task: Decide how the docs are kept in step with the code

### UID: Seecr5YsOzctS3-CUFIX4A
### Task-Type: discovery
### Priority: Low

Between Task 17 and Task 47, 30 task commits went in before anybody compared the docs with the code. By then `CLAUDE.md` named functions and a recovery system that no longer existed.

Task 47 used a throwaway script that looks up every name, file and option that the current docs mention, and checks links and line references. It gives false alarms, so it needs a list of exceptions. Decide between:
- keeping the script and its list in the repository, as a make target or a check in CI;
- repeating the comparison by hand from time to time, starting from the commit that `docs/README.md` names as last checked;
- neither.

## Task: Correct wrong help texts and comments found in Task 47

### UID: 5qZX3O8MfIiFTYjstO8gYw
### Task-Type: chore
### Priority: Low

Task 47 changed no Go file. These texts are wrong:

- `dcfhfix` help calls the backup stack "FIFO". `fixes pop` takes the latest backup first.
- `dcfhfix` help suggests `header edit flags 0` and `flags 0x0001`. Both clear the clean flag, and an index without it is loaded without a checksum check. The examples should go, or say so.
- `dcfh` offers `--index-lock-timeout`, and the config has `index_lock_timeout`. The value is checked and stored (`ms.indexLockTimeout`), but nothing reads it. Remove both, or mark them as without effect.
- Comments name the ignore file `.dcfhignore` (`pkg/wire.go`). It is `.dcfh/ignore`.
- `dcfhfix` with `--dry-run` says "Would edit" or "Would remove" for a path that the real run does not find.

The JSON forms and the `dcfhfind` options belong to `1V1eycSTpAESDEnTJFhp8Q`.

## Task: dcfhfind --printf replaces directives inside file names

### UID: lSYee-8UnLl7oj6nEXJPJw
### Task-Type: bugfix
### Priority: Low

The `--printf` action (`pkg/filter.go`) puts the values into the format one directive after the other, in the random order of a map. A directive inside a value that is already in place, such as a file name, is then replaced too.

Tried: a file `odd%sname` came out as `odd2name` in 2 of 5 runs. A name with a backslash and an `n` is probably changed in the same way.

Fix: go through the format once, from left to right. `cmd/dcfhfind/DESIGN.md` warns of this and needs the warning removed. Found in Task 47.

## Task: dcfhfind exits with status 0 when an index cannot be loaded

### UID: eDq8U0TCi1_S3TGV2lYOLQ
### Task-Type: bugfix
### Priority: Medium

`RunFilter` (`pkg/filter_run.go`) turns the error of loading an index into a warning and returns no error, so `dcfhfind` exits with status 0. With `--nowarn` nothing is printed at all. A damaged index then looks like one without a match, also in `dcfhfind all --corrupt --validate`, which is meant to find damage.

Tried in Task 47 with two changed bytes in `main.idx`.

Decide: go on with the other indices, as now, but end with a status other than 0. Then correct "Security Considerations" in `cmd/dcfhfind/DESIGN.md`.

## Task: dcfhfix entry commands drop unreadable entries of a damaged index

### UID: tw79jSmDuZd7503NCT1riw
### Task-Type: bugfix
### Priority: High

`entry append`, and `entry edit` and `remove` if a path matches, write the whole index anew and leave out every entry that they cannot read, up to 100 (`pkg/fix_entry_workflow.go`). After an entry with a wrong size, the walk can lose its place, and all entries behind it are gone as well.

Tried in Task 47: an index of six entries, the size of the third one damaged, then `entry edit mode 0600 a`. Exit status 0, two entries left. The warnings go to stderr and `-q` hides them. The `.pre-fix` file and the backup still hold the old index. Since Task 48 a command without a match writes nothing.

Decide: refuse to write when entries would be lost, unless an option allows it. Then correct the warning in `cmd/dcfhfix/DESIGN.md`.

## Task: dcfhfix stores a time out of range as another time

### UID: fz3C0v_tLZSO2hBxr0FRoA
### Task-Type: bugfix
### Priority: Medium

`dcfhfix main entry edit mtime 1700000000000000000 a` reports success and stores a wrong time. `ParseTimeValue` in `pkg/fix_parse.go` takes any 64-bit number as Unix seconds, and `timeWall` in `pkg/time_encoding.go` shifts it into 34 bits without a check. The index can hold 1885 to about 2429. Dates outside that range wrap in the same way. Nanoseconds are the likely case: until Task 48 the help asked for them.

`file_size` also accepts a negative number.

`entry append` uses the same parsers, so refuse such values in the parsers, for both commands. Found by the reviewers of Task 48, by reading; not tried.

## Task: dcfhfix entry show does not print the inode

### UID: _QjvUQgA78X4_NqRe-I6Wg
### Task-Type: bugfix
### Priority: Low

`dcfhfix main entry show a` prints no `ino`, in neither format (`displayEntriesJSON` and `displayEntriesHuman` in `cmd/dcfhfix/main.go`). `entry append` takes the same JSON and stores 0 if `ino` is left out. So an entry that is shown, removed and appended again loses its inode without a message. `dedupByInode` in `pkg/dupes.go` takes entries with the same device and inode for one file, so two such entries can go missing from `dcfh dupes`.

Fix: print `ino`, then take the caution out of `cmd/dcfhfix/DESIGN.md`. Found by the reviewers of Task 48; tried there: the JSON has no `ino`.

## Task: dcfhfix entry append makes its backup before it checks the JSON

### UID: A5SVt3aTwvA3UJTMVdgtkQ
### Task-Type: bugfix
### Priority: Low

`RunFix` calls `backupSubject` before `runEntryAppend` parses the JSON. An `entry append` that is refused, for example because it got the whole output of `entry show --format=json`, has then already put a backup on the stack. After `entry remove` and a refused `entry append`, `fixes pop` brings back the index without the entry, and says that it worked. If both run in the same second, the second backup overwrites the first.

Parse the JSON first, then make the backup, as `entry edit` and `entry remove` do since Task 48. The bullet in `cmd/dcfhfix/DESIGN.md`, "Backup Management", then goes. `header edit` also makes its backup before its checks in `RunFix`; the command checks the value earlier.
