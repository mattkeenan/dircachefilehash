# Re-measure idle heap after streaming merge - Implementation Execution
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status when complete

## Outcome
`main.idx` = 569,792,080 B = 543.4 MiB (2,245,322 entries). Binary `v0.13.23-SNAPSHOT-d51a0f33`, built with go1.27.4 (the `go.mod` toolchain; floor `go 1.26.0`), `GOAMD64=v1`, no `GOEXPERIMENT`, so the toolchain's default GC. The GC and scavenger figures here (idle heap, `GOGC` and `GOMEMLIMIT` effects) apply to that toolchain and should be re-measured after a toolchain bump.

- **Milestone 5: not closed by FR3; FR4 inconclusive; no code change recommended.**
  - (b) in the worst valid run is 96.5 MiB (0.18×) for incr and 92.2 MiB (0.17×) for statusclean. Both are above the 54.3 MiB threshold.
  - (b) is GC headroom on the live heap during walk/compare: (a)+(b) stays at ≈145–150 MiB while the split moves with the GC cycle. It is not garbage freed at a phase boundary, so "return freed heap between phases" would not reach it.
  - BACKLOG item re-scoped to "Evaluate a lower default GOGC for update and status" (Low).
- **Milestone 6: re-scoped, not built as specified.**
  - Of the four shapes, only status10 holds a loaded-index skiplist at its peak: the cache, via `loadCacheIndex`. It takes 47.5 MB of the 121.5 MB in use, of which 19 MB are cloned keys.
  - Streaming the cache like main removes the whole structure. New item "Stream cache.idx through the sorted-refs iterator" (Medium); "Zero-copy skiplist keys" demoted to Very Low.
- **New contributor**: the status10 peak (≈400–420 MiB) occurs in the last ≈100 ms of the run, after compare, while the 23.6 MB `--json` result is produced. New item "Find and remove the status --json end-of-run memory spike" (Medium).

## Actual Results

### Step 1: Preconditions
- No dcfh process running.
- Next `dcfh-snapshot@` timer was 3 h 25 min away; all runs finished well inside that window.
- Corpus present:
  - `save-fresh/main.idx` is 569,792,080 B;
  - the directories are owned by the user and mode 0700;
  - 1.3 TB free.

### Step 2: Baseline binary
- `DCFH_VERSION_OVERRIDE` was unset.
- `git worktree add --detach $S/wt d51a0f33`, then `make -C $S/wt build`.
- `$S/wt/dcfh --version` reports `v0.13.23-SNAPSHOT-d51a0f33`.
- `git diff --stat d51a0f33 HEAD -- pkg cmd go.mod go.sum Makefile` is empty.

### Step 3: Patched probe
`tools/rssprobe-34.4.patch` has 465 lines.

**Red**: the U9/U10 tests were added with stub APIs: `setBin` assigns without checks, `--cmd` is parsed but unused, and `initmeta` returns nil. Selfcheck then reported 10 FAILs:
- U9: pprof row 2 rows away, `idx_rss` row 2 rows away, gap 6 %;
- U10: bin symlink, 0757, relative, directory; version empty; version without baseline; `initmeta` with a symlinked bin.

The four U10 `run` combination cases passed even on the stub, because it errors later, at `checkRoot`, before any exec.

**Green**: all of U1–U10 pass with `--bin $S/wt/dcfh`. `gofmt -l` and `go vet` are clean. `strace -f -e execve` confirms:
- U8 executes `$S/wt/dcfh init` and `update`;
- nothing execs `/usr/bin/dcfh`;
- the U10 sentinel never runs.

**Patch round-trip**: `patch -p1` on a fresh copy of the Task 33 file applies cleanly, and the result is byte-identical to the measured copy.

What the patch does:
- `--bin` and `--want-version` are variables, checked by `setBin` and `checkBin`:
  - the binary must be absolute, not a symlink, a regular file, owned by the user, and not group- or world-writable;
  - the version must contain `d51a0f33`.
- `--cmd update|status`. The flag combinations are checked before `setBin`.
- The main.idx-replaced check runs only for update.
- smaps is read every tick.
- `attribute()` marks a run invalid if:
  - the `idx_rss` row or the pprof row is more than 1 row from the peak;
  - or |gap| > 5 % of the peak.
