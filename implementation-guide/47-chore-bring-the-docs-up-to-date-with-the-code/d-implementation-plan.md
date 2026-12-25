# Bring the docs up to date with the code - Implementation Plan
**Task**: 47 (chore)

## Task Reference
- **Tracker ID**: internal-47
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/47-bring-the-docs-up-to-date-with-the-code
- **Template Version**: 2.2

## Goal
Implement Bring the docs up to date with the code following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends `Efficient` (time to check every statement, not only the changed subjects) for `Correct`, about 3×. Buys `Simple` by deleting what goes out of date with most tasks and what was only ever a sketch.
- **Expected size**: 550
- **Existing code (from a-)**: none touched; docs only. The two `DESIGN.md` files under `cmd/` count as production lines, hence the figure above.

## Workflow
Fact from the code or the built tool → edit → check by script → read the whole doc once more against the code

## Files to Modify
### Primary Changes
- `README.md` - `dcfhfix` examples, hash algorithms, `diff` and help rows, global options
- `CLAUDE.md` - names, security section, layer list, constraints, branch rules, "Recent Development Work"
- `docs/README.md` - tags, definitions, last checked commit
- `docs/ARCHITECTURE.md` - line references out, layers, index file types, metaphors 2, 3, 5, 6 and 7, §4 (`wireRepo`, `Repo.Fix`)
- `docs/ARCHITECTURE-IMPROVEMENTS.md` - `Fix` and `DiffRefs` rows, item 12, open text of items 4 and 11, finished observations
- `docs/ssh-shell-mode.md` - `--remote-cache`, name of the ignore file
- `cmd/dcfhfind/DESIGN.md` - reference lists cut to what exists, sketches out
- `cmd/dcfhfix/DESIGN.md` - examples, JSON edits, editable fields, order of the backup stack

### Supporting Changes
- `BACKLOG.md` through `backlog-manager` - faults found in code, help texts and comments. In so far: `1ERkPANfC0ifZkHn9H5A7Q`, `d11ORcBnUKr-i0RX5Ou5-A`, `w2_W0Hb2KSJsCycedrlB4g`, `6f42lfcZMAqaxF9tpY8UbA`, `Seecr5YsOzctS3-CUFIX4A`, `5qZX3O8MfIiFTYjstO8gYw`. Planned features that go out of the docs are already in `1V1eycSTpAESDEnTJFhp8Q`

## Change List
Tasks 18–46 since `35718304`. "Docs" names the current docs that cover the subject or should; the step that deals with it follows in brackets.

