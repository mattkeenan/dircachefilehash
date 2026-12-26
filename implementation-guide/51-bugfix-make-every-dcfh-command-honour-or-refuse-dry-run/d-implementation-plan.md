# Make every dcfh command honour or refuse --dry-run - Implementation Plan
**Task**: 51 (bugfix)

## Task Reference
- **Tracker ID**: internal-51
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/51-make-every-dcfh-command-honour-or-refuse-dry-run
- **Template Version**: 2.2

## Goal
Implement Make every dcfh command honour or refuse --dry-run following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends a little `Useful` (no preview for `init`, `config` and `snapshot create`) and buys `Correct`: the option works or is an error
- **Expected size**: 25 lines of code, 200 of tests
- **Existing code (from a-)**: see c-

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
- `cmd/dcfh/root.go` - the list, the check as the first act of `finaliseRootFlags`, the help text of the option

### Supporting Changes
- `README.md` - the row of `--dry-run`
- `cmd/dcfh/dry_run_cli_test.go` - new: the tests of e-

## Implementation Steps
### Step 1: Tests
- [ ] Write the tests of e-. Those for the refusal must fail on the present code

### Step 2: Code
- [ ] Add `dryRunCommands` and the check to `root.go`
- [ ] Let the help text of the option name the commands, from the same list
- [ ] Extend the comment on `finaliseRootFlags` by the refusal and by why it comes first

### Step 3: Documentation
- [ ] `README.md`: name the commands that take the option, and say that all others refuse it

### Step 4: Validation
- [ ] Run the tests of e-
- [ ] `make -k fix-check lint vulncheck test-race`

## Code Changes
In `root.go`:
```go
// dryRunCommands take --dry-run. All others refuse it, a new one included: a
// command that ignored the option would change files in what looks like a trial.
var dryRunCommands = []string{cmdDupes, "snapshot forget", "snapshot remove", cmdUpdate}

func finaliseRootFlags(cmd *cobra.Command) error {
	// First, so that a refusal touches no repository.
	path := cmd.CommandPath()
	name := strings.TrimPrefix(path, cmd.Root().Name()+" ")
	if flagDryRun && name != "help" && !slices.Contains(dryRunCommands, name) {
		return fmt.Errorf("--dry-run does not work with '%s', only with: %s", path, strings.Join(dryRunCommands, ", "))
	}
	…
```
The two texts replace those of c-, whose "and" before the last name would need code of its own:
- Error, after the `Error: ` that `main` prints: `--dry-run does not work with 'dcfh init', only with: dupes, snapshot forget, snapshot remove, update`
- Help of the option: `show what would be done without actually doing it (only with: dupes, snapshot forget, snapshot remove, update)`

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Deferring work creates technical debt and scope creep. Task 37 deferred documentation updates,
marked the task complete anyway, and created Task 38 to fix the deferred work.

**If you must defer work**:
1. Get user approval with clear rationale
2. Update success criteria to reflect descoped work
3. Create follow-up task immediately
4. Document deferral in Actual Results section

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All steps done.

## Lessons Learned
The plan did not say where a test that runs a command in its own process finds its repository.
