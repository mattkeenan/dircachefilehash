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

## Task: Refresh stale sections of CLAUDE.md

### UID: L2ishs89WDnnFwn_Nfn-Sw
### Task-Type: chore
### Priority: Medium
### Identified in: Task 28 retrospective; Task 35

Doc-only. (1) The dcfhfix examples still document the pre-28.2 surface (scan/header example syntax); the shipped surface is the header|entry|fixes families, so match dcfhfix --help (Task 28). (2) The Security Review section describes one cwf-security-reviewer-changeset agent. Since CwF v2.0.328 six changeset lenses run after implementation-exec (security, best-practice, improvements, robustness, misalignment, privacy), and six plan lenses run too. .githooks/pre-commit also runs CwF hook parts, and there are new commit-msg and post-checkout hooks. Describe these, and the privacy gate once it is enabled (Task 35).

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

## Task: A failed filesystem scan can be mistaken for an empty tree

### UID: B2zncaxt_na-alnrACpvZQ
### Task-Type: bugfix
### Priority: High
### Identified in: Task 37

`FilesystemScanIterator.startScan` stores the walker's error after `Walk` has returned, but every walker closes the result channel before it returns. The reader can see the closed channel first, find no error, and treat the failed scan as a finished one. If the scan failed at the start, the tree looks empty.

Measured with a walker that always fails: the error was lost 7 times in 2,000 under the race detector, which also reports the data race, and 0 times in 200,000 without it. By reading the code, an update that hit it would write `main.idx` without the files the scan did not reach, and report success.

Fix: make the error visible before the reader can see the end of the scan, for example by letting the iterator close the channel after it stores the error.

Found while planning Task 37, which does not fix it.

Also found in Task 42, by reading only: errors below the start of the scan are dropped as well. `statAndFilter` and `enqueueDirChildren` in `pkg/scan.go` skip a path whose `Lstat` or `ReadDir` fails, whatever the error is. The files below a directory that cannot be read then count as deleted, and an update leaves them out of `main.idx`. Only "does not exist" should count as gone.

Task 40 (`a4c2afba`) has fixed the first part of this entry: `getNextScannedFile` in `pkg/iterator_filesystem.go` now waits for the walker to return before it reports the end of the scan. What remains is the unreadable path or directory described above.

Shell mode has the same fault, found in Task 42 by reading only: `buildFindPipeline` in `pkg/wire_client_shell.go` sends the errors of `find` to `/dev/null` and returns the exit status of `sort`. A `find` that fails, for example one without `-printf`, looks like an empty tree.

## Task: Files left without a hash are reported as success and never repaired

### UID: Mq7VI6gjUT1peZ0JrsFNww
### Task-Type: bugfix
### Priority: High
### Identified in: Task 37

Two faults that together can leave files without a hash for good.

1. `hashPool.worker` (`pkg/hash_pool.go`) drops every hashing error and lets the entry through with an empty hash. For one unreadable file that is the intended behaviour. It also happens when the whole ssh connection is lost: every remaining file gets an empty hash, `main.idx` is replaced, and the update reports success.
2. `needsHash` (`pkg/binary_entry_interface.go`) compares metadata only. An unchanged file whose entry has no hash is carried forward, so a later update does not fill it in. This affects local repositories too.

Seen while planning Task 37: before its fix, an update of an ssh repository through the library reported success with no hash for any of 50 files. Task 37 fixes that cause, but a connection that drops for another reason still ends this way.

Decide: should a lost connection fail the update and leave `main.idx` alone, and should an update hash entries that have none?

Also found in Task 40, by reading only: an interrupted `status` on an ssh repository. Ctrl-C reaches the `ssh` process as well. If it ends before dcfh has cancelled its own context, the hashes under way fail as ordinary errors, and their entries can reach the kept `cache-<timestamp>.idx` with empty hashes. Later runs trust them, because they compare metadata only. Treating a cached entry with an empty hash as a miss in the sink's lookup (`emitHashed`) would cover this, a dropped connection and an unreadable file, for `status`.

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

## Task: update accepts path arguments that it cannot use

### UID: JrU1x-sqeDknF76jgjK4GA
### Task-Type: bugfix
### Priority: Medium
### Identified in: Task 42

Seen on `f8e90aa6` while planning Task 42, which stops these cases from emptying `main.idx` but still accepts them:

- `dcfh update nothere` reports success, although nothing has that name on disk or in the index.
- A relative path is read from the repository's root, not from the current directory. `cd in; dcfh update a.txt` looks for `a.txt` at the root and reports success.

Decide: read relative paths from the current directory, as git does, and refuse a path that names nothing on disk or in the index.

## Task: An ssh scan finds files that a local scan skips

### UID: 3n3TljbguIxB0dq4x2DH7Q
### Task-Type: bugfix
### Priority: Medium

Found in Task 42 by reading the code, not tried:

- `--ignore`: `wireWalker.Walk` sends the lines of the ignore file only. The `--ignore` expression is read by the local scan alone, so `dcfh update --ignore --name '*.tmp'` on an ssh repository still records the `.tmp` files.
- `.dcfh`: neither `dcfh remote` nor shell mode skips a `.dcfh` directory in the remote tree. There is one when the remote tree is a local dcfh repository too.
- `--symlinks`: neither side follows a symlink, whatever the option says. `ScanRequest.Symlinks` is sent, and marked as reserved.

The first two can be filtered where the reply is read (`pkg/walker_wire.go`), which covers both kinds of remote side and older remote programs. For the third, say in the help text that it has no effect over ssh, or refuse it there.

Two more, also by reading only. Both leave entries without a hash in `main.idx`:

- Directories: both kinds of remote side send a record for each directory, with `Kind` set to `dir`. `wireWalker.Walk` does not look at `Kind`, so directories become index entries. A local scan records none.
- Symlinks: `hashEntry` in `pkg/hash_pool.go` hashes the target of a symlink by reading the link below `ms.RootDir` on the local machine. For an ssh repository that is the ssh address, so it fails. The reply already carries the target in `LinkTarget`.

Names that are not valid UTF-8, with `dcfh remote` only: the reply is JSON, and Go's encoder replaces each invalid byte with U+FFFD. The name is then recorded wrongly and cannot be hashed. Two such names can become the same one, or change their order, and Task 42 makes the command fail on such a reply. Shell mode passes the bytes on as they are. A cure needs a new field in the protocol, which older remote programs do not send.

## Task: A very long file path makes main.idx unloadable

### UID: h8dKO4dp-oUROShDLHEEww
### Task-Type: bugfix
### Priority: Medium

Found in Task 42 by reading the code, not tried.

The loader refuses an index that has an entry larger than 4096 bytes (`validateEntryChaining` in `pkg/index.go`, and `pkg/format/codec.go`). Nothing that writes an index checks this. A path of about 3950 bytes relative to the repository, which Linux allows, makes such an entry. The update reports success, and the next command cannot load `main.idx`. An update without a path then starts from an empty index, and the old record is gone.

Task 42 refuses such a name when it comes from a remote side. A local scan still accepts it.

Decide: raise the limit to what Linux allows, or skip or refuse the file with a message. Whichever it is, the writer should not write an entry that the loader refuses.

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
