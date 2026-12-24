<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation-exec   Task: 44
     Window start: 03552ad8e1970d4eab220f705d630a70ae529724   Run key: 03552ad8e197-1798148704
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; hashLinkTarget takes the algorithm, and HashLink uses resolveAlgo (Efficient)
- improvements-2: applied — minor; failsUnchanged calls runFails, and TestShellModeHostileNames calls wantHash (Simple)
- improvements-3: applied — minor; both tests call one helper, wantUnreadOutput (Simple)

## What I checked

I read the whole changeset (production, tests, docs) and compared each addition with what already exists in `./pkg` and `./cmd/dcfh`.

**Production code reuses what is there.**
- Unhashed files go into the existing `unreadPlaces` list. The warning text, the ten-line limit and the JSON key therefore needed no new code.
- Terminal escaping uses `SanitiseLabel`, and `dupes` uses the existing `Entry.IsHashEmpty`.
- `rootError` was split so that `withoutPath` is shared, not copied.
- `emit` takes a `*PipelineEntry`, so it gains no extra parameter.
- `hashSymlinkTargetToBytes` is still used by `algorithm_hash_manager.go`, so keeping its signature is right.

**Considered and not raised:**
- `hasNoHash` (`pkg/binary_entry_interface.go:307`) partly repeats `IsHashEmpty`. Going through `GetBinaryEntryRef()` does not work for every implementation (the base type and the mock return `false`), so the small helper is justified.
- `errorText` escapes text that `WireRemoteError.Error` and `withStderr` have already escaped. The second pass changes nothing, and it is a security control, so I do not propose removing it.
- `hashWith` and `shellWith` (tests) have the same shape, but there are only two copies and they branch in opposite directions.

The findings are small. One is in production code and two are in tests.

## Findings

1. **`wireHasher.HashLink` bypasses the memoised algorithm lookup**

   `wireHasher.resolveAlgo` (`./pkg/walker_wire.go:250`) exists so that the algorithm is looked up once per session, as its comment says. `HashOne` uses it. The new `HashLink` (same file, lines 300-306) calls `h.ms.hashLinkTarget`, which calls `getDefaultHashAlgorithm` again for each symlink (`./pkg/hash.go:286`).

   Reuse: let `hashLinkTarget` take the `*HashAlgorithm`. `HashLink` passes the result of `resolveAlgo()`, and `hashSymlinkTargetToBytes` passes that of `getDefaultHashAlgorithm()`. Files and symlinks of one session then share one lookup. The saving per symlink is a config lookup and an allocation, and the line count stays about the same.

   Grade: Efficient, minor

2. **`runFails` and `wantHash` repeat test code that stays in place**

   - `runFails` (`./pkg/unhashed_test.go:335`) does what `failsUnchanged` (`./pkg/unread_remote_test.go:26-46`) does: run `Diff` or `Apply`, want an error that holds a text, and compare the bytes of both index files. `failsUnchanged` can become four calls: `s.status(t)`, `breaks()`, `runFails(t, s, "status", text)`, `runFails(t, s, "update", text)`. That removes about 14 lines, and its two callers (lines 319 and 333) also gain the check of leftover cache files. The one difference is that the index bytes would be read after `breaks()`. Both callers only swap the runner there, so nothing is lost.
   - `wantHash` (`./pkg/unhashed_test.go`, "wantHash checks that index records rel") is the body of the loop in `TestShellModeHostileNames` (`./pkg/unread_remote_test.go:356-366`). That loop can be `wantHash(t, after, name, content)`.

   Grade: Simple, minor

3. **`TestUnhashedFilesInOutput` is a near copy of `TestUnreadPlacesInOutput`**

   In `./cmd/dcfh/unhashed_cli_test.go`, the first test repeats most of `./cmd/dcfh/unread_cli_test.go:106-137`:
   - building the expected ten lines plus "2 more"
   - the loop over the same five commands, with and without `--json`
   - the decoding of `Warnings`
   - the comparison of `status` with `diff main..filesystem`

   Only the fixture (files, not directories) and the string that must not appear in stdout (`f0`, not `/f`) differ.

   Reuse: move that block into one helper, for example `wantUnreadOutput(t, bin, repo, names, leak)`, and call it from both tests. That saves about 30 lines, and a later change to the wording or the limit is then made once. The order of the commands differs (`update` is first in the old test and last in the new one). The helper should run `update` last, so that `status` still sees the state before the update.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: production code reuses existing helpers well; hashing a remote symlink skips the once-per-session algorithm lookup, and two new test blocks repeat existing test helpers that could be shared
```
