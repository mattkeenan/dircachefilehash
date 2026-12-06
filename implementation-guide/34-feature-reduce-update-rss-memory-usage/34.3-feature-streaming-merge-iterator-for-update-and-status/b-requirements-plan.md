# Streaming merge-iterator for update and status - Requirements
**Task**: 34.3 (feature)

## Task Reference
- **Task ID**: internal-34.3
- **Task URL**: N/A (internal task)
- **Parent Task**: 34
- **Branch**: feature/34.3-streaming-merge-iterator-for-update-and-status
- **Template Version**: 2.1

## Goal
`dcfh update` and `dcfh status` keep only a bounded part of the old index in memory while comparing. Results and corruption handling stay identical.

## Baseline (57be8bc5, Task 33 corpus: 2,245,322 entries, `main.idx` 569,792,080 B, format v4)
| Run | Peak RSS | × index |
|-----|----------|---------|
| fresh update | 25 MB | 0.04 |
| incremental update (10 % changed) | 1.65 GB | 2.9 |
| status (clean; 10 % changed) | TBD, measured in g- before any change | |

Where the incremental peak goes:
- the old `main.idx` mapping, fully resident after load-time checksum and parse: 0.57 GB;
- skiplist keys and nodes: about 0.46 GB;
- idle heap: 0.6–0.75 GB.

Status maps `main.idx` once, through the memo, but builds two skiplists from it: one for the cache-refresh pass and one for the `main` side of the diff.

## Scope
The comparison side of:
- `dcfh update`, full;
- `dcfh update <paths>`, both its update pass and its cache-refresh pass;
- `dcfh status`;
- `dcfh diff main..fs-scan` (the status route).

The comparison side is the old `main.idx` plus the cache overlay: `cache.idx` and any timestamped `cache-<ts>.idx`. Other index consumers are out of scope and unchanged: `dupes`, `dcfhfind`, `diff` between stored refs, snapshots, recovery.

## Functional Requirements
- **FR1 — Same results.** For any repository state, each in-scope command produces the baseline's output:
  - status categories, paths and byte counts;
  - `--json` output;
  - interactive-tree data;
  - the bytes of the written `main.idx` and `cache.idx`, timestamps aside.

  This covers the overlay rules (cache over main, newer timestamped cache over older, a cache tombstone hiding a main entry). It also covers an index whose entries are out of order or contain duplicate paths, which the baseline sorts and collapses.
- **FR2 — Same corruption handling.** Every case the baseline detects at load gives the baseline outcome (fail, fall back, or skip a timestamped cache):
  - checksum mismatch;
  - truncation;
  - a broken entry chain;
  - a size mismatch, wherever in the file it lies;
  - an unclean file that is structurally malformed.

  All of these are detected before any entry from that index reaches the comparison. So no output is printed, no file is hashed, and no temp is written from a corrupt index.
- **FR3 — Interruption.** Cancelling part-way through the pass leaves `main.idx` unchanged and the cache files as the baseline leaves them.

### User Stories
- **As a** user with a multi-million-file repository on a memory-limited host **I want** `update` and `status` to use memory well under the index size **so that** they are not OOM-killed and don't evict my working set.
- **As a** user **I want** a corrupt index handled exactly as today **so that** I never get an index rebuilt from bad data.

## Non-Functional Requirements
### Performance (NFR1)
Conditions:
- Task 33 corpus (v4), `rssprobe` harness, external `--meta-dir` on a disposable copy;
- kernel max RSS, median of 3 runs.

Targets:
- Incremental update (10 % changed) peak RSS < 1.0× `main.idx`.
- Status peak RSS < 1.0× `main.idx`, both clean and 10 % changed.
- No regression:
  - fresh update ≤ 0.2× `main.idx`;
  - wall time within +5 % of baseline per run;
  - `ru_majflt` within baseline ±10 %.

Legacy v2/v3 indices are copied onto the heap and are exempt; FR1/FR2 still apply.

### Usability (NFR2)
- No new flags or config, and no change to output or exit codes.

### Maintainability (NFR3)
- Hwang-Lin is unchanged. The streaming view is one more `BinaryEntryIterator` implementation.
- Callers opt in explicitly. Any other caller keeps the skiplist (BACKLOG "Sorted-slice iterator…", access-mode rule).

### Security (NFR4)
- No new input surface. Index bytes stay untrusted, and every bound read from the mapping is validated before use, as today.

### Reliability (NFR5)
- `main.idx` is replaced only on complete success, as today.
- Releasing memory never invalidates an entry still in use, including old entries the write stage copies and change-set paths that alias the mapping.

## Constraints
- No on-disk format change. `TempIndexWriter` remains the only writer. Main and cache stay read-only mappings.
- Status still hashes changed files and writes `cache.idx`.
- Invariant relied on: dcfh never modifies a loaded index in place, and all replacement is by rename. An external in-place writer is out of scope; the baseline is equally exposed to one.
- Linux is the measured platform. Elsewhere, memory-release hints may be no-ops but must not change behaviour.
- a-task-plan milestone 2 ("checksum during the pass") is restated as an outcome in FR2 and NFR1: validation must not leave the whole mapping resident. Design chooses how.

## Decomposition Check
- [ ] **Time**: >1 week? No.
- [ ] **People**: >2 people? No.
- [x] **Complexity**: 3+ concerns? Yes: iteration, validation residency, page release, mapping lifetime.
- [ ] **Risk**: needs isolation? No; FR1 and FR2 are verified by A/B.
- [ ] **Independence**: separable? Weakly; see a-task-plan.

1 signal. No decomposition.

## Acceptance Criteria
- [ ] **AC1 (FR1)**:
  - the existing pkg and CLI suites pass unchanged, including `-race` with `checkptr=0`;
  - A/B on the corpus gives a byte-identical `main.idx` (timestamps aside) and identical status `--json`;
  - added cases: a cache tombstone over main; two timestamped caches; an out-of-order or duplicate-path `main.idx` and `cache.idx`.
- [ ] **AC2 (FR2)**: each of `main.idx`, `cache.idx` and a timestamped cache gives the baseline outcome, with no status output and no leftover temp, for these cases:
  - checksum mismatch;
  - truncation;
  - a broken chain beyond the first MB;
  - a trailing size mismatch;
  - an unclean malformed file.
- [ ] **AC3 (FR3)**: a cancelled update or status leaves `main.idx` unchanged, and the cache as on the baseline.
- [ ] **AC4 (NFR1)**: the targets are met. Probe output, including `ru_minflt`, is recorded in g-testing-exec.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 34.3
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All FRs met. The NFR wall-time limit (+5 %) is not proven: the incremental median rose 7.3 → 8.1 s, inside a 6.2–9.5 s spread, so it was recorded as noise (g NFT-1).

## Lessons Learned
A wall-time limit tighter than run-to-run variance needs a repeat count and a statistical test written into the requirement.
