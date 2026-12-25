# Architecture

This is the one-stop "how does this codebase fit together" document. It is
written for contributors and library callers who want a working mental
model in a single sitting. For specific subsystems and migration history,
see the deep-dive docs listed in §5.

For the system metaphor, and a record of rough edges that were found and
resolved, see `ARCHITECTURE-IMPROVEMENTS.md`.

---

## §1 What dcfh is

**dcfh tracks change, not content.** It walks a directory tree, records
each file's metadata + content hash in a sorted binary index, and on
subsequent runs compares the live tree against that index in O(stat)
unless a file's metadata says it has changed.

The unit of measurement is the *index file*: a sorted, mmap-friendly
binary log of `(path, stat, hash)` triples. Daily operations
(`status`, `update`, `dupes`) consume and produce these files.

dcfh is not a content-addressed store. There is no blob storage; if you
delete the file, the hash is just bookkeeping. The benefit is speed —
typically ~9× faster than `git status` on the same tree, because the
hashing path runs only when stat metadata diverges. The cost is that
recovery means rescanning, not recovering blobs.

---

## §2 Layered architecture

Five layers, foundation upward. Most files live in `pkg/`; tests are
elided for brevity.

### Layer 1 — Foundation

| File | Role |
|------|------|
| `pkg/format/` | The on-disk layout of header and entries, with its versions (`entry.go`, `header.go`, `transcode.go`). |
| `pkg/constants.go` | Index format constants, context tag constants, file names. |
| `pkg/hash.go` | Hash algorithm registry, `HashFile` / `HashFileInterruptible`, symlink-target hashing. |
| `pkg/index.go` | Loading and checking an index file, `mmapIndexFile`, mmap lifecycle, creating an empty index. |
| `pkg/index_value.go` | `Index` — one loaded index file: mapping, entry handles, stat identity. |
| `pkg/index_loading.go` | Memo'd shared mmap loading (see §3 metaphor 5), and the iterators over `main.idx` and main+cache. |
| `pkg/io_seam.go` | The file operations of index writes (`fsRename`, `fsSync`, ...), replaceable in tests. |
| `pkg/binary_entry.go` | `binaryEntryRef`, and `binaryEntry` as an alias of `format.Entry`. |
| `pkg/time_encoding.go` | `timeWall` / `timeFromWall` / `encodeWallTime` — custom 1885-epoch wall-time format. |
| `pkg/filenames.go` | `MetaStore.GenerateTimestampedFileName` / `ScanForTimestampedCacheFiles` / `CleanupTimestampedCacheFiles`, plus `PathToSlug`. |
| `pkg/human_size.go` | `ParseHumanSize`, `FormatHumanSize`, `FormatHumanRate`. |
| `pkg/verbose.go`, `pkg/api.go` | Debug flags / verbose level, and their public functions. |
| `pkg/config.go` | `.dcfh/config` parsing and the validators (`ValidateHashAlgorithm` etc.). |
| `pkg/ignore.go` | `.dcfh/ignore` matching. |

### Layer 2 — Entry abstractions & algorithms

| File | Role |
|------|------|
| `pkg/binary_entry_interface.go` | `BinaryEntryInterface`: the v0.7 abstraction over the entry storage modes — three concrete implementations plus one conceptual read/write mode that is no longer implemented. The comment on the interface describes each mode. |
| `pkg/binary_entry_skiplist.go` | `BESkiplistEntry` — entries living inside a loaded mmap'd index. |
| `pkg/binary_entry_scan.go` | `BEScanEntry` — heap-allocated entries created during a filesystem scan. |
| `pkg/binary_entry_index_file_mmap.go` | `BEIndexFileMmapEntry` — entries read via mmap, the third storage mode. |
| `pkg/skiplist.go` | `skiplistWrapper`: the zerocopyskiplist wrapper with context-tagged entries. |
| `pkg/iterator.go` | `BinaryEntryIterator` interface and shared `iteratorBase` helpers. |
| `pkg/iterator_skiplist.go`, `pkg/iterator_filesystem.go`, `pkg/iterator_sorted_refs.go` | Iterator implementations for skiplists, live filesystem walks, and sorted index files; the last one also lays one iterator over another. |
| `pkg/hwang_lin.go` | The Hwang-Lin merge of two sorted iterators. |
| `pkg/reorder_buffer.go` | Restores sorted order after parallel hashing — keys on `PipelineEntry.SeqNum`. Gives out the numbers, and holds the scan back at its limit. |
| `pkg/hash_pool.go` | Bounded worker pool that drains hash jobs onto entries. A file that cannot be read keeps its old entry. |
| `pkg/entry_serialiser.go` | Turns an entry of any storage mode into its on-disk bytes. |

