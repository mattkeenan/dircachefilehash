# Update docs for changes since last release - Requirements
**Task**: 52 (chore)

## Task Reference
- **Tracker ID**: internal-52
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/52-update-docs-for-changes-since-last-release
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Update docs for changes since last release.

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
`Efficient` over a repeat of Task 47, by a little: that task read every current doc against the code of Task 46, one day before this one. Here only what changed since is compared in full; the older text gets a check of its names and examples.

`Simple` over completeness: a detail that `--help` already gives is not repeated in a doc unless a reader would act wrongly without it.

## Baseline
- Last public release: `v0.13.40`. Last global check of the docs: Task 47, against `4d677099`
- Since the release: Tasks 41 to 51. Since the check: Tasks 48 to 51, which touch 21 Go files that are not tests, and no build, CI or hook file. None is in `cmd/dcfhfind/`; of the shared code that it runs, only the opening of a repository changed, which no longer creates a missing ignore file
- The docs that those tasks changed: `README.md` (two lines on `--dry-run`), `CLAUDE.md` (one option), `cmd/dcfhfix/DESIGN.md`
- Seen so far: `CLAUDE.md` lists `--dry-run` as a global option and does not say that most commands refuse it, nor that a new command does until it is listed. `README.md` names the four commands that take it. `README.md` and `CLAUDE.md` offer `subrepo add`, which always fails with "not yet implemented"; Task 47 missed it, hence FR4

## Which docs
As in Task 47, by the tags of `docs/README.md`.
- **Current**: `README.md`, `CLAUDE.md`, `docs/README.md`, `docs/ARCHITECTURE.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md` (all but its record of finished work), `docs/ssh-shell-mode.md`, `cmd/dcfhfind/DESIGN.md`, `cmd/dcfhfix/DESIGN.md`
- **Historical**: `docs/architecture-v0.7.md`, `docs/design.md`, `docs/streaming-iterator-architecture.md`, `docs/changelog-old.md`, `docs/feasibility/*`, the record of finished work in `docs/ARCHITECTURE-IMPROVEMENTS.md`, and the directories of other tasks in `implementation-guide/`
- **Records**: `BACKLOG.md` and `CHANGELOG.md` gain or lose entries, through `backlog-manager` only

Help texts and Go comments are not docs here.

## Functional Requirements
### Core Features
- **FR1**: A change list covers what changed since `v0.13.40`. Tasks 48 to 51 have a row each: what changed that a doc could mention, and which current docs state it, contradict it or lack it. For Tasks 41 to 46 it cites the list in `d-implementation-plan.md` of Task 47, which has a row for each and was checked against the docs.
- **FR2**: What a current doc says about a subject in the change list agrees with the code.
- **FR3**: A change that a user or a contributor would act wrongly without knowing is described in the current doc that covers its subject; others are not added. One doc states a fact in full. The commands that take `--dry-run` are listed in `README.md`; `CLAUDE.md` says that most commands refuse the option, and what a new command must do to take it. `docs/ARCHITECTURE.md` gets no text about dry runs.
- **FR4**: Every function, file, command, option and config key that a current doc presents as existing exists and has the effect that the doc describes. One that answers "not yet implemented" does not exist, and leaves the lists. A doc may name something and say that it is gone, planned or without effect; it calls a feature planned only if a backlog entry asks for it.
- **FR5**: Every example of `dcfh` or `dcfhfix` in a current doc works with the tools built from this branch: it exits as expected and does what the doc says beside it. Examples of `dcfhfind` alone rest on the run in Task 47, since the one change that reaches the tool (see Baseline) does not touch what it finds or prints.
- **FR6**: `docs/README.md` states commit, date and scope of two checks: the last full one (`4d677099`, 2026-12-25), and that of the later changes, the names and the commands (`0f7970fa`, the date of this task). It names what the second one left out: the examples of `dcfhfind`, and whatever else could not be run.
- **FR7**: The text of the historical docs does not change.

### User Stories
- **As an** AI agent or contributor **I want** `CLAUDE.md` to say what a new command must do for `--dry-run` **so that** I do not find out from a failing run.
- **As a** user **I want** the docs to list only commands that work **so that** I do not plan around one that always fails.

## Non-Functional Requirements
### Performance (NFR1)
- None: docs only.

### Usability (NFR2)
- British spelling, short plain sentences.

### Maintainability (NFR3)
- `CLAUDE.md` has no more lines than now (473). No line numbers or line counts of source files in the docs.

### Security (NFR4)
- No private names, paths or hosts in new text.

### Reliability (NFR5)
- Links between the docs resolve.

## Constraints
- `BACKLOG.md` and `CHANGELOG.md` change only through `backlog-manager`
- No Go file changes; a fault found in one becomes a backlog entry, unless one has it already

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR1): the change list has a row for each of Tasks 48 to 51, and one that cites Task 47 for 41 to 46. A "none" gives its reason
- [ ] AC2 (FR2, FR3): each row points, for each doc it names, at the passage that was corrected, added or confirmed and the source or run that shows it, or says why nothing was added. `CLAUDE.md` says that a command refuses `--dry-run` until it is in `dryRunCommands`
- [ ] AC3 (FR4): each function, type and file named in a current doc is found in the code outside comments and tests. Each command and subcommand named is run once, in a throwaway repository and never in this checkout, which has a `.dcfh` of its own; each option and config key has a place where its value takes effect. Exceptions are listed with a reason. No current doc offers anything whose code answers "not yet implemented"
- [ ] AC4 (FR5): each example of `dcfh` or `dcfhfix`, pipelines from `dcfhfind` included, is run in a throwaway repository with the result that the doc states, or is listed with the reason why not. For AC3 and AC4, a command that needs an ssh server is listed, not run: it would write host keys outside the throwaway repository
- [ ] AC5 (FR6, NFR5): `docs/README.md` gives commit, date and scope of both checks, and both commits are on `main`; every relative link in a current doc resolves
- [ ] AC6 (FR7): the diff of the task touches the current docs, the two records and this task's directory (and the version file that CwF bumps), and nothing else
- [ ] AC7 (NFR3, NFR4): `CLAUDE.md` has at most 473 lines; the added lines hold nothing private

The checks start from the test cases and the lists of exceptions in `e-` and `f-` of Task 47. Its scripts were not kept, and whether to keep one is the owner's decision (`Seecr5YsOzctS3-CUFIX4A`), so this task keeps none either.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All requirements are met; g- has the cases.

## Lessons Learned
A criterion that has each command run finds more than one that has each name looked up.
