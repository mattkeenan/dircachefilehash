# Add --warnings-as-errors to dcfhfix - Maintenance
**Task**: 49 (feature)

## Task Reference
- **Tracker ID**: internal-49
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/49-add-warnings-as-errors-to-dcfhfix
- **Template Version**: 2.2

## Goal
Define ongoing maintenance, monitoring, and support requirements for Add --warnings-as-errors to dcfhfix.

## Monitoring Requirements
None. CI and the pre-commit hook run the tests.

## Maintenance Tasks
- **When a repair of damaged entries is added**: an entry that is repaired counts as read, so the option lets it through. Decide then whether it should
- **When a command that writes entries is added**: read with `collectForEdit`, and call `checkWritable` and `backupSubject` before the write

## Incident Response
### Common Issues
- **An index is refused that `dcfhfix` reads without a warning**: the header counts more or fewer entries than there are, or data follows the last one. The message has both numbers. Without the option the command writes the index with the entries it read

## Performance Optimisation
Nothing is planned.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
No maintenance is needed beyond the notes above.

## Lessons Learned
None.
