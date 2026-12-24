<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 42
     Window start: 532bdad775ecda1de6dff23588eeb28af303e19b   Run key: 532bdad775ec-1798103130
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; NFR5 asks for order without repeats, and AC6 names the three combinations (Correct)
- robustness-2: applied — important; FR6 for all walkers; a missing path over `dcfh remote` stays an error that changes nothing, stated in Constraints (Correct)
- robustness-3: applied — important; NFR5 is split at the replacement, and AC10 tests both sides of it (Correct)
- robustness-4: applied — important; FR3 names removed paths, the constraint says "on disk or in `main.idx`", and AC4 is new (Correct)
- robustness-5: applied — minor; a missing `main.idx` stays a valid empty start, as for a new repository: said in NFR5, no new test (Correct)
- robustness-6: applied — minor; "modified" is defined, and AC5 has a touched file (Correct)

I checked the requirements against `pkg/scan.go`, `comparison_sink.go`, `hwang_lin.go`, `update.go`, `status.go`, `pipeline_update.go`, `index_loading.go`, `iterator_filesystem.go`, `walker_wire.go`, `wire_handler.go` and the related tests. This was by reading only; I ran nothing. I did not open the supplied history of `phases.md`, because it is cited only for status values.

The core rule (FR1 to FR4) is sound, and AC1 to AC3 test it well. The gaps are in several-path arguments, ssh path handling, interruption after the rename, and deletion inside a path.

## Findings

1. **Several path arguments can give the comparison an unsorted or repeated scan, and no criterion covers it**
   Where: FR7, AC5, NFR1.
   - **Order:** `scanPath` walks each path argument to its end, in sorted order of the arguments. For `in` and `in.txt` it sends `in/a.txt` and then `in.txt`. Index order is the reverse, because `.` sorts before `/`. `hwangLin` needs sorted input. It would report `in.txt` as deleted, then as new, hash it again and write it out of order.
   - **Repeats:** `isPathUnder` returns false for identical paths, so `deduplicatePaths` keeps both copies of `in in` and every file is scanned twice.
   - **Why it matters here:** entries outside the paths will now be merged into the same stream. AC5's "keeps and scans the right files" could pass on a set comparison while the index is unsorted or has duplicates.
   - **Fix:** require that the new `main.idx` is in path order with one entry per path for any combination of path arguments. In AC5, name `in in.txt`, `in in` and `in in/sub`. Check order, uniqueness, the change list and that nothing is hashed again.

   Grade: Correct, important

2. **The ssh side reads paths differently from the local side, and AC8 tests only the plain case**
   Where: FR7, NFR3, Constraints ("holds for ssh repositories too"), AC8.
   - **Absolute paths:** `RemoteHandler.resolveRel` joins every path to the root, so `/in` means `in` there. Locally `/in` is outside the repository. A true absolute path to the repository becomes `<root>/<root>/in`. A local "inside" test could then call entries outside that the remote did scan.
   - **Repeated or nested paths:** `resolveScanRoots` does not deduplicate, so `ScanMetadata` returns the same file more than once.
   - **Missing paths:** `walkOne` returns an error for a root that does not exist, while the local scan skips it. So an ssh update of a deleted directory fails instead of following FR3.
   - **Fix:** say that paths are normalised once, before they reach either walker, and what a missing path does over ssh. Extend AC8 to the FR7 spellings and to a deleted path.

   Grade: Correct, important

3. **NFR5 and AC7 promise something that is false once `main.idx` has been renamed**
   Where: NFR5, AC7.
   - **What happens:** `updateSpecificPaths` replaces `main.idx` and then runs `refreshFsScanCache`, a scan of the whole repository. An interrupt or error in that second step returns an error with `main.idx` already replaced.
   - **Existing test:** `TestPathUpdateInterruptedInRefresh` in `pkg/status_interrupt_test.go` asserts exactly this. AC7 as written contradicts that test, and AC10 would then allow the test to be changed.
   - **Undefined state:** the plan does not say what must hold with a new `main.idx` and an old cache. An old deletion mark can still hide a file from commands that read cache and main merged.
   - **Fix:** split the requirement. Before the rename, `main.idx` is unchanged. After it, `main.idx` is the complete new index, the command reports the failure, and the next `status` or `update` gives the same result as a run without the interrupt. Give AC7 both cases.

   Grade: Correct, important

4. **Updating a deleted path is contradictory, and deletion inside a path has no index test**
   Where: FR3, the last Constraints bullet, AC1, AC4.
   - **Contradiction:** the constraint says that path arguments that "name nothing" change nothing in `main.idx`. After `rm -r olddir`, `dcfh update olddir` names nothing on disk, but FR3 says its entries are left out. An implementer could follow the constraint and keep the deleted files.
   - **Missing test:** AC1 deletes only outside the path, and AC4 checks only the change list. An implementation that keeps every unmatched entry could pass both.
   - **Fix:** define "names nothing" as neither on disk nor in `main.idx`. Add a criterion that `update` of a removed file, and of a removed directory, drops those entries and keeps the rest.

   Grade: Correct, important

5. **A path update with no `main.idx` is not defined**
   Where: NFR5, AC7.
   - **What happens:** NFR5 covers a `main.idx` that "cannot be read", and AC7 a damaged one. For a missing one, `loadMainIndexShared` creates an empty index and carries on. The update then succeeds with an index that holds only the files inside the path, which is the silent loss this task is about.
   - **Fix:** say whether a missing `main.idx` is an error for a path update or a valid empty start, and add that case to AC7.

   Grade: Correct, minor

6. **"Modified" in the change list has no definition, so AC4 is open to interpretation**
   Where: FR5, AC4.
   - **What happens:** the update sink records a file as modified when its metadata makes it need hashing. `status` compares hashes only. A file that was touched but has the same content is modified for one and unchanged for the other.
   - **Fix:** state which rule FR5 uses, and include a touched but unchanged file in AC4, with and without the earlier `status`.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 6
summary: several path arguments can yield an unsorted or duplicated index, ssh reads paths differently from local, an interrupt after the rename breaks the "main.idx unchanged" promise, and updating a deleted path is contradictory and untested
```