- The advice string now says `--tick 100ms`.
- HTTP timeout is `max(tick/2, 250ms)`.
- `initmeta` (D1) and `--expect-cache-write` (D2) are added.
- `runMeta.Cmd` is recorded.

### Step 4: Driver
- `tools/measure.sh` is mode 0700.
- `shellcheck` is clean after one fix (SC1007, empty assignment).

### Step 5: Setup and smoke
**Setup**:
- `measure.sh setup` passed. Each save holds 3 files: config, ignore and main.idx.
- `setup-clean` is valid with exit 0 and its `main.idx` is within 1 % of 568,077,816 B.
- Maxrss was 25.3 MiB.

**Smoke at 250 ms**: all four runs were run-valid but attribution-invalid. In every shape the sampled peak missed Maxrss by more than 5 %.

**Smoke at 100 ms** (`smoke2`):
- incr and statusclean were valid.
- fresh and status10 were invalid, for structural reasons (see D4/D5).

### Step 6: Measure (`base` at 100 ms, plus `base2` for statusclean)
Medians of valid runs. Each cell gives MiB, then the share of the peak, then ×`main.idx`.

| shape | valid/total | peak | (a) heap in use | (b) idle not released | (c) index maps | (d) runtime + file | gap |
|---|---|---|---|---|---|---|---|
| fresh | 0/3 | — | — | — | — | — | — |
| incr | 3/3 | 174.7 (0.32×) | 101.1 (58 %, 0.19×) | 48.1 (28 %, 0.09×) | 8.8 (5 %, 0.02×) | 11.8 (7 %, 0.02×) | 2.8 (2 %) |
| status10 | 0/3 | — | — | — | — | — | — |
| statusclean | 3/5 | 160.7 (0.30×) | 91.6 (0.17×) | 59.2 (0.11×) | 1.9 (0.00×) | 11.6 (0.02×) | 2.7 |

The worst valid run per shape decides FR3:

| shape | worst valid (b) |
|---|---|
| incr | 96.5 MiB (55 % of peak, 0.18×) |
| statusclean | 92.2 MiB (57 % of peak, 0.17×) |

**Limitations (AC1).** Both shapes failed FR2 at the raised rate. The rows below are invalid, but each still bounds (b) far below the threshold.

| shape | why invalid | (b) in any row |
|---|---|---|
| fresh | Sampled VmRSS sits 1–2.4 MiB above kernel Maxrss, more than 5 % of a ≈26 MiB process (D5). | ≤ 11 MiB, < 0.1× (6.7 MiB at peak) |
| status10 | The peak is the last sample, taken after compare with pprof gone (D4). | 65–121 MiB on the compare-phase rows |

### Step 7: Milestone 5 decision
- FR3 does not close: incr and statusclean exceed 54.3 MiB.
- `GOMEMLIMIT` was set to 320 MiB: 1.25 × the largest (a)+(d) in any row with pprof, which is status10-base/r02 at 250.1 MiB, rounded up to 16 MiB.
  - Status10 rows count, even though status10 has no valid runs. Valid runs alone would give 176 MiB, which is below status10's live heap.

FR4 (Maxrss and wall time from run-valid runs; fresh n=9 after alternating extra blocks `base3`, `gogc50b`, `base4`, `gogc50c`):

| shape | setting | Maxrss median | Δ | wall median | Δ wall | num_gc median |
|---|---|---|---|---|---|---|
| fresh | unset | 25.9 (0.05×) | — | 6.6 s (6.2–7.2) | — | 1082 |
| fresh | GOGC=50 | 23.5 (0.04×) | −9.3 % | 7.2 s | +9.1 % | 2968 |
| fresh | GOMEMLIMIT=320MiB (n=3) | 26.5 | +2.2 % | 7.5 s | +13.6 % | 1090 |
| incr | unset | 176.6 (0.33×) | — | 6.3 s (6.3–6.9) | — | 100 |
| incr | GOGC=50 | 130.6 (0.24×) | −26.0 % | 6.5 s | +3.5 % | 217 |
| incr | GOMEMLIMIT=320MiB | 179.2 | +1.4 % | 6.3 s | 0 % | 100 |
| status10 | unset | 399.0 (0.73×) | — | 7.4 s (7.1–7.4) | — | 92 |
| status10 | GOGC=50 | 318.3 (0.59×) | −20.2 % | 7.6 s | +3.2 % | 194 |
| status10 | GOMEMLIMIT=320MiB | 363.7 (0.67×) | −8.9 % | 7.4 s | 0 % | 91 |
| statusclean | unset | 153.6 (0.28×) | — | 6.9 s (6.8–7.2) | — | 90 |
| statusclean | GOGC=50 | 131.0 (0.24×) | −14.8 % | 7.0 s | +1.4 % | 185 |
| statusclean | GOMEMLIMIT=320MiB | 163.9 | +6.7 % | 7.0 s | +1.4 % | 89 |

