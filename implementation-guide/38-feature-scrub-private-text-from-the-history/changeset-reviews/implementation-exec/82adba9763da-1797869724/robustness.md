<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation-exec   Task: 38
     Window start: c43a68570ad2cefa932bdd6d98c4d0b452f9c57f   Run key: 82adba9763da-1797869724
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; writing a report never dies; a test fills the disk after the swap and sees the original come back (Correct)
- robustness-2: applied — important; as best-practice-1, and the old-object check needs one answer for each id (Correct)
- robustness-3: applied — important; a `.git` that is neither a directory nor missing is refused, and only a scrubbed one is set aside; tested (Correct)
- robustness-4: applied — important; the check is for `list` and `run` only, and a stop before the paths are known says "not looked at"; tested (Correct)
- robustness-5: applied — minor; one function reads the state from the disk, unfinished working files included, and the header's exit codes are reworded (Correct)
- robustness-6: applied — minor; later work is kept before anything moves, and a non-file is moved aside; tested with a link and a directory (Correct)
- robustness-7: applied — minor; a lock on the scrub directory's marker, taken by every command and by `rehearse`; tested (Correct)
- robustness-8: applied — minor; as best-practice-1, with SIGPIPE ignored around the write (Correct)
- robustness-9: applied — minor; as security-2 (Correct)

# Robustness review: Task 38, implementation-exec, first round

Paths are relative to the repository root. `tools/` means this task's `tools/` directory. Line numbers are those of the files themselves. This lens has no prior round. I read the code and did not run the tests.

## What I checked

I read all of `tools/scrub`, `tools/rehearse` and `tools/check-plants`, and the plans they implement. I compared the script's process and I/O handling with CwF's own: `_run`, `scan` and `fix_clear` in `CWF::Privacy`, the write and feed routines in `CWF::IO`, `scratch_parent` in `CWF::Common`, and the batch reader of `cwf-history-scrub`. I also checked `.gitattributes` for filters that would break the raw file comparison; I found none.

## What is sound

- One atomic exchange means `.git` is never missing during the swap.
- The refresh touches a file only while it holds exactly the other version, and renames whole files into place.
- The restore works from what is on disk, and the kill points are tested with a real `SIGKILL`.
- The start state is recorded before the refs are read, so a change in between is caught later.
- Leftovers are removed only if they carry the script's marker.
- The refusal test in `prove` also checks that the refusal came from the privacy rule.
- The push names the expected commit for each ref and is all-or-nothing.
- The scratch directory that `prove` removes belongs to the clone alone.

The weak spots are mostly in second-order failures: a fault while handling a fault, and states next to the ones the restore table lists.

## Findings

1. **A full disk after the swap skips the automatic restore and loses the "do not push" message**
   `logged()` (`tools/scrub` 86-92) writes a file and can die.
   - `cmd_run` calls it at line 622, after the last check has failed and before `cmd_restore(0)` at line 623. Neither call to `logged()` there is inside an `eval`.
   - The likeliest fault in `refresh` is a full disk, because the run has just written several copies of the repository. In that case `logged('problems', ...)` dies too, and the restore is never tried.
   - Control then reaches `main`, which calls `logged('fault', ...)` at line 70, also outside its `eval`. That dies as well.
   - The owner sees a raw Perl error that contains an absolute path. The three lines, the restore command and exit code 3 are all missing, while the unconfirmed `.git` is in place. This breaks FR7, NFR2 and NFR4 in the case they exist for.
   - Fix: make `logged()` never die. Wrap its body in `eval` and return a short "could not be written" note on failure.
   - A test can make `reports` unwritable at `after-exchange`.
   Grade: Correct, important

2. **The input given to git is written without an error check, so the leftover-object check can pass on a cut-off list**
   `spawn` (`tools/scrub` 118-123) writes `$o->{stdin}` to an anonymous temporary file and ignores the results of `print`, `flush` and `sysseek`.
   - If the temporary file system is full, git gets a shortened list and still exits 0.
   - `old_objects` (from line 949) feeds every replaced id this way. An id that is not sent is not reported, and a half id comes back as `missing`, which the filter drops. So "no old object is left" can pass without having looked. The same check is used before the swap and in `confirm`.
   - `CWF::IO` checks both the print and the close of its temporary files, and says that a full disk surfaces there.
   - Fix: add `or die` to the three calls. `old_objects` could also check that it got one answer line per id.
   Grade: Correct, important

3. **`restore` files the only backup under the name of a disposable leftover when `.git` is neither a directory nor missing**
   `$kind` in `cmd_restore` (`tools/scrub` 1244) can return `other`, for example when `.git` is a file or a symbolic link.
   - The stop at 1251-1253 looks only at `$out` in that case, so `other` with an original backup goes on.
   - Neither branch at 1272-1277 applies, so nothing is moved into place.
   - Lines 1280-1281 then rename the backup, which is the original, to `scrubbed-<stamp>`. That is the name used for the set-aside scrubbed copy.
   - `block()` probably fails next. The following restore finds no backup.
   - The swap itself cannot leave this state, so it is unlikely. But the result is the only copy of the old history under a name that says it can go.
   - Fix: stop unless `$in` is `original`, `scrubbed` or `none`. Set `$other` aside only if its kind is `scrubbed`.
   Grade: Correct, important

