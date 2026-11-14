# update RSS memory usage - Implementation Plan
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Build the `rssprobe` harness from the design, run the synthetic and test-bed measurements, and record the attribution and candidate fixes.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Facts Checked for This Plan
- `dcfh update` reports no change counts; `--json` gives `{Repository, FileCount, TotalSize, TimeElapsed}` (`cmd/dcfh/update.go:112`). Change counts come from a post-run index-to-index diff on the restored copy, using **plain file paths** (Task 32 `<path>.idx` refs, not `snapshot:` refs): `dcfh --meta-dir M diff <ws>/saves/NAME/data/main.idx <M>/main.idx --json`.
- `Repository` in the update JSON is the resolved root (post-run root check).
- The pre-commit hook gofmts staged `*.go`, runs `gopls check` on them, `golangci-lint --new ./...` and `go test -race ./...`. The precedent for a `//go:build ignore` throwaway is `cmd/dcfh/generate_version.go`.
- Units: `Rusage.Maxrss` is KiB on Linux; `/proc` `kB` is KiB too. Both are normalised to bytes.

## Supersedes c-design-plan (review outcomes)
- The harness subcommand `snapshot` is renamed `metasave`/`metarestore` (clash with `dcfh snapshot`); the workspace dir is `saves/`.
- `heap-final.pb.gz` is dropped (unused); only `heap-peak.pb.gz` is kept.
- `meta.json` records **environment variable names** removed/added and the effective `GOGC`/`GOMEMLIMIT`/`GOMAXPROCS`, never other values.
- `memory.peak` is an upper bound only (it includes page cache), never compared with `Maxrss`.

## Files to Modify
### Primary Changes
- `implementation-guide/33-discovery-update-rss-memory-usage/tools/rssprobe.go` (new; `//go:build ignore`; `package main`; stdlib only): `selfcheck`, `pathhist`, `gen`, `mutate`, `metasave`, `metarestore`, `run`, `summarise`, `guard`
- `implementation-guide/33-discovery-update-rss-memory-usage/tools/pathhist.json` (new; aggregate bucket counts only)

### Supporting Changes
- `BACKLOG.md`: update the two memory entries (MADV_COLD; retained `Refs`) with measured numbers, and add ranked follow-ups, via `/cwf-backlog-manager`
- No production code, `scripts/` or Makefile changes

## Implementation Steps
### Step 1: Scaffold and hook check
- [ ] `tools/rssprobe.go` with `//go:build ignore`, dispatcher and `selfcheck` stub; `go run tools/rssprobe.go selfcheck` exits 0.
- [ ] Commit it alone to prove the hook (gofmt/gopls/lint/test) accepts it.

### Step 2: Workspace guard and meta saves
- [ ] `const ws = "/var/tmp/dcfh-t33"`.
- [ ] `secureDir(p)`: `Mkdir(0700)`. If `p` exists, it must be owned by our uid, have mode 0700 and not be a symlink (`Lstat`).
- [ ] `underWS(p, sub)`: `Abs` + `EvalSymlinks` of the deepest existing ancestor, cleaned, and must have the prefix `ws/sub/` (with separator). It is called **before every write, `RemoveAll` or copy**, in every subcommand. Synthetic paths must be under `ws/synth/`, test-bed paths under `ws/testbed/`, saves under `ws/saves/`. `NAME` must match `^[a-z0-9-]+$`.
- [ ] `metasave NAME META`: `cp -a --reflink=auto -- META ws/saves/NAME/data`, plus `manifest` (sorted relative paths + sha256 + size).
- [ ] `metarestore NAME META`: `underWS` check, `RemoveAll(META)`, copy back, then re-hash and compare file list and hashes to the manifest (fail on any difference).

### Step 3: Generator
- [ ] `pathhist`: reads paths on **stdin** and writes only length-bucket counts (10-char buckets) + total to `tools/pathhist.json`. Invoked as `cd ~ && dcfhfind main --printf '%p\n' | go run …/rssprobe.go pathhist` (read-only; no path list ever written to disk).
- [ ] `gen --seed 33 --entries N --hist tools/pathhist.json --out ws/synth/tree`:
  - Refuses a non-empty `--out`.
  - Predicts `main.idx` size from the histogram, using the `BESizeFromPathLen` formula reproduced locally plus header and footer, and fails if the prediction is outside ±25% of 570 MB.
  - Checks `Statfs` free space and inodes.
  - Seeded name parts produce paths per bucket; files are 0–4 KiB of seeded bytes; `mtime = base + i`.
