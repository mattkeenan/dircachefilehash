# update RSS memory usage - Implementation Execution
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially (Step 10 held to task close)
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status when complete

## Implementation Steps (from d-implementation-plan.md)
Steps 1–10 of d-implementation-plan.md. Results below.

## Actual Results

### Step 1: Scaffold and hook check
- **Actual**: `tools/rssprobe.go` scaffold committed alone (f59012c8); hook (gofmt, go fix, gopls, golangci-lint, govulncheck, `go test -race`) passed.

### Steps 2–6: Harness
- **Actual**: `tools/rssprobe.go` (stdlib only) with `selfcheck`, `pathhist`, `gen`, `mutate`, `metasave`, `metarestore`, `run`, `summarise`, `guard`; committed 74f97032.
- `pathhist` on the test bed: 2,245,322 paths, mean 105.2, max 347. Its Σ entry sizes + header = **569,634,256 B, equal to the real `main.idx` to the byte**, which confirms the entry-size formula (`144 + len + 1`, padded to 8; checksum inside the 104 B header).
- **Deviations / fixes found while testing**:
  - `heap?debug=1` prints `# Stack = inuse / sys` (also `MSpan`, `MCache`), not `StackInuse` etc. The canned TC-U2 input was wrong and passed; the real format came to light in TC-I3. Parser and canned input fixed; `NextGC` added (for H4).
  - The `update --json` keys are snake_case (`repository`, `file_count`), not the Go field names in the d-plan.
  - A pprof run whose ownership is never confirmed (e.g. a run that ends inside the 5 s window) is now `invalid`. Before the fix it counted as valid with no pprof data.
  - OOM: the scope's cgroup is gone at reap time and the last tick predates the kill, so neither `oom_kill` nor `memory.peak` is reliable. A SIGKILL that rssprobe did not send is classed `oom`, with the evidence recorded.
  - `summarise` takes (c) from the nearest row with an smaps sample, independent of pprof (for `--no-pprof` and sub-second ticks).
  - Change counts come from `--save NAME` (the save the run was restored from).
  - The integration repo is 300k entries, not 10k: 10k runs finish in about 80 ms, too short for pprof ownership.
  - TC-I4 uses an external squatter that binds 6060 once the run dir appears (after pre-flight), so no extra test-only flag was needed.

### Step 7: Synthetic measurements
- `gen --seed 33 --entries 2245322`: 43 s. Predicted `main.idx` 569,792,080 B; the real fresh index was 569,792,080 B (test bed 569,634,256 B, +0.03%). `mutate`: 179,626 modified / 22,453 added / 22,453 deleted. Every incremental run's change counts matched `mutate.json` exactly.
- The 1 s tick missed the short fresh peak (4 of 6 runs failed the 5%-of-Maxrss rule), so fresh was rerun at 250 ms per the validity rule. The 1 s runs are kept as `fresh-1s`/`fresh-np-1s`. Incremental at 1 s was valid (3/3).
- TC-I4 kill path, on the large tree: a squatter on 6060 led to "pprof ownership not confirmed within 5s", SIGKILL, and the scope stopped.
- **NFR1**: fresh pprof median 1191 MiB against `--no-pprof` 1196 MiB, overhead −0.4%. `--no-pprof` variance 6.4% (<10%). Pass.

| label (2.25M entries, idx 570 MB) | n | peak RSS median | ×idx | (a) heap inuse | (b) heap idle | (c) idx maps | (d) runtime+other file | gap |
|---|---|---|---|---|---|---|---|---|
| fresh (250 ms) | 3 | 1191 MiB | 2.2× | 562 MiB (1.04×) | 62 MiB | 542 MiB (1.00×) | 41 MiB | −12 MiB (−1%) |
| incr 10% (1 s) | 3 | 2269 MiB (Maxrss 2343) | 4.2× | 448 MiB (0.83×) | 688 MiB (1.27×) | 1085 MiB (2.00×) | 45 MiB | +95 MiB (4%) |
| incr, GOGC=50 (extra) | 1 | Maxrss 2033 MiB | 3.6× | | | | | |

(a)–(d) cover ≥95% of peak in every counted run (FR4 ≥90%).

