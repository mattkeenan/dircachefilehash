# Fix govulncheck gap and flaky tests - Design
**Task**: 37 (bugfix)

## Task Reference
- **Tracker ID**: internal-37
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/37-fix-govulncheck-gap-and-flaky-tests
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Fix govulncheck gap and flaky tests.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
All of it was tried in a throwaway clone first. The results quoted below come from there.

### Existing code (from a-)
- `.githooks/pre-commit`: changes. The scan moves into a function that two places call. One scan step stays one scan step.
- `.github/workflows/ci.yml`: changes. The `test` job gains a last step.
- `pkg/wire_client.go`: changes. The hand-written goroutine that watches for a cancel goes; a standard library call replaces it.
- `pkg/wire_transport.go`: changes. Starting ssh no longer depends on a context; closing it gains a time limit.
- `pkg/walker_wire.go`: changes. The session checks the caller's context before it starts ssh, and no longer ties ssh to it. It quotes the path with `shellQuote`, which `ssh+shell://` already uses.
- `pkg/repo.go`: changes. `ParseRepoURI` refuses more addresses.
- `pkg/wire_client_shell.go`: changes. `shellQuote` also handles backslashes and `!`.
- `cmd/dcfh/internal/tui/render_test.go`: changes. The loop that kept sending keys goes, and the second goroutine with it. The viewer itself stays as it is.
- `pkg/ssh_auth_test.go`: changes. The part of `installFakeSSH` that puts a script named `ssh` on `PATH` becomes a helper of its own, which the new tests share.
- `pkg/wire_test.go`: changes one call, which passes the dropped parameter.

### Architecture Choice
- **Decision**: the session owns the ssh process. A request may end it only while that request is running.
- **Rationale**: both connection faults have one cause. A context that belongs to a single operation was able to end something that outlives the operation. One rule removes both.
- **Trade-offs**: Simple and Correct agree here: `pkg` ends up with fewer moving parts than today. The cost is that nothing but closing the repository ends an idle ssh process, so closing must be certain to work. One effect shows: with `--interactive-tree` the connection now stays open while the user browses, because the viewer opens before the repository is closed. If it drops meanwhile, ssh's message can be drawn over the viewer, and stays there until the terminal is resized or the viewer is closed. Closing earlier would take extra code to save little.

### Decisions on a-'s open questions
1. **What ends the ssh process, and how long may it take?** Closing does. It closes the process's input, waits 2 seconds, then kills it. 2 seconds leaves room for a slow but healthy exit and stays well inside the 5 that NFR5 allows. The kill is needed only for a process that ignores the end of its input.
2. **What does the hook run for a commit of module files only?** The scan alone. Such a commit can break the build too, but CI builds and tests it, and the hook's other checks all work on staged Go files. Running the tests as well would cost about a minute for each such commit (Efficient) to find sooner what CI finds anyway.
3. **How does CI get the scanner?** With the Go toolchain: `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...`. This adds no third party to trust, and the Go checksum database verifies the download. v1.9.0 is the version that this design was tried with.

### Decision on ssh addresses (FR6)
- **Decision**: `ParseRepoURI` accepts a host or a user only if it starts with a letter, a digit, `_` or `:` and contains only those and `- . + %`. The session quotes the path before it goes into the remote command. `shellQuote` moves backslashes and `!` outside the quotes, as it already does with single quotes.
- **Rationale**: ssh reads a word that starts with `-` as an option, and an option such as `ProxyCommand` runs a command. The user's own ssh config can also put the host or user into a shell command (`ProxyCommand`, `Match exec`). As far as we know, OpenSSH refuses shell characters there since 9.6, and older versions do not. A list of allowed characters covers both. Every ssh address passes through `ParseRepoURI`, so one check there covers both kinds of ssh repository, and the user sees the error before anything starts. The path is different: every character in it can be legitimate, so it is quoted and not refused. The remote user's login shell reads it, and some characters are special to it even inside single quotes: a backslash in fish, and `!` in csh. With both outside the quotes and escaped, all these shells read the same word. Neither fish nor csh is installed here, so this rests on their documented rules.
- **Trade-offs**: Correct, for about 25 lines. A user name with other characters, such as the backslash in `DOMAIN\user`, can no longer be written in the address. Setting it in ssh's own config, under a host alias, still works. `:` and `%` are there for IPv6 addresses, as in `ssh://::1:22/path`. An address in brackets is refused: ssh already fails on it today, because dcfh passes the brackets on.
- **Effect on existing repositories**: paths with spaces or quotes did not work over `ssh://` and now do. Nobody can have relied on the remote shell expanding something like `$HOME` in the path, unless they wrote the address for that. It now means those literal characters, as it does with `ssh+shell://`.

