# Stop files without a hash passing as success - Implementation Plan
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Template Version**: 2.2

## Goal
Implement Stop files without a hash passing as success following the approved design and requirements.

## Trade-offs
<!-- See `implementation-planning.md`, "Trade-offs and size". -->
- **Spends / buys**: buys `Correct` (no entry without a hash, no good hash lost, no failed run that looks like a success). Spends a little `Simple`: one more method in `Hasher`, and one more field in `PipelineEntry`, `ScanRun` and `unreadPlaces`
- **Expected size**: 420
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/walker.go` - `errUnhashed`, `Hasher.HashLink`, and the comments of `Hasher` and `Walker`
- `pkg/walker_local.go` - `localHasher` judges its errors, and gets `HashLink`
- `pkg/walker_wire.go` - `wireWalker` fills `linkTargets` and passes over directories. `wireHasher` gets `HashLink`, and refuses bad answers
- `pkg/wire_client_shell.go` - the parameter for stderr, `WaitDelay`, the command with `/dev/null`, `HashFiles` and `parseHashOutput`, with their comments
- `pkg/wire_client.go` - `WireRemoteError.Error`, and `%q` for the kind that the remote side sent in "wire kind mismatch"
- `pkg/hash.go` - the hash of a target comes out of `hashSymlinkTargetToBytes` into `hashLinkTarget`
- `pkg/hash_pool.go` - see Code Changes. It no longer needs `filepath`, and the comment of `newHashPool` changes
- `pkg/pipeline.go` - `PipelineEntry.Old`
- `pkg/comparison_sink.go` - `emit` and `emitHashed`, see Code Changes
- `pkg/pipeline_update.go` - `runWriteStage` passes over an empty entry. `runUpdatePipeline` cleans the change lists, and its comment on who writes the collector says so
- `pkg/unread.go` - the set of files, and `withoutPath`, which `rootError` and `judgeLocal` share
- `pkg/scan_context.go` - `ScanRun.linkTargets`, and the comment on what goroutines share
- `pkg/binary_entry_interface.go` - `hasNoHash`, called by `needsHash`
- `pkg/update.go` - `changeCollector.drop`, and the rule in `writeCacheOutside`. The comment of `changeCollector` says that the lists are trimmed once more when no stage runs any longer
- `pkg/dupes.go` - `entry.IsHashEmpty()` beside `entry.IsDeleted()`
- `cmd/dcfh/dcfh.go` - the text of the final error

### Supporting Changes
- `cmd/dcfh/update.go`, `cmd/dcfh/status.go`, `cmd/dcfh/diff.go`, `cmd/dcfh/snapshot.go`, `cmd/dcfh/dupes.go` - the help texts
- `docs/ssh-shell-mode.md` - files that cannot be read, and what a failed hash command shows
- Tests with a changed expectation or call:
  - `pkg/hash_pool_test.go`: `cancelledHasher` gets `HashLink`
  - `pkg/wire_client_shell_test.go`: `localShRunner` and the literal runner get the parameter. `TestParseHashOutput` gets the line of `/dev/null`. `TestParseHashOutputRejectsNonHex` goes: that a hash which is not hexadecimal fails the run (NFR4) is tested through `HashOne`, for both kinds of remote side
  - `pkg/unread_remote_test.go`: `shellWith` and its callers get the parameter. `TestRemoteGoneIsNotUnread` no longer finds directories (FR8). `TestParseHashOutputEscapes` gets the line of `/dev/null`
  - `pkg/scan_edge_cases_test.go`: `TestScanEdge_DeleteBeforeHash_Tolerated` and `TestScanEdge_FileToDirBeforeHash_Tolerated` expect an entry with an empty hash for a new file. From now on: the run succeeds, there is no entry, and the file is in the list (FR1, FR4)
  - `pkg/reorder_buffer_test.go`: `TestScanWriteSinkSendCancelled` calls `emit` with a `PipelineEntry`
  - `pkg/ssh_auth_test.go`: the calls of the runner get the parameter
  - `pkg/unread_test.go`: only a comment, on a group of directories in `dupes`
- New tests: `pkg/unhashed_test.go`, `cmd/dcfh/unhashed_cli_test.go`, and cases in the files above. See e-

## Implementation Steps
Each step ends with code that compiles and passes `go test ./pkg/... ./cmd/...`. Tests come first in a step, and are seen to fail. The remote side comes first: with the new `needsHash`, its directories and symlinks would otherwise be reported in every run.

### Step 1: Symlinks and directories of a remote side (D5)
- [ ] Write the tests: the same tree gives the same paths and hashes as a local update, and which requests are sent
- [ ] `errUnhashed = errors.New("the content could not be read")` in `pkg/walker.go`
- [ ] `hashLinkTarget(target string) ([]byte, uint16, error)` in `pkg/hash.go`. `hashSymlinkTargetToBytes` reads the link and calls it, with its signature as it was
- [ ] `HashLink` for both hashers. The pool calls it for a symlink, in place of `hashSymlinkTargetToBytes`
- [ ] `wireWalker.Walk`: after `addReplyUnread`, make the map and fill it from every symlink whose target can be trusted, then send all but directories

### Step 2: Shell mode (D6)
- [ ] Write the tests with `localShRunner`, and with raw output for the parser. One has a file `*x` in the root
- [ ] The parameter `stderr io.Writer` of `shellRunner`: `ScanMetadata` gives `os.Stderr`, `HashFiles` gives nil. `sshShellRunner` puts it into `cmd.Stderr`, and sets `cmd.WaitDelay`. A nil `io.Writer` leaves `cmd.Stderr` nil, so `Output` keeps stderr
- [ ] The command, the parser and `HashFiles`, see Code Changes

### Step 3: Whose failure it is, and what becomes of it (D1, D2, D3, D7)
- [ ] Write the tests of e- for the errors, for `update` and `status` on the three kinds of repository, for a connection that ends, and for the order with several workers. Change the two tests of `pkg/scan_edge_cases_test.go`
- [ ] `unreadPlaces.files`, `addFile`, `isUnhashed`, and `covers` and `places` with them
- [ ] `localHasher`: both methods pass their error through `judgeLocal`. `wireHasher.HashOne`: `Err` gives `errUnhashed`. Another path, or a hash that `decodeHash` refuses, is an error of the run
- [ ] `PipelineEntry.Old`, the sink, the pool, the write stage, and the change lists
- [ ] `WireRemoteError.Error` puts `Code` and `Message` through `SanitiseLabel`, and the kind of a reply that does not fit is printed with `%q`
- [ ] `cmd/dcfh/dcfh.go`: `errorText(err error) string`, see Code Changes

### Step 4: No hash is never up to date (D4)
- [ ] Write the tests: entries without a hash in `main.idx` and in `cache.idx`, inside and outside the paths, and in `dupes`
- [ ] `hasNoHash`, first in `needsHash` after the check for nil, for the existing entry only
- [ ] `writeCacheOutside` leaves out an entry that is not deleted and has no hash
- [ ] `runFindDuplicates` passes over an entry without a hash

### Step 5: Texts
- [ ] Help of `update` and `status`: a file that cannot be read is treated as a directory that cannot be read, also one that disappears while it is hashed. `diff` and `snapshot status` refer to `status` already, and name files too
- [ ] Help of `dupes`: a file that the last `update` warned about is listed by its old hash, so check it before anything is deleted
- [ ] `docs/ssh-shell-mode.md`, "Limitations": a file that the remote user cannot read keeps its entry and gives a warning. A hash command that does not run to its end fails the command, with the end of its stderr

### Step 6: Validation
- [ ] `go test -race -short ./...`, `make lint`
- [ ] Repeat the runs of b-, "Baseline", with the built tool
- [ ] Search for text that describes the old behaviour: "non-fatal", "empty hash", "no output line", "binary-mode marker", and "directories" in the tests for remote repositories

## Code Changes
Only what is easy to get wrong.

### The pool
```go
func (hp *hashPool) Run(ctx context.Context) error {
	// ... buffer size as now
	ctx, fail := context.WithCancelCause(ctx)
	defer fail(nil)
	// ... workers as now, with fail
	select {
	case <-done:
	case <-ctx.Done():
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	close(hp.output)
	return nil
}
```
- `defer fail(nil)` runs after the workers have ended or were left behind, so it stops nobody who has work to do
- The output now stays open after every cancel. Before, it was closed if the workers had ended already. The reorder buffer returns on the context of the pipeline, which `recordErr` cancels, so nobody waits for the close
- The comment in `Run` on workers that are left behind stays, and names a failure beside a cancel

```go
			err := hp.hashEntry(ctx, pe, buffer)
			// A cancelled hash is an empty one ... (as now)
			if ctx.Err() != nil {
				return
			}
			if err != nil && !hp.keepOld(pe, err) {
				fail(err)
				return
			}
```
- The check of the context comes before the error is judged: a hash that a cancel cut short is no unhashed file, and a connection that a cancel closed is no failure
- `hashEntry` returns `fmt.Errorf("hash %q: %w", relPath, err)`, also for an error of `SetHash`
- `keepOld` asks `errors.Is(err, errUnhashed)`. If so: `sr.unread.addFile(relPath)`, `pe.Entry = pe.Old`, and the error goes to `VerboseLog` for `debug=hash`, as now
- `pe.Old` is nil or a real entry. A nil pointer in the interface would pass the check of the write stage

### The sink
```go
// emit gives pe its place, waiting for one if need be, and sends it to the
// channel that NeedsHash names.
func (s *scanWriteSink) emit(pe *PipelineEntry) error
```
- The callers for old entries become `s.emit(&PipelineEntry{Entry: left})`, as `OpUnchanged` is the zero value
- `emitHashed(scanned, old BinaryEntryInterface, op PipelineOp)`: `OnMatch` gives `left`, and `OnRightOnly` gives nil. A left entry that is marked as deleted goes to `OnRightOnly` already
- `Old` is set where the entry goes to the hash stage, by `s.policy == scanWriteCanonical` and `old != nil`, and if `old.Mode()` can be read and is not one of a directory: `os.FileMode(mode).IsDir()`, as the index holds the bits of `os.FileMode`

### The change lists
`changeCollector.drop(unhashed func(string) bool)` takes paths out of `added` and `modified` with `slices.DeleteFunc`, and does nothing for a nil collector. `runUpdatePipeline` calls it after `wg.Wait()` with `sr.unread.isUnhashed`, and not with `covers`: a file that was seen in a directory that could only be read in part is listed as before.

### The list
- `covers` looks into `files` before the early return for an empty `seen`, and by the path itself only
- `places` gives the keys of both, sorted, each once
- `addFile` returns nothing: the root is never a file

### The judgement
```go
// judgeLocal says whose failure err is. An error of the system belongs to the
// file, unless the system had nothing left to open any file with.
func judgeLocal(err error) error {
	err = withoutPath(err)
	var errno syscall.Errno
	if !errors.As(err, &errno) || errno == syscall.EMFILE || errno == syscall.ENFILE || errno == syscall.ENOMEM {
		return err
	}
	return fmt.Errorf("%w: %w", errUnhashed, err)
}
```
- It returns nil for nil, as `errors.As` is false then. `withoutPath` has to do so too
- `withoutPath` drops what is wrapped around a `*PathError`, so it comes first, and is called here and in `rootError` only. In the pool it would also reduce a failed start of ssh, which is a `*PathError`, to `permission denied` beside the name of a file that has nothing to do with it

### The answer of a remote side
- `wireHasher.HashOne`, in this order: one digest, its `Path` is the one that was asked for, `Err`, `decodeHash`
- `decodeHash(s string) ([]byte, error)` refuses what is not hexadecimal and what is all zeros, an empty string too. `SetHash` checks the length
- A target can be trusted if it is not empty, and if it does not hold `"\uFFFD"` or is exactly as long as `Size`. The test is `strings.Contains`: `strings.ContainsRune` also finds bytes that are not UTF-8, which shell mode passes on as they are

### `parseHashOutput`
`parseHashOutput(raw []byte, requested []string) (digests []PathDigest, whole bool, err error)`
- One newline is cut from the end, and an empty output has no lines
- For each line: a backslash at the start means an escaped name. The hash goes to the first space. After it comes a space or `*`, then the name. The name has to be `/dev/null` or one that was asked for. Any other line, an empty one too, is an error, with the line in `%q`, cut at 100 bytes. The hash itself is left to `decodeHash`
- The first error is kept, and the lines after it are read all the same. Otherwise `whole` would be false for every bad line, and the message would blame the tool
- `whole` is true if there was a line for `/dev/null`
- `HashFiles` judges in this order: `whole` false gives the error of the runner, or `the hash tool did not run to its end` if there is none. Then the error of the parser. The error of the runner is not looked at otherwise. A tool that is killed can leave half a line, so `whole` comes first

The error of the runner gets the end of stderr in `HashFiles`, so the tests with `localShRunner` see it as well:
```go
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		if text := bytes.TrimSpace(ee.Stderr); len(text) > 0 {
			err = fmt.Errorf("%w: %s", err, SanitiseLabel(string(text[max(0, len(text)-maxStderr):])))
		}
	}
```

### The final error
`errorText` puts what stands between newlines through `SanitiseLabel`, and joins it with newlines again. Tabs at the start of a line stay, as cobra writes its suggestions with one.

## Author findings
Author finding 1 (round 329379700ddf-1798147430): security: yes; minor; "wire kind mismatch" prints text of the remote side as it is, and it can end a run while hashing (NFR4), as the security reviewer noted; fixed with `%q`

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

Not in this task, each with a backlog entry: what b-, "Constraints" names, the stderr of a remote scan (`tUbhZ_7EnsIUsXahAhVlUA`), and `pkg/algorithm_hash_manager.go` (`t3VoKnf8GJSx_qPLLmn9gg`).

To retire when the task ends: `Mq7VI6gjUT1peZ0JrsFNww`. `3n3TljbguIxB0dq4x2DH7Q` loses the points on directories and symlinks.

## Decomposition Check
No new signal (see a-). Each step can be committed alone, and leaves every kind of repository working.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All six steps were done, steps 1 to 3 at once. 606 production edit-lines against 420 planned.

## Lessons Learned
Steps whose signatures depend on each other are one step.
