<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 43
     Window start: 0fdd6ea9c0ab1d1b0de6897586a7a393b6cca61b   Run key: 0fdd6ea9c0ab-1798119192
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; FR5 names the update with a path, and AC5 tests update in/a.txt for a missing root and for one that can only be entered (Correct)
- robustness-2: applied — important; a root that cannot be entered fails, in FR5, AC5 and AC6 (Correct)
- robustness-3: applied — important; FR2 forbids writing about an unread path to cache.idx, and AC2 checks dupes and diff main..cache (Correct)
- robustness-4: applied — important; the exception is limited to the directory a path is in, and a symlink is its own place, with a case in AC1 (Correct)
- robustness-5: applied — important; it fails, see improvements-2 (Correct)
- robustness-6: applied — minor; FR4 limits the warnings of an update with a path, and AC6 has the update of out (Correct)
- step-back: no — the findings fill in cases that the first version left out, on the root, symlinks and the cache, and one rule each settles them; reversal: none

Robustness review, round 2, of ./implementation-guide/43-bugfix-stop-a-failed-scan-counting-as-deleted-files/b-requirements-plan.md

I read the current plan and checked it against `pkg/scan.go`, `scan_symlinks.go`, `comparison_sink.go`, `pipeline_status.go`, `status.go`, `update.go`, `walker_wire.go`, `wire.go`, `wire_handler.go`, `wire_client_shell.go` and `cmd/dcfh/update.go`. I ran no tests.

All 11 findings of the previous round are reflected in the text. The gone/unread split, "what was seen wins", FR8's failing `update` and AC11's error-value test are sound and testable. The gaps below come from the new wording or were not visible before it.

## Findings

1. **A path-limited update never lists the root, so FR5 does not clearly cover it**
   - Where: FR5, AC5.
   - `enqueueNext` deliberately does not list a directory that only leads to the paths. With a missing root and an external `.dcfh`, `dcfh update in/a.txt` gets ENOENT on `in`. By the definitions that is "gone", so the entry is dropped.
   - FR5 says "if the root cannot be listed", but nothing tries to list it here. AC5 does not name an update with a path, so the loss passes every criterion.
   - The opposite case is also open. With a root that can be entered but not listed (mode 311), an update of `in/a.txt` works today. Read literally, FR5 makes it fail.
   - Fix: say that a missing or non-directory root fails every command, also an update with a path. Say whether a root that is only unlistable fails an update that does not need the listing. Add `update in/a.txt` with a missing root to AC5.

Grade: Correct, important

2. **A root that can be listed but not entered is undefined**
   - Where: the "unread" definition, FR5, NFR4, AC5.
   - With a mode-444 root and an external `.dcfh`, the listing succeeds and every look at a child fails. By the definition the place is then the root itself.
   - FR5 does not apply, because the root was listed. Locally the command would keep everything, warn about "." and exit with 0. Over ssh, NFR4 rejects any place that is not "a clean path below the root", so the same tree fails.
   - FR6 says both sides behave the same.
   - Fix: say "cannot be listed or entered" in FR5, and add the case to AC5 and AC6.

Grade: Correct, important

3. **Nothing says what `cache.idx` holds for an unread path**
   - Where: FR2, AC2, Constraints ("`dupes` does not scan, so nothing changes there").
   - `status` works by writing changes and deletions to `cache.idx` (`scanWriteDelta`) and then comparing `main` with the merged view. A solution that filters only the report, and still writes deletion marks for the unread files, meets FR2 and AC2 as written.
   - Afterwards `dupes`, which reads the merged main and cache, silently leaves those files out. `diff main..cache` reports them as deleted without a warning. That is the original fault by another route.
   - Fix: require that a scan writes no deletion and no change for an unread path into the cache. Add to AC2 that after such a `status`, `dupes` still sees the files and `diff main..cache` shows nothing below the place.

Grade: Correct, important

4. **For a symlink whose target cannot be reached, the "place" can lie outside the repository**
   - Where: the "unread" definition, FR4, AC1.
   - Locally the scan calls `os.Stat` on every symlink (`resolveSymlinkForScan`). For `link -> /secret/x`, where `/secret` may not be entered, this fails with EACCES.
   - The definition's exception makes "the directory that may not be entered" the place. That is `/secret`, not `link`. The old entry `link` is not below `/secret`, so by the text it is not unread, and it could be dropped.
   - If the target's directory is inside the tree, the warning names a different directory from the entry that is kept.
   - Fix: limit the exception to the path's own parent directories, and say that for a symlink whose target cannot be looked at, the place is the symlink. Add the case to AC1 (local only, as FR6 already exempts ssh).

Grade: Correct, important

5. **FR9 contradicts itself for a directory that an older caller's scan cannot list**
   - Where: FR9, AC7, Baseline.
   - The first sentence says that a new `dcfh remote` leaves something out only for a caller that understands the list. So an unlistable directory must fail the scan for an older caller.
   - The Baseline says that today such a directory is skipped (`walkOne` returns nil on a `ReadDir` error). The second sentence keeps "as now", but only for a file that cannot be looked at. The Constraints say that an older `dcfh` still works, apart from `update` in FR8.
   - AC7 tests only the listable, not enterable directory, so either reading passes.
   - Failing is the safe reading: it stops an older client from losing entries. It also stops that client's `status` on such a tree.
   - Fix: state the choice for this case, add it to the exceptions in Constraints if it fails, and test it in AC7.

Grade: Correct, important

6. **A path-limited update over ssh would warn about places outside its paths**
   - Where: FR4, FR6, FR7, AC1, AC6.
   - `wireWalker.Walk` ignores the paths and always asks for the whole tree. So the reply to `update out` names `in` as unread.
   - AC1 wants no warning for that update, but AC6 carries only the first two cases of AC1 to ssh. The difference between local and ssh would go unseen.
   - Fix: say in FR4 that an update with a path warns only about places that affect those paths. Add the `out` case and the `in/a.txt` case to AC6.

Grade: Correct, minor

```cwf-review
state: findings
findings: 6
summary: an update limited to a path can still drop entries when the repository root is missing, a root that can be listed but not entered is undefined, status may still write unread files as deleted into the cache that dupes reads, and an unreachable symlink target puts the unread place outside the repository
```