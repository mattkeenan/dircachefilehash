# update RSS memory usage - Design
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Design a measurement harness that attributes `dcfh update` peak RSS without changing production code, against a synthetic repo and a read-only copy of the `~matt` test bed.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Facts Verified Against the Codebase and Host
- **Test bed**: 2,245,322 entries, mean path 105 chars (max 347), so ≈254 B/entry in a 570 MB `main.idx`. Config: sha256, `hash_workers = 2`, symlinks `none`.
- **`--meta-dir` root resolution** (`pkg/metastore.go:473` `ResolveRepository`): a directory named exactly `.dcfh` takes its parent as root. A directory named `*.dcfh` reads `[repository] root` from its config (`pkg/config.go:352`), and **silently falls back to the parent** if that's missing (`:490`). So the test-bed copy is `home.dcfh` with `root = ~`, and the root is verified before every run.
- **Meta-dir self-skip uses the path** (`pkg/scan.go:177`). With an external copy, the real `~matt/.dcfh` would be walked, so the copy's `ignore` adds `/.dcfh/` (go-git gitignore matcher, `pkg/ignore.go:65`), checked after the first run.
- **`update` writes only to the meta dir**, never the tree. The synthetic tree is therefore mutated once, and runs repeat by restoring the meta dir alone.
- **Other writers of `~matt/.dcfh`**: `dcfh-snapshot@{daily,weekly,monthly}` user timers (≈02:10, 03:02, 04:16), plus ad-hoc dcfh use (`cache.idx` written at 14:12 today).
- **Host**: `/tmp` is tmpfs, `/var/tmp` is btrfs. No `/usr/bin/time`. `systemd-run --user --scope -p MemoryMax=… -p MemorySwapMax=0` works.
- **Profiling surface** (`cmd/dcfh/dcfh.go:16`): `DCFH_PPROF=1` serves `localhost:6060`. A bind failure is only logged, and dcfh keeps running.
- **Phase anchors**: load `collectEntryRefs` (`pkg/index.go:393`) under `pkg/index_loading.go`; walk `scanPathRecursive` (`pkg/scan.go`); compare `pkg/hwang_lin.go`; hash `HashFile`/`HashFileInterruptible` (`pkg/hash.go`), not the long-lived `hashWorker` frame (`pkg/algorithm_hash_manager.go:308`); write `TempIndexWriter.WriteSerialised` (`pkg/temp_index_writer.go:227`, which takes the whole merged set) and `EntrySerialiser` (`pkg/pipeline.go:60`).
- **Throwaway Go pattern**: `cmd/dcfh/generate_version.go` uses `//go:build ignore` + `go run file.go`, so it stays out of `./...` builds, tests and lint.

## Key Decisions
### Architecture Choice
- **Decision**: one throwaway Go program, `rssprobe.go` (`//go:build ignore`, stdlib only), in the task dir's `tools/`, run with `go run`. Subcommands: `gen`, `mutate`, `snapshot`, `run`, `summarise`, `guard`. Profile analysis uses `go tool pprof`.
- **Rationale**: it matches the repo's language (no Python anywhere in the repo), and `syscall.Wait4` gives `Rusage.Maxrss`. One file owns the paths, the run-dir layout, launch, sampling and reaping, so there are no PID races. No production changes (NFR3).
- **Location**: the task dir, because it is discovery tooling. If the findings show ongoing value, promoting it to `scripts/` (next to `diagnose-status.sh`) is proposed as an FR6 follow-up, not done here.

### Rejected Alternatives
- **`DCFH_MEMPROFILE`**: captures at exit after `runtime.GC()`, which misses the peak.
- **`scripts/benchmark-vs-git.sh` generator**: bash `dd`, sized by bytes, too slow for 2.25M files. Only its approach (fixed 10% change list) is reused.
- **`createBenchmarkDataset` / `generateDeterministicData` (`pkg/benchmark_test.go:58-168`)**: short fixed paths (`levelN_dirM/file_%06d.dat`), far from the test bed's mean of 105, and only reachable from test code.
- **`BenchmarkMemoryUsage` (`pkg/benchmark_test.go:468`)**: measures in-process `MemStats.Alloc` after GC, which is not RSS and not the CLI process.
- **Resetting the tree per run** (btrfs subvolumes, `cp -a`, a restore subcommand): unnecessary, because the tree is mutated once.
- **`--dry-run`**: `update`/`status` don't honour it.
- **`GODEBUG=gctrace=1`**: MemStats `NumGC` covers what the FRs need.

