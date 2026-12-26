# Make every dcfh command honour or refuse --dry-run - Plan
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
- **Baseline Commit**: c1659b68cd6581aa4daeb126d73a3bb6d1089786
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Make every dcfh command honour or refuse --dry-run

**Why (intent):** `--dry-run` is a global option that promises to "show what would be done without actually doing it". `init`, `config <key> <value>` and `snapshot create` take it in silence and write all the same.
**Explicit request:** "ok, start on the --dry-run task"
**Useful?** Yes: a command does what the user told it not to do. The alternative, to leave it and document it, keeps a promise in the help that is not true.
- "the --dry-run task": backlog entry `RzCLN7JdbLWjIDqYITr0vA`, which leaves two ways open: say what would be done, or refuse the option. The cost is a small change in `cmd/dcfh` and its tests.
**Existing code touched:** `cmd/dcfh` (`root.go`, and `init.go`, `config.go`, `snapshot.go` if they get a preview), `README.md`

## Success Criteria
- [x] With `--dry-run`, `init`, `config <key> <value>` and `snapshot create` leave the file system as it was
- [x] None of them reports success for something that it did not do
- [x] A command added later that does not deal with `--dry-run` cannot ignore it unnoticed
- [x] Without `--dry-run`, every command does what it did before

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.1 h · c Design: 0.1 h · d Implementation plan: 0.1 h
- e Testing plan: 0.1 h · f Implementation: 0.1 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 0.8 h
**Complexity**: Low
**Dependencies**: None

## Major Milestones
1. **Failing tests**: the three writes are reproduced through the command line
2. **Fix**: the tests pass, and the commands behave as before without the option
3. **Texts**: the help and `README.md` say which commands take the option

## Risk Assessment
### High Priority Risks
- **A command that works with `--dry-run` today stops working**: `update`, `dupes --fs-dedupe`, `snapshot forget` and `snapshot remove` honour it
  - **Mitigation**: a test runs each of them with the option

### Medium Priority Risks
- **Commands that parse their own arguments are missed**: `status`, `diff` and others set `DisableFlagParsing`, so the root's hook sees no flags for them
  - **Mitigation**: the tests go through every command of the tree

## Dependencies
- None

## Constraints
- `status` hashes files and writes `cache.idx`; that is a core requirement of the project and must not change without the option

## Open Decisions
- Does each of the three commands show what it would do, or refuse the option?
- What do commands that only read do with the option: accept it, as now, or refuse it?
- What does `status` do with it, which writes `cache.idx`? The backlog entry does not name it.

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
One list of the commands that take an option is smaller than a dry run for each command.