### Layer 3 — Pipelines

| File | Role |
|------|------|
| `pkg/pipeline.go` | `PipelineEntry` and the interfaces shared by both pipelines. |
| `pkg/pipeline_status.go` | The four-stage status pipeline. |
| `pkg/pipeline_update.go` | The four-stage update pipeline, and the main-index rename (`promoteMainIndex`). |
| `pkg/comparison_sink.go` | The two sinks: `scanWriteSink` (canonical write) and `diffComparisonSink` (delta capture). |
| `pkg/callback.go` | `HwangLinCallback` — the per-row hook interface the merge fires for added / modified / deleted paths. The active implementation is `sinkCallbackAdapter` in `pkg/comparison_sink.go`. |
| `pkg/diff.go` | `Diff()` — the engine `Repo.DiffRefs` (and `Repo.Diff`, a thin alias over it for main..fs-scan) runs. Also owns open order and the return-boundary `strings.Clone` that lets a result outlive `Close`. |
| `pkg/openref.go` | `OpenRef()` / `openRefSkiplist()`, the `IndexRef` type vocabulary (main / cache / cache+main / fs-scan / snapshot / scan / file) and `CanonicalName`. Every arm is memo-backed. |
| `pkg/temp_index_writer.go` | `TempIndexWriter` — the write-only target the pipeline drains into before the atomic rename. |
| `pkg/metastore.go` | The `MetaStore` struct definition, constructors, and high-level helpers (`CreateMetaStore`). |
| `pkg/scan.go` | Filesystem walk. |
| `pkg/scan_types.go`, `pkg/scan_symlinks.go`, `pkg/scan_context.go` | Types of the walk, the `--symlinks` policy, and `ScanRun`, the state of one run. |
| `pkg/unread.go` | `unreadPlaces`: what a scan could not look at, and the judgement of its errors. |

### Layer 4 — Core operations

| File | Role |
|------|------|
| `pkg/status.go` | `refreshFsScanCache`: scans the filesystem and writes `cache.idx`. The comparison of `status` is in `pkg/diff.go`. |
| `pkg/update.go` | `runUpdateCollecting`: updates everything, or only the named paths. |
| `pkg/dupes.go` | `runFindDuplicates`. |
| `pkg/fsdedupe/` | Sharing the extents of duplicates, behind `dupes --fs-dedupe`. |
| `pkg/snapshot.go` | Snapshot create / list / prune / delete. |
| `pkg/recovery.go` | Entry validation, and the snapshot taken before a rebuild. |
| `pkg/fix_*.go` | Index repair: `RunFix` (`fix_run.go`) edits header and entries, manages the backup stack, and rebuilds `main.idx` from several indices (`fix_recovery.go`; no command calls that yet). |
| `pkg/filter.go`, `pkg/filter_run.go`, `pkg/flat_filter.go` | The filter predicate tree used by `Repo.Filter` and `dcfhfind`. |
| `pkg/dcfhfind_support.go` | Support functions used by `cmd/dcfhfind` and `cmd/dcfhfix`. |
| `pkg/treeview.go` | The tree behind `--interactive-tree`. |

### Layer 5 — Wire / extension

This layer is what makes the same code drive both local and SSH-attached
repositories.

| File | Role |
|------|------|
| `pkg/repo.go` | The `Repo` interface, `OpenRepo`, `CreateRepo`, repository addresses, and the request/response types. `pkg/example_repo_test.go` has runnable examples. |
| `pkg/repo_local.go` | `localRepo`, and `repoCore`, which holds the methods of both implementations. |
| `pkg/repo_wire.go` | `wireRepo` — the implementation for ssh repositories. |
| `pkg/walker.go` | `Walker` and `Hasher` interfaces — the swap point that turns a local pipeline into a remote one. |
| `pkg/walker_local.go` | Local filesystem implementations of `Walker` / `Hasher`. |
| `pkg/walker_wire.go` | RPC-backed implementations that hash on the remote host. |
| `pkg/wire.go`, `pkg/wire_client.go`, `pkg/wire_client_shell.go`, `pkg/wire_handler.go`, `pkg/wire_server.go`, `pkg/wire_transport.go` | The framed JSON-RPC protocol behind `ssh://` repo URIs, plus a fallback shell-pipeline transport. |
| `pkg/ssh_auth.go` | SSH connection setup. |

