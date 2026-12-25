# Bring the docs up to date with the code - Requirements
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Bring the docs up to date with the code.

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
`Correct` over `Efficient`, about 3×: every statement, name and example in a current doc is checked, not only those the change list points at, because some errors are older than the baseline.

`Simple` over completeness: where a doc describes something that changes with most tasks (line numbers, line counts), the description goes rather than being refreshed.

## Baseline
- `35718304` (Task 17, 2026-06-10) is the last commit that checked all docs against the code. Later commits changed parts of `README.md`, `CLAUDE.md`, `docs/ARCHITECTURE.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md` and `docs/ssh-shell-mode.md`
- Since then 156 code, build and CI files changed in 30 task commits
- Seen so far, with the built tools and by search: `CLAUDE.md` names functions that do not exist and a recovery system that was deleted; the `dcfhfix` examples in `README.md` and `CLAUDE.md` use an old syntax; `docs/ARCHITECTURE.md` points at source lines that have moved and says that the Fix primitive is still to come; `cmd/dcfhfind/DESIGN.md` lists options that the tool does not have

## Which docs
The tags are those of `docs/README.md`.

| Tag | Files | What happens |
|---|---|---|
| Current | `README.md`, `CLAUDE.md`, `docs/README.md`, `docs/ARCHITECTURE.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md` (all but its record of finished work), `docs/ssh-shell-mode.md`, `cmd/dcfhfind/DESIGN.md`, `cmd/dcfhfix/DESIGN.md` | checked and corrected |
| Historical | `docs/architecture-v0.7.md`, `docs/design.md`, `docs/streaming-iterator-architecture.md`, `docs/changelog-old.md`, `docs/feasibility/*`, the record of finished work in `docs/ARCHITECTURE-IMPROVEMENTS.md`, `CHANGELOG.md`, `implementation-guide/` except this task's directory | text stays; what `docs/README.md` says about them is checked |

In `docs/ARCHITECTURE-IMPROVEMENTS.md` the line runs by passage, not by item. What an item says was done is historical. What it says is deferred, outstanding or still to come is current, also in items 4 and 11, which are only partly closed. An open item only has to be true of the code; it needs no backlog entry, since that doc is a list of candidates. An open item or observation that turns out to be finished is deleted, once what is left of it has its own statement and references to its number are corrected: git and `CHANGELOG.md` keep it.

Help texts and Go comments are not docs here. An error found in one becomes a backlog entry.

## Functional Requirements
### Core Features
- **FR1**: A change list covers every task commit since the baseline. For each it says what changed that a doc could mention, and which current docs mention it or should; "none" is an answer. It starts from the entries of `CHANGELOG.md`, and the changed files of each commit show whether an entry left something out.
- **FR2**: Every function, type, file, command, option, printf directive, starting point, field, config key and environment variable that a current doc presents as existing does exist. An option or command exists if it has the effect that the doc describes: one that is accepted and then does nothing, or answers "not yet implemented", does not. A name that a doc gives as removed, or as an example of something else, may stay.
- **FR3**: Every command example for `dcfh`, `dcfhfind` or `dcfhfix` in a current doc works with the built tool and uses only what is implemented. An example that passes file names from one command to another separates them with NUL and puts `./` in front of each, so that no name is read as another or as an option. It passes all names to as few `dcfhfix` runs as possible: one run per name rewrites the index each time, and backups made in the same second overwrite each other (`TVTZXyxCmPazvVJ_pr8mEg`), which the doc says. Examples that differ only in the filter or the field are cut to one of each shape.
- **FR4**: What a current doc says about behaviour agrees with the code, whatever the age of the statement.
- **FR5**: A change in the list that a user of the tools or a contributor needs to know is described in the current doc that covers its subject. Internal changes that no current doc covers are not added. Where `CLAUDE.md` and `docs/ARCHITECTURE.md` say the same thing, both are corrected in place; giving each fact one home is a separate decision for the owner (`OmPc7973SU9ZSXd4Rdog9g`).
- **FR6**: A current doc separates what exists from what is only planned. An option that is not implemented leaves the reference lists and examples; a doc calls a feature of the tools planned only if a backlog entry asks for it. The rest go into one backlog entry, where the owner keeps or drops them. A design sketch that matches no code goes. An implemented option that the reference list leaves out is added. The starting points `scan` and `scan-PID-TID` stay in the list with a note that current versions write no such files, and no example uses them.
- **FR7**: Current docs refer to code by file and name, not by line number, and do not give line counts of source files. `docs/README.md` promises "a specific file/line" for one doc; that goes too.
- **FR8**: The text of the historical docs does not change.
- **FR9**: `docs/README.md` gives every doc in its tables a tag. Its definition of Historical covers old records and studies too, and it claims a banner only for the docs that have one. It names the last `main` commit whose code the current docs were checked against, with the date; for this task that is `4d677099`, since no Go file changes.
- **FR10**: `CLAUDE.md` describes the review agents, the git hooks and the privacy check as they are, as the backlog entry `L2ishs89WDnnFwn_Nfn-Sw` asks. Text about work that is no longer in the code goes.

