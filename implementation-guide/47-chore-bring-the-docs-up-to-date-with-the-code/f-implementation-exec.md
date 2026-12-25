# Bring the docs up to date with the code - Implementation Execution
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Step Results" for each step
- [x] Document any deviations from plan

## Step Results

### Steps 1–7: the eight docs
- **Actual**: all corrected as planned; see the reading record below. `CLAUDE.md` went from 651 to 473 lines.
- **Deviations**:
  - Paths of `update`: the plan said "relative to the repository". On the command line, relative paths are read from the current directory (`pathsFromCwd` in `cmd/dcfh`), and from the root of the remote tree for an ssh repository. `README.md` and `CLAUDE.md` say that.
  - `CLAUDE.md`: the section "Command Separation" is deleted; it repeated "CLI Usage".
  - `ARCHITECTURE-IMPROVEMENTS.md`: with item 12 gone and stages 3 and 4 found in the code, items 4 and 11 are resolved and their headings say so.
  - `cmd/dcfhfind/DESIGN.md` warns that `--printf` can change file names, and that `--print` and `--ls` write control characters as they are.

### Step 8: Validation
- `checknames.py`: each name it still prints is in the list of exceptions.
- `examples.sh`: 52 checks, no failure. The names with a space, a quote, a newline, a leading dash and `--backup=false` were each handled as one name, and `fixes pop` gave back the same bytes.
- New fault: `dcfhfind --printf` replaces directives inside file names (`lSYee-8UnLl7oj6nEXJPJw`).

### Fixes after the first review
- All 22 findings applied. The behaviours that the reviewers had read from the code were tried first (`facts4.sh`), and all were as reported.
- Changed: security notes, order of actions and `--tz`, and the implicit "and" in `cmd/dcfhfind/DESIGN.md`; lost entries of damaged indices, split `xargs` runs and `-v` in `cmd/dcfhfix/DESIGN.md`; leftover `main-{ts}.idx` in `ARCHITECTURE.md`; repeated passages, the rule on stuck workers, constraint 1 and spelling in `CLAUDE.md`; `ARCHITECTURE-IMPROVEMENTS.md` presented as a record.
- New faults: `tw79jSmDuZd7503NCT1riw` (High: `dcfhfix` drops unreadable entries of a damaged index), `eDq8U0TCi1_S3TGV2lYOLQ` (`dcfhfind` exits with 0). `1ERkPANfC0ifZkHn9H5A7Q` extended.

### Fixes after the second review
- 7 findings, three subjects, all applied: restoring by `mv` instead of by copying; the zone goes into the date when `--and` is needed (`facts5.sh`); the introduction of `ARCHITECTURE-IMPROVEMENTS.md`. Security and privacy had none.

## Reading Record (AC4)
One line per top-level section. "Tried" means that the built tool was run.

### `README.md`
| Section | Result | Source |
|---|---|---|
| Introduction | corrected: hash algorithms | `pkg/hash.go`, `pkg/config.go` |
| Features | correct | `cmd/dcfh/dupes.go`, `pkg/treeview.go` |
| The tools | corrected: `dcfhfix` | `pkg/fix_run.go` |
| Installation | correct | `go.mod`, `Makefile`, `.goreleaser.yaml` |
| Quick start | correct | tried |
| `dcfh` commands | corrected: `update`, `diff`, help forms | tried; `cmd/dcfh/update.go` |
| `dcfhfind` | correct | tried |
| `dcfhfix` | corrected: old syntax | tried |
| Global options | corrected: `--debug`, strict symlink modes | tried; `cmd/dcfh/root.go` |
| Documentation | correct | links resolve |
| Contributing | correct | `.githooks/pre-commit`, `.github/workflows/ci.yml` |
| License | correct | `LICENSE` |

