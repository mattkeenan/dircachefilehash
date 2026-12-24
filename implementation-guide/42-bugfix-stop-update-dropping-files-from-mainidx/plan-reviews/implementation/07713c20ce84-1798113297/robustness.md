<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 42
     Window start: 07713c20ce84f358d78069becb02dd53c9aca1cc   Run key: 07713c20ce84-1798113297
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; both are listed as holding today, and TC-24 says how to see it fail and restores the mode (Correct)

I read the plan, the revised e-testing-plan.md, b-, c-, the changeset and the named source files and tests. I ran nothing: everything below comes from reading code.

The implementation plan is sound for robustness. The claims I checked hold:

- **Queue order.** `insertSorted` over absolute paths gives index order for `in` and `in.txt`. `in/a.txt` is only inserted after `in` is popped, and it sorts after `in.txt`. `nextParts` returns each name once and excludes `in2` when the path is `in`.
- **Starting at the root.** `DiscoverRepository`, `ResolveRepository` (internal layout) and `dcfh init` all resolve symlinks in the root. The new start point therefore does not hit the "directory symlink not followed" rule in normal use.
- **Limited walk with an outside rule.** `OnLeftOnly` is the only place that could drop unvisited entries. The plan puts the outside check there and feeds the walk and the sink from one argument.
- **Deletion marks.** `emitHashed` today emits a cached tombstone whose metadata matches. The planned check stops that for both `update` and `status`.
- **Cache writer.**
  - Loading the cache before the scan is necessary, because `promoteMainIndex` removes the timestamped files.
  - The loaded mappings live until `MetaStore.Close`.
  - `NewTempIndexWriter` unlinks before it creates, so a name clash within one second is harmless.
  - `ForEachRef` never looks at the context when the cache is empty. The separate `ctx.Err()` before the rename covers that, and `TestPathUpdateInterruptedInRefresh` depends on it.
- **Warnings.** `Apply` uses `errors.As`, so the renamed type survives the "update interrupted" wrap. If the cache is damaged and `main.idx` is also retained, the update returns before the cache is touched, as designed.
- **Damaged `main.idx` with a path.** It fails before anything is written, also when the cache is damaged.

I also checked whether each test can fail for the fault it names.

- **TC-20, TC-22 and TC-26** can. The timestamped-only run in TC-22 catches a cache that is loaded too late.
- **TC-23** uses a recording filter that sees a `stat`, but not a directory listing. TC-24 covers the listing of a parent, so the pair is sufficient.

One minor gap in the test plan remains.

## Findings

1. **TC-24 and TC-18 pass on the old code, but the plan says they must be seen to fail there**
   - **Where:** e-testing-plan.md, "How the results are judged", last bullet. It lists the tests that already hold today, and names neither of these.
   - **TC-24:** the present walk starts at the path itself (`scanPath` in `pkg/scan.go`), so a parent that cannot be listed is never read in the pass that builds `main.idx`. In the later cache refresh, `enqueueDirChildren` swallows the `ReadDir` error. The entries inside the path are therefore kept and updated today. c- D1 says so itself: the fault "does not happen today".
   - **TC-18:** nothing refuses or damages a name at the size limit today, so writing and reloading it already works.
   - **Effect:** the executor meets two tests that cannot be made to fail as instructed. They may be recorded wrongly, or bent until they fail for another reason. Both are still useful guards: TC-24 fails if the new walk lists the parent, and TC-18 fails if the limit is one too high.
   - **Fix:** add TC-18 and TC-24 to the list of tests that hold today. For TC-24, f- should record that it fails when `nextParts` is swapped for a directory listing. TC-24 should also restore the directory's mode in a cleanup, because `t.TempDir` cannot remove a non-empty directory of mode 0311 and would fail the test.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the implementation plan is sound; two new tests (a parent directory that cannot be listed, and the longest accepted name) already pass on the old code but are not listed as such, so the rule that each new test must first be seen to fail cannot be met for them
```