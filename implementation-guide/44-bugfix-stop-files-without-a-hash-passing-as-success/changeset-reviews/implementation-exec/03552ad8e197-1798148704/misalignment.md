<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 44
     Window start: 03552ad8e1970d4eab220f705d630a70ae529724   Run key: 03552ad8e197-1798148704
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; the same as improvements-1 (Simple)
- misalignment-2: applied — minor; the same as best-practice-3 (Simple)
- misalignment-3: applied — minor; the same as improvements-2. No caller touches the index files in breaks (Efficient)

## What I checked

**Alignment set.** 13 sources, 8 entries, 5 filtered, 0 dropped, 1 defect. **Degradation:** the header has `defects: 1` (`central-template-pool`, applies-when-truncated), so I judged that entry on a cut-off condition. The visible part covers templates, task-type subsets and phase-set handling. The changeset touches none of these beyond a generated `Phase Set` line.

Entries whose condition is met:
- `.cwf/docs/conventions/standing-requirements.md`: followed. By reading, the block in `b-requirements-plan.md` matches the source, and the task's own trade-offs sit below it.
- `.cwf/docs/conventions/shell-hygiene.md`: followed. `buildHashPipeline` still emits one plain `cd … && tool -- …` line, with the existing `shellQuote` for the root and paths.

The session, subagent, tmp-path and worktree entries do not apply.

**Reuse in production code.** The change mostly extends what is there:
- Unhashed files go into Task 43's `unreadPlaces`. The warnings, ten-line limit and JSON need no new code.
- Escaping uses the existing `SanitiseLabel`. `rootError` and `judgeLocal` share `withoutPath`.
- `hashLinkTarget` is extracted from `hashSymlinkTargetToBytes`, not copied.
- `HashLink` sits on the `Hasher` interface. This removes the pool's local-filesystem shortcut.
- `dupes` uses `IsHashEmpty`. `hasNoHash` is a justified counterpart, because `BinaryEntryInterface` has no such method and exposes only 20 bytes of the hash.
- Old entries still go through `EntrySerialiser`, so the single-writer constraint in `CLAUDE.md` holds.

**Tests.** They reuse `unreadSide`, `eachUnreadKind`, `lock`, `entriesOf`, `rewriteIndex`, `recordHashes`, `withHashPreReadHook` and `errInjected`, with one exception (finding 3).

I read the code only and ran nothing.

## Findings

1. **`wireHasher.HashLink` bypasses the hasher's memoised algorithm lookup**
   `./pkg/walker_wire.go:300-306` calls `h.ms.hashLinkTarget(target)`, which calls `getDefaultHashAlgorithm()` for every symlink. The same type has `resolveAlgo()` (lines 247-255). Its comment says it exists because per-call lookups re-parsed the config for every file, and that the algorithm is fixed for the session. `HashOne` follows that rule and the new method beside it does not, so one hasher now has two sources for its algorithm. `hashLinkTarget` uses `ms` only for the lookup. It could take a `*HashAlgorithm`, with `HashLink` passing `h.resolveAlgo()` and `hashSymlinkTargetToBytes` passing the default. That adds no new abstraction.
   Grade: Simple, minor

2. **Edited help text and comments were not re-wrapped to the surrounding width**
   `./cmd/dcfh/update.go:49` is user-visible. The `dcfh update --help` text is hand-wrapped at about 72 columns, but this line is now about 113 characters ("Name the place in .dcfh/ignore … cannot be read,"). It will wrap raggedly in an 80-column terminal. The edited help in `status.go`, `diff.go`, `snapshot.go` and `dupes.go` is wrapped. The same slip is in two comments:
   - `./pkg/update.go:17`, where two sentences are joined on one line of over 100 characters
   - the "Cancelled, or one failed" comment in `hashPool.Run`, `./pkg/hash_pool.go`

   Grade: Simple, minor

3. **The test helper `runFails` repeats `failsUnchanged`**
   `runFails` (`./pkg/unhashed_test.go:335`) reads both index files, runs `Diff` or `Apply`, expects an error holding given text, and compares the files again. `failsUnchanged` (`./pkg/unread_remote_test.go:26`) already does this for both verbs in the same package. The new helper is the more general one: one verb, several texts, plus the check for left-behind cache files. `failsUnchanged` could become `s.status(t)`, `breaks()` and two calls of `runFails`, leaving one definition of "the run failed and changed nothing". One difference to weigh: `failsUnchanged` reads the baseline before `breaks()`, so check that no caller's `breaks` touches the index files.
   Grade: Efficient, minor

```cwf-review
state: findings
findings: 3
summary: Reuse is good overall; three minor points: hashing a remote symlink looks up the algorithm again instead of using the hasher's memoised lookup, one line of the `dcfh update` help is left unwrapped at about 113 characters, and a new test helper repeats an existing "run fails, index unchanged" helper
```