### Step 8: Test-bed measurements
- **Incident: the read-only guarantee was broken on the first attempt.**
  - `guard after` FAILed: `~/.dcfh/main.idx` had been replaced (14:57:02, during run 3) and `cache.idx` consumed.
  - Cause: a dcfh bug. `update`/`status`/`diff`/`dupes` set `DisableFlagParsing: true`, so the global `--meta-dir` is ignored and the repo is discovered from the cwd (`~`). Reproduced in the workspace: the external copy stayed unchanged and the cwd repo was written.
  - The synthetic runs were unaffected only because their cwd's `.dcfh` *was* the meta dir.
  - The harness's post-run `Repository == root` check could not catch it, since the root is the same either way.
- **Recovery (user chose restore)**:
  - The originals, sha256-identical to `guard before`, were copied back with `cp -a`, and the dir mtime was reset. `guard after` then PASSed: every entry under `~/.dcfh` matches in sha256, size, mode and mtime, and there are no new dcfh files under `~`.
  - Residue: the mtime of `~` itself changed (14:57:15), which is outside the guard's scope.
- **Harness fix**:
  - For an external meta dir, `run` now starts dcfh with `cwd = META`. `DiscoverRepository` resolves a `*.dcfh` cwd via `ResolveRepository`, so this doesn't depend on the flag.
  - Hard check: `META/main.idx` must have been replaced, otherwise the run is invalid.
  - Proved in the workspace before rerunning: the internal index was unchanged and only the external copy was written.
- **Rerun**: `guard before` → copy → copy hashes equal `guard before` → 0 invalid entries in both copies → `metasave tb` → run 1 → `guard after` PASS → 0 `.dcfh/` paths in the new index → runs 2–3 → `guard after` PASS. The incident runs are kept aside as `tb-incident` and not counted.

| test bed | n | entries | changes (M/A/D) | peak RSS median | Maxrss median | ×idx |
|---|---|---|---|---|---|---|
| tb (250 ms) | 3 | 2,311,521 | 1,410 / 76,512 / 10,313 | 2374 MiB | 2430 MiB | 4.2× |

- **FR5**: synthetic incremental Maxrss 2343 MiB scaled by entries (×1.0295) predicts 2412 MiB; the test bed measured 2430 MiB (+0.7%, within ±20%). Same structure: peak in the post-pipeline `load` phase, with index mappings at about 2.0×.

### Step 9: Analysis and findings
**Timeline (incremental, 1 s ticks)**:
- t=1: load. Old `main.idx` fully resident (checksum verify), plus the comparison skiplist: 0.93 GB.
- t=2–7: walk/compare/hash plateau, 1.65–1.72 GB.
- t=8: after the rename, `Stats()` maps the new `main.idx` (+568 MB) and builds a second skiplist, while the old mapping is still held as `(deleted)`. Peak 2.34 GB.

**Fresh**: the walk/hash pipeline runs at **≈25 MB**. The whole 1.19 GB peak is `Stats()` at exit.

**Heap at peak** (inuse, pprof):

| site | MB | ×idx |
|---|---|---|
| skiplist key copies (`NewSkiplistWrapper.func1`) | 250 | 0.44× |
| skiplist nodes (`ZeroCopySkiplist.Insert`) | 208–219 | 0.38× |
| `Refs` (`parseTrackedEntries`) | 41–44 | 0.07× |

Together these are ≥90% of in-use heap (FR3 AC ≥80%).

**Hypotheses**:
- **H1 (retained `Refs`)**: confirmed present, but only 41–44 MB (0.07×, <5% of peak), so low priority alone.
- **H2 (mapped index pages)**: confirmed and major. 1.0× for the whole run, 2.0× at the incremental peak. `MADV_COLD` would not lower RSS without pressure. `MADV_DONTNEED` would, and is correctness-safe on an unmodified `MAP_PRIVATE` file mapping (refault from the page cache); the existing BACKLOG note said otherwise and has been corrected.
- **H3 (write phase scales with the merged set)**: ruled out for retention. The writer flushes in batches of 64. `serialiseSkiplistEntry` is 498 MB of cumulative *allocation* but is not in-use at the peak.
- **H4 (GC headroom)**: confirmed. Idle-unreleased heap is 0.6–0.75 GB (1.1–1.3×) at the incremental peak. `GOGC=50` cut Maxrss by 13% (−307 MiB).

