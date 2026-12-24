# Remove JavaScript actions from CI - Testing Execution
**Task**: 41 (chore)

## Task Reference
- **Tracker ID**: internal-41
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: chore/41-remove-javascript-actions-from-ci
- **Template Version**: 2.2

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready
- [x] Execute test cases
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status

## Test Results

### Functional Tests
All ran on the committed files. The jobs ran through the scratch script described in e-, not on GitHub's runner.

| Test ID | Result | Status |
|---------|--------|--------|
| TC-1 | No `uses:`, token, secret or Go setting besides `GOTOOLCHAIN`; the one `${{ }}` is in the `if:` of the checks. `contents: read` only; 15 minutes on both jobs. The linter's version and checksum are there once each, and the checksum equals the published one and that of a separate download. "npm" appears once, in the comment that says why there are no actions | PASS |
| TC-2 | Every step that used no action is unchanged and in order, but for the scan, which left `test`. New: checkout, Go, the two installs, the list. The scanner is still v1.9.0 | PASS |
| TC-3 | From Go 1.26.12: `test` passes in 76 s and `checks` in 54 s; both print the commit's id, and `go env GOVERSION` says go1.27.5. The checkout step also gets the head of `main` from github.com | PASS |
| TC-4 | Gets and prints the merge commit of a pull request in a public project | PASS |
| TC-5 | From go1.28rc1: `checks` in full, and the Go step and the build of `test`, pass with go1.27.5 | PASS |
| TC-6 | The Go step fails, and `GITHUB_ENV` stays empty | PASS |
| TC-7 | Changed byte: the checksum fails. Missing file: curl reports 404. Both times no linter is unpacked, `lint` and `lint-config` fail for the missing linter, the scan and the race tests report, and the job fails | PASS |
| TC-8 | Coverage and actionlint are still in the backlog; no removed action, `go-version-file`, `--new`, `--all` or gopls in the two entries, `CLAUDE.md` or the comments; the file is valid | PASS |
| TC-10 | Each command is there once, in the `Makefile`; the hook and the workflow have one list each. With files named after the targets, `make -n` still prints all five commands | PASS |
| TC-11 | Hook and CI's list both fail and name: the lint issue in a tree with other changes, the data race, the reported vulnerability, the scan that cannot reach its database, the missing linter, the missing scanner. The old hook committed the lint issue | PASS |
| TC-12 | One run names the unknown configuration key, the waiting repair and the bad formatting, and another names a lint issue and a vulnerability. No tracked file changed in either | PASS |
| TC-13 | (a) and (i) committed as repaired; (b) no check; (c) and (d) whole list, pass; (e) refused, names the missing functions; (f) refused, names the file, both hunks as they were; (g) passes, shows the repair, leaves it unstaged; (h) refused, names the file; (j) refused with nothing left unstaged, passes after the mend | PASS |
| TC-14 | Checked in j-: all four entries are in the changelog under Task 41 and no longer in the backlog | PASS |
| TC-9 | Waits for the owner's push after the merge | PENDING |

### Non-Functional Tests
- **Hook's time** (TC-13), one-line change to a Go file, warm caches, three commits each in turn after one that is not counted:

  | Hook | Times | Average |
  |------|-------|---------|
  | old | 20.2 s, 20.4 s, 23.4 s | 21.3 s |
  | new | 18.5 s, 27.1 s, 16.6 s | 20.7 s |

  No slower than before, and within the 10 s allowed. In absolute terms it is above the 10 s that the best-practice sources give for a commit hook, as it was before
- **Security and reliability**: TC-1, TC-5 to TC-7, and TC-11

### Size against plan
- **Expected size**: 100 (d-)
- **Measured size**: 244 production edit-lines (f-, a4c2afb..cc61831)
- **Outcome**: over
- **Reason**: estimate: the measure counts removed lines too, and the hook alone lost over 100

## Test Failures
None.

## Coverage Report
No Go code changed. Every acceptance criterion in b- has a test case; AC7 (TC-9) is pending.

## Review
Nothing under review changed in this phase, so the changeset was empty and no reviewer ran.

## Status
**Status**: Finished
**Next Action**: /cwf-retrospective
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
13 of 14 test cases pass, TC-14 in j-. TC-9 waits for the first push.

## Lessons Learned
Single runs of the hook differ by up to 10 s, so its time needs several runs, old and new in turn.
