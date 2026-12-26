# Make every dcfh command honour or refuse --dry-run - Design
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Make every dcfh command honour or refuse --dry-run.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- `cmd/dcfh/root.go`: changes — it gets the list, the check and a new help text for the option
- `cmd/dcfh/init.go`, `config.go`, `snapshot.go`: stay — they refuse, so they need no preview (`Simple` over `Useful`, about 3×: b- gives the reason)
- `README.md`: changes — one row

### Architecture Choice
- **Decision**: one list of the commands that take `--dry-run`, and one check against it as the first act of `finaliseRootFlags`. A command that is not on the list refuses the option.
- **Rationale**: every command passes `finaliseRootFlags` with its options parsed: the root's hook calls it, and `status`, `diff`, `update` and `dupes` call it themselves. It is also where `--meta-dir` is resolved and the config is read, so a check at its top comes before any repository is touched (NFR5). It is where the options get their values in the four self-parsing commands, so one of these that left out the call would lack `--json` and `--meta-dir` too.
- **Trade-offs**: `Simple` and `Efficient` over nothing. Rejected:
  - *A mark on each of the four commands* (cobra's annotations): the names for the error and the help would have to be collected from the tree, or be written down a second time.
  - *Registering the option on the four commands alone*: cobra then takes `update` in `dcfh --dry-run update` for the option's value, and the option after the word would be the only form.
  - *Refusing only in commands that write*: needs a list of what counts as writing, and forgetting an entry there writes files. Forgetting one here gives an error.

### Technology Stack
- Go and cobra, as now. No new dependency.

## System Design
### Component Overview
- **`dryRunCommands`**: the names `dupes`, `snapshot forget`, `snapshot remove` and `update`. The check, the error and the help text of the option all read it.
- **The check**: compares the command's path below `dcfh` with the list, if the option's value is true. The `help` command passes as well.

### Data Flow
1. cobra finds the command. `--help`, `--version` and a group without an action end here, as cobra handles them before any hook. `--help` of the self-parsing commands ends in their own parser, before `finaliseRootFlags`.
2. A completion request parses no options itself, so the root's hook returns early for it, as now.
3. `finaliseRootFlags` runs the check. A refusal goes back as an error, which `main` prints to stderr before it exits with 1.

A command with wrong arguments, such as `init` without a directory, gives the error about its arguments first, as cobra checks them before the hook. It changes nothing either.

## Interface Design
### Texts
- Error: `--dry-run does not work with 'dcfh init', only with dupes, snapshot forget, snapshot remove and update`
- Help of the option: `show what would be done without actually doing it (only with dupes, snapshot forget, snapshot remove and update)`
- `README.md`: the row of `--dry-run` says the same, and that every other command refuses it

### Data Models
None.

## Constraints
- The command's name in the error comes from cobra's tree, not from the command line (NFR4)
- `rootCmd` refers to `finaliseRootFlags`, so the check may not refer to `rootCmd`: Go refuses the initialisation cycle. It takes the root from the command that it is given.

## Decomposition Check
No signal applies.
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [ ] **Independence**: Can parts be worked on separately? No

## Validation
- [ ] The design meets FR1 to FR6 and NFR4 to NFR5
- [ ] The order of the check and the resolution of `--meta-dir` is proved by AC1

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed.

## Lessons Learned
A list of what is allowed is safe for a command that does not exist yet; a list of what is refused is not.
