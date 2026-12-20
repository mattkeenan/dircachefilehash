# Update CwF to v2.0.328 - Implementation Plan
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Carry out the c- design in D3 order.
- **Part T** (transition) runs between the e- checkpoint and `/cwf-implementation-exec`, with f- untouched. It covers the update, the upgrade commit, this task's v2.2 migration and the start seal.
- **Part F** is f-'s own work, under v2.0.328's v2.2 skills.
- Two Claude Code sessions are involved. The owner quits the first before the update, and starts the second only after reading the review diff.

## Verified facts this plan relies on
- **The v1.1.201 updater crosses to v2.0.x.** The first attempt's v1.1.201 → v2.0.320 run (2026-12-09) completed, with no K/I/abort conflicts in its log, and so did the later .320 → .321 → .322 runs. v1.1.201's `update`:
  - checks only `.cwf*` for cleanliness;
  - runs the target's `install.bash` with `CWF_FORCE=1`, then the new `cwf-apply-artefacts` and `cwf-claude-settings-merge`;
  - does not resume a part-way stop.
- **v2.0.x `install.bash`** writes `refs/cwf/install/release` to the release commit (`keep_release`). The ref now names v2.0.322, left by the first attempt, and is expected to move to `R`.
- **`R`** = `9417d9c334c609201a3833ff17cb68f6d0e4a93e` = `v2.0.328^{commit}` = the clone's HEAD (2026-12-20). The clone also has one untracked task draft, which is allowed (b- NFR2).
- **Seals and v2.1:** v2.0.328 refuses v2.1 at the f- round-open, at f-/g- closure and at the squash (c- pre-flight). `task_context` dies with a plain error for v2.1, so the start refusal's `!` line appears only after the migration.
- **The migration** (`migrate-v2.1-to-v2.2` at `R`):
  - takes `--write`, `--exclude=<names, comma-separated>` (each name checked with `parse_dirname`) and `--base-dir`;
  - report mode writes `implementation-guide/.migrations/v2.2/<task>.md`;
  - `--write` refuses an open item or a tree that differs from HEAD;
  - since Task 324 it raises no closure items, so `--write` never prompts and needs no TTY;
  - exit 2 (stopped) is resumed by re-running `--write` before any commit;
  - `validate` accepts migrated records only from the mechanical commit;
  - f-, g- and j- at Backlog count as not started, so no "phase-open" item is expected.
- **Start candidate:** `find_squash` from task 35's first commit finds `403f12ef` (one parent, "Task 34: …", adds `implementation-guide/34-*`). `verify_squash` fails it (no task-34 checkpoints branch, no seal), so the refusal proposes it as unverified.
- **Hooks:**
  - `.githooks/pre-commit:10` is `set -e`, with early exits at `:24` and `:31`;
  - `cwf-git-hook-dispatch` runs only the `.d/` parts, so the D2 line does not recurse;
  - the privacy parts pass while no scanner is configured.
- **Config:** `cwf-project.json` holds `max-lines-exclude-paths` (`:10`), `source-management` (`:18–22`) and `wf_step_config` (`:53`).
- **Leftovers:**
  - seven dangling untracked `.claude/agents/cwf-*` symlinks;
  - `refs/cwf/35/*` (8 refs), which are timestamped keepalives (`TaskPath.pm` 137–160) and cannot collide with new ones;
  - `refs/cwf/install/{release,previous}`;
  - a stale `security-review-changeset-implementation-exec.out` in the task-35 scratch dir.
- **Attribution:** v1.1.201's `cwf-checkpoint-commit` hard-codes "Claude Opus 4.6", so a–e were committed by hand with the correct `Co-developed-by` line. v2.0.328's helpers take `--co-developed-by='Claude Opus 5.5 claude-opus-5-5'`, and `cwf-checkpoint-commit` also takes `--message-file`.
- **Sandbox:** Claude's sandboxed `git status` lists placeholder files that are not on disk for the owner: `.bash_profile`, `.bashrc`, `.gitconfig`, `.gitmodules`, `.idea`, `.mcp.json`, `.profile`, `.ripgreprc`, `.vscode`, `.zprofile`, `.zshrc`, and `.claude/{hooks,launch.json,loop.md,output-styles,routines,scheduled_tasks.json,workflows}`. They are never staged, cleaned or deleted. `/var/tmp` is read-only inside the sandbox, so writes there need an unsandboxed call.

