<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 50
     Window start: 9114636601d9b04b36ed434e4a1a6417ac038d43   Run key: 9114636601d9-1798224803
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; the name and the deferred removal are one block, so two tests of the option remain; an early return would repeat the run and the check for a cancel, which round 1 of d- took out (Simple)
- best-practice-2: applied — minor; the errors are compared (Correct)
- best-practice-3: applied — minor; subtests, and the repository is closed (Simple)

# Best-practice review: Task 50, implementation-exec changeset

## What I checked

I read the whole changeset. I also read the current `pkg/update.go`, `pkg/pipeline_update.go`, `pkg/index_loading.go` and `cmd/dcfh/update.go`, plus the relevant parts of `pkg/repo_local.go`, `pkg/metastore.go`, `pkg/repo_wire.go` and `pkg/ignore.go`. There was no earlier round for this lens.

All nine listed source directories exist and could be listed. I read the documents that bear on a Go CLI and pipeline change:

- **golang**: coding, error-handling, testing, concurrency, context, abstraction, API design, security, performance
- **software-design**: abstraction, simplicity, interfaces, decomposition, data, existing-systems, design-for-change, validation
- **requirements**: precision, quality-criteria, software
- **agentic-saas**: go, testing, documentation and process conventions, abstractions, pitfalls

For claude-code, perl, postgres and product-development I read one document or part of one each, and list the rest here as not read. The changeset has no Perl, SQL or agent configuration.

## Where the changeset follows the sources

- **One pipeline, function-typed seam.** `drainRetired(ctx, ch, flush)` lets the real and the dry run share the loop. This fits "for a single-method strategy, a function type is simpler than an interface" (`agentic-saas…/go-conventions.md`).
- **Pipeline cancellation.** The new last stage still selects on `ctx.Done()`. `runWriteStage` closes the writer on success and on error, as before.
- **Zero value is the safe default.** `ApplyRequest.DryRun` and `ScanRun.dryRun` leave existing callers unchanged (`golang…/coding-best-practices.md`, "Leveraging Zero Values").
- **Errors.** New errors wrap with `%w`, are lower case and name the file.
- **Output.** Names are sanitised for the terminal and escaped by the encoder in JSON.
- **Tests.** The main test compares the dry run with what the real update then does to the index. That is the differential check that `agentic-saas…/testing-conventions.md` recommends.

## Considered and not raised

- **`os.IsNotExist` instead of `errors.Is`.** `error-handling-implementation.md` prefers `errors.Is`. The package uses `os.IsNotExist` throughout, and `loadIndexShared` returns the `os.Stat` error unwrapped, so the new calls are right. `existing-systems.md` says to match the pattern.
- **A `nil` list against an empty one in `UpdateOutput`.** `go-conventions.md` warns against a zero value that carries meaning. Here `dry_run` is the explicit marker, the design records the trade-off, and TC-12 pins it.
- **One unbuffered write per path in `renderDryRun`.** The status output does the same, and nothing measured says it matters.

## Findings

1. **`performPipelineScan` branches on the dry run three times**

   `pkg/pipeline_update.go`, lines 301, 307 and 327. The flag decides whether the temp file gets a name, whether the deferred removal runs, and whether the function returns before the promotion. Everything in this function beyond the call to `runUpdatePipeline` and the cancel check exists to manage a temp file, which a dry run does not have. The guard in the deferred call is also easy to lose in a later edit. Without it, the call would run with an empty name.

   `software-design…/abstraction.md` ("Prefer Duplication to an Abstraction That Does Not Fit") names a mode flag that selects branches in shared code as the warning sign. `golang…/coding-best-practices.md` asks for early returns.

   One early branch after `sr.needUnreadList = true` would replace all three:

   ```go
   if sr.dryRun { // no temp file, so nothing to name, discard or promote
       totals, err := runUpdatePipeline(ctx, ms, sr, left, paths, cache, "", collector)
       if err = cmp.Or(err, ctx.Err()); err != nil {
           return RepoStats{}, err
       }
       return totals, nil
   }
   ```

   The rest of the function would then be as it was before the task. The cost is that the pipeline call and the cancel check appear twice. The choice of last stage in `runUpdatePipeline` is a single branch and can stay.

   Grade: Simple, minor

2. **Two failure tests accept any error**

   `pkg/update_dry_run_test.go`, `TestDryRunCancelled` (TC-7) and `TestDryRunUnreadableRoot` (TC-5). Both only check `err == nil`, so an unrelated failure, such as a broken fixture or an index that does not load, would pass as the expected one.

   - `golang…/context-implementation.md` ("Test Cancellation") checks for `context.Canceled`.
   - `agentic-saas…/testing-conventions.md` ("Assert Full Observable State With Discriminating Inputs") asks for checks that a wrong implementation fails.
   - The package's own cancellation tests already use `errors.Is(err, context.Canceled)`, for example in `pkg/named_paths_test.go` and `pkg/status_interrupt_test.go`.

   For TC-7, use `errors.Is(err, context.Canceled)`; the update routes wrap with `%w`, so it should hold. For TC-5, compare with the error of the real update, as `TestDryRunRefusesPaths` does. AC3 asks for that: these cases "fail as they do without the option".

   Grade: Correct, minor

3. **Looped cases without subtests, and one store never closed**

   `pkg/update_dry_run_test.go`:
   - `TestDryRunRefusesPaths` and `TestDryRunReadOnlyMetaDir` loop over cases without `t.Run`. A `t.Fatal` in a helper ends the remaining cases, and one case cannot be run alone. Their `defer ms.Close()` calls also pile up until the whole test ends.
   - In `TestMissingIgnoreFile`, the last repository, `newLocalRepo(openMS(t, root))`, is never closed, so its index mappings and file descriptors stay until the test process ends.

   Sources: `golang…/testing-implementation.md` ("Subtests with t.Run") and `golang…/error-handling-implementation.md` ("Defer Inside a Loop"). Wrapping each loop body in `t.Run` settles the first point. A named repo with a deferred `Close` settles the second.

   Grade: Simple, minor

None of the three shows wrong behaviour in the shipped code.

```cwf-review
state: findings
findings: 3
summary: no wrong behaviour found; the update's temp-file function tests the dry-run flag three times where one early return would do, the cancelled and unreadable-root tests accept any error, and some looped tests lack subtests or leave a store open
```