- [ ] `mutate --seed 33 --fraction 0.10 ws/synth/tree`:
  - Refuses if `ws/synth/.mutated` exists.
  - **Writes the marker first.**
  - Then: 8% overwritten + new mtime, 1% new files, 1% unlinked.
  - Writes the actual counts to `ws/synth/mutate.json`.

### Step 4: Runner
- [ ] Flags: `--label`, `--meta`, `--root`, `--tick 1s`, `--no-pprof`, repeatable `--env K=V` (applied after stripping, for the H4 extra), `--expect-changes FILE` (synthetic incremental).
- [ ] Pre-flight:
  - No `/proc/*/comm == dcfh`.
  - Unless `--no-pprof`, `net.Listen("tcp","localhost:6060")` succeeds and is closed.
  - External meta dir: `[repository] root` in its config equals `--root`.
- [ ] Record `/usr/bin/dcfh --version` (expected `v0.13.32-LOCAL-ea18ad68`).
- [ ] Environment: `os.Environ()` minus `DCFH_*`/`GO*`, plus `DCFH_PPROF=1` (unless `--no-pprof`), plus `--env`. `meta.json` gets the removed/added names and the effective GO knobs.
- [ ] Launch: `exec.Command("systemd-run","--user","--scope","-q","--unit="+unit,"-p","MemoryMax=32G","-p","MemorySwapMax=0","--","/usr/bin/dcfh","--json","--meta-dir",meta,"update")`.
  - `Dir = root`; stdout and stderr are `*os.File`, so exec starts no copy goroutines.
  - Started with `cmd.Start()` only (never `cmd.Wait`).
  - `defer systemctl --user stop unit`.
- [ ] Ownership (pprof runs only):
  - Poll `/debug/pprof/cmdline` until it matches argv (5 s timeout).
  - Confirm the 6060 listen-socket inode (`/proc/<pid>/net/tcp`) is among the `/proc/<pid>/fd` links.
  - Otherwise kill and abort.
  - `--no-pprof` relies on the direct pid (the scope execs in place).
- [ ] Sampler loop (ticker), ending **only** when `Wait4(pid, WNOHANG)` reports exit (a zombie keeps `/proc/<pid>` valid until reaped):
  - `status` (VmRSS, RssAnon, RssFile, RssShmem) and `smaps_rollup` every tick.
  - Full `smaps` for index mappings (path under META or a temp index, optional ` (deleted)`) every tick at 1 s, and every 4th tick below 1 s.
  - HTTP fetches with a timeout of tick/2. A timeout or refusal marks that tick's pprof fields missing, and `/proc` sampling continues.
  - Fetches: `heap?debug=1` for MemStats, `goroutine?debug=1` for phases.
  - On a new VmRSS high, save `heap-peak.pb.gz` (+ `NumGC`) and `goroutine-peak.txt`.
  - `memory.peak` from the scope cgroup each tick, plus once more immediately after `Wait4` reports exit, before the deferred stop.
- [ ] Reap: `Maxrss`, exit code/signal; OOM = SIGKILL plus an `oom_kill` increase in the scope's `memory.events`. A non-zero/signalled exit sets `valid=false` (or `oom`) and skips the post-run steps.
- [ ] Post-run (valid only):
  - Parse the update JSON; `Repository` must equal root.
  - Run the change-count diff against the meta save used for the restore (fresh: added = FileCount).
  - `--expect-changes`: counts must match `mutate.json` within ±1%.
  - Test bed: deletions over 5% of entries make the run invalid.
- [ ] Write `meta.json` (incl. tick, version, unit) and `timeline.csv`.

### Step 5: Summariser
- [ ] Per run:
  - Peak VmRSS tick, `|peak − Maxrss| ≤ 5%` in bytes (else `valid=false`, advise `--tick 250ms`).
  - FR4 split (a)–(d) + gap; multiples of `main.idx` size.
  - Phases at the peak.
  - stderr: synthetic prints the lines; `--redact` (test bed) prints a line count only.
