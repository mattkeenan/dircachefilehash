# update RSS memory usage - Testing Plan
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Prove the `rssprobe` harness measures correctly and cannot damage the test bed before any figure from it is trusted, then check the findings against the acceptance criteria.

## Test Strategy
### Test Levels
- **Unit (`rssprobe selfcheck`)**: parsers and guards, in-process, on canned input and on the probe's own process. `go test` can't reach a `//go:build ignore` file, so `selfcheck` is the test runner and exits non-zero on any failure.
- **Integration (harness against small real runs)**: a 10k-entry synthetic repo exercises `run`/`metarestore`/`summarise` end to end before the 2.25M runs.
- **System (measurement runs)**: the d-plan Step 7/8 runs, each judged by the validity rules below.
- **Acceptance**: FR/AC checklist from b-requirements-plan.

### Coverage Targets
- Every destructive path (`RemoveAll`, overwrite, unlink, copy target) has a negative test proving it refuses paths outside the workspace.
- Every parser has a canned-input test, including edge cases (`(deleted)` mapping, missing MemStats fields, truncated status file).
- Regression: `go test -race ./...` stays green (pre-commit hook). No production code changes.

## Test Cases
### Unit (`selfcheck`)
- **TC-U1 status/smaps parsing**
  - **Given**: canned `/proc/<pid>/status` and `smaps` text, including `main.idx (deleted)`, `cache.idx` and a temp index mapping
  - **When**: parsed
  - **Then**: VmRSS/RssAnon/RssFile/RssShmem in bytes equal the expected values; the index-mapping Rss is the sum of all three mappings
- **TC-U2 MemStats parsing**
  - **Given**: a canned `heap?debug=1` tail
  - **When**: parsed
  - **Then**: HeapInuse/HeapIdle/HeapReleased/StackInuse/MSpanInuse/MCacheInuse/GCSys/OtherSys/BuckHashSys/NumGC match; a missing field is an error, not zero
- **TC-U3 phase inference**
  - **Given**: canned goroutine dumps with (i) only an idle `hashWorker`, (ii) `HashFileInterruptible`, (iii) `collectEntryRefs` + `scanPathRecursive`, (iv) nothing matching
  - **When**: inferred
  - **Then**: (i) has no `hash` label, (ii) `hash`, (iii) `load,walk`, (iv) `unknown`
- **TC-U4 attribution against known ballast**
  - **Given**: the probe allocates and touches 256 MiB of heap, and mmaps and reads a 128 MiB file under `ws/selfcheck/`
  - **When**: it samples itself (`/proc/self` + `runtime.ReadMemStats`)
  - **Then**: (a) ≥ 256 MiB, (c) within 10% of 128 MiB, and the gap is within 10% of VmRSS
- **TC-U5 `underWS` rejects escapes**
  - **Given**: `~/.dcfh`, `ws/../home`, a symlink inside `ws/synth` pointing to `~`, a NAME `../x`, and `ws/synthx/`
  - **When**: checked
  - **Then**: every one is refused, and `ws/synth/tree`, `ws/testbed/home.dcfh` and `ws/saves/tb` are accepted
- **TC-U6 `secureDir`**
  - **Given**: a dir with mode 0755, a symlink, a dir owned by someone else (simulated via the stat check function)
  - **When**: checked
  - **Then**: refused; a new path is created with mode 0700
- **TC-U7 units**
  - **Given**: `Maxrss` = 1000 (KiB) and VmRSS "1000 kB"
  - **When**: normalised
  - **Then**: both are 1,024,000 bytes and the 5% check passes
- **TC-U8 size prediction**
  - **Given**: a histogram from 1,000 known paths, and a real index built from them by `dcfh update` in `ws/selfcheck/`
  - **When**: predicted
  - **Then**: the prediction is within 2% of the real `main.idx` size

### Integration (10k-entry synthetic, `ws/synth-small/`)
- **TC-I1 metasave/metarestore round trip**
  - **Given**: a saved meta dir
  - **When**: a stray `x.idx` is added and `cache.idx` changed, then restored
  - **Then**: the stray is gone and the manifest check passes; corrupting the save's data makes restore fail
