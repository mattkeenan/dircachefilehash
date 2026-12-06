# Reduce update RSS memory usage - Design
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Skipped at the parent level. Each milestone's design was done in its own subtask's `c-design-plan.md`:
- 34.1: the global `--meta-dir` is honoured by every subcommand.
- 34.2: `Stats()` no longer reloads the index after update.
- 34.3: streaming merge-iterator with drop-behind, for update and status (milestones 3 and 4).
- 34.4: the measurement harness that decided milestones 5 and 6.

## Key Decisions
The only cross-cutting decisions are the milestone order and the decomposition, both recorded in `a-task-plan.md`. They were: measure after each milestone, and make 34.5 and 34.6 conditional on a re-measure. 34.4 then found neither was needed.

## Constraints
As listed under Constraints in `a-task-plan.md`. They held across all the subtasks: the single writer, read-only mmap for main and cache, no format change, and Hwang-Lin unchanged.

## Decomposition Check
Done in `a-task-plan.md`.

## Status
**Status**: Skipped
**Next Action**: /cwf-implementation-plan 34
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Skipped. The plan review (Step 8) was not run, because this file holds no design to review; each subtask reviewed its own design.

## Lessons Learned
None at the parent level.
