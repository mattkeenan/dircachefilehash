# Streaming merge-iterator for update and status - Testing Execution
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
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

### Functional Tests
`go test -count=1 ./pkg/... ./cmd/...` and `go test -race -short ./...` (the pre-commit gate) both pass at c5f25933.

| Test ID | Test | Status | Notes |
|---|---|---|---|
| TC-1 | `TestDropPages`, `TestDropPagesNoOps` | PASS | Two adjacent ranges leave only the final partial page resident. Bytes are unchanged. Heap, unmapped and post-`Cleanup` files are no-ops. |
| TC-2 | `TestLoadLeavesMappingNonResident` | PASS | Red on 51cfeb35: 7262/7262 pages resident. Branch: ≤ 1. |
| TC-3 | `TestLoadLateCorruption` | PASS | Checksum, trailing-size and broken-chain corruptions at 10 MiB, clean and unclean, give the baseline error classes. |
| TC-4 | `TestIndexSorted` | PASS | Empty, sorted, out of order, duplicate, 255-byte prefix ordering. |
| TC-5 | `TestSortedRefsIteratorParity` | PASS | Empty path, 255-byte path and 302-byte path: paths and serialised bytes equal the skiplist iterator's. |
| TC-6 | `TestSortedRefsIteratorDropAndClose` | PASS | Drop-behind bounded mid-iteration; ≤ 1 page after `Close`; second `Close` is a no-op; cancelled ctx stops iteration. |
| TC-7 | `TestMergeIteratorMatchesSkiplistMerge` | PASS | 7 cases, including tombstone and interleaved, match the `Merge(MergeTheirs)` oracle. |
| TC-8 | `TestMergeIteratorContract` | PASS | `HasNext` counts a held look-ahead; errors are sticky from either side; `Close` runs once and returns the first error. |
| TC-9 | `TestStreamingUpdateMatchesSkiplist` | PASS | 7 scenarios × {full, path-scoped}. Stats, change-set and `main.idx` entry region equal the pre-34.3 reference. |
| TC-10 | `TestStreamingStatusMatchesSkiplist`, `TestFsScanIteratorName` | PASS | `main..fs-scan` and `main..cache+main` results and `cache.idx` bytes equal the reference. The "same second" scenario is the regression test for the `TempIndexWriter` truncation. |
| TC-10b | `TestLengthMatchesSkiplist` | PASS | Added in the f re-execution. `Length()` equals the skiplist count, including for unsorted and duplicate-path `main.idx`. |
| TC-11 | `TestCorruptMainIndex` | PASS | 4 corruptions. Path-scoped update and status fail with no change and no temps. Full update falls back to an empty base plus the cache. |
| TC-12 | `TestCorruptCacheIndex` | PASS | Update ignores the corrupt cache. Status and `diff cache+main` fail with `failed to load cache index`. |
| TC-13 | `TestCorruptTimestampedCacheSkipped` | PASS | Result is equal to the run without the corrupt timestamped cache. |
| TC-14 | `TestStreamingInterruption` | PASS | Update cancelled part-way leaves `main.idx` unchanged and no temps. Status cache state equals the reference under the same cancellation. |
| TC-15 | `TestPopBackupRestoresByRename` | PASS | Red on 51cfeb35: same inode. Branch: new inode, mode 0640, no temp left. |
| TC-16 | `TestPopBackupRenameFault` | PASS | Index unchanged, temp removed. |

### Non-Functional Tests
**NFT-1, RSS A/B.**
- **Setup:** Task 33 corpus (2,245,322 entries, `main.idx` 569,792,080 B = 543.4 MiB, already 10 % mutated). Baseline 51cfeb35 against branch c5f25933, 3 interleaved runs each. Max RSS, faults and time come from `getrusage` of the child.
- **Scripts** (scratchpad): `/tmp/claude-{uid}/-~-repo-dircachefilehash/093c56cb-5fd7-4d50-a28a-317fcb1e3bfa/scratchpad/nft1.sh` and `.../ru.py`.
- **Index states:** incremental and "status 10 %" start from the pre-mutation index. "Status clean" starts from the index of a fresh update of the mutated tree.

Medians:

| run | base RSS | branch RSS | × `main.idx` | base wall | branch wall | base minflt | branch minflt | majflt |
|---|---|---|---|---|---|---|---|---|
| fresh update | 24.1 MiB | 24.3 MiB | 0.04 | 6.35 s ¹ | 6.3 s ¹ | 137,725 | 142,722 | 0 / 0 |
| incremental update (10 %) | 1650.9 MiB | 162.3 MiB | **0.30** | 7.4 s | 6.3 s | 307,834 | 77,824 | 1 / 1 |
| status, 10 % changed | 2703.5 MiB | 409.5 MiB | **0.75** | 10.0 s | 7.2 s | 633,842 | 173,506 | 1 / 1 |
| status, clean | 2639.6 MiB | 176.3 MiB | **0.32** | 9.6 s | 6.9 s | 564,231 | 88,644 | 1 / 1 |

