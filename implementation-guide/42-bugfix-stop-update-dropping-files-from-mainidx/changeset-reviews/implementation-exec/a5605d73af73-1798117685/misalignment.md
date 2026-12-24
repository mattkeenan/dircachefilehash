<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 42
     Window start: a5605d73af7366268a29a3834a94b53517f093d6   Run key: a5605d73af73-1798117685
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; as robustness-2 (Correct)
- misalignment-2: applied — minor; as best-practice-1 (Correct)

# Misalignment review: task 42, implementation-exec (second round)

I read the whole changeset, the alignment set and the previous misalignment report. I checked the code around each change in the working tree. This was by reading only: I ran no test, so the behaviour in findings 1 and 2 is traced through the code, not observed.

## Alignment set
**Degradation:** the header shows `defects: 1` (`central-template-pool`, `applies-when-truncated`) and `dropped: 0`. The visible part of that condition concerns workflow templates and phase sets. This changeset touches only Go files under `pkg/`, so it is not met.

- `.cwf/docs/conventions/standing-requirements.md`: used for the grades below.
- `.cwf/docs/glossary.md`: no term is misused.
- The session, shell, subagent-tool and worktree entries do not apply.

## Previous findings
All three are fixed in the code:
- `Walker` states what `paths` must look like, and `NewFilesystemScanIterator` points to it.
- `longestName` replaces both test loops, and the `binary_entry_skiplist.go` comment names `format.MaxEntrySize`.
- The `OnLeftOnly` comment is rewrapped.

## Reuse of existing code
- **`writeCacheOutside`** now loops over `NewBinaryEntrySkiplistIterator`, as the rest of the package does. That iterator accepts a nil skiplist, so dropping the empty-cache fallback is safe, and both update routes now treat an unloadable cache alike.
- **`ForEachRef`** has no caller left in any Go file, so its removal is sound.
- **`enqueueNext`** builds on `insidePaths`, `enqueueDirChildren` and `insertSorted`, and removes the second join.
- **The directory rule in `statAndFilter`** reuses the present "nil info means stat data is unavailable" route instead of a new filter type. That is the right mechanism, but it has the gap in finding 1.
- **Tests** reuse `baseRepo`, `withMS`, `checkIndex`, `writeFile` and `mustUpdate`. `slices.Sorted(maps.Keys(m))` replaces a hand-written loop.

## Findings

1. **A size or age `--ignore` now stops a later `--ignore --name` from skipping a directory**
   - **Where:** `pkg/scan.go`, `statAndFilter`, lines 162-168.
   - **What happens:** a directory is now evaluated with nil info, so a size or age test returns `errScanFilterUnavailable`. `OrExpression.Evaluate` (`pkg/filter.go:540`) returns at once when its left side fails, and never asks the right side. `scanIgnoreDrops` then swallows the error and keeps the directory.
   - **Example:** `dcfh update --ignore --min-size 1M --ignore --name build`. Before this change, the size test on the directory `build` was false, the name test matched, and it was skipped. Now it is walked. `NameTest` looks only at the last part of a path, so `build/x.o` does not match either, and those files go into `main.idx`.
   - **Order matters:** with the two segments swapped, the directory is still skipped.
   - **What it diverges from:** the new comment says that `--ignore` judges a directory by its name and path. `dcfh status --help` says that `--ignore` groups OR together and that any match subtracts.
   - **Fix:** when the left side of the OR fails with `errScanFilterUnavailable`, evaluate the right side, and return true if it matches. Otherwise return the error as now. Only the scan-time adapter produces that error, so `dcfhfind` is not affected. This also cures the same older gap for `--ignore --hash X --ignore --name build`.
   - **Test:** `TestSizeFilterSparesDirectories` uses a single filter, so it cannot see this. Add a case with a size segment before a name segment.

   Grade: Correct, important

2. **The directory rule misses a followed symlink to a directory**
   - **Where:** `pkg/scan.go`, `statAndFilter`, line 165.
   - **What happens:** `info` comes from `Lstat`, so `info.IsDir()` is false for a symlink. `resolveSymlinkForScan`, which returns the target's info for a followed directory symlink, runs only afterwards. The size and age tests therefore judge the link itself.
   - **Effect:** with `--symlinks all --ignore --max-size 10k`, the link is a few bytes long and is dropped. Everything below it then looks deleted, which is the fault this change cures for plain directories.
   - **Fix:** apply the same rule to a symlink whose target is a directory, for example by resolving the symlink before the filter. If it is left as it is, the comment should say that followed symlinks are still judged by their own size and age.

   Grade: Correct, minor

## Noted, not a finding
`trySkipToNextEntry` in `pkg/fix_entry_workflow.go` (lines 324 and 342) still uses a bare `< 4096`, so it does not accept an entry of exactly `format.MaxEntrySize`. This changeset does not touch that file, and the code is a resync heuristic. It could go in the backlog.

```cwf-review
state: findings
findings: 2
summary: reuse is sound and the earlier findings are fixed, but judging directories without size data makes a size or age --ignore placed before a name --ignore stop that name from skipping a directory, so its files enter the main index; followed symlinks to directories are still judged by the link's own size
```