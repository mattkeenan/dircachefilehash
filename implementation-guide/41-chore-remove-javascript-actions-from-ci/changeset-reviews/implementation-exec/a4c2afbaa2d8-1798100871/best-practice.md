<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 41
     Window start: a4c2afbaa2d8a82c6634ed07d005d651977b767f   Run key: a4c2afbaa2d8-1798100871
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: declined — minor; FR9 keeps the repair, as the old hook did. It is now shown first, and the project has no repair waiting, so it can only touch new code (Useful)
- best-practice-2: applied — important; the first half of the option: g- records the hook's absolute time with warm caches. The scan stays on the hook's list, because the owner chose the whole list for every Go or module change; the owner is told the time and can shorten the list, which is one line (Correct)
- best-practice-3: applied — minor; the README names the hook setting and the two tools (Useful)

## What I checked

I read the whole changeset, then the committed `.githooks/pre-commit`, `Makefile`, `.github/workflows/ci.yml`, `.golangci.yml`, `README.md` and the f- phase file. I listed all nine source directories and searched the Go, agentic-saas, software-design, product-development and claude-code (`best-practice-analysis`) ones for hook, CI, Makefile and supply-chain terms.

These sources apply, and I read the relevant parts:
- `~/analysis/golang-best-practice/best-practice-analysis/pre-commit-hooks.md`, `code-analysis.md`, `project-organization-design.md` (Makefile and CI sections), `security-implementation.md` (scanning and dependencies)
- `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/process-conventions.md` and `testing-conventions.md`
- `~/analysis/software-design-best-practice/best-practice-analysis/simplicity.md` and `existing-systems.md`
- `claude-md-requirements.md` (claude-code) and `quality-criteria.md` (requirements)

The changeset has no Perl, SQL or Go code. From the file listings, the Postgres and Perl sources have nothing to apply. I did not open them, nor the two claude-code explainers, which cover skills and session cost.

I ran nothing. Where I mention timing, it is the f- phase's own figure.

## Where the changeset agrees with the sources

- **One definition, two callers.** Both use the same `make` targets and the same `.golangci.yml`, as `pre-commit-hooks.md` asks ("One config, two callers"). Every shared hook check also runs in CI.
- **Race detector, vulnerability scan and `go mod verify` in CI**, as `code-analysis.md` and `security-implementation.md` ask.
- **Partly staged files are refused before any repair**, and names are passed NUL-separated.
- **All checks run after a failure** (`make -k`), and a check that cannot run fails. `process-conventions.md` ("Build the Pre-Commit Gate to Fail Closed and Stay Fast") asks for both.
- **The old form goes in the same change**: gopls, `--all` and the hook's own copies of the checks. The backlog entries still describing the old hook are scheduled for retirement in j-.

## Differences I considered and did not raise

- **Missing tools now fail the hook.** `pre-commit-hooks.md` says to warn; `process-conventions.md` says not to accept a check that exits 0 when it cannot run. The sources conflict, and d- records the choice with a reason.
- **CI's race run uses `-short`, while the Go sources use the full suite.** The non-benchmark tests that `-short` skips drive a built `dcfh` binary, which `-race` on the test process does not instrument. The one that builds its binary with `-race` (`cmd/dcfh/interruption_test.go:230`) still runs through `make test`. Little is lost.
- **Tool versions can differ between hook and CI.** `pre-commit-hooks.md` asks for the same versions. b- lists this as an accepted difference.
- **Shell steps instead of the `uses:` actions in the sources' examples.** This is the owner's stated goal.
- **`set -e` without `-u` or `pipefail`.** The hook has no pipelines. If the staged-file listing failed, the repairs would be skipped but the checks would still run.

## Findings

1. **`go fix` still rewrites files that are not part of the commit**

   `.githooks/pre-commit:31` runs `go fix ./...` over the whole module. The guard above it checks only the staged files for unstaged changes. A Go file outside the commit that holds unfinished work can therefore be edited in place.

   `process-conventions.md` ("Build the Pre-Commit Gate…") says to auto-fix only guaranteed-equivalent rewrites, naming `gofmt`, and to refuse when the file has unstaged hunks. `pre-commit-hooks.md` ("Keep the Hook Honest") says not to surprise the committer.

   In mitigation, the old hook did the same, `pre-commit-hooks.md` has `go fix ./...` in its own ladder, the diff is now printed first, and b- accepts the behaviour. What is new is that `fix-check` is on the hook's list, so a waiting repair is caught anyway.

   Option: drop the rewrite and let `fix-check` refuse the commit and print the diff. That removes a line and a side effect. It costs the developer one manual `go fix ./...`.

   Grade: Correct, minor

2. **The hook's whole-project list is slower than the sources' limit for a commit gate**

   Every commit touching a Go or module file runs `fix-check lint vulncheck test-race` on the whole project (`.githooks/pre-commit:38`). f- records 17 s for CI's list, which is this list plus `lint-config`.

   - `pre-commit-hooks.md` says "Sub-10-second gates get kept; slow ones get `--no-verify`'d".
   - `process-conventions.md` says to scope the race tests to changed packages, to run `govulncheck` only when `go.mod` or `go.sum` changes, and to stay around a second.

   The owner agreed to run the whole list, and NFR1 allows up to 10 s more than the old hook, so this is a trade-off to confirm and not a defect. The NFR1 limit is relative to the old hook, so it can pass while the total stays above the sources' figure.

   Option: record the absolute warm-cache time in g-. If it is above 10 s, `vulncheck` is the first candidate to leave the hook's list for commits without module changes, since CI scans every push. The loss is that a newly published vulnerability on unchanged code would show at the push instead of the commit. Because that weakens a security check, I list this finding under `security:` for the owner to decide.

   Grade: Efficient, important

3. **What the hook and CI now require is not documented for contributors**

   `pre-commit-hooks.md` ("Make opt-in trivial", "Version the hook") asks for a `make install-hooks` target and a line in the README or CONTRIBUTING. The project has neither. `README.md:174-176` still tells contributors only that `go build ./...` and `go test ./...` must pass.

   The gap is older than this task, but the task makes it matter more. CI now also fails on a waiting `go fix` repair and on a data race. The hook now refuses Go commits when `golangci-lint` or `govulncheck` is missing. The old hook printed an install-free command for the scanner; now `make` reports only that the file was not found. The setup notes are in a `Makefile` comment, which `make help` does not show.

   Option: change the README sentence to name `make generate` and `make -k fix-check lint vulncheck test-race`, the two tools those need, and `git config core.hooksPath .githooks`.

   Grade: Useful, minor

```cwf-review
state: findings
findings: 3
security: 2
summary: hook and CI share one set of checks as the sources ask; open points are go fix editing files outside the commit, a whole-project commit gate likely above the 10-second guideline, and no contributor setup notes for the tools now required
```