- **TC-I2 mutate guards**
  - **Given**: a generated tree
  - **When**: `mutate` is run twice; `gen` is run into the non-empty dir
  - **Then**: the second `mutate` and the `gen` both refuse; `mutate.json` counts are 8/1/1% ±1 entry
- **TC-I3 run end to end**
  - **Given**: a restored small repo
  - **When**: `run` (pprof) and `run --no-pprof`
  - **Then**: exit 0, `valid=true`, the timeline has ≥1 row, `heap-peak.pb.gz` opens in `go tool pprof -top`, `Repository` equals the root, and the change counts match `mutate.json`
- **TC-I4 pprof ownership**
  - **Given**: a dummy listener on `localhost:6060`
  - **When**: `run`
  - **Then**: the pre-flight refuses; with the listener started after pre-flight, the ownership check aborts and the unit is stopped (`systemctl --user is-active` reports inactive)
- **TC-I5 OOM recorded**
  - **Given**: the small repo
  - **When**: `run` with `MemoryMax` overridden to 16M (test-only flag)
  - **Then**: the result is `oom`, there is no post-run diff, and the summariser excludes it
- **TC-I6 guard detects change**
  - **Given**: `guard --target ws/testbed/fake.dcfh before`
  - **When**: one file is touched, then `after`
  - **Then**: FAIL with count 1, and the detail appears only in `ws/testbed/guard/after.txt`
- **TC-I7 external root check**
  - **Given**: an external `x.dcfh` whose config has no root
  - **When**: `run --root /var/tmp/dcfh-t33/synth-small/tree`
  - **Then**: the pre-flight refuses

### System (measurement runs)
A run counts only if all of these hold:
- `valid=true`
- the sampled peak is within 5% of `Maxrss`
- pprof samples are missing on <10% of ticks
- for incremental runs, the change counts match `mutate.json`
- for test-bed runs, deletions are under 5%

Runs that fail are re-run (with `--tick 250ms` if the peak check failed), and each failure is logged.

### Non-Functional
- **NFR1 overhead**: median peak of 3 pprof runs against 3 `--no-pprof` fresh runs. Variance (max−min over median) is measured first. Pass when overhead is ≤10%, or when variance is >10% and that is reported.
- **NFR4 leakage**: before each commit, run `git diff --cached | grep -c '~/'`, allowing only the known plan/design references (meta-dir root, binary path). There must be no test-bed run output, path lists or goroutine dumps in the task dir. `grep -rn 'debug=2'` in `rssprobe.go` must find nothing.
- **NFR5 test bed untouched**: `guard after` PASS after Step 8, plus an `ls -la ~/.dcfh` comparison with the listing taken at task start (`main.idx` 569634256 B, 02:09:06).
- **Security**: TC-U5, TC-U6, TC-I4 and TC-I7 cover the guards. No `sh -c` anywhere in `rssprobe.go` (`grep`).

## Test Environment
### Setup Requirements
- Host: 32 CPUs, 123 GB, btrfs `/var/tmp`, systemd user session
- Binary: `/usr/bin/dcfh` `v0.13.32-LOCAL-ea18ad68` (checked by `run`)
- Workspace `/var/tmp/dcfh-t33/` (0700), removed at Step 10
- No mocks: the unit tests use canned text and the probe's own process

### Automation
- `go run tools/rssprobe.go selfcheck` (unit). It is not in CI, because a throwaway build-ignored tool is outside `./...`.
- Integration and system runs are driven manually from the d-plan steps, and results are recorded in g-testing-exec.

## Validation Criteria
- [ ] `selfcheck` passes (TC-U1–U8)
- [ ] TC-I1–I7 pass before any 2.25M run
- [ ] All counted system runs meet the validity rules; ≥3 per label
- [ ] NFR1, NFR4 and NFR5 checks pass
- [ ] AC1–AC4 from b-requirements-plan met
- [ ] `go test -race ./...` green

## Decomposition Check
0 signals triggered (same scope as d-plan).

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 33
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All planned tests run; I8 added after the incident. Results in g-testing-exec.md.

## Lessons Learned
Canned parser inputs must be copied from real output: the invented MemStats format passed U2 and only failed in I3.
