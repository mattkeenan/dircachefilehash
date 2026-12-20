# Move to Go 1.27.5 and x/net v0.64.0 - Implementation Plan
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Template Version**: 2.2

## Goal
Implement Move to Go 1.27.5 and x/net v0.64.0 following the approved requirements. A chore has no design phase.

## Trade-offs
- **Spends / buys**: spends a little Efficient (one regression run, one documentation line to keep in step) to buy Correct (four reachable vulnerabilities gone) and Useful (Go commits work again)
- **Expected size**: 26
- **Existing code (from a-)**: `go.mod` and `go.sum` change: the versions live there and nowhere else. The Dependencies section of `CLAUDE.md` changes by one value: a reader should not be told the wrong toolchain. Go source stays.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

Pattern: earlier toolchain bumps (in Tasks 2 and 8) cleared a govulncheck failure by changing the toolchain line in `go.mod`. CI follows by itself, because both jobs read `go-version-file: go.mod`.

## Files to Modify
### Primary Changes
- `go.mod` - toolchain line, `golang.org/x/net`, and the three sibling modules it requires
- `go.sum` - the matching hashes

### Supporting Changes
- `CLAUDE.md` - the toolchain named in "Dependencies". The x/net v0.60.0 on the same line is history (why the Go floor rose in Task 32) and stays.

## Implementation Steps
### Step 1: Baseline
- [ ] `git status`: no tracked file is modified
- [ ] Run `govulncheck ./...` and record the vulnerabilities reached (four expected)
- [ ] Run `make test` and `golangci-lint run ./...` and record the results. The lint baseline while planning was 0 issues
- [ ] Record `go env GOSUMDB GONOSUMDB GOPRIVATE GOINSECURE GOFLAGS`. Go on only if `GOSUMDB` is `sum.golang.org` and the others are empty
- [ ] Read the Go 1.27.5 release notes and record anything that touches a package dcfh uses

### Step 2: Move the versions
The four commands in this step run outside the sandbox. Go checks each new toolchain and module against the checksum database, even one the module cache already holds, and records the result in the user's Go directory, which the sandbox cannot write to. Once that record exists, sandboxed `go` commands work as usual, in this task and later ones.

- [ ] Run this from the repository root:
  ```bash
  go get toolchain@go1.27.5 golang.org/x/net@v0.64.0
  ```
- [ ] Run `go mod tidy`
- [ ] Run `go mod download`, then `go mod verify`
- [ ] Run `go version` in the sandbox: it says go1.27.5
- [ ] Compare `git diff go.mod go.sum` with "Code Changes" below. Stop and find out why if any other module moved or the `go 1.26.0` line changed

### Step 3: Documentation
- [ ] In `CLAUDE.md`, change `go1.27.4` to `go1.27.5` in the Dependencies section
- [ ] Search tracked files for `1.27.4` and `v0.60.0`. What remains must be history: `CHANGELOG.md`, this and earlier tasks' files, backlog entries that record past results, and the floor note in `CLAUDE.md`

### Step 4: Check the change works
- [ ] `make build`, then `go version dcfh dcfhfind dcfhfix`: each says go1.27.5
- [ ] `govulncheck ./...`: 0 vulnerabilities reached
- [ ] `make test`

The full test plan runs in g-.

### Step 5: Review and commit
- [ ] Commit the three files with `cwf-seal work`, then run the f- review round

## Code Changes
A trial in a scratch copy of the repository gave this result, and the module files are tidy before and after it.

### Before
```
toolchain go1.27.4
golang.org/x/sys v0.48.0
golang.org/x/net v0.60.0 // indirect
golang.org/x/text v0.42.0 // indirect
golang.org/x/term v0.46.0
```

### After
```
toolchain go1.27.5
golang.org/x/sys v0.50.0
golang.org/x/net v0.64.0 // indirect
golang.org/x/text v0.44.0 // indirect
golang.org/x/term v0.48.0
```

`go.sum` changes two lines for each of the four modules. `go 1.26.0` does not change: all four modules declare it.

dcfh imports two of the four directly. The sources were compared between the old and new versions:
- **x/term**: no source file differs.
- **x/sys/unix**: the Linux differences are new functions, a buffer alignment fix in `Getdents` and a new error constant. dcfh uses none of them.

## If something fails
- **"verifying module … read-only file system"**: the checksum record from Step 2 is missing. Run `go version` once outside the sandbox, then run the command again.
- **The flaky wire test** (`TestWireRepoDiffAndApplyAgainstInProcessRemote`, "wire client closed"): record it and run the command again.
- **Any other test, or a lint finding**: stop and find the cause. Changing Go source to adapt to the new versions is outside this plan, so report it to the owner first.
- **A vulnerability other than the four**: report it to the owner. Do not move more modules.
- **To undo**: revert the commit. Nothing outside the repository depends on the change.

## Test Coverage
**See e-testing-plan.md for complete test plan**

No new tests: no behaviour is added, and the vulnerability scan is the test for the change itself.

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Decomposition Check
No signals: one change, three files, one sitting.

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

Nothing is planned for deferral. The backlog entry "Move to Go 1.27.5 and x/net v0.64.0 for four vulnerabilities" is retired in j-.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Carried out as written, with the module diff and the size as predicted. `CLAUDE.md` changed in one more place than planned; f- explains why.

## Lessons Learned
Go's checksum record must be written once outside the sandbox for each new toolchain.
