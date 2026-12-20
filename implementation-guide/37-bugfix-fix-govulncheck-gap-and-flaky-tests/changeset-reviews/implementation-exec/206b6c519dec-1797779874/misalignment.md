<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 37
     Window start: 1f39fb38e64673a5c83a4d05487a528bed3ebda6   Run key: 206b6c519dec-1797779874
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; `countHashed` calls `IterateIndexFile` on the index file (Simple)

## What I checked

**Degraded set.** The alignment set's header shows `dropped: 0` and `defects: 1`: the `applies-when` of `central-template-pool` was truncated. I judged that entry on its visible part. The change edits no workflow template and no task type's file selection, so it does not appear to apply. That judgement rests on an incomplete condition.

**Alignment entries whose condition is met**
- `.cwf/docs/conventions/standing-requirements.md`: the standing requirements block in `b-requirements-plan.md` matches the convention's text. Task-specific trade-offs sit below it, as the convention asks. Followed.
- `.cwf/docs/conventions/shell-hygiene.md`: the hook uses `git diff --name-only` for `go.mod` and `go.sum` only to test for emptiness, so the NUL-separation rule for parsed paths does not apply. No scanner diagnostic is silenced. Followed.
- The session-hygiene, subagent-tool-selection, tmp-paths and worktree-process conditions are not met by this diff. The glossary has no condition.

**Project conventions and reuse (production code)**
- `pkg/walker_wire.go` quotes the remote path with the existing `shellQuote`, instead of adding a second quoter.
- `shellQuote` is extended in place, so `buildFindPipeline` and `buildHashPipeline` get the fix too.
- The host and user check lives in `ParseRepoURI`, the one parser both ssh transports use. A search found no existing host or user validator that it duplicates. The `sshNameRE` name follows `partialDateTimeRE` in `pkg/flat_filter.go`.
- `context.AfterFunc` and `sync.OnceValue` replace a hand-written watcher goroutine and a compare-and-swap. That fits the CLAUDE.md rules on bounded waits and on simpler existing facilities. `sshCloseGrace` with `time.AfterFunc` gives a bounded wait.
- The G204 `//nolint` keeps the required rationale form.
- The hook has one `run_govulncheck` function with two callers, and the call to CwF's hook dispatcher stays above the early exits. The scanner version pinned in CI matches how `golangci-lint` is pinned there.
- The new section in `docs/ssh-shell-mode.md` covers both ssh schemes. The existing "Host-key TOFU" section in that file does the same.

**Project conventions and reuse (tests)**
- `installSSHScript` is extracted from `installFakeSSH`, not copied.
- The new tests reuse `newPipePair`, `runServer`, `mockHandler`, `withIsolatedHome` and `createWireRepo`.
- The re-executed test binary follows `TestDiffResultOutlivesClose`.
- The viewer test still goes through `runScreen`, the documented test seam.

One test helper repeats something the package already has.

## Findings

1. **`countHashed` hand-writes an index walk that `IterateIndexFile` already provides**

   Where: `pkg/wire_lifetime_test.go`, function `countHashed` (lines 183 onwards). It opens the main index with `OpenRef`, defers the closer, loops on `it.Next()` with its own error and end handling, and reads `HashString()` from each entry.

   Existing utility: `IterateIndexFile` in `pkg/dcfhfind_support.go:56` loads an index file and calls back with an `EntryInfo` that already carries `HashStr`. `cmd/dcfh/diff_equivalence_test.go:58-67` uses it for the same question ("was this file hashed?"), with the same `strings.Trim(hash, "0")` test.

   Rule: the "Reimplementing Existing Functionality" entry in `./CLAUDE.md`. No alignment-set entry covers this.

   Suggested change: call `IterateIndexFile(ms.IndexFile, …)` and count in the callback. This removes the iterator, closer and loop handling, roughly half the helper. It also reads the file on disk independently of the open repository's memoised index, which is closer to what the test claims. The only thing lost is incidental coverage of `OpenRef` on the main index, which the `Diff` call in the same test already exercises.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: a new test helper that counts hashed files walks the index by hand, although the package already has an index-iteration function that another test uses for the same check; production code reuses existing helpers and follows conventions
```