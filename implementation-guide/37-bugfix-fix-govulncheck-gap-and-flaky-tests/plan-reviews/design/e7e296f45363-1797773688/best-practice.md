<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: design   Task: 37
     Window start: dd1e2efe1669210d0fe134f7c8932a3cc1a2145f   Run key: e7e296f45363-1797773688
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; one test now closes both stuck processes at once (Efficient)

I reviewed the design plan, the late AC7 edit in the requirements plan and the changeset, against the Go and software-design best practices. One finding, minor.

**What I read**
- Best practice, read in full: `pre-commit-hooks.md` and `context-implementation.md` (golang); `decisions.md`, `interfaces.md` and `simplicity.md` (software-design).
- Best practice, read in part: `security-implementation.md`, `testing-implementation.md` and `testing-requirements.md` (golang). I also searched the golang set for cancellation, scanner and flaky-test guidance.
- Code: `pkg/wire_client.go`, `pkg/wire_transport.go`, `pkg/walker_wire.go`, `.githooks/pre-commit`, `.github/workflows/ci.yml`, `go.mod`, and part of `render_test.go`.
- Not opened: the Postgres, Perl, claude-code, product-development, agentic-saas and requirements sources this round, and the seven source-history files. Nothing below rests on them.

**Last phase's finding**
Applied. The marker names the best-practice lens. AC7 now ends a request's context while it waits behind another, and the design checks the context after the request's turn comes, which matches.

**What agrees with the sources**
- **Hook**: it warns and continues when the scanner is missing, and CI repeats the check. Both follow `pre-commit-hooks.md`. The hook and CI may run different scanner versions, which that source advises against, but NFR4 accepts this and says CI decides.
- **CI scanner**: a fixed version is stricter than the `@latest` in `security-implementation.md`. I checked one risk: `go run pkg@version` still honours the `toolchain` line in this repository's `go.mod` (`cmd/go/internal/toolchain/select.go`, Go 1.27.5). So the scanner is built with Go 1.27.5 even if the runner starts with an older Go.
- **Cancellation**: `context.AfterFunc` replaces a hand-written goroutine with the standard library's own routine. Dropping an unused context parameter fits "reveal as little as possible" in `interfaces.md`.
- **Viewer tests**: waiting for the first drawing instead of retrying on a timer removes the time dependence that `testing-requirements.md` names as a cause of flaky tests.
- **Decisions**: alternatives, costs and consequences are recorded, as `decisions.md` asks.

## Findings

1. **The two stuck-process tests wait one after the other on every Go commit**
   "Constraints", Cost, says two new tests each wait out the 2-second limit and add about 5 seconds to `pkg`'s tests. The hook runs that suite with `go test -race -short ./...` on every commit that stages Go files. `~/analysis/golang-best-practice/best-practice-analysis/testing-requirements.md` ("Anti-Pattern 4: Slow Tests") advises running slow tests in parallel, and `pre-commit-hooks.md` ("Keep the Hook Honest") wants a fast gate. `t.Parallel()` will not work if these tests install the fake ssh as `pkg/ssh_auth_test.go` does (line 160), because Go does not allow it in a test that calls `t.Setenv`.
   Fix: put both cases of AC8 (closed directly, and closed after a cancelled request) in one test. Start both processes, close them at the same time, and check each result separately. The waits then overlap, at about 2 seconds instead of 4, and the real limit is still tested. If that makes the test harder to read, keep two tests and say in the plan that the cost is accepted.
   Grade: Efficient, minor

```cwf-review
state: findings
findings: 1
summary: two new tests that each wait out the 2-second ssh kill limit run one after the other, adding about 5 seconds to every Go commit's hook run; closing both stuck processes at the same time in one test would roughly halve that
```