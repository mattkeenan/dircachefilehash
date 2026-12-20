# Update CwF to v2.0.328 - Requirements
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Define what a correct, reviewable CwF v1.1.201 → v2.0.328 upgrade must leave behind in this repo.
- "Runbook" means `INSTALL.md` § "Upgrading an existing install" at `v2.0.328`.
- "First attempt" means the deleted task 35 (backups in `/var/tmp/dcfh-task35-cwf/`).
- "Release commit" `R` = `9417d9c334c609201a3833ff17cb68f6d0e4a93e`, the commit the clone's `v2.0.328` tag names.

## Functional Requirements
### Core Features
- **FR0 — Pre-flight**: before the update runs:
  - the CwF CHANGELOG entries for v1.1.202–v2.0.328 are read, with v2.0.321–328 in full because the first attempt covered up to v2.0.320. Each change that affects this repo is recorded in the design (runbook step 1). In particular, the design confirms that v2.0.328 no longer has the two blockers that stopped the first attempt: unrecordable round records (fixed in v2.0.322) and the ambiguous window end (replaced by sealed review in v2.0.324/326). If either remains, the task stops before the update;
  - all Task 35 wf files are committed;
  - a whole-repo `git status --short --untracked-files=all` is empty apart from CwF runtime files (the runbook's undo-section exclusion list) and sandbox placeholders. The first attempt's seven dangling untracked `.claude/agents/cwf-*` symlinks are removed first;
  - leftovers of the first attempt in `refs/cwf/` (`refs/cwf/35/*` round refs, and `refs/cwf/install/{release,previous}` naming v2.0.322/v2.0.321) are listed. The owner decides whether to keep or remove them before the update, since the new task 35 would share the `refs/cwf/35/` namespace;
  - a pre-upgrade record is saved to the scratch dir:
    - `git config --local --list`;
    - a listing of `.git/hooks/` and of the `.claude/{skills,agents,rules}/cwf-*` links;
    - copies of `CLAUDE.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json`, `.claude/settings.local.json` and `.githooks/pre-commit`.
- **FR1 — Installed by the supported route**: `.cwf/version` names `cwf_version=v2.0.328`, `cwf_ref=v2.0.328`, `cwf_method=read-tree` and `cwf_sha=R`. The install comes from `cwf-manage update v2.0.328`, run with `CWF_SOURCE=file://~/repo/coding-with-files`. The bootstrap installer is used only in the cases listed in the runbook's § "Recovering an install stuck on an old `cwf-manage`".
- **FR2 — One upgrade commit**: everything the update changes lands on the task branch in one commit: the runbook's step-3 staging (`.cwf*` trees, `.githooks`, `CLAUDE.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json`, `.cwf/version`), plus the tracked `.claude/{skills,agents,rules}/cwf-*` entries. Repo-owned follow-up changes (hook reconciliation, config keys, carry-overs, wf files) go in separate commits.
  - AC: before the upgrade commit, a whole-repo `git status --short --untracked-files=all`, compared with FR0's, shows changes only in the paths above.
  - AC: after it, `git status --short -- .cwf .cwf-skills .cwf-rules .cwf-agents .claude .githooks CLAUDE.md .gitignore .gitattributes` shows nothing outside the runbook's runtime-file exclusions and the sandbox placeholders.
- **FR3 — Install integrity and provenance**, in runbook order:
  - AC: before the commit, `.cwf-skills`, `.cwf-rules` and `.cwf-agents` have the same tree ids as `R:.claude/{skills,rules,agents}`, and `.cwf` differs from `R:.cwf` only in kept files: `version`, plus the runtime files of the runbook's `clean -e` list (task stack and its lock, `.update.lock`, both logs, the tool-check settings). `refs/cwf/install/release`, if the update writes it, equals `R`.
  - AC: after the upgrade commit is on the branch (runbook step 5), `cwf-manage fix-security` exits 0. Then `cwf-manage validate` (step 6) is judged by category:
    - must be clean: sha256, missing-file, permission, hook and config-key lines;
    - fixed, or accepted by the owner: phase-set and backlog lines;
    - accepted, and deferred to FR7: the v2.1-format line.
- **FR4 — Both hook sets run**: `core.hooksPath` stays `.githooks`. On every commit, Go or not, the repo's own gate and CwF's hook parts (`pre-commit`, `commit-msg`, `post-checkout`) all run, and a failure in either blocks the commit. Which route provides that is a design choice: the dispatcher line in our own `.githooks/pre-commit`, or our gate moved to a `pre-commit.d` slot behind CwF's stub.
  - AC: with only a non-Go file staged, a temporary failing `pre-commit.d` part blocks the commit. This shows that CwF's parts run despite the gate's no-Go early exit, and that their exit code reaches git.
  - AC: with `golangci-lint` confirmed on PATH, a new staged Go change containing a deliberate lint failure is blocked, and the output shows golangci-lint as the cause.
  - AC: both blocked-commit tests run from a recorded pre-test SHA. HEAD equals that SHA afterwards, the test files and part are removed, and `git status` is clean. A test that wrongly passes is reset, never kept.
  - AC: after switching to `main` and back, the task stack's top is task 35 and the tree is clean, which shows `post-checkout` ran.
- **FR5 — Changes outside the CwF trees are reviewed and local content kept**: `CLAUDE.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json`, `.claude/settings.local.json`, `.githooks/`, `.git/hooks/` and `.git/config` are each diffed against the FR0 record before the upgrade commit.
  - AC: changes appear only inside CwF-managed regions or lines, or the owner accepts them.
  - AC: every change to `.claude/settings.json` is listed and accepted by the owner. That includes, at least: `permissions.allow`/`deny`/`ask` (removals included), `defaultMode`, `additionalDirectories`, hook commands, `sandbox`, `env`, and MCP enable keys. `.claude/settings.local.json` is unchanged.
  - AC: `.git/config` gains no `core.fsmonitor`, filter driver or hooks-path key that the owner has not accepted. Any hook the update moves out of `.git/hooks/` is read before `.githooks` is staged.
- **FR6 — Config keys current**: `implementation-guide/cwf-project.json` uses the v2.0.328 key names. Today it still holds three old ones: `security.review.max-lines-exclude-paths` → `exclude-paths.cap`, `wf_step_config` → `phase_config`, and `source-management` (retired). Keys that v2.0.327/328 retire, such as the `workflow.closure` block, are not added. The renames are required even though v2.0.328 still reads the old names with a warning. FR3's config-key AC verifies this.
- **FR7 — First-attempt carry-overs and follow-ups**, BACKLOG changes through the backlog manager:
  - `.gitattributes`: the `# CwF-managed: LF line endings for task docs.` comment above `implementation-guide/** text=auto eol=lf`, unless the update writes its own;
  - add "Refresh stale sections of CLAUDE.md" and "Enable the privacy gate", with text from `task35-staged.patch`;
  - delete "Refresh stale dcfhfix example syntax in CLAUDE.md", which the first of those absorbs;
  - add an entry for the v2.1 → v2.2 phase-file migration (runbook step 7), which also covers `record-phase-sets`, to run in its own task after this one closes;
  - "Configure security.review.test-paths to exclude upstream-shipped CWF directories" (BACKLOG.md:136): retired at j- if f-'s changeset sets the CwF trees aside as derived-upstream. Otherwise it is kept and rewritten to the current key, `security.review.exclude-paths.cap`.
- **FR8 — f- closes under sealed review**:
  - the start refusal for the first task (runbook step 8) proposes task 34's squash `403f12ef` as the start; its commit count and paths are read before the owner confirms it;
  - every range has a review seal or an owner waiver seal;
  - AC: `cwf-checkpoint-commit 35 f` succeeds without hand edits to any seal, record or review report.

### User Stories
- **As the** repo owner **I want** the current CwF release installed through its own runbook **so that** later tasks use the current skills, review gates and hooks without a hand-built install.
- **As the** repo owner **I want** my pre-commit gate to keep running after the upgrade **so that** Go quality checks are not silently lost.

## Non-Functional Requirements
### Maintainability (NFR1)
- No repo-specific edits inside the CwF-owned trees. Repo-specific behaviour lives in repo-owned files: the `.githooks` gate, the `CLAUDE.md` project section, `cwf-project.json` and settings.

### Security (NFR2)
- **Source.** The runbook's § "Installing from a local clone" asks for a clone of upstream, at a fetched release tag, with no local commits.
  - The first two hold: the owner script checks that `cwf-git rev-parse 'v2.0.328^{commit}'` equals `R` in full, that `describe --exact-match HEAD` prints `v2.0.328`, and that `status --porcelain --untracked-files=no` is empty. Untracked task drafts in the clone are allowed, because a `file://` clone copies only committed objects.
  - "No local commits" and "on upstream" are waived. The owner's local CwF repo is the canonical source and GitHub trails it, so `CWF_ACCEPT_UNPUSHED=1` is used and recorded in f-. As a result, the tag→sha pin is the only provenance check.
- **Window between the update and the review.** While the update runs and until FR3/FR5 pass, Claude Code is either closed or makes no tool calls. Otherwise, a live session would run hooks from the unreviewed new `.cwf` tree. A new session starts only once the review is done, or the owner accepts that its hooks run unreviewed scripts, and that acceptance is recorded in f-.
- Hashes are never re-recorded to clear `validate`; a sha256 failure goes to the runbook's undo procedure.
- Owner-only routes (`cwf-seal waive`, start confirmation, `cwf-privacy-accept`, the update itself) are run by the owner in their own terminal. The agent only stages or prints them.

## Constraints
- The update runs in the owner's own terminal: Claude Code's sandbox makes `.claude/` read-only.
- Claude Code is restarted after the upgrade commit, before further CwF skills run.
- Failures follow the failure lists of runbook steps 2, 3, 5 and 6, which route to the undo sections only where they say so. A part-way stop is re-run, and exit 5, "Invalid ref" or a dirty tree have their own remedies.
- The v2.2 migration is out of scope: the release requires it to be its own task, after the upgrade task closes.
- No product code changes, no push, no merge to main, and linear history (no merge commits).
- No change to the CwF clone.

## Decomposition Check
- [ ] **Time**: <1 day
- [ ] **People**: owner + agent, one sequence
- [ ] **Complexity**: one concern; hook and config reconciliation are part of the upgrade
- [x] **Risk**: the update is high-risk but isolated by the runbook's undo procedures
- [ ] **Independence**: strictly sequential

One signal, so no subtasks.

## Acceptance Criteria
- [ ] All FR0–FR8 ACs pass. The repo's pre-commit gate (build, vet, test) passes on the upgraded branch.

## Validation
- [x] Plan review (4 lenses). Applied:
  - FR8 merged into FR7, and one `validate` AC by category (improvements);
  - source conditions named and waived explicitly, the window between the update and the review, whole-repo status, wider settings review, the dangling symlinks (security);
  - hook ACs that cannot pass vacuously and that clean up after themselves, the FR0 blocker check, the FR0 baselines, the runbook failure lists (robustness);
  - the hook route left to the design, the stale BACKLOG key, and the three old config keys stated (misalignment).
  - Not applied: dropping the lint AC (robustness needs it to stay non-vacuous); comparing against `refs/cwf/install/release` (it currently names v2.0.322 from the first attempt, so the clone's `R` is used).

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: FR0 owner decision on the first attempt's `refs/cwf/` leftovers, needed before f-

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Met, except that FR6's `phase_config` key is absent: the block was empty, so it was deleted. Evidence per criterion is in g-.

## Lessons Learned
FR6 asked for a key to exist without asking whether it did anything. Require the behaviour, not the key.
