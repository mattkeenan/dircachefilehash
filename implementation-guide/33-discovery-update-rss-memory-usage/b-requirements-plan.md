# update RSS memory usage - Requirements
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Define what the RSS discovery must measure, attribute and report for `dcfh update` on large repos.

## Context
- **Baseline binary**: `/usr/bin/dcfh` = `v0.13.32-LOCAL-ea18ad68` (Task 32), installed from `~/repo/dcfh-v0.13.32/dist/dcfh_0.13.32~SNAPSHOT-d7ee74c6_amd64.deb`
- **Read-only test bed**: `~matt/.dcfh` (repo root `~matt`, a live home directory): measured `main.idx` 570 MB (the a-plan's "~400 MB" was the user's estimate), `cache.idx` 26 MB
- **Host**: single-user, 32 CPUs, 123 GB RAM. `/tmp` (scratchpad) is tmpfs; `/var/tmp` and `/home` are btrfs on the same NVMe
- **Existing data sources** (`cmd/dcfh/dcfh.go:16-52`): `DCFH_PPROF` starts a live pprof server on fixed `localhost:6060`; `DCFH_MEMPROFILE` writes one heap profile at exit after `runtime.GC()` (useless for peaks); `DCFH_CPUPROFILE`. `/debug/pprof/heap?debug=1` also returns `runtime.MemStats`. `GODEBUG=gctrace=1` adds GC cycles
- **Existing generators**: `scripts/benchmark-vs-git.sh` (tiered tree, fresh + 10%-modified update, pprof/gctrace capture) and `scripts/exercise-repo.sh` (deterministic tree builder)
- **Existing hypotheses** (`BACKLOG.md`): per-index retained `Refs []binaryEntryRef` slice (16 B/entry anonymous heap); `MADV_COLD`/`MADV_PAGEOUT` on retained read-only mappings

## Functional Requirements
### Core Features
- **FR1 Synthetic repo**: a generated repo whose `main.idx` is within ±25% of the test bed's, matched on entry count and path-length distribution (index size is driven by those, not by file bytes). It starts from the existing generators.
  - Generated under `/var/tmp` (btrfs, outside `~matt`), never on tmpfs (tmpfs pages show as `RssShmem` and would skew attribution), with a fixed seed; disk space checked before generating.
  - **Fresh run**: first `update` after `init` (no `main.idx`). **Incremental run**: `main.idx` present, empty cache, then 10% of entries changed as a fixed mix of modified/added/deleted. A second fraction is added only if 10% shows RSS scaling with change volume.
  - AC: regenerating from the recorded seed and parameters gives the same entry count and index size.
- **FR2 RSS timeline**: for each run, sample at ≤1 s from start to exit: `/proc/<pid>/status` (`VmRSS`, `RssAnon`, `RssFile`, `RssShmem`), per-mapping `/proc/<pid>/smaps` Rss for `main.idx`/`cache.idx`, and `MemStats` from the live pprof server. Also record the kernel high-water mark (`/usr/bin/time -v` max RSS).
  - AC: the sampled peak is within 5% of the high-water mark; if not, sample faster.
  - Phase boundaries come from an existing source (`--verbose` timestamps or goroutine-profile sampling); if none is reliable, phases are inferred from the profiles and labelled "inferred".
- **FR3 Peak heap profiles**: poll `/debug/pprof/heap` (inuse_space + alloc_space) at the FR2 rate and keep the capture nearest the peak. Inuse reflects the last completed GC and is sampled, so "at peak" means "the latest GC cycle before peak".
  - AC: the top sites covering ≥80% of in-use heap at the peak are named.
- **FR4 Attribution**: peak RSS split into separately measured components:
  - (a) Go heap in use (`HeapInuse`)
  - (b) Go heap retained but idle (`HeapIdle − HeapReleased`)
  - (c) file-backed index mappings (per-mapping smaps)
  - (d) runtime overhead (`StackInuse`, `MSpanInuse`, `GCSys` etc.) and non-Go mappings
  - the unexplained gap, reported as its own figure. `Sys` is reserved virtual memory, not RSS, and is not used as an RSS term.
  - AC: (a)–(d) cover ≥90% of peak RSS; each is given as a multiple of `main.idx` size; every component above 5% of peak names its code path and lifetime (allocated where, freed when); fresh vs incremental differences are stated; each rise or fall in RSS above 5% of peak in the timeline is tied to a phase and a code path.
  - AC: the two BACKLOG hypotheses are each confirmed or ruled out with numbers.
