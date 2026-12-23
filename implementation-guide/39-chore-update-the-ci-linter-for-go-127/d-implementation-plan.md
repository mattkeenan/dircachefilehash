# Update the CI linter for Go 1.27 - Implementation Plan
**Task**: 39 (chore)

## Task Reference
- **Tracker ID**: internal-39
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/39-update-the-ci-linter-for-go-127
- **Template Version**: 2.2

## Goal
Implement Update the CI linter for Go 1.27 following the approved design and requirements.

## Trade-offs
<!-- See `implementation-planning.md`, "Trade-offs and size". -->
- **Spends / buys**: spends almost nothing; buys `Correct`, since CI's lint job checks the code again
- **Expected size**: 8
- **Existing code (from a-)**: `.github/workflows/ci.yml` changes in four lines: the linter's version, the lint action's version, and `setup-go`'s version in each job. The rest stays: it is right as it is.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Decisions
- **Version: v2.15.0, not the newest (v2.16.0).** It is the version installed on the development machine, so the pre-commit hook and CI apply the same checks. Its published Linux build is made with Go 1.27.0. The linter compares only the language version (1.27), so that build accepts the 1.27.5 toolchain. A trial run on this project reported 0 issues.
- **The lint action goes from v7 to v9**, the first major version that targets Node.js 24 (v8 still targets 20). Not v10: it came out on 2026-12-19, has no `v10` tag yet, only `v10.0.0`, and its notes list nothing this project needs. What changes for us, from v9's source:
  - `src/version.ts` and `src/install.ts` still take any exact `v2.x.y` and download the release archive of that name, with no list of known versions. This meets AC4.
  - It still runs `config verify`, then the linter with our arguments. v8's one breaking change needs a `working-directory`, which we do not set.
- **`actions/setup-go` goes from v5 to v7**, the newest. v6 is the first that targets Node.js 24; v7 only repackages it. Three changes since v5 affect us:
  - It installs the version on `go.mod`'s `toolchain` line (1.27.5). v5 installed the one on the `go` line (1.26.0), and Go then fetched 1.27.5 itself.
  - It sets `GOTOOLCHAIN=local`, so no later step can switch to another Go version. The CI steps passed here on Go 1.27.5 with that setting: module check, generate, build, `govulncheck` and lint.
  - Its build cache is keyed on `go.mod`, not `go.sum`. The first run misses the cache, and a change to `go.sum` alone keeps the old one. Go checks what it takes from the cache, so this costs time at most.
- **`actions/checkout@v5` stays**: it already targets Node.js 24.
- **Major tags stay the way actions are named here** (`@v9`, not a full version), as in the rest of the file.

## Files to Modify
### Primary Changes
- `.github/workflows/ci.yml` - the linter goes from v2.11.2 to v2.15.0, the lint action from v7 to v9, and `setup-go` from v5 to v7 in both jobs

### Supporting Changes
- `BACKLOG.md` - the entry "CI enhancements deferred in Task 19" names `actions/setup-go@v5` and asks for its cache, which is on by default. Through `backlog-manager`, that bullet loses the version and asks only for the cache to be keyed on `go.sum`

## Implementation Steps
### Step 1: Setup
- [ ] Check that `ci.yml` is the only place that names the linter's version (`git grep -n '2\.11\.2'`, leaving out `CHANGELOG.md` and `implementation-guide/`), and that only `ci.yml` and the backlog entry name the two actions with a version (`git grep -nE '(setup-go|golangci-lint-action)@'`, leaving out the same two)

### Step 2: Core Implementation
- [ ] Change the four lines in `.github/workflows/ci.yml`
- [ ] Check that the diff is those four lines

### Step 3: Testing
- [ ] Run the test cases in e- against the commit that holds the change. The action runs `golangci-lint config verify` before it lints (its `verify` input is on by default), so the tests run that first too

### Step 4: Documentation
- [ ] Reword the caching bullet of the backlog entry

## Code Changes
### Before
```yaml
      uses: actions/setup-go@v5                 # in both jobs
      uses: golangci/golangci-lint-action@v7
        version: v2.11.2
```

### After
```yaml
      uses: actions/setup-go@v7                 # in both jobs
      uses: golangci/golangci-lint-action@v9
        version: v2.15.0
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
Everything is done in this task except AC5, the first push after the merge, which is the owner's. It is recorded as open when the task closes.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
`ci.yml` changed in the four planned lines. The backlog bullet changed more than first planned, because it asked for a cache that `setup-go` already keeps.

## Lessons Learned
Read an action's default inputs before calling something missing from CI.
