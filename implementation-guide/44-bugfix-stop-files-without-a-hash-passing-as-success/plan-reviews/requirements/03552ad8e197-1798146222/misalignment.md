<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 44
     Window start: 03552ad8e1970d4eab220f705d630a70ae529724   Run key: 03552ad8e197-1798146222
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; FR4 says that the output of the hash tool about a file is not shown, and AC4 checks the whole of stderr (Correct)
- misalignment-2: applied — minor; Trade-offs names the exception and its reason (Simple)
- misalignment-3: applied — important; b- now defines "no hash" as the existing check does, and the choice of that check is left to c-. The recovery keeps its own, as Constraints says (Simple)
- misalignment-4: applied — minor; NFR4 and AC11 refuse an all-zero hash (Correct)
- misalignment-5: applied — minor; NFR2 names diff and snapshot too (Useful)

I checked the plan against the alignment set, Task 43's requirements and the current code: `pkg/hash_pool.go`, `comparison_sink.go`, `walker_wire.go`, `wire_client_shell.go`, `wire_handler.go`, `unread.go`, `dupes.go`, `recovery.go`, `format/entry.go` and the CLI warning and help text.

**Degradation:** the alignment set header shows `defects: 1`. The `applies-when` of `.cwf/docs/abstractions/central-template-pool.md` is truncated. It concerns workflow templates, which this plan does not touch. Of the 13 entries, only `.cwf/docs/conventions/standing-requirements.md` clearly applies, and the plan follows it.

**What aligns:**
- FR1, FR3 and FR4 extend Task 43's behaviour (keep the entry, leave it out of the report, warn).
- The existing `ScanRun.warnings()` and `printWarnings` already provide the ten-line limit, the escaping and the optional JSON key.
- FR8 and FR9 use `Kind` and `LinkTarget`, which are already on the wire, so there is no protocol change.
- The Baseline claims I checked match the code: dropped pool errors, metadata-only `needsHash`, and a request-level error in shell mode.

## Findings

1. **Shell mode already prints remote tool errors raw, which conflicts with FR4 and NFR4**
   - Where: FR4, NFR4 and the shell-mode half of FR7.
   - `sshShellRunner` (`pkg/wire_client_shell.go`) deliberately sends the remote stderr straight to the user's stderr. Each unreadable file would therefore give a raw `sha256sum: <name>: Permission denied` line as well as the dcfh warning. Those raw lines are not limited to ten, not escaped by dcfh, and also appear with `--json`.
   - Task 43 avoided this for directories by making `find` test and prune them. The hash command has no such step.
   - The reason FR4 wants to show exists only on that stderr. `parseHashOutput` can only say "no output line (missing or unreadable)".
   - Fix: say what happens to the hash tool's stderr in shell mode. Host-key prompts and connection errors must stay visible. Also say whether a generic reason is enough there. Extend AC8 or AC11 to check stderr.
   Grade: Correct, important

2. **A disappeared file follows a different rule from Task 43, but Trade-offs says there is no second rule**
   - Where: Trade-offs, the definition of "Unhashed", and AC10.
   - Task 43 separates "gone" from "unread". What is gone is dropped by `update` and reported as deleted by `status`, without a warning (its FR3 and AC3; `isGone` in `pkg/unread.go`). This plan keeps a file that vanishes before hashing, and warns.
   - Task 43 left this case to this task, so the choice is open. It may be right, because shell mode cannot tell "missing" from "unreadable". As written, though, the plan claims to reuse a rule that it departs from.
   - Fix: name the exception and its reason in Trade-offs. Alternatively, reuse `isGone` where the error is local and accept a local/remote difference. The first is simpler.
   Grade: Simple, minor

3. **NFR3 asks for one "has a hash" check without naming the one that exists**
   - Where: NFR3, first bullet.
   - `Entry.IsHashEmpty()` (`pkg/format/entry.go`) already answers this (hash type 0, or all bytes zero). Only tests call it today.
   - `validateEntryLogical` in `pkg/recovery.go` has its own inline all-zero loop, which NFR3's list of users leaves out.
   - `IsHashed()`/`EntryFlagHashed` looks like the right check but is a trap. A search finds no caller of `SetHashed` in the repository, so the flag is never set through it.
   - Fix: say that the one place is the existing `IsHashEmpty` rule, exposed to `BinaryEntryInterface` callers, and not `IsHashed`. Say whether recovery's copy moves to it or stays. It treats hash type 0 differently in recovery mode, so leaving it is defensible if stated.
   Grade: Simple, important

4. **An all-zero remote hash passes NFR4 but counts as "no hash"**
   - Where: NFR4, second bullet, and AC11.
   - An all-zero digest of the right length is valid hexadecimal, so it would be accepted and written. Under the existing `IsHashEmpty` rule that entry has no hash, which breaks FR1's "no run adds an entry without a hash".
   - The length half of NFR4 already exists in `BEScanEntry.SetHash`, and the hexadecimal half in `wireHasher.HashOne`. What is missing is that their errors fail the run. In shell mode, `parseHashOutput` also skips a non-hexadecimal line, so it looks like an unreadable file.
   - Fix: add "or is all zeros" to NFR4 and AC11. Tell the design to reuse the existing checks and not add a third.
   Grade: Correct, minor

5. **NFR2 leaves out the help of `diff` and `snapshot`**
   - Where: NFR2 and AC13.
   - FR3 and FR4 change `diff` and `snapshot status` too. Task 43 put its "what cannot be read" text in four places: `cmd/dcfh/update.go`, `status.go`, `diff.go` and `snapshot.go`. Updating only `update`, `status` and `dupes` leaves the other two behind.
   - Fix: add `diff` and `snapshot status` to NFR2, and extend the existing paragraphs.
   Grade: Useful, minor

```cwf-review
state: findings
findings: 5
security: 1,4
summary: in shell mode the remote hash tool's raw error lines bypass the warning limit and escaping; the plan also does not name the existing empty-hash check, departs from the earlier rule for vanished files without saying so, accepts an all-zero remote hash, and omits diff and snapshot help
```