| Commit | Task | What changed that a doc could mention | Docs |
|---|---|---|---|
| `cb587c0e` | 18 | dedupe and tree viewer described | `README.md` (1) |
| `57147351` | 19 | CI repaired; replaced by 41 | none |
| `32cb4d1d` | 20 | which files count for the review cap | none |
| `5fd7759a` | 21 | tests only | none |
| `499cceb4` | 22 | CwF v1.1.189; replaced by 35 | none |
| `52c8efe8` | 23 | a cancelled update no longer replaces `main.idx`; a failed rename keeps the new file and warns; `pkg/io_seam.go` | `CLAUDE.md` (2), `ARCHITECTURE.md` (3) |
| `7482c34f` | 24 | entry methods in `pkg/format/entry.go` | `CLAUDE.md` (2), `ARCHITECTURE.md` (3) |
| `70701bb8` | 25 | a changelog heading | none |
| `28d452b9` | 26 | runnable `Repo` examples in `pkg/` | `ARCHITECTURE.md` (3) |
| `e3d36ccf` | 27 | tests only | none |
| `61554dc3` | 28 | `Repo.Fix`, `RunFix`, `pkg/fix_*.go`; `.pre-fix-<UTC>` file, `--edit-in-place`; rebuild from several indices, library only | all but `ssh-shell-mode.md` (1–4, 6) |
| `77709bb5` | 29 | CwF v1.1.201; replaced by 35 | none |
| `de61a821` | 30 | first Ctrl-C stops cleanly, second one stops at once | `CLAUDE.md` (2) |
| `9c1797c4` | 31 | sizes printed with kB | none |
| `ea18ad68` | 32 | `status` runs on the diff engine; `filesystem` selector; `diff` takes filters, ranges and no arguments; `snapshot status --vs`; mapped indices held until `Close` | `README.md` (1), `CLAUDE.md` (2), `ARCHITECTURE.md` (3), `ARCHITECTURE-IMPROVEMENTS.md` (4) |
| `7239e590` | 33 | a measurement | none |
| `403f12ef` | 34 | `main.idx` is streamed in order, without a skiplist; `--meta-dir` works for every command; index files are only ever replaced by rename | `CLAUDE.md` (2), `ARCHITECTURE.md` (3) |
| `34c59d4f` | 35 | CwF v2.0.328: six reviewers, more hooks | `CLAUDE.md` (2) |
| `1f39fb38` | 36 | Go 1.27.5, x/net v0.64.0 | `CLAUDE.md` (2), `README.md` (1) |
| `c43a6857` | 37 | which names an ssh address may hold; `govulncheck` in the checks | `ssh-shell-mode.md` (5), `CLAUDE.md` (2) |
| `100fc6a5` | 38 | history rewritten | none |
| `184c01a6` | 38 | privacy check at commit | `CLAUDE.md` (2) |
| `9306db33` | 39 | golangci-lint 2.15.0 | `CLAUDE.md` (2) |
| `a4c2afba` | 40 | at most 65,536 entries on their way through a pipeline; an interrupted `status` is an error | `ARCHITECTURE.md` (3), `CLAUDE.md` (2) |
| `532bdad7` | 41 | make targets for the checks; CI and `pre-commit` use them | `README.md` (1), `CLAUDE.md` (2) |
| `5fb7750a` | 42 | the comparison uses `main.idx` alone, the cache only supplies hashes; `update <path>` scans only the path | `CLAUDE.md` (2), `ARCHITECTURE.md` (3) |
| `03552ad8` | 43 | what cannot be read keeps its entry, with a warning | `CLAUDE.md` (2), `ARCHITECTURE.md` (3), `ssh-shell-mode.md` (5) |
| `17ba155a` | 44 | a file that cannot be hashed keeps its entry, with a warning | `CLAUDE.md` (2), `ARCHITECTURE.md` (3), `ssh-shell-mode.md` (5) |
| `b802443f` | 45 | a path that is too long fails the command; `WriteIoVecBatch` gone, `WriteSerialised` is the write path | `CLAUDE.md` (2), `ARCHITECTURE.md` (3) |
| `4d677099` | 46 | paths of `update` are relative to the repository, and one that names nothing is an error | `README.md` (1), `CLAUDE.md` (2) |

## Implementation Steps
Each step ends with one line per top-level section in the AC4 record in f-, and one line per statement about a security control.

### Step 1: `README.md`
- [ ] Hash: SHA-256 by default, SHA-1 and SHA-512 by choice
- [ ] `dcfhfix`: shows and edits entries, removes them, undoes its changes; no "full-scan repair" and no header repair, which does not work (`w2_W0Hb2KSJsCycedrlB4g`). Examples: `header show`, `entry show`, one removal fed by `dcfhfind`, `fixes pop`; say that the original stays beside the index as `.pre-fix-<UTC>`
- [ ] `diff` row: no arguments, `<left>..<right>`, two references. `update` row: paths relative to the repository
- [ ] Help: `dcfh <command> --help` or `dcfh help <command>`. The form `dcfh <command> help` works only for `snapshot`; `dcfh update help` takes `help` as a path
- [ ] Global options: add `-D`, `--debug` and the strict symlink modes. Not `--index-lock-timeout`, which has no effect

