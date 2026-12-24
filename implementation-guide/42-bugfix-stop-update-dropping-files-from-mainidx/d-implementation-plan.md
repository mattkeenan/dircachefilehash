# Stop update dropping files from main.idx - Implementation Plan
**Task**: 42 (bugfix)

## Task Reference
- **Tracker ID**: internal-42
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/42-stop-update-dropping-files-from-mainidx
- **Template Version**: 2.2

## Goal
Implement Stop update dropping files from main.idx following the approved design and requirements.

## Trade-offs
<!-- See `implementation-planning.md`, "Trade-offs and size". -->
- **Spends / buys**: buys `Correct`, `Simple` and `Efficient`: one rule in the comparison, one walk limited to the paths, and no second scan. Spends new code that writes the cache again
- **Expected size**: 450
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `pkg/comparison_sink.go` - a `paths` field, the table of D3 in the three `On...` methods, deletion marks in `emitHashed`, and the comments on the policy, on `hashLookup` and on `newScanWriteSink`. Also `insidePaths(paths []string, path string) bool`, which the sink, the walk and the cache writer share: true without paths, and else `hasPathPrefix` for each
- `pkg/update.go` - a new `normaliseUpdatePaths`, called first in `runUpdateCollecting`. Both routes load the cache and compare with `mainIterator` alone. `updateSpecificPaths` calls a new `writeCacheOutside` in place of `refreshFsScanCache`
- `pkg/pipeline_update.go` - `performPipelineScan` takes the cache, and passes it on with the paths. `runUpdatePipeline` takes `paths` and `cache` in place of `rightIter`, makes the scan iterator, and sets the field of the sink. `indexRetainedError` becomes `updateWarningError`
- `pkg/scan.go` - `scanPath` starts at the root and hands the paths to `scanPathRecursive`, which queues by name in a directory that only leads to a path
- `pkg/walker_wire.go` - sends no paths, with a comment that says why, and a new `checkScanReply` runs before the first entry is sent
- `pkg/wire_client_shell.go` - `buildFindPipeline` loses `paths`, and `ScanMetadata` refuses a request that names some

### Supporting Changes
- `pkg/status.go` - `promoteCacheIndex(ms, tempName) error`, the rename and the cleanup out of `finaliseStatusCache`, which calls it and treats an error as now
- `pkg/repo_local.go` - the new name of the warning type
- `pkg/index_loading.go` - `overlayCache` is folded into `mainCacheIterator`
- `pkg/format/entry.go` - the constant `MaxEntrySize`. Users: `entry.go` itself, `pkg/format/codec.go`, `pkg/format/transcode.go`, `pkg/recovery.go` (the entry size, not `MaxPathLength`), `pkg/index.go`, `pkg/walker_wire.go`
- `cmd/dcfh/update.go` - the help text, and the comment on `renderUpdateResult`: the tree is not shown with a warning, as it would cover it
- `CLAUDE.md` (lines 339 and 368) - `update` compares with `main.idx` alone, and the cache only supplies hashes
- `docs/ARCHITECTURE.md` - the same in section 8, "Status writes cache.idx". There and in the index table: an update with a path writes `cache.idx` too, by copying. `docs/architecture-v0.7.md` stays, as `docs/README.md` marks it as historical
- Tests with a changed expectation or call:
  - `pkg/update_stats_test.go`: `path-scoped` becomes `RepoStats{3, 18}`, with its comment. The comment of `path-scoped` in `TestApplyRenameFaultWarns` changes, and its totals stay `{1, 7}`, as `main.idx` is empty there. `TestApplyVanishedTempFails` gets the new type name
  - `pkg/status_interrupt_test.go`: `TestPathUpdateInterruptedInRefresh` keeps `out.txt` in `main.idx`. There is no second scan to mark any more, so the rename of `main.idx` does the cancelling, through `fsRename`
  - `pkg/streaming_ab_test.go`: `referenceUpdate` and the streaming side compare with `main.idx` alone, with the cache as lookup. In `TestCorruptMainIndex` a full update adds all three files. `TestCorruptCacheIndex` no longer allows "failed to update cache", and expects the warning with a path
  - `pkg/iterator_filesystem_test.go`: the calls that pass the absolute directory pass no paths. `TestFilesystemScanIterator_SpecificPaths` passes `specific.txt`, and checks the path that it finds instead of only logging it
  - `pkg/wire_client_shell_test.go`: calls. The quoting test keeps the root only
