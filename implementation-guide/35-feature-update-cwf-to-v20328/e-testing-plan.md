# Update CwF to v2.0.328 - Testing Plan
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Show that:
- the upgrade is the release it claims to be;
- this task migrated cleanly to v2.2 and has a confirmed start;
- both hook sets run and fail closed;
- local content survived;
- the config and the carry-overs are current;
- f- closes under sealed review;
- the Go project is unaffected.

## Test Strategy
### Test Levels
- **Mechanical:** the owner script's checks (`cwf-update-328.sh`), CwF's `fix-security`/`validate`, and the migration's report and scope check.
- **Integration:** real `git commit`/`git checkout` runs through the hook chain, and the sealed f- review and closure.
- **Regression:** the repo's pre-commit gate with `--all`, plus `make build`.

### Coverage
Every b- FR acceptance criterion maps to at least one TC below. There are no new Go tests, because no product code changes. "Pre-test SHA" means `git rev-parse HEAD` recorded before a probe. After every probe, HEAD equals that SHA, the probe files are removed, and `git status` is clean, ignoring sandbox placeholders.

## Test Cases
### Functional Test Cases
- **TC-1: Version and source (FR1, NFR2)**
  - **Given**: the T6 upgrade commit.
  - **When**: `.cwf/scripts/cwf-manage status` runs and `.cwf/version` is read.
  - **Then**:
    - v2.0.328 is reported;
    - `cwf_ref=v2.0.328`, `cwf_method=read-tree`, `cwf_sha=9417d9c334c609201a3833ff17cb68f6d0e4a93e`;
    - the script output shows the `CWF_ACCEPT_UNPUSHED` note, or the origin-tag check passing.
- **TC-2: Release provenance (FR3)**
  - **Given**: the script run.
  - **When**: its output, `cwf-tree-diff-328.txt` and `tree-328.txt` are read.
  - **Then**:
    - `ALL CHECKS PASSED` was printed;
    - the `.cwf-{skills,rules,agents}` tree ids equal `R:.claude/*`;
    - `.cwf` differs only by kept files;
    - `refs/cwf/install/release` = `R`;
    - `git write-tree` before the T6 commit equalled `tree-328.txt`.
- **TC-3: One upgrade commit, linear (FR2)**
  - **When**: `git log --format=%h 403f12ef..HEAD -- .cwf/version` and `git log --merges 403f12ef..HEAD` are run.
  - **Then**:
    - exactly one commit touches `.cwf/version`, or two on the bootstrap fallback;
    - there are no merge commits;
    - `status-328.txt` lists only FR2 paths;
    - after T6, `git status --short` over the FR2 paths shows only runtime files and placeholders.
- **TC-4: Install integrity (FR3)**
  - **When**: `fix-security` runs after T6, then `validate` at T6 and again at F5.
  - **Then**:
    - `fix-security` exits 0;
    - the F5 `validate` has no sha256, missing-file, permission, hook or config-key line;
    - phase-set and backlog lines are fixed or owner-accepted;
    - the v2.1-format line (34 tasks) is accepted and deferred to FR7.
- **TC-5: Repo gate still blocks (FR4)**
  - **Given**: F1 is applied, `command -v golangci-lint` succeeds, and the pre-test SHA is recorded.
  - **When**: a new staged `pkg/zz_task35_lint.go` holding a deliberate golangci-lint finding (e.g. an unchecked error) is committed.
  - **Then**: the commit is refused, and the output names golangci-lint as the cause.
  - **Cleanup**: unstage and delete the file; HEAD equals the pre-test SHA.
- **TC-6: CwF parts run on non-Go commits and fail closed (FR4)**
  - **Given**: F1 is applied, the pre-test SHA is recorded, and a temporary executable `.githooks/pre-commit.d/90-task35-fail` containing `exit 1` exists (unstaged).
  - **When**: a temporary non-Go file `zz-task35-probe.txt` is staged alone and committed.
  - **Then**: the commit is refused and the dispatcher names `90-task35-fail`. That shows the dispatcher runs before the gate's no-Go early exit.
  - **Cleanup**: remove the part and the file. If the commit landed, the TC failed: record it, then `git reset --hard <pre-test SHA>`, after checking that nothing else changed.
- **TC-7: Both hook sets pass on a normal commit (FR4)**
  - **When**: the F6 `cwf-seal work` commit runs.
  - **Then**: it succeeds, with the dispatcher's parts and the gate's output visible.
