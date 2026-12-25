# Architecture improvements

The system metaphor, and a record of rough edges that were found in the
architecture described in `ARCHITECTURE.md` and resolved. Open work is in
`BACKLOG.md`.

---

## System metaphor

> **A `dcfh` repo is a working tree (the *territory*) plus a folder of
> *maps* of that territory at various moments. Every operation is a
> map operation: redraw a map, compare a map to the territory, compare
> two maps, query a map, freeze a map, repair a map.**

That is the entire mental model. Everything else is plumbing. The
metaphor holds across local and ssh-attached repos because *where the
territory lives* is independent of *what operations on maps mean*.

### Taxonomy

| Term | What it is | Where it lives | Code today |
|---|---|---|---|
| **Repo** / **RootDir** / **working tree** / **territory** | The directory tree being tracked. Same thing — three names because they show up in different contexts. | On disk, possibly on another machine via ssh. | `Repo` interface (verbs); `RootDir` field on `MetaStore` (state) |
| **`.dcfh` directory** / **MetaDir** | A folder of maps, plus config and ignore patterns. *Always* on the local filesystem — even an ssh-attached repo has a local `.dcfh`. | One per Repo. | `MetaDir` field on `MetaStore` |
| **Map** / **Cache** / **Index** / **`.idx` file** | A sorted list of `(path, fstat, hash)` records — a snapshot of the territory at one moment. One file = one map. | Inside `.dcfh`. | `Index`, over an `mmapIndexFile`; records reached via `binaryEntryRef` |
| **`main.idx`** | The canonical clean map. Deleted entries excluded. | Inside `.dcfh`. | `IndexFile` field; `mainIndex` |
| **`cache.idx`** | The sparse delta map — in-progress work. Deletions retained. | Inside `.dcfh`. | `CacheFile` field; `cacheIndex` |
| **Snapshot** | A map filed under a stable name for later reference. | Inside `.dcfh/snapshots/`. | `SnapshotRepository` |
| **Walker** / **Hasher** | The instruments used to *redraw* a map by reading the territory. | Conceptually attached to the Repo (varies by where the territory lives). | `walker`, `fileHasher` fields on `repoCore` (embedded by `localRepo` / `wireRepo`); per-call state travels via `*ScanRun` |

### Verbs on a Repo

| Verb | Meaning under the metaphor | CLI |
|---|---|---|
| **Diff** | Compare a map (default: `main.idx`) to the territory. | `dcfh status` |
| **DiffRefs** | Compare two maps. | `dcfh diff` |
| **Apply** | Redraw the maps from the territory. | `dcfh update` |
| **Groups** | Query a map for places with identical hashes. | `dcfh dupes` |
| **Filter** | Highlight regions of one or more maps. | `dcfhfind` |
| **Snapshots.Create / List / Prune / Delete** | File / list / cull / discard maps. | `dcfh snapshot ...` |
| **Config.Get / Set** | Read / write the folder's settings. | `dcfh config` |
| **Fix** | Repair a damaged map without redrawing it from the territory. | `dcfhfix` |

---

## 1. ~~`AppendEntryToScanIndex` is documented as the only write path; it's effectively dead~~ — **resolved**

- **Status**: closed. `AppendEntryToScanIndex`, `appendEntryToNamedIndex`, `writeBinaryEntryToMmap`, `initialiseScanIndex`, `cleanupCurrentScanFile`, the unused `AppendEntryToFixIndex` / `InitializeFixIndex` / `CleanupFixIndex` siblings, and the `mremap()` call in `pkg/index.go` have all been deleted. The orphaned recovery cascade (`loadIndexWithCleanCopyingAndFixes`, `processRecoveryEntry`, `applyFixesToEntry`, etc.) that fed them has been deleted too. CLAUDE.md's §"Memory Protection and Locking Mechanism" was rewritten — the locks are now defensive rather than load-bearing.
- **Note**: `RecoverFromIndexWithFixes` and `RecoverWithStatePreservation` remain as stubs returning "not yet implemented" — designing the v0.7 recovery write path is item 4.

## 2. ~~`BEScanEntry` is documented as mmap-backed; it's heap-allocated~~ — **resolved**

- **Status**: closed. `pkg/binary_entry_interface.go:23` now reads "Scanning (heap-allocated, ephemeral)" and the surrounding error-handling note no longer references mremap.

## 3. ~~Two rename sites for `main.idx`~~ — **resolved**

- **Status**: closed. The legacy callback path (`UpdateCallback`, `performScanToSkiplist`, `pkg/callback_update.go`) has been deleted; the `main.idx` temp+rename contract is owned by `pkg/pipeline_update.go`: `promoteMainIndex` does the rename (a failed rename retains the temp and is reported as an update warning) and `discardMainIndexTemp` removes the temp on failure.
- **Note**: deleting the legacy path also removed the FATAL `os.Exit(1)` scaffolding inside `RecoverFromIndexWithFixes` and `RecoverWithStatePreservation`; those wrappers now return clean "v0.7 pipeline-based recovery not yet implemented" errors so `AutoRecover`'s strategy chain can fall through. See item 4.