## Files to Modify
### Changed by the update (owner-run; checked, not hand-edited)
- `.cwf/`, `.cwf-skills/`, `.cwf-rules/`, `.cwf-agents/` and `.cwf/version`
- the tracked `.claude/{skills,agents,rules}/cwf-*` links
- `.claude/settings.json`, the `CLAUDE.md` preamble block, `.gitignore` and `.gitattributes`
- `.githooks/`: new `commit-msg` and `post-checkout` stubs and the `*.d/` parts (`pre-commit` is left alone)

### Changed by the migration (T7–T9)
- `implementation-guide/35-feature-update-cwf-to-v20328/*.md`
- `implementation-guide/.migrations/v2.2/35-feature-update-cwf-to-v20328.md`

### Repo-owned follow-up (Part F, one commit)
- `.githooks/pre-commit`: one line after `:10` (D2)
- `implementation-guide/cwf-project.json`: the D4 keys
- `.claude/settings.json`: the D5 patch, owner-applied, only if needed
- `.gitattributes`: the carry-over comment, only if the update did not write its own
- `BACKLOG.md`, through the backlog manager: the FR7 changes

## Implementation Steps
### Part T: transition (between e- and f-)
- [ ] **T1. Checkpoints.** Commit d-, then e-. The e- checkpoint also stages the f–j templates, so `git status --short` shows only runtime files and placeholders.
- [ ] **T2. Step 0.**
  - `rm` the seven `.claude/agents/cwf-*` symlinks, after checking each is a symlink whose target is missing.
  - Delete the stale scratch `.out`.
  - Then, in one unsandboxed call, write the FR0 record to `/var/tmp/dcfh-task35-cwf/fr0-328/`:
    - `head.txt` (exactly `git rev-parse HEAD`);
    - `git-config.txt` (`git config --local --list`);
    - `git-hooks.txt` (`find .git/hooks -maxdepth 1 -type f -printf '%m %p\n' | sort`);
    - `claude-links.txt` (`find .claude/skills .claude/agents .claude/rules -maxdepth 1 -printf '%p -> %l\n' | sort`);
    - a copy of `.claude/settings.local.json`, the only input outside git (the tracked files are compared against HEAD).
- [ ] **T3. Owner decisions** (AskUserQuestion):
  - the `refs/cwf/` leftovers: keep (harmless, per the facts), or the owner removes them;
  - D6: (a) migrate this task, or (b) pause for a CwF v2.1 close;
  - whether the start seal may cover the upgrade and migration commits.
  If the owner does not answer, stop.
- [ ] **T4. Write `/var/tmp/dcfh-task35-cwf/cwf-update-328.sh`** (content below). The owner reads it, quits Claude Code, and runs `CWF_ACCEPT_UNPUSHED=1 sh /var/tmp/dcfh-task35-cwf/cwf-update-328.sh`, answering any K/I/abort prompt with **abort**.
- [ ] **T5. The owner reads `review-328.diff` in full** in their terminal, and starts a new Claude Code session only if it is acceptable. On any `STOP`, Claude Code stays closed (see "If it fails").
- [ ] **T6. New session: the upgrade commit.**
  - Check that `git write-tree` equals `tree-328.txt`, the tree the owner reviewed. If not, STOP.
  - Read `update-328.log`, `cwf-tree-diff-328.txt`, `status-328.txt` and `review-328.diff`. Confirm that `status-328.txt` shows changes only in the FR2 paths.
  - Add what the script cannot do:
    - list the `.claude/settings.json` changes by category (b- FR5);
    - read each new `.githooks` file in full;
    - run `.cwf/scripts/command-helpers/cwf-git-hook-dispatch pre-commit` against the staged set (the D2 gap) and record its exit status.
  - Commit with `git commit -F <scratch msg>`: "Task 35: Upgrade CwF to v2.0.328", with the `Co-developed-by` line.
  - Run the FR2 post-commit status check, ignoring placeholders.
  - Run `.cwf/scripts/cwf-manage fix-security`, then `validate`, and save both outputs. On a sha256 or missing-file line, follow "Undoing a committed upgrade".
