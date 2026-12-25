<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: security   Phase: implementation   Task: 47
     Window start: aaafae17788fc1d838e026791f4df4d81f4aa4ca   Run key: aaafae17788f-1798206866
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- security-1: applied — important; Step 5 checks the host-key text against the recommended connection sharing and qualifies both claims; the code side is backlog 6f42lfcZMAqaxF9tpY8UbA (Correct)
- security-2: applied — important; tried and confirmed for all four fields; Step 6 lists the seven working fields and warns about the others; backlog d11ORcBnUKr-i0RX5Ou5-A, High (Correct)

I reviewed the implementation plan and the edits to the requirements plan in the changeset, and checked their security-relevant statements against the code by reading only. I ran none of the tools, because that would write files.

What holds:
- **(a) Bash injection**: the `--print0 | sed -z 's|^|./|' | xargs -0 -r dcfhfix …` form is sound. NUL separation handles spaces, quotes and newlines, the `./` stops a name being read as an option, and `makePathSet` normalises paths with `filepath.Clean`. The testing with awkward names, and the note on backups overwritten in the same second, are the right controls.
- **(b), (c), (d)**: no code, prompt or environment-variable handling changes.
- **Security documentation**: the reviewer counts (six and six) and the three hooks match the tree. AC4 needs a source for each security statement. `sshNameRE` agrees with the "Host and user names" section.

The two findings below are statements about protection that the planned check would confirm as true, although they are not.

## Findings

1. **The host-key promise fails under the ssh config the same doc recommends**

   Step 5 checks the host-key text only against `pkg/ssh_auth.go`. That file does pass `UserKnownHostsFile` and `StrictHostKeyChecking=accept-new`, so the check would pass. But "Invoker recommendations" in `docs/ssh-shell-mode.md` tells users to set `Host *` with `ControlMaster auto`, a shared `ControlPath` and `ControlPersist 60s`.
   - `sshCommand` and `sshArgs` do not set `ControlPath`, so dcfh uses that socket.
   - If a master connection from interactive ssh is open, dcfh's session runs over it. No new key exchange takes place, so dcfh's own `known_hosts` is not consulted. It works the other way round too: a master that dcfh opened with `accept-new` serves later interactive ssh.
   - So "cannot poison each other" and "a later run against the same host whose key has changed fails loudly" do not hold while a shared master is alive.

   What to do: in Step 5, check the host-key text against the connection-sharing section as well, and correct the doc. State that a reused connection skips dcfh's host-key check. Either qualify the two claims, or recommend a host alias for dcfh with its own `ControlPath`. If the code should set its own `ControlPath`, that is a backlog entry. I base this on the ssh argument code, the `ssh_config` manual and how OpenSSH multiplexing works; I did not test it against a host.

   Grade: Correct, important

2. **`entry edit` on four accepted fields removes the entry, and the plan does not record it**

   Step 6 takes the editable fields from `ApplyFieldFix`, which gives the right list: `ctime`, `mtime`, `mode`, `uid`, `gid`, `file_size`, `flag_is_deleted`. But `entryFieldValidators` in `cmd/dcfhfix/main.go` also accepts `dev`, `ino`, `hash_type` and `hash`.
   - For those, `ApplyFieldFix` returns "unsupported field", `processSingleEntry` in `pkg/fix_entry_workflow.go` discards the matched entry, and `runEntryEdit` still writes the index without it.
   - The command then reports "no matching entries found", which hides the loss. With `dcfhfind … | xargs … entry edit`, every matched entry goes.
   - The `entry` help text offers `dev`, `ino` and `hash`, with an example for `hash`.
   - "Field values are validated before writing" in `cmd/dcfhfix/DESIGN.md` is therefore misleading as a safety claim. Step 8's backlog list names only the JSON forms and "FIFO". I found no backlog entry for this.

   What to do: add to Step 6 a correction of the "Safety Features" and "Validation" text, with a warning that these four fields must not be used until the fault is fixed, and that `fixes pop` restores the index. Add the fault to the Step 8 backlog list as data loss, not as a help-text error. Confirm it first in the throwaway repository, since I traced it by reading only.

   Grade: Correct, important

Relevant files:
- `./docs/ssh-shell-mode.md`
- `./pkg/ssh_auth.go`
- `./pkg/wire_transport.go`
- `./cmd/dcfhfix/DESIGN.md`
- `./cmd/dcfhfix/main.go`
- `./pkg/fix_entry_workflow.go`
- `./pkg/fix_validated_entry.go`
- `./pkg/fix_run.go`

```cwf-review
state: findings
findings: 2
security: 1,2
summary: the ssh doc promises host-key checks that its own recommended connection sharing bypasses, and dcfhfix entry edit on dev, ino, hash or hash_type deletes the matched entries while the docs claim validation
```