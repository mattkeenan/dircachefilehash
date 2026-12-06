# Re-measure idle heap after streaming merge - Implementation Plan
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1

## Goal
Carry out c-design KD1–KD7: patch the probe, build the baseline binary, run the measurements, and record the two decisions.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Design Deviations
Plan review found these places where the design had to be refined. f records them again.

- **D1 `initmeta` subcommand.** `rssprobe initmeta` checks the binary (`checkBin`, the version, `dcfhRunning`), the path (`underAny`, `secureDirs`), and then re-creates `META` with `init`. This replaces KD4's raw `rm` and direct `$BIN init` in `measure.sh`. The script then deletes nothing and runs nothing unchecked.
- **D2 `--expect-cache-write` on `run`.** Used for `status` only: after the run, `META/cache.idx` must exist and be a different file from the one before (or there was none before). The check sits in `postRun`, so a miss marks the run invalid in `meta.json`. KD4's after-the-fact stat in the script could not do that, and it failed whenever no `cache.idx` existed beforehand.
- **D3 `--env` values come from `measure.sh` arguments, not literals.** The `GOMEMLIMIT` figure is computed after the base runs (KD6). The script accepts only whole-string matches of `^GOGC=[0-9]+$` and `^GOMEMLIMIT=[0-9]+MiB$`, each at most once.

## Files to Modify
Repository changes stay under this task's directory, except FR7's BACKLOG/CHANGELOG and the parent plan.

### Primary Changes
- `34.4-.../tools/rssprobe-34.4.patch` (new): a unified diff against `33-discovery-update-rss-memory-usage/tools/rssprobe.go` (KD2, D1, D2). Apply it to a copy with `patch -p1`.
- `34.4-.../tools/measure.sh` (new): bash, mode 0700, with `setup` and `run` (KD4, D3).

### Supporting Changes
- `34.4-.../f-implementation-exec.md`: aggregate tables, decisions, commands.
- `BACKLOG.md` (FR7): through `backlog-manager` only.
- `34-.../a-task-plan.md` (FR7): through `/cwf-task-plan 34` only.

**Outside the repository**:
- Scratchpad `$S`:
  - `$S/wt`: a detached worktree at `d51a0f33`;
  - `$S/probe/rssprobe.go` and its built binary, `$S/probe/rssprobe`.
- `/var/tmp/dcfh-t33`: `saves/` and `runs/`.

## Implementation Steps
### Step 1: Preconditions
- [ ] No dcfh process is running (`pgrep -x dcfh`).
- [ ] No `dcfh-snapshot@` timer is due in the measurement window (`systemctl --user list-timers`).
- [ ] The corpus is present:
  - `synth/tree`;
  - `synth/gen.json` (seed 33, 2,245,322 entries);
  - `synth/mutate.json`;
  - `synth/save-fresh/main.idx` is 569,792,080 B.

  If anything is missing, regenerate as in the c-design Constraints, and check in before measuring.
- [ ] `/var/tmp/dcfh-t33`, `synth` and `synth/tree` are directories owned by the user, not symlinks, and `/var/tmp/dcfh-t33` is 0700.
- [ ] At least 4 GB is free under `/var/tmp`.

### Step 2: Baseline binary (KD3)
- [ ] `DCFH_VERSION_OVERRIDE` is unset.
- [ ] Create the worktree: `git worktree add --detach $S/wt d51a0f33`.
- [ ] Run `make build` in `$S/wt`.
- [ ] Record `$S/wt/dcfh --version`. It must contain `d51a0f33`.
- [ ] Record that `git diff --stat d51a0f33 HEAD -- pkg cmd go.mod go.sum Makefile` is empty. This is the evidence that the measured code is the branch code.
- [ ] If the task is abandoned at any point, `git worktree remove --force $S/wt`.

### Step 3: Patched probe (KD2, D1, D2), tests first
- [ ] Copy the Task 33 file to `$S/probe/rssprobe.go`.
- [ ] Add these selfcheck cases first. Each must fail before the change.
  - **U9 `attribute()` validity**: canned `timeline.csv`/`meta.json` written under selfcheck's existing guarded `scDir`.

    | case | expected |
    |---|---|
    | pprof row 2 rows from the peak | invalid, with a reason |
    | `idx_rss` row 2 rows away | invalid |
    | gap 6 % of the peak | invalid |
    | all rows adjacent, gap 2 % | valid |
    | `--no-pprof` run with gap 100 % | valid, because only Maxrss is judged |

  - **U10 binary and flag checks**: each must be rejected before anything is executed.
    - `--bin`:
      - a symlink;
      - a world-writable file;
      - a relative path;
      - a directory.
    - `--want-version`:
      - empty;
      - without `d51a0f33`.
    - `--cmd status` combined with:
      - `--save`;
      - `--expect-changes`.
    - `--expect-cache-write` combined with `--cmd update`.