- [ ] Per label: median and min/max over valid runs; Markdown table on stdout.

### Step 6: Guard
- [ ] State is fixed at `ws/testbed/guard/` (`secureDir`).
- [ ] `guard before`:
  - Refuses if a dcfh process is running, or if a `dcfh-snapshot@*` timer is due within 2 h.
  - Stores the sha256 and stat of every file under `~matt/.dcfh`, plus the marker.
- [ ] `guard after`:
  - Re-hashes and diffs.
  - Walks `~` for files newer than the marker matching `*dcfh*`/`*.idx` (pruning `.dcfh`).
  - Writes the detail to `ws/testbed/guard/after.txt`.
  - Prints counts and PASS/FAIL only, naming whether a timer fired in the window.

### Step 7: Measurements (synthetic)
- [ ] `secureDir ws`, `ws/synth`, `ws/saves`. Run `pathhist`, then `gen` with N = 2,245,322 (the size prediction must pass).
- [ ] `dcfh init ws/synth/tree` (internal `.dcfh`, root = tree), then `metasave synth-fresh ws/synth/tree/.dcfh`.
- [ ] Fresh runs, each preceded by `metarestore synth-fresh`:
  - Run 1: also confirms `main.idx` is within ±25% of 570 MB.
  - Runs 2–3.
  - 3× `--no-pprof` (NFR1 variance and overhead).
- [ ] Incremental:
  - From synth-fresh, one plain `update`, delete `cache.idx`, `metasave synth-incr`.
  - `mutate` once.
  - 3× (`metarestore synth-incr` → `run --expect-changes ws/synth/mutate.json`).
- [ ] `summarise`; `go tool pprof -top -sample_index=inuse_space` and `alloc_space` on each `heap-peak.pb.gz`.

### Step 8: Measurements (test bed)
- [ ] `guard before` (refuses near the timers).
- [ ] With no dcfh running, copy into `ws/testbed/home.dcfh` (0700): `main.idx`, `cache.idx`, `config` (+ `[repository] root = ~`), `ignore` (+ `/.dcfh/`).
- [ ] The copy's index sha256 values must equal those in `guard before`. Run `dcfhfind --validate` on both copied `main.idx` and `cache.idx`.
- [ ] `metasave tb` → 3× (`metarestore tb` → `run`). After run 1, `dcfhfind` on the copy's new `main.idx` with `--path '.dcfh/*'` must print nothing.
- [ ] `guard after` → PASS.

### Step 9: Analysis and findings
- [ ] Attribute; check H1–H4 with numbers; compare the test bed with the synthetic runs scaled by entries (±20%).
- [ ] Record aggregates (no `~matt` paths) in `f-implementation-exec.md` Actual Results.
- [ ] Rank candidate fixes; update BACKLOG via `/cwf-backlog-manager`.
- [ ] Optional labelled H4 extra: `run --env GOGC=50` (or `GOMEMLIMIT`) on synthetic incremental.

### Step 10: Cleanup
- [ ] `RemoveAll ws` after the findings are committed (NFR4), confirmed with `ls`.

## Code Changes
New files only. Interface sketch:

```go
//go:build ignore

// rssprobe: throwaway task-33 harness for dcfh update RSS attribution.
package main

func main() // selfcheck | pathhist | gen | mutate | metasave | metarestore | run | summarise | guard
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

**If you must defer work**:
1. Get user approval with clear rationale
2. Update success criteria to reflect descoped work
3. Create follow-up task immediately
4. Document deferral in Actual Results section

## Decomposition Check
- [ ] **Time**: >1 week? No (≈1–2 days)
- [ ] **People**: >2? No
- [ ] **Complexity**: 3+ concerns? No
- [ ] **Risk**: isolation needed? No
- [ ] **Independence**: separable? No

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 33
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All steps executed; deviations (300k integration repo, 250 ms ticks, OOM classification) in f-implementation-exec.md.

## Lessons Learned
Sampling interval must be chosen against the phase length: 1 s ticks missed the fresh-run peak.
