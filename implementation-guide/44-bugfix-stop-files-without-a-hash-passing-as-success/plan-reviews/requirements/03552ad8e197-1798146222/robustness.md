<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 44
     Window start: 03552ad8e1970d4eab220f705d630a70ae529724   Run key: 03552ad8e197-1798146222
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; AC1 says that the content changed, and AC3 has the unchanged file as its own case (Correct)
- robustness-2: applied — important; a root that cannot be entered is a failure of the run, and in AC5 (Correct)
- robustness-3: applied — important; the output of the hash tool about a file is not shown, which is simpler than carrying it into the warning, as FR4 no longer has a reason (Correct)
- robustness-4: applied — important; the definition lists what belongs to the file, all else is the run's, and AC6 names the errors (Correct)
- robustness-5: applied — minor; FR8 is limited to places that are covered and readable, and AC9 has the unreadable directory (Correct)
- robustness-6: applied — minor; Constraints says that these tools stay as they are (Correct)
- robustness-7: applied — minor; FR1 and AC3 drop such cache entries (Correct)
- robustness-8: applied — minor; FR9 says when a target is exact, by its length, and AC9 tests it (Correct)

I checked the plan against the hash pool, comparison sinks, both pipelines, `diff`, `update`, the wire and shell clients, the remote handler and the warning output. The core rule is sound: keep the old entry, warn, and fail on anything unclassified. The baseline claims I checked hold. The findings are one criterion that cannot pass as written, shell-mode failures that the requirements miss, and some unsettled edges.

## Findings

1. **AC3 expects "modified" for a file whose content did not change**
   - Where: AC3, "once the files can be read, `status` reports them as added or modified". "Them" is the three files of AC1, including the one that already has a good hash.
   - Wrong: `diffComparisonSink.OnMatch` (`pkg/comparison_sink.go`) compares hashes only. If the first file was only made unreadable and then readable again, its new hash equals the kept one, so `status` rightly shows nothing. FR2 promises "modified" only for entries without a hash. AC8 repeats the problem for ssh.
   - Do: split the first file into two cases. Content unchanged: `status` is clean, and `update` keeps the hash. Content changed: `status` says modified, and `update` writes the new hash. The first case is also the test for the second user story ("a wrong permission costs me nothing").

   Grade: Correct, important

2. **In shell mode a root that cannot be entered looks like an unreadable file**
   - Where: the definition of "the failure belongs to the file", FR5, FR7, AC5.
   - Wrong: the hash command is `cd <root> && <algo>sum -- <path>`. With bash as the login shell, a failed `cd` exits with 1 and prints nothing on stdout (I ran this). By its documented behaviour, `sha256sum` also exits with 1 for one unreadable file. If the root is unmounted or loses its permissions after the scan, an implementation that goes by exit status and empty output calls every file unhashed, and exits with 0. AC5 tests only a lost connection and a missing tool, so it would not catch this.
   - Do: name "the root cannot be entered" as a failure of the run, and add it to AC5 for shell mode. c- must then find a way to tell the two apart, for example by a different exit status for the failed `cd`.

   Grade: Correct, important

3. **Shell mode prints the remote error text raw, past the escaping and the ten-line limit**
   - Where: FR4, NFR4, AC11. The baseline does not mention it.
   - Wrong: `sshShellRunner` sets `cmd.Stderr = os.Stderr`, and hashing makes one call per file. Each unreadable file therefore puts its own `sha256sum: ...` line on the terminal, unescaped and unlimited, next to dcfh's warning. A thousand unreadable files give a thousand lines. Text from a hostile remote side reaches the terminal as it is. The reason that FR4 wants is only in that stream: the client itself knows just "no output line (missing or unreadable)".
   - Do: require that a hash request's stderr is not forwarded raw when the failure belongs to the file, and that its reason goes into the warning, escaped and with a length limit. Say what happens to ssh's own messages, such as host-key prompts, which the code comment gives as the reason for forwarding. Let AC4 or AC11 check the whole of stderr in shell mode with more than ten unhashed files.

   Grade: Correct, important

