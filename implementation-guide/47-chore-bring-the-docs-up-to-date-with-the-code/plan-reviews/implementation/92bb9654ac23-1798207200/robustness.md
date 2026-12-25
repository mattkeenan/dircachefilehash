<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 47
     Window start: 92bb9654ac23608da83e273e1705fe417f356e68   Run key: 92bb9654ac23-1798207200
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; same as security-1, one fix for both (Correct)
- robustness-2: applied — minor; the header warning becomes one sentence that covers every change of `flags`; tried in a throwaway repository in f- (Correct)
- robustness-3: applied — minor; the limits of `fixes pop` say that it puts back the whole index, so later updates and edits without a backup go too (Correct)
- step-back: no — the findings complete new warning texts; the approach stands; reversal: none

I judged the changes made after the second round against the plan as it stands and against the code they cite. I did not run the tools or `ssh`, so claims marked "tried" are compared with the code only.

All five findings from the last round are applied. These new statements match the code:
- **Three other writers:** `createEmptyIndex` writes in place through a writable shared mapping. `writeHeaderAndEntries` and `restoreByRename` use plain writes, then a rename. The entry edits and the rebuild go through `writeRepairedIndex`, so they are not further exceptions. Snapshot and recovery copies do not replace `main.idx` or `cache.idx`.
- **Editable header fields:** they are `signature`, `version`, `flags` and `checksum_type`. The checksum is checked only when the clean bit is set.
- **`.pre-fix-<UTC>` file:** it is always written, except with `--force --edit-in-place`.
- **Failed run without a match:** it adds a backup. The CLI rejects invalid fields and values before the backup is taken.
- **Metaphors 6 and 7:** both statements in `docs/ARCHITECTURE.md` need the planned correction.
- **Backlog step in Step 8:** `5qZX3O8MfIiFTYjstO8gYw` covers the faults that the old bullet listed, as far as I compared them.

Three gaps remain in the new text.

## Findings

1. **The ssh alias separates host keys only if interactive ssh never uses it, and the doc's own "Verifying" step invites that**

   This concerns Step 5, connection sharing and host keys. The alias has its own `ControlPath`, but that socket serves everyone who uses the alias. The "Verifying" section of `docs/ssh-shell-mode.md` tells the reader to run `ssh host 'find --version …'` before the first audit.

   A reader who puts the alias there opens the shared connection with the key check of `~/.ssh/known_hosts`. With `ControlPersist 60s`, an audit started within a minute reuses it, and dcfh's own `known_hosts` is never looked at. `ssh -G <alias>` still shows the expected `ControlPath`, so the planned check does not reveal this.

   Fix, either of these:
   - Say that the alias is for dcfh only, and that "Verifying" uses the ordinary host name.
   - Put `UserKnownHostsFile ~/.config/dcfh/known_hosts` in the alias block, so that both uses check the same file.

   Grade: Correct, important

2. **The `flags` warning covers only half of the outcomes**

   This concerns Step 6, `dcfhfix` warnings. The plan says that a value without the clean bit switches the checksum check off. It does not say what happens when the clean bit stays set and another bit changes, for example `flags 3`.

   The checksum covers the flags field (`TempIndexWriter` hashes the header after `SetClean`), and `ApplyHeaderEdit` does not compute it again. Such an edit therefore gives a checksum mismatch, and no command loads the index. A reader of the planned text would conclude that keeping bit 2 is safe.

   Fix: say that any changed `flags` value which keeps the clean bit makes the index unloadable, as for the other three fields. This follows from the code; confirm it in the throwaway repository.

   Grade: Correct, minor

3. **The limits of `fixes pop` omit that it restores the whole index file**

   This concerns Step 6, warnings. A backup is a full copy of the index, and `PopBackup` puts the newest one back whatever happened since. Two cases follow:
   - After an edit and then a `dcfh update`, a pop also discards what the update recorded.
   - After an edit with `--backup=false`, a pop does not fail if an older backup exists. It goes back to that older state and loses the edits in between. "Not after `--backup=false`" reads as if nothing would happen.

   Copying a `.pre-fix-<UTC>` file back has the same effect as the first case.

   Fix: add one sentence. "Pop puts back the whole index as it was before the newest backed-up edit, so later updates and edits made without a backup are lost too; run `dcfhfix <index> fixes list` first."

   Grade: Correct, minor

```cwf-review
state: findings
findings: 3
security: 1
summary: the ssh alias advice still lets dcfh reuse a connection checked against the user's own known_hosts if the pre-audit check is run through that alias; the dcfhfix docs would also omit that changing other header flag bits makes the index unloadable, and that undo restores the whole index and so drops later updates
```