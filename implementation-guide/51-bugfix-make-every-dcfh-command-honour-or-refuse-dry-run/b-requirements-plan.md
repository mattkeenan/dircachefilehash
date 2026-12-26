# Make every dcfh command honour or refuse --dry-run - Requirements
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Make every dcfh command honour or refuse --dry-run.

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
`Simple` over `Useful`, by a little: a command without a dry run refuses the option instead of showing a preview. A preview of `init`, `config` or `snapshot create` would say little more than the command line does.

`Simple` over `Efficient` for the user: commands that only read refuse it too. One rule, "the option works or it is an error", needs no list of what counts as reading. `status` and `diff` show why: they look like readers and write `cache.idx`. The rule holds for a command, not for each way to call it: plain `dupes` takes the option without needing it, because `dupes --fs-dedupe` honours it.

## Baseline
Tried on 2026-12-26 with the tool of `main`, each command with the option in front and at the end, comparing all files before and after:
- `init`, `init --external`, `config <key> <value>` and `snapshot create` write, report success and exit 0
- `status` and `diff` write `cache.idx`; that is how they work, and no help text says that a dry run would differ
- `update`, `dupes --fs-dedupe`, `snapshot forget` and `snapshot remove` honour the option
- `dupes` without `--fs-dedupe`, `config` without a value, `snapshot list`, `snapshot status`, `subrepo find`, a bare `subrepo` (the same as `subrepo find`), `completion`, `version` and `remote` ignore it and change nothing here
- `subrepo add` always fails: "not yet implemented"
- after a `--print` or `--ignore` marker, the option is an error already, as every global option is
- `help`, `--help`, `--version` and a bare `dcfh snapshot` print text only

## Functional Requirements
### Core Features
- **FR1**: `update`, `dupes`, `snapshot forget` and `snapshot remove` take `--dry-run` as they do now.
- **FR2**: Every other command, but for what FR5 names, fails when `--dry-run` is true, in front of the command's name or after it. It changes no file, prints nothing to stdout and exits with 1. That includes the `version` command, a bare `config` and a bare `subrepo`. `--dry-run=false` is the same as no option.
- **FR3**: The error names the command and the option, and says which commands take it.
- **FR4**: A command that is added without a word about `--dry-run` refuses it.
- **FR5**: These work with the option, as now: `help`, `--help` for any command, `--version`, `dcfh` and `dcfh snapshot` without a subcommand, and the requests by which a shell completes a line.
- **FR6**: The help text of the option and `README.md` say that only some commands take it, and which.

### User Stories
- **As a** user **I want** a command that cannot do a dry run to say so **so that** I do not change something by trying it out.

## Non-Functional Requirements
### Performance (NFR1)
- None.

### Usability (NFR2)
- None.

### Maintainability (NFR3)
- None beyond FR4.

### Security (NFR4)
- The error repeats no argument and no value of an option. The command's name in it comes from the tool's own list.

### Reliability (NFR5)
- The refusal comes before a repository is looked for or opened.

## Constraints
- Without the option, `status` and `diff` go on hashing files and writing `cache.idx`
- `[snapshot] dry_run` in the config is for `snapshot forget` alone, and stays so
- The program on the other side of an ssh connection is started as `dcfh remote <root>`, without the option, so its refusal affects no scan
- After a `--print` or `--ignore` marker the option stays an error, with the text that it has now
- The library is not touched: the option belongs to the command line
- The backlog has this work as `RzCLN7JdbLWjIDqYITr0vA`; the entry is retired with this task

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [ ] AC1 (FR2, FR3, NFR5): with the built tool, each command but those of FR1 and FR5, with valid arguments and the option in front and at the end, gives the error of FR3 on stderr, exit 1 and nothing on stdout. No file changes. The same error comes outside a repository and with a `--meta-dir` that does not exist. The commands are compared with those of the tool, so that a new one without a case fails the test
- [ ] AC2 (FR1): `update`, `snapshot forget` and `snapshot remove` with the option succeed and change no file, where the same call without it does change one. `dupes --fs-dedupe` hands the option to the step that dedupes
- [ ] AC3 (FR4): a command made up in the test, which says nothing about the option, refuses it, for both ways in which commands read their options
- [ ] AC4 (FR5): with the option in front and at the end, `help init`, `init --help`, `status --help`, `--version` and a bare `snapshot` exit with 0 and print what they do without it. A completion request for `--dry-run upd` offers `update`
- [ ] AC5 (FR6): `dcfh --help` and `README.md` say so
- [ ] AC6: without the option every command does what it did, and the whole test suite passes with no present test changed
- [ ] AC7 (FR2): `status --dry-run=false` works

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All acceptance criteria hold; g- has the test for each.

## Lessons Learned
Start from what each command does today with the option, tried on the built tool.
