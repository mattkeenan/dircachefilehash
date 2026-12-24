<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: design   Task: 43
     Window start: d5ac7f6c55c7b37c9bad64dacebf04d1b3ae691c   Run key: d5ac7f6c55c7-1798119844
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; AC9 has an entry below a place that the ignore file names, before and after the place can be read (Correct)

Best-practice review of `./implementation-guide/43-bugfix-stop-a-failed-scan-counting-as-deleted-files/c-design-plan.md`, round 2.

**Sources read in full this round**
- `~/analysis/golang-best-practice/best-practice-analysis/`: `error-handling-design.md`, `security-design.md`, `concurrency-design.md`
- `~/analysis/software-design-best-practice/best-practice-analysis/`: `interfaces.md`, `decisions.md`, `traceability.md`
- `~/analysis/requirements-best-practice/best-practice-analysis/`: `quality-criteria.md`

I did not open the postgres, perl, claude-code, agentic-saas or product-development sets. By topic they do not bear on this design. The other files in the three sets above were not read this round.

**Code read**: `pkg/scan.go`, `pkg/scan_symlinks.go`, `pkg/wire_handler.go`, `pkg/wire_client_shell.go`, `cmd/dcfh/remote.go`.

**Round 1 findings: all three are settled**
1. **Quoting.** NFR4 and D7 now claim only what `%q` does. Letters that look alike are named as a known limit, with a reason.
2. **Loop errors.** D1 matches with `errors.Is`, and the loop error in `checkSymlinkChain` wraps `ELOOP`. The limit of `EvalSymlinks` is said to count as unread. This follows the decision framework in `error-handling-design.md`.
3. **Checksum names.** `--zero` is recorded as rejected with its reason, and the carriage return is undone. A newline no longer reaches the hashing command, so two escapes are enough.

**New text that conforms**
- **D2** now says that `ScanRun` holds shared state that guards itself, which matches the mutex guidance in `concurrency-design.md`.
- **D5, older caller.** Naming the place relative to the root and wrapping only the error number keeps the match on the error without repeating the raw path.
- **D5, root behind a symlink.** Resolving it once in `NewRemoteHandler` fits the code. All paths there are built from `h.root`, and `resolveRemoteCachePath` names the cache file from the unresolved root, so only the keys change, as D5 says.
- **D6** refuses a file name with a newline, which is strict at the interface and states why.

**Note for d-, not a finding**: D1 and D8 add `/.` to a path. `filepath.Join` and `filepath.Clean` remove it again, and this package builds its paths with `filepath.Join`. The suffix has to be added as text. Case B and AC5 would catch the mistake.

## Findings

1. **The new rule for ignored entries below an unread place has no acceptance criterion**
   - This round reversed the rule. In b- and in D3, an entry below an unread place now stays even if the ignore rules name it, and leaves with the first update that can read the place.
   - The old half of AC9 that tested the opposite was removed, and nothing replaced it. AC9 now covers only a place that is itself ignored.
   - AC1 says "keeps every entry below the place", but its cases contain no ignored entry. An implementation that still asks the ignore manager in the sink, as the previous design said, would pass every criterion.
   - Sources: `quality-criteria.md` ("Verifiable": you can state its acceptance criterion) and `traceability.md` ("Trace From Goal to Scenario to Decision").
   - Fix: add to AC9 that in A, an entry below `in` that the ignore file names stays with its neighbours and the warning is given, and that it leaves with the next update once `in` is readable.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the reversed rule that an ignored entry below an unreadable directory stays in the index, and leaves once the directory is readable, has no acceptance test after the old opposite test was removed
```