**`status`** shares the load and compare path, but not `Stats()`-after-write. Expect the 1.65–1.72 GB plateau, not the 2.3 GB peak (inferred, not measured).

**Ranked candidate fixes** (BACKLOG, Identified in: Task 33):

| # | fix | measured component | saving (2.25M) | size | risk |
|---|---|---|---|---|---|
| 0 | Global `--meta-dir` ignored by update/status/diff/dupes | correctness, writes the wrong repo | n/a | S | low (Very High priority) |
| 1 | `Stats()` after update reloads the new index | new mapping 1.0× + skiplist 0.85× | incr ≈0.6–0.7 GB (−27–30%); fresh ≈1.17 GB (−98%) | S | low |
| 2 | Release or drop-behind retained read-only index mappings | old mapping 1.0× | up to 0.57 GB through the run | M | low–medium (refaults) |
| 3 | Zero-copy skiplist keys for mmap-backed entries | key copies 0.44× | ≈0.25 GB | M | medium (lifetime) |
| 4 | Sorted-slice iterator instead of skiplist for read-only loaded indices | nodes 0.38× + keys + alloc churn | ≈0.46 GB plus GC headroom | L | medium (read-only views only; caller-declared access mode) |
| 5 | Return freed heap to the OS between update phases | idle heap 1.1–1.3× | up to 0.3 GB measured (GOGC=50) | S | low |

Fixes 1+2 alone would bring the incremental peak from about 4.2× to about 2× of index size. Adding 3+4 would leave roughly the mapping window plus scan state.

The old "Consider MADV_COLD…" BACKLOG entry is folded into #2. The "Repo handle leaks per-call config overrides" entry still cross-references the old title; `backlog-manager` cannot edit bodies, and #2 says it supersedes that entry.

### Step 10: Cleanup
- Held until task close (NFR4 says the workspace goes "at task close"), so the user can review, and so any follow-up experiment (e.g. a scratch-build `MADV_DONTNEED` measurement) can reuse the saves. `/var/tmp/dcfh-t33` holds the test-bed copy and saves, mode 0700.

## Blockers Encountered
- Test-bed write via the `--meta-dir` bug (see Step 8). Resolved by restoring the originals and the cwd=META harness fix; reported to the user, who chose the restore.

## Deferral Check
Before marking status=Finished, verify:
- [x] All steps from d-implementation-plan.md executed (Step 10 is scheduled for task close, per NFR4)
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed. FR7 failed on the first attempt (incident), then held on the rerun
- [x] All design guidance in c-design-plan.md followed
- [x] No planned work deferred without user approval
- [x] If work deferred: n/a. Fixes are BACKLOG follow-ups by design (discovery)

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
See j-retrospective.md. Review after exec demoted #3 to Low (lifetime and in-place-write hazards; #4 removes the keys from the update path anyway).

## Security Review

**State**: findings

Security review of the implementation-exec changeset for task 33. Changeset: `/tmp/-~-repo-dircachefilehash-task-33/security-review-changeset-implementation-exec.out`.

**Scope.** No production code changed. The changeset holds BACKLOG.md edits, the CWF plan and exec docs, `tools/pathhist.json` (bucket counts only) and the throwaway harness `implementation-guide/33-discovery-update-rss-memory-usage/tools/rssprobe.go`, which is `//go:build ignore`.

**What I checked and found clean**
- **(a) Command construction:** every spawn uses `exec.Command` with a list of arguments. There is no `sh -c`. `cp` and `systemd-run` both put `--` before their path arguments. The unit name is built from `--label`, which is checked against `^[a-z0-9-]+$`. `--memory-max` becomes a single `MemoryMax=…` argument, so nothing passes through a shell.
- **(b)** Not applicable: there is no Perl, and no git output is parsed.
- **(c) Prompt injection:** the committed docs contain only aggregate figures. dcfh's stderr and the goroutine dumps stay under `/var/tmp/dcfh-t33`, which is mode 0700.
- **(d) Environment variables:**
  - `cleanEnv` strips `DCFH_*` and `GO*`.
  - `--env` keys must match a regex. They can include things like `LD_PRELOAD`, but only the operator sets them.
  - `DCFH_PPROF` exposes heap data on localhost. The plan explicitly accepts this because the host is single-user.
  - A squatter on port 6060 is handled: the child's argv must match `/debug/pprof/cmdline`, and the socket inode must appear in `/proc/<pid>/fd`. If not, the run is killed and marked invalid.
