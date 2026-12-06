# Streaming merge-iterator for update and status - Testing Plan
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
Prove three things:
- results and corruption handling are identical to the baseline (FR1–FR3);
- page release is safe (NFR5);
- the RSS targets are met (NFR1).

## Test Strategy
### Test Levels
- **Unit**: `madviseDrop` / `dropPages`, load-time drop and `Sorted`, `sortedRefsIterator`, `mergeIterator`, `PopBackup`.
- **Integration (pkg)**: update (full and path-scoped), status, and `Diff`, run on fixtures built in `t.TempDir()`.
- **Regression**: the existing `go test ./pkg/... ./cmd/...` suites pass unchanged. In particular: memo, atomic-update fault, status/diff byte-identity (`runDiffLike`), dupes, dcfhfind and fix-backup.
- **A/B system**: baseline build (57be8bc5) against the branch build, on the Task 33 corpus.

### Test Coverage Targets
- Every new function ≥ 90 % of statements. `madviseDrop`'s errno log branch is noted as untested.
- Every `mergeIterator` branch is covered: less, greater, equal, base exhausted, overlay exhausted, error on each side.
- Residency is asserted with `unix.Mincore`. That is a Linux-only test file (`//go:build linux`), because `Mincore` semantics differ elsewhere.

### Red states
Write these against the baseline first. They must fail there, and the failures are recorded in f:
- TC-2 (mapping resident after load);
- TC-15 (in-place `PopBackup`).

The other new tests fail to compile on the baseline.

## Test Cases
### Functional Test Cases
**Page release (KD5)**
- **TC-1 `dropPages`**:
  - **Given** a mapped temp file of 4 MiB + 123 B, with every page touched.
  - **When** `dropPages` runs over two adjacent ranges, the first ending off a page boundary.
  - **Then**:
    - `Mincore` shows the union non-resident apart from the final partial page, with no gap between the ranges;
    - every byte reads back unchanged;
    - the return value is the page-aligned end.

  Also: a heap-backed file, a file with `mapped` unset, and a file after `Cleanup` are each a no-op, and offsets that are negative or past the end don't panic.

**Load (KD1, KD2)**
- **TC-2 load residency**:
  - **Given** a clean index larger than 3 × `dropWindow`.
  - **When** it is loaded through `loadIndexShared`.
  - **Then** at most one page of the mapping is resident (`Mincore`). The baseline is fully resident, so this test is red there.
- **TC-3 late corruption**:
  - **Given** clean indices with a corruption placed past the first window: a flipped checksum byte, a broken entry chain, and a trailing size mismatch.
  - **When** each is loaded.
  - **Then** each load fails with the same error class as on the baseline.

  The same cases on an unclean file, which has no checksum, still fail on the chain and size checks.
- **TC-4 `Sorted`**:
  - sorted input → `Sorted` true;
  - an empty index → true;
  - an out-of-order pair → false;
  - a duplicate path → false;
  - a 255-byte path that sorts before a shorter path sharing its prefix → correct under `strings.Compare`.

**Iterators (KD3, KD4, KD6)**
- **TC-5 `sortedRefsIterator` parity**:
  - **Given** an index with ordinary paths, a 255-byte path, a path over 256 bytes, and an empty path.
  - **When** it is iterated through the sorted view and through `NewBinaryEntrySkiplistIterator(buildSkiplistFromRefs(...))`.
  - **Then** the sequences are equal: paths, every metadata field, and the serialised bytes.
- **TC-6 `sortedRefsIterator` drop-behind and Close**:
  - after iterating past 2 × `dropWindow`, the range behind the cursor minus the lag is non-resident;
  - after `Close`, the whole mapping is non-resident;
  - a second `Close` is a no-op;
  - a cancelled ctx gives `iteration interrupted`.
- **TC-7 `mergeIterator` against the oracle** (table-driven):
  - **Given** base/overlay pairs: disjoint; overlay-only; base-only; equal-path override; overlay tombstone over a live base entry; both empty; one side empty.
  - **When** each pair is merged with `mergeIterator`, and separately with `skiplistWrapper.Merge(MergeTheirs)` and then iterated.
  - **Then** both give the same paths, tombstone flags and entry bytes.
- **TC-8 `mergeIterator` contract**:
  - `HasNext` is checked at each boundary, including while a look-ahead is held;
  - an error from either side is returned unchanged and stays returned (sticky);
  - `Close` closes both sides once and returns the first error.

**Wiring (KD8) — FR1**
- **TC-9 update A/B in-process**:
  - **Given** a fixture repo that has these states in turn: fresh; incremental (add, modify, delete); a cache tombstone over main; two timestamped caches (the newer wins); an out-of-order `main.idx`; a duplicate-path `main.idx`.
  - **When** update runs, both full and path-scoped.
  - **Then** the written `main.idx` and `cache.idx` entry regions, the `RepoStats` and the change-set equal the values from a reference run.
  - The reference run uses the skiplist path, `LoadMergedMainCacheIndex` + `NewBinaryEntrySkiplistIterator` fed to `runUpdatePipeline`, on an identical copy of the fixture.