¹ Fresh wall time from a separate run of 8 interleaved runs per build (`fresh.sh`): baseline values 6.0–7.6 s, branch 6.2–7.1 s. The 3-run medians (6.2 s against 6.9 s) were within that noise. The fresh path does not touch the changed comparison code.

**Pass against NFR1:**
- incremental update and both status runs are below 1.0×;
- fresh update is ≤ 0.2×;
- wall time is at or below baseline everywhere (−15 % to −28 % on the changed paths);
- `majflt` is unchanged;
- `minflt` fell by 75–85 %, because whole-mapping touches and skiplist allocation are gone.

**Byte identity (AC1):**
- `main.idx` entry regions (`cmp -i 104`) are identical across all three incremental runs;
- status `--json` output is identical for both status shapes in every run;
- update `--json` differs only in `time_elapsed`.

**First-run failure (fixed in f, see below):** status was 1.19 GB (clean) and 1.48 GB (10 %).

**NFT-2, concurrency:** the `-race` gate passes. The new tests passed 5 runs in a row under `-race`.

**NFT-3, security:**
- fixtures are under `t.TempDir()`;
- the A/B ran only on the disposable corpus copy at `/var/tmp/dcfh-t33` (0700);
- baseline binaries were built in a separate worktree.

## Test Failures
1. **NFT-1 status above 1.0× on the first run.**
   - Reproduce: `dcfh --json status` on the corpus at bc2d0710 gave 1191 MiB clean and 1489 MiB at 10 %.
   - Attribution:
     - `GODEBUG=gctrace=1` showed a peak heap of about 240 MB, against about 2 GB on the baseline. So the excess was mapping residency, not heap.
     - Clean status: `statusFraming` → `Info` → `Length()` built a skiplist over the whole index.
     - 10 %: `detachResult` cloned the result paths after the iterators had dropped the mapping, which refaulted nearly every page.
   - Both were fixed in an f re-execution (c5f25933), with a parity test added. The re-run figures are in the table above.

## Coverage Report
`go test -coverprofile ./pkg/` (package 70.6 %). New and changed functions:

| function | coverage |
|---|---|
| `dropPages`, `mainIterator`, `overlayCache`, `restoreByRename`, `newSortedRefsIterator`, `sortedRefsIterator.Close`, `newMergeIterator`, `mergeIterator.{HasNext,Close,fail}` | 100 % |
| `verifyHeaderChecksum` | 96.2 % |
| `mergeIterator.Next` | 95.0 % |
| `OpenRef`, `refreshFsScanCache` | 94.7 % |
| `madviseDrop` | 90.0 % (the madvise-error log branch is not exercised, as planned) |
| `fill` | 90.0 % |
| `sortedRefsIterator.Next` | 88.9 % |
| `parseTrackedEntries` | 87.5 % (the pre-existing debug-only validation branches) |
| `mainCacheIterator` | 87.5 % |
| `NewTempIndexWriter` | 84.6 % (the remove-error branch) |
| `loadMainIndexShared` | 72.7 % (the `createEmptyIndex` failure branches) |

A few functions are below the 90 % target. The uncovered lines are error branches that need filesystem fault injection beyond the existing seams.

## Security Review

**State**: error

error: cap exceeded: 510 production lines > 500

### Manual re-run (at the user's request, over the cap)

