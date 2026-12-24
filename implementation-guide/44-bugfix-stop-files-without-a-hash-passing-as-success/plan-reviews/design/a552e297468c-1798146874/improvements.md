<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: design   Task: 44
     Window start: a552e297468c4795d4dce6d3be3626a3b5bc4248   Run key: a552e297468c-1798146874
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; needsHash asks the accessors that are there, and D4 says what the prefix costs (Simple)

**Read:**
- In full: the design plan, a- and b- plans, and the changeset file.
- In full, source: `hash_pool.go`, `comparison_sink.go`, `pipeline.go`, `pipeline_update.go`, `pipeline_status.go`, `reorder_buffer.go`, `unread.go`, `update.go`, `scan_context.go`, `walker_wire.go`, `walker_local.go`, `wire_client_shell.go`, `binary_entry_interface.go`.
- In part: `hash.go`, `dupes.go`, `repo_local.go`, `treeview.go`, `cmd/dcfh/dcfh.go`, `pkg/format/entry.go`, and the skiplist and mmap entry types.
- Not opened: the eight `plan-source-design-*.out` history files. My findings rest on the current code only.
- 18 cited paths were not supplied because of the path cap. No finding depended on their history.

**Weighed and kept (the plan's choice is the better trade-off):**
- **D2, `PipelineEntry.Old`**: the sink already holds the old entry, and reusing the sequence number leaves the reorder buffer alone. Looking the entry up again, or adding a second writer to the collector, costs more.
- **D2, correcting the change lists afterwards**: calling `covers` on them would be shorter. It would be wrong, because it also drops files that were seen inside a partly listed directory. The separate file set of D3 is needed for this.
- **D3, a second set**: calling `add(path, placeNotSeen)` would need no new set, but it also covers what lies below the path, which breaks FR1a.
- **D5, targets in `ScanRun`**: `wireSession` outlives a run, so a map there could go stale. A new `Hasher` method for links would touch every implementer and fake.
- **D6, `/dev/null` as a last file**: this is one extra argument and no extra request. The exit code cannot do the job, as the plan shows.
- **D7, three places**: escaping only in `main` would let a newline from a remote side or a file name start a forged line. The extra places are worth it.

## Findings

1. **`needsHash` can test for a missing hash with existing accessors, so the new interface method is not needed**

   Where: D4, and "Interface Design" (`BinaryEntryInterface.IsHashEmpty() (bool, error)`: new).

   What is wrong: the plan adds a method to an interface that already has about 30. It must then be written for `BESkiplistEntry`, `BEIndexFileMmapEntry`, `BEScanEntry` and `mockBinaryEntry`. The only use the plan names is `needsHash`. The reason given is that `Hash()` returns only the first 20 bytes.

   Alternative: in `needsHash`, treat the old entry as having no hash if `HashType()` is 0 or `Hash()` equals `[20]byte{}`. Both accessors exist on every implementer (confirmed in the code), and `needsHash` already returns true when an accessor fails.

   Trade-off: the test differs from `format.Entry.IsHashEmpty` only for a SHA-256 or SHA-512 hash whose first 20 bytes are all zero and whose rest is not. That chance is about 2^-160 for a real hash, and the result is a needless rehash, never a missed one. `diffComparisonSink.OnMatch` already compares only these 20 bytes, and D4 relies on that comparison to report the file as modified. What is lost is a single definition of "no hash", so a one-line comment should say why the prefix is enough. `dupes` holds the raw entry and should keep using `IsHashEmpty`.

   If the exact rule is preferred, `GetBinaryEntryRef()` already leads to the raw entry for the skiplist and mmap types, also without a new method.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: the check for a missing hash adds a method to a wide entry interface with four implementers, though the existing hash-type and 20-byte hash accessors already suffice for its one caller
```