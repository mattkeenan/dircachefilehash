<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 35
     Window start: 15cfea568d31355e4c017b8ccb95495d99ae3ca5   Run key: 16b3b6dc17d7-1797765639
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; a comment above the line says why it must stay above the early exits (Correct)
- best-practice-2: applied — minor; block deleted, as improvements-1; recorded in f- as a deviation from D4 and TC-10 (Simple)

## Scope and sources

I reviewed the 4-file implementation-exec changeset: `.claude/settings.json`, `.gitattributes`, `.githooks/pre-commit` and `implementation-guide/cwf-project.json`. There was no prior-round report (first round).

I enumerated all nine source directories and read the files that bear on git hooks, Claude Code configuration, JSON config and upgrades:
- **golang:** `pre-commit-hooks.md`
- **claude-code:** `hooks-requirements.md`, `hooks-design.md`, `hooks-implementation.md`, `configuration-requirements.md`, `configuration-design.md`, `configuration-implementation.md`, `security-requirements.md`, `security-design.md`
- **software-design:** `existing-systems.md`, `simplicity.md`, `interfaces.md`
- **agentic-saas:** `process-conventions.md`, `pitfalls.md`, `documentation-conventions.md`, and the guard-testing section of `testing-conventions.md`

From the listing, I judged the rest not applicable and did not read them. That covers postgres, perl, requirements, product-development, and the other Go and software-design topics. The diff contains no Go, Perl, SQL or requirements text.

## What is consistent

- **Hook slot and dispatch** (golang `pre-commit-hooks.md` § "Multi-language Coexistence"). One native hook owns the slot and calls the other system from inside it. The call sits before both early `exit 0`s, so CwF's part also runs on commits with no staged Go files. Under `set -e`, a missing or failing dispatcher blocks the commit, as `process-conventions.md` § "Build the Pre-Commit Gate to Fail Closed and Stay Fast" asks. The line matches the form CwF itself recognises (`GitHooks.pm`, `dispatch_line`). The dispatched part, `15-cwf-privacy`, says it never changes the index, so it adds no partial-stage hazard.
- **Removed `SubagentStop` entry.** Its script no longer exists in `.cwf/scripts/hooks/`, so the registration was dangling. The remaining `SubagentStop` matcher still includes `cwf-security-reviewer-changeset`, so that agent keeps a hook. This follows `process-conventions.md` § "Remove the Old Form in the Change That Adds the New One".
- **Config renames.** `exclude-paths.cap` keeps the same four patterns. The old keys are removed, not left beside the new ones. `source-management` is listed as retired with no replacement (`Validate/Config.pm`, `@RETIRED_KEYS`).
- **`.gitattributes` comment.** It records why the line exists and changes no behaviour.

## Findings

1. **The dispatcher line's position matters, but nothing in the hook says so**

   Location: `./.githooks/pre-commit:11`.

   The line must stay above the "No staged Go files, skipping checks" exit. If it is moved below, the privacy check silently stops running on docs-only and config-only commits. Those include the task documents, where private text is most likely to appear. CwF's own recognition would not catch the move, because `_carries_dispatch` matches the line anywhere in the file.

   The reason is recorded only in the task's design document (D2). The hook's header still describes a Go-only gate ("format, fix, lint, and test Go code"), which makes the line look misplaced and easy to tidy away.

   Sources:
   - `~/analysis/software-design-best-practice/best-practice-analysis/interfaces.md` § "Comment an Interface With What It Does, and an Implementation With Why"
   - `~/analysis/software-design-best-practice/best-practice-analysis/simplicity.md` § "Make a Wrong Line Look Wrong on Its Own"

   Suggested fix: add one comment line above it, for example `# CwF's hook parts; must stay above the no-Go-files exits below.` A comment on its own line does not affect CwF's whole-line match.

   Grade: Correct, minor

2. **The renamed `phase_config` block is empty and can be deleted**

   Location: `./implementation-guide/cwf-project.json:50-52`.

   The change carries `"retrospective" : {}` over under the new key, but the block sets nothing. `CWF::Versioning::phase_setting` returns the same defaults whether the key is absent or empty (`bump_version` true, `tag_version` false). The validator skips the check when neither key is present, and `versioning-standard.md` lists every `phase_config` field as optional.

   Removing the block loses no behaviour. It loses only a placeholder showing where such settings would go, which `versioning-standard.md` already documents. Design D4 says "rename", so deleting it would be a small recorded deviation.

   Source: `~/analysis/software-design-best-practice/best-practice-analysis/simplicity.md` § "The Best Part Is No Part: Design Nothing No Requirement Needs", which names an option nobody sets as an example of the mistake.

   Grade: Simple, minor

## Note, not a finding

`testing-conventions.md` § "Watch Every New Guard Fail Against Broken Code Before Trusting It" applies to the new dispatcher line. The plan already schedules hook checks (F5), and `f-implementation-exec.md` is still the unfilled template, so there is no result to assess yet. The record should show the gate refusing a commit as well as passing one. With no privacy scanner configured, the privacy part passes by design, so a pass alone does not show that the gate can block.

```cwf-review
state: findings
findings: 2
summary: two minor points: the pre-commit dispatcher line must stay above the no-Go-files exits or the privacy check silently skips docs-only commits, yet no comment says so; and the renamed phase_config block in cwf-project.json is empty and could be deleted
```