**FR4 verdict**:
- **GOGC=50**:
  - cuts the breaching shapes by ≥ 10 % (incr −26 %, statusclean −15 %);
  - raises no shape;
  - fails the wall-time criterion on fresh (+9.1 %, n=9);
  - no thrashing: `num_gc` rises 2.2–2.7×, against the 4× threshold.
- **GOMEMLIMIT=320MiB** fails twice:
  - it raises three shapes;
  - it cuts status10 by less than 10 %.
- **Inconclusive**: unset wall-time ranges exceed 5 % (fresh 15 %, incr 9.5 %).
- **No code change is recommended.** The data goes to the re-scoped BACKLOG item.

### Step 8: Attribution
**FR5** uses status10-base/r02 (worst Maxrss, 421.1 MiB). Its last saved peak profile was taken at NumGC 91, during compare, with 121.5 MB in use. Four sites cover 85.1 %, which is ≥ 80 %:

| site | in use | share |
|---|---|---|
| `(*MetaStore).parseTrackedEntries` (main.idx refs, via `loadMainIndexShared`) | 44.9 MB | 37.0 % |
| `zerocopyskiplist.Insert` (cache skiplist nodes) | 20.0 MB | 16.5 % |
| `NewSkiplistWrapper.func1` (cache skiplist) | 19.5 MB | 16.1 % |
| `stringslite.Clone` (cloned cache keys) | 19.0 MB | 15.6 % |

- `(*diffComparisonSink).OnMatch` is next, at 2.8 MB flat and 21.8 MB cumulative.
- `DiffRefs` holds 91.7 % of in-use heap cumulatively.
- **Coverage limit**: this profile describes the compare phase, ≈300 MiB of RSS. The real peak (≈400–420 MiB) is reached later, in the end-of-run spike, which live pprof cannot sample. That ≈100 MiB is unattributed.

**FR6 static** (LSP `incomingCalls`):
- `loadCacheIndex` is called from:
  - `overlayCache` (status and diff, via `mainCacheIterator`);
  - `LoadMergedMainCacheIndex`;
  - `openRefSkiplist`;
  - `refreshFsScanCache` (status);
  - `updateFullRepository` and `updateSpecificPaths` (update).
- `buildSkiplistFromRefs` is called from:
  - `LoadMainIndex`;
  - the unsorted fallback of `mainIterator`;
  - timestamped caches in `loadCacheIndex`;
  - `Length`, `openFileRef` and `openSnapshotRef`.
- `NewSkiplistWrapper` is called from:
  - `loadCacheIndex`;
  - `buildSkiplistFromRefs`;
  - `updateFullRepository`;
  - `FilterNotByContext`;
  - `loadIndexFileForValidation` (dcfhfind).
- For a sorted main.idx, update, status and diff build no skiplist from main. They always build one from the cache.