- **TC-8: post-checkout follows the task stack (FR4)**
  - **When**: `git checkout main`, then `git checkout feature/35-update-cwf-to-v20328`.
  - **Then**:
    - the `post-checkout` parts run without error;
    - the task stack's top is 35 afterwards;
    - the tree is clean.
- **TC-9: Local content kept (FR5)**
  - **Given**: `review-328.diff` and the T6 notes.
  - **Then**:
    - `CLAUDE.md` changes only between the `CWF-PREAMBLE` markers;
    - `.gitignore` and `.gitattributes` gain only CwF lines;
    - every `.claude/settings.json` change is listed by category and owner-accepted;
    - `settings.local.json` is "unchanged";
    - `.git/config` and `.git/hooks` show no unaccepted change;
    - the `.claude` link diff shows only `cwf-*` links pointing into the CwF trees.
- **TC-10: Config keys (FR6)**
  - **When**: `cwf-project.json` is read after F2.
  - **Then**:
    - `security.review.exclude-paths.cap` and `phase_config` are present;
    - `max-lines-exclude-paths`, `wf_step_config`, `source-management` and `workflow.closure` are absent;
    - TC-4's `validate` shows no config-key line.
- **TC-11: Carry-overs (FR7)**
  - **When**: `backlog-manager list --all-items` runs and `.gitattributes` is read.
  - **Then**:
    - the two carried entries and the v2.2 migration entry exist;
    - the dcfhfix entry is gone;
    - `.gitattributes` has a comment above `implementation-guide/** text=auto eol=lf`;
    - `backlog-manager validate` reports no new error. The CHANGELOG-002 error predates this task.
- **TC-12: Task migration (c- D6)**
  - **When**: T7–T9 run.
  - **Then**:
    - every exclude name matched the pattern;
    - the report showed no open item;
    - the post-`--write` scope check listed only the task-35 directory and `.migrations/`;
    - the phase files' headers read `2.2`;
    - `context-manager hierarchy 35` prints `Format: v2.2`;
    - `validate` passes after the mechanical commit.
- **TC-13: Start seal (FR8)**
  - **When**: T10 runs.
  - **Then**:
    - the refusal proposed `403f12ef88ab2253f5ef9c6ea5b4b2b5a3d3a5d0`;
    - the listed range is the a–e, upgrade, judgement and mechanical commits only;
    - after the owner runs the line, `git log --grep='^CwF-Seal:' -1` shows a start seal with `CwF-Start: 403f12ef…`.
- **TC-14: f- closes under sealed review (FR8)**
  - **When**: the f- round(s) and then `cwf-checkpoint-commit 35 f` run.
  - **Then**:
    - the round's changeset holds only the follow-up commit (plus e-);
    - the CwF trees are not in it;
    - it is under the cap;
    - closure succeeds with no hand edits to any seal, record or report.

### Non-Functional Test Cases
- **TC-R1: Go regression.** `.githooks/pre-commit --all` passes and `make build` succeeds. If the known darwin gopls noise (Task 34 g-) appears, run golangci-lint, build, vet and the tests directly.
- **TC-S1: No edits inside the CwF trees (NFR1).** `git diff --stat <T6>..HEAD -- .cwf .cwf-skills .cwf-rules .cwf-agents` shows nothing beyond tool-written runtime state, and `script-hashes.json` has no change after T6.
- **TC-S2: Hooks off during undo.** If any undo ran, record that it used `-c core.hooksPath=/dev/null` or `git restore`.

## Test Environment
### Setup Requirements
- The FR0 record and script outputs in `/var/tmp/dcfh-task35-cwf/`.
- The owner's terminal for the update; Claude Code session 2 from T6 on.
- No dcfh corpus: no product behaviour changes.

### Automation
- The owner script, CwF's `validate`/`fix-security`, the migration's report mode and the repo's pre-commit gate.
- TC-5, TC-6 and TC-8 are manual probes with explicit cleanup.

## Validation Criteria
- [ ] TC-1 to TC-14 pass, or each failure is recorded with an owner decision
- [ ] TC-R1 and TC-S1 pass (and TC-S2 if an undo ran)
- [ ] No probe file, part or commit is left in the tree or history

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec (after d- Part T)
**Blockers**: d- T3 owner decisions before the update

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-14 and TC-S1 pass, TC-10 with a deviation. TC-S2 did not apply. TC-R1 failed and the owner accepted it. Details are in g-.

## Lessons Learned
TC-5 needed two conditions the plan did not state: a clean tree, and network access for govulncheck. A test that expects a refusal must check which tool refused.
