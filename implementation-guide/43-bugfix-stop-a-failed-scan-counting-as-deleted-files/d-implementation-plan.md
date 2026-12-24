# Stop a failed scan counting as deleted files - Implementation Plan
**Task**: 43 (bugfix)

## Task Reference
- **Tracker ID**: internal-43
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/43-stop-a-failed-scan-counting-as-deleted-files
- **Template Version**: 2.2

## Goal
Implement Stop a failed scan counting as deleted files following the approved design and requirements.

## Trade-offs
<!-- See `implementation-planning.md`, "Trade-offs and size". -->
- **Spends / buys**: buys `Correct` (no entry is lost to a failed look) and `Useful` (the user hears of it). Spends `Simple`: one more type, and two more fields in the protocol
- **Expected size**: 1100, of which about 400 are production code
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/unread.go` - new: `unreadPlaces`, the judgement of an error, the look at the root, and the text of the warnings (see Code Changes)
- `pkg/scan_context.go` - `ScanRun` gets `unread unreadPlaces`, `needUnreadList bool` (set by `update`) and `noUnreadList bool` (set for an older remote side), and a method `warnings()`. Its comment changes as D2 says
- `pkg/scan.go` - `scanPathRecursive` looks at the root first. `statAndFilter` asks the ignore rules before it judges an error, and returns an error for the root. `enqueueDirChildren` takes what `os.ReadDir` returned, and judges the error
- `pkg/scan_symlinks.go` - `resolveSymlinkForScan`, `shouldFollowDirSymlink` and `checkDirSymlinkChain` return their error. `checkSymlinkChain` compares resolved paths
- `pkg/comparison_sink.go` - a field `unread *unreadPlaces` in both sinks. `scanWriteSink.OnLeftOnly` asks it, and `diffComparisonSink.keep`
- `pkg/wire.go` - `ScanRequest.WantUnread`, `ScanResponse.Unread`
- `pkg/wire_handler.go` - `ScanMetadata` looks at the root, and answers by `WantUnread`. `walkOne` judges its errors
- `pkg/walker_wire.go` - asks for the list, checks it, and fills `sr.unread` before the first path is sent
- `pkg/wire_client.go` - `ScanMetadata` refuses a place that holds U+FFFD
- `pkg/wire_client_shell.go` - the new `find` command and its parser, the filter for places, and the escapes in `parseHashOutput`. The comments on `shellClient`, `ScanMetadata`, `buildFindPipeline`, `findPrintfFormat` and `parseFindOutput` change with them

### Supporting Changes
- `pkg/pipeline_update.go` - `performPipelineScan` sets `needUnreadList`, and `runUpdatePipeline` sets `sink.unread`
- `pkg/pipeline_status.go` - sets `sink.unread`
- `pkg/diff.go` - sets `sink.unread` if one side is `fs-scan` and the other is not `main`
- `pkg/status.go` - the field `StatusResult.Warnings`
- `pkg/repo_local.go` - `DiffRefs` and `Apply` keep their `ScanRun` in a variable, and add `warnings()` to the result
- `cmd/dcfh/common.go` - `printWarnings`, the key `warnings` in `StatusOutput` and `outputDiffJSON`, and the call after both launches of the viewer
- `cmd/dcfh/update.go` - `renderUpdateResult` returns nothing and prints no warnings. `printWarnings` runs after the viewer. The help text
- `cmd/dcfh/snapshot.go` - `printWarnings`, and the help text of `snapshot status`
- `cmd/dcfh/status.go`, `cmd/dcfh/diff.go` - the help text
- `docs/ssh-shell-mode.md` - "Remote requirements" (no `sort`), the limit on names (newline in a file name only), and the limit on errors in ignored directories
- Tests with a changed expectation or call:
  - `pkg/scan_filter_test.go`: `statAndFilter` returns one more value
  - `pkg/wire_client_shell_test.go`: `TestParseFindOutput`, `TestParseFindLineRejectsMalformed` and `TestBuildFindPipelineQuotesRoot`, for the new records and the command without `sort`
  - `pkg/walker_wire_test.go`: `TestCheckScanReply`, if the call changes. A fake reply without a list stands for an older remote side
  - `cmd/dcfh/update_render_test.go`: no `showTree`, and the warnings move to a test of `printWarnings`
- New tests: `pkg/unread_test.go`, `cmd/dcfh/unread_cli_test.go`, and cases in the files above. See e-

## Implementation Steps
Each step ends with code that compiles and passes `go test ./pkg/... ./cmd/...`. Tests come first in a step, and are seen to fail.

### Step 1: The list, and the local scan
- [ ] Write the tests of e- for `unreadPlaces`, for the judgement, and for `update` and `status` on a local repository
- [ ] `pkg/unread.go`, and the fields of `ScanRun`
- [ ] The root: `scanPathRecursive` calls `checkRoot(ms.RootDir)`, before `enqueueNext`
- [ ] `statAndFilter`: `filepath.Rel` and `ShouldIgnore` first, then `os.Lstat`. On an error: `scanIgnoreDrops` with nil, then `sr.unread.lstatFailed`. A symlink whose `os.Stat` fails and is not gone, or whose chain check fails, is added as not seen, after `scanIgnoreDrops` with nil
- [ ] `enqueueDirChildren`: queue the names that came, then judge the error. Not gone: add the directory as seen. For the root, any error fails the scan
- [ ] `checkSymlinkChain`, see Code Changes. Tests with `internal` and `internal,strict`, each with a plain root and with one reached through a symlink:
  - `l` -> `d/e` and `d/e/k` -> `../z`, where `d/z` is a directory: `l/k` is followed, without a warning
  - `k` -> `s/../z`, where `s` leads to `d/e` and only `d/z` exists: followed, without a warning
  - `k` -> `s/y`, where `s` leads out of the root: not followed
  - an absolute target, spelled through the root as configured: followed
- [ ] `scanWriteSink.OnLeftOnly`: after the check of the paths, see Code Changes. `diffComparisonSink.keep`: false for a covered path. All its callers ask `keep` before they record, but `OnMatch` compares the hashes first, which is harmless
- [ ] Both pipelines and `Diff` set the field of the sink

### Step 2: The warnings
- [ ] Write the tests for the number, the order and the place of the warnings, and for the JSON output
- [ ] `ScanRun.warnings()`, `StatusResult.Warnings`, `Apply`, `DiffRefs`
- [ ] `printWarnings(stderr io.Writer, format OutputFormat, warnings []string)`: nothing for JSON, at most ten lines `Warning: ` with `SanitiseLabel`, then `Warning: <n> more; --json lists them all`
- [ ] The four commands call it last. In `runDiffLike` it comes after `launchInteractiveTree` in both branches

### Step 3: `dcfh remote` and shell mode send the list
Both sides come before the walker that insists on a list: otherwise every `update` in shell mode would fail in between.
- [ ] Write the tests with `RemoteHandler` through pipes, and with `localShRunner` on real trees. `find` has to be GNU `find`; the tests skip without it, as now
- [ ] The two fields. `ScanMetadata`: `checkRoot(h.root)`, then for each of `req.Paths` an `os.Lstat` whose error fails the scan, then the walk. The list is never nil in the reply. If it is not empty and `WantUnread` is not set, the scan fails with the message of c-
- [ ] `walkOne`: no `lstat` for the root, and any error from listing the root fails. Below it, `pathIgnored` first, then `os.Lstat` and `lstatFailed`. The directory's entries as in step 1
- [ ] Shell mode: the command and the parser, see Code Changes. `parseFindOutput` returns the places as well
- [ ] `ScanMetadata` filters the places with `pathIgnored`, and returns a list that is never nil
- [ ] `parseHashOutput`: a line that starts with a backslash loses it, and its name goes through `strings.NewReplacer` for `\\` and `\r`

### Step 4: The walker reads the list
- [ ] Write the tests of the two remote kinds, and with a fake `WireDriver` for the older side and for bad lists
- [ ] `wireWalker.Walk`: `WantUnread: true`. A nil list with `needUnreadList` is an error, and without it sets `noUnreadList`. Then `checkScanReply`, the check of the places, the filter by paths, and `add` for each place
- [ ] The checks on a name come out of `checkScanReply` into `checkReplyName(name string) error`, which the check of the places uses too. The message with its hint on U+FFFD goes into `badReplyName(name, wrong string) error`. `checkReplyName`, the check of the order, which stays in `checkScanReply`, and `WireClient.ScanMetadata` return its result
- [ ] `WireClient.ScanMetadata` refuses a place that holds U+FFFD. For names of files the character stays allowed, as now

### Step 5: Texts
- [ ] Help of the four commands: what cannot be read keeps its entries and is not reported as deleted, the warning, that the ignore file silences it, and that the empty mount point of an unmounted disk still counts as empty
- [ ] `docs/ssh-shell-mode.md`

### Step 6: Validation
- [ ] `go test -race -short ./...`, `make lint`
- [ ] Repeat the runs of b-, "Baseline", with the built tools
- [ ] Search for text that still describes the old behaviour: `2>/dev/null`, `tab-separated`, "best-effort", "tolera", and `sort` in `pkg/wire_client_shell.go` and `docs/ssh-shell-mode.md`

## Code Changes
Only what is easy to get wrong.

### `pkg/unread.go`
```go
// unreadPlaces holds the paths that a scan could not look at. The walk adds
// while the comparison asks.
type unreadPlaces struct {
	mu   sync.Mutex
	seen map[string]bool // place -> the place itself was seen, only what is below was not
}

