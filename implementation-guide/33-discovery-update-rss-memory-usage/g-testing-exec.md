# update RSS memory usage - Testing Execution
**Task**: 33 (discovery)

## Task Reference
- **Task ID**: internal-33
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: discovery/33-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status

## Test Results

### Unit (`go run tools/rssprobe.go selfcheck`, re-run after the final harness changes)
| Test ID | Status | Notes |
|---|---|---|
| U1 status/smaps | PASS | includes a truncated status file and a `(deleted)` mapping; excludes the `m.dcfhx` prefix look-alike |
| U2 MemStats | PASS (after fix) | the first canned input used invented field names (`StackInuse =`) and passed. The real format (`# Stack = inuse / sys`) surfaced in I3. Parser and canned input both corrected |
| U3 phase inference | PASS | |
| U4 ballast | PASS (after fix) | first run: (c)=0, because the compiler dropped the touch loop (dead `sink`). Fixed by using `sink` |
| U5 underWS | PASS | 6 refusals, 3 acceptances |
| U6 secureDir | PASS | |
| U7 units | PASS | |
| U8 size prediction | PASS | exact: predicted 229,744 = real 229,744; histogram estimate +0.01% |

### Integration (300k-entry repo; deviation: 10k runs finish in 80 ms, too short for pprof)
| Test ID | Status | Notes |
|---|---|---|
| I1 metasave/metarestore | PASS | stray `x.idx` gone after restore; corrupted save refused ("mismatch at config") |
| I2 mutate/gen guards | PASS | second `mutate` and `gen` into a non-empty dir both refused; 8/1/1% exact |
| I3 run end to end | PASS (after fixes) | snake_case JSON keys; MemStats format; pprof timeout at sub-second ticks. Change counts match `mutate.json`; `heap-peak.pb.gz` opens in pprof |
| I4 pprof ownership | PASS | pre-flight refuses a busy port. A squatter after pre-flight marks the run invalid. On the large tree it is killed at 5 s and the scope stops |
| I5 OOM | PASS (after fix) | `oom_kill` is unreadable after reap, so it is classified via SIGKILL-not-sent-by-us; excluded by `summarise` |
| I6 guard detects change | PASS | FAIL count 1; detail only in `after.txt` |
| I7 external root missing | PASS | pre-flight refuses |
| I8 (added) external meta dir is the only one written | PASS | added after the incident. A cwd inside a *different* repo leaves that repo unchanged and writes only the external copy |

### System (measurement runs)
| label | counted | rejected | notes |
|---|---|---|---|
| fresh / fresh-np | 3 / 3 (250 ms) | 1 s: 1/3 and 3/3 rejected (peak not within 5% of Maxrss) | reran at 250 ms per the rule |
| incr | 3 (1 s) | 0 | change counts exact |
| tb | 3 (250 ms) | 3 incident runs (`tb-incident`, not counted) | deletions 0.45% (<5%) |
| incr-gogc50 | extra, Maxrss only | peak check failed at 1 s | labelled H4 extra |

pprof missing on 0 ticks in every counted run.

