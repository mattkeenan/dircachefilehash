<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation   Task: 51
     Window start: b8127f4cc9579ef452f4b2e9bcf407ad95bb55aa   Run key: b8127f4cc957-1798291870
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; cmdDupes and cmdUpdate in the list (Simple)
- misalignment-2: applied — minor; d- spells out both texts and TC-1 refers to them (Correct)

I checked the plan against `cmd/dcfh/root.go`, `filters.go`, the existing CLI tests, `README.md`, and plans b-, c- and e-.

**What is aligned**
- An allow-list tested with `slices.Contains` is already how `cmdFlagRegistry` scopes flags (`cmd/dcfh/filters.go:119`). No existing helper refuses a persistent flag per command, so nothing is duplicated.
- `finaliseRootFlags` is the right place. The root hook calls it, and so do the four self-parsing commands (`status`, `diff`, `update`, `dupes`).
- The check has one callsite, is inlined and adds no abstraction. `dryRunCommands` has three readers: the check, the error and the help text.
- The tests can reuse existing helpers: `buildDcfhBinary`, `newCLIRepo`, `runDcfhTo` (separate stdout and stderr, returns the error) and the `runFSDedupe` stub variable. `runSplit` does not suit the refusal cases, because it fails the test on a non-zero exit.

**Alignment set**
- The header shows 0 dropped and 1 defect: the `applies-when` of `central-template-pool` is truncated. That entry covers workflow templates, which this plan does not touch.
- Of the 13 entries, only standing-requirements (`.cwf/docs/conventions/standing-requirements.md`) applies in substance. The plan states its trade-off as that entry asks.

`plan_source_history` for `cmd/dcfh/dry_run_cli_test.go` was not supplied because the file is new. I did not open the history supplied for `root.go`; I judged the plan against the current file.

## Findings

1. **The list repeats command names that already have constants**
   - Where: "Code Changes", `dryRunCommands = []string{"dupes", "snapshot forget", "snapshot remove", "update"}`.
   - What: `cmd/dcfh/filters.go:12-21` defines `cmdUpdate` and `cmdDupes` as command-name labels for scoping flags to commands. Its comment says to use them rather than raw strings, though it speaks of the flag registry only.
   - Do: write `[]string{cmdDupes, "snapshot forget", "snapshot remove", cmdUpdate}`. The two snapshot paths have no constant and one use each, so they can stay literals.

   Grade: Simple, minor

2. **The planned error text differs from the design text that the tests are told to match**
   - Where: "Code Changes", the `fmt.Errorf` format and the sentence after the code block.
   - What: the plan prints `only with: dupes, snapshot forget, snapshot remove, update`. Design c-, "Texts", has `only with dupes, snapshot forget, snapshot remove and update`, without the colon and with an "and". The plan explains the missing "and" but not the added colon. TC-1 in e- demands "exactly the error of c-", so a test written as specified fails against the planned code. The help text in c- has the same "and".
   - Do: keep the simpler comma-joined form, and make one text authoritative. Either correct the two texts in c-, or have TC-1 in e- refer to the text in d-.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: the list of commands taking --dry-run uses raw strings where update and dupes already have name constants, and the planned refusal message differs from the design wording that the refusal test must match exactly
```