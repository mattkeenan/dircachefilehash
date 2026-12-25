# Bring the docs up to date with the code - Testing Execution
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status to "Testing" when in progress, "Finished" when all pass

## Test Results

### Functional Tests
| Test ID | Test Case | Actual | Status |
|---------|-----------|--------|--------|
| TC-1 | Change list | 30 commits, 30 rows, no row without an answer | PASS |
| TC-2 | Names | what `checknames.py` still prints is in the exceptions of f-; options, fields and directives compared in TC-7 | PASS |
| TC-3 | Plain examples | `examples.sh`: 52 checks, no failure. Not run: the list in f- | PASS |
| TC-4 | Examples that pass names on | names with a space, a quote, a newline, a leading dash, and `--backup=false`: only the matching entries changed; after `fixes pop` the index had the same bytes | PASS |
| TC-5 | Warnings about `dcfhfix` | as the doc says, see below | PASS |
| TC-6 | Reading record | each heading has a line; items 1–12 of `ARCHITECTURE-IMPROVEMENTS.md` stand by number. Change list against passages: below | PASS |
| TC-7 | Reference tables | `dcfhfix` options: same sets. `dcfhfind`: `--fix` and `--maxdepth` are in the code only, on purpose (`1V1eycSTpAESDEnTJFhp8Q`); directives: same sets | PASS |
| TC-8 | Text rules | links resolve; line references and counts only in the record of finished work; `CLAUDE.md` has 473 lines | PASS |
| TC-9 | Scope | eight docs, `BACKLOG.md` and this directory; no Go file, no historical doc. In the record of finished work only item 8's reference changed | PASS |
| TC-10 | `CLAUDE.md`, `docs/README.md` | 6 + 6 reviewers, hooks and lint rules agree; each row has a tag; `4d677099` is on `main` | PASS |

TC-5 in detail (`facts7.sh`):
- `header edit flags 3`: `status` and `dcfhfind` cannot load the index; `fixes pop` restores it. A full `update` writes a new one
- `entry edit hash`: the entry is gone; `fixes pop` brings it back
- Two edits in one second: `fixes pop` undoes the second only, and there is no backup of the state before the first
- An edit with a backup, then one with `--backup=false`: `fixes pop` undoes both

TC-6, passages for the rows of the change list that name a doc:

| Task | Passage |
|---|---|
| 18 | `README.md`: Features, dedupe, tree viewer (confirmed) |
| 23 | `CLAUDE.md`: Main Index Integrity; `ARCHITECTURE.md`: metaphors 1 and 7, `io_seam.go` |
| 24 | `CLAUDE.md`: Binary entry; `ARCHITECTURE.md`: `pkg/format/` |
| 26 | `ARCHITECTURE.md`: row of `pkg/repo.go` |
| 28 | `README.md`, `CLAUDE.md`, both `DESIGN.md`: `dcfhfix`; `ARCHITECTURE.md`: `fix_*.go`, §4; `ARCHITECTURE-IMPROVEMENTS.md`: verbs, items 4 and 11 |
| 30 | `CLAUDE.md`: Interrupts |
| 32 | `README.md`, `CLAUDE.md`: `diff`; `ARCHITECTURE.md`: `diff.go`, metaphors 2, 5 and 8; `ARCHITECTURE-IMPROVEMENTS.md`: `DiffRefs` |
| 34 | `CLAUDE.md`: Main & Cache Indices, constraint 3; `ARCHITECTURE.md`: metaphors 3, 5 and 7 |
| 35, 38 | `CLAUDE.md`: Security Review 2 and 3 |
| 36 | `CLAUDE.md`: Dependencies; `README.md`: From source |
| 37 | `ssh-shell-mode.md`: Host and user names; `CLAUDE.md`: Git hooks (`vulncheck`) |
| 39 | `CLAUDE.md`: Static analysis (no version named, since `ci.yml` has it) |
| 40 | `ARCHITECTURE.md`: metaphor 4; `CLAUDE.md`: Bounded memory |
| 41 | `README.md`: Contributing; `CLAUDE.md`: Git hooks |
| 42 | `CLAUDE.md`: Data Flow; `ARCHITECTURE.md`: metaphor 8 |
| 43, 44 | `CLAUDE.md`: Unreadable files; `ARCHITECTURE.md`: metaphor 8; `ssh-shell-mode.md`: Limitations |
| 45 | `CLAUDE.md`: constraint 1; `ARCHITECTURE.md`: `temp_index_writer.go` |
| 46 | `README.md`, `CLAUDE.md`: `update` |

### Non-Functional Tests
- **Security**: each statement about a control has a line in f-. `ssh -G`: the alias gets its own `ControlPath` before a `Host *` block and the shared one after it; `-o ControlPath=none` leaves none. The privacy check is clean
- **Reliability**: `make test` passes

### Size against plan
- **Expected size**: 550 (d-)
- **Measured size**: 467 production edit-lines (f-, 4d67709..c1fd1b9)
- **Outcome**: within

## Test Failures
None in the docs. In this phase the last finding of f- was fixed: `cmd/dcfhfind/DESIGN.md` names `--not` as well, and local time as the default zone. Both tried (`facts6.sh`).

## Coverage Report
Every acceptance criterion has a test case. No code changed.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-10 pass.

## Lessons Learned
A check needs a case in which it would fail: a umask of 077 hid the effect of a mode edit.
