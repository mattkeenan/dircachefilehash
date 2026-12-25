<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: security   Phase: implementation-exec   Task: 50
     Window start: 9114636601d9b04b36ed434e4a1a6417ac038d43   Run key: 9114636601d9-1798224803
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- security-1: applied — important; the collector clones a deleted path; TC-17 crashes without that (Correct)

# Security review: Task 50, implementation-exec

I read the whole changeset and the code around it: index loading, mapping lifetime, the update pipeline, the ignore manager, metastore creation, the wire repository and the sanitiser. This was a static review and I ran no tests.

## What I checked

**(a) Command injection.** The production code spawns no processes. The new tests run the built binary with list-form arguments.

**(b) Untrusted input and paths.**
- Path arguments still go through `normaliseUpdatePaths` before anything else, dry run or not. `../outside` is refused in both cases.
- `checkNamed` now treats a missing `main.idx` as "names nothing". It uses `os.IsNotExist` on the bare `os.Stat` error from `loadIndexShared`, so the check works.
- `checkEntrySizes` is moved verbatim. It still runs before any byte is written, and the dry run applies it too.

**Writes in a dry run.** I traced each write on the update path, and none is reached:
- `updateBase` does not create an empty `main.idx`.
- No temporary index name is generated, and the deferred removal is skipped, so a concurrent real update cannot lose its file.
- Both update routes return before the removal or rewrite of `cache.idx`.
- Opening a repository no longer creates `ignore`.
- A cancelled run is checked before the dry-run return.

For an ssh repository, the server's own hash cache can still be written. The help limits its promise to the meta dir, so this is consistent.

**Symlinks.** Previously, opening a repository whose `ignore` was a dangling symlink created the link's target. That now happens only in `CreateMetaStore` (init). `CreateEmptyIgnoreFile` still uses `os.Create`, which follows links. This is existing behaviour on a narrower path, so it is not a finding.

**(c) Terminal and prompt injection.** In human output, the root and every listed path go through `SanitiseLabel`. Both new warnings reach the terminal through `printWarnings`, which also sanitises. JSON carries the real names, escaped by the encoder. The planning documents contain no text that tries to instruct a reviewer.

**(d) Environment variables.** None are added.

**Secrets and permissions.** No secrets, no new file modes in production code, and no new `gosec` suppressions there.

**Memory safety.** This is where the one finding lies.

## Findings

1. **`UpdateResult.Deleted` points into the index mapping, which `Close` unmaps**

   **Cause**
   - `scanWriteSink.OnLeftOnly` calls `record(OpDeleted, entry)` (`pkg/comparison_sink.go:176`), which passes `entry.RelativePath()` to `changeCollector.add` without copying it.
   - For an entry of `main.idx`, that string is an `unsafe.String` over the mapping (`pkg/format/entry.go:112`).
   - `Apply` returns the slice as it is, and the keys of `DeletedSizes` are the same strings.
   - `MetaStore.Close` then unmaps the file. Reading `Deleted` afterwards is a use after unmap: either a SIGSEGV that Go cannot recover from, or bytes of whatever was mapped there next, reported as deleted file names.
   - `Added` and `Modified` are not affected, as they come from heap scan entries.

   **Reach**
   - Safe in the CLI because `renderDryRun` prints before the deferred `repo.Close()` runs. Audit future uses where the result outlives the repository.
   - The missing copy predates this task, but only the interactive tree used the lists. This changeset makes them the main result of the public `ApplyRequest.DryRun`, and the comments in `pkg/repo.go` state no lifetime limit.
   - The sibling `diffComparisonSink` already uses `strings.Clone` for its three lists (`pkg/comparison_sink.go:346`, `385`, `395`).

   **The new test already does this**
   - The helper `dryRun` in `pkg/update_dry_run_test.go` closes the repository (line 28) and returns the result.
   - `TestDryRunForetellsUpdate` then reads `got.Deleted` (line 136). With a sound `main.idx` that list is not empty.
   - If the test passes, my inference is that the second repository maps the same file at the same address. I have not confirmed that by running it. A different address would crash the whole test binary.

   **Fix**
   - Clone the path in `changeCollector.add` for `OpDeleted`, and use the clone for both the list and the `DeletedSizes` key. Runs without a collector are unaffected.

   Grade: Correct, important

```cwf-review
state: findings
findings: 1
security: 1
summary: the deleted paths a dry-run update returns still point into the index mapping, so reading them after the repository is closed is a use after unmap; the command prints before closing and is safe, but library callers and the new test are not; copy the path when it is collected
```