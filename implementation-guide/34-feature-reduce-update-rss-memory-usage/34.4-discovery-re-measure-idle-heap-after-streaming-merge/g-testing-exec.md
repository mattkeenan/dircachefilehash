# Re-measure idle heap after streaming merge - Testing Execution
**Task**: 34.4 (discovery)

## Task Reference
- **Task ID**: internal-34.4
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: discovery/34.4-re-measure-idle-heap-after-streaming-merge
- **Template Version**: 2.1

## Goal
Run e-testing-plan's cases against the patched harness, the driver and the committed record.

## Results
| case | result | evidence |
|---|---|---|
| TC-U9 | PASS | Red before the change: 3 FAILs. Green after: all 5 cases (f Step 3). |
| TC-U10 | PASS | Red before the change: 7 FAILs. The 4 `run`-combination cases already passed on the stub, because it fails later at `checkRoot` (f Step 3). Green after: all cases, and the sentinel marker is absent. |
| TC-U1–U8 | PASS | All green with `--bin $S/wt/dcfh`. `strace -f -e execve` shows U8 executing `$S/wt/dcfh init` and `update`, and no `/usr/bin/dcfh`. |
| TC-P | PASS | The committed patch applies to a fresh copy of the Task 33 file. The result is byte-identical to the measured copy, and `gofmt -l` and `go vet` are clean. |
| TC-S1 | PASS | Rejected: `PROBE` unset, relative `BIN`, symlinked `BIN`, and `VER` without `d51a0f33`. |
| TC-S2 | PASS | Rejected: `--n 0`, `--shapes bogus`, `--tick 1s`, `--env LD_PRELOAD=x`, `--env GOGC=50x`, `GOGC` given twice, and an existing suffix. The `saves/` and `runs/` listing hash was unchanged across all S1/S2 cases. |
| TC-S3 | PASS | `shellcheck` is clean. |
| TC-I1 | PASS | `setup` produced three saves with manifests. `saves/fresh/data/main.idx` is 569,792,080 B. `setup-clean` was valid with exit 0, and its `main.idx` is within 1 %. |
| TC-I2 | PASS | Every `metarestore` reported success, and each checks its own manifest before and after the copy. No restore failed in 66 runs. |
| TC-I3 | PARTIAL | At 250 ms, all four runs were run-valid but attribution-invalid. At 100 ms, incr and statusclean were valid; fresh and status10 were invalid for structural reasons (f D4/D5). The other checks passed: incr met `--expect-changes`, status10 met `--expect-cache-write`, and every run with a pprof row had its `pprof_ok` and `idx_rss` rows within 1 row of the peak. |
| TC-I4 | PASS | Nothing under `$HOME/.dcfh` or the repository's `.dcfh` changed after the marker. No dcfh or `.idx` file appeared outside `/var/tmp/dcfh-t33` or `$S`. |
| TC-A1 | PASS | incr: 3 valid of 3. statusclean: 3 valid of 5, the retry history being base 1/3 then base2 2/2. fresh and status10 are recorded as limitations with their reasons. |
| TC-A2 | PASS | (b) recomputed from `summarise --redact`. Worst valid: incr 96.5 MiB, statusclean 92.2 MiB, both above 54.3 MiB, so FR3 does not close. FR4's three criteria were recomputed from the trial table (f Step 7): GOGC=50 fails wall time on fresh; GOMEMLIMIT fails "no shape raised"; the result is inconclusive. |
| TC-A3 | PASS (coverage limited) | `pprof -top` on status10-base/r02 gives four sites totalling 85.1 % of 121.5 MB. The profile covers the compare phase; the ≈100 MiB end-of-run spike is unattributed, and the reason is recorded. |
| TC-A4 | PASS | LSP `incomingCalls` at HEAD: `pkg` is unchanged since `d51a0f33`. The dynamic figure, 47.5 MB of which 19 MB are keys, comes from status10-base/r02. |
| TC-A5 | PASS | `backlog-manager validate --all` is clean. Both items reflect the decisions. Parent plan commit `11b6aff9` names 34.5 and 34.6 as not needed. |
| TC-A6 | PASS | `git diff d51a0f33 --stat` lists only this task's directory, the parent `a-task-plan.md` and `BACKLOG.md`. |
| NFT-1 | PASS | Profiled medians against NFT-1 are within 10 % except statusclean (−12.5 %). Its `--no-pprof` median is 176.6 MiB against NFT-1's 175.6, so the gap is GC-timing variance and the profiler adds no overhead. |
| NFT-2 | 2 of 4 within | See below. |
| NFT-3 | PASS | Nothing staged includes `.pb.gz`, `timeline`, `stderr` or corpus paths (checked before each commit). |
| NFT-4 | PASS | `git diff d51a0f33 -- implementation-guide/33-*` is empty. |

