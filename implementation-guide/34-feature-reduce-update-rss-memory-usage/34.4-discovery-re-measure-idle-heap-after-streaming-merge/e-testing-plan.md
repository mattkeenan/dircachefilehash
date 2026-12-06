# Re-measure idle heap after streaming merge - Testing Plan
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1

## Goal
Before trusting any figure, show that the patched harness and driver measure correctly and touch only the disposable corpus. Then check the findings against b-requirements AC1–AC6.

## Test Strategy
### Test Levels
- **Unit**: `rssprobe selfcheck` U1–U10. U1–U8 are unchanged from Task 33 and run against the `d51a0f33` binary. U9 and U10 are new.
- **Script**: `shellcheck` on `measure.sh`, plus the argument and environment rejection cases (TC-S*).
- **Integration**: `measure.sh setup` and the smoke run on the real corpus (TC-I*).
- **Acceptance**: AC1–AC6, re-derived in g from the committed artefacts (TC-A*).

`go test ./...` does not cover this work. The probe is `//go:build ignore`, and no product code changes. The pre-commit gate still runs on every commit.

### Coverage Targets
- Every validity rule added in KD2.3, D1 and D2 has at least one case that rejects and one that accepts.
- Every input check in `checkBin`, `--cmd`, `--want-version` and `measure.sh` has a rejection case.
- **Red first**:
  - U9 and U10 are written before the change, and must fail on the unpatched copy;
  - the red output is recorded in f.

## Test Cases
### Functional: harness (selfcheck)
- **TC-U9 `attribute()` validity**
  - **Given**: canned `timeline.csv` and `meta.json` under `scDir`.
  - **When**: `attribute()` reads each case.
  - **Then**:

    | case | expected |
    |---|---|
    | pprof row 2 rows from peak | invalid, reason in `Note` |
    | `idx_rss` row 2 rows from peak | invalid |
    | \|gap\| = 6 % of peak | invalid |
    | rows adjacent and gap 2 % | valid; (a)–(d) match the canned values |
    | `--no-pprof` with gap 100 % | valid |
- **TC-U10 binary and flag checks**
  - **Given**:
    - `--bin` is a symlink, a 0o757 file, a relative path, or a directory;
    - `--want-version` is empty, or lacks `d51a0f33`;
    - `--cmd status` is combined with `--save` or with `--expect-changes`;
    - `--expect-cache-write` is combined with `--cmd update`.
  - **When**: `run` or `initmeta` parses its arguments.
  - **Then**:
    - each is rejected with an error;
    - nothing is executed: a sentinel binary that would create a marker file never runs.
- **TC-U1–U8 regression**
  - **Given**: the patched probe and `--bin $S/wt/dcfh`.
  - **When**: `selfcheck` runs.
  - **Then**:
    - all checks pass;
    - U8 runs `init` and `update` through `--bin`, not `/usr/bin/dcfh`, which `strace -f -e execve` confirms once.
- **TC-P patch reproducibility**
  - **Given**: a fresh copy of the Task 33 `rssprobe.go`.
  - **When**: `patch -p1 < tools/rssprobe-34.4.patch` is applied.
  - **Then**:
    - it applies cleanly;
    - the result is byte-identical to the copy that was measured;
    - `go vet` and `gofmt -l` are clean.

### Functional: driver
- **TC-S1 environment checks**
  - **Given**: any of these:
    - `PROBE` unset;
    - `BIN` relative;
    - `BIN` a symlink;
    - `VER` without `d51a0f33`.
  - **When**: `measure.sh setup` or `measure.sh run x` is invoked.
  - **Then**: it exits non-zero before any probe call. `saves/` and `runs/` are unchanged.
- **TC-S2 argument checks**
  - **Given**: any of these:
    - `--n 0`;
    - `--shapes bogus`;
    - `--tick 1s`;
    - `--env LD_PRELOAD=x`;
    - `--env GOGC=50x`;
    - `--env GOGC=50` given twice;
    - an existing suffix.
  - **When**: `measure.sh run` is invoked.
  - **Then**: each exits non-zero with nothing run.
- **TC-S3 lint**: `shellcheck tools/measure.sh` reports nothing.

### Functional: integration on the corpus
- **TC-I1 setup**
  - **Given**:
    - Step 1 preconditions hold;
    - no `saves/` exists.
  - **When**: `measure.sh setup` runs.
  - **Then**:
    - `saves/{fresh,init,clean}` exist, each with a manifest;
    - `saves/fresh/data/main.idx` is 569,792,080 B;
    - `setup-clean` is valid with exit 0;
    - the `clean` `main.idx` is within 1 % of 568,077,816 B.