- [ ] **T7. Migration report.**
  - Build the exclude list: every top-level `implementation-guide/[0-9]*-*` directory except `35-feature-update-cwf-to-v20328`, taken from `ls`. Each name must match `^[0-9]+(\.[0-9]+)*-[a-z0-9-]+$`, or stop. Save the list, comma-joined, to the task scratch dir as `exclude.txt`.
  - Run `.cwf/scripts/migrations/migrate-v2.1-to-v2.2 --exclude='<list>'` (report mode).
  - Read the record. If any open item appears, stop before T8 and report it. Do not settle it with a reason.
- [ ] **T8. Judgement.** Fill each item's `reason:`, editing only what the converter names. Commit "Task 35: Judgement for the v2.2 migration", staging by explicit path: `git add -- implementation-guide/35-feature-update-cwf-to-v20328 implementation-guide/.migrations`.
- [ ] **T9. `--write`.** The agent runs `migrate-v2.1-to-v2.2 --exclude='<list>' --write`, and the owner's approval of the permission prompt is the confirmation (INSTALL § "Format v2.2" step 3).
  - On exit 2, re-run `--write` once, committing nothing in between.
  - Scope check: `git status --porcelain`, ignoring placeholders, shows changes only under `implementation-guide/35-feature-update-cwf-to-v20328/` and `implementation-guide/.migrations/`. Anything else: stop, report it, and with the owner's agreement `git restore` those paths only (never `git clean`, never placeholders).
  - Commit "Task 35: Migrate task 35 to format v2.2" (the mechanical commit), staging the same explicit paths. Then run `validate`.
- [ ] **T10. Start seal.** Run `.cwf/scripts/command-helpers/security-review-changeset --phase-stem=implementation-exec`, and expect the start refusal with a `!` line.
  - Check that the proposed start is `403f12ef88ab2253f5ef9c6ea5b4b2b5a3d3a5d0`. Read the commit count and paths: a–e, the upgrade, judgement and mechanical commits.
  - Relay the line to the owner, who runs it (never a composed `--start`/`--end`).
  - Then check that `git log -1 --grep='^CwF-Seal:'` shows the start seal.

### Part F: f- (`/cwf-implementation-exec 35`, v2.2 skill)
- [ ] **F1. D2.** Insert `.cwf/scripts/command-helpers/cwf-git-hook-dispatch pre-commit "$@"` directly after `.githooks/pre-commit:10`.
- [ ] **F2. D4.** In `cwf-project.json`:
  - rename `security.review.max-lines-exclude-paths` → `security.review.exclude-paths.cap`;
  - rename `wf_step_config` → `phase_config`;
  - delete `source-management`;
  - apply anything else the T6 `validate` names.
- [ ] **F3. D5.** If `settings.json` still registers `subagentstop-security-verdict-guard`, write a patch to the scratch dir. The owner reads it, then runs `! git apply <path>`.
- [ ] **F4. Carry-overs.**
  - The `.gitattributes` comment, if absent.
  - Through the backlog manager:
    - add "Refresh stale sections of CLAUDE.md" and "Enable the privacy gate", with bodies from `task35-staged.patch`;
    - delete "Refresh stale dcfhfix example syntax in CLAUDE.md";
    - add "Migrate task docs to v2.2" (the other 34 tasks, `record-phase-sets`, runbook § "Format v2.2");
    - add a CwF-side note listing the c- D7 defects, unless the owner files them in CwF directly.
- [ ] **F5.** Run the e- test cases: the FR4 hook checks, from a recorded pre-test SHA, cleaned up afterwards. Then the final `validate`.
- [ ] **F6.** Commit F1–F4 with `cwf-seal work 35 f --co-developed-by='Claude Opus 5.5 claude-opus-5-5'` (`--add` for any new file). Run the f- review round per the skill, with fix rounds as needed.
- [ ] **F7. f- record.** It covers:
  - the T3 decisions;
  - the `CWF_ACCEPT_UNPUSHED` waiver;
  - the T4 prompt answers;
  - the FR3/FR5 results;
  - the D2 manual privacy run;
  - the T6 and final `validate` output;
  - the migration report and scope check;
  - the start-seal range;
  - the CwF defects;
  - the deviations, including that this task migrates itself despite INSTALL step 7, because v2.0.328 refuses v2.1 at f-.

  Then run `cwf-checkpoint-commit 35 f --message-file=<scratch> --co-developed-by='Claude Opus 5.5 claude-opus-5-5'`.

