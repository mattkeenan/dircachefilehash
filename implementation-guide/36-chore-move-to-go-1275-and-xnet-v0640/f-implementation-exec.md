# Move to Go 1.27.5 and x/net v0.64.0 - Implementation Execution
**Task**: 36 (chore)

## Task Reference
- **Tracker ID**: internal-36
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/36-move-to-go-1275-and-xnet-v0640
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Step Results" for each step
- [x] Document any deviations from plan

## Step Results

### Step 1: Baseline
- **Planned**: record the state before the change
- **Actual** (go1.27.4):
  - No tracked file modified
  - `govulncheck ./...`: 4 vulnerabilities reached: GO-2026-7052, GO-2026-7039, GO-2026-7038 and GO-2026-7037
  - `make test`: all packages pass. `golangci-lint run ./...`: 0 issues
  - `GOSUMDB` is `sum.golang.org`. `GONOSUMDB`, `GOPRIVATE`, `GOINSECURE` and `GOFLAGS` are empty
  - Go 1.27.5 was released on 2026-12-08. Security fixes: `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`, `net/http`. Bug fixes: cgo, the `go` command, the compiler, the runtime, `crypto/fips140`, `crypto/tls`, `encoding/json`, `net`, `net/http`, `time`. dcfh uses `encoding/json`, `time` and the runtime directly
- **Deviations**: none

### Step 2: Move the versions
- **Planned**: four commands outside the sandbox, then check the diff
- **Actual**: `go get`, `go mod tidy`, `go mod download` and `go mod verify` ran outside the sandbox; "all modules verified". Sandboxed `go version` says go1.27.5. The diff of `go.mod` matches "Code Changes" in the plan, `go 1.26.0` is unchanged, and no other module moved
- **Deviations**: none

### Step 3: Documentation
- **Planned**: one value in `CLAUDE.md`, then a search for leftovers
- **Actual**: the toolchain now says go1.27.5. The remaining hits for `1.27.4` and `v0.60.0` are history: `CHANGELOG.md`, two backlog entries, the floor note in `CLAUDE.md`, and the files of Tasks 32, 34, 35 and 36
- **Deviations**: a second line of `CLAUDE.md` changed. CwF's privacy step, which runs when the review changeset is built, rewrote the home directory in the notification command to `~`. The command is the same one. The edit was kept in this task, because this task's tooling produced it

### Step 4: Check the change works
- **Planned**: build, scan, test
- **Actual**:
  - `make build`: `dcfh`, `dcfhfind` and `dcfhfix` all report go1.27.5
  - `govulncheck ./...`: "Your code is affected by 0 vulnerabilities". Two remain in required modules, not reached
  - `make test`: one failure, `TestWireRepoDiffAndApplyAgainstInProcessRemote` with "wire client closed", the known flaky test. The rerun, uncached and in two parts (`./cmd/...` and `./pkg/...`), passed in full
- **Deviations**: none. The plan says to record that failure and run again

### Step 5: Review and commit
- **Planned**: commit with `cwf-seal work`, then the review round
- **Actual**: committed in two work commits, the second holding the privacy step's edit. Six reviewers ran: five found nothing. Best-practice found that the hook does not scan a commit that stages only `go.mod` and `go.sum`, so e- overstates that safeguard. The gap is now a backlog entry (`dbwA9u8gwDIEZzzSFNSMBA`), and g- corrects the sentence in e-
- **Deviations**: none

## Blockers Encountered

None.

## Deferral Check
Before marking status=Finished, verify:
- [x] All steps from d-implementation-plan.md executed
- [x] All requirements from b-requirements-plan.md addressed; g- checks each acceptance criterion
- [x] Design guidance: a chore has no design phase
- [x] No planned work deferred without user approval

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Reachable vulnerabilities went from 4 to 0 with three files changed (15 lines added, 15 removed) and no Go source touched.

## Lessons Learned
Run `git status` after building a review changeset: CwF's privacy step can edit files.