## System Design
### Component Overview (`rssprobe.go` subcommands)
- **`gen --seed S --entries N --out DIR`**: deterministic tree with path lengths drawn to match the test bed (mean ≈105, tail to ~350). Files are 0–4 KiB, because index size depends on entries and paths, not bytes. Mtimes come from the seed. Checks free space first.
- **`mutate --seed S --fraction 0.10 DIR`**: changes a fixed 10% (8% modified, 1% added, 1% deleted). Writes a `.mutated` marker outside the tree and refuses to run if one exists.
- **`snapshot save|restore NAME META`**:
  - `save` copies the meta dir to `snapshots/NAME/` with a manifest (sorted file list + sha256).
  - `restore` **deletes** the meta dir, recreates it from the snapshot (`cp -a --reflink=auto`), then checks the file list and every hash against the manifest. Any leftover from an earlier or killed run (temp `*.idx`, a new `ignore`, snapshot or recovery dirs) is gone.
- **`run --label L --meta META --root ROOT [--tick 1s] [--no-pprof]`**:
  1. Pre-flight:
     - `localhost:6060` is free.
     - No other `dcfh` process is running (`/proc` scan).
     - For an external meta dir, the config's `root` equals `ROOT` (fail closed).
  2. Child environment: built explicitly from `os.Environ()`, with every `DCFH_*` and `GO*` variable removed, then `DCFH_PPROF=1` added (unless `--no-pprof`). The final environment is recorded.
  3. Launch: `systemd-run --user --scope -q --unit=dcfh-t33-<label>-<n> -p MemoryMax=32G -p MemorySwapMax=0 -- /usr/bin/dcfh --meta-dir META update`. Arguments are a list, cwd is `ROOT`, stdout goes to `stdout.log` and stderr to `stderr.log`. `defer` stops the unit if the runner exits early.
  4. Ownership check: `/debug/pprof/cmdline` must match the child's argv, and the listening socket's inode must be in `/proc/<pid>/fd`. Otherwise abort.
  5. Each tick:
     - `/proc/<pid>/status` (`VmRSS`, `RssAnon`, `RssFile`, `RssShmem`).
     - `/proc/<pid>/smaps`: sum the Rss of every mapping whose path is `META/main.idx`/`cache.idx` or a temp index, with or without a ` (deleted)` suffix.
     - `heap?debug=1` for MemStats.
     - `goroutine?debug=1` for the phase.
     - On a new VmRSS high, save `heap-peak.pb.gz` with its `NumGC`.
     - Also save `heap-final.pb.gz`.
  6. Exit race: `ENOENT`/`ESRCH` on `/proc` or connection refused on pprof means the process ended, so the last sample is marked partial.
  7. Reap: `Wait4` gives `Maxrss` and the exit status. The scope's `memory.peak` is read before stop as a second, upper-bound peak (it includes page cache).
  8. Writes `meta.json`.
- **`summarise RUNDIR…`**:
  - Per run: checks the peak is within ≤5% of `Maxrss`. If not, the run is marked **invalid**, to be rerun with `--tick 250ms`.
  - Per run: FR4 split at the peak tick, multiples of `main.idx`, the gap, phases, and the changed-entry counts parsed from `stdout.log`. Non-gctrace stderr lines are surfaced.
  - Across runs: median and spread.
- **`guard before|after`** (test bed):
  - `before`: no dcfh running, sha256 + `stat` of `~matt/.dcfh/**`, timer schedule, marker file.
  - `after`:
    - Re-hashes and diffs.
    - Runs `find ~ -newer marker -name '*dcfh*' -o -name '*.idx'`, pruning the real `.dcfh` as the hash check covers it.
    - Lists the dcfh processes that started in the window. On a mismatch it reports whether another dcfh ran, so a legitimate write is told apart from a harness leak.
    - Exits non-zero on any unexplained change.

### Data Flow
1. **Synthetic setup**: `gen` → `/var/tmp/dcfh-t33/synth/tree`; `dcfh init` → `snapshot save synth-fresh`.
2. **Fresh runs**: (`snapshot restore synth-fresh` → `run`) ×3, then ×3 more with `--no-pprof` (NFR1 overhead/variance).
3. **Incremental**: one `update` from synth-fresh → delete `cache.idx` → `snapshot save synth-incr` → `mutate` once → (`snapshot restore synth-incr` → `run`) ×3.
4. **Test bed**:
   - `guard before`.
   - Copy `main.idx`, `cache.idx`, `config` (+ `root`) and `ignore` (+ `/.dcfh/`) into `/var/tmp/dcfh-t33/testbed/home.dcfh`, then `dcfhfind --validate` on the copies.
   - `snapshot save tb`.
   - (`restore` → `run`) ×3, kept clear of the timer windows. After the first run, check that the copy's new `main.idx` has no `.dcfh/` paths.
   - `guard after`.
