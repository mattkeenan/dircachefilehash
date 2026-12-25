# Stop update accepting paths it cannot use - Implementation Plan
**Task**: 46 (bugfix)

## Task Reference
- **Tracker ID**: internal-46
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/46-stop-update-accepting-paths-it-cannot-use
- **Template Version**: 2.2

## Goal
Implement Stop update accepting paths it cannot use following the approved design and requirements.

## Trade-offs
- **Spends / buys**: buys `Correct` (no success for a path that nothing was done with, and the file that the user means is updated). Spends one lookup for each path, one field, one small type, and compatibility for scripts that gave paths from the root in a subdirectory
- **Expected size**: 110
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `cmd/dcfh/common.go` - the new function `pathsFromCwd`
- `cmd/dcfh/update.go` - calls it, escapes the verbose output, new help text
- `pkg/update.go` - `normaliseUpdatePaths`, `runUpdateCollecting`, the check and its error type
- `pkg/scan_context.go` - the new field `named` of `ScanRun`
- `pkg/scan.go` - the check of the local walk
- `pkg/walker_wire.go` - the check of the remote walk, and its lookup

### Supporting Changes
- `pkg/walker.go`, `pkg/repo.go`, `pkg/iterator_sorted_refs.go` - comments
- `pkg/update_paths_test.go`, `cmd/dcfh/update_paths_cli_test.go` - `TestUpdatePathNamesNothing`, `TestUpdatePathNotReached` and `TestUpdateHelpOnPaths` change, see Step 5
- `pkg/named_paths_test.go`, `cmd/dcfh/update_cwd_cli_test.go` - new, all other tests of this task

## Implementation Steps
### Step 1: See the fault
- [ ] Build the tool as it is to `dcfh-before` in the scratch directory of the task
- [ ] Write the tests of e-. Those of changed behaviour fail now, for the reasons that a- gives; those of paths that stay accepted pass now, see Step 6

### Step 2: The check (D3, D4)
- [ ] `ScanRun.named`: the paths that have to name something, clean and below the root, without the root itself. The comment says that a walker has to give them to `checkNamed` before it sends a file; the one at `Walker` says so too
- [ ] `pathCheckError` is a struct that embeds an error. It only marks the error on its way through the pipeline: `runUpdateCollecting` returns what is in it
- [ ] `(ms *MetaStore) checkNamed(ctx, names, onDisk func(string) bool, notFound string) error`:
  - copy the names, and drop those that are on disk. If none is left, return nil
  - load `ms.IndexFile` with `loadIndexShared`. On an error return a `pathCheckError`: the first path that is left, "is not on disk" or what `notFound` says, and "failed to load main index: ..."
  - take a reference to the file of the index with `IncRef`, if it has one, and give it back with a deferred `DecRef`. Nobody waits for the walk when a run is cancelled, so the repository can be closed, and the index unmapped, while this pass reads it. The reference is taken before the first `Next`, which looks at the context: a repository is closed only after that is cancelled
  - go through `newSortedRefsIterator`. For each entry that is not marked as deleted, drop the names that `hasPathPrefix(path, name)` finds. Return nil once none is left. Close the iterator in any case; an error of the iterator or of an entry is returned as it is, never taken for "no entry"
  - return a `pathCheckError` that quotes the first name left: `path %q names nothing: <notFound>, and main.idx has no entry for it`
- [ ] `notFound` is "it is not on disk" for the local walk, and "the scan of the remote side did not find it" for the other

### Step 3: Both walks (D2)
- [ ] `normaliseUpdatePaths` returns all paths, the root as ".". Its comment changes
- [ ] `runUpdateCollecting`: sets `sr.named` to the paths other than ".". If one of them is ".", or there are none, it updates everything. If the error of the update holds a `pathCheckError`, the error in that is returned alone
- [ ] `scanPathRecursive`: after `checkRoot`, `checkNamed` with a lookup that is false only if `os.Lstat` below `RootDir` fails and `isGone` says so. After, because a root that is gone has to be reported as such
- [ ] `wireWalker.Walk`: between `addReplyUnread` and `takeTooLong`, `checkNamed` with a lookup that is true if the reply lists the path, if the first name in it at or after the path and "/" is below the path, or if `sr.unread.covers` it. The binary search of `addReplyUnread` becomes a small function that both use
- [ ] The comment at the start of `Walk`, and the one of `sortedRefsIterator`: it gives the entries as they are stored, and who needs them in order has to check `Index.Sorted`

### Step 4: The command (D1)
- [ ] `pathsFromCwd(root string, args []string) ([]string, error)`: returns `args` as they are if `dcfh.IsRemote(root)`. Else each argument that is neither empty nor absolute becomes `filepath.Rel(realRoot, filepath.Join(realCwd, arg))`. `realCwd` is `os.Getwd` and `realRoot` the root, both through `filepath.EvalSymlinks`, and both looked up once, at the first such argument. An error names what could not be found out, with the directory quoted
- [ ] `update`: calls it after `findDcfhRepo`, and before anything is printed. The result goes to `ApplyRequest.Paths`; `renderUpdateResult` and the verbose output keep the arguments as typed, the latter through `dcfh.SanitiseLabel`
- [ ] Help: relative paths are read from the current directory, or on an ssh repository from the root of the remote tree. A path that names nothing, on disk or in the main index, is an error, and then nothing is updated
- [ ] The comment of `ApplyRequest.Paths`: absolute or relative to the root; one that names nothing is an error

### Step 5: Present tests
- [ ] `TestUpdatePathNamesNothing`: expects the error, and that nothing changes
- [ ] `TestUpdatePathNotReached`: for the two ssh kinds, `link/x` is refused, and nothing changes
- [ ] `TestUpdateHelpOnPaths`: the new sentences
- [ ] If another test fails, look first whether a requirement contradicts it; name it in f-

### Step 6: Validation
- [ ] `make lint`, `go test -race ./...`
- [ ] Break each thing that lets a path pass once, see a test fail, and put it back: the answer of `isGone` in the local lookup; the name itself, the first name below it, and `covers` in the lookup in the reply; the pass over `main.idx`, and there the mark for deleted entries; the return before `main.idx` is loaded. The reference to the index too
- [ ] Compare the indexes that `dcfh-before` and the new tool make from the root of the same tree, with paths that name something: they are the same but for time and checksum (last criterion of a-)

## Code Changes
None that need more than the steps say.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
Nothing of the design is left out. If something has to be, the owner decides.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All steps done. 157 production lines added, comments and help included

## Lessons Learned
An estimate of lines has to count comments and help text
