# Re-measure idle heap after streaming merge - Design
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1

## Goal
Measure the four run shapes with the Task 33 harness, changed only as far as b-requirements needs. Read the milestone 5 and 6 decisions from that one data set.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Key Decisions
### KD1 Reuse `rssprobe` through a committed patch
- **Decision**: Task 33's `tools/rssprobe.go` is copied to the scratchpad and patched there. The patch is committed as `34.4-.../tools/rssprobe-34.4.patch`. The Task 33 file is not touched (NFR5).
- **Rationale**: `rssprobe` already covers most of what FR1/FR2 and NFR3 need.
  - **Sampling**: VmRSS, RssAnon and RssFile; Rss of the index mappings from smaps; MemStats from `DCFH_PPROF`.
  - **Peak heap profile**: written to `heap-peak.pb.gz` each time VmRSS rises by 1 %.
  - **Peak checks**: kernel `Maxrss` (child `wait4`, the same source as NFT-1) and cgroup `memory.peak`.
  - **pprof ownership**: confirmed by cmdline plus `ownsPort`.
  - **Data safety**: the `underAny` path guards, and the `metasave`/`metarestore` manifest checks.
  - **Starting-state check**: `run --save/--expect-changes` checks change counts.
  - **Attribution**: `summarise`/`attribute()` applies the Task 33 (a)–(d) model and the 5 % peak check.

  A patch is reviewable and can be reproduced from the committed tree (NFR2). Task 33's audit trail stays intact.
- **Trade-offs**: the patch applies only to the exact Task 33 file. That file is frozen, so the patch cannot drift.
- **Rejected**:
  - a full copy (≈ 2,000 duplicated lines);
  - a new sampler, which would re-implement the guards and the ownership check;
  - editing Task 33's file in place.

### KD2 Patch scope (the only harness changes)
1. **Binary as parameters.**
   - The constants `dcfhBin` and `wantVersion` become package-level variables. `run` and `selfcheck` set them from the new flags `--bin` and `--want-version`.
   - All four uses take the flag value: `dcfhVersion`, the `run` argv, `diffCounts` (reached through `--save`), and selfcheck U8.
   - Both flags are required.
   - `--want-version` must be non-empty and contain `d51a0f33`.
   - Before anything executes the binary, `--bin` is checked:
     - an absolute path;
     - not a symlink (`Lstat`);
     - a regular file;
     - owned by the user;
     - not group- or world-writable.
2. **Subcommand.** `--cmd update|status` (default `update`) selects the argv subcommand. One `if cmd == "update"` guard covers the update-only checks:
   - `META/main.idx` was replaced;
   - `FileCount`;
   - the `--save`/`--expect-changes` diff.

   `--save`/`--expect-changes` together with `--cmd status` is rejected. For both commands, `postRun` still checks:
   - `Repository == root` (status JSON has `repository`);
   - exit 0 and parseable JSON;
   - `MainIdxSize`, which NFR2's ×`main.idx` figures need.
3. **One moment per breakdown** (FR1/FR2).
   - smaps is sampled on every tick. The `tickN%4` throttle is removed, so (c) comes from the same row as the peak.
   - In `attribute()`, the existing `nearest()` results for the pprof row and the `idx_rss` row must each be ≤ 1 row from the peak row.
   - |gap| must be ≤ 5 % of the peak.
   - Each failure adds a reason to `Note` in the existing `TrimPrefix` style.
   - The stale advice "rerun with --tick 250ms" becomes "rerun with --tick 100ms".
4. **HTTP timeout.** The pprof client timeout becomes `max(tick/2, 250ms)`, so a 100 ms tick still leaves time for `heap?debug=1` on a 400 MiB heap. Ticks may then stretch; each row keeps its real `t`.

Nothing else changes: the guards, `--env`, `--no-pprof`, `--memory-max`, and the `summarise` format.

### KD3 Binary at the baseline commit
- **Decision**:
  - build in a detached worktree at `d51a0f33` with `git worktree add --detach <scratch>/wt d51a0f33`, then `make build`;
  - pass the worktree's `dcfh` as `--bin`;
  - pass the version string it reports as `--want-version`. `.local-version` is gitignored, so the version takes the `-SNAPSHOT-d51a0f33` form.