- [ ] Implement KD2.1:
  - `var dcfhBin, wantVersion string`;
  - `checkBin(path)` checks, in order:
    - the path is absolute;
    - `Lstat` shows no symlink;
    - it is a regular file;
    - its uid is the user's;
    - `mode&0o022 == 0`.

    It runs before `dcfhVersion()`.
  - `run`, `selfcheck` and `initmeta` take the flags.
  - The four existing uses (lines 938, 1106, 1422 and 2062) read the variables.
- [ ] Implement KD2.2:
  - `--cmd` accepts only `update|status`, and argv uses it.
  - These checks go behind `if cmd == "update"`:
    - `main.idx` replaced (around line 1291);
    - `FileCount`;
    - the `--save` diff.
  - The `updateJSON` struct stays as it is: status JSON has `repository`, and `FileCount` is simply 0.
- [ ] Implement KD2.3:
  - Remove the `tickN%4` condition (line 1185).
  - In `attribute()`, after the `pr < 0` early return, add three invalid conditions:
    - `ci-pi > 1 || pi-ci > 1`;
    - `pr-pi > 1 || pi-pr > 1`;
    - `math.Abs(float64(at.Gap)) > 0.05*float64(at.Peak)`.

    No new helper; each appends to `Note` using the existing `TrimPrefix` pattern.
  - The advice string becomes `--tick 100ms`.
- [ ] Implement KD2.4: `http.Client{Timeout: max(*tick/2, 250*time.Millisecond)}`.
- [ ] Implement D1, `initmeta --bin B --want-version V META ROOT`:
  1. `checkBin` and the version check;
  2. `dcfhRunning`;
  3. `underAny(META)` and `secureDirs` on its parents;
  4. `os.RemoveAll(META)`;
  5. `B init ROOT`, with the `cleanEnv` environment.
- [ ] Implement D2, `--expect-cache-write`:
  - record `os.Stat(META/cache.idx)` before the start;
  - in `postRun`, the file must exist afterwards, and must not be `os.SameFile` with the pre-run file when there was one.
- [ ] Green:
  - `go vet` and `gofmt -l` are clean on `$S/probe/rssprobe.go`;
  - `go build -o $S/probe/rssprobe $S/probe/rssprobe.go`;
  - `$S/probe/rssprobe selfcheck --bin $S/wt/dcfh --want-version <v>` reports U1–U10 ok.
- [ ] Patch:
  - write `diff -u` with `a/`/`b/` labels to `tools/rssprobe-34.4.patch`;
  - `patch -p1 --dry-run` applies it to a fresh copy of the Task 33 file;
  - the patched result is byte-identical to `$S/probe/rssprobe.go`.

### Step 4: Driver (KD4, D3)
- [ ] `tools/measure.sh`:
  - `#!/usr/bin/env bash` and `set -euo pipefail`.
  - Fixed values: `WS=/var/tmp/dcfh-t33`, `TREE=$WS/synth/tree`, `META=$TREE/.dcfh`.
  - Three required environment variables, `PROBE`, `BIN` and `VER`, validated before anything runs:
    - `PROBE` and `BIN`: absolute, not symlinks, regular files owned by the user (`-O`);
    - `VER`: contains `d51a0f33`.
  - Every variable is quoted, and there is no `rm`.
- [ ] **`setup`**:
  1. `rssprobe metasave fresh $WS/synth/save-fresh`.
  2. `rssprobe initmeta`, then `rssprobe metasave init "$META"`.
  3. `rssprobe metarestore init`, then `rssprobe run --cmd update --label setup-clean`.
  4. From the run's `meta.json`, check that it is valid with exit code 0. Its `main.idx` size must be within 1 % of `synth/save-clean/main.idx` (568,077,816 B).
  5. `rssprobe metasave clean "$META"`.
  6. Assert that `saves/fresh/data/main.idx` is 569,792,080 B.
- [ ] **`run SUFFIX [--n N] [--shapes LIST] [--tick 250ms|100ms] [--no-pprof] [--env KV]…`**: the arguments are validated as follows.

  | argument | accepted |
  |---|---|
  | `SUFFIX` | `^[a-z0-9-]+$`; must not already exist under `runs/` for any shape |
  | `N` | `^[1-9]$` (default 3) |
  | `LIST` | a subset of `fresh,incr,status10,statusclean` (default all) |
  | `--tick` | one of the two listed values (default 250ms) |
  | `--env` | per D3 |

  For `i` in `1..N`, each shape in `LIST` runs in turn, each preceded by `metarestore`, as in the KD4 table. Labels are `<shape>-<SUFFIX>`, and `status10` gets `--expect-cache-write`.