**State**: findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-testing-exec.out`. The three low-severity, non-blocking findings match the implementation-exec review:
1. `verifyHeaderChecksum` calls `madviseDrop` without the `mapped` guard. This conflicts with KD5.
2. `NewTempIndexWriter` does remove-then-open without `O_EXCL`, so a cross-process same-second race could still truncate in place.
3. `restoreByRename` creates a fixed-name `.restore.tmp` with `os.Create`, which follows symlinks and truncates.

Side note: `len(File.Data)` is read without the lock in `sortedRefsIterator.Close` and in the deferred drop; passing `math.MaxInt` would avoid it.

Status: surfaced to the user for a fix-or-accept decision.

## Pass 2 Results
Re-run at 13a8f5e3, after the f re-execution that fixed the three security findings.

**Functional:** build, vet and golangci-lint are clean (0 issues). `go test -count=1 ./pkg/... ./cmd/...` and the `-race` gate (`checkptr=0`) both pass. TC-1 to TC-16 are green, and so is the new `TestPopBackupIgnoresPlantedTempSymlink`.

**NFT-1** uses the same script, corpus and baseline (51cfeb35), with the branch binary rebuilt. Medians of 3:

| run | base RSS | branch RSS | × `main.idx` | base wall | branch wall | base minflt | branch minflt | majflt |
|---|---|---|---|---|---|---|---|---|
| fresh update | 24.2 MiB | 24.4 MiB | 0.04 | 7.3 s | 7.5 s | 135,251 | 143,313 | 0 / 0 |
| incremental update (10 %) | 1647.0 MiB | 161.9 MiB | **0.30** | 7.3 s | 8.1 s ¹ | 308,982 | 79,003 | 1 / 1 |
| status, 10 % changed | 2962.0 MiB | 407.2 MiB | **0.75** | 10.1 s | 8.9 s | 638,297 | 172,002 | 1 / 1 |
| status, clean | 2641.8 MiB | 175.6 MiB | **0.32** | 9.8 s | 8.4 s | 569,431 | 86,679 | 1 / 1 |

¹ The incremental wall-time median is over +5 %, but within the spread: baseline runs took 7.2–9.5 s and branch runs 6.2–8.3 s. Pass 1 had the branch at −15 %.

The RSS targets are still met, and RSS is unchanged from Pass 1. Byte identity (AC1) holds: `main.idx` entry regions are identical across baseline and branch runs, and status `--json` output is identical for both shapes.

### Security Review (Pass 2)

The helper at the default cap failed with `error: cap exceeded: 601 production lines > 500`. At the user's request it was re-run with `--max-lines=1000`. There is no config key for the cap, so a persistent change needs CwF upstream.

**State**: findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-testing-exec.out`. Summary of the single low-severity finding, category (e):
- the comments on `NewTempIndexWriter` and `writeRestoreTemp` claim that `O_EXCL` excludes concurrent writers, or refuses planted files;
- the `os.Remove` just before each open defeats that: `O_EXCL` only guards the gap between the remove and the open;
- this is not a regression (the baseline's `O_TRUNC` was worse), and the behaviour is safe;
- fix: correct both comments, or make temp names unique per process (or add a repository lock).

Side note from the reviewer: the `scanWriteSink` comment still says Diff detaches its result, which is out of date.

Surfaced to the user for a fix-or-accept decision.

## Pass 3 Results
This pass re-tests after f Pass 3 (comment fixes) and f Pass 4 (`verifyHeaderChecksum` now takes `*mmapIndexFile`).

Vet and golangci-lint are clean (0 issues). `go test -count=1 ./pkg/... ./cmd/...` and the `-race` gate both pass. A targeted rerun of TC-1, TC-2, TC-3, TC-9, TC-10, TC-14, TC-15 and TC-16 passed: 10 top-level tests.

NFT-1 was not re-run. The checksum loop calls the same `dropPages` and drops the same windows, so RSS is unaffected. The Pass 2 figures stand.

### Security Review (Pass 3, `--max-lines=1000`)

**State**: findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-testing-exec.out`. There is one low-severity finding, F1:
- The two new `//nolint:gosec // G304` rationales in `writeRestoreTemp` cite guards that don't hold.
  - `backup` comes from `latest.BackupFile` in the metadata JSON, and only the backup directory is confined.
  - `tmp` is confined only on the `RunFix` path. `dcfhfix` calls `PopBackup` directly.
- It can't be exploited across a trust boundary: `.dcfh/fixes` is owned by the user, and the old `copyFile` had the same data flow.
- Fix:
  - reword the rationales, or
  - better, check that `filepath.Dir(latest.BackupFile)` is `BackupDir(indexFile)` before restoring. That would also protect `removeBackupFiles`.

Surfaced to the user.

## Pass 4 Results
This pass re-tests after f Pass 5, which confines backup metadata to its stack (the user's decision on F1).

Vet and golangci-lint are clean (0 issues). `go test -count=1 ./pkg/... ./cmd/...` and the `-race` gate both pass, and so does the new `TestPopBackupRefusesBackupOutsideStack`, which is red on the pre-fix code (see f Pass 5). NFT-1 is not affected: no index load or streaming code changed.

### Security Review (Pass 4, `--max-lines=1000`)

**State**: no findings

Verbatim output: `/tmp/-~-repo-dircachefilehash-task-34.3/security-review-output-testing-exec.out`. F1 is fixed. The pattern note says indices must be replaced only by rename.

The reviewer says a "repo lock" serialises temp writes. This repo has no lock between processes (see the Pass 2 finding), so the same-second clash is still possible. As before, it is no worse than the baseline.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
- Peak RSS can come from a caller outside the planned path (status framing's `Length()`). Profile the whole verb, not only the pipeline.
- Lazy cloning (`detachResult`) is incompatible with drop-behind: clone while the page is resident.
- A GC trace separates heap from mapping residency quickly.