### Step 2: `CLAUDE.md`
- [ ] Commands: help forms, `dcfhfix` syntax and examples, `update` paths, symlink modes
- [ ] Security Review: linter version and rules checked against `.golangci.yml`; the six changeset and six plan reviewers; `pre-commit` (CwF part, then the four checks), `commit-msg`, `post-checkout`; the privacy check
- [ ] Layers: correct or drop wrong names, and add one line that names `pkg/format/` and the wire layer and points at `docs/ARCHITECTURE.md` §2 for the rest. The other new files are not added here. Drop `RelativePathModern`, `validateLayout`, `TempContext`, `WriteSkiplistWithVectorIO`, `WriteMainIndexWithVectorIO`, `options.go`
- [ ] Ignore file is `.dcfh/ignore`. Default hash SHA-256; the footer claim (the checksum is in the header)
- [ ] Update and status: comparison with `main.idx` alone, unreadable places, cancelled runs, the two-stage Ctrl-C
- [ ] Delete "Hash Worker Synchronization" and "Hash Worker Live Lock Fix": they describe `algorithmHashManager`, which has no caller outside tests. The comments in `pkg/hash_pool.go` describe what the pipelines use. Check the bullets under "Goroutine Synchronization Errors" against that file
- [ ] "Critical Constraints": check each one and keep them general. An existing index is only ever replaced by rename; only a missing `main.idx` is created in place (`createEmptyIndex` in `pkg/index.go`). Entries are written through `TempIndexWriter`, except that `dcfhfix header edit` (`writeHeaderAndEntries` in `pkg/fix_header.go`) and `fixes pop` (`restoreByRename` in `pkg/fix_backup.go`) copy existing bytes with plain writes. The exceptions are named here only; "I/O Design and File Access Patterns" gets its wrong names corrected
- [ ] "Memory Protection and Locking Mechanism": it says that the write side of the lock is unused and then that `Cleanup()` uses it; say the second only
- [ ] "Branch Management and AI Tools": the owner decided on 2026-06-09 that `main` is the trunk, that it carries the CwF files, and that `local-*` branches are retired. Correct the section to that; what it says about commit messages stays
- [ ] `--index-lock-timeout`: accepted and stored, and nothing reads it; say so where the text says "rarely fire"
- [ ] "Recent Development Work": delete sections about deleted code (recovery commands) and finished work; keep what is still a rule elsewhere
- [ ] At most 651 lines

### Step 3: `docs/ARCHITECTURE.md`
- [ ] Replace each line reference by file and name; drop line counts
- [ ] Layer tables, one row per subsystem: `pkg/format/`; `fix_*.go`; `scan_types.go`, `scan_symlinks.go` and `scan_context.go`; `iterator_sorted_refs.go` in the iterator row; `index_value.go`, `repo_wire.go`, `io_seam.go`, `treeview.go`. Roles of `scan.go` (the walk only), `status.go`, `update.go`, `dupes.go`, `recovery.go`. The row of `algorithm_hash_manager.go` goes
- [ ] `.dcfhignore` → `.dcfh/ignore`; drop "CLAUDE.md's older five-layer description does not name it"
- [ ] Index file types: names of the temp files as the code makes them; the heading matches the number of rows
- [ ] Metaphor 2: `hwangLin` is called by the two pipelines and `Diff`; `dupes` does not use it. Metaphor 3: `update` and `status` stream a sorted `main.idx`. Metaphor 5: `loadIndexShared` returns `*Index`, and pages behind the cursor are dropped. Metaphor 6: the lock contradiction, as in Step 2. Metaphor 7: names of the temp files, and the exception to "via `TempIndexWriter`"
- [ ] §4: `localRepo` and `wireRepo` share `repoCore`; `Repo.Fix` exists; the "future colocated wrapper" goes, as no backlog entry asked for it (now in `1V1eycSTpAESDEnTJFhp8Q`). §5: descriptions of the two `DESIGN.md`

### Step 4: `docs/ARCHITECTURE-IMPROVEMENTS.md`
- [ ] Verb table: `DiffRefs` is `dcfh diff`, `Fix` is `dcfhfix`
- [ ] Delete item 12. Before that, check what is left of it: `dcfhfix` works on the local `.dcfh`, also for an ssh repository, so nothing is
- [ ] Item 4 note and item 11, third outstanding bullet: the write path exists (Task 28.3), library only. Correct the references to item 12
- [ ] Stage 4: check against the `Index` type in `pkg/index_value.go`
- [ ] Metaphor text: "(Phase 3) colocated" goes
- [ ] Observations: the first goes once `CLAUDE.md` names the wire layer, the second ("Doc sprawl") goes too. The third records finished work and stays. Finished items keep their text, except that item 8 no longer points at the deleted observation

### Step 5: `docs/ssh-shell-mode.md`
- [ ] Drop `--remote-cache`; say what `ssh://` does instead, from the code
- [ ] `.dcfhignore` → `.dcfh/ignore`
- [ ] Names in addresses: check against `sshNameRE` in `pkg/repo.go`
- [ ] Connection sharing and host keys: dcfh sets no `ControlPath` (`pkg/ssh_auth.go`), so with the `Host *` block that the doc recommends, a connection that is already open is used without a look at dcfh's `known_hosts`, and the other way round. Recommend a `Host` alias for the audited host with its own `ControlPath` instead, placed before any `Host *` block, since ssh takes the first value (tried with `ssh -G`), and give `ssh -G <alias>` as the check. The host-key section says that the separation holds only without a shared `ControlPath` (`6f42lfcZMAqaxF9tpY8UbA`). "If you already use this pattern for git" goes
- [ ] The alias is for dcfh only: `ssh <alias>` by hand opens the shared connection with the user's own `known_hosts`. The "Verifying" command therefore runs with `-o ControlPath=none`
- [ ] Hash cache on the remote: nothing requests it (`CacheModeLocal` has no user outside `pkg/wire_handler.go`), so the doc does not offer it

