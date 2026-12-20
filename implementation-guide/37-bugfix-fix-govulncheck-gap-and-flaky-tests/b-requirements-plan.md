# Fix govulncheck gap and flaky tests - Requirements
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Fix govulncheck gap and flaky tests.

## Standing Requirements
<!-- These come first, in every task, and outrank this task's own requirements.
     Don't reword, reorder or delete them; your own go below, from FR1. A task
     may state different weighting factors, with a reason, in its own
     requirements; it does not edit this block.
     They belong to the project. To change them everywhere, edit
     .cwf/docs/conventions/standing-requirements.md, which also says how to
     apply them (existing code, goal ownership, security). Changing them here
     is reported at review as a difference from that file.
     They are the standard the work is judged against, not steps to carry out. -->
Four objectives, in order. Each is roughly 3–30× less important than the one
before; the factors cannot be measured, so treat them as fudge factors and salt
to taste. A decision says which objectives it trades against which, and roughly
by how much.
**Useful** — Is it worth having at all? Ask it of what exists, not only of what is added.
**Correct** — Does it work and give the right result? Security is part of this.
**Simple** — Is it simple to understand, and simple to use?
**Efficient** — Least code, least maintenance, least run time.

## Trade-offs
Correct over Efficient, by about 10×: a commit of module files takes a few seconds longer, and CI can fail because of a vulnerability published since the last push. In return a vulnerable dependency cannot arrive unnoticed. Simple and Correct point the same way for the flaky tests: removing the cause needs less code than tolerating it.

## Functional Requirements
### Core Features
- **FR1**: A commit that changes `go.mod` or `go.sum` is scanned for known vulnerabilities, whether or not it also changes Go files. It is refused if dcfh's code reaches one, or if an installed scanner cannot finish.
- **FR2**: CI scans every push and pull request it already runs on, and fails if dcfh's code reaches a known vulnerability.
- **FR3**: dcfh ends an ssh connection only when the repository is closed, or when a request is cancelled while it is running. A request that has finished cannot end it, whenever its caller's context ends.
- **FR4**: A request cancelled while it is running returns an error promptly. As today, the connection is then finished, and later requests on it return an error. A request whose context has ended before its turn comes is not sent: it returns an error and the connection stays usable.
- **FR5**: The viewer's tests give the same result on every run, with the race detector and alongside other tests.

- **FR6**: Nothing in an ssh repository's address can make dcfh run a command, here or on the remote machine. An address is refused, with an error that says why, when its host or user starts with `-` or contains a character that could start a command in a shell. A path may contain such characters, and reaches the remote side unchanged.

### User Stories
- **As a** dcfh developer **I want** a dependency change to be scanned like a code change **so that** I need not remember to do it by hand
- **As a** dcfh developer **I want** a red test to mean a fault **so that** I read it instead of rerunning it
- **As a** person auditing a remote tree **I want** `dcfh update` to finish over ssh **so that** I get an index with a hash for every file
- **As a** person given someone else's metadata directory **I want** to run `dcfh status` on it **so that** I can look at it without running their commands

## Non-Functional Requirements
### Performance (NFR1)
- A commit that stages neither Go nor module files starts no scan and no test.

### Usability (NFR2)
- When the scanner is not installed, the commit goes ahead and the hook says that the scan was skipped, with the command to run by hand. Today it says nothing.
- When the scan fails, the message does not claim that a vulnerability was found unless one was.

### Maintainability (NFR3)
None beyond the project's conventions.

### Security (NFR4)
- CI runs a fixed version of the scanner, which the Go checksum database verifies. The hook uses the version the developer has installed. If they disagree, CI decides.
- How dcfh checks host keys and passes credentials to ssh does not change. No new setting chooses which ssh program runs.

### Reliability (NFR5)
- Closing a repository returns within 5 seconds and its ssh process has ended by then, even if that process ignores the end of its input, and even if a cancelled request had already begun to close it. Without this, FR3 could leave a process behind or make dcfh hang.
- Baselines: the wire test fails in about 3 % of runs (6 and 7 in 200). The viewer's tests raced in 1 of 100 runs each under the race detector, and in 1 of 4 runs alongside other tests. Updates over ssh through a stand-in: the command fails in 4 of 4 trials, and the library reports success with no hash for any of 50 files.