### `CLAUDE.md`
| Section | Result | Source |
|---|---|---|
| Project Overview | corrected: default hash | `pkg/config.go` |
| CRITICAL REMINDER: STATUS COMMAND HASHES FILES | correct | `pkg/status.go` |
| Notification | correct | instruction of the owner |
| Running dcfh Commands | correct | tried |
| Commands | corrected: `update` paths, `diff`, options, `dcfhfind` and `dcfhfix`, help forms; "Command Separation" removed | tried |
| Security Review | corrected, see the security statements | below |
| Architecture | corrected: layers, names, locking, file format, interrupts, unreadable files; "Hash Worker Synchronization" removed | `pkg/`, `pkg/format/` |
| Critical Reasoning Patterns for AI Development | correct; `writeSkiplistWithVectorIO` is marked as deleted | `pkg/format/header.go` |
| Development Notes | corrected: trunk, dependencies, goroutine rules, constraints; "Recent Development Work" removed | `go.mod`, `pkg/hash_pool.go`, `pkg/fix_*.go` |

### `docs/README.md`
| Section | Result | Source |
|---|---|---|
| Introduction | corrected: definition of Historical, banners, last check | the banners in `docs/` |
| Architecture & design | corrected: two rows | the docs named |
| Reference | corrected: tags; the two `DESIGN.md` are rows now | the docs named |

### `docs/ARCHITECTURE.md`
| Section | Result | Source |
|---|---|---|
| §1 What dcfh is | correct | `pkg/status.go`, `pkg/update.go` |
| §2 Layered architecture | corrected: rows and roles | the files named |
| §3 System metaphors | corrected: 1–8 | `pkg/index_loading.go`, `pkg/diff.go`, `pkg/pipeline_*.go`, `pkg/index.go`, `pkg/status.go`, `pkg/update.go`, `pkg/reorder_buffer.go` |
| §4 Repo, Walker, Hasher | corrected: `repoCore`, `wireRepo`, `Fix` | `pkg/repo_local.go`, `pkg/repo_wire.go`, `cmd/dcfhfix/main.go` |
| §5 Pointers to deeper docs | corrected; `ssh-shell-mode.md` added | the docs named |

### `docs/ARCHITECTURE-IMPROVEMENTS.md`
| Section | Result | Source |
|---|---|---|
| Introduction | corrected: all items are resolved | the items |
| System metaphor | corrected: `Index`, `DiffRefs`, `Fix`, "colocated" | `pkg/index_value.go`, `cmd/dcfh/diff.go` |
| 1–3, 5–7, 9, 10 | record, unchanged | – |
| 4 `recovery.go` | corrected: the write path exists | `pkg/fix_recovery.go` |
| 8 `PathEntryIterator` | reference to a deleted passage removed | – |
| 11 `DirectoryCache` | corrected: stages 3 and 4 and `Fix` exist | `pkg/index_value.go`, `pkg/diff.go`, `pkg/repo_local.go` |
| 12 No `Repo.Fix` primitive | removed | `pkg/repo.go` |
| Broader observations | two finished ones removed | `CLAUDE.md`, `docs/README.md` |

### `docs/ssh-shell-mode.md`
| Section | Result | Source |
|---|---|---|
| Introduction | correct | `pkg/wire_client_shell.go` |
| When to choose it | correct | `pkg/repo.go` |
| Remote requirements | correct | `buildFindPipeline`, `hashToolForAlgo` |
| Invoker recommendations | corrected: alias instead of `Host *` | tried with `ssh -G` |
| Limitations | corrected: `--remote-cache`, ignore file | `pkg/wire_client_shell.go` |
| Host and user names | correct | `sshNameRE` in `pkg/repo.go` |
| Host-key TOFU | corrected: shared connections | `pkg/ssh_auth.go` |
| Verifying | corrected: `ControlPath=none` | tried with `ssh -G` |

### `cmd/dcfhfind/DESIGN.md`
| Section | Result | Source |
|---|---|---|
| Overview, Design Philosophy | corrected: default starting point, what is searched | `cmd/dcfhfind/main.go` |
| Starting Points Specification | corrected: note on `scan` | `pkg/filter_run.go` |
| Expression Types | corrected: exactly what exists | `cmd/dcfhfind/main.go`, `pkg/filter.go`, `pkg/flat_filter.go` |
| Printf Format Specification | corrected: exactly what exists, with a warning | `pkg/filter.go`; tried |
| Enhanced --ls Format | corrected: numeric owners, link count | tried |
| Usage Examples | corrected | tried |
| Implementation | sketches replaced by the files | `pkg/filter.go`, `pkg/filter_run.go` |
| Security Considerations | corrected | tried with three damaged files; `pkg/filter.go` |
| Planned Features, Plugin Architecture, Package Dependencies | removed (`1V1eycSTpAESDEnTJFhp8Q`) | – |

