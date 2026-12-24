<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: design   Task: 42
     Window start: 80a61ee67527a521dba1fa79d6137520a6f7858f   Run key: 80a61ee67527-1798104009
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; Constraints name a scan that fails outside the paths, with the two ssh cases and their cures (Correct)

I checked the current design against these files in `pkg/`:
- Update and status: `comparison_sink.go`, `update.go`, `pipeline_update.go`, `pipeline_status.go`, `status.go`, `repo_local.go`
- Scan and compare: `scan.go`, `iterator_filesystem.go`, `hwang_lin.go`, `hash_pool.go`, `binary_entry_interface.go`
- Remote: `walker_wire.go`, `wire_handler.go`, `wire_client_shell.go`, `repo.go`
- Index loading: `index_loading.go`, `metastore.go`, and the entry-size check in `index.go`

This was by reading only; I ran nothing. I did not open the per-file history artefacts, because the current code settled every question. Both earlier reports carry my lens's marker. Both findings of the previous round are applied in the text.

These parts hold:
- **Failed remote check (D5):** the check runs before the first entry is sent. `getNextScannedFile` waits for the walk's result, so a refused reply is an error and never looks like deletions. The temp index is discarded.
- **Sink with paths (D3):** the outside column has to be decided before `needsHash` is asked, since that returns true on a read error. The table gives the old entry whatever the metadata says, so it covers this.
- **Unloadable cache in the first pass (D2):** `loadCacheIndex` returns a nil skiplist, and `emitHashed` already handles a nil lookup.
- **Partial cache after an interrupt:** it only supplies hashes. Tombstones are no longer a source, so it cannot make `update` or `status` wrong.
- **Entry size limit (D5):** `validateEntryChaining` refuses sizes above 4096, which matches the limit the design names.
- **Path arguments (D4):** `Apply` changes no index file before `runUpdateCollecting`, so a refused argument leaves everything as it was.

## Findings

1. **Constraints name a scan that stalls outside the paths, but not one that fails there**
   Where: Constraints, last bullet; D1, Trade-offs.
   - **What changes:** the first pass now covers the whole tree. An error anywhere in the tree therefore stops an update with a path before `main.idx` is replaced. Until now, an error outside the path only hit the second pass, after `main.idx` had been updated.
   - **Case 1, `dcfh remote`:** `walkOne` returns an error for the whole scan when an `Lstat` fails. A file that vanishes between the directory read and the `Lstat` is enough. On a busy remote tree, `update in` can now fail because of a temporary file elsewhere, with nothing recorded.
   - **Case 2, shell mode:** `parseFindLine` rejects the whole reply when a name holds a tab or a newline. One such name outside the path now blocks every update with a path from recording anything.
   - **Why it is minor:** the command already reported an error in both cases, through the second pass, and `main.idx` stays safe. An older remote side cannot be fixed from here, so accepting the behaviour is right. The trade-off is just not stated.
   - **Fix:** extend the bullet to "stalls or fails", and name these two cases. Say that the first can be cured by running the command again. The second lasts until the file is renamed or the repository uses `dcfh remote`. No design change is needed.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: scanning the whole tree first means a remote scan error outside the requested path (a file vanishing mid-scan, or a tab or newline in a name in shell mode) now stops a path update before the main index is replaced; the design states this only for stalls, not for failures
```