4. **The file/run rule does not settle local errors that hit one file but come from the run**
   - Where: "The failure belongs to the file only if the local system ... reports it for that file", against NFR3 "An error that nobody has classified counts as a failure of the run" and AC6 "an error of an unknown kind".
   - Wrong: EMFILE, ENFILE and ENOMEM are reported by `open` for one file, but have nothing to do with it. EIO and ESTALE can be either. By the first sentence all of them are warnings with exit 0; by NFR3 they may fail the run. Two implementers would differ, and AC6 has no defined input.
   - Do: say which local errors belong to the file (for example EACCES, EPERM, ENOENT, and a decision on EIO and ESTALE), and that resource exhaustion belongs to the run. Name the error that AC6 injects. For `dcfh remote`, say that any per-file `Err` counts as the file's: the wire carries only text, so nothing finer is possible.

   Grade: Correct, important

5. **FR8 is too absolute, and can conflict with FR1 and the unread places**
   - Where: FR8, "dropped by the next `update`".
   - Wrong, in three cases:
     - An `update` with paths keeps everything outside them.
     - An old directory entry below a directory that cannot be read is kept by the Task 43 rule.
     - If an unreadable file now stands where the old index holds a directory entry, FR1 says to keep that entry byte for byte, and FR8 says to drop it.
   - Do: limit FR8 to "the next `update` that covers and can read the place", as FR2 does for paths. Say that an old directory entry counts as no entry for FR1.
   - For c-: `addReplyUnread` uses the directory records in the reply to tell "seen, but not listed" from "not seen", so directories must be filtered out after that check. An AC with an unreadable directory in an ssh tree whose old index holds that directory would guard it.

   Grade: Correct, minor

6. **An open decision of a- has no answer: other readers of an empty hash**
   - Where: a- asks whether `dcfhfind`, snapshots and `dcfhfix` treat an empty hash wrongly. b- covers `dupes` and `snapshot status` only.
   - Wrong: FR1 deliberately keeps entries without a hash while the file is unreadable, so these readers go on meeting them. `validateEntryLogical` in `pkg/recovery.go` already rejects an all-zero hash as invalid. That is also a second place that decides whether an entry has a hash, against NFR3.
   - Do: add one line that says these tools stay as they are and why, or that they are in scope. Say whether the check in `pkg/recovery.go` falls under NFR3's "one place".

   Grade: Correct, minor

7. **A path-limited update copies old cache entries without a hash**
   - Where: FR1, "no run adds an entry without a hash, neither to `main.idx` nor to a cache file".
   - Wrong: `writeCacheOutside` (`pkg/update.go`) writes the old cache entries outside the paths into a new `cache.idx` without looking at their hash. An entry without a hash left by an older version survives. In the merged index it covers a good entry of `main.idx`, so FR6 then hides a real duplicate until the next `status`.
   - Do: say that such cache entries are dropped when the cache is written again. Without one, `main.idx` answers for the file. Add the case to AC3.

   Grade: Correct, minor

8. **FR9 does not say when a symlink target counts as not exact**
   - Where: FR9, AC9.
   - Wrong: AC9 tests only a target that is not valid UTF-8. `makeFileMeta` also sends an empty target when `Readlink` fails. JSON turns bad bytes into U+FFFD, which a valid target can hold too. Without a rule, an empty target could be hashed as if it were real, or a valid symlink could warn in every run.
   - Do: state that an empty target is unhashed, and what happens to a valid target that holds U+FFFD. The reported size of the link may tell the cases apart without another request. Add the empty target to AC9. `docs/ssh-shell-mode.md` should say that such links stay unhashed through `dcfh remote`, and that shell mode can read them.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 8
security: 3
summary: one criterion expects "modified" for a file whose content never changed; in ssh shell mode a lost root passes as unreadable files and remote error text reaches the terminal unescaped and unlimited; which local errors belong to one file is undefined
```