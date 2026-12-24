<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 44
     Window start: 03552ad8e1970d4eab220f705d630a70ae529724   Run key: 03552ad8e197-1798148704
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; the reason goes into the error, escaped, and so into the debug log. The warnings stay as they are (Useful)
- best-practice-2: applied — minor; each error, and each value of fails, gets a subtest of its own (Simple)
- best-practice-3: applied — minor; wrapped again, with the comment in hashPool.Run (Simple)

- step-back: no — one finding, about a test case and not about the plan's shape; reversal: none

Best-practice review of the task 44 changeset, phase implementation-exec, first round. I found no correctness defect. There are three minor divergences.

## What I read

I read the whole changeset, all 3458 lines. I also read the live code around it: `pkg/hash_pool.go`, `pkg/pipeline_update.go`, `cmd/dcfh/dcfh.go`, `setupSignalContext` in `cmd/dcfh/root.go`, and part of `cmd/dcfh/update.go`.

I enumerated all nine source directories, then read the files that bear on a Go CLI change:

- **golang** (`~/analysis/golang-best-practice/best-practice-analysis/`): error-handling requirements, design and implementation; concurrency requirements, design and patterns; context-implementation; coding-best-practices; testing requirements and implementation; security-implementation.
- **software-design**: interfaces, simplicity, data, existing-systems, abstraction, decomposition, validation.
- **requirements**: quality-criteria, software.
- **agentic-saas**: go-conventions, testing-conventions, pitfalls.

I did not open the postgres, perl, claude-code and product-development files. The diff has no SQL, Perl, agent configuration or product-planning content. I also left the other files in the directories above unopened. My verdict covers only the sources I read.

## What agrees with the sources

- **Whose failure it is.** `errUnhashed` is an unexported sentinel, wrapped with `%w: %w` and matched with `errors.Is`. An unclassified error fails the run. This follows `go-conventions.md`, "Wrap Errors With `%w`", and `error-handling-design.md`.
- **Hash pool.** It has a bounded worker count, a cancel cause that carries the first error, and a deferred cancel. Only the sender closes the channel, and the abandoned-worker case is documented. I checked whether `context.Cause` could change what a Ctrl-C returns. It cannot, because `setupSignalContext` uses a plain `WithCancel`, so the cause stays `context.Canceled`.
- **Shared state.** `unreadPlaces` is guarded by a mutex with short critical sections. `linkTargets` is filled before the first send and only read afterwards, and its comment says so.
- **Strictness at the boundary** (`interfaces.md`). The code refuses a wrong digest count, another path, a hash that is not hexadecimal or is all zeros, and unexpected tool output. Remote text is escaped where it is output.
- **Tests.** `parseHashOutput` has a fuzz test whose expected values come from its own generator, not from the parser. Ordering is tested with `synctest`. Both remote kinds are compared with a local update.
- **`errors.AsType`.** `error-handling-implementation.md` advises against it, but only because it was unverified when that note was written. The module already used it in `pkg/update.go`, so this is not a finding.

## Findings

1. **The reason a remote file could not be hashed is thrown away, even from the debug log**

   In `pkg/walker_wire.go`, `wireHasher.HashOne` returns a bare `errUnhashed` when `d.Err` is set. The old code put `d.Err` into the error, so `debug=hash` showed it. Now the `[HASH-POOL] Hash failed` line in `keepOld` says only "the content could not be read" for every remote file. A permission error, a vanished file and a disk error look the same.

   `HashLink` has the same gap: a target that did not come over exactly reads like any other failure. The local path keeps its cause, because `judgeLocal` wraps it.

   The design (c-, Constraints) chose not to show remote text to the user, and I do not question that. It does not require losing the text from the debug log as well.

   - Sources: `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/go-conventions.md`, "Wrap Errors With `%w`, and Give Each Refusal Its Own Sentinel" ("Never discard the error"); `~/analysis/golang-best-practice/best-practice-analysis/error-handling-requirements.md`, Anti-Patterns 3 and 4.
   - Suggested fix: `fmt.Errorf("%w: %s", errUnhashed, SanitiseLabel(d.Err))`, and a short reason in `HashLink`. The sanitising is needed because `VerboseLog` prints its arguments as they are. The warnings do not change, since they are built from the path list only.

   Grade: Useful, minor

2. **A failure in `TestWhoseFailureItIs` does not say which error it was for**

   In `pkg/unhashed_test.go`, the test loops over eight errors and calls `changedSide` directly on the outer `t`. Every iteration therefore creates the same subtest names, `local/status` and `local/update`, which Go tells apart only as `#01`, `#02` and so on. If EIO were misclassified, for example, the output would be something like `local/update#02: update succeeded`, and the reader would have to count through the slice. This test pins the rule the whole change rests on.

   `TestStderrOfHashTool` has the same shape with its two `fails` values. `TestHashToolThatDoesNotFinish` and `TestRefusedHashes` already wrap each case in `t.Run(name, ...)`.

   - Sources: `~/analysis/golang-best-practice/best-practice-analysis/testing-implementation.md`, "Basic Table-Driven Pattern" (named subtests, informative failures); `testing-requirements.md` in the same directory ("Can I understand what failed from the test name alone?").
   - Suggested fix: wrap the loop body in `t.Run(err.Error(), ...)`, and the other in `t.Run(fmt.Sprintf("fails=%v", fails), ...)`.

   Grade: Simple, minor

3. **Two edited text blocks were not re-wrapped, and one of them is user-visible help**

   In `cmd/dcfh/update.go` line 49, the help line starting "Name the place in .dcfh/ignore to drop its entries" runs to well over 100 characters. The lines around it are wrapped at about 72, so `dcfh update --help` will break raggedly on an 80-column terminal.

   In `pkg/update.go`, the comment on `changeCollector` has the same problem in the line starting "function trims the lists once, after wg.Wait". `gofmt` does not catch either.

   - Source: `~/analysis/golang-best-practice/best-practice-analysis/coding-best-practices.md`, "Line Length" ("avoid uncomfortably long lines").
   - Suggested fix: re-wrap both paragraphs.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 3
summary: remote per-file hash errors lose their reason even in the debug log; the test that decides which errors fail a run does not name the failing error; one help line and one comment were left unwrapped
```