## 4. ~~`recovery.go` is half-migrated to v0.7~~ — **resolved**

- **Status**: cleanup pass complete. The original "dead helpers" list was already mostly resolved by the item-1 cleanup (`loadIndexWithCleanCopyingAndFixes`, `processRecoveryEntry`, `analyzeEntryForFixes`, etc. were deleted then; `isValidHashType` is in fact live, called from `validateEntryLogical`). What remained was a v0.6-shaped orchestration shell with no production caller — `AutoRecover`, `RecoverFromIndex`, `RecoverFromIndexWithFixes` (stub), `RecoverFromScanFiles` (referenced v0.6 `scan-*.idx` files that don't exist), `RecoverWithStatePreservation` (stub), `CreateEmptyMainIndex` (had an `os.Exit(1)` landmine), the strategy-chain helpers (`tryRecoveryStrategy`, `tryRecoverSource`, `anyIndexExists`), and the supporting `loadIndexWithProcessor` / `findScanIndexFiles` / `ScanFileInfo` in `pkg/update.go`. All of that has been deleted. `pkg/recovery.go` is now just the validation/processor framework plus the snapshot helpers used by idxck (down from 626 to 431 lines).
- **Note**: the v0.7 recovery write path landed with the Fix primitive (Task 28): `runRecoveryRebuild` in `pkg/fix_recovery.go` rebuilds `main.idx` from the available indices. It is reachable through `Repo.Fix` only; no command calls it.

## 5. ~~`scan.go` identity crisis (711 lines)~~ — **resolved**

- **Status**: closed. `scan.go` now owns only the walk machinery (~424 lines). Foundation types live in `pkg/scan_types.go`; symlink policy lives in `pkg/scan_symlinks.go`; `hashJobStart` moved to `pkg/algorithm_hash_manager.go` next to its only consumer; the dead `hwangLinType` enum was deleted outright.

## 6. ~~`util.go` is an overloaded grab-bag (655 lines)~~ — **resolved**

- **Status**: closed. `pkg/util.go` (and `pkg/util_test.go`) have been deleted. The contents were split along their real seams: `DirectoryCache` + `ScanIndexInfo` + `loadedIndex` + `cachedStat` moved to `pkg/dircache.go` (where its methods already live); `binaryEntry` struct + methods + `binaryEntryRef` + build-time layout assertions moved to a new `pkg/binary_entry.go` (matching the existing `binary_entry_*.go` naming pattern); the three time helpers moved to `pkg/time_encoding.go`; `GenerateTimestampedFileName` / `ScanForTimestampedCacheFiles` / `CleanupTimestampedCacheFiles` plus `PathToSlug` moved to `pkg/filenames.go`; `ParseHumanSize` / `FormatHumanSize` / `FormatHumanRate` moved to `pkg/human_size.go`; `getGoroutineID` moved to `pkg/recovery.go` next to its only caller (`createPreRecoverySnapshot` at `pkg/recovery.go:406`). The dead `generateTempFileName` (zero production callers) was deleted outright. CLAUDE.md and ARCHITECTURE.md were updated to reflect the new file inventory.

## 7. ~~`binary_entry_interface_test_framework.go` ships in production builds~~ — **resolved**

- **Status**: closed. Renamed to `pkg/binary_entry_interface_test_framework_test.go` so the Go toolchain only compiles it into test binaries. No code or package changes were needed — every consumer was already a `_test.go` file in the same `package dircachefilehash`. `BinaryEntryTestSuite`, `TestEntryData`, `CreateTestData`, and `CreateDeletedTestData` no longer appear in `dcfh`, `dcfhfind`, or `dcfhfix` production binaries.

## 8. ~~`PathEntryIterator` is dead but still exported~~ — **resolved**

- **Status**: closed. The `PathEntryIterator` interface at `pkg/iterator.go:7-34` (a v0.6 holdover that returned the unexported `*binaryEntry`, so external implementers couldn't use it anyway) has been deleted. `BinaryEntryIterator` is now the only iterator surface in `pkg/iterator.go`. `ARCHITECTURE.md`'s description of the file was updated to drop the holdover note. References in `architecture-v0.6.md` / `architecture-v0.7.md` / `.claude/sessions/` were left alone — they are migration history.

## 9. ~~Context dispatch is duplicated across nine files~~ — **resolved**

- **Status**: closed. Investigation showed the "9 files" framing overcounted — most listed sites just *propagate* a string parameter (`buildSkiplistFromRefs(refs, ctx)` already takes context as an arg). The actual decision sites broke down into two groups: ones where the function name itself encodes the choice (`LoadMainIndex` → MainContext, `loadCacheIndex` → CacheContext, `openSnapshotRef` → MainContext, `binary_entry_scan.go:329` → ScanContext for heap entries by definition) and ones driven by an arbitrary path. The path-driven sites were the real risk.
- **Fix**: added `ContextForIndexBasename(basename)` in `pkg/constants.go` mapping `main.idx` / `cache.idx` / `scan-*.idx` → context (unknown → ScanContext). Wired into the two path-driven sites: `openFileRef` at `pkg/openref.go:95` (the only merge-bound risk site — previously hardcoded `ScanContext` regardless of path) and `IterateIndexFile` at `pkg/dcfhfind_support.go:71` (cosmetic — output is iterated, never merged — but the `indexType` display name and the skiplist tag now share a single basename derivation, eliminating the typo trap). Function-name-encoded sites were left as direct constants because routing them through the helper is busy-work without correctness benefit. Dead `TempContext` constant deleted in the same pass.

## 10. ~~`hashJobStart` carries v0.6 and v0.7 fields concurrently~~ — **resolved**

- **Status**: closed. The deprecated `IndexEntry binaryEntryRef` field has been removed; `hashJobStart` now holds only `Entry BinaryEntryInterface` (plus the `ScannedPath` fallback used for symlink-mode detection). The struct has moved to `pkg/algorithm_hash_manager.go` next to its consumer.

## 11. ~~`DirectoryCache` mixed three roles the metaphor keeps separate~~ — **resolved**

- **Resolved in the first pass**:
  - **Stage 1 (peer Repo impls)**: `wireRepo` is now a real peer of
    `localRepo` in `pkg/repo_wire.go`. The shared verb machinery
    lives on an embedded `repoCore` so neither pretends to be the
    other; `wireRepo` adds only the `*wireSession` it owns. The old
    swap pattern (`pkg/repo_local.go:117-118` mutating walker /
    fileHasher on the embedded cache) is gone.
  - **Stage 2 (instruments off the cache)**: 10 instrument fields
    (`walker`, `fileHasher`, `symlinkMode`, `hashWorkers`,
    `scanIgnore`, `scanFilterEnt`, `scanFilterCtx`, `scanMutex`,
    `scanInProgress`, `lastScanError`) moved off `MetaStore` onto
    `repoCore`. Per-call instrument state travels through a new
    `*ScanRun` value (`pkg/scan_context.go`) threaded into every verb
    (`Status`, `Update`, `FindDuplicates`, `Diff`, `OpenRef`, …).
    `ApplyConfigOverrides` returns a `ResolvedOverrides` struct
    instead of mutating cache fields in place.
  - **Stage 5 (rename)**: `DirectoryCache` → `MetaStore`,
    `pkg/dircache.go` → `pkg/metastore.go`; constructors renamed
    (`NewDirectoryCache` → `NewMetaStore`, etc.); receiver and field
    name renamed (`dc` → `ms`).
  - **Divergences from the original split**:
    - `MetaStore` retains the SHA-1 `hasher` field. Index-file
      checksum is MetaDir-side machinery (it lives with the atomic
      rename / temp-index plumbing), not a per-Repo content-hash
      instrument, so it stayed put.
    - The new per-call type is `ScanRun`, not `ScanContext`, to avoid
      colliding with the existing merge-tag string constants
      `MainContext` / `CacheContext` / `ScanContext`.

- **Resolved since**:
  - **Stage 3 (verbs off `MetaStore`)**: the verbs are free functions
    taking a `*MetaStore` and a `*ScanRun` (`Diff`, `OpenRef`,
    `runUpdateCollecting`, `runFindDuplicates`), called by `repoCore`.
  - **Stage 4 (first-class `Index` type)**: `Index` in
    `pkg/index_value.go` holds the mapping, the record handles and the
    stat identity of one loaded file.
  - **Fix verb**: `Repo.Fix` (Task 28).

- **`cmd/` was untouched**: `cmd/dcfh`, `cmd/dcfhfind`, `cmd/dcfhfix`
  reach the cache only through the `Repo` interface, so no consumer
  changes were required.

---

## Broader observations

**Items 1, 2, 5, 10 share a root cause** — all four were remnants of the
v0.6 mmap-scan subsystem that v0.7 superseded but didn't remove.
**Resolved together** in a single coherent removal pass: deleted the
v0.6 write path and its supporting machinery, dropped the deprecated
`IndexEntry` field on `hashJobStart`, fixed the stale interface
comment, split `scan.go` along its real seams, and rewrote
CLAUDE.md's locking and lifecycle sections to match v0.7 reality.