### NFT-2 reproducibility
One new run per shape, using suffix `nft2` at 100 ms:

| shape | Maxrss | recorded range | ±5 % of median | verdict |
|---|---|---|---|---|
| fresh | 26.4 | 24.5–27.0 | — | within |
| incr | 150.7 | 152.6–177.2 | 167.8–185.4 | **miss**, 1.9 MiB below |
| status10 | 425.8 | 397.3–421.1 | 379.1–419.0 | **miss**, 4.7 MiB above |
| statusclean | 152.4 | 151.8–176.7 | — | within |

These are reported, not retried. Run-to-run Maxrss varies by up to ≈15 %, because the peak depends on when GC fires relative to the load and output bursts. Three runs per shape do not cover the full spread. The FR3 decision is not affected: it rests on (b), which exceeded the threshold in two incr runs and one statusclean run.

## Coverage
- Every new validity rule has both a rejecting case and an accepting case.
- Every input check has a rejecting case.

## Failures
None in the harness or the driver.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective 34.4 (discovery: no h/i phases)
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
- On this corpus, three runs per shape under-sample the GC-timing variance. A later re-measure should use n ≥ 5 for Maxrss comparisons.

## Security Review

**State**: no findings

No product code changes. `pkg/` and `cmd/` are untouched. The changeset contains the task workflow docs (a–g, plus an unfilled j template), the BACKLOG and parent-plan edits, and two harness files: `tools/measure.sh` and `tools/rssprobe-34.4.patch`. The two harness files were re-checked, because they are the only executable surface.

- **(a) Command construction.** In `measure.sh`, every expansion is quoted and every input is allowlisted: `SUFFIX`, `--n`, `--tick`, each `--shapes` element and `--env`. The patch execs in list form, and `--cmd` is limited to `update|status`. `checkBin` (absolute, not a symlink, regular file, owned by the user, not group- or world-writable) runs before any exec. The TOCTOU window between check and exec needs write access to the user's own scratchpad, so it is not a real risk.
- **(b) External output.** No git output is parsed. `jq -r` reads the probe's own `meta.json`, and each value is only compared with a literal or used in integer arithmetic.
- **(c) Prompt injection.** The docs, BACKLOG items and parent-plan table are plain measurement prose. NFT-3 records that no raw profiles, timelines, stderr or corpus path lists were staged.
- **(d) Environment variables.** `PROBE`, `BIN` and `VER` are checked. dcfh children run under `cleanEnv`, which strips `DCFH_*`/`GO*`; only the allowlisted `GOGC`/`GOMEMLIMIT` values are added back.
- **(e) Pattern risks.** Informational only:
  1. `initmeta`'s `os.RemoveAll` is behind three guards: `underAny`, `meta == root/.dcfh`, and `secureDir(root)`. Keep all three in any reuse.
  2. `measure.sh`'s `check_file` does not reject a group- or world-writable `PROBE`, unlike Go's `checkBin`. This is safe while `PROBE` lives in the private scratchpad.
  3. The f-phase note on the unquoted path in the never-run sentinel script still applies.

```cwf-review
state: no findings
summary: Docs/harness-only changeset; inputs allowlisted, list-form exec, binary and RemoveAll guarded; informational notes only (PROBE writability unchecked in shell, unquoted sentinel path).
```