`cwf-update-328.sh`: fixed literals only, structured like `cwf-update-322.sh`.
```sh
#!/bin/sh
# Task 35: owner-run CwF update v1.1.201 -> v2.0.328. Own terminal, Claude Code closed.
set -eu
D=/var/tmp/dcfh-task35-cwf
F=$D/fr0-328
C=~/repo/coding-with-files
V=v2.0.328
R=9417d9c334c609201a3833ff17cb68f6d0e4a93e
cd <repo>
stop() { echo "STOP: $*"; exit 1; }
CWFP=".cwf .cwf-skills .cwf-rules .cwf-agents .githooks .claude/settings.json .claude/skills .claude/agents .claude/rules .gitignore .gitattributes CLAUDE.md"

# --- Preconditions (nothing changes until all pass) ---
for f in head.txt git-config.txt git-hooks.txt claude-links.txt settings.local.json; do
    [ -f "$F/$f" ] || stop "FR0 record missing: $f"
done
if env | grep -q '^GIT_'; then env | grep '^GIT_'; stop "GIT_* variables set"; fi
if env | grep '^CWF_' | grep -qv '^CWF_ACCEPT_UNPUSHED='; then env | grep '^CWF_'; stop "unexpected CWF_* variables set"; fi
[ "$(git rev-parse --abbrev-ref HEAD)" = feature/35-update-cwf-to-v20328 ] || stop "wrong branch"
[ "$(git rev-parse HEAD)" = "$(cat "$F/head.txt")" ] || stop "HEAD moved since the FR0 record"
grep -qx 'cwf_version=v1.1.201' .cwf/version || stop "installed CwF is not v1.1.201"
[ -z "$(git status --porcelain --untracked-files=all | grep -v -E '^\?\? \.cwf/(task-stack|task-stack\.lock|sandbox-violations\.log)$')" ] || { git status --short; stop "repo tree not clean"; }
[ "$(git -C "$C" rev-parse "$V^{commit}")" = "$R" ] || stop "clone's $V is not $R"
[ "$(git -C "$C" rev-parse HEAD)" = "$R" ] || stop "clone HEAD is not $R"
[ -z "$(git -C "$C" status --porcelain --untracked-files=no)" ] || stop "clone has uncommitted changes"
git -C "$C" fetch --quiet origin || stop "fetch of CwF origin failed"
if git -C "$C" merge-base --is-ancestor "$R" origin/main; then
    RT=$(git -C "$C" ls-remote origin "refs/tags/$V*" | grep "refs/tags/$V^{}\$" | cut -f1)
    [ "$RT" = "$R" ] || stop "origin's $V tag does not name $R"
elif [ "${CWF_ACCEPT_UNPUSHED:-0}" = 1 ]; then echo "NOTE: $R not on origin; accepted via CWF_ACCEPT_UNPUSHED=1"
else stop "$V not on origin/main: push it, or re-run with CWF_ACCEPT_UNPUSHED=1"; fi
[ ! -e "$D/update-328.log" ] || mv "$D/update-328.log" "$D/update-328.log.$(date +%s)"

# --- Update (answer any K/I/abort prompt with: abort) ---
set +e
script -q -e -c "CWF_SOURCE=file://~/repo/coding-with-files .cwf/scripts/cwf-manage update $V" "$D/update-328.log"
RC=$?
set -e
[ "$RC" = 0 ] || stop "cwf-manage update exit $RC (log: $D/update-328.log)"
trap 'echo "STOP: unexpected exit in the post-update checks; treat as an update/check STOP"' EXIT

# --- Mechanical checks (plain git; no CwF code runs) ---
# shellcheck disable=SC2086
git add -- $CWFP
git add -f -- .cwf/version
T=$(git write-tree)
echo "$T" > "$D/tree-328.txt"
grep -qx "cwf_sha=$R" .cwf/version || stop ".cwf/version cwf_sha is not $R"
REL=$(git rev-parse -q --verify refs/cwf/install/release || true)
[ -n "$REL" ] || stop "refs/cwf/install/release missing"
[ "$(git rev-parse "$REL^{commit}")" = "$R" ] || stop "refs/cwf/install/release is not $R"
for p in skills rules agents; do
    [ "$(git rev-parse "$T:.cwf-$p")" = "$(git -C "$C" rev-parse "$R:.claude/$p")" ] || stop ".cwf-$p differs from release .claude/$p"
done
git fetch --quiet --no-tags "$C" "$R"
git diff --name-status "$R:.cwf" "$T:.cwf" > "$D/cwf-tree-diff-328.txt"
if grep -v -E '^[AM][[:space:]](version|migration-backup/.*|task-stack|task-stack\.lock|\.update\.lock|sandbox-violations\.log|changeset-review-capture\.log|tool-check/(bash|agent-scope)/settings\.json|tool-check/[^/]+/settings\.local\.json)$' "$D/cwf-tree-diff-328.txt"; then
    stop ".cwf differs from the release beyond kept files (see $D/cwf-tree-diff-328.txt)"
fi
{
  git diff --cached HEAD -- .claude/settings.json CLAUDE.md .gitignore .gitattributes .githooks
  echo "=== .claude links"; find .claude/skills .claude/agents .claude/rules -maxdepth 1 -printf '%p -> %l\n' | sort | diff "$F/claude-links.txt" - || true
  echo "=== git config"; git config --local --list | diff "$F/git-config.txt" - || true
  echo "=== .git/hooks"; find .git/hooks -maxdepth 1 -type f -printf '%m %p\n' | sort | diff "$F/git-hooks.txt" - || true
  echo "=== settings.local.json"; cmp .claude/settings.local.json "$F/settings.local.json" && echo unchanged
} > "$D/review-328.diff" 2>&1
git status --porcelain --untracked-files=all > "$D/status-328.txt"
grep '^cwf_source=' .cwf/version
trap - EXIT
echo "Read $D/review-328.diff in full before starting Claude Code."
echo "ALL CHECKS PASSED (release $R). Staged, not committed."
```

