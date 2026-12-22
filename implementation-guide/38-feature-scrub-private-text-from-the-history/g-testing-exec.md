# Scrub private text from the history - Testing Execution
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status to "Testing" when in progress, "Finished" when all pass

## Test Results
Results are for commit `c0f41671`, unless a row names another. Nothing was skipped.

### Functional Tests

| Test ID | Test Case | Actual | Status |
|---------|-----------|--------|--------|
| TC-1 | Refusals | each state stops with exit code 1, three lines and nothing changed; a run works afterwards | PASS |
| TC-2 | Changes during the run | a new branch, a changed file and an unseen item each stop it before the swap | PASS |
| TC-3 | Plants | all eight are caught, without their text | PASS |
| TC-4 | Broken results | each fault is caught; a correct result passes | PASS |
| TC-5 | Choice of refs | as b- says, with the refs of decisions 8 and 9 left out | PASS |
| TC-6 | Swap | local state survives, the privacy check is on, the backup cannot be pushed | PASS |
| TC-7 | Restore | every row of the table, run twice, with and without later work | PASS |
| TC-8 | Kills | `restore` recovers from a kill at every named point | PASS |
| TC-9 | Recovery without a kill | exit code 1 with the original back, or 3 with the next command | PASS |
| TC-10 | Environment | injected git variables have no effect | PASS |
| TC-11 | Real tool, small repository | `list`, `run`, `check` and `restore` work | PASS |
| TC-12 | Known items | the owner ran `list`, answered it, and gave the verdicts; the scrub finds nothing undecided | PASS |
| TC-13 | Full rehearsal | run and restore pass on a copy of the real repository; the real one is unchanged (1,351 lines of refs, status, settings and files compared) | PASS |
| TC-14 | Notes and push command | see below; on commit `eb4e36f2` | PASS |
| TC-15 | Own files | the scan of all files, changes and messages of this task finds nothing, and a planted control is found | PASS |

TC-1 to TC-11 are `prove tools/check-plants`: 15 top-level tests, all passing.

**TC-14** ran on the real history, in the private copy without a network, against a stand-in with the 13 refs that GitHub has:
- The dry run changed nothing. The push sent the two scrubbed branches and deleted four tags, exactly those kept locally; the other seven refs stayed.
- After the stand-in had moved, the push was refused as a whole.
- `check` on a fresh copy exits 3 without the private list and 0 with it.
- The notes hold every item of FR13.
- The script changed slightly after this run (review round 1 below): `check` got a stricter list and a clearer message. `run` and the push command did not change; the small repository covers the difference.

**TC-15, decision 5**: the plans, the scripts and their messages do not say which published copies stay. Saved review reports stay unedited, as that decision says.

### Acceptance criteria
| Criterion | Shown by |
|---|---|
| AC1 | TC-12 |
| AC2 | TC-4, TC-11, TC-13 |
| AC3 | TC-3 |
| AC4 | TC-5 to TC-9, TC-13, TC-14; the differences are listed below |
| AC5 | TC-1, TC-2, TC-7 |
| AC6 | TC-15 |

### Differences between the rehearsal and the real run
- The real run is on `main` after the merge, so `main`'s last commit differs. The owner's own rehearsal there covers that.
- The real run has a network and a writable home; the rehearsal has neither.
- The real run also demands a passed rehearsal of the same `main` and the same new ids.
- The date of the one commit that the script adds.

### Non-Functional Tests
- **Performance**: 13 to 15 minutes on a quiet machine. The last rehearsal took 32; the test suite was also about twice as slow at that time, so this was the machine.
- **Security**: no file in the scrub directory can be read by others. No case printed a planted text.
- **Usability**: the three-line message is checked in TC-1, TC-2 and TC-9.
- **Regression**: in the real repository the build, `go vet`, all Go tests and CwF's validation pass; on the scrubbed result too, with an empty build cache.

### Fixes made in this phase
- The seven accepted findings of the last f- round. `check` now scans every ref, apart from those that a private list names in full; `restore` no longer writes through a link that took a tracked directory's place.
- **Review round 1** (security, best-practice, privacy): four minor findings, all fixed. A file behind a link now never counts as in place, so `run` refuses that state too; the old script went ahead with the run.
- **Review round 2**: no findings.
- The new cases were run on the old script as well, and failed there.

### Size against plan
- **Expected size**: 0 (d-)
- **Measured size**: 4 production edit-lines (f-, c43a685..9e26184)
- **Outcome**: over
- **Reason**: estimate: the four lines are verdict lines for generic texts, which d- did not count; the scripts are task files, not production code

## Test Failures
None open. A first TC-13 comparison showed two differences in the real repository. Both were written by CwF's review, which ran at the same time; the repeat without it shows none.

## Coverage Report
No percentage, as e- says. Each check, refusal, row of the restore table and kill point has at least one case.

## Status
**Status**: Finished
**Next Action**: /cwf-rollout
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All 15 cases pass, none skipped, and AC1 to AC6 hold. After the merge the owner rehearses once more on `main` and then makes the real run.

## Lessons Learned
A before-and-after comparison of a repository needs the repository to itself: reviews that ran at the same time wrote two files, and the comparison had to be repeated.