- **TC-I2 restore fidelity**
  - **Given**: the saves.
  - **When**: `metarestore` runs for each one.
  - **Then**: the manifests match before and after the copy, which `metarestore` checks itself.
- **TC-I3 smoke run**
  - **Given**: the saves.
  - **When**: `measure.sh run smoke --n 1` runs.
  - **Then**:
    - all four runs are valid;
    - `incr` meets `--expect-changes`, within 1 % of `mutate.json`;
    - `status10` passes `--expect-cache-write`;
    - every run's `pprof_ok` row and `idx_rss` row are ≤ 1 row from its peak.
- **TC-I4 confinement**
  - **Given**: a snapshot (path and mtime) of `$HOME/.dcfh` and of the repository's `.dcfh`, if present.
  - **When**: setup and the smoke run have finished.
  - **Then**:
    - both snapshots are unchanged;
    - every file written since the start lies under `/var/tmp/dcfh-t33` or `$S` (`find -newer` on a marker file).

### Acceptance (re-checked in g from the committed record)
- **TC-A1 (AC1)**: every shape has ≥ 3 valid runs in the counted suffixes, or the shape is recorded as a limitation, with the retry history.
- **TC-A2 (AC2)**:
  - Recompute (b) from `summarise --redact` for each shape's worst valid run, and compare it with 54.3 MiB.
  - The recorded decision must follow the FR3 rule.
  - If FR4 ran, recompute its three criteria from the trial tables.
- **TC-A3 (AC3)**:
  - Re-run `pprof -top` on the named profile.
  - The listed sites must add up to the recorded coverage. That coverage is ≥ 80 %, or the shortfall is explained.
- **TC-A4 (AC4)**: the FR6 static finding matches a fresh LSP `incomingCalls` query at `HEAD`, and the dynamic figure comes from a named profile.
- **TC-A5 (AC5)**:
  - `backlog-manager validate` passes.
  - Both BACKLOG items reflect the decision.
  - The parent plan names the fate of 34.5 and 34.6.
- **TC-A6 (AC6)**: `git diff d51a0f33 --stat` lists only:
  - this task's directory;
  - the parent `a-task-plan.md`;
  - `BACKLOG.md`;
  - `CHANGELOG.md`.

### Non-Functional
- **NFT-1 overhead (NFR1)**:
  - Compare each shape's profiled median `Maxrss` with 34.3 NFT-1.
  - If a shape differs by more than 10 %, it has `--no-pprof` runs, and the overhead is stated beside its figures.
- **NFT-2 reproducibility (NFR2, NFR3)**:
  - In g, one fresh run per shape, using a new suffix and the recorded commands, lands within the range recorded in f, or within ±5 % of the median.
  - A miss is reported, not retried until it fits.
- **NFT-3 data handling (NFR4)**: before each commit:
  - `git diff --cached` contains no `.pb.gz`, `timeline.csv` or `stderr` content and no corpus path list;
  - `grep -c '/var/tmp/dcfh-t33/synth/tree/a'` on staged files is 0.
- **NFT-4 isolation (NFR5)**: `git diff d51a0f33 -- implementation-guide/33-discovery-update-rss-memory-usage` is empty.

## Test Environment
### Setup Requirements
- Linux, with:
  - `systemd-run --user` scopes;
  - `/proc/<pid>/smaps`;
  - the Go toolchain (`go`, `go tool pprof`);
  - `shellcheck`;
  - `patch`;
  - `strace` (TC-U1–U8, once).
- The corpus at `/var/tmp/dcfh-t33/synth`, and at least 4 GB free under `/var/tmp`.
- `$S/wt/dcfh`, built at `d51a0f33`.
- No other dcfh process, and no snapshot timer due during runs.

### Automation
- Manual and scripted. `selfcheck` and `measure.sh` are the runners. Neither is in CI, because the probe is a build-ignored throwaway tool, as in Task 33.

## Validation Criteria
- [ ] U9 and U10 were red before the change, and U1–U10 are green after it.
- [ ] TC-P, TC-S1–S3 and TC-I1–I4 pass before any counted run.
- [ ] TC-A1–A6 pass in g.
- [ ] NFT-1–NFT-4 are recorded.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 34.4
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All cases pass except TC-I3 (PARTIAL) and NFT-2 (2 of 4 within); see g.

## Lessons Learned
- NFT-2's ±5 % reproducibility band is too tight for GC-timing variance with n = 3; use n ≥ 5.