- New tests: see e-

- **Deletes**: deduplicatePaths, isPathUnder, overlayCache, indexRetainedError

## Implementation Steps
Each step ends with code that compiles and passes `go test ./pkg/... ./cmd/...`. Tests come first in a step, and are seen to fail.

### Step 1: The comparison and the walk
These belong together: a limited walk without the rule in the sink is the fault that this task fixes.
- [ ] Write the tests of e- for FR1 to FR5 on a local repository
- [ ] `insidePaths`, and in `scanWriteSink` a `paths []string` field with a method `inside`. A path that cannot be read is an error, and never "outside"
- [ ] `OnMatch`: a left entry with a deletion mark goes to `OnRightOnly`. Outside, `emit(left, OpUnchanged, false)`. This comes before `needsHash`, as that is true on a read error
- [ ] `OnLeftOnly`: after the check for a deletion mark, outside, the same `emit`
- [ ] `OnRightOnly`: outside, return
- [ ] `emitHashed`: a cached entry that is marked as deleted, or whose mark cannot be read, is no match
- [ ] `performPipelineScan` and `runUpdatePipeline` take `paths` and `cache *skiplistWrapper`. `runUpdatePipeline` makes the iterator and sets `sink.paths` from the same argument. The comment on the field says why
- [ ] `updateFullRepository`, `updateSpecificPaths`: load the cache before anything else. No overlay. If it does not load, the full route goes on with nil, which the sink takes as "no hashes known". The route with paths takes an empty one, `NewSkiplistWrapper(16, CacheContext)`, as `writeCacheOutside` goes through it
- [ ] `scanPathRecursive`: a directory for which `insidePaths` is false queues `nextParts` instead of its children, see below
- [ ] `wireWalker` sends no paths. `buildFindPipeline` always starts at `.`. `shellClient.ScanMetadata`: a request with paths is an error
- [ ] Fold `overlayCache` into `mainCacheIterator`. A load error closes the base, as now
- [ ] Change the present tests that are listed above, and name each in f-

### Step 2: The path arguments and the cache
Until this step, a path that is not clean matches nothing. So it is part of the same commit as step 1.
- [ ] Write the tests for FR6, FR7 and FR9
- [ ] `normaliseUpdatePaths(root string, args []string) ([]string, error)`, see below. `runUpdateCollecting` calls it before `applyOverridesToScanRun`, and chooses the route by its result
- [ ] `promoteCacheIndex`, out of `finaliseStatusCache`
- [ ] `writeCacheOutside(ctx, cache, paths) error`, see below. Its error keeps the present wrap, "failed to update cache"
- [ ] `updateWarningError{Totals, Err}` in place of `indexRetainedError`. `updateSpecificPaths` returns one if the cache did not load, after the new cache is in place

### Step 3: The remote reply
- [ ] Write the tests for NFR4, with a fake `WireDriver` that returns a fixed list
- [ ] `MaxEntrySize` in `pkg/format/entry.go`, used wherever a larger entry is refused
- [ ] `checkScanReply(files []FileMeta) error`, called in `wireWalker.Walk` after `ScanMetadata`

### Step 4: Texts
- [ ] Help text of `update`: "the cache is always refreshed against on-disk truth" goes, and the paragraph "Push-down side effect" is replaced. The new text says that:
  - with paths, only entries inside them change, and all others keep their entry in the main index
  - a file that is ignored is dropped from the main index if it is inside the paths, or if there are none, and `status` then calls it added once it is no longer ignored
  - with paths, nothing else is scanned, so `status` has to run before `dupes` knows of changes elsewhere
  - a path is read from the root of the repository
- [ ] The two documents above

### Step 5: Validation
- [ ] `go test -race -short ./...`, `make lint`
- [ ] Repeat the runs of b-, "Baseline", with the built tools
- [ ] Search for text that still describes the old behaviour: `overlayCache`, `main+cache`, "path-scoped", "Pass nil", "second scan", "delta pass", "refresh pass"

