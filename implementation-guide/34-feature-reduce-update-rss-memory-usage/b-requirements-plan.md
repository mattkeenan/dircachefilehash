# Reduce update RSS memory usage - Requirements
**Task**: 34 (feature)

## Task Reference
- **Task ID**: internal-34
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/34-reduce-update-rss-memory-usage
- **Template Version**: 2.1

## Goal
Skipped at parent level. The plan (a) split the work into one subtask per milestone, and each subtask carried its own requirements for its milestone:
- 34.1: none written (bugfix, a → c).
- 34.2: none written (bugfix, a → c).
- 34.3: `34.3-feature-streaming-merge-iterator-for-update-and-status/b-requirements-plan.md`.
- 34.4: `34.4-discovery-re-measure-idle-heap-after-streaming-merge/b-requirements-plan.md`.

The parent's success criteria in `a-task-plan.md` are the task-level acceptance criteria. g-testing-exec checks them against the integrated branch.

## Functional Requirements
N/A at parent level. See the subtasks.

## Non-Functional Requirements
N/A at parent level. See `a-task-plan.md` Success Criteria (RSS ratios, wall time within +5 %, `ru_majflt`).

## Constraints
As `a-task-plan.md` Constraints.

## Decomposition Check
Done in `a-task-plan.md`: 3 of 5 signals, decomposed into 34.1–34.4.

## Acceptance Criteria
`a-task-plan.md` Success Criteria.

## Status
**Status**: Skipped
**Next Action**: /cwf-design-plan 34
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Skipped. Plan review (Step 8) was not run, because this file holds no requirements to review. The subtasks' own requirements were reviewed in their b phases.

## Lessons Learned
A parent decomposed straight after planning needs no requirements of its own when each subtask defines its milestone's requirements.