### User Stories
- **As a** user **I want** the examples in the README to work **so that** I can repair an index without reading the source.
- **As an** AI agent or contributor **I want** the names in `CLAUDE.md` to exist **so that** I do not search for, or build on, functions that are gone.

## Non-Functional Requirements
### Performance (NFR1)
- None: docs only.

### Usability (NFR2)
- British spelling, short plain sentences.

### Maintainability (NFR3)
- `CLAUDE.md` does not get longer than its 651 lines, since every session loads it. A statement about security that is still true is not dropped to get there.

### Security (NFR4)
- What the docs say about security controls (the linter rules, the reviewers, the hooks, ssh host keys and addresses) is right. No private names, paths or hosts in new text.

### Reliability (NFR5)
- Links between the docs resolve.

## Constraints
- `BACKLOG.md` and `CHANGELOG.md` change only through `backlog-manager`
- No Go file changes
- The backlog entry `L2ishs89WDnnFwn_Nfn-Sw` is retired with this task, once AC10 holds
- The open backlog entry for the Fix primitive (`TecwlB9cSMWOtfHO6xmmjw`) describes work that Task 28 finished. The docs stop pointing at it as open work; whether it is retired is put to the owner at the end

## Decomposition Check
As in a-: one signal (independence), no subtasks.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes, but they share the change list

## Acceptance Criteria
- [ ] AC1 (FR1): each of the 30 task commits has a row in the change list, with docs or "none"
- [ ] AC2 (FR2): for every name in the current docs there is a definition (functions, types), a place where it takes effect, not only where it is read (commands, options, directives, starting points, fields, config keys, environment variables), or a file, outside comments and tests; or the name is on a list of exceptions with a reason each
- [ ] AC3 (FR3): each example is run against a throwaway repository whose entries it matches, and does what the doc says. One that cannot be run there (reflinks, a terminal, an ssh host) is listed with the reason and the source that was checked instead. An example that passes file names on is also run with names that hold a space, a quote and a newline and with a top-level name that is an option (`--backup=false`), touches only the entries it should, and can be undone with `fixes pop`
- [ ] AC4 (FR4, FR5): each current doc has been read as a whole against the code, with one line per top-level section in the record: correct, corrected or removed, and the source checked. Statements with always, never, only or must, and figures, come first. A statement about a security control has its own line with the config or source that confirms it. Each row of the change list that names a doc points at the corrected or confirmed passage
- [ ] AC5 (FR6): in both `DESIGN.md` files, every reference table (options, printf directives, starting points, header and entry fields) lists exactly what the tool implements. In all current docs, work described as planned is not yet in the code, and a planned feature of the tools has a backlog entry
- [ ] AC6 (FR7): no line reference (`file:123`, a bare `:123`) and no line count of a source file in the current text
- [ ] AC7 (FR8): the diff of the task shows no change to a historical doc, except `CHANGELOG.md` through its tool. `docs/ARCHITECTURE-IMPROVEMENTS.md` is judged by passage
- [ ] AC8 (NFR3, NFR5): `CLAUDE.md` has at most 651 lines; every relative link in a current doc resolves
- [ ] AC9 (NFR4): the security lines of the AC4 record are complete; the added lines hold no private name, home path or host
- [ ] AC10 (FR10): `CLAUDE.md` has the current `dcfhfix` syntax, the six changeset reviewers and six plan reviewers, the CwF part of `pre-commit`, the `commit-msg` and `post-checkout` hooks, and the privacy check
- [ ] AC11 (FR9): every row in `docs/README.md` has a tag that fits its definition, and the commit named is on `main`

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All acceptance criteria hold; g- has the test case of each.

## Lessons Learned
Asking that examples run, not only that names exist, found most of the faults.