---

## §3 System metaphors

These are the load-bearing mental models. If you understand only this
section you can read most of the code.

### 1. Index roles and their lifecycles

Each index role has its own access mode and lifetime:

| Type | Access | Lifetime |
|------|--------|----------|
| **Main** (`main.idx`) | Read-only mmap | Persistent. |
| **Cache** (`cache.idx`, `cache-{ts}.idx`) | Read-only mmap (post-write) | Persistent; rewritten as a side-effect of `status`, and by copying after an `update` with paths. |
| **Scan** | Heap-allocated `BEScanEntry` | In-memory only; never hits disk. |
| **Temp** (`main-{ts}.idx`, `cache-{ts}.idx`) | Write-only via vectorio, no mmap | Created during a write, then atomically renamed to `main.idx` or `cache.idx`. |

A `cache-{ts}.idx` that a failed run leaves behind is laid over `cache.idx` by
the next load. A `main-{ts}.idx` stays if its rename failed, and then the
warning names it. A run that is killed, by a second Ctrl-C for example, leaves
one too. That one is incomplete and can load as an empty index, so only use a
file that a warning named.

The v0.7 scan path is heap-allocated. There are no mmap-backed
scan-`*.idx` files — that machinery (mremap-grown writable mmaps) was
removed because it was no longer load-bearing once the channel pipeline
shipped.

### 2. Hwang-Lin merge of sorted streams

Comparisons reduce to "merge two sorted streams, one row at a time,
fire a callback per (left, right, both) row." That's `hwangLin` in
`pkg/hwang_lin.go`. Its direct callers are the two pipelines and `Diff`.
The algorithm gives O(n+m) instead of the naive O(n×m). `dupes` does not
compare two streams; it groups the entries of one view by hash.

### 3. Skiplist entries carry a context tag

The `skiplistWrapper` in `pkg/skiplist.go` is more than a sorted set —
each entry carries a context tag (`MainContext` / `CacheContext` /
`ScanContext`, defined in `pkg/constants.go`). Mixing contexts in a single
skiplist is the normal case, not an error: a "merged main+cache" view is
one skiplist with both tags present, the cache laid over main with
`MergeTheirs`, and the tag tells where an entry came from.

Not every read builds a skiplist. `main.idx` is written in order, so
`mainIterator` streams it from the mapping and drops the pages behind it.
Only a file that is out of order goes through a skiplist first.

### 4. The pipeline is four channel-connected stages

```
  comparison  ───►  hash  ───►  reorder  ───►  write
   (Hwang-Lin)    (workers)    (SeqNum)     (vectorio + rename)
```

Both `pipeline_status.go` and `pipeline_update.go` build this graph. The
hash stage runs concurrently — typically 2 workers saturate commodity
NVMe; more thrashes the IO scheduler. Because hash order isn't deterministic, every `PipelineEntry` carries a `SeqNum`
that the reorder buffer (`pkg/reorder_buffer.go`) uses to restore
sorted order before the write stage. The write stage drains into a
`TempIndexWriter` that is atomically renamed at the end (metaphor 7).

The buffer also limits memory. The comparison takes each `SeqNum` from it
(`Reserve`), and waits there while 65,536 entries are on their way to the
writer. So one long hash stops the scan instead of letting the rest of the
repository pile up behind it.

### 5. Memo'd mmap loading

`loadIndexShared` in `pkg/index_loading.go` returns the same `*Index` for
repeated calls on the same path. If the on-disk file changes (device,
inode, size, mtime), the old one is *moved* to an orphan list rather than
unmapped immediately — because outstanding entries may still hold pointers
into the old mapping. The orphan list is drained at `MetaStore.Close()`.

This is the way to load an index for a comparison or a view. New code
does not mmap an index file itself.

### 6. RWMutex on every mmap

`mmapIndexFile` carries an RWMutex that is acquired on every entry access
(`GetBinaryEntry`, serialisation, etc.). Mappings no longer grow while they
are read, so its one writer is `mmapIndexFile.Cleanup()`: it takes the write
lock to coordinate `munmap` with any in-flight readers (refcount-driven).

New code that mmaps or unmaps an index should go through this path; new code
that merely reads through `binaryEntryRef.GetBinaryEntry()` need not think
about it.

### 7. Atomic index replacement via temp + rename