### Non-Functional Tests
| Check | Status | Notes |
|---|---|---|
| NFR1 overhead | PASS | −0.4% (1191 against 1196 MiB); variance 6.4% |
| NFR4 leakage | PASS | the committed diff contains only `~/.dcfh` (plan references), the deb path and the root constant; no run output, path lists or dumps. No `sh -c` or `debug=2` in `rssprobe.go` |
| NFR5 test bed untouched | **FAIL, then recovered** | see Test Failures. Final state: `guard after` PASS, and `ls -la ~/.dcfh` is identical to the task-start listing for every entry (only `~`'s own mtime differs) |
| Security guards (U5, U6, I4, I7) | PASS | |
| `go test -race ./...` | PASS | pre-commit hook on every commit |

### Acceptance (b-requirements-plan)
- AC1 (FR1–FR4, fresh and incremental synthetic): met. Index within 0.03%; peak within 5% of Maxrss; top sites ≥90% of heap; (a)–(d) ≥95% of peak.
- AC2 (FR5 with FR7 held): FR5 met (+0.7% against scaled synthetic). FR7 failed on the first attempt and held on the rerun.
- AC3 (FR6 ranked fixes, hypotheses resolved): met. See f-implementation-exec Step 9 and BACKLOG.
- AC4 (NFR4): met.

## Test Failures
1. **FR7/NFR5: test bed written.**
   - **Repro**: `cd <repo A> && dcfh --meta-dir <B>.dcfh update`, where `B` has `[repository] root = <A>`. `A/.dcfh/main.idx` is replaced and `B` is unchanged (v0.13.32: `DisableFlagParsing` on update/status/diff/dupes).
   - **Impact**: `~/.dcfh` `main.idx` was replaced and `cache.idx` consumed during test-bed run 3.
   - **Resolution**: originals restored from the sha256-verified save (user's choice); harness changed to run with cwd = META, plus a hard "META/main.idx was replaced" check; bug filed in BACKLOG (Very High).
   - **Why the plan missed it**: the c-plan "verified" `--meta-dir` resolution by reading `ResolveRepository`, not by running the command end to end. The post-run `Repository == root` check is true for either repo.
2. U2 canned-input error and the U4 dead-loop error: see the table; both fixed.

## Coverage Report
- Not applicable for line coverage (build-ignored tool outside `./...`). Every destructive path has a refusal test (U5, U6, I1, I2), and every parser has a canned test (U1–U3), U2 now matching the real format.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout 33
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
See j-retrospective.md.

## Security Review

**State**: findings

Security review of the testing-exec changeset for task 33. Changeset: /tmp/-~-repo-dircachefilehash-task-33/security-review-changeset-testing-exec.out

**Scope.** I compared this changeset with the implementation-exec one (/tmp/-~-repo-dircachefilehash-task-33/security-review-changeset-implementation-exec.out). Three things changed since then:
- the Security Review section was added to `f-implementation-exec.md`;
- `g-testing-exec.md` was filled in;
- the three earlier findings were fixed in `tools/rssprobe.go`.

There is still no production code; `rssprobe.go` is `//go:build ignore`. I re-checked the fixes and reviewed the new prose.

**Earlier fixes verified**
1. **`diffCounts` cwd.** The new `dcfhDir(meta, root)` sets the working directory for both the `update` launch and the `diff` child, so the ignored-`--meta-dir` hazard is handled the same way at both spawn sites.
2. **Workspace ownership check.** `underWS` now calls `secureDirs(ws, ws/sub)` before it resolves the base. Every caller gets the check, including `gen`, `mutate`, `metarestore` and `run`, which reach it through `underAny`/`saveDir`. Once `ws` is confirmed as ours with mode 0700, no other user can plant a symlink between the check and the prefix test. `secureDir` refuses any path outside `ws`, so this side effect (it can create the directory) cannot reach beyond the workspace.
3. **Automatic redaction.** `summarise` now redacts when `rmeta.Testbed` is set or `rmeta.Root == testbedRoot`. The `readJSON` error it ignores can't be hit, because `attribute()` reads the same `meta.json` first and returns its error. The `Root` fallback also covers the `tb-incident` runs recorded before the `Testbed` field existed.

**Threat categories**
- **(a) Command construction.** No new spawns. All are still list-form `exec.Command`, with no `sh -c`.
- **(b) Perl / git output.** Not applicable.
- **(c) Prompt injection.** The committed docs (`g-testing-exec.md`, the review text quoted in `f-`) hold only aggregate figures, test IDs and a generic repro (`<repo A>`/`<B>.dcfh`). There is no test-bed run output, path list or goroutine dump. The only `~` strings are the plan references and constants already accepted under NFR4.
- **(d) Environment variables.** Unchanged since the last review: `cleanEnv` still strips `DCFH_*`/`GO*`, and pprof on localhost is accepted for a single-user host.

**Finding**

1. **Pattern risk (e): `dcfhDir` relies on a naming rule that nothing enforces** (`rssprobe.go`, `dcfhDir` around changeset line 2591; `checkRoot` around line 2203).
   - `dcfhDir` treats any meta dir whose base name isn't exactly `.dcfh` as external and runs dcfh with cwd = META.
   - The comment says that works because `DiscoverRepository` resolves a `*.dcfh` cwd through `ResolveRepository`. But `checkRoot` only checks the `[repository] root` value. It never requires an external meta dir to end in `.dcfh`.
   - An external meta dir with another name (say `ws/synth/tree/meta`) would pass the pre-flight. Discovery would then walk up from it, which is the same failure class as the incident: it would write `ws/synth/tree/.dcfh`, or fail with "not a dcfh repository".
   - Safe here for two reasons: every meta dir in use is either `.dcfh` or `home.dcfh`, and `underAny(treeAreas)` keeps META inside `ws`. A wrong-repo write could therefore only land inside the workspace, and the post-run "META/main.idx replaced" check would mark that run invalid.
   - Audit future reuse of `dcfhDir` (for example if it is promoted to `scripts/`, as FR6 suggests) where META isn't confined to the workspace or isn't named `*.dcfh`.
   - Fix (one condition): in `checkRoot`, reject an external meta dir whose base name doesn't end in `.dcfh`.

```cwf-review
state: findings
summary: All three implementation-exec fixes verified; one low pattern risk: dcfhDir depends on the *.dcfh naming of external meta dirs, which checkRoot does not enforce (contained to ws today)
```

**Resolution**: fixed. `checkRoot` now refuses an external meta dir whose base name doesn't end in `.dcfh`. Verified: `run --meta ws/synth-small/meta` is refused at pre-flight.