**FR6 dynamic** (`-focus` on the three functions, each shape's worst-run peak profile):

| shape | skiplist share of in-use heap | of which cloned keys |
|---|---|---|
| fresh | 0 of 7.6 MB | — |
| incr | 0 of 81.0 MB | — |
| statusclean | 0 of 81.5 MB | — |
| status10 | 47.5 MB of 121.5 MB (39 %) | 19 MB |

The cache is empty or absent at the peak of the other three shapes.

**Recommendation**: re-scope. Zero-copy keys would save at most 19 MB (≈5 % of the status10 peak). Streaming a sorted cache.idx would save 47.5 MB.

**NFR1** compares profiled medians with NFT-1:

| shape | profiled median | NFT-1 | difference |
|---|---|---|---|
| fresh | 25.9 | 24.4 | +6 % |
| incr | 176.6 | 161.9 | +9 % |
| status10 | 399.0 | 407.2 | −2 % |
| statusclean | 153.6 | 175.6 | −12.5 % |

- statusclean is more than 10 % off, so it was re-run with `--no-pprof`: 177.8, 176.6 and 161.3, median 176.6 MiB, against NFT-1's 175.6.
- The profiled runs span 151.8–176.7 MiB. The difference is therefore GC-timing variance, not profiler overhead; the profiler adds no systematic RSS.

### Step 9: Record
BACKLOG changes, made through `backlog-manager`. `validate --all` is clean.
- **Deleted**: "Return freed heap to the OS between update phases". Re-scoped as the GOGC item below.
- **Added**:
  - "Evaluate a lower default GOGC for update and status" (discovery, Low);
  - "Stream cache.idx through the sorted-refs iterator" (feature, Medium);
  - "Find and remove the status --json end-of-run memory spike" (feature, Medium).
- **Re-prioritised**: "Zero-copy skiplist keys for mmap-backed entries" from Low to Very Low.

The parent plan mapping is updated through `/cwf-task-plan 34`.

`$S/wt` is kept until g, because NFT-2 re-runs need the baseline binary. It is removed after g.

## Deviations
- **D1–D3**: as in d-implementation-plan.
- **D4: base tick 100 ms, not 250 ms.**
  - At 250 ms, all four smoke shapes missed Maxrss by more than 5 %, because the peaks are short bursts. The plan's own retry rate became the base rate.
  - As a result, the retry rule's "raise the rate once" was already used: 3 invalid runs at 100 ms meant a limitation.
- **D5: fresh fails FR2 structurally.** The sampled VmRSS is above the kernel's Maxrss. This is likely per-CPU RSS-counter drift between `/proc` and the high-water mark, and it is larger than 5 % of a 26 MiB process. The shape is recorded as a limitation; its (b) bound settles FR3.
- **D6: `GOMEMLIMIT` sized from rows with pprof, not from valid runs**, because status10 has no valid runs (Step 7).
- **D7: extra fresh-only runs for FR4** (n=9 per setting), as FR4 allows when inconclusive.
- **D8: worktree removal moved to the end of g.**

## Commands
`$S` is the session scratchpad. `export PROBE=$S/probe/rssprobe BIN=$S/wt/dcfh VER=v0.13.23-SNAPSHOT-d51a0f33`, `M=tools/measure.sh`.

Setup and build:
- `cp ../33-*/tools/rssprobe.go $S/probe/`
- `patch -d $S/probe -p1 < tools/rssprobe-34.4.patch`
- `go build -o $S/probe/rssprobe $S/probe/rssprobe.go`
- `$PROBE selfcheck --bin $BIN --want-version $VER`

Measurement runs:
- `$M setup`
- `$M run smoke --n 1`
- `$M run smoke2 --n 1 --tick 100ms`
- `$M run base --tick 100ms`
- `$M run base2 --shapes statusclean --n 2 --tick 100ms`
- `$M run gogc50 --tick 100ms --env GOGC=50`
- `$M run memlimit --tick 100ms --env GOMEMLIMIT=320MiB`
- `$M run base3|base4 --shapes fresh --tick 100ms`
- `$M run gogc50b|gogc50c --shapes fresh --tick 100ms --env GOGC=50`
- `$M run nopprof --shapes statusclean --no-pprof --tick 100ms`

Analysis:
- `$PROBE summarise --redact /var/tmp/dcfh-t33/runs/*-base*`
- `go tool pprof -top -sample_index=inuse_space $BIN runs/status10-base/r02/heap-peak.pb.gz`
- `go tool pprof -top -sample_index=inuse_space -focus='loadCacheIndex|buildSkiplistFromRefs|NewSkiplistWrapper' …`

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed (worktree removal moved to g, D8)
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (FR2 limitations recorded under AC1)
- [x] All design guidance in c-design-plan.md followed (deviations D4–D8 recorded)
- [x] No planned work deferred without user approval
- [x] Follow-up work is in BACKLOG (3 new items)

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec 34.4
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
- A 250 ms tick cannot catch the peaks of 6–7 s runs. Even at 100 ms, a peak at exit, after the profiler has gone, cannot be attributed. A pre-output heap snapshot would need product support.
- A percentage tolerance against Maxrss fails for small processes, because the kernel's RSS counters drift by a few MiB in absolute terms.
- Idle heap is a moving split of the GC cycle, not a fixed residue. The worst-run rule therefore makes FR3 sensitive to sampling phase.

## Security Review

**State**: no findings

No security findings. The changeset ships no product code: `pkg/` and `cmd/` are untouched. It is task workflow docs, BACKLOG and parent-plan edits, and two harness files under the task's `tools/` directory: `measure.sh` and `rssprobe-34.4.patch`. The review concentrated on those two files.

**(a) Bash injection / unsafe command construction**
- `measure.sh` uses `set -euo pipefail`, quotes every expansion and builds arguments as arrays.
- Each input is checked before it reaches a command line:
  - `SUFFIX` must match `^[a-z0-9-]+$`.
  - `--n` must be 1–9 and `--tick` must be `250ms` or `100ms`.
  - `--shapes` is split on commas, and each element is checked against a fixed allowlist before use.
  - `--env` accepts only whole-string `^GOGC=[0-9]+$` or `^GOMEMLIMIT=[0-9]+MiB$`, each at most once.
- Run labels are therefore always `^[a-z0-9-]+$`, which matches the probe's own `checkName`.
- `PROBE` and `BIN` must be absolute, not symlinks, regular files and owned by the user.
- In the patch, `exec.Command(dcfhBin, "init", root)` and the `run` argv are list-form (no shell). `--cmd` is limited to `update|status` before it reaches argv.
- `checkBin` (absolute, `Lstat` not a symlink, regular file, uid matches, not group- or world-writable) runs before any exec. TC-U10 covers this with a sentinel binary, and strace confirmed nothing else executes.
- A TOCTOU window remains between `checkBin` and exec. Exploiting it needs write access to the user's own scratchpad, so it is not a real risk.

**(b) Unvalidated git/user output**
- No Perl is added and no git porcelain output is parsed.
- `jq -r` reads fields from the probe's own `meta.json`, and the results are only compared against literals or checked as integers.

**(c) Prompt injection**
- The docs and BACKLOG text are plain measurement prose with no embedded instructions.
- NFR4/KD7 keep raw profiles, path lists and command-line captures out of the repo. Only aggregate tables and pprof function names are committed.

**(d) Environment variables**
- `PROBE`, `BIN` and `VER` are checked as described above. `VER` must contain `d51a0f33`, and `setBin` repeats that check in Go.
- dcfh children run under `cleanEnv`, which strips `DCFH_*` and `GO*`. Only the allowlisted `GOGC`/`GOMEMLIMIT` values are added back.

**(e) Pattern risks, and the one deletion**
- `initmeta` calls `os.RemoveAll(meta)` on a path that has passed three checks:
  - `underAny`, which resolves symlinks, confines the path below `/var/tmp/dcfh-t33/{synth,…}` and checks that those directories are 0700, owned by the user and not symlinks;
  - the resolved `meta` must equal `root/.dcfh`, so a symlinked `.dcfh` fails;
  - `secureDir(root)`.

  This is an improvement on the plan's original raw `rm` in the script.
- One informational pattern note, not actionable: `selfcheckBin` builds a shell script by plain concatenation (`"#!/bin/sh\n: > " + marker`), with the path unquoted. It is safe here because `marker` sits under the fixed, guarded `scDir` (no spaces or shell metacharacters) and the sentinel is designed never to run. If the pattern is reused, quote the path wherever it could contain spaces or metacharacters.

**Other**
- No secrets are added.
- The `~` constants are pre-existing context lines from the Task 33 file, not new.
- The pprof endpoint is the existing localhost-only, opt-in `DCFH_PPROF`. No new listener is added.

```cwf-review
state: no findings
summary: Harness/docs-only changeset; inputs allowlisted, list-form exec, binary and RemoveAll paths guarded. One informational pattern note (unquoted path in never-executed sentinel script).
```