- [ ] **Suffix rule**: each invocation uses a new suffix, and only named suffixes are summarised.
  - If a `run` aborts part-way, its suffix is abandoned. The valid runs in it may count towards that shape under the retry rule; this is recorded.
  - Retry and `--no-pprof` runs always have their own suffixes.
- [ ] `shellcheck tools/measure.sh` is clean.

### Step 5: Setup and smoke run
- [ ] Run `measure.sh setup`, and record the file count of each save.
- [ ] Smoke run: `measure.sh run smoke --n 1`, then `summarise --redact`.
  - All four runs must be valid.
  - If any is invalid, fix the cause before anything is counted.
  - Smoke runs are never counted.

### Step 6: Measure (FR1, FR2)
- [ ] `measure.sh run base`: 12 runs.
- [ ] `summarise --redact` over `*-base`.
- [ ] Retry rule (KD4), for a shape with fewer than 3 valid runs:
  1. Add `measure.sh run base2 --shapes <s> --n <k>` at 250 ms, until 3 are valid or 3 are invalid in total.
  2. Then `measure.sh run retry --shapes <s> --tick 100ms`.
  3. If that still gives fewer than 3 valid runs, record it as a limitation (AC1).

### Step 7: Milestone 5 decision (FR3), then FR4 if needed
- [ ] For each shape, take (b) from its worst valid run. Compare with 54.3 MiB and record the decision.
- [ ] Only if milestone 5 does not close (KD6):
  1. Compute `GOMEMLIMIT`.
  2. `measure.sh run gogc50 --env GOGC=50`.
  3. `measure.sh run memlimit --env GOMEMLIMIT=<n>MiB`.
  4. Apply FR4. Thrashing is judged from `num_gc` in the last `pprof_ok` row. Report the wall-time range of the unset runs.

### Step 8: Attribution (FR5, FR6) and overhead (NFR1)
- [ ] **FR5**: run `go tool pprof -top -sample_index=inuse_space` on the worst valid status-10 % `heap-peak.pb.gz`.
  - Report sites until they cover ≥ 80 %.
  - Record both `NumGC` values.
- [ ] **FR6, static**: LSP `incomingCalls` on `NewSkiplistWrapper`, `buildSkiplistFromRefs` and `loadCacheIndex`.
  - Record which of update, status and diff reach each one.
  - List the other callers.
- [ ] **FR6, dynamic**: `pprof -peek 'NewSkiplistWrapper|buildSkiplistFromRefs|loadCacheIndex'` on each shape's peak profile, to size the keys.
- [ ] **NFR1**: compare each shape's median `Maxrss` with the NFT-1 table.
  - For any shape more than 10 % off, run `measure.sh run nopprof --shapes <s> --no-pprof`.
  - Those runs are judged on Maxrss only.

### Step 9: Record (FR7)
- [ ] `f-implementation-exec.md`:
  - tables in MiB and as ×`main.idx` (NFR2);
  - both decisions;
  - D1–D3;
  - every command, with `$S` for the scratchpad.
- [ ] BACKLOG via `backlog-manager`:
  - each of the two items is closed (`delete --confirm`, and named in the eventual CHANGELOG entry) or re-prioritised (`modify`); a re-scope is `delete` plus `add`;
  - each new contributor is an `add`;
  - finish with `validate`.
- [ ] Parent plan: re-invoke `/cwf-task-plan 34` to update the mapping from milestones to subtasks:
  - 34.3 covered milestones 3 and 4;
  - 34.4 decided milestones 5 and 6;
  - whether 34.5 and 34.6 are still needed.
- [ ] `git worktree remove $S/wt`. Runs and saves stay under `/var/tmp`.

## Code Changes
Before and after for KD2.1:

```go
// before
const dcfhBin = "/usr/bin/dcfh"
// after
var dcfhBin, wantVersion string // set by run/selfcheck/initmeta from --bin/--want-version
```

KD2.3, placed after the `pr < 0` return in `attribute()`:

```go
if pr-pi > 1 || pi-pr > 1 {
	at.Valid = false
	at.Note = strings.TrimPrefix(at.Note+"; pprof row not adjacent to peak", "; ")
}
```

## Test Coverage
**See e-testing-plan.md.** In summary:
- the harness is covered by selfcheck U1–U10, of which U9 and U10 are new;
- the driver by `shellcheck`, the argument checks, and the smoke run;
- each measurement by `attribute()` and `postRun` validity.

## Validation Criteria
**See e-testing-plan.md.** In summary, b-requirements AC1–AC6.

## Scope Completion
Everything is done in this task. The only work that may come out of it is what FR4 or FR7 sends to BACKLOG or to a later subtask, which is what a discovery task is for.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 34.4
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All steps executed; deviations D1–D8 in f.

## Lessons Learned
- Plan a 100 ms tick from the start for runs under 10 s; 250 ms missed every peak.