## Code Changes
Only what is easy to get wrong.

### The sink
```go
func (s *scanWriteSink) OnMatch(left, right BinaryEntryInterface) error {
	// A left entry marked as deleted counts as not there.
	if deleted, err := left.IsDeleted(); err == nil && deleted {
		return s.OnRightOnly(right)
	}
	inside, err := s.inside(left)
	if err != nil {
		return err
	}
	if !inside {
		return s.emit(left, OpUnchanged, false)
	}
	// as before: needsHash, record, emitHashed
}
```

### The walk
```go
// nextParts names what to look at in dir, which leads to some of the paths.
// It does not list dir: a listing can fail, and would make the paths look gone.
func nextParts(dir string, paths []string) []string {
	var parts []string
	for _, p := range paths {
		rest := p
		if dir != "." {
			var below bool
			if rest, below = strings.CutPrefix(p, dir+"/"); !below {
				continue
			}
		}
		name, _, _ := strings.Cut(rest, "/")
		parts = append(parts, filepath.Join(dir, name))
	}
	slices.Sort(parts)
	return slices.Compact(parts)
}
```
The caller joins each part to the root, and puts them into the queue with `insertSorted`.

### The cache
```go
func (ms *MetaStore) writeCacheOutside(ctx context.Context, cache *skiplistWrapper, paths []string) (err error)
```
1. `cache.ForEachRef(ctx, ...)`: skip a path for which `insidePaths` is true, else keep the serialised copy. The callback cannot return an error, so it stores one and stops
2. `NewTempIndexWriter` on `GenerateTimestampedFileName("cache")`, one `WriteSerialised`, `Close`
3. `ctx.Err()`, then `promoteCacheIndex`

On any error the new file is removed. It would otherwise be laid over `cache.idx` by the next load. The name can be that of a file which is loaded already; the writer unlinks it first, so its mapping stays whole.

### The path arguments
```go
// normaliseUpdatePaths returns the arguments as clean paths relative to the
// repository. An empty result means the whole repository.
func normaliseUpdatePaths(root string, args []string) ([]string, error) {
	base := root
	if IsRemote(root) {
		uri, err := ParseRepoURI(root)
		if err != nil {
			return nil, err
		}
		base = uri.Path
	}
	paths := make([]string, 0, len(args))
	for _, arg := range args {
		rel := arg
		var err error
		if filepath.IsAbs(arg) {
			rel, err = filepath.Rel(base, arg)
		}
		// IsLocal must see the argument before Clean, which turns "" into ".".
		if err != nil || !filepath.IsLocal(rel) {
			return nil, fmt.Errorf("path %q is outside repository %q", arg, root)
		}
		paths = append(paths, filepath.Clean(rel))
	}
	if slices.Contains(paths, ".") {
		return nil, nil
	}
	return paths, nil
}
```

### The remote reply
A name is bad if `!filepath.IsLocal(name)`, `filepath.Clean(name) != name`, `name == "."`, it holds a NUL byte, `BESizeFromPathLen(len(name)) > format.MaxEntrySize`, or `name <= prev`. `prev` starts empty. The error is `bad scan reply from the remote side: entry %q: <what is wrong>`, and for a name with U+FFFD it adds: `(the remote tree may hold names that are not valid UTF-8; ssh+shell:// can read them)`.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Not in this task, each with a backlog entry: `status` on a damaged `cache.idx` (`XK8Bw8u6nd47nP2fkkePxA`), local paths that are too long (`h8dKO4dp-oUROShDLHEEww`), `shouldIndex` (`tKcdOeqXZRGvBWtRN_qNtw`), and those named in b-.

To retire when the task ends: `57_H_ak7LB-6rfHmTrV5Gw`, `zQc7v1EjtP1tr2sQwYnEgQ`, `IrGqFHnGqMeHZ5NYrPxaNQ`, `QEtUXE192Ozx9Cvy_Vvt0w`.

## Decomposition Check
No new signal (see a-). Steps 1 and 2 cannot be shipped apart, and steps 3 and 4 are small.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Carried out as planned. The reviews of f- added the fixes to `--ignore`, to links that are followed, and to OR in filters.

## Lessons Learned
Naming each present test that had to change, with its requirement, made it plain which failures were expected.
