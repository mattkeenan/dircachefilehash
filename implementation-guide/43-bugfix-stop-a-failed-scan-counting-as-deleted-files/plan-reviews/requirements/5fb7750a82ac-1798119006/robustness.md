<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 43
     Window start: 5fb7750a82ac40acd685ef41498a15209084e645   Run key: 5fb7750a82ac-1798119006
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; FR5 covers a root that is missing or no directory, AC5 uses an external .dcfh (Correct)
- robustness-2: applied — important; FR9 and AC7 (Correct)
- robustness-3: applied — important; FR2 covers any path below an unread place, whichever index is on the other side, and FR4 and AC2 name snapshot status (Correct)
- robustness-4: applied — important; the directory is the place when it cannot be entered, and AC1 names the place for each case (Correct)
- robustness-5: applied — important; FR6 and AC6 exempt symlinks over ssh (Correct)
- robustness-6: applied — important; AC6 lists the cases for each remote route (Correct)
- robustness-7: applied — important; AC11 tests the decision with error values, also as root (Correct)
- robustness-8: applied — important; "What was seen wins" in the definitions, with AC1 cases (Correct)
- robustness-9: applied — minor; FR3 is narrowed to before the scan looks at the file, and Constraints names the gap with its entry (Correct)
- robustness-10: applied — minor; the partial cache file is allowed and holds no deletion from the failed scan, in FR5 and AC5 (Correct)
- robustness-11: applied — minor; a known limit in Constraints (Useful)

Robustness review of ./implementation-guide/43-bugfix-stop-a-failed-scan-counting-as-deleted-files/b-requirements-plan.md

I read the plan and checked its claims by reading `pkg/scan.go`, `scan_symlinks.go`, `comparison_sink.go`, `update.go`, `status.go`, `pipeline_status.go`, `hash_pool.go`, `walker_wire.go`, `wire_handler.go`, `wire_client_shell.go`, `metastore.go` and `wire.go`. I ran nothing. The baseline claims that rest on code reading match the code. The gone/unread split, the FR6 fail-safe and the hostile-reply criteria are sound. The gaps are below.

## Findings

1. **A root that is gone still empties `main.idx`**
   - Where: the "gone" definition, FR3, FR5, AC5.
   - FR5 fails only when the root is *unread*. A root that does not exist, or is no longer a directory, is "gone" by the definition, so FR3 drops every entry.
   - This is reachable with an external metadata directory (`init --external`, `--meta-dir`). `OpenMetaStore` checks only `MetaDir`, and `enqueueDirChildren` swallows the `ReadDir` error whatever it is.
   - An unplugged or unmounted disk whose mount point has disappeared is exactly the user story's case. Both ssh sides already fail here: `NewRemoteHandler` stats the root, and shell mode's `cd` fails.
   - Fix: FR5 should say "if the root cannot be listed, for any reason, including that it does not exist". Add that case to AC5, with an external `.dcfh`. It also settles how to test AC5: with an internal `.dcfh`, a mode-000 root already fails when the repository is opened, so the test needs an external `.dcfh` or a mode such as 311.

Grade: Correct, important

2. **A new `dcfh remote` can make an older local side lose files that it keeps today**
   - Where: FR7, AC7, Constraints ("an older `dcfh` on either end").
   - Today `walkOne` fails the whole scan when an `lstat` fails, for example in a mode-444 directory. The older client then stops and `main.idx` survives.
   - Under FR1 and FR6 the new remote must succeed and list the unread places. An older client ignores the unknown field and drops those entries. That turns a safe failure into silent loss.
   - AC7's "answers an older local side as before" implies the right result, but no requirement says it. `ScanRequest` also has no field that tells the remote what the client understands.
   - Fix: require that the remote reports unread places only to a client that says it understands them. Otherwise an unreadable file fails the scan, as now. Add a mode-444 case to AC7 for this direction.

Grade: Correct, important

3. **FR2 covers only entries of `main.idx`, but `diff` can have a snapshot or another index on the left**
   - Where: FR2, AC2.
   - `diff snapshot:x..filesystem` and `snapshot status --vs filesystem` compare against the `cache+main` view after a refresh (`openref.go`).
   - A file below an unread directory that is in the snapshot but not in `main.idx` is reported as deleted. One that differs between the snapshot and `main.idx` is reported as modified. Nobody looked at either.
   - Fix: decide this. Either report nothing about any path below an unread place, whichever index is on the other side, or state that the last known `main.idx` state stands in and the warning covers it. Add an AC with a snapshot on the left, and name `snapshot status --vs filesystem` in FR4.

Grade: Correct, important

