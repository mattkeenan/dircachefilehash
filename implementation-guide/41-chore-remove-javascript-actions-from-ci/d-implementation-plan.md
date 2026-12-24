# Remove JavaScript actions from CI - Implementation Plan
**Task**: 41 (chore)

## Task Reference
- **Tracker ID**: internal-41
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/41-remove-javascript-actions-from-ci
- **Template Version**: 2.2

## Goal
Implement Remove JavaScript actions from CI following the approved design and requirements.

## Trade-offs
<!-- See `implementation-planning.md`, "Trade-offs and size". -->
- **Spends / buys**: buys `Useful` (no npm) and some `Correct` (the linter's download is checked, the token is read-only). Spends `Simple`, about 30 more lines in the workflow, and a little `Efficient`, a checksum to change with each linter version. Sharing the checks buys `Correct` and gives `Simple` back: the hook goes from 131 lines to about 40
- **Expected size**: 100
- **Existing code (from a-)**: `.github/workflows/ci.yml` changes where the three actions are used, and gains the top-level settings. The other steps stay as they are: they already are plain commands. The `Makefile` already holds the commands that CI calls (`build`, `test`) and a `lint` target that nothing calls; it gains four more. The hook's own copies of the shared checks go. `BACKLOG.md` changes in two entries, and four more are retired.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Decisions
- **Checkout: `git init`, then a fetch of `$GITHUB_SHA` from the public address.** GitHub gives out any commit by its id, also one that no branch holds, so one form serves pushes and pull requests. Tried here with the head of `main` and with the merge commit of another project's open pull request. Git checks that the content belongs to the id.
- **The log shows only the commit's id**, not its subject. The runner obeys lines like `::error::` in a job's output, and a pull request's author writes the subject.
- **Go: the runner's own, with `GOTOOLCHAIN` set to the `toolchain` line of `go.mod`.** With an exact version there, Go downloads and uses that version, whether its own is older or newer, and checks the download against Go's checksum database. `GITHUB_ENV` carries the setting to the later steps. Without the setting, `go run …govulncheck@v1.9.0` would pick a Go for govulncheck's needs, not for ours, and a runner with a newer Go would use that.
  - `go env GOVERSION` was not used to read the version: it gives the runner's own when that is newer.
  - The version is read in its own assignment. Inside `echo "…$(…)"` a failed read would be hidden.
- **Linter: the release archive, as the action does**, with the checksum from the release's checksum file. A separate download gave the same sum. The archive is checked before it is unpacked, and only the linter is taken from it.
- **`config verify` stays.** The action ran it before the linter.
- **The two setup steps are written once, as a YAML anchor in `test` and an alias in the other job.** GitHub's documentation describes both. Two copies would work too, but the Go step is easy to get subtly wrong in one of them. A script cannot hold the checkout.
- **No step has a pipe, so GitHub's default shell command, `bash -e`, is enough.** It stops at a failed command and at a failed `x=$(…)`. The checksum goes to `sha256sum` as a here-string. `pipefail` for the whole workflow would change no result today.
- **`timeout-minutes: 15`** on each job, against 4 min 17 s for the longer one today.
- **The nine false errors should end with `setup-go`**: they fit the pattern for Go errors that this action registers. Not proved; the first push shows it. Real Go errors and lint findings lose their marks on the changed lines too, and appear only in the job's log. That is accepted: the job still fails. The version generator does not change.

- **The shared checks are `make` targets, and each use names the ones it wants, in one line**: `make -k fix-check lint vulncheck test-race` in the hook, `make -k lint-config fix-check lint vulncheck test-race` in CI. That line is the switch that FR8 asks for. CI already builds and tests through `make`. A script with on/off options would be a second way to do what `make` does.
- **CI runs the shared checks in one job**, today's `lint`, renamed `checks`. A job of its own for the race tests, and the scan left in `test`, would spread CI's list over three places. The price: lint's result no longer comes first, though it is in the same log. The job runs beside `test`, which takes over four minutes, so CI should not take longer. `-k` lets every check run after one has failed, in the hook too, so one attempt shows every fault. In CI the step itself has the scan's `if: ${{ !cancelled() }}`, so that a failed download of the linter does not take the scan with it: the missing linter is then one more failed check. The scanner is installed first for the same reason.
- **No options per use.** With the same options everywhere, "the same check" stays true. So the hook lints the whole project instead of only new issues. That is possible because the project has no lint issue, and it also ends the fault where staged code is missed in a tree with other changes. The linter's time limit is the 3 minutes that `.golangci.yml` already gives; CI's own 5 minutes go. The whole lint job took 45 s.
- **`fix-check` is `go fix -diff`**: it prints the change, makes none, and fails. Tried here. There is no separate check of formatting: the linter's configuration has `gofmt`, and it reports a badly formatted file.
- **The hook has `fix-check` on its list too.** After the hook's own repairs it normally finds nothing, and costs about a second. One repair can make another possible; then the commit is refused once, and the next attempt makes the second repair. It is there for a commit of only `go.mod` or a deletion, where the hook repairs nothing: a waiting repair would fail in CI.
- **The hook prints `go fix`'s changes before it makes them**, by calling `fix-check`, so a repair in a file outside the commit is seen.
- **A repair that fails does not stop the hook.** The files repaired until then are staged again, and the checks refuse the commit, since the code does not compile. If the hook stopped there, its own unstaged changes would make the next commit be refused as partly staged.
- **The hook formats with `gofmt -s`**, after `go fix`, because the linter's `gofmt` simplifies code by default. With plain `gofmt`, the lint would refuse what the hook had just formatted.
- **File names go from git to the other commands in an array, separated by NUL bytes.** Git quotes unusual names otherwise, and a name can hold a line break. If listing them fails, the repairs are skipped and nothing is staged again; the checks still run.
- **The tools come from the `PATH`.** CI installs the linter and `govulncheck` and puts them there; on a developer's machine they are already installed. `go run …@v1.9.0` in the target would fix the version for both, but it can reach the network on each commit. A comment in the `Makefile` says that `ci.yml` names the versions.
- **A missing tool fails the check**: `make` says `golangci-lint: No such file or directory`. The usual advice for hooks is to warn and go on. Here that hid a check that never ran. Someone without these tools can no longer commit Go code through the hook, which runs only where `core.hooksPath` is set.
- **The hook's own messages about the scan go.** The scanner says itself whether it found something or could not finish, and `make` fails for both.
- **Every new target has its `.PHONY` line**, as the others have. Without it, a file named `vulncheck` would make `make` pass the check without running it.
- **The new targets do not depend on `generate`**, unlike `test`. They need the generated files as `lint` does today, and one run in a fresh clone is enough. As a prerequisite it would run three generators on every commit, and could make cached tests run again. CI keeps its step for it; the comment above the targets says so.
- **The hook has one trigger**: any staged change to a Go file, `go.mod` or `go.sum`, deletions and renames included. The repairs get only files that still exist.
- **A partly staged Go file is refused before any repair.** To stash the rest and put it back would keep `git add -p` convenient, but a hook that moves unsaved work around can lose it.

## Files to Modify
### Primary Changes
- `.github/workflows/ci.yml` - the three actions become commands; a read-only token, and a cut-off for each job; the shared checks in the job `checks`
- `Makefile` - the targets `lint-config`, `fix-check`, `vulncheck` and `test-race`, each with its `.PHONY` line and its line in `help`; `lint` stays as it is. The hook's comment on why `checkptr` stays on moves to `test-race`. Its comment on `go vet` can go: `.golangci.yml` says the same
- `.githooks/pre-commit` - rewritten as shown below: one trigger, the guard for partly staged files, the repairs, and the list. Its own linter, scan and race test go, and so do gopls and `--all`

### Supporting Changes
- `.golangci.yml`: one comment that mentions `--new`
- `CLAUDE.md`: the sentence that says the hook lints only staged code
- `README.md`: what a contributor needs for the hook (added in f-, from its review)
- `BACKLOG.md`, through `backlog-manager`:
  - `FiNAuoQYCjQeG_dbAe_rSQ` (FR6): the "Cache key" bullet goes, "caching" leaves the title, and the actionlint bullet no longer uses the lint action as its example
  - `UiLDgMItkzLjl2jRzyOv2w`: it says that CI takes its Go version from `go-version-file`, an input of `setup-go`. It will name the `toolchain` line of `go.mod`
  - in j-, the four entries of FR14 are retired under this task

## Implementation Steps
### Step 1: Setup
- [ ] Look up the linter's checksum again, in the release's checksum file and from a separate download

### Step 2: Core Implementation
- [ ] Add the targets to the `Makefile`, and change the comment in `.golangci.yml`
- [ ] Change the hook to call them. Try it in a scratch clone before it is committed here, since it guards that commit too
- [ ] Change `ci.yml` as shown below
- [ ] Compare the steps with those on `main` by a scratch script that reads both workflows as data: each step that used no action must be there, unchanged and in the same order, except the vulnerability scan, which moves to `checks`. The script gets the job's new name. Its output goes in f-

### Step 3: Testing
- [ ] Run the test cases in e- on the committed workflow. A scratch script reads the workflow and runs each job's steps in order, with GitHub's shell command, a bare environment and an empty directory. A first draft, before the shared checks, passed this way, starting from Go 1.26.12: lint in 27 s and test in 91 s
- [ ] Plant the faults of AC10 and AC11 in scratch clones, a new one for each fault. Tried with drafts so far: the lint issue, the data race, the reported vulnerability and the missing linter were refused; bad formatting was repaired, also where only `gofmt -s` changes something; a `go fix` repair outside the commit was shown and left unstaged; a commit of `go.mod` with a repair waiting was refused; a text file and a pure rename passed; a partly staged file was refused with its unstaged part intact; code that does not compile was refused with nothing left unstaged, and the commit passed once it was mended. Not tried yet: a breaking deletion, a scan that cannot finish, and CI's whole list on a planted fault

### Step 4: Documentation
- [ ] Reword the two backlog entries, and the sentence in `CLAUDE.md`

## Code Changes
### Before
```yaml
    - uses: actions/checkout@v5                 # in both jobs

    - name: Set up Go                           # in both jobs
      uses: actions/setup-go@v7
      with:
        go-version-file: go.mod

    - name: Run golangci-lint
      uses: golangci/golangci-lint-action@v9
      with:
        version: v2.15.0
        args: --timeout=5m
```

### After
At the top level:
```yaml
permissions:
  contents: read

# Shell steps only: an action brings npm packages into the job.
jobs:
```

At the start of `test`:
```yaml
    runs-on: ubuntu-latest
    timeout-minutes: 15

    steps:
    - &checkout
      name: Check out the commit
      run: |
        git init --quiet
        git fetch --quiet --depth=1 "$GITHUB_SERVER_URL/$GITHUB_REPOSITORY" "$GITHUB_SHA"
        git checkout --quiet FETCH_HEAD
        git rev-parse HEAD

    - &go
      name: Use the Go version in go.mod
      run: |
        toolchain=$(grep -oP '^toolchain \K\S+' go.mod)
        echo "GOTOOLCHAIN=$toolchain" >> "$GITHUB_ENV"
        GOTOOLCHAIN=$toolchain go version
```

The job `lint` becomes `checks`:
```yaml
    steps:
    - *checkout
    - *go
    # "Generate version constants" stays here

    - name: Install govulncheck
      run: go install golang.org/x/vuln/cmd/govulncheck@v1.9.0

    - name: Install golangci-lint
      env:
        # Change both together. The sum is in the release's checksums file;
        # confirm it on an archive that you download yourself.
        VERSION: 2.15.0
        SHA256: 9b7fe6a6bf6334b98decf8d86b11415ea7889afdabdd1959fdce23af2a9ebcea
      run: |
        cd "$RUNNER_TEMP"
        name=golangci-lint-$VERSION-linux-amd64
        curl -fsSLO "https://github.com/golangci/golangci-lint/releases/download/v$VERSION/$name.tar.gz"
        sha256sum --check <<< "$SHA256  $name.tar.gz"
        tar -xzf "$name.tar.gz" --strip-components=1 "$name/golangci-lint"

    # Shared with .githooks/pre-commit; the Makefile defines them. They also
    # run without the linter, so that its download cannot hide a vulnerability.
    - name: Run the checks
      if: ${{ !cancelled() }}
      run: PATH="$RUNNER_TEMP:$HOME/go/bin:$PATH" make -k lint-config fix-check lint vulncheck test-race
```

In the `Makefile` (each target also has a comment and a `.PHONY` line):
```make
# Checks shared by .githooks/pre-commit and CI: each names the ones it wants.
# A check only reports; it changes no tracked file. They need the generated
# version constants: run `make generate` once in a fresh clone. ci.yml names
# the versions of golangci-lint and govulncheck.
lint:
	golangci-lint run
lint-config:
	golangci-lint config verify
fix-check:
	go fix -diff ./...
vulncheck:
	govulncheck ./...
test-race:
	go test -race -short ./...
```

The hook, after its header and CwF's parts:
```bash
# Deletions and renames count: they can break the build too.
if git diff --cached --quiet -- '*.go' go.mod go.sum; then
    echo "No staged Go or module files, skipping checks."
    exit 0
fi

mapfile -d '' -t staged < <(git diff --cached --name-only -z --diff-filter=d -- '*.go')
if [ ${#staged[@]} -gt 0 ]; then
    # Re-staging a repaired file would also commit the hunks left out of it.
    if ! git diff --quiet -- "${staged[@]}"; then
        echo "ERROR: staged Go files also have unstaged changes; stage or stash them first:"
        git diff --name-only -- "${staged[@]}"
        exit 1
    fi
    echo "Repairing: go fix, gofmt..."
    # Show the repairs, which can be in files outside the commit, then make them.
    # Code that cannot be repaired fails the checks below. Stopping here would
    # leave repairs unstaged, and the next commit would be refused for them.
    make fix-check || go fix ./... || true
    gofmt -s -l -w -- "${staged[@]}" || true
    git add -- "${staged[@]}"
    # The re-staging can add content CwF's parts have not checked.
    .cwf/scripts/command-helpers/cwf-git-hook-dispatch pre-commit "$@"
fi

make -k fix-check lint vulncheck test-race
```

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
Everything is done in this task except AC7, the first push after the merge, which is the owner's. It is recorded as pending when the task closes.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as planned. The f- review added the README text and made the hook call `make fix-check`.

## Lessons Learned
Drafts run in a scratch clone decided most open points, and showed what reading had not: `go run` of the scanner needs a writable module cache.