- **Rationale**: the branch adds only docs since `d51a0f33`, but a build from `HEAD` would stamp a different commit. The worktree makes the binary's commit explicit.

### KD4 Setup once, then one committed driver
- **Setup** (`tools/measure.sh setup`, run once):
  1. `metasave fresh` from `synth/save-fresh`: the pre-mutation index from 34.3 NFT-1.
  2. Create `synth/tree/.dcfh` with `--bin init`, then `metasave init`.
  3. `metarestore init`, then a fresh `--bin update`, then `metasave clean`. The clean index then comes from the `d51a0f33` build.

  Saves go to `/var/tmp/dcfh-t33/saves/` (0700, `saveDir`). The one `rm` of `synth/tree/.dcfh` happens here, to a fixed absolute path.
- **Measure** (`tools/measure.sh run <label-suffix> [--env K=V]…`):
  - For `i` in 1..3, the four shapes run in turn (interleaved). Each starts from `rssprobe metarestore` (NFR3).

    | shape | restore | command | extra checks |
    |---|---|---|---|
    | fresh | `init` | `update` | — |
    | incremental | `fresh` | `update` | `--save fresh --expect-changes synth/mutate.json` |
    | status 10 % | `fresh` | `status` | `cache.idx` inode changed (stat before/after in the script) |
    | status clean | `clean` | `status` | — |

  - Every run is `rssprobe run --bin … --want-version … --cmd … --meta synth/tree/.dcfh --root synth/tree --tick 250ms`.
- **Script hygiene**:
  - bash with `set -euo pipefail`;
  - every variable quoted;
  - absolute paths only;
  - `init` only through `--bin`;
  - `--env` values are fixed literals in the script (`GOGC`, `GOMEMLIMIT`). The script stands alone; it does not depend on scratchpad scripts from 34.3.
- **Tick**: 250 ms. Under FR2's retry rule, a shape with 3 invalid runs is re-run once at 100 ms.

### KD5 Reading the results
- **FR1–FR3**:
  - `rssprobe summarise --redact` gives the per-run (a)–(d) and gap figures, and each label's median and range;
  - FR3 compares (b) for the worst valid run of each shape with 54.3 MiB.
- **FR5**: run `go tool pprof -top -sample_index=inuse_space` on the `heap-peak.pb.gz` of the worst valid status-10 % run.
  - Sites are taken in flat order until they cover ≥ 80 %.
  - A heap profile shows live objects at the last GC, whereas MemStats is current. The profile's `NumGC` and the peak row's `NumGC` are recorded so that any difference can be explained.
- **FR6**:
  1. **Static**: LSP incoming calls to `NewSkiplistWrapper` (`pkg/skiplist.go`), `buildSkiplistFromRefs` (`pkg/openref.go`) and `loadCacheIndex` (`pkg/index_loading.go`), traced back to the update, status and diff entry points.
  2. **Dynamic**: the same functions and the key-extractor closure, located in the peak profiles with `pprof -peek` to size them.
  3. **Other skiplist users** (dcfhfind, dupes, snapshot and file refs) are listed from step 1.
- **NFR1 overhead**: the medians of the profiled runs' `Maxrss` are compared with the NFT-1 table. A shape that differs by more than 10 % gets 3 extra `--no-pprof` runs.

### KD6 FR4 trial points (only if FR3 does not close)
- **`GOGC=50`**: the setting Task 33 measured (−13 %).
- **`GOMEMLIMIT`**:
  - Size: 1.25 × the largest (a) + (d) of any shape's worst valid run, rounded up to 16 MiB.
  - Why the largest: a single limit applies to all four shapes, so taking the largest keeps it above every shape's live use. Without that, the "every shape" clause in FR4 would fail by construction.
- **Thrashing**: a run counts as thrashing when the `num_gc` of its last `pprof_ok` row is more than 4× the unset run's median. `PeakNumGC` is not used here, because it stops at the last profile save.
- **How it runs**: each trial point is a separate `measure.sh run` (four shapes, 3 runs each) with that `--env` literal.

### KD7 Data handling (NFR4)
- **Where files live**:
  - run directories and saves: under `/var/tmp/dcfh-t33` (0700);
  - the patched source, the build worktree and the binaries: in the scratchpad.
