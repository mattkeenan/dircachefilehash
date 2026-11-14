# Unify status onto the generic diff engine - Retrospective
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1
- **Retrospective Date**: 2026-11-14

## Executive Summary
- **Duration**: Planning opened 2026-08-12 and the task completed 2026-11-14. Planning was spread over many sessions, with long pauses in between. Implementation and testing took about two sessions. Against the `<1 day` / Low–Medium estimate, the overrun was large.
- **Scope**: The original scope was an alias, the range form and route convergence. The final scope added the KD12 segfault fix, the KD6/KD7 engine defects, `--vs` widening, a tree for any ref pair, renderer sanitising, the snapshot-ID guard and a toolchain bump.
- **Outcome**: Success. `status` produces the same output as bare `diff`, byte for byte, and this is pinned by test. A segfault reachable in shipped code is fixed.

## Variance Analysis
### Time and Effort
- **Estimated**: `<1 day` in total.
- **Actual**: Planning (a–e) took many review rounds. Each plan went through several realignment passes as reviews overturned premises. Execution (f–g) took about two sessions.
- **Variance**: The estimate assumed the existing `Diff` engine was sound. Design found it was not: the use-after-munmap (KD12) and the open-order and fs-scan defects (KD6/KD7). Each one widened requirements, design and tests.

### Scope Changes
- **Additions**:
  - **KD12 segfault fix**: found in shipped code, and the unified route would have exposed it more widely.
  - **KD6/KD7 engine defects**: same reason.
  - **Toolchain go1.27.4**: govulncheck blocked commits, and the user chose 1.27 for its GC gains.
  - **Snapshot-ID guard**: added from the security review finding.
- **Removals**: Nine follow-ups went to the BACKLOG, including the override leak, inert config defaults and memo/fd retention.
- **Impact**: About 783 insertions and 350 deletions in production code, and 1348 insertions in tests.

### Quality Metrics
- **Test Coverage**: pkg went from 67.3% to 69.0%, and cmd/dcfh from 23.2% to 32.6%.
- **Defect Rate**: No test failures after implementation. The security review found one issue (low), and it was fixed in this task.
- **Performance**: No hot-path regression.

## What Went Well
- Plan reviews repeatedly caught plans that could not be implemented as written. Examples: byte-identical `--json`, `CanonicalName` resolving tags, and a backwards claim about cache state. Without the reviews these would have surfaced during execution.
- A baseline worktree reproduced the SIGSEGV before the fix, so the fix has evidence behind it, not just a pass.
- Mutation-checking each fix showed that every sentinel test fails without its fix.

## What Could Be Improved
- The estimate was set before anyone checked whether the engine underneath was sound. "Converge onto X" tasks inherit X's defects.
- KD8's compile-compatibility claim was wrong. Nobody compiled it against an implementer.
- The changeset was over the security-review cap, so the review had to be run by hand. Splitting the task into subtasks would have kept each changeset under the cap.

## Key Learnings
### Technical Insights
- Zero-copy results that escape a mapping's lifetime must be detached (`strings.Clone`). An unmap on return that looks safe is not.
- Adding a variadic parameter to an interface method is source-compatible for callers, but it breaks every implementer.
- gosec's taint analysis treats test env and file reads as sources and flags production lines. Building the fixture in the child process avoids the problem.

### Process Learnings
- When design finds pre-existing defects that widen scope, re-run the decomposition check at that point. Do not carry on under the original single-task assumption.

### Risk Mitigation Strategies
- Pinning byte-equivalence with a test (the task plan's top risk) worked as intended.

## Recommendations
### Process Improvements
- Re-estimate when design adds defect fixes to the scope.
- Treat the security-review cap as a decomposition signal.

### Tool and Technique Recommendations
- Use a baseline worktree to get evidence that a bug exists before claiming a fix.

### Future Work
- The nine BACKLOG items filed in step 6.
- Optionally remove the unreachable fs-scan backstop in `repoCore.PostRunTree`.

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-11-14
**Sign-off**: Matt Keenan (with Claude)

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Archived Materials
- Checkpoint commits are preserved on the task's checkpoints branch.
- CHANGELOG `## Task 32` entry.
