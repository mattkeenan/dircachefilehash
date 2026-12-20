# Update CwF to v2.0.328 - Design
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Decide:
- how the upgrade is run, checked, reviewed and committed;
- how the repo's own pre-commit gate and CwF's hook parts coexist;
- how this task, created as v2.1 by v1.1.201, closes under v2.0.328;
- which post-upgrade changes belong in this task.

## Design Priorities
Testability → Readability → Consistency → Simplicity → Reversibility

## Pre-flight findings (FR0)
The rows for v1.1.202–v2.0.320 come from the first attempt's c- (2026-12-09). The rows for v2.0.321–328 were read for this task (2026-12-20). Only rows that need action are listed.

| Change (CwF task) | This repo | Handling |
|---|---|---|
| Only `cwf-manage update` applies hooks, `CLAUDE.md`, `.gitignore` and settings (313) | — | D1 |
| `max-lines-exclude-paths` → `exclude-paths.cap`; `wf_step_config` → `phase_config`; `source-management` retired | all three still in `cwf-project.json` | D4 |
| Settings merge adds the `${CLAUDE_PROJECT_DIR}/` prefix and new hooks (204/308) | unprefixed hooks; `subagentstop-security-verdict-guard` registered, but the release no longer ships it | FR5; D5 |
| Hook dispatcher and `pre-commit`/`commit-msg`/`post-checkout` parts (283) | our own `.githooks/pre-commit` | D2 |
| Sealed review (324), chain start from history (326), first task's start refused (runbook step 8) | task 34's squash `403f12ef` has no seal | D6 |
| **Seals judge v2.2 tasks only.** For v2.1 the closure gate reaches `task_context`, which dies "seals review v2.2 tasks only" (`Seal.pm` 306). The gate runs for d/f/g (`KEEPS_ROUNDS{'2.1'}`) and always for the squash (`squash => 1` skips the guard). Callers refuse: `cwf-checkpoint-commit` 140, `cwf-set-status` 60, `checkpoints-branch-manager` 157, and the `security-review-changeset` round-open. CHANGELOG 324's "v2.1 readers kept, so existing tasks still close" does not hold. | this task and all 34 earlier ones are v2.1 | **D6** |
| j- privacy sign-off (325) | — | D7 |
| Derived-upstream set-aside (309) | `403f12ef:.cwf/version` names a 40-hex `cwf_sha` | D3 |
| First attempt's leftovers: `refs/cwf/35/*` (8 round refs), `refs/cwf/install/{release,previous}` (v2.0.322/321) | present | D1 step 0 |

Checked, no action: the `file://~/…` form of `cwf_source` (321, accepted); context-block records (322, fixed); cutover keys and `workflow.closure` (327/328, never added here). Unquoted `${CLAUDE_PROJECT_DIR}` in hook commands (first-attempt defect 3) is an FR4(e) pattern risk. It is safe here because the repo path has no whitespace or shell metacharacters, but a clone or move to such a path would need an audit. It goes to the CwF backlog.

## Key Decisions
### D1: Transition steps between e- and f-; the owner runs one reviewed script
Everything from the script to the migration happens **after the e- checkpoint and before `/cwf-implementation-exec`**, with f- untouched (Backlog, 0%). The v2.2 migration needs that state (D6), and f- then starts under v2.2.
- **Step 0 (agent, this session):**
  - remove the seven dangling untracked `.claude/agents/cwf-*` symlinks;
  - save the FR0 record to `<scratch>/task-35/fr0/`;
  - put the `refs/cwf/` leftovers to the owner (keep or remove; the agent never deletes refs);
  - write the script.
- **Script:** `/var/tmp/dcfh-task35-cwf/cwf-update-328.sh`, modelled on `cwf-update-322.sh`, with fixed literals, `R` as a literal full sha, and no interpolated input. The owner reads it, quits Claude Code, and runs `CWF_ACCEPT_UNPUSHED=1 sh <path>`. The script:
  1. checks, exiting non-zero before any change if one fails:
     - the branch is `feature/35-update-cwf-to-v20328`, HEAD is the e- checkpoint, and `cwf_version=v1.1.201`;
     - a whole-repo `git status --porcelain` is clean, runtime files excepted;
     - no `GIT_*` environment;
     - the clone's `v2.0.328^{commit}` and HEAD both equal `R`, and `status --porcelain --untracked-files=no` is empty;
     - the origin check, waived by `CWF_ACCEPT_UNPUSHED=1` (NFR2);
  2. runs `CWF_SOURCE=file://~/repo/coding-with-files .cwf/scripts/cwf-manage update v2.0.328` under `script -q -e -a -c … <log>`;
  3. stages the runbook's step-3 set, then runs the FR3 tree checks against `R` (fetched by sha from the clone);
  4. writes `review-328.diff`. It covers everything FR3 does not prove equal to `R`: `.claude/settings.json`, `CLAUDE.md`, `.gitignore`, `.gitattributes`, `.githooks/` (stubs and `*.d/` parts), the `.claude/{agents,rules,skills}` link list, `.git/config` and `.git/hooks/` against FR0. It also writes whole-repo status and prints `cwf_source`.