- **What is committed**:
  - the `summarise --redact` tables;
  - the `pprof -top` site names with their figures;
  - the commands;
  - `tools/rssprobe-34.4.patch` and `tools/measure.sh`.
- **pprof cmdline endpoint**: only `rssprobe`'s ownership check reads it, as in Task 33.

## System Design
### Component Overview
- **`rssprobe` (patched copy)**:
  - saves and restores starting states with manifest checks;
  - runs one dcfh command in a `systemd-run` scope and samples it;
  - attributes the run.
- **`measure.sh`**: one-off setup, then restore-and-run sequencing (shapes × repeats × env).
- **`go tool pprof`**: allocation sites at the peak (FR5, FR6).
- **LSP call hierarchy**: static skiplist reachability (FR6).
- **`backlog-manager` and `/cwf-task-plan 34`**: record the outcome (FR7). The parent plan changes only through its skill.

### Data Flow
1. **Build**: a worktree at `d51a0f33` produces the `dcfh` binary (scratchpad).
2. **Patch**: the Task 33 `rssprobe.go` plus `rssprobe-34.4.patch` gives the patched probe (scratchpad).
3. **Setup**: `measure.sh setup` writes `saves/{fresh,init,clean}`.
4. **Measure**: for each run, `measure.sh run` calls `metarestore`, then `rssprobe run`. This writes `runs/<label>/rN/{timeline.csv, meta.json, heap-peak.pb.gz}`.
5. **Analyse**: `summarise --redact` and `pprof -top` produce aggregate tables, which go into `f-implementation-exec.md`.
6. **Record**: the decisions are written through `backlog-manager` and the parent `a-task-plan.md`.

## Interface Design
### `rssprobe run` / `selfcheck` (patched)
| flag | change |
|---|---|
| `--bin PATH` | new; required; checked before exec (KD2.1) |
| `--want-version STR` | new; required; non-empty and contains `d51a0f33` |
| `--cmd update\|status` | new (`run` only); default `update`; `status` rejects `--save`/`--expect-changes` |
| others | unchanged |

### `attribute()` validity (patched)
A run counts only if all of the following hold:
- `rm.Valid`;
- |sampled peak − Maxrss| ≤ 5 % of Maxrss;
- pprof is missing on fewer than 10 % of ticks;
- the pprof row and the `idx_rss` row are each ≤ 1 row from the peak row;
- |gap| ≤ 5 % of the peak.

## Constraints
- The binary is built from `d51a0f33` (b-requirements).
- Only the disposable corpus is touched:
  - `underAny` confines `--meta`, and `metarestore`'s destination, to `/var/tmp/dcfh-t33`;
  - the only raw delete is the fixed path in setup.
- `rssprobe` refuses to start while any dcfh process is running. A background snapshot timer therefore cannot overlap a run.
- **If the corpus is lost**:
  1. Run `rssprobe gen` with the `synth/gen.json` parameters (seed 33, 2,245,322 entries).
  2. Run a `--bin update` and `metasave fresh`.
  3. Run `mutate` with the `synth/mutate.json` parameters.
  4. Repeat setup steps 2–3.

  The `fresh` `main.idx` must be exactly 569,792,080 B, which `measure.sh setup` checks (`gen`'s own check allows ±25 %). Otherwise the comparison with 34.3 is void (NFR3).

## Decomposition Check
- [ ] **Time**: no
- [ ] **People**: no
- [ ] **Complexity**: no: a small patch, one script and the analysis
- [ ] **Risk**: no: data safety comes from `rssprobe`'s existing guards
- [ ] **Independence**: no

0 signals triggered.

## Validation
- [x] Plan review completed (4 reviewers)
- [ ] FR → KD mapping:
  - FR1/FR2 → KD2.3, KD4, KD5;
  - FR3 → KD5;
  - FR4 → KD6;
  - FR5/FR6 → KD5;
  - FR7 → Component Overview;
  - NFR3 → KD4;
  - NFR4 → KD2.1, KD4, KD7;
  - NFR5 → KD1.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 34.4
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Built as designed: the Task 33 harness patched (commit-pinned binary, status runs, per-tick smaps, adjacency and gap checks) and a driver script. Deviation: the base tick became 100 ms (f D4).

## Lessons Learned
- Reading smaps every tick was needed for a valid attribution; sampling it less often left rows too far from the peak.