### Step 6: `cmd/dcfhfind/DESIGN.md`, `cmd/dcfhfix/DESIGN.md`
- [ ] `dcfhfind`: tests, actions, operators, global options, printf directives, `--ls` format and starting points as in `cmd/dcfhfind/main.go` and `pkg/filter.go`. `--fix` only prints what it would do, `--maxdepth` does nothing: neither stays in the lists. `scan` stays with its note
- [ ] `dcfhfind`: add `--min-size`, `--max-size`, `--start-date`, `--end-date`, `--tz`; `--tz` stands before the date tests, and options stand after the tests until `1ERkPANfC0ifZkHn9H5A7Q` is fixed
- [ ] `dcfhfind`: delete the Go sketches and "Package Dependencies"; one sentence names `pkg/filter.go` and `pkg/filter_run.go`. Drop "Planned Features", "Plugin Architecture" and the export line under security
- [ ] `dcfhfix`: index names `main`, `cache` or a path; no JSON edits. Editable entry fields: `ctime`, `mtime`, `mode`, `uid`, `gid`, `file_size`, `flag_is_deleted` (`ApplyFieldFix` in `pkg/fix_validated_entry.go`)
- [ ] `dcfhfix`, warnings (all tried): an edit of `dev`, `ino`, `hash` or `hash_type` removes the entry (`d11ORcBnUKr-i0RX5Ou5-A`). `header edit` can leave an index that no command loads, or one that is loaded without a checksum check, and cannot repair a damaged signature (`w2_W0Hb2KSJsCycedrlB4g`): one sentence, and no example edits the header. "Safety Features" and "Validation" no longer say that field values are validated before writing without this limit
- [ ] `dcfhfix`: one example per shape, in the form `dcfhfind main <test> --print0 | sed -z 's|^|./|' | xargs -0 -r dcfhfix main entry …`
- [ ] `dcfhfix`, "Backup Management", the only place with the limits of `fixes pop`: latest first; it puts back the whole index as it was before the newest edit that has a backup, so later updates, and edits with `--backup=false`, are lost too; of two edits in one second only the later backup is left; a failed run without a match adds a step of its own. The `.pre-fix-<UTC>` file is the second way back, except after `--force --edit-in-place`
- [ ] `dcfhfix`: paths that match nothing are skipped without a message if another one matches; if none does, the command fails. Drop "Future Enhancements"

### Step 7: `docs/README.md`
- [ ] The `ARCHITECTURE.md` row: "index file types" without a number
- [ ] A tag in every row of both tables; Historical covers old records and studies; a banner is claimed only for the docs that have one
- [ ] Last checked: `4d677099`, 2026-12-25
- [ ] "a specific file/line" → "the code concerned"

### Step 8: Validation
- [ ] `checknames.py` (scratch), changed to match a path with a directory exactly: each name it still prints has a reason in the list of exceptions. It is a first pass only: it knows no difference between the three tools, nor whether an option does anything
- [ ] Run every example by script in a throwaway repository, then the piped ones with awkward names
- [ ] Compare the options, starting points and fields with the tool they are given for, one by one, in the reference tables, `README.md` and `CLAUDE.md`
- [ ] `git diff --stat main`: no historical doc, no Go file. Read the whole diff of `docs/ARCHITECTURE-IMPROVEMENTS.md` for changes to its record of finished work. Links, line references, `CLAUDE.md` length
- [ ] Faults found on the way that no backlog entry covers yet get one
- [ ] In j-: retire `L2ishs89WDnnFwn_Nfn-Sw` once AC10 holds, and ask the owner whether to retire `TecwlB9cSMWOtfHO6xmmjw`

## Code Changes
None. The docs change as listed above.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
All eight docs are finished in this task. A fault in code, help text or a comment is a backlog entry, not deferred work.

## Decomposition Check
As in b-: one signal (independence), no subtasks.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Carried out as planned, 467 edit-lines against 550. One deviation: `update` reads relative paths from the current directory, not from the root as the plan said.

## Lessons Learned
A plan must be checked against the code as well, also where the last task touched it.