- **The owner reads `review-328.diff` in their own terminal before restarting Claude Code.** That is the FR5 review of hook registrations, `permissions` (`allow`/`deny`/`ask`), `sandbox`, `env` and every other change, so no session runs an unreviewed hook. The agent then repeats the FR5 checks in the new session and records them in f-.
- **Failures** follow the runbook step lists (b- Constraints).

### D2: Call the dispatcher from our own `.githooks/pre-commit`
- **Decision:** add exactly `.cwf/scripts/command-helpers/cwf-git-hook-dispatch pre-commit "$@"` as a whole line right after `set -e` (line 10). That is before both early `exit 0`s (lines 24 and 31), so CwF's parts run on non-Go commits. This is the first attempt's c0fe7ea0 line.
- **Rationale:** it is the runbook's adopter-owned route, and it fails closed under `set -e`. The gate stays in one file.
- **Rejected:** moving the gate to `pre-commit.d/50-repo-gate` behind CwF's stub. It needs a second `update` run and a restructure, for the same outcome.
- **Gap at the upgrade commit:** the update's `commit-msg` stub takes effect immediately, but CwF's `pre-commit` privacy part does not run until the D2 line lands. So before the upgrade commit, the agent runs `.cwf/scripts/command-helpers/cwf-git-hook-dispatch pre-commit` by hand against the staged set and records the result.

### D3: Commit sequence and review size
1. c-, d- and e- checkpoints. The e- checkpoint also commits the untracked f–j templates, so the tree is clean.
2. D1 step 0. The owner runs the script, reads the diff and starts a new session.
3. **Upgrade commit** (FR2), after the D2 manual privacy run. Then `fix-security` and the first `validate` (runbook steps 5 and 6).
4. **D6 migration** of this task to v2.2, in two commits: judgement, then mechanical.
5. **Start seal** (D6), the owner's confirmation.
6. `/cwf-implementation-exec 35`. Its work is one **follow-up commit**:
   - the D2 line;
   - the D4 keys;
   - the D5 settings patch;
   - the `.gitattributes` comment;
   - BACKLOG through the backlog manager (FR7);
   - then the FR4 hook checks and the final `validate`, which is the run FR3 is judged on;
   - then the f- review over it, the first sealed window.

- **Review size:** the start seal covers steps 1–4, so f-'s window holds only the follow-up commit (and e-, which `f-`'s first round also reviews), well under the cap. If a window ever does include the CwF trees, the derived-upstream set-aside stands in for their review **only because FR3 proved them equal to `R`**. If FR3 failed or was skipped, the set-aside must not be relied on, and the trees are reviewed in full.
- **Undo is newest first**, so v1.1.201 never meets the D2 line or the renamed keys: revert the follow-up commit, then the migration commits, then follow the runbook's "Undoing a committed upgrade".

### D4: Config keys
In the follow-up commit:
- rename `security.review.max-lines-exclude-paths` → `security.review.exclude-paths.cap`, keeping the same patterns;
- rename `wf_step_config` → `phase_config`;
- remove `source-management`;
- add no `workflow.closure` keys;
- add anything else the first `validate` names.

### D5: Settings left behind by the merge
If the merged `.claude/settings.json` still registers `subagentstop-security-verdict-guard`, whose script the release no longer ships, the entry is removed. The sandbox keeps the agent out of `settings.json`, so the agent stages a patch and the owner applies it. The change then rides in the follow-up commit.

### D6: Migrate this task alone to v2.2 before f-; the owner confirms the start
- **Why:** under v2.0.328 a v2.1 task cannot open an f- round or close f-, g- or the squash (pre-flight row). That is unlike v2.0.320–322, which the first attempt ran under.
- **(a) Default, owner to confirm:** `migrate-v2.1-to-v2.2 --exclude=<every other top-level task dir>`, using the runbook's three steps.
  1. **Report:** writes `implementation-guide/.migrations/v2.2/35-….md`.
  2. **Judgement:** the agent resolves each item (b, c, d and e are Finished and f, g and j untouched, so no "reviewed phase not finished" item should arise) and commits.
  3. **`--write`:** run by the owner in their own terminal, which it needs for its TTY check. The mechanical commit follows.

  After `--write`, `git status --porcelain` must show changes only under `implementation-guide/35-*` and `implementation-guide/.migrations/`. Anything else stops the task and is undone. The `--exclude` list is generated from `ls implementation-guide`, not typed by hand.
