<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 43
     Window start: 5fb7750a82ac40acd685ef41498a15209084e645   Run key: 5fb7750a82ac-1798119006
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; symlinks and --ignore are exempt over ssh in FR6, AC6 and AC9 (Correct)
- misalignment-2: applied — important; FR4 asks for the form that update has, and AC2 compares stdout and stderr. Escaping replaces SanitiseLabel for these names, which strips and so makes two names look the same (Simple)
- misalignment-3: applied — minor; NFR2 lets the viewer open and prints the warnings after it closes, in both commands (Useful)
- misalignment-4: applied — minor; NFR2 and AC13 cover the help and docs (Useful)

I checked the plan against the alignment set, the changeset, and the existing code for scanning, warnings, the wire protocol, and update/status output.

**Alignment set.** The set is degraded: `defects: 1`, because the `applies-when` of `central-template-pool` was cut short. This task changes no templates, so that entry doesn't apply. The entry that does apply is `.cwf/docs/conventions/standing-requirements.md`, and the plan's block matches it.

**Already aligned:**
- The backlog split matches the entries cited (`B2zncaxt_na-alnrACpvZQ`, `Mq7VI6gjUT1peZ0JrsFNww`, `3n3TljbguIxB0dq4x2DH7Q`).
- Exit code 0 on a warning matches what `update` does now.
- NFR4's "checked like the names of its files" matches `checkScanReply` in `pkg/walker_wire.go`.
- Adding an optional reply field without a new `WireVersion` fits the rule in `pkg/wire.go`.
- Whole-tree scan requests over ssh match `wireWalker.Walk`.

## Findings

1. **FR6 and AC6 require symlink behaviour over ssh that ssh scans don't have, and that the plan puts out of scope**
   - **Where:** the "Gone" definition, FR3, FR6, AC3 and AC6.
   - **What is wrong:** A symlink that leads nowhere counts as gone, and AC3 expects `update` to drop it. That is only true locally, where `resolveSymlinkForScan` calls `os.Stat`. `dcfh remote` uses `Lstat` and records links without following them (the "audit stance" in the `RemoteHandler.ScanMetadata` comment). Shell mode records `%y` = `l` in the same way. A dangling link therefore stays in `main.idx` over ssh. FR6 says FR3 holds there, and AC6 asks for AC3 through both remote modes. The `--symlinks` difference over ssh is in `3n3TljbguIxB0dq4x2DH7Q`, which Constraints excludes.
   - **Same problem, smaller:** the definition also exempts what `--ignore` names, but `wireWalker.Walk` never sends or applies `--ignore`. AC9 is therefore true only locally for `--ignore --name`.
   - **What to do:** Say in FR6 that over ssh a symlink is recorded as itself, so the symlink clause and its AC3 case are local only. Limit the `--ignore` half of AC9 to local repositories too, or state that `--ignore` must filter the unread list over ssh.

   Grade: Correct, important

2. **FR4 does not tie the warning to the warning mechanism that exists**
   - **Where:** FR4, NFR4 (names without control characters) and AC4.
   - **What is wrong:** `update` already has the whole shape: `UpdateResult.Warnings`, `UpdateOutput.Warnings` (`json:"warnings,omitempty"`), and a `Warning: ...` line on stderr passed through `SanitiseLabel` (`renderUpdateResult`, `cmd/dcfh/update.go`). `StatusOutput` has no such field. FR4 only says the warning is "part of the output", which leaves room for a second key or format, or for printing on stdout in `status` and `diff`.
   - **What to do:** Require that `status` and `diff` report warnings as `update` does: the same optional `warnings` string list in JSON, and `Warning: ` on stderr otherwise, through `SanitiseLabel`. AC2 should then compare both stdout and stderr of `status` and `diff`.

   Grade: Simple, important

3. **A warning now switches off `update --interactive-tree`, and the plan does not say whether it still should**
   - **Where:** FR4, NFR2 and the second user story.
   - **What is wrong:** `renderUpdateResult` returns false on any warning, so the viewer doesn't open ("the tree would cover them"). That suited rare warnings. A user with another user's directory in the tree would get a warning on every run, so the option would never work for them. `status` launches the viewer without checking for warnings, so there the viewer would cover the new one.
   - **What to do:** State one behaviour for both commands, for example that the viewer still opens and the warning is printed after it closes. Alternatively, accept the present rule explicitly and apply it to `status` as well.

   Grade: Useful, minor

4. **No requirement covers the help text and comments that this change makes wrong**
   - **Where:** NFR2 and the acceptance criteria.
   - **What is wrong:** The `dcfh update` help describes the retained-index warning and its exit code, and says which files keep their entries. It will be incomplete once unread entries are kept. Comments in `buildFindPipeline` and `walkOne` describe skipping unreadable directories as intended. `docs/ssh-shell-mode.md` says nothing about unread places, nor about the case where shell mode fails the command. CLAUDE.md states that all commands have comprehensive help.
   - **What to do:** Add a short criterion: the help of `update`, `status` and `diff`, and `docs/ssh-shell-mode.md`, say that unread entries are kept and warned about, and when the command fails instead.

   Grade: Useful, minor

```cwf-review
state: findings
findings: 4
summary: requirements demand dangling-symlink dropping over ssh, where links are never followed and that gap is out of scope; the new status/diff warning is not tied to update's existing warnings field and stderr format
```