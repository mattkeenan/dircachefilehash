<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: design   Task: 44
     Window start: a552e297468c4795d4dce6d3be3626a3b5bc4248   Run key: a552e297468c-1798146874
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; as security-1 (Correct)
- robustness-2: applied — minor; D6 has a text for exit code 0 without the proof, and a WaitDelay (Correct)

I checked the design against `hash_pool.go`, `comparison_sink.go`, `reorder_buffer.go`, both pipelines, `unread.go`, `walker_wire.go`, `wire_client.go`, `wire_client_shell.go`, `wire_handler.go`, `hash.go`, `update.go`, `status.go` and `repo_local.go`. This was reading only, plus one run of `sha256sum` on `/dev/null` to see its output format.

What holds:
- **Failure of the run (D2)**: `recordErr` cancels the other stages, and an output left open keeps the reorder buffer from reporting a gap first. The write stage then never sees a clean end, so no temp file is promoted.
- **`Old` in the pipeline (D2)**: the place in the sequence is kept, and a scan entry is never written without a hash.
- **Second set in `unreadPlaces` (D3)**: the comparison asks only about left-only entries, so the order in which workers finish does not matter. A `diff` with a snapshot on the left gets its deletions from the entries marked deleted in the cache.
- **Classification (D1)**: an unknown error fails the run. That is the safe direction, as the old index stays.
- **Link targets (D5)**: filling the map before the first send gives the needed ordering between goroutines.
- **`/dev/null` as proof (D6)**: it tells a lost root, a missing tool and a killed tool from an unreadable file. No path in a scan can collide with it.

Two points in D6 need a change.

## Findings

1. **In shell mode, one readable file whose name starts with `*` would fail every update**
   - Where: D6, "any line that is not a hash and a path that was asked for: the request fails". The design does not mention the name parsing in `parseHashOutput`.
   - Wrong: `parseHashOutput` cuts the line at two spaces and then strips a leading `*` from the name, as a binary-mode marker. In coreutils the marker takes the place of the second space (`<hash> */dev/null` with `-b`, against `<hash>  /dev/null`). So after a cut at two spaces, a `*` is always part of the name. For the file `*foo` in the root, the line is `<hash>  *foo`, and the parser looks up `foo`.
   - Effect: today the file only gets no hash. Under the new rule, `foo` is a path that nobody asked for, so the request fails, and with it every `update` that has to hash the file, and every `status`. One valid, readable file then blocks the repository for good, which a- wanted to avoid. If the line were ignored instead, the file would be warned about for ever although it can be read.
   - Do: say in D6 that the name is everything after the hash and its two-character separator (`"  "` or `" *"`), with nothing more stripped. Add a shell-mode test with a file named `*foo` in the root, beside the present ones for escaped names.

   Grade: Correct, important

2. **Taking stderr from `exec.Cmd.Output` can lose the cause, and can wait on a process other than the tool**
   - Where: D6, "stderr"; Interface Design, "nil puts stderr into the error".
   - Wrong, two cases:
     - `Output` hands over the captured stderr only inside an `*exec.ExitError`. If the remote command exits with 0 but prints no `/dev/null` line (a forced command or a login wrapper), there is no error to wrap and stderr is gone. D6 says that the request fails "with the error of ssh and stderr", but there is neither.
     - With captured stderr, `Wait` also waits until every process that inherited the pipe has closed it. Now stderr is the terminal's file, so this wait is new for stderr. A `ProxyCommand` helper that outlives ssh, or a ControlMaster process left in the background (`docs/ssh-shell-mode.md` recommends `ControlPersist 60s`), can hold it, and a hash request would then hang though the tool has ended. Whether the ssh master does so depends on the OpenSSH version. I did not test that; the waiting itself is documented behaviour of `os/exec`.
   - Do: state what the error says when the exit code is 0 and the proof is missing, for example `the hash tool did not run to its end`, so that a nil error is never wrapped. Set `cmd.WaitDelay` to a few seconds for the hash command. If `Wait` then returns `exec.ErrWaitDelay`, the stdout is complete when the `/dev/null` line is there, so the rule of D6 can judge it as usual.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: in shell mode the checksum parser strips a leading asterisk from file names, so with the new rule that an unexpected output line fails the request, one readable file named like *foo would fail every update and status; and capturing the hash tool's stderr through Go's Output gives no cause when the command exits with 0 without its proof line, and can hang on a background ssh process that holds the pipe
```