# Make dcfh --dry-run update leave main.idx alone - Plan
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
- **Baseline Commit**: 9114636601d9b04b36ed434e4a1a6417ac038d43
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Make dcfh --dry-run update leave main.idx alone

**Why (intent):** `--dry-run` promises to "show what would be done without actually doing it". `update` ignores it and replaces `main.idx`, so whoever checks first loses the state that they wanted to compare with.
**Explicit request:** "ok, do the --dry-run update fix"
**Useful?** Yes: the option does the opposite of what its help says. The alternative, to refuse the combination, is smaller but gives no preview.
- "the --dry-run update fix": a few lines in the pipeline and an output of what would change. The question put to the owner before this answer named a preview that leaves the index untouched, and "the index" was settled as `main.idx`.
**Existing code touched:** `cmd/dcfh/update.go`, `cmd/dcfh/common.go`, `pkg/repo.go`, `pkg/repo_local.go`, `pkg/scan_context.go`, `pkg/update.go`, `pkg/pipeline_update.go`

## Success Criteria
- [x] After `dcfh --dry-run update`, with paths or without, `main.idx` has the same bytes as before
- [x] The output names each file whose entry the update would add, change or remove, and no other
- [x] An `update` without `--dry-run` writes and prints what it did before

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: 0.1 h · d Implementation plan: 0.1 h
- e Testing plan: 0.1 h · f Implementation: 0.1 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.8 h
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Failing tests**: the write is reproduced, for the whole repository and for a path
2. **Fix**: the tests pass, and a real update behaves as before
3. **Texts**: the help of `update` says what a dry run does

## Risk Assessment
### High Priority Risks
- **The preview differs from the real run**: then it misleads
  - **Mitigation**: both take the same way up to the write; a test compares the preview with what the next real update changes

### Medium Priority Risks
- **Something else in the meta dir changes**: `update` also removes or rewrites `cache.idx`
  - **Mitigation**: the tests compare the whole folder

## Dependencies
- None

## Constraints
- `init`, `config` and `snapshot create` ignore `--dry-run` too, as tried on 2026-12-25. The owner asked for `update`; the others get a backlog entry.

## Open Decisions
- Does a dry run hash the changed files, and are the hashes kept?
- What does the output look like, for people and as JSON?
- What does `--interactive-tree` do in a dry run?

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All success criteria met. See j-retrospective.md.

## Lessons Learned
The preview takes the way of the real update up to the write, so the two cannot drift apart.