// covers reports whether the scan could not tell if path exists. A nil list
// covers nothing.
func (u *unreadPlaces) covers(path string) bool {
	if u == nil {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.seen) == 0 {
		return false
	}
	if seen, ok := u.seen[path]; ok && !seen {
		return true
	}
	// A damaged index can hold an absolute path, which never gets to ".".
	for dir := filepath.Dir(path); dir != "." && dir != "/"; dir = filepath.Dir(dir) {
		if _, ok := u.seen[dir]; ok {
			return true
		}
	}
	return false
}

// lstatFailed judges a failed look at abs, which is rel below the root.
func (u *unreadPlaces) lstatFailed(abs, rel string, err error) error {
	if isGone(err) || u.covers(rel) {
		return nil
	}
	// EACCES can come from the path itself, as with another user's FUSE mount.
	// Only a directory that may not be entered refuses its own "/.", which
	// filepath.Join would remove.
	if errors.Is(err, syscall.EACCES) {
		if _, dirErr := os.Lstat(filepath.Dir(abs) + "/."); errors.Is(dirErr, syscall.EACCES) {
			return u.add(filepath.Dir(rel), true)
		}
	}
	return u.add(rel, false)
}
```
- `add` makes the map if there is none, and returns an error for `.`: the root is never a place (FR5). A place that is added twice counts as seen if one of the two says so
- `isGone`: `errors.Is` with `syscall.ENOENT`, `ENOTDIR` or `ELOOP`
- `checkRoot(root string) error`: `os.Stat(root + "/.")`

### The sink
```go
	// The scan could not look there: main.idx keeps the entry, and nothing in
	// cache.idx means "as in main.idx".
	if s.unread.covers(path) {
		if s.policy == scanWriteCanonical {
			return s.emit(entry, OpUnchanged, false)
		}
		return nil
	}