## Constraints
- No test is disabled, skipped or rerun to hide a failure.
- FR3, FR4 and NFR5 are about `ssh://` repositories (also written `ssh+wire://`), which keep one ssh process open. `ssh+shell://` starts one for each request and does not change.
- FR6 is about both kinds. `ssh+shell://` already quotes its path, but only well enough for POSIX shells. The remote user's login shell may be another, such as fish or csh.
- The messages between dcfh and `dcfh remote` do not change, so an older remote still works.
- The hook's call to CwF's parts stays above every early exit.
- No real ssh server is available to the tests. They use a local stand-in that runs the remote side, sharing what the existing fake ssh in `pkg/ssh_auth_test.go` does to install itself.
- Out of scope, with backlog entries for the owner to decide on:
  - "A failed filesystem scan can be mistaken for an empty tree" (`B2zncaxt_na-alnrACpvZQ`)
  - "Files left without a hash are reported as success and never repaired" (`Mq7VI6gjUT1peZ0JrsFNww`). If an ssh connection is lost for a reason other than the one fixed here, the update still reports success with hashes missing. An index that already has such entries keeps them; creating the index again is the way out

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [x] **Complexity**: Does this involve 3+ distinct concerns? Yes; a- records why the task stays whole
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes; as above

## Acceptance Criteria
- [x] AC1 (FR1): in a throwaway clone, a commit of `go.mod` alone that moves back to go1.27.4 is refused and the output names a vulnerability; harmless commits of `go.mod` alone and of `go.sum` alone are scanned and accepted; and a commit of a Go file with `go.mod` is scanned exactly once
- [x] AC2 (FR1, NFR2): in the same clone, the commit is refused when the scanner exits with an error, and the message does not say that a vulnerability was found
- [x] AC3 (FR2): the command CI will run reports 0 vulnerabilities on this tree, and fails on a tree moved back to go1.27.4
- [x] AC4 (FR3): a new test that ends the context straight after each finished request, many times, passes; it fails on the old code
- [x] AC5 (FR3): `TestWireRepoDiffAndApplyAgainstInProcessRemote` passes 2,000 times in a row, where about 60 failures were to be expected
- [x] AC6 (FR3): a new test updates an ssh repository through a stand-in for ssh that dies when it is killed. Every file has a hash, and a second operation on the same open repository works. It fails on the old code
- [x] AC7 (FR4): a new test cancels a request that the remote side never answers. The request returns an error within 1 second, and so does the next request. The test fails if the cancel handling is taken out. Another test ends a request's context while it waits behind another request: it returns an error without being sent, and the next request works
- [x] AC8 (NFR5): a new test closes a connection whose process ignores the end of its input, once directly and once after a cancelled request. Each time closing returns within 5 seconds and the process has ended. The test fails if the forced stop is taken out
- [x] AC9 (FR5): under one setup, with the race detector and other tests running alongside, the old viewer tests fail at least 5 times in 600 runs and the new ones pass all 600
- [x] AC10 (NFR1, NFR2): an unrelated commit prints the same "skipping checks" line as today; a commit of `go.mod` without the scanner on `PATH` is accepted, says that the scan was skipped and names the command
- [x] AC11: the whole test suite, with and without the race detector, and lint pass
- [x] AC12 (FR6): new tests show that an address is refused when its host or its user starts with `-`, and when either contains shell characters. The test of AC6 serves a directory whose name contains a space, a quote, a backslash, `!`, `;` and `$(…)`, and a test of the quoting covers `!` and a backslash before a quote. Each fails when its guard is taken out. With the built command and the real ssh client, a crafted host and a crafted user run nothing, where the old command runs both

Pending after this task: the owner's first push is the first run of the new CI step. j- hands it over by name.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC12 are met; g- has the results.

## Lessons Learned
"The old code fails N times under the same setup" is a better criterion for a flaky test than "the new one passes".
