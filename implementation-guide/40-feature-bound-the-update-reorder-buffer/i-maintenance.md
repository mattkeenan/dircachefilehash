# Bound the update reorder buffer - Maintenance
**Task**: 40 (feature)

## Task Reference
- **Tracker ID**: internal-40
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/40-bound-the-update-reorder-buffer
- **Template Version**: 2.2

## Goal
Define ongoing maintenance, monitoring, and support requirements for Bound the update reorder buffer.

## Monitoring Requirements
Nothing runs between commands, so there is nothing to watch. CI and the pre-commit hook run the tests of the limit with the race detector. The test of the interrupted command is skipped with `-short`, so the hook leaves it out.

## Maintenance Tasks
- **When a stage is added to the pipeline**: each entry that has a place must reach the buffer, or the run must end with an error. Otherwise `Reserve` waits for ever
- **When an entry grows**: the limit counts entries, not bytes. Measure again: 65,536 entries took about 32 MiB
- **Planned**: the limit as a setting (backlog `EqO4aN6KK1T3zf5ErsESNQ`)

## Incident Response
### Common Issues
- **`update` is slower than before**: several large files far apart are hashed one after the other. Expected. The remedy is a higher limit, once it can be set
- **An error that an entry never arrived**: a defect in a stage before the buffer. `main.idx` is unchanged. Look for a path that drops an entry without an error
- **`status` exits with an error after Ctrl-C**: intended. `cache.idx` is unchanged, and the finished hashes are kept in a `cache-<timestamp>.idx`, which the next run uses
- **A file with an empty hash after an interrupted `status` over ssh**: a known gap (backlog `Mq7VI6gjUT1peZ0JrsFNww`)
- **A run that hangs**: send SIGQUIT, and look in the stack dump for a goroutine in `Reserve`, and for what the writer and the hash workers wait for

## Performance Optimisation
The benchmark of g- gives about 45 ns for each entry more than the baseline. Nothing more is planned.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
No maintenance is needed beyond the notes above.

## Lessons Learned
None.
