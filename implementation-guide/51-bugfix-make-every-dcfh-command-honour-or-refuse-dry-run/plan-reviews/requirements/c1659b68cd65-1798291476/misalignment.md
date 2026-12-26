<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 51
     Window start: c1659b68cd6581aa4daeb126d73a3bb6d1089786   Run key: c1659b68cd65-1798291476
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — important; FR5 is a closed list and FR2 excludes it (Correct)
- misalignment-2: applied — minor; a constraint keeps the present error after a marker (Simple)
- misalignment-3: applied — minor; in the baseline, and AC1 matches the text of the error (Correct)
- misalignment-4: declined — minor; CLAUDE.md lists the names of the global options and claims nothing about where they work, and the option stays global (Simple)

I read the plan against the alignment set, `cmd/dcfh`, its tests, `README.md`, `BACKLOG.md` and `CLAUDE.md`. I ran no `dcfh` command, so the Baseline section is taken as written.

**Alignment set.** 13 entries, 0 dropped, 1 defect: the `applies-when` of `central-template-pool` is truncated. That entry concerns templates and phase sets, which this plan does not change. Only `.cwf/docs/conventions/standing-requirements.md` clearly applies. The plan keeps its block and states its trade-offs in its terms.

**What is aligned**
- One check for all commands (NFR3) matches the backlog entry's own suggestion. It also fits the existing shared path: `PersistentPreRunE` and the four scope-marker commands (`status`, `update`, `diff`, `dupes`) both go through `finaliseRootFlags` in `cmd/dcfh/root.go`.
- Refusing the option for both `status` and `diff` keeps the documented equivalence of the two.
- I found no existing helper that already refuses a global option per command. The nearest is the tail-segment check in finding 2.
- No current test passes `--dry-run` to a command that will refuse it, so AC6's "no present test changed" is realistic.
- Existing test helpers cover much of the setup: `newCLIRepo`, `runDcfhIn`, `runDcfhTo`, `buildDcfhBinary`.

## Findings

1. **The `version` and `help` commands fall under two contradicting requirements**
   Where: FR2, FR5, AC1, AC4.
   FR2 says every command but the four fails. FR5 says asking for help or the version works with the option. `dcfh version` is a real command (`cmd/dcfh/version.go`). The Baseline lists it among those that "ignore" the option, apart from `--version`, and AC4 tests only `--version`. `dcfh help` is also a command, so AC1's "each command that can be run, but for the four of FR1", enumerated from the tool, would expect it to fail while AC4 expects `help init` to exit 0.
   Fix: say in FR2 that it excludes what FR5 names, and list those: `help`, `--help`, `--version`, a bare `snapshot`. State whether the `version` command is refused or accepted, and give AC1 the same exclusion.
   Grade: Correct, important

2. **`--dry-run` after a `--print` or `--ignore` marker is already rejected, with a different error**
   Where: FR2 ("in front of the command's name or after it"), FR3, NFR3.
   `parseTailSegment` in `cmd/dcfh/scope_markers.go` (lines 117-129) already rejects any global option in a later segment, with "global flags ... must precede the first --print/--ignore marker". So `status --print --name x --dry-run` fails today, but without FR3's content (command name, commands that take the option). Read literally, FR3 asks for a second check there, which would repeat an existing one and conflict with NFR3.
   Fix: add a constraint that the option after a scope marker stays rejected by the existing check, with its existing error, for all four scope-marker commands. FR3 then covers only the positions where the option is accepted today.
   Grade: Simple, minor

3. **The Baseline omits the bare `subrepo` command and `subrepo add`**
   Where: Baseline, AC1.
   A bare `dcfh subrepo` is not like a bare `dcfh snapshot`: it runs `subrepoFindCmd.RunE` directly (`cmd/dcfh/subrepo.go`, lines 19-22), so it scans the tree and is a command to refuse. `subrepo add` always fails with "not yet implemented", so a test that looks only at the exit code would pass there without the new check.
   Fix: add both to the Baseline, and have AC1 check the text of the refusal as well as exit 1. The AC cites FR3 but lists only "the error on stderr".
   Grade: Correct, minor

4. **FR6 leaves out the project's own description of the option**
   Where: FR6, AC5.
   `CLAUDE.md` (CLI Usage, "Global options") lists `--dry-run` with the options that hold for every command. After this task that is no longer true, and it is what agents working in the repository read. `README.md` line 166 has the same claim and is covered by FR6.
   Fix: add `CLAUDE.md` to FR6 and AC5, with a short note of which commands take the option.
   Grade: Correct, minor

```cwf-review
state: findings
findings: 4
summary: the version and help commands are both required to refuse and to accept --dry-run; also, an existing check already rejects the option after --print/--ignore markers with a different error, the bare subrepo command is missing from the baseline, and CLAUDE.md still lists the option as global
```