- **Destructive paths:** `metarestore`'s `RemoveAll` runs only on a symlink-resolved path that is strictly below a workspace area, and only after the save's manifest is re-verified. The new post-run check marks a run invalid if `META/main.idx` was not replaced, so a write that landed in another repo can no longer count as a valid run.

**Findings**

1. **`diffCounts` has the same ignored-`--meta-dir` problem that caused the incident** (`rssprobe.go`, `diffCounts`, around changeset line 2606).
   - It runs `/usr/bin/dcfh --json --meta-dir META diff LEFT RIGHT` without setting `c.Dir`.
   - In v0.13.32, `diff` sets `DisableFlagParsing` just like `update`; the new BACKLOG entry says so. So `--meta-dir` is ignored, and dcfh finds its repo from whatever directory rssprobe was started in.
   - Diffing two `.idx` file paths seems to be read-only, since only `fs-scan`/`filesystem` refreshes `cache.idx`. But it still opens whichever repo that starting directory leads to. That could be `~/.dcfh` if rssprobe is launched from `~`, and the d-plan's `pathhist` step already runs from `cd ~`.
   - The fix applied to the `update` launch (start in META for an external meta dir, otherwise root) was not applied here.
   - **Fix:** set `c.Dir` the same way as `cmdRun` does: META for an external meta dir, root for an internal one.

2. **`gen` and `mutate` skip the ownership check on the workspace root** (`cmdGen`, `cmdMutate`).
   - `metasave`, `metarestore`, `run`, `guard` and `selfcheck` all call `secureDirs(ws, …)` before writing. `gen` and `mutate` go straight to `underAny`.
   - `underWS` resolves symlinks on both the candidate path and the base. So if `/var/tmp/dcfh-t33` already existed and belonged to another user (possible, since `/var/tmp` is world-writable and only `/var/tmp` itself is covered by `protected_symlinks`), a symlink inside it would pass the prefix check.
   - `gen` would then write files to the redirected location, and `mutate` would overwrite 8% and delete 1% of the files it finds there.
   - The single-user host makes this unlikely to be exploited. Even so, the design says that on reuse every workspace directory must be owned by the user, mode 0700 and not a symlink.
   - **Fix:** have `underWS` call `secureDir(ws)` and `secureDir(ws/sub)` itself, so every caller gets the check rather than relying on each one to remember.

3. **Pattern risk (e): `summarise` only redacts when asked.**
   - It prints each run's raw `stderr.txt` unless `--redact` is passed, and `meta.json` does not record whether a run was a test-bed run.
   - Safe here because the output goes to the terminal and is not committed. Audit future uses where `summarise` output might be redirected or pasted into the committed task dir, since test-bed stderr could then carry `~matt` paths. Recording the test-bed flag in `runMeta` and redacting automatically would remove that dependency on the operator.

```cwf-review
state: findings
summary: diffCounts misses the cwd fix for the ignored --meta-dir (same hazard as the incident); gen/mutate skip the workspace ownership check; summarise only redacts test-bed stderr when --redact is passed
```

**Resolution**: all three were fixed in the harness during this phase.
- `diffCounts` now runs dcfh from `dcfhDir(meta, root)`, the same cwd rule as `run`.
- `underWS` now calls `secureDirs(ws, ws/sub)` for every caller.
- `runMeta.Testbed` is recorded, and `summarise` redacts those runs automatically.

Re-verified: selfcheck passes, `summarise` on `tb` prints line counts only, and the external-meta repro writes only the external copy. The test-bed diffs that ran before the fix were read-only (two `.idx` paths, no scan), and `guard after` PASSed.
