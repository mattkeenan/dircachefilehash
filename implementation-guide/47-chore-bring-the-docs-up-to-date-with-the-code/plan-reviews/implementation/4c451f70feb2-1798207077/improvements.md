<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation   Task: 47
     Window start: 4c451f70feb2b846b89bd9a3ea014a0cddd84f7c   Run key: 4c451f70feb2-1798207077
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; the alias replaces the Host * block (Simple)
- improvements-2: applied — minor; the bullet only asks for entries that do not exist yet; the texts are in one entry, 5qZX3O8MfIiFTYjstO8gYw (Efficient)
- step-back: no — both make the plan smaller; reversal: none

Improvements review of the Task 47 implementation plan, round 2.

**Read in full:** the d- plan, a-, b-, the changeset, my round 1 report, `docs/ssh-shell-mode.md`, `cmd/dcfhfix/DESIGN.md` and `pkg/fix_header.go`.
**Read in part:** `docs/ARCHITECTURE-IMPROVEMENTS.md` (item 6 onwards), the `BACKLOG.md` entries the plan cites plus those near them, and the relevant sections of `CLAUDE.md`.
**Not read:** the `plan_source_history` artefacts, because the current files settled my questions.
**Prior context:** c-design-plan is absent from the enumeration (a chore has none).

**Round 1 findings:** all five are applied in the plan text. The new versions of Steps 1, 2, 3 and 6 are smaller than before. I confirmed these claims:
- `newAlgorithmHashManager` is called only from its test file.
- `ApplyFieldFix` is in `pkg/fix_validated_entry.go`.
- `writeHeaderAndEntries` is a separate plain writer.

**Weighed and not raised:**
- Naming the header-edit exception in "Critical Constraints" adds text about code that may go. The constraints say "only", so the statement would otherwise be false. One clause is the smaller cost.
- Step 6 no longer names the editable header fields. AC5 asks for that only where a table lists them, and `cmd/dcfhfix/DESIGN.md` has no such table. The warning is enough, so do not add one.

## Findings

1. **Step 5 adds warnings around a recommendation that could be corrected instead**

   The doc recommends `ControlMaster auto` and a `ControlPath` under `Host *`. That block is what makes dcfh and interactive ssh share a socket. The plan keeps it, explains the problem in two places, qualifies two claims, and then describes an alias with its own `ControlPath` as an extra for readers who want separation.

   Do this instead: make the alias the recommended block. Use a `Host` entry for the audit host with its own `HostName` and `ControlPath`, placed before any `Host *` block, because ssh takes the first value it finds.
   - The host-key section then needs one sentence: the separation holds only if dcfh's connections do not share a `ControlPath` with other ssh sessions; dcfh does not set one itself (`6f42lfcZMAqaxF9tpY8UbA`).
   - "If you already use this pattern for git, nothing else is needed" has to go in either version.
   - The doc already tells readers to use a host alias for user names such as `DOMAIN\user`, so the idea is not new to them.

   Trade-off: one config block per audited host instead of one for all. In return, the example that readers copy is the safe one, and there is less text to remove when the backlog entry is fixed. This comes from the plan's own last clause. I checked it against the doc and `pkg/ssh_auth.go`, not against a live host.
   Grade: Simple, important

2. **Step 8 plans backlog entries that already exist**

   The bullet lists "code that only tests use" as a fault still to be filed. `BACKLOG.md` already has `t3VoKnf8GJSx_qPLLmn9gg` (the unused algorithm hash manager, which also asks for `docs/ARCHITECTURE.md` to be checked) and `tKcdOeqXZRGvBWtRN_qNtw` (`shouldIndex`). The `dcfhfix` JSON help examples are already mentioned in `1V1eycSTpAESDEnTJFhp8Q`, and the wrong field names in the `entry` help in `d11ORcBnUKr-i0RX5Ou5-A`.

   Do this: remove "code that only tests use" from the bullet, unless the work finds a case that no entry covers. File the rest as one low-priority entry for wrong help texts and comments: "FIFO", `--index-lock-timeout` without effect, and `.dcfhignore` in comments. I found no existing entry for those three. One entry loses nothing, since they are small text corrections of the same kind.
   Grade: Efficient, minor

```cwf-review
state: findings
findings: 2
summary: the ssh doc plan keeps recommending connection sharing for all hosts and adds warnings, where recommending a dcfh-only host alias would need less text; it also plans backlog entries for test-only code that already exist
```