5. **Analysis**: `summarise` + `go tool pprof -top -sample_index=inuse_space heap-peak.pb.gz`, written as aggregates to the g-/j- files (test bed: function names only).

### Attribution Model (FR4)
At the peak tick:
- (a) heap in use = `HeapInuse`
- (b) retained idle = `HeapIdle − HeapReleased`
- (c) index mappings = Σ smaps Rss of index mappings (incl. `(deleted)`)
- (d) runtime + other = `StackInuse + MSpanInuse + MCacheInuse + GCSys + OtherSys + BuckHashSys` + (`RssFile − (c)`) for binary/libc pages. Anonymous mappings are never split by smaps, because Go arenas can't be told apart there.
- gap = VmRSS − (a+b+c+d), reported. The Go terms are virtual sizes, so a negative gap means memory reserved but not touched, which is itself a finding.

pprof sites are **live at the last GC** (`NumGC` recorded with the profile). They explain the make-up of (a), but they are not added to the same tick's MemStats.

Phases (anchors above): `load`, `walk`, `compare`, `hash`, `write`, `unknown`. The pipeline is concurrent, so most ticks carry several labels. Per-phase attribution is stated as "dominant at the time of the peak", not exclusive.

### Hypotheses Checked Explicitly (FR4 AC)
- **H1 `Refs []binaryEntryRef`** (`pkg/index_value.go:12`): expect ≈16 B × entries per retained index (≈36 MB for 2.25M) under the loader in `heap-peak`.
- **H2 retained mapping pages**: (c) at the peak against index size. `MADV_COLD` can only help reclaim under pressure, not the peak.
- **H3 write-phase heap scaling**: `WriteSerialised` takes the whole merged set. Fresh vs incremental separates heap that scales with **total** entries (serialising every entry) from heap that scales with **changed** entries (`BEScanEntry`).
- **H4 GC headroom**: if (b) plus the gap is a large multiple, record it, plus one labelled GOGC/GOMEMLIMIT extra (NFR2).

## Interface Design
### Run directory (`runs/<label>-<n>/`)
- `meta.json`: `{label, version, argv, env (full, scrubbed), gomaxprocs, hash_workers, tick, unit, entries_main, changes{modified,added,deleted}, start, end, exit, maxrss_kb, cgroup_peak_kb, last_sample_partial, valid}`
- `timeline.csv`: `t_s, vmrss_kb, rss_anon_kb, rss_file_kb, rss_shmem_kb, map_index_kb, heap_inuse, heap_idle, heap_released, stack_inuse, mspan_inuse, mcache_inuse, gc_sys, other_sys, buckhash_sys, num_gc, phases`
- `heap-peak.pb.gz`, `heap-final.pb.gz`, `goroutine-peak.txt`, `stdout.log`, `stderr.log`

### Paths and Permissions
- Root `/var/tmp/dcfh-t33/` is created with `Mkdir(0700)`, **failing if it exists**. On reuse it must be owned by the current user, have mode 0700 and not be a symlink, and the same rule applies to `snapshots/` and every restore target. Layout: `synth/`, `testbed/` (raw, never committed), `snapshots/`, `runs/`.
- Task dir: `tools/rssprobe.go`, synthetic aggregates, and redacted test-bed aggregates. Test-bed `stdout.log`/`stderr.log`, goroutine dumps and `cmdline` never leave `/var/tmp/dcfh-t33/testbed/`. `goroutine?debug=2` (argument words) is never used.

## Constraints
- Sequential runs only (fixed pprof port, checked).
- `MemoryMax=32G` against 123 GB. An OOM kill is a recorded result.
- `/var/tmp/dcfh-t33/` is deleted at task close (NFR4).

## Decomposition Check
- [ ] **Time**: >1 week? No
- [ ] **People**: >2 people? No
- [ ] **Complexity**: 3+ distinct concerns? No
- [ ] **Risk**: high-risk components needing isolation? No (test bed touched only through a guarded copy)
- [ ] **Independence**: separable parts? No

0 signals triggered.

## Validation
- [x] Design review completed (4 plan reviewers; findings applied)
- [ ] Integration points verified at exec (`--meta-dir` external root, `/.dcfh/` ignore, pprof ownership)

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 33
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Design followed; one change: dcfh runs with cwd = META for external meta dirs, plus a "main.idx replaced" post-run check (f-implementation-exec.md Step 8).

## Lessons Learned
`--meta-dir` resolution was "verified" by reading `ResolveRepository`; the CLI never reaches it for `update` because of `DisableFlagParsing`. Verify behaviour by running it.