### `cmd/dcfhfix/DESIGN.md`
| Section | Result | Source |
|---|---|---|
| Overview | corrected | `pkg/fix_run.go` |
| Command Structure | corrected: fields, options, warnings, limits of the backup stack | `pkg/fix_*.go`; tried |
| Integration with dcfhfind | corrected: one run for all names, NUL and `./` | tried |
| Design Considerations | corrected: skipped paths, limits of the validation | tried |
| Future Enhancements | removed (`1V1eycSTpAESDEnTJFhp8Q`) | – |

### Security statements
| Statement | Source |
|---|---|
| gosec runs inside golangci-lint, in `make lint`, `pre-commit` and CI | `.golangci.yml`, `Makefile`, `.githooks/pre-commit`, `ci.yml` |
| Excluded rules are G103, G401, G505; tests are excluded; issue caps are lifted | `.golangci.yml` |
| G115 and G304 are active, with a reason at each exception; G703 in `recovery.go` and `snapshot.go` | `.golangci.yml`, `nolint` comments in `pkg/` |
| The path of a hash request is confined to the root | `resolveRel` and `hasPathPrefix` in `pkg/wire_handler.go` |
| Six changeset and six plan reviewers; security, best-practice and privacy at testing | `.claude/agents/`, `cwf-testing-exec` |
| `pre-commit`: CWF part, repairs, checks; `commit-msg`: privacy; `post-checkout`: task stack | `.githooks/` and its `.d` directories |
| Names in ssh addresses | `sshNameRE` in `pkg/repo.go` |
| dcfh has its own `known_hosts`, and a changed key fails | `pkg/ssh_auth.go` (`accept-new`) |
| dcfh sets no `ControlPath`; an open connection is reused without a key check | `pkg/ssh_auth.go`; ssh_config(5) |
| Shell mode refuses names with a newline and quotes the others | `parseFindOutput`, `shellQuote` in `pkg/wire_client_shell.go` |
| `dcfhfind` skips a malformed index file with a warning and exits with 0 | `RunFilter` in `pkg/filter_run.go`; tried: changed bytes, cut short, junk |
| `dcfhfind` writes file names as they are | `pkg/filter.go` |
| On a damaged index, `dcfhfix` drops what it cannot read | `pkg/fix_entry_workflow.go`; tried |
| Values given to `dcfhfix` are checked for form only; `header edit` can break an index | tried |

## Exceptions
Names that `checknames.py` does not find, and why they stay:
- `dcfh_`, `fix_`, `-reviewer-changeset.md`: parts of a name with a wildcard
- `src/main.go`, `--flag`: examples
- `hooksPath`, `--show-toplevel`, `ControlPath`, `SSH_AUTH_SOCK`: of git and ssh
- `writeSkiplistWithVectorIO` in `CLAUDE.md`: given as deleted
- `ARCHITECTURE-IMPROVEMENTS.md`: names, line references and line counts in the record of finished work

Examples that were not run:
- `--interactive-tree`: needs a terminal; `pkg/treeview.go`, `cmd/dcfh/internal/tui`
- `dupes --fs-dedupe`: needs a filesystem with reflinks; `pkg/fsdedupe/`
- `ssh+shell://` and the check under "Verifying": need an ssh host; `pkg/wire_client_shell.go`, options tried with `ssh -G`
- `dpkg -i`, `rpm -i`: install packages; `.goreleaser.yaml`

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met
- [x] All requirements from b-requirements-plan.md addressed (if applicable)
- [x] All design guidance in c-design-plan.md followed (if applicable): no c- in a chore
- [x] No planned work deferred without user approval
- [x] If work deferred: Follow-up task created and linked: none deferred; faults in code are backlog entries

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Eight docs corrected, no Go file changed.

## Lessons Learned
Warnings about faults are hard to word exactly. Giving the safe form is shorter and holds longer.
