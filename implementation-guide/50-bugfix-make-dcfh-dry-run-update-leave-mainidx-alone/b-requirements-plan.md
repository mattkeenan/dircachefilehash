# Make dcfh --dry-run update leave main.idx alone - Requirements
**Task**: 50 (bugfix)

## Task Reference
- **Tracker ID**: internal-50
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/50-make-dcfh-dry-run-update-leave-mainidx-alone
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Make dcfh --dry-run update leave main.idx alone.

## Standing Requirements
<!-- These come first, in every task, and outrank this task's own requirements.
     Don't reword, reorder or delete them; your own go below, from FR1. A task
     may state different weighting factors, with a reason, in its own
     requirements; it does not edit this block.
     They belong to the project. To change them everywhere, edit
     .cwf/docs/conventions/standing-requirements.md, which also says how to
     apply them (existing code, goal ownership, security). Changing them here
     is reported at review as a difference from that file.
     They are the standard the work is judged against, not steps to carry out. -->
Four objectives, in order. Each is roughly 3–30× less important than the one
before; the factors cannot be measured, so treat them as fudge factors and salt
to taste. A decision says which objectives it trades against which, and roughly
by how much.
**Useful** — Is it worth having at all? Ask it of what exists, not only of what is added.
**Correct** — Does it work and give the right result? Security is part of this.
**Simple** — Is it simple to understand, and simple to use?
**Efficient** — Least code, least maintenance, least run time.

## Trade-offs
`Correct` over `Efficient`: a dry run reads and hashes the changed files, as the real run does, because only that shows which files cannot be read. The hashes are not kept, so a real update after it hashes the files again. `dcfh status` does keep its hashes, in `cache.idx`, but lists only the files whose content changed.

`Simple` over `Correct` in one place: a dry run writes no file, so it does not find a full disk or a meta dir that cannot be written. In return it leaves nothing behind when it is killed, and works where writing is not allowed.

## Baseline
Tried on 2026-12-25 with the tool of `main`, and read in the code:
- `dcfh --dry-run update` and `dcfh update --dry-run` replace `main.idx`, print "Updated index" and exit 0
- `cmd/dcfh/update.go` does not read `flagDryRun`, and `ApplyRequest` has no field for it
- an update of everything also removes `cache.idx`; one with paths writes it again
- `loadMainIndexShared` creates an empty `main.idx` if there is none, before the scan starts
- if `main.idx` is damaged, an update of everything starts from nothing and gives no warning; one with paths fails
- if `cache.idx` is damaged, an update of everything ignores that; one with paths drops it with a warning
- `ApplyRequest.CollectChanges` already gives the added, modified and deleted paths, for the interactive tree
- the `[snapshot] dry_run` key of the config is for `snapshot forget` alone

## Functional Requirements
### Core Features
- **FR1**: `dcfh --dry-run update [paths...]` creates, changes and removes no file in the meta dir, also if it fails or is cancelled. A missing `main.idx` stays missing and counts as empty; a missing `ignore` file stays missing. The option counts before and after the word `update`.
- **FR2**: It names each path whose entry in `main.idx` the same update without the option would add, replace or remove, and no other. That includes a file whose time, mode or owner alone changed, and leaves out a new file that cannot be read.
- **FR3**: It fails where the real run fails, but for errors of writing: a path that names nothing, a path outside the repository, a root that cannot be read, a damaged `main.idx` with paths. It gives the warnings about files that cannot be read. A damaged `main.idx` without paths gives a warning that every file counts as new; a damaged `cache.idx` with paths gives one that the update would drop it.
- **FR4**: The output for people says from its first line that it is a dry run, lists the paths by what would happen to their entries, and ends with the three counts. If nothing would change, it says so.
- **FR5**: The JSON output is that of `update` with `dry_run: true` and the lists `added`, `modified` and `deleted`, each `[]` if it is empty. `message` says that the index was not changed. `file_count` and `total_size` are those that the new index would have. Without the option the JSON output has no new key.
- **FR6**: `--interactive-tree` has no effect in a dry run: the tree shows an index, and there is no new one.
- **FR7**: `dcfh update --help` says what a dry run does in a few lines, what happens to the hashes included.

### User Stories
- **As a** user **I want** to see what an update would do to `main.idx` **so that** I can decide before the old state is gone.

## Non-Functional Requirements
### Performance (NFR1)
- An update without the option does no more work than before.

### Usability (NFR2)
- No new option.

### Maintainability (NFR3)
- One comparison for both: no second one that could disagree with the first.

### Security (NFR4)
- In the output for people and in warnings, file names pass through `SanitiseLabel`. JSON has the real names, escaped by the encoder alone, as in the output of `status`: a script has to find the files.

### Reliability (NFR5)
- A dry run that is killed leaves nothing in the meta dir, as it never writes there.

## Constraints
- `init`, `config` and `snapshot create` ignore `--dry-run` as well: `RzCLN7JdbLWjIDqYITr0vA`, not in this task
- The library gets the option too, as `ApplyRequest` is how the command asks for an update
- The backlog has this work as `ySDqq0U4Jb-Cm84hX4KYgw`; the entry is retired with this task

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1, NFR5): with the built tool, on a repository with an added, a changed and a deleted file, the whole `.dcfh` folder is the same after a dry run, byte for byte: with and without paths; with a sound, a damaged and no `cache.idx`; with a sound, a damaged and no `main.idx`; with the option before and after `update`. It also works in a `.dcfh` folder that cannot be written, and in one without an `ignore` file
- [ ] AC2 (FR2): the paths that a dry run names are exactly those whose entries differ in any byte, or are there on one side only, between `main.idx` before and after the real update. The files include one changed in time alone, one in mode alone, one unchanged, a new one that cannot be read, and one with an entry that can no longer be read; with and without paths
- [ ] AC3 (FR3): a path that names nothing, a path outside the repository, a root that cannot be read and a damaged `main.idx` with paths fail as they do without the option. So does a path that names nothing with no `main.idx`, which stays missing. A file that cannot be read gives the same warning. The two warnings about damaged index files are given
- [ ] AC4 (FR4, FR6, NFR4): the output has the first line, the three lists and the counts; a name with an escape character is shown made safe; without a change it says so. The tree is not opened
- [ ] AC5 (FR5): the JSON has the keys of a real run and the four new ones, a `message` that says the index was not changed, the totals of the real run after it, and the real name of a file with an escape character; without a change the lists are `[]`; the JSON of a real run has none of the new keys
- [ ] AC6 (FR7): the help names `--dry-run`, and what happens to the hashes
- [ ] AC7: the whole test suite passes with no present test changed
- [ ] AC8 (FR1): a cancelled dry run returns an error and leaves the folder as it was

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All acceptance criteria hold; g- has the test for each.

## Lessons Learned
Name what else a command writes before saying that it writes nothing.
