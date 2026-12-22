<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation-exec   Task: 38
     Window start: f09edd14b4578594fdc1a8a6e5148d9c4ce16b72   Run key: fb8245c8ee58-1797947618
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; the same fix as best-practice-1 (Correct)
- robustness-2: applied — minor; the same fix as security-1 (Correct)
- step-back: yes — see security; reversal: robustness-1 of round 2

# Robustness review: Task 38, implementation-exec, third round

Paths are relative to the repository root. `tools/` means this task's `tools/` directory. Line numbers are those of the files as they stand. I read the code and did not run the tests or the rehearsal.

## What I checked

- I read the changeset, and all of `tools/scrub` and `tools/rehearse` as they stand.
- I read the new tests in `tools/check-plants`.
- I read this lens's previous report, whose marker names this lens, and checked its three findings against the code.
- I read `scratch_dir`, `scratch_parent` and `_scratch_levels` in `CWF::Common`, which `load_cwf` now relies on.

## Earlier findings

- **Check after the push:** `check` now judges only branches and tags, and has its own exit code and next step. The advice works after a push: `restore` sets the scrubbed `.git` aside, `list` records GitHub's new ids, and `run` accepts that state. One gap is left in how the skipped refs are described (finding 2).
- **Second interrupt in the rehearsal:** fixed. `finish` ignores the three signals before the copying and deleting, and `rm` inherits that.
- **Tracked directory that became a file or a link:** fixed when the files below it are missing or different. A link that leads to the same files is not covered (finding 1).

The three advisory points are handled too. `parse_tree` and `names_of` now die on a missing object, with a test. The file of names is in `work`, which the next command clears.

## Other changes that hold up

- **Two guards removed from `tools/rehearse`:** neither could fire. `set -euo pipefail`, inside the mount too, already stops on those failures.
- **`exit => 3` removed from the stops in `cmd_restore`:** no effect. `main` gives 3 for every stop of `restore` without its own code, and `cmd_run` sets 3 itself.
- **`load_cwf`:** it refuses a scratch directory that is a link or cannot be made. The `rmdir` calls can only remove empty directories.
- **A kill during `--discard-later-work`, after the link or file was moved:** recoverable. The files below then count as missing, so a second run puts them back.

## Findings

1. **A tracked directory replaced by a link to the same files is not seen as later work**
   See `tools/scrub` 1362-1365 (`@edited`), 1380 (`%in_the_way`), 1257-1258 (`refresh`) and 1284-1285 (`put_file`).
   - `file_version` uses `lstat` on the whole path, which still follows a link in a parent directory. If a tracked directory was moved elsewhere and linked back, each file below it has the expected version and is not in `@edited`. `%in_the_way` is built only from `@edited`, so the link is not noticed.
   - If no file below differs, `restore` goes on, even without the option. `refresh` then writes the original versions, which hold the private text, through the link to a place outside the repository.
   - If only some files below differ, `--discard-later-work` moves the link away but puts back only those files. The unchanged ones are then missing. The end message names them, but the exit code is 0, and a second run with the option is needed.
   - The design says that a link in the place of a tracked directory is moved aside in every row. The new test links to an empty directory, so every file counts as missing and neither case shows.
   - Nothing is lost for good, and the owner would have to do this between the swap and the restore.
   - Fix: count a path as edited when `not_a_directory` is defined for it. That is one more condition in the `grep` at 1362. The stop then names the files, and the option moves the link and puts all of them back. Extend the link test so that the target holds the same files.
   Grade: Correct, minor

2. **`check` skips every ref outside branches and tags, but its reason is not true for all of them**
   See `cmd_check` in `tools/scrub` 519-534, and the notes at 1196-1198.
   - The message says these refs are not scanned "because no push changes them". A push can create, move or delete refs in most other namespaces, and this repository has several of its own.
   - If such a ref was ever pushed, it can still lead to the old history. `check` then exits 0 and tells the owner that nothing can be done, although deleting the ref would help.
   - No earlier step catches it. `kept_refs` (394) compares only GitHub's branches and tags with the kept refs, and `list` prints only a total.
   - I did not check whether GitHub holds such a ref. That needs the network or the private record.
   - Fix: print the skipped count for each namespace, taken from the copy at run time, and ask the owner to compare it with the end of the notes. The committed script then names none of them, as decision 5 asks. Say "not scanned: not a branch or tag" instead of the present reason.
   Grade: Correct, minor

## Advisory, not counted

- `unloose` in `tools/check-plants` (184-196) empties the pack directory inside its loop. With more than one pack, the second `rename` fails. It dies loudly and affects only the test; moving all packs first would avoid it.
- The next step that `check` prints is the full way back, even when the only finding is a generic text without a verdict. There, a verdict committed on `main` and pushed normally should be enough, as the test with a made-up path suggests.

```cwf-review
state: findings
findings: 2
summary: Restore does not notice a tracked directory replaced by a link to the same files, so it can write unscrubbed files through the link outside the repository or leave some files missing; the check after the push skips every ref that is not a branch or tag and says no push can change them, which is not true for all such refs
```