```
It stands before `record`. A path that cannot be read from the entry is an error, as in `inside`. `Diff` leaves the list nil if the other side is `main`.

### `checkSymlinkChain`
```go
// whereIs returns path with everything resolved but its last element, as the
// kernel would. filepath.Dir and Join must not see path before that: they
// remove "s/.." as text, but s can be a symlink.
func whereIs(path string) (string, error) {
	dir, name := filepath.Split(strings.TrimRight(path, "/"))
	if name == "" || name == "." || name == ".." {
		return filepath.EvalSymlinks(path)
	}
	dir, err := filepath.EvalSymlinks(dir)
	return filepath.Join(dir, name), err
}
```
- `root` is `filepath.EvalSymlinks(ms.RootDir)`, for all modes. Without `strict`: `filepath.EvalSymlinks(symlinkPath)`, compared with `root`, and nothing else
- With `strict`: start at `whereIs(symlinkPath)`, which is not judged itself. For each link, the next path is `whereIs(target)`, or for a relative target `whereIs(filepath.Dir(current) + "/" + target)`, joined as text. That path is compared with `root`. The last one is no link, so it is the final target, and needs no check of its own

### The `find` command
```
cd ROOT && find . -ignore_readdir_race -printf 'FILE' -type d '(' -not -readable -o -not -executable ')' -printf 'UNREAD' -prune
```
- `FILE` is the present format with `\0` for each tab and for the newline. `UNREAD` is `%p\0unread\0` and eight more `\0`
- `-not` and not `!`, which csh expands even in quotes. The parentheses are quoted for every shell
- The parser cuts the last NUL byte, splits at NUL, and takes ten fields at a time. An empty output is an error, as `find` always prints `.`
- `./` is cut from the name first. Then, in this order: `unread` for `.` fails, a name with a newline fails with `%q`, a record of type `unread` is a place, and the rest is as now

### The list of a reply
`checkScanReply` has shown by then that the files are in order, so `slices.BinarySearchFunc` finds a place among them. One that is there as a directory was seen. One that is there as anything else fails the command, and one that is not there was not seen. For an update with paths, a place counts if `insidePaths(paths, place)`, or if one of the paths lies below it (`hasPathPrefix(p, place)`).

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

Not in this task, each with a backlog entry: the ones that b- names.

To retire when the task ends: `B2zncaxt_na-alnrACpvZQ`.

## Decomposition Check
No new signal (see a-). Each step can be committed alone, and leaves every kind of repository working. Until step 4 ssh repositories do not use the list.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All six steps were done in order. Production code came to 580 lines added against about 400 planned.

## Lessons Learned
The tests for three kinds of repository were underestimated by about half.