- **FR5 Test-bed verification**: the synthetic conclusions are checked on `~matt` (FR7 below covers how without writes).
  - AC: peak RSS and the attribution on the test bed agree within ±20% with the synthetic results scaled linearly by entry count, or the difference is explained. Entry counts and change counts are recorded per run, because `~matt` drifts between runs.
- **FR6 Candidate fixes**: ranked reductions, each with an RSS saving derived from a measured FR4 component, rough size (S/M/L) and risk. Existing BACKLOG entries are updated rather than duplicated; new ones are proposed as follow-up tasks.
- **FR7 Read-only test bed**: test-bed runs use a copy of `~matt/.dcfh` passed via the global `--meta-dir`; `--dry-run` is not relied on (`update`/`status` don't appear to honour it).
  - AC: listings and checksums of `~matt/.dcfh` taken before and after are identical, and the `~matt` top level shows no new dcfh lock or temp files. Mtimes and other running dcfh processes are recorded so any mismatch can be attributed.
- **Scope note**: `status` shares the pipeline (and also hashes and writes `cache.idx`). The report gives one line on whether the `update` findings carry over; `status` is not measured separately.

### User Stories
- **As a** dcfh maintainer **I want** to know which code paths hold memory at peak and why **so that** I can cut RSS where it matters most.
- **As a** user on a memory-constrained host **I want** `update` RSS to scale predictably with index size **so that** I can size machines and avoid OOM.

## Non-Functional Requirements
### Performance (NFR1)
- Run-to-run variance is measured first (3 unprofiled runs). Profiling overhead must be within 10% of unprofiled peak RSS, and that criterion only applies if variance is below 10%. If overhead exceeds 10%, lower the polling rate and re-measure.
- Each run is capped by a cgroup memory limit with swap disabled, so a runaway run is killed instead of swapping the host.

### Usability (NFR2)
- Every figure is reproducible from a recorded command line and environment: binary version, GOGC, GOMEMLIMIT, GOMAXPROCS, hash-worker count, page-cache state.
- Runtime knobs stay at defaults. Any sweep (e.g. GOGC) is an explicit, labelled extra.

### Maintainability (NFR3)
- No production code changes. If pprof/proc cannot reach a component, throwaway instrumentation is allowed on a scratch build only, never committed. Scripts stay in the task dir (synthetic) or scratchpad.

### Security (NFR4)
- Raw test-bed artefacts (profiles, logs, timelines, goroutine dumps, pprof `cmdline`) stay outside any git worktree and outside `~matt`. The task dir, which is committed and pushed, gets only aggregate figures and top-N sites by function name, with no `~matt` file paths.
- The test-bed metadata copy (a path inventory with content hashes) lives in a mode-0700 directory under `/var/tmp`, outside any worktree, and is deleted at task close.
- pprof on fixed `localhost:6060` is accepted because the host is single-user. Runs are sequential (the fixed port also forces that).
- Scripts pass paths to `dcfh` as argument lists, never as shell-built strings.

### Reliability (NFR5)
- Before each run, the metadata directory (synthetic or test-bed copy) is restored from a pristine snapshot and checked by checksum, so each repeat starts from the same state.
- Each figure is the median of ≥3 runs. Runs are warm page cache only: mmap pages count in RSS once touched either way, so cold runs would only change timing.

## Constraints
- Baseline is the installed v0.13.32; comparisons are against that build.
- Linux `/proc` measurement, Go toolchain `pprof`.
- Discovery only; fixes go to follow-up tasks.

## Decomposition Check
- [ ] **Time**: >1 week? No
- [ ] **People**: >2 people? No
- [ ] **Complexity**: 3+ distinct concerns? No
- [ ] **Risk**: high-risk components needing isolation? No
- [ ] **Independence**: separable parts? No

0 signals triggered.

## Acceptance Criteria
- [ ] AC1: FR1–FR4 met for fresh and incremental synthetic runs
- [ ] AC2: FR5 verification done with FR7 read-only guarantee held
- [ ] AC3: FR6 ranked fix list produced; BACKLOG hypotheses resolved
- [ ] AC4: NFR4 held: no raw test-bed artefact in the task dir

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 33
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
AC1, AC3, AC4 met; AC2 met with FR7 failing on the first test-bed attempt and holding on the rerun (g-testing-exec.md).

## Lessons Learned
FR7 (test bed untouched) was verified only after the fact by `guard`; a pre-flight end-to-end check of where the command actually writes would have caught the incident before it happened.