### Alternatives turned down
- **Put `--` before the host**, so that ssh takes nothing after it as an option. ssh would then complain about an odd host name in its own words, and the check would depend on how each ssh version reads its arguments.
- **Make the watching goroutine check again before it closes the client.** This only narrows the race. `context.AfterFunc` returns a stop function that settles it.
- **Keep `dialSSH`'s context parameter, with its cancel removed.** It works, but the signature would promise something the function does not do.
- **Restart ssh after it has died.** This hides the fault, and costs a second connection for each update.
- **A lock around the test's screen.** The viewer library does not offer one.
- **Send the key when the first drawing is reported.** This was the first version. It worked too, but kept two goroutines and needed a signal between them.

## System Design
### Component Overview
- **Hook, `run_govulncheck`**: runs the scan and explains its result. Three outcomes besides success:
  - not installed: a warning with the command to run by hand, and the commit goes on
  - exit 3, which the scanner uses only for "vulnerabilities found": refuse, and say so
  - any other failure: refuse, and say that there is no result
- **Hook, the exit for commits without Go files**: if `go.mod` or `go.sum` is staged, it runs the scan and ends. Otherwise it prints today's line and ends.
- **CI**: the same scan, last in the `test` job, because `make build` creates generated code the scanner has to compile. It also runs when an earlier step has failed, so a red test does not hide a vulnerability.
- **Session**: if the caller's context has already ended, it returns that error and starts nothing. Once started, ssh belongs to the session.
- **`WireClient`**: one request at a time, as today.
  - A request first waits its turn. If its context has ended by then, it returns that error and sends nothing.
  - It then arranges for a cancel to close the client, and withdraws that on return. Once withdrawn, a later cancel does nothing.
  - Closing happens once. Anyone who calls it while it is under way waits until it has finished. `sync.OnceValue` does both, and keeps the error.
- **`sshTransport`**: one ssh process. It ends when its input closes, or is killed 2 seconds later.
- **Viewer tests**: the fake screen puts the test's key in its queue as soon as it has started. The viewer draws, then finds the key. All of it runs on one goroutine, so there is nothing left to race.

### Data Flow
An update over ssh, after the change:
1. The scan needs the client; the session starts ssh.
2. The scan request runs and returns, and takes back its arrangement to close on cancel.
3. The comparison ends and cancels the scan's context. Nothing happens to ssh. Today this kills it.
4. The hash requests run over the same process.
5. Closing the repository closes the client, which ends the process within 2 seconds.

If the user interrupts in step 2 or 4, the request under way closes the client. The other hash requests then return errors, and step 5 waits until ssh has gone.

## Interface Design
- `dialSSH(uri, remoteCmd)` loses its context parameter. It is private to `pkg`.
- `WireClient.Close` can now return its first error to every caller, where a second caller used to get nil. Today's transports return nil or a pipe's close error.
- `ParseRepoURI` returns an error for a host or user outside the allowed characters, and for a port that is not a number. Opening and creating a repository both report it.
- No exported function's signature changes, and no command, option, file format or message.

## Constraints
- **Staged and working files**: the scan reads the working tree, as the hook's other checks do. A vulnerable `go.mod` that is staged while its fix is not would pass the hook. CI scans what was committed.
- **Deleted module files** do not start a scan. Without `go.mod` there is nothing to scan.
- **The test's server**: the test binary runs itself as the remote side, as `TestDiffResultOutlivesClose` in `pkg/lifetime_test.go` does. For the reason given there (`gosec` follows environment values into file calls), it is given no path. The stand-in changes into the directory to serve instead.
- **Cost**: the scan took a few seconds here. One new test waits out the 2-second limit, once, for both stuck processes together. `pkg`'s tests take about 4 seconds longer.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [x] **Complexity**: Does this involve 3+ distinct concerns? Yes; a- records why the task stays whole
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes; as above

## Validation
Tried in the clone:
- [x] The new connection tests pass with the race detector. With any one of the guards taken out, at least one of them fails
- [x] Viewer tests, old and new run side by side with 24 of each at a time: the old fail 33 of 600 runs, the new 0 of 600
- [x] `golangci-lint` reports nothing
- [x] The revised hook, on seven kinds of commit: a vulnerable `go.mod`, a harmless `go.mod`, a harmless `go.sum`, Go and module files together, a scanner error, no scanner, and an unrelated file. Each did what b- asks
- [x] Crafted addresses: the old command runs a harmless marker command for a host and for a user (with the real ssh client), and for a path (with a stand-in that hands the command to a shell, as a server does). The new command runs none of them
- [ ] The CI step, in CI itself (the owner's first push)

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed. f-'s review added two small things: a port must be a number, and a cancelled request returns the context's error.

## Lessons Learned
An operation's context must not own a process that outlives the operation. The session owns it now.