- **TC-10 status and diff A/B in-process**:
  - **Given** the TC-9 states.
  - **When** `Diff(main, fs-scan)` runs, and `Diff(main, cache+main)` runs.
  - **Then** each `StatusResult` equals the result over skiplist-built iterators of the same refs.
  - Also: the fs-scan iterator's `Name()` is `"fs-scan"`.

**Corruption (FR2)**
- **TC-11 corrupt `main.idx`**, using the TC-3 corruptions placed past the first window:
  - full update compares against an empty main plus the cache, as on the baseline: everything is re-hashed, the files the cache holds are not, and the command succeeds;
  - path-scoped update fails;
  - status fails before anything is printed;
  - in every case no `cache-*.idx` or `main-*.idx` temp is left behind, and `main.idx` is unchanged where the baseline leaves it unchanged.
- **TC-12 corrupt `cache.idx`**:
  - both update modes ignore it, as on the baseline;
  - status and `diff cache+main` fail with the baseline error prefix.
- **TC-13 corrupt timestamped cache**: it is skipped, and the results equal those without that file.

**Interruption (FR3)**
- **TC-14**: a ctx cancelled part-way through the pass on a fixture of several windows. Update leaves `main.idx` byte-identical and removes the temp. Status leaves `cache.idx` as on the baseline (the timestamped file is kept for the startup merge). `TestAtomic_*` keep passing.

**`PopBackup` (KD7)**
- **TC-15**:
  - **Given** an index with mode 0640 and one backup.
  - **When** `PopBackup` runs.
  - **Then** the content equals the backup, the inode has changed (red on the baseline, which truncates in place), the mode is still 0640, and no `.restore.tmp` remains.
- **TC-16**: a rename fault injected through the `fsRename` seam: `PopBackup` errors, `.restore.tmp` is removed, and the index is byte-identical.

### Non-Functional Test Cases
- **NFT-1 RSS A/B (NFR1)**:
  - **Setup**:
    - two builds, the baseline at 57be8bc5 and the branch head;
    - the Task 33 corpus (`rssprobe gen`, with Task 33's seed if regeneration is needed);
    - an external `--meta-dir` on a disposable copy, made fresh per run from the same seed state.
  - **Measurement**: `/usr/bin/time -v` (max RSS, minor and major faults, elapsed), median of 3. A two-build A/B, as in 34.2.
  - **Runs**:
    - fresh update;
    - incremental update after `rssprobe mutate` (10 %);
    - status on a clean tree;
    - status after a 10 % mutate.
  - **Pass**:
    - incremental update and both status runs < 570 MB;
    - fresh update ≤ 114 MB;
    - wall time ≤ +5 %;
    - `ru_majflt` within ±10 %;
    - `ru_minflt` recorded.
    - The baseline status figures are recorded here for the first time.
  - **Byte identity**: the A/B outputs are compared: `main.idx` entry region via `dcfhfind --print` on both, and status `--json` (AC1).
- **NFT-2 concurrency**: the pre-commit `-race` run (`checkptr=0`) covers drop-behind racing the write stage, and status's two concurrent views of one mapping (TC-10).
- **NFT-3 security**: all fixtures live in `t.TempDir()`. The A/B runs only on the disposable copy, never on real data (the Task 33 incident).

## Test Environment
### Setup Requirements
- Go toolchain and Linux (`Mincore`, `MADV_DONTNEED`).
- For NFT-1: disk for the corpus and its copies, and `/usr/bin/time`.

### Automation
- TC-1 to TC-16 run in `go test ./pkg/... ./cmd/...` and in the pre-commit gate. NFT-1 is manual; its script lives in the scratchpad and its output is recorded in g.

## Validation Criteria
- [ ] TC-2 and TC-15 are red on the baseline (recorded in f), and green after the change.
- [ ] TC-1 to TC-16 pass, and the existing suites pass unchanged.
- [ ] NFT-1 targets are met and recorded.
- [ ] golangci-lint (including gosec) is clean.

## Status
**Status**: Finished
**Next Action**: user review of a–e, then /cwf-implementation-exec 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
TC-1…TC-15 and NFT-1 were executed and pass. Red states were shown on the pre-task code for TC-2 and TC-15. Residency is measured from pagemap rather than `mincore`.

## Lessons Learned
`mincore` cannot observe `MADV_DONTNEED` on a file mapping, so residency tests need `/proc/self/pagemap`. The real-corpus NFT caught costs that the unit tests did not.
