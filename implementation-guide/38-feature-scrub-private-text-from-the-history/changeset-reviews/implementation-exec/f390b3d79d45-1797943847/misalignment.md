<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation-exec   Task: 38
     Window start: c6548958487f13530d357f1b6a71f4626ecef132   Run key: f390b3d79d45-1797943847
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; as security-1: with the tag left out no lasting exception is needed, and the owner is asked to revoke the verdict (Correct)
- misalignment-2: applied — minor; as improvements-1 (Simple)
- misalignment-3: applied — minor; the scratch base now comes from CwF's own `scratch_dir`, with its checks (Simple)
- step-back: no — alignment with CwF's helpers and the plan, no change of approach; reversal: none

# Misalignment review: Task 38, implementation-exec (second round)

I read the whole changeset: the acceptance record, the b- change, and the changes to `tools/scrub`, `tools/rehearse` and `tools/check-plants`. I also read the full current `tools/scrub` and `tools/rehearse`, plans b-, c- and d-, and the f- file, which is in the working tree but not in the changeset. I compared the code with the CwF code it uses or repeats: `CWF::IO`, `CWF::Common`, `CWF::Privacy`, `CWF::ReportPreserve`, `cwf-history-scrub` and `cwf-privacy-accept`. I read the copies installed in this repository. The script loads CwF from its separate checkout, which I did not open. I ran nothing; every finding comes from reading.

**The alignment set is degraded.** Its header shows `defects: 1`: the `applies-when` text of `.cwf/docs/abstractions/central-template-pool.md` is cut off. The part I could read does not apply, because no template or phase-set code changes. Nothing was dropped.

## First-round findings: all five are fixed

1. **File modes.** `spew` takes a mode, set on the open handle before the write. The copied and the restored git settings use it, and a test covers it.
2. **The `restore` copy.** It is written 0700 and run directly in the messages, the notes, `rehearse` and the tests.
3. **Project settings.** They are changed with `read_json` and `write_json(..., mode => 'preserve')`; both regexes are gone.
4. **CwF source.** `rehearse` takes the home from the user database and refuses a path that is not absolute, as `tools/scrub` does.
5. **Quoting.** The remote address goes through `shell_quote`. Unusual characters in the repository or checkout path are refused before any command is written.

## Checked, and not findings

- **The script's own lock.** `CWF::IO::with_flock` runs a closure and needs CwF loaded. `restore` may use core Perl only, and the lock must last for the whole process.
- **Run-key test in `compare_text`.** It now recognises the same two forms as the scrub tool's keep rule: after `run` or `round`, and in a path.
- **Fewer git files copied into the result.** This matches D6 in c-. The hooks directory holds only samples, because the active hooks path is a tracked directory. The per-worktree settings file is inert, because its extension is not switched on.
- **Finding lines formatted by hand.** `CWF::Privacy::finding_line` leaves out the kind, which `check` needs.
- **Differences from c- and d-.** The `check` command, the lock, the own git runner and the fifth verdict are recorded in f-, where deviations belong.
- **`.cwf/docs/conventions/shell-hygiene.md`.** The notes run the push file as `sh <file>`. It is a one-command file without a shebang, not a script with its own interpreter, so I do not count it.
- **`.cwf/docs/conventions/worktree-process.md`.** No worktree handling changed.

## Findings

1. **The acceptance record holds a verdict for a private text, but the record is defined for generic ones**

   `.cwf/docs/glossary.md` (acceptance record) defines `.privgrep-allow` as one line per finding "the owner judged generic". Decision 6 in b- says four of the five texts are generic and one is private and is replaced, and FR1 says only a generic text gets a recorded verdict. The fifth line, for the old log, records an exception for the private one. f- explains why: the scrub tool's check beforehand would stop without it.

   The line's purpose ends with the real run, but nothing says to remove it. It is carried into the scrubbed `main`, where it goes on accepting that text in a file of that name at the repository root. The project's ignore rules do not cover that name. So the commit-time privacy check, which this task switches on, would have a standing exception for a private text.

   Fix: keep the line for the rehearsal and the real run. Then have the notes, or h-, tell the owner to remove it from `.privgrep-allow` and run `cwf-privacy-accept --revoke`. Decision 6 or FR1 in b- should mention the temporary fifth verdict, as decision 8 does for the snapshots. This is the owner's file, so the owner decides.

   Grade: Correct, minor

2. **`scan_names` writes its temporary file outside the work directory**

   The script's own pattern is that temporary files live in `work`, which carries a marker and is cleared by `remove_work` and at the start of the next command. `check_final` follows it for the added commit's text. This change moves the list of names, paths and identity lines from there to the top of the scrub directory.

   `scan` stops the script when the scanner fails, and then the `unlink` after it is never reached. The same holds for a kill. The file stays behind, and `remove_work` no longer clears it. It may hold private text. The notes' list of things to delete does not name it, except through the final "then the directory itself". It is owner-only, so nothing leaks, but the cleanup the pattern gives for free is lost.

   Every caller, the test included, has already called `new_work`, so I see no reason for the move. Fix: write it to `$P{work}/names` again. If the move was needed for a reason I cannot see, remove the file before the stop is passed on and say why in a comment.

   Grade: Correct, minor

3. **`load_cwf` creates CwF's scratch base by hand, without CwF's checks**

   The new line calls `mkdir` on `$CWF::Common::SCRATCH_BASE` and ignores the result. CwF has one place that creates this level: `_scratch_levels`, reached through the public `CWF::Common::scratch_dir`. Its comments say why it is one place: the base sits under a world-writable directory, so a symbolic link there must be refused before anything goes through it, and a failure must be reported, not hidden.

   The hand-made version skips both. If the directory cannot be made, the script stops later with a message about private locations. If the base is a link, it is accepted, and `prove` later writes below it.

   Fix: `my ($dir, $kind) = CWF::Common::scratch_dir(38)`, and stop with `$kind` when it returns none. `list`, `run` and `check` all start inside the repository, which that function needs. It also creates this task's own scratch directory, which is harmless.

   Grade: Correct, minor

None of these affects the scrubbed result or the way back. Finding 1 is the one to settle before the merge, because it leaves a lasting exception in the privacy check.

```cwf-review
state: findings
findings: 3
summary: a temporary acceptance of a private text would stay in force after the scrub with no step to remove it; the names scan can leave a private temporary file outside the self-cleaning work directory; CwF's scratch base is created without CwF's symlink and failure checks
```