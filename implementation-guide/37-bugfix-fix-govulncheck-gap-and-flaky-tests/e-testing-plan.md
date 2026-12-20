# Fix govulncheck gap and flaky tests - Testing Plan
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Fix govulncheck gap and flaky tests.

## Test Strategy
### Test Levels
- **Unit**: the connection's rules, against an in-process server or a process that will not end
- **Integration**: an update over a stand-in for ssh that runs the real remote side as its own process
- **System**: the hook, by making real commits in throwaway clones; and the command CI runs
- **Acceptance**: the flaky tests, old against new, repeated often enough to tell them apart

### Test Coverage Targets
- Every acceptance criterion in b- has a test case here
- Every new guard in the connection code has a test that fails when the guard is taken out
- No existing test is removed, skipped or given retries

## Test Cases
### Functional Test Cases
The tests named here are new and stay in the repository.

- **TC-1** (AC4): `TestWireClientCancelAfterCall`
  - **Given**: a client and an in-process server
  - **When**: 2,000 requests each have their context cancelled straight after the answer
  - **Then**: every request succeeds
- **TC-2** (AC7): `TestWireClientCancelWhileQueued`
  - **Given**: a request that is waiting for its turn
  - **When**: its context ends
  - **Then**: it returns the context's error, and the next request succeeds
- **TC-3** (AC7, AC8): `TestWireClientEndsStuckSSH`
  - **Given**: two ssh processes that never answer and ignore the end of their input
  - **When**: a request on the first is cancelled, then both clients are closed at the same time
  - **Then**: the cancelled request returns an error within 1 second, and so does the next request. Both closes return within 5 seconds, and both processes have ended by then
- **TC-4** (FR4): `TestWireSessionEndedContextStartsNoSSH`
  - **Given**: a session that has no connection yet
  - **When**: it is asked for one with a context that has ended
  - **Then**: it returns the context's error, and ssh was not started
- **TC-5** (AC6): `TestWireRepoOverSSHProcess`
  - **Given**: 50 files behind a stand-in for ssh that hands its command to a shell, in a directory whose name contains a space, a quote, a backslash, `!`, `;` and `$(…)`
  - **When**: the repository is updated, then compared with the files
  - **Then**: the index holds 50 files, all 50 with a hash, and the comparison finds no change
- **TC-6** (AC4, AC6, AC7, AC8, AC12): the tests fail when they should
  - **Given**: fourteen copies of the tree, each with one guard taken out or one old fault put back
  - **When**: TC-1 to TC-5 and TC-9 run on each
  - **Then**: at least one test fails on every copy, and none fails on the unchanged tree
- **TC-7** (AC1, AC2, AC10): the hook, one clone for each kind of commit

  | Commit | Result | Scans | Message |
  |---|---|---|---|
  | `go.mod` moved back to go1.27.4 | refused | 1 | names the vulnerabilities |
  | harmless `go.mod` | accepted | 1 | |
  | harmless `go.sum` | accepted | 1 | |
  | a Go file and `go.mod` | accepted | 1 | |
  | harmless `go.mod`, scanner exits 1 | refused | 1 | no result; does not mention a vulnerability found |
  | harmless `go.mod`, no scanner | accepted | 0 | scan skipped, with the command |
  | an unrelated file | accepted | 0 | same line as today |

- **TC-8** (AC3): the command from `ci.yml`
  - **Given**: this tree, and a copy moved back to go1.27.4
  - **When**: the command runs on both
  - **Then**: the first exits 0 and reports no vulnerability that dcfh's code reaches; the second exits with an error and lists some

- **TC-9** (AC12): new cases in `TestParseRepoURI` and `TestShellQuote`
  - **Given**: addresses whose host or user starts with `-` or contains shell characters, one that uses every allowed kind of character, and paths with `!` and with a backslash before a quote
  - **When**: the addresses are parsed and the paths are quoted
  - **Then**: the first four are refused, and the error names the host or the user. The fifth is accepted. The quoted paths have the backslash and the `!` outside the quotes
- **TC-10** (AC12): crafted addresses, with the built command
  - **Given**: metadata directories whose configured root tries to create a marker file, through the host, the user or the path, for `ssh://`, and through the host or the path for `ssh+shell://`
  - **When**: `dcfh status` runs on each, with the old command and with the new. Host and user cases use the real ssh client; path cases use a stand-in that hands the command to a shell
  - **Then**: the old command creates the marker for the host, user and path of `ssh://`. The new one creates none, and refuses the hosts and the user before it starts ssh

### Non-Functional Test Cases
- **TC-11, reliability** (AC5): `TestWireRepoDiffAndApplyAgainstInProcessRemote` passes 2,000 times in a row. The old code fails about 60 of that many
- **TC-12, reliability** (AC9): the old and new viewer tests run side by side, built with the race detector, 600 runs each and 24 of each at a time. The old ones fail at least 5 times. The new ones pass all 600
- **TC-13, regression** (AC11): `go test ./...`, `go test -race -short ./...` and `golangci-lint run ./...` pass
- **TC-14, performance**: `pkg`'s tests with the race detector take at most 10 seconds longer than before
- **TC-15, security** (NFR4): the diff leaves the host key handling and the messages alone, changes nothing in ssh's arguments except the quoting of the path, and adds no setting

## Test Environment
### Setup Requirements
- Go 1.27.5, `govulncheck` v1.9.0 and `golangci-lint`
- Network access to the vulnerability database, and to the Go module proxy for TC-8
- A fresh clone must run `go generate ./...` before the hook or the scanner can compile it
- No real ssh server and no fish or csh shell. They are untested here, and g- says so

### Automation
- TC-1 to TC-5 and TC-9 run with the rest of the suite, in the hook and in CI
- TC-6, TC-7, TC-10 and TC-12 run from scratch scripts. Each takes about a minute or less. They stay out of the repository: they check this change, not the product
- The new CI step first runs in CI at the owner's first push. g- records that as pending, not as passed

## Validation Criteria
- [x] TC-1 to TC-15 pass
- [x] Results that were not obtained are named as such

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-15 pass. TC-6 ran 16 fault copies, not 14, to cover what f-'s review added.

## Lessons Learned
Putting each old fault back, one copy at a time, shows that a test guards something. One of the five new tests passes on the old code, and only this showed what it is for.
