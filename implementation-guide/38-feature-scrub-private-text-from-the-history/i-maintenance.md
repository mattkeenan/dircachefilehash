# Scrub private text from the history - Maintenance
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Define ongoing maintenance, monitoring, and support requirements for Scrub private text from the history.

The scrub runs once, so its scripts need no upkeep. What lasts is the privacy check that it switches on, and a few things that hold the old history.

## Monitoring Requirements
- **At each commit**: the privacy check scans the staged changes and the message, and refuses a commit with private text.
- **At each CwF review and checkpoint**: the same scanner runs again.
- Nothing else runs by itself, and there is nothing to alert on.

## Maintenance Tasks
- **When something new becomes private** (a host, an account, a path): the owner adds it to their term list before it can reach a commit.
- **After a CwF update**: make one trial commit with a made-up home path in a throwaway clone; it must be refused.
- **Other clones and worktrees**: make them anew after the push. A push from an old one would bring the old history back.
- **The backup**: delete it when the old branches are no longer needed. Until then keep it out of synchronised or shared places.
- **The scripts in `tools/`**: a record of this run, not a general tool. The refs and decisions of this repository are written into them.

## Incident Response
### Common Issues
| Symptom | Meaning | Resolution |
|---|---|---|
| A commit is refused, and the text is private | the check works | reword it |
| A commit is refused, and the text is generic | the scanner cannot tell | the owner accepts it with `cwf-privacy-accept` and commits the verdict |
| Every commit is refused, with a message about the scanner | the scanner is missing or damaged, and `privacy.required` is on | repair the CwF installation; do not switch the check off |
| Old commit ids no longer resolve | the scrub changed them | ids quoted in the history were updated; for others use `reports/map` in the scrub directory, until the clean-up deletes it |
| A pull offers hundreds of commits | an old clone, or old refs | do not merge; clone anew |

### Private text found after the push
1. Push nothing more.
2. The owner adds the term.
3. A new commit removes the text from the current files only. To take it out of the history, plan a new scrub as its own task.
4. Treat a published credential as known to others: replace it first, scrub second.

## Performance Optimisation
None planned. The run's time does not matter once it has been made.

## Documentation
- The order of the real run: `h-rollout.md`
- The commands and how they behave: `c-design-plan.md`
- The push, the clean-up and what stays public: the private notes in the scrub directory

## Success Criteria
- [x] What to watch is named
- [x] The lasting tasks have an owner and an occasion
- [x] Common problems have a resolution

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The guidance is written; it applies from the real run on.

## Lessons Learned
What lasts is the check at each commit. The scrub itself should not be needed twice.
