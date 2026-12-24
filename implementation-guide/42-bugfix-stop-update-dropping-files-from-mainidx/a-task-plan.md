# Stop update dropping files from main.idx - Plan
**Task**: 42 (bugfix)

## Task Reference
- **Tracker ID**: internal-42
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/42-stop-update-dropping-files-from-mainidx
- **Baseline Commit**: 532bdad775ecda1de6dff23588eeb28af303e19b
- **Template Version**: 2.2
- **Phase Set**: a-task-plan.md, b-requirements-plan.md, c-design-plan.md, d-implementation-plan.md, e-testing-plan.md, f-implementation-exec.md, g-testing-exec.md, j-retrospective.md

## Goal
Stop update dropping files from main.idx

**Why (intent):** `main.idx` is the record that every other command trusts. Two faults make `update` leave files out of it without a warning, in normal use. The files are then reported as untracked, and the record of their hashes can be lost, which is what the tool is for.
**Explicit request:** "yes, open the bugfix task for the sink", in answer to a proposal to use this rule and these cases as the requirements:
- only a successful look may change what the index says; otherwise keep the old entry or fail
- in scope and on disk: the new `main.idx` gets the scanned file, reusing a known hash if its metadata matches
- in scope and not on disk: nothing
- out of scope: the old `main.idx` entry, unchanged, ignoring the cache and its deletion marks

The failed scan (`B2zncaxt_na-alnrACpvZQ`) and the files without a hash (`Mq7VI6gjUT1peZ0JrsFNww`) break the same rule in other places. They stay separate tasks, as agreed.

**Useful?** Yes: without it, `update <path>` cannot be used safely at all. The alternative is to remove the path argument, which would not fix the recreated file.
- "only a successful look may change what the index says": the reason for the cases below. Here it is applied to scope only.
- "in scope and on disk": fixes the recreated file. It costs one check on the old entry.
- "in scope and not on disk": today's behaviour, kept.
- "out of scope": the fix for `update <path>`. The comparison has to know the paths that were asked for.

**Existing code touched:** `pkg/comparison_sink.go`, `pkg/update.go`, `pkg/pipeline_update.go`, perhaps `pkg/scan.go` for the path rules, and the tests that expect the present behaviour.

## Success Criteria
- [x] After `update <path>`, `main.idx` lists every file it listed before outside the path, with the same hash and metadata
- [x] Changes outside the path are still reported by the next `status`, as they were before the update
- [x] A file that was deleted, seen by `status`, and created again is in `main.idx` after one `update`
- [x] A file that comes back with its old metadata is not reported as deleted
- [x] An `update` of the whole repository, and one inside the path, gives the same files and hashes as before in every other case

## Original Estimate
**Effort** (active hours — see `.cwf/docs/glossary.md#active-hours`; n/a for phases this
task type lacks):
- a Planning: 0.1 h · b Requirements: 0.2 h · c Design: 0.2 h · d Implementation plan: 0.2 h
- e Testing plan: 0.1 h · f Implementation: 0.2 h · g Testing: 0.1 h · h Rollout: n/a
- i Maintenance: n/a · j Retrospective: 0.1 h · **Total**: 1.2 h
**Complexity**: Medium
**Dependencies**: none

## Major Milestones
1. **Faults reproduced**: a failing test for each
2. **Faults fixed**: those tests pass, and the two that expected the loss are changed
3. **Nothing else moved**: the whole test suite passes with the race detector

## Risk Assessment
### High Priority Risks
- **Unasked changes are committed**: the comparison now starts from main and cache merged. Copying from that would put cached changes outside the path into `main.idx`.
  - **Mitigation**: a requirement of its own, and a test with pending changes of each kind outside the path.
- **Scope is judged differently from the scan**: a file is kept as "not looked at" although the scan looked and found it gone, or the reverse.
  - **Mitigation**: one definition of how a path argument is read, and tests of `sub` against `sub2`, `.`, a trailing slash and an absolute path.

### Medium Priority Risks
- **Hashes are computed again** where the cache had them, which is slow on large trees.
  - **Mitigation**: a test that counts hashing after a `status`.

## Dependencies
- None

## Constraints
- No change to the index format
- `main.idx` holds no deleted entries, and is replaced only on success
- One writer of entries, and no new in-memory copy of the index

## Open Decisions
- What does `update` compare the disk with: main and cache merged, as now, or `main.idx` alone?
- Where is it decided that an entry is out of scope, and how does that share the scan's reading of the paths?
- How are recreated files labelled in the change list that the interactive tree shows?
- What happens to a path argument that names nothing, or lies outside the repository?

## Decomposition Check
One signal at most: the two faults could be fixed apart, but they are in the same few functions and the same choice of comparison settles both.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes, but there is no gain in it

## Status
**Status**: Finished
**Next Action**: /cwf-requirements-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All five criteria are met. `update <path>` keeps what is outside the path, and a file that comes back is recorded.

## Lessons Learned
The first plan kept a second scan of the whole tree because the old code had one. The owner's question led to the simpler design.