- **(b) Alternative:** pause, and have CwF add a v2.1 close covering d/f/g and the squash. It is reported as a CwF defect either way (v2.1 refused, despite CHANGELOG 324).
- **Start:** the first v2.2 closure or producer call refuses the start, proposing `403f12ef`. The agent checks the proposal and the listed commit count and paths, and the owner runs the printed `!` line, never a composed one. The start seal waives `403f12ef..HEAD` on both chains: the a–e plans, the upgrade commit and the migration commits. Their review is the FR3 tree check, the owner's D1 diff review and the FR5 checks.
- **Side effect:** under v2.2, `Seal::phase_closed` treats a reviewed phase as closed only above one of its own seals. So b-, c- and d- (closed under v1.1.201) read as not closed if queried. This is expected, not a regression.
- The rest of the 34 tasks migrate in their own task after this one closes (FR7).

### D7: Working under the new CwF from f- onwards
- f–j follow v2.0.328's v2.2 skills as written: `cwf-seal work` before each round, preserved reports, `cwf-checkpoint-commit`, and j-'s privacy sign-off (325).
- j- corrects stale agent memory notes: the subtask-branch note and the mktemp commit note.
- `CLAUDE.md` § "Security Review" is refreshed by the FR7 BACKLOG entry.
- CwF defects found here, for the CwF repo:
  - v2.1 is refused despite CHANGELOG 324;
  - unquoted `${CLAUDE_PROJECT_DIR}`;
  - the stale verdict-guard entry, if D5 finds it.

## System Design
### Component Overview
- **Owner:** decides on the `refs/cwf/` leftovers and on D6 (a) or (b); reads and runs the script with Claude Code closed; reads `review-328.diff` before restarting; runs `--write`, the start `!` line and the D5 patch.
- **Agent (this session):** c–e plans, step 0, the script.
- **Agent (new session):** FR5 checks, the D2 manual privacy run, upgrade commit, `fix-security`/`validate`, migration report and judgement, the start check, then f- onwards.
- **CwF v2.0.328 updater** (run by v1.1.201 `cwf-manage`): lays down the trees and merges `CLAUDE.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json` and the `.githooks` stubs and parts.

### Data Flow
See D3.

## Interface Design
- **Owner command:** `CWF_ACCEPT_UNPUSHED=1 sh /var/tmp/dcfh-task35-cwf/cwf-update-328.sh`, written in step 0 (after e-) and read by the owner first.
- **Hook line:** the D2 line. It takes the hook name and the hook's arguments, and its exit status is the hook's under `set -e`.

## Constraints
- Owner-terminal steps: the update, `--write`, the start and `cwf-seal waive` lines, `settings.json` edits, and the restart.
- No edits inside the CwF trees; no re-recorded hashes.
- No push, no merge to main, no merge commits.

## Decomposition Check
- [ ] **Time**: <1 day
- [ ] **People**: owner + agent, one sequence
- [ ] **Complexity**: the upgrade, this task's migration, the hook line and config are one concern
- [x] **Risk**: isolated by the runbook's undo sections and the D3 order
- [ ] **Independence**: sequential

One signal, so no subtasks.

## Validation
- [x] Plan review (4 lenses). Applied:
  - D6 closed from the code (robustness, misalignment);
  - transition steps before f-, so the migration finds f- untouched;
  - a post-`--write` scope check;
  - a manual privacy run before the upgrade commit;
  - the owner reads the full diff before restarting;
  - a wider review diff;
  - the set-aside tied to FR3;
  - FR4(e) framing for defect 3 (security);
  - carry-overs merged into the follow-up commit, a trimmed table, Data Flow pointing to D3, and one phase for the script (improvements).
- [ ] Owner decisions before the transition steps: the `refs/cwf/` leftovers (keep or remove), D6 (a) or (b), and whether the start seal may cover the upgrade and migration commits

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: Owner decisions under Validation

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Followed, with two changes: D2 gained a second dispatcher call, and D4's `phase_config` rename became a deletion. D6 (a) was chosen and worked.

## Lessons Learned
D2 placed the privacy check by looking at the hook's early exits only. The hook also re-stages files later, which the check missed. When adding a check to a hook, look for everything that changes the index after it.