4. **What the "place" is in a listable but not enterable directory is undefined, and FR4 contradicts itself there**
   - Where: the "unread" definition, FR4, NFR1, AC1.
   - With `in` at mode 444 the listing succeeds and each child's `lstat` fails. By the definition the unread places are the children, not `in`.
   - 10,000 files then give 10,000 places, a warning of ten file names and "9990 more", and memory that grows with the files. FR4 asks for "a directory once and not each file below it".
   - AC1's "the name of the place" cannot be tested until this is settled. `update in/a.txt` has the same question: is the place `in` or `in/a.txt`?
   - Fix: say which name is expected in each AC1 case. One option is that a child refused because its directory cannot be entered counts as the directory.

Grade: Correct, important

5. **AC6 asks for symlink behaviour over ssh that ssh does not have**
   - Where: FR3, AC3, AC6.
   - AC3 includes "a symlink whose target is removed" being dropped. AC6 applies AC3 to `dcfh remote` and shell mode.
   - Both list symlinks without following them (`walkOne` uses `Lstat`; `find` runs without `-L`), so a dangling symlink stays listed. Changing that belongs to the differences the plan puts in the backlog (`3n3TljbguIxB0dq4x2DH7Q`).
   - Fix: exempt this case in FR6 and AC6, and say that it stays as now over ssh.

Grade: Correct, important

6. **"One case of each" in AC6 can skip the cases most likely to break**
   - Where: AC6.
   - It is unclear whether this means one case per AC or every case on each transport.
   - The hard cases are transport-specific:
     - A file that disappears during `find` makes `find` print an error and exit 1, just like an unread place. FR3 wants it dropped with no warning and no failure.
     - `walkOne` currently fails the scan on the same event.
     - `find` may name one place and then be killed, so its list is incomplete.
   - Fix: list these per transport by name, together with mode 444 and an unread place that the ignore file names. Shell mode applies ignores on the local side, so AC9 needs an ssh case too.

Grade: Correct, important

7. **No criterion tests an error other than "permission denied"**
   - Where: AC1 to AC3, and the closing note on root.
   - The definition and the first user story rest on input/output errors and dead mounts, but every "unread" test removes permissions. Those tests are also skipped as root, so a root run checks nothing.
   - a- promises "tests of each" error that means "gone".
   - Fix: add an AC for the single decision point of NFR3, tested directly with error values: ENOENT, ENOTDIR and ELOOP are gone; EACCES, EPERM, EIO, ESTALE and ENOTCONN are unread. It needs no permissions, so it also runs as root.

Grade: Correct, important

8. **It is undefined what happens when a path is both seen and below an unread place**
   - Where: the definition ("everything below an unread directory is unread"), FR1, NFR5.
   - A listing can fail part-way with an input/output error after returning some names. `find` then prints those files and also reports the directory. A remote reply can hold both.
   - Separately, if `x` was a file in `main.idx` and is now an unreadable directory, `x` itself is unread by the text. FR1 would keep the old file entry, although the look showed that the file is gone.
   - Fix: state which wins. Suggested: a path that was itself seen is judged by what was seen, and only unseen paths below an unread directory are kept. An old entry at the directory's own path is gone once the look shows a directory there. Add an AC for each.

Grade: Correct, important

9. **FR3 says "while the scan runs", but AC3 tests only the gap between listing and look**
   - Where: FR3, AC3.
   - A new or changed file that disappears after the look and before its hash is not dropped. `hashPool.worker` only logs the failure, and the entry goes into `main.idx` with an empty hash.
   - The Constraints exclude only "a file that can be seen but not opened", which does not clearly cover this.
   - Fix: either narrow FR3 to "before the scan looks at it" and name this gap with the backlog entry, or add the case to AC3.

Grade: Correct, minor

10. **"No index file changes" does not cover the partial cache file that a failed `status` leaves**
    - Where: FR5, FR6, AC5.
    - On a scan error `finaliseStatusCache` deliberately leaves `cache-<timestamp>.idx` for a later merge. A test that compares only `main.idx` and `cache.idx` would pass while a new file that later loads read is left behind.
    - Fix: say whether that file is allowed. If it is, AC5 should check that it holds no deletion caused by the failed scan.

Grade: Correct, minor

11. **An unmounted disk whose empty mount point remains is still taken as deletion, and the plan does not say so**
    - Where: the "gone" definition, first user story.
    - The look succeeds on an empty directory, so everything below it is dropped without a warning. A reader of "a dead mount" would expect protection.
    - Fix: name this as a known limit under Constraints. Whether to widen the scope is for the owner to decide.

Grade: Useful, minor

```cwf-review
state: findings
findings: 11
summary: a missing root with external metadata still empties main.idx, a new remote would make older clients silently drop files they keep today, snapshot diffs can still report unread files as deleted, and several unread cases are undefined or untested
```