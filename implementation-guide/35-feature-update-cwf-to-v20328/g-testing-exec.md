# Update CwF to v2.0.328 - Testing Execution
**Task**: 35 (feature)

## Task Reference
- **Task ID**: internal-35
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/35-update-cwf-to-v20328
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Owner decision on TC-R1

## Test Results

### Functional Tests

| Test | Result | Evidence |
|------|--------|----------|
| TC-1 version and source | PASS | `cwf-manage status`: v2.0.328, read-tree, `9417d9c3…`; `CWF_ACCEPT_UNPUSHED=1` used |
| TC-2 provenance | PASS | skills, rules and agents tree ids equal the release; `refs/cwf/install/release` = `R`; `.cwf` differs only by `version`; commit tree = `tree-328.txt` |
| TC-3 one upgrade commit, linear | PASS | only `bebdd47e` touches `.cwf/version`; no merge commits |
| TC-4 install integrity | PASS | `fix-security` exit 0; `validate: OK`. Phase-set notices remain (35 tasks without a record, extra files in tasks 14 and 30): reported, not violations |
| TC-5 repo gate blocks | PASS | on a clean tree, golangci-lint refused the probe (gosec G104); HEAD unchanged. The f- attempt was invalid, see f- |
| TC-6 CwF parts fail closed | PASS | run in f-: `90-task35-fail: exit 1` on a non-Go commit |
| TC-7 normal commit passes | PASS | `b568930e` and `82180b68`, with dispatcher and gate output |
| TC-8 post-checkout | PASS | `main` and back without error; stack top is 35; tree clean. Permissions needed `fix-security`, see Notes |
| TC-9 local content kept | PASS | `CLAUDE.md` changes only inside the preamble; `.gitignore` and `.gitattributes` gain only CwF lines; settings changes listed in f- T6; `settings.local.json`, git config and `.git/hooks` unchanged; new `.claude` links are all `cwf-*` |
| TC-10 config keys | PASS with deviation | `exclude-paths.cap` present and all old keys absent. `phase_config` is absent by the f- deviation, though TC-10 expects it |
| TC-11 carry-overs | PASS with note | three entries added, the dcfhfix entry gone, comment present. `backlog-manager validate` shows more CHANGELOG errors than the plan knew of; the file is untouched by this task |
| TC-12 task migration | PASS | ten headers at 2.2; scope check clean; `validate` after the mechanical commit showed only the two violations Part F then cleared |
| TC-13 start seal | PASS | `15cfea56`, start `403f12ef…`, end `ce5d50ed` |
| TC-14 f- closes under sealed review | PASS | two rounds (84 and 35 lines), no CwF tree in either; closed as `fc29c130` with no hand edit to a seal or record |

### Non-Functional Tests

| Test | Result | Evidence |
|------|--------|----------|
| TC-R1 Go regression | **FAIL**, not caused by this task | see Test Failures |
| TC-S1 no edits in CwF trees | PASS | empty diff from `bebdd47e` over the four trees |
| TC-S2 hooks off during undo | N/A | no undo ran |

No probe file, hook part or commit is left in the tree or history.

## Test Failures
**TC-R1.** `.githooks/pre-commit --all` stops at gopls, on the known darwin-only errors (Task 34 g-). As planned, the tools were run directly:
- golangci-lint: 0 issues; `go vet`: clean; `go test -race -short ./...`: all packages pass; `make build`: succeeds.
- **govulncheck: fails.** Four vulnerabilities in go1.27.4: GO-2026-7052, -7039, -7038 and -7037. All are fixed in go1.27.5; -7052 also needs `golang.org/x/net` v0.64.0.

Reproduce with `govulncheck ./...`. This task changes no `.go` file, `go.mod` or `go.sum`. The effect is that the pre-commit gate refuses every commit that stages Go files until the toolchain moves. Logged as "Move to Go 1.27.5 and x/net v0.64.0 for four vulnerabilities" (High).

**Owner decision** (2026-12-20): accepted; the Go upgrade is done in its own task.

## Notes
- Switching branches resets the modes of CwF's files, so `validate` reports permission violations until `cwf-manage fix-security` runs (117 files here).
- No code, docs or tests changed in this phase, so the testing-exec changeset is empty (0 lines) and no reviewer was launched.

## Coverage Report
No product code changed, so there are no new Go tests. Every b- acceptance criterion maps to a test above.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout
**Blockers**: None

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Lessons Learned
Piping govulncheck through `tail` hid its failing exit status at first. Check the exit status before trimming output.
