# Bring the docs up to date with the code - Retrospective
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Template Version**: 2.2
- **Retrospective Date**: 2026-12-25

## Executive Summary
- **Duration**: see Time and Effort
- **Scope**: as planned: README, `CLAUDE.md`, `docs/` and the two `DESIGN.md`
- **Outcome**: all five success criteria met; no Go file changed

## Variance Analysis
### Time and Effort
Measured by: `cwf-active-hours 47` on 2026-12-25 (advisory; see `.cwf/docs/glossary.md#active-hours`)

| Phase | Estimated (h) | Actual (h) | Variance |
|---|---|---|---|
| a Planning | 0.1 | 0.0 | -0.1 |
| b Requirements | 0.2 | 0.1 | -0.1 |
| c Design | n/a | n/a | n/a |
| d Implementation plan | 0.4 | 0.2 | -0.2 |
| e Testing plan | 0.1 | 0.0 | -0.1 |
| f Implementation | 0.8 | 0.2 | -0.6 |
| g Testing | 0.2 | 0.0 | -0.2 |
| h Rollout | n/a | n/a | n/a |
| i Maintenance | n/a | n/a | n/a |
| j Retrospective | 0.2 | 0.0 (open) | – |
| Unattributed | – | 0.0 | – |
| Total | 2.0 | 0.6 (j- open) | -1.4 |

- **Variance**: the edits went in as scripts per doc and took a quarter of the time planned. The figures are rounded, so they do not add up exactly

### Scope Changes
- **Additions**: warnings about faults of the tools that a reader of the docs would run into; each has a backlog entry
- **Removals**: none
- **Impact**: 467 edit-lines, 550 planned

### Quality Metrics
- **Test Coverage**: each acceptance criterion has a test case, and all ten pass
- **Defect Rate**: 30 findings in the three reviews of f-, all fixed; none in g-
- **Performance**: n/a

### Overrides
None. No waiver. b-, d- and f- closed at the round limit with fixes made afterwards (8, 6 and 1). The next reviewed phase covered them: d- those of b-, f- those of d-, g- that of f-.

## What Went Well
- Trying each example found faults that reading had not: `dcfhfix` drops entries, and `dcfhfind` crashes on some option orders
- The change list led to passages that name nothing wrong but leave something out
- `CLAUDE.md` went from 651 to 473 lines

## What Could Be Improved
- The plan said that `update` reads paths from the root of the repository. Task 46, the one before, had changed that
- The first text of the warnings was too narrow several times (`--tz`, restoring a backup). Each review round widened it
- Two checks in g- were wrong at first: a umask that hid the effect, and an invalid hash value

## Key Learnings
### Technical Insights
- `dcfhfix` entry commands rewrite the index without the entries they cannot read or that an edit made invalid, some with exit status 0
- `fixes pop` restores one backup per second at most, so scripted edits can leave no backup of the first state

### Process Learnings
- A warning about a fault should give the safe form, not a list of the unsafe ones
- A check that prints "as expected" needs a case in which it would fail

### Risk Mitigation Strategies
- "A correction is itself wrong" did happen, and was caught by running the examples and by the reviews

## Recommendations
### Process Improvements
- Change the docs in the task that changes the behaviour

### Tool and Technique Recommendations
- Compare the option tables with the source by script, as in TC-7

### Future Work
Backlog entries, the two that lose data first:
- `d11ORcBnUKr-i0RX5Ou5-A` (High): editing `dev`, `ino`, `hash` or `hash_type` removes the entry
- `tw79jSmDuZd7503NCT1riw` (High): entry commands drop unreadable entries of a damaged index
- `eDq8U0TCi1_S3TGV2lYOLQ` (Medium): `dcfhfind` exits 0 when an index cannot be loaded
- `1ERkPANfC0ifZkHn9H5A7Q`: `dcfhfind` crashes on some option orders
- `lSYee-8UnLl7oj6nEXJPJw` (Low): `--printf` replaces directives inside names
- Also added or extended: `OmPc7973SU9ZSXd4Rdog9g`, `I6fG0X7o_kvXJztMUMxjbQ`, `1V1eycSTpAESDEnTJFhp8Q`, `w2_W0Hb2KSJsCycedrlB4g`, `6f42lfcZMAqaxF9tpY8UbA`, `Seecr5YsOzctS3-CUFIX4A`, `5qZX3O8MfIiFTYjstO8gYw`

## Status
**Status**: Finished
**Next Action**: Task complete
**Blockers**: None identified
**Completion Date**: 2026-12-25
**Sign-off**: Claude Opus 5.6

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Archived Materials
- Plans, reviews and results: this directory
- Checkpoint commits: `chore/47-bring-the-docs-up-to-date-with-the-code-checkpoints`
