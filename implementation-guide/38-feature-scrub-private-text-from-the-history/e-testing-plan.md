# Scrub private text from the history - Testing Plan
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Define test strategy and validation approach for Scrub private text from the history.

## Test Strategy
### Test Levels
- **Unit Tests**: the check functions and refusals of `tools/scrub`, on small made-up repositories (`tools/check-plants`)
- **Integration Tests**: swap, refresh and restore with a made-up scrub result, kills included (`tools/check-plants`)
- **System Tests**: the real scrub tool on a small made-up repository; then the full rehearsal on a copy of the real repository
- **Acceptance Tests**: AC1 to AC6 of b-, from the rehearsal's results and the owner's answers

### Test Coverage Targets
- **Every check is seen to fail**: each check in `tools/scrub` has at least one broken input that it catches
- **Every refusal, every row of the restore table and every kill point**: at least one case each
- **Regression**: build, full Go tests and CwF's validation, on the scrubbed result and in the real repository
- No percentage: a line count says little about a script whose risk is in its failure paths

## Test Cases
### Functional Test Cases
Cases TC-1 to TC-10 are automatic and use made-up data only.

- **TC-1 Refusals** (AC5)
  - **Given**: a small repository in each state that `run` must refuse: changed tracked files, a git operation in progress, another branch checked out, a tool without the new options, no known-items list, no record of GitHub's refs, a backup present, a foreign leftover, and in a real run no rehearsal record, one for another `main`, or a different map
  - **When**: `run` starts
  - **Then**: it stops with exit code 1 and the three-line message, names no private text, changes nothing, and works once the cause is gone
- **TC-2 Changes during the run** (AC5)
  - **Given**: a run in progress, or a known-items list that lacks one item
  - **When**: a ref or a working file changes, or the new item is found
  - **Then**: the run stops before the swap, the repository is as it was, and so is the push address
- **TC-3 Plants** (AC3)
  - **Given**: a scrub result with made-up private text in one of: a file, a binary file, a file name, a second name of the same content, a commit message, a tag message, an identity line, a ref name
  - **When**: the checks run
  - **Then**: each plant is caught, by kind and place and without its text; the same result without plants passes
- **TC-4 Broken results** (AC2)
  - **Given**: a result with one fault: a lost commit, a changed date, mode, text or binary file, a wrong or unlisted id, a changed run key, a fixed id that changed
  - **When**: the checks run
  - **Then**: each fault is caught; a correct result with replaced ids, longer ids and kept run keys passes
- **TC-5 Choice of refs** (AC4)
  - **Given**: branches with and without `main`'s history, a stash, published and local tags, install refs, a ref with an unusual name, and an incomplete answer from GitHub
  - **When**: `run` chooses and adds refs
  - **Then**: the kept refs follow the rule of b-, the tags of decision 2 are outside `refs/tags/`, the install refs keep their ids, and `git push --tags` to a local stand-in for GitHub sends none of those tags; the unusual name is refused in the push command, and the incomplete answer leaves no record
- **TC-6 Swap** (AC4)
  - **Given**: a repository with untracked and ignored files, local settings, hooks and an extra worktree
  - **When**: `run` ends well
  - **Then**: those are unchanged, git shows no changed tracked file, the privacy check is on, the worktree was named and its files are untouched, the backup cannot be pushed and the result can
- **TC-7 Restore** (AC4)
  - **Given**: each row of the restore table, with an edited, a deleted and an untracked file, with and without `--discard-later-work`; the copied script is used and no CwF checkout is in reach
  - **When**: `restore` runs, and runs again
  - **Then**: every ref, stash, reflog and file is as before or is named, no edit is lost, pushes are blocked, the second run changes nothing, and a new `run` works and carries no block
- **TC-8 Kills** (AC4)
  - **Given**: a child process that is killed by `SIGKILL` at each named point of `run` and of `restore`
  - **When**: `restore` runs afterwards
  - **Then**: the result is as in TC-7 and no temporary file is in the working directory
- **TC-9 Recovery without a kill** (AC4)
  - **Given**: a last check that fails after the swap, with and without later work; an exchange that fails after pushes were blocked, with and without an earlier block
  - **When**: `run` handles it
  - **Then**: exit code 1 with the original back, or 3 with the next command and the warning not to push; the push address is as it was
- **TC-10 Environment** (NFR4)
  - **Given**: git variables that name a second repository, or inject a setting
  - **When**: `run` and `restore` run
  - **Then**: the second repository is untouched and the setting has no effect
- **TC-11 Real tool, small repository** (AC2, AC3)
  - **Given**: the CwF change, and a made-up repository with private text in every place of TC-3 and quoted ids
  - **When**: `list`, `run` and `restore` run
  - **Then**: the result is clean, the checks pass, and the original comes back. Before the CwF change the case is skipped with the reason; in Step 5 of d- and in g- a skip is a failure
- **TC-12 Known items** (AC1)
  - **Given**: the owner's term list and verdicts
  - **When**: the owner runs `scrub list` and answers it
  - **Then**: every term the owner added is reported as seen, by label, and no ambiguous finding is left without a verdict
- **TC-13 Full rehearsal** (AC2, AC4)
  - **Given**: a full copy of the real repository at its real path
  - **When**: `tools/rehearse` runs
  - **Then**: run and restore pass, build, Go tests, CwF's validation, the new task and the privacy-check proofs included; the real repository is unchanged, compared by refs, status and file list before and after
- **TC-14 Notes and push command** (AC4, FR13)
  - **Given**: the rehearsal's result and a local stand-in for GitHub with the same refs
  - **When**: the push command runs against the stand-in, with `--dry-run` and then for real; and again after the stand-in has moved
  - **Then**: exactly the two branches and the tag deletions arrive, the second push is refused whole, and the notes hold every item of FR13
- **TC-15 Own files** (AC6)
  - **Given**: this task's files and commit messages
  - **When**: they are scanned with the owner's terms
  - **Then**: no finding; a reading against decision 5 finds no detail that belongs in the private notes

### Non-Functional Test Cases
- **Performance Tests**: the rehearsal's times are recorded; no limit (NFR1)
- **Security Tests**: every file NFR4 lists is readable by the owner only and outside the repository's files; output and exit messages of all cases hold none of the planted texts
- **Usability Tests**: every stop has the three lines of NFR2; checked in TC-1, TC-2 and TC-9
- **Reliability Tests**: TC-7 to TC-9

## Test Environment
### Setup Requirements
- A temporary home with a made-up term list, through CwF's `PrivacyHome` test module; the owner's term list and verdicts are used in TC-12, TC-13 and TC-15 only
- Made-up private text is put together at run time
- TC-13 runs outside Claude's sandbox, because the private mount does not work inside it
- TC-11 to TC-14 need the owner's points of d-. If one is missing, testing stops and the owner is asked

### Automation
- `prove` runs `tools/check-plants` (TC-1 to TC-11). Independent groups run side by side, and it should finish in about a minute
- Not part of CI or the hooks: the script is used once

## Validation Criteria
- [x] TC-1 to TC-15 pass, with none skipped
- [x] AC1 to AC6 hold, each with the case that shows it
- [x] Regression: build, full Go tests and CwF's validation pass in the real repository
- [x] The differences between rehearsal and real run are listed in g-

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 38
**Blockers**: TC-11 to TC-14 wait for the CwF change and the owner's terms and verdicts

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
TC-1 to TC-15 pass, none skipped.

## Lessons Learned
A test that passes on the old script as well proves nothing. Running each new case on the old version found two such tests.