Writes never mutate an existing `main.idx` or `cache.idx` in place. The
pipeline drains into a timestamped file via `TempIndexWriter`, and the last
action before the operation completes is a single rename. POSIX
guarantees that's atomic on the same filesystem, so a reader either
sees the old file in full or the new file in full. Loaded mappings rely on
this too: pages that were dropped are read again from the old file.
Canonical sites: `promoteMainIndex` in `pkg/pipeline_update.go`,
`promoteCacheIndex` in `pkg/status.go`.

`dcfhfix` replaces an index by rename as well. Its entry edits use
`TempIndexWriter`; `header edit` and `fixes pop` copy the bytes with plain
writes.

A cancelled or failed update discards the new file. If only the rename
fails, the file is kept and the update ends with a warning.

### 8. Status writes cache.idx

This deserves its own metaphor because it surprises everyone. `Status`
is *not* read-only. It is `Diff(main, fs-scan)` — on the CLI,
`dcfh status` ≡ `dcfh diff main..filesystem` — and materialising the
fs-scan side requires hashing files whose metadata changed. Those
hashes are too expensive to throw away, so they get written to
`cache.idx`. A subsequent `status` finds the same entries in cache and
skips re-hashing. The cache is *the* mechanism that makes dcfh fast.

`update` compares the filesystem with `main.idx` alone, too, and takes only
hashes from the cache: a deletion mark in it never stands in for an entry of
`main.idx`. An update without paths then removes `cache.idx`. One with paths
scans nothing outside them, so it writes `cache.idx` again by copying the
entries outside, and leaves out those inside.

A path that is missing from the scan counts as deleted, unless the scan could
not look there or could not hash the file (`pkg/unread.go`). Then `update`
keeps the entry of `main.idx`, and `status` writes `cache.idx` without an entry
for that path, which means "as in `main.idx`".

Anyone who edits the status path under the assumption that it's read-only
will subtly break the cache guarantee.

---

## §4 Repo, Walker, Hasher

`Repo` in `pkg/repo.go` is the transport-neutral surface. The commands of
`dcfh` and `dcfhfind` go through it; `dcfhfix` calls `RunFix`, the function
behind `Repo.Fix`, on the index file that the user names. There are two
implementations, which share their methods in `repoCore`:

- `localRepo` (`pkg/repo_local.go`) — a working tree on this machine.
- `wireRepo` (`pkg/repo_wire.go`) — a working tree on an ssh server. It
  adds the ssh session. Its `.dcfh` is local, so `Filter`, `Groups` and
  `Fix` need no connection.

The methods delegate to the package verbs (`Diff`, `runUpdateCollecting`,
…), which work on a `MetaStore` (the `.dcfh` directory) and a `ScanRun`
(the state of one run).

The swap point that turns a local pipeline into a remote one is the
`Walker` / `Hasher` pair at `pkg/walker.go`. A `Walker` produces
sorted (path, stat) tuples; a `Hasher` produces content hashes. The
local implementations (`walker_local.go`) read the filesystem directly;
the wire implementations (`walker_wire.go`) RPC out to a `dcfh remote`
process running on the server, or run standard tools there over
`ssh+shell://`. The pipeline doesn't know which it has.

---

## §5 Pointers to deeper docs

| Doc | When to read it |
|-----|-----------------|
| [`architecture-v0.7.md`](architecture-v0.7.md) | The v0.6→v0.7 migration plan: what changed and why. (Historical.) |
| [`streaming-iterator-architecture.md`](streaming-iterator-architecture.md) | How `BinaryEntryInterface` and the iterator hierarchy were designed. (Historical.) |
| [`design.md`](design.md) | Earlier design notes; superseded by this doc + `architecture-v0.7.md` for current behaviour. (Historical.) |
| [`cmd/dcfhfind/DESIGN.md`](../cmd/dcfhfind/DESIGN.md) | Reference of `dcfhfind`: starting points, tests, actions, output formats. |
| [`cmd/dcfhfix/DESIGN.md`](../cmd/dcfhfix/DESIGN.md) | Reference of `dcfhfix`: header and entry commands, their limits, the backup stack. |
| [`ssh-shell-mode.md`](ssh-shell-mode.md) | Auditing a host over ssh without `dcfh` on it, and how host keys are kept. |
| [`CLAUDE.md`](../CLAUDE.md) | Operational guide for AI assistants and contributors. Authoritative on conventions, anti-patterns, and the locking design. |
| [`BACKLOG.md`](../BACKLOG.md) | Open work items. |
| [`ARCHITECTURE-IMPROVEMENTS.md`](ARCHITECTURE-IMPROVEMENTS.md) | The system metaphor, and a record of rough edges that were found and resolved. |