**If it fails** (keep Claude Code closed):
- **Precondition `STOP`:** nothing changed. Fix the cause and re-run.
- **Update or check `STOP`:** follow the runbook step-2 failure list. Where it routes to "Undoing an uncommitted upgrade", run its lines with hooks disabled, either by prefixing each `git` with `-c core.hooksPath=/dev/null` or by using `git restore`, so no unreviewed `post-checkout` runs. Then re-run once; v1.1.201 does not resume.
- **Second failure:** runbook § "Recovering an install stuck on an old `cwf-manage`", using a second literal script written then.

## Undo
Newest first, as revert commits:
1. the Part F commits and seals;
2. the start seal;
3. the mechanical commit;
4. the judgement commit;
5. then the runbook's "Undoing a committed upgrade" for T6.

Before T6, run "Undoing an uncommitted upgrade" with hooks disabled and Claude Code closed.

## Test Coverage
See e-testing-plan.md.

## Validation Criteria
See e-testing-plan.md. FR2 and FR3 are checked by the script, T6 and the final `validate`.

## Scope Completion
The migration of the other 34 tasks is out of scope by plan (b- Constraints) and tracked through FR7. This task's own migration is in scope (c- D6).

## Validation
- [x] Plan review (4 lenses). Applied:
  - **improvements:** FR0 reduced to what git doesn't hold, under `/var/tmp`; T6 reads the script's output instead of redoing it;
  - **security:** undo with hooks off, the exclude names validated and quoted, the `CWF_*` guard, and the owner reads the D5 patch first;
  - **misalignment:** agent-run `--write` behind its permission prompt (the TTY fact corrected), exit-2 resume, the INSTALL step-7 deviation recorded, and `cwf-checkpoint-commit` arguments;
  - **robustness:** placeholders kept out of the scope checks and staging by explicit path, the reviewed tree pinned (`tree-328.txt`), FR0 existence checks, stable link/hook listings, an EXIT trap, the origin-tag check restored, the release ref required, log rotation, and the undo order including the start seal.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: T3 owner decisions before T4

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
All steps were done. Results and deviations are in f-.

## Lessons Learned
The script allowed an untracked `.cwf/task-stack.lock`, but the old updater did not, so the first run stopped. A pre-check must be at least as strict as the tool it guards.