4. **A `shallow` or grafts file in the scrubbed `.git` blocks `restore`, and the message then claims the original is in place**
   `find_paths` (`tools/scrub` 211) applies this check to every command.
   - For `restore` it tests the `.git` that is about to be moved away. A later fetch with a depth limit would therefore block the way back to an intact original.
   - The check stops before `%P` is set at line 212, so `main` cannot look at the disk. It falls back to "unchanged, the original is in place", which can be false. The stops in `clean_env` and for an extra worktree have the same false default.
   - Fix: apply the check to `list` and `run` only, or test the backup for `restore`. When `%P` is empty, say "not looked at", as the stop at 205-206 already does.
   Grade: Correct, important

5. **Some stops report the wrong state or exit code**
   The comment at `tools/scrub` 71 says the state is read from the disk, but these cases do not follow it.
   - Lines 625-628: if the automatic restore dies after its own exchange, the text still says the scrubbed `.git` is in place. The original is.
   - `main` 74-76: if `restore` dies after the exchange, during the refresh, it says "unchanged, the original is in place", although working files may still hold the scrubbed versions.
   - If `remove_work` fails after the result is confirmed (line 631), or `run` is started on a finished result, the exit code is 1. The header defines 1 as "the original is in place".
   - All of these err on the safe side for pushing.
   - Fix: work the state out in one place from the marker and the directory kinds, and add "the refresh of the working files is not finished" where it applies.
   Grade: Correct, minor

6. **`--discard-later-work` cannot finish when a tracked file has become a directory, and one copy is not checked**
   See `tools/scrub` 1283-1295.
   - `File::Copy::copy` fails on a directory. This happens after the exchange, so the restore stops before the refresh, and running the same command again fails in the same way. The message gives that same command as the next step.
   - The `symlink` at 1289 has no error check, unlike the `copy` beside it. If it fails, the edited link is overwritten and lost, against "no edit is lost".
   - Fix: make all copies before the exchange, move a non-file aside with `rename`, and check `symlink`.
   Grade: Correct, minor

7. **Nothing stops two commands from running at once**
   `new_work` calls `remove_work` (`tools/scrub` 231-248), which deletes any `work` directory that has the marker. A live run has the marker too.
   - `scrub list` started in a second terminal during the hour-long run deletes that run's result under it. `tools/rehearse` 47-50 does the same to a live rehearsal.
   - The run will nearly always fail before the swap, which is safe. But after `check_result` nothing checks again that all objects are there, and `old_objects` counts a missing object as good. So a partly deleted result is not certain to be caught.
   - Fix: take a non-blocking `flock` on the `.scrub-dir` file in all three commands and in `rehearse`, and stop if it is held. The kernel drops the lock on a kill, so it needs no cleaning.
   Grade: Correct, minor

8. **If the git object reader dies, the script can end without a message**
   `batch` (`tools/scrub` 351-366) returns nothing both for a missing object and for a git process that has stopped.
   - After a stop, the next `print` to it raises `SIGPIPE`, which kills the script with no three-line message. In between, callers such as `check_result` and `known_items` treat an undefined type as "not a commit" and go on.
   - `read_object` in `cwf-history-scrub`, which d- names as the model, separates the two cases: "git cat-file stopped" and "object is missing".
   - Fix: die when `readline` returns undef, and ignore `SIGPIPE` around the print, as `CWF::IO` does.
   Grade: Correct, minor

9. **The rehearsal's cleanup can stop early and leave the full unscrubbed copy without saying so**
   `finish` in `tools/rehearse` (55-64) runs under `set -e`.
   - If one of the three `cp` commands fails, for example on a full disk, the trap ends before the copy is deleted.
   - `chmod ... && rm -rf ...` also skips the deletion if any single `chmod` fails, and the exit status can still be 0.
   - The header promises that the copy is deleted at the end. The next rehearsal does remove a marked leftover, and the notes list it, so the effect is limited.
   - Fix: use `set +e` in the trap, always try the `rm`, and print a line if the directory is still there.
   Grade: Correct, minor

## Advisory, not counted

- `kept_refs` (`tools/scrub` 323) treats every non-zero exit of `git merge-base` as "does not share main's history". Exit 1 means that; 128 is an error. Stopping on anything else would avoid a ref being left out because of a fault. The printed counts help here.
- A `sync` just before the exchange would extend the protection from kills to power loss. The changed-files list, the marker and the copied script are all written moments earlier.
- A check of free space among the refusals would turn most full-disk cases above into a refusal at the start.

```cwf-review
state: findings
findings: 9
security: 2
summary: A full disk after the swap skips the automatic restore and its do-not-push message; an unchecked write to git's input can make the leftover-object check pass falsely; restore can misfile the only backup if .git is a file, and is blocked by a shallow file in the scrubbed .git
```