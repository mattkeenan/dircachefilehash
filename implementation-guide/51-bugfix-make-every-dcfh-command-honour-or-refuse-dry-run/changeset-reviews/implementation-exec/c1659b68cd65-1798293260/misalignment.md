<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 51
     Window start: c1659b68cd6581aa4daeb126d73a3bb6d1089786   Run key: c1659b68cd65-1798293260
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: declined — minor; the line in CLAUDE.md names the options and claims nothing about where they work, and the file is the owner's to change; put to the owner in the closing message (Simple)

# Misalignment review: task 51, implementation-exec

## Scope and degradation

I read the whole changeset and the alignment set, then compared the diff with the code in `cmd/dcfh`. This is the first round, so there is no earlier report. I ran no tests; my conclusions come from reading.

The alignment set has `dropped: 0` and `defects: 1`: the `applies-when` of `central-template-pool` is truncated. I read the full condition in `.cwf/docs/abstractions/central-template-pool.md`. The change touches no template and no phase-set consumer, so the entry does not apply and the defect hides nothing.

## Alignment entries

- **`.cwf/docs/conventions/standing-requirements.md`** applies, because the change adds a task's requirements. The block in `b-requirements-plan.md` reads the same as the source. The trade-offs name the objectives and give a rough size.
- **`.cwf/docs/glossary.md`**: I saw no term used against its definition.
- **Session hygiene, shell hygiene, subagent tool selection and worktree process**: their conditions are not met.

## Production code (`cmd/dcfh/root.go`)

- **Place of the check**: `finaliseRootFlags` is the existing common point. The root hook calls it for parsed commands, and `status`, `diff`, `update` and `dupes` call it themselves. No second hook or per-command copy was added.
- **Form of the list**: an allow-list of command names tested with `slices.Contains` is how `cmdFlagRegistry` in `filters.go` already scopes flags. The registry does not fit here, since it leaves out root persistent flags and covers scope-marker commands only.
- **Constants**: `cmdDupes` and `cmdUpdate` are reused. The two `snapshot` names have no constant, and production code writes each once.
- **Overlap**: no existing helper refuses a root option per command. `parseTailSegment` rejects root options after a `--print` or `--ignore` marker, which is a different case, and the change does not repeat it.
- **Error**: it is returned as a plain `fmt.Errorf`, as its neighbours do, and `main` prints it.

## Tests (`cmd/dcfh/dry_run_cli_test.go`)

- They reuse `newCLIRepo`, `runDcfhIn`, `runDcfhTo`, `resetFlags`, `resolveScopes` and the `runFSDedupe` stub point.
- `fileState` resembles `folderState` in `pkg/fix_entry_edit_test.go`. That one is in a test file of another package, so it cannot be imported, and it does not record mode or time. A shared test package for this would cost more than it saves.
- `executeInProcess` saves and clears the cached repository as `diff_equivalence_test.go` does. This is the second copy, and `BACKLOG.md` already has an entry to move the clearing into `resetFlags`.
- `runSplit` could shorten some setup steps, but it is in a file built only on Linux, so the new file is right not to depend on it.

## Findings

1. **`CLAUDE.md` still lists `--dry-run` as a plain global option**

   `./CLAUDE.md`, line 100, is the counterpart of the "Global options" section in `README.md`. The changeset qualifies the README in two places, the introduction and the table row, but leaves this line as it was. The two project documents now differ on which commands take the option. `CLAUDE.md` is what agents read before they run `dcfh`, so they will try `--dry-run` with commands that refuse it. The harm is small, since the error names the commands that work. FR6 names only the help text and `README.md`, so this is an addition for the author to weigh, not a missed requirement. A short note after `--dry-run` on that line, naming the four commands, would do.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: The code reuses the existing option hook, allow-list form and test helpers; only CLAUDE.md still lists --dry-run as a plain global option, while README.md now says that four commands take it and all others refuse it.
```