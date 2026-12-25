<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 47
     Window start: a7fc71090c3ce68f90d120ef9ff204d5db04aebe   Run key: a7fc71090c3c-1798208045
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; tried: a zone in the date works with --and, --or and brackets; the doc recommends it, and the case is in backlog entry 1ERkPANfC0ifZkHn9H5A7Q (Correct)
- step-back: no — the caution is replaced by a form that works; reversal: none

## Misalignment review: Task 47 changeset (implementation-exec, second round)

**Alignment set.** The header shows `dropped: 0` and `defects: 1` (`central-template-pool`, `applies-when-truncated`), so the set is slightly degraded: the end of that entry's condition is cut off. The visible part covers template edits and `phase_set` handling, and this diff touches neither.

**Entries whose condition is met**
- `.cwf/docs/conventions/shell-hygiene.md`: the changed text documents command lines. The pipelines stay NUL-separated, and there are no heredocs or inline scripts. Aligned.

The session-hygiene, tmp-paths, worktree and subagent-tool-selection conditions are not met. The changeset edits no requirements, so I did not apply `standing-requirements.md` beyond grading. No glossary term is misused.

**Previous round, checked against the files as they stand**
- The "every file" claim in `CLAUDE.md` is gone, and `docs/ARCHITECTURE.md` §2 has rows for `pkg/fsdedupe/` and `pkg/api.go`.
- All pointers to `ARCHITECTURE-IMPROVEMENTS.md` now describe a record plus the system metaphor, in line with `docs/README.md`.
- The heading of metaphor 6 no longer says "(defensive)".
- In `CLAUDE.md` my spelling searches now find only the "not X" examples.

**Reuse and overlap.** No Go file changes, so no utility is reinvented. The passages cut from `CLAUDE.md` duplicated others. What they held is still there:
- the loader and the temp writer path
- the rule for deleted entries (Critical Constraint 4)
- the sink file (now in Data Flow)

I found no reference in the live docs to the removed headings.

**New claims compared with the code, and found right**
- The abandoned hash worker is safe only because the process ends (`pkg/hash_pool.go`).
- The placeholder header has an entry count of zero, so an unfinished temp index can look empty (`pkg/temp_index_writer.go`).
- Snapshots and backups are plain file copies (`pkg/snapshot.go`, `pkg/fix_backup.go`).
- `-v` takes a later number as its level (`cmd/dcfhfix/options.go`).
- The Go checks of `pre-commit` run only with Go or module files staged.
- An unreadable index gives a warning and exit status 0 (`pkg/filter_run.go`).

I ran none of the documented commands because my tools are read-only. The finding below comes from reading the parser.

## Findings

1. **Two rules in `cmd/dcfhfind/DESIGN.md` do not work together: `--and` before a date test, and `--tz` directly before a date test**

   Line 121 (new) says to write `--and` before `--start-date` and `--end-date` when the expression holds `--or` or brackets. Line 132 (changed) says to put `--tz` directly before a date test. A user who needs both has two orders to choose from, and both fail in `cmd/dcfhfind/main.go`:
   - **`--name a --or --name b --and --tz UTC --start-date D`**: `--and` is spent on `--tz`, which gives no expression. `--start-date` is not in `isTestExpression`, so it is joined at the top level. The result is "(a or b) and date", the very meaning that line 121 warns about, and there is no message. In brackets the same order still ends in the "expected ')'" error.
   - **`--name a --or --name b --tz UTC --and --start-date D`**: the `--and` gets a nil left side, which is the crash that line 132 warns about.

   The parser fault is already in `BACKLOG.md` (from line 782), so only the text needs a change here.

   Fix: add to line 121 or 132 that, with `--or` or brackets, the zone goes into the date itself, for example `--and --start-date 2026-01-01Z`, and `--tz` is left out. `ParsePartialDateTime` in `pkg/flat_filter.go` accepts `Z` or an offset such as `+02:00`. Line 79 does not mention this form, so it could go there too.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the dcfhfind reference tells users to put --and before a date test and --tz directly before it, but with --or or brackets either order crashes, errors or silently changes the meaning; a zone suffix in the date avoids this
```