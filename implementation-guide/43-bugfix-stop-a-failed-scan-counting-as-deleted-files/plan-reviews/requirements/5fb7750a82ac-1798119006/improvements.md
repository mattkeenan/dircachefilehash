<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 43
     Window start: 5fb7750a82ac40acd685ef41498a15209084e645   Run key: 5fb7750a82ac-1798119006
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; the system-call rule holds for the local scan and dcfh remote, shell mode has one walk and one request (Simple)
- improvements-2: applied — important; Trade-offs says why shell mode keeps and warns too: the owner's working assumption, and one foreign directory would block every update there (Useful)
- improvements-3: applied — important; update refuses a reply that does not say what was missed, status and diff warn, in FR8 (Correct)
- improvements-4: applied — important; a partial reply goes only to a caller that asked for it, in FR9 and AC7 (Correct)
- improvements-5: applied — minor; a directory that cannot be entered is itself the place, by definition (Simple)
- improvements-6: applied — minor; AC8 is checked by reading (Efficient)

## What I checked

Prior context:
- `a-task-plan.md` was read in full.
- The changeset was read in full. Its c-, d- and e- files are templates and were not reviewed.
- There was no previous round and no previous lens review.
- The caller's note says one source history was supplied. No path for it reached me, so I did not read it.

Code read in full, under `./pkg/`: `scan.go`, `scan_symlinks.go`, `comparison_sink.go`, `status.go`, `wire.go`, `wire_handler.go`, `wire_client_shell.go` and `walker_wire.go`. I also read `./cmd/dcfh/update.go` from line 60 and the three backlog entries. Everything below comes from reading. I ran nothing.

**Premise: sound.** The status quo does not cover this. `statAndFilter`, `enqueueDirChildren`, `walkOne` and the `find` pipeline all swallow the error. Failing every command is simpler, but one foreign directory would then block all updates. That is the worse trade for the local scan.

**Existing parts cover some of the work.**
- `scanWriteSink.inside` already keeps old entries that were not looked at.
- `UpdateResult.Warnings` and `SanitiseLabel` already carry and clean `update` warnings.
- `checkScanReply` already holds the name rules that NFR4 wants.

FR1, FR2, FR3 and FR5 are needed and close to minimal. The cached-change clause in FR2 should cost little, because each `status` rebuilds the cache from `main.idx` against the file system.

## Findings

1. **NFR1 rules out a simple way for shell mode to report unread directories**

   Where: NFR1 "no extra system call for a path that can be read", and AC8, set against FR6.

   a- prefers something other than error text for shell mode. An obvious candidate is GNU `find`'s own `-readable` and `-executable` tests, applied to directories in the same single walk. They make an access check on each directory, including readable ones, so NFR1 as written forbids them. That pushes the design towards parsing `find`'s messages, which a- lists as a risk. These tests do not see input or output errors, so FR6's "fail if it cannot say where" is still needed behind them. I did not try the command.

   Do: limit the system-call rule to the local scan and `dcfh remote`. For shell mode, require only one walk and one request.

   Grade: Simple, important

2. **Shell mode has a much smaller option that the plan does not weigh**

   Where: FR6 and AC6.

   FR6 already accepts "the command fails and no index file changes" when a remote side cannot say what it missed. Shell mode could always do that:
   - stop discarding `find`'s stderr, which `sshShellRunner` already forwards to the user
   - pass on `find`'s exit code

   That protects `main.idx`, stops false deletions and names the places. It needs no unread list from shell mode.

   What it loses: the second user story in shell mode, since one foreign directory then blocks every update there. A file that vanishes during the walk may also fail the command, which conflicts with FR3. It also narrows the "keep the old entries and warn" assumption that the owner answered.

   Do: do not narrow it silently. Either record in Trade-offs why keep-and-warn is worth its cost in shell mode, or put the choice to the owner. If finding 1 is taken, keep-and-warn is probably cheap enough to win.

   Grade: Simple, important

3. **FR7 lets the update lose entries and warns afterwards, which contradicts FR6**

   Where: FR7 and AC7.

   In FR6, a remote side that missed something it cannot name fails the command. In FR7, an older remote that cannot say whether it missed anything lets `update` replace `main.idx`. The warning arrives when the hashes may already be gone. It also appears on every run, including when nothing was missed, so users will learn to ignore it. a-'s criterion that all of this holds for both kinds of ssh repository is not met here.

   Alternative: `update` refuses a reply without the list and says to upgrade the remote `dcfh`. `status` and `diff` go on with the warning, as they do not touch `main.idx`. Detection is the same either way, namely whether the field is present in the reply.

   Trade-off: an update against an old remote stops until the remote is upgraded, so the constraint "an older `dcfh` on either end still works" must be relaxed for `update`. With `Correct` leading, I think refusing is the better trade. If the plan keeps FR7, it should say why FR6's rule does not apply.

   Grade: Correct, important

4. **"Answers an older local side as before" hides a protocol addition**

   Where: AC7, last sentence, and the second constraint.

   Today `walkOne` fails the whole scan when it cannot read a file's metadata. Under FR6 a new remote would return a partial reply plus the unread list. An older local side ignores the unknown JSON field and drops those entries, where before it got an error. The remote cannot tell the two apart: `ScanRequest` carries no version, and my grep of the non-test code found no place that compares `WireVersion`.

   Do: state the requirement directly: "the remote returns a partial reply only to a caller that asked for the unread list". One optional boolean in `ScanRequest` does that, with no version negotiation.

   Grade: Correct, important

5. **The warning has two size limits where one is enough**

   Where: FR4 "a directory once and not each file below it" plus the limit of ten names, with AC1 and AC4.

   For a directory that cannot be listed, one name comes free. For a mode 444 directory, the listing succeeds and each child then fails on its own. Naming the directory once there needs extra grouping code, and the definitions do not say whether such a directory is itself "unread". The limit of ten already keeps that warning short.

   Do: pick one rule.
   - Smaller: name what the failed look was at, limited to ten, and let AC1 accept the children's names in the mode 444 case.
   - Clearer to the user: define a directory that cannot be entered as one unread place. That also bounds memory for a large directory, and makes the limit of ten matter much less.

   Either is fine. Requiring both without defining the case is not.

   Grade: Simple, minor

6. **AC8's 100,000-place comparison costs more than it proves**

   Where: AC8, second sentence.

   The requirement behind it is fair: `insidePaths` is a linear search, and a large mode 444 directory could make that quadratic. But "no longer … apart from the cost of a map" has no pass threshold, invites a flaky timing test, and names a data structure before the design phase.

   Do: check it by reading, as the first half of AC8 already does: "deciding about an entry does not search the list of unread places".

   Grade: Efficient, minor

```cwf-review
state: findings
findings: 6
summary: Goal is sound, but the no-extra-system-call rule blocks a simple shell-mode check, always failing in shell mode is an unweighed cheaper option, updates against an old remote still lose entries and only warn afterwards, and a partial remote reply needs an opt-in flag so older clients do not silently drop files
```