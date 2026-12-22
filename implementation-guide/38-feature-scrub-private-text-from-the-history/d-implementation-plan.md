# Scrub private text from the history - Implementation Plan
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Implement Scrub private text from the history following the approved design and requirements.

## Trade-offs
- **Spends / buys**: spends Efficient (an hour per rehearsal, a second check of the tool's result) and buys Correct; keeps Simple by one script, no configuration and no change to Go code
- **Expected size**: 0
- **Existing code (from a-)**: see c-

The size counts production lines; everything here lives in this task's `tools/`, which the project's count leaves out. The tools themselves are expected to be about 900 lines, tests included.

## Workflow
Patterns first → Test → Minimal impl → Refactor green → Commit message explains "why"

## Files to Modify
### Primary Changes
All new, in this task's directory:
- `tools/scrub` - Perl: `list`, `run`, `restore`, and the check functions
- `tools/rehearse` - shell: stand-in, private mount, record
- `tools/check-plants` - Perl (`Test::More`): tests of the check functions and of swap and restore on small made-up repositories

### Supporting Changes
- `.privgrep-allow` - the four generic verdicts. Made by the owner with `cwf-privacy-accept`, then committed on the task branch so that they reach `main`
- `BACKLOG.md`, `CHANGELOG.md` - "Enable the privacy gate" is retired in j-, through `backlog-manager`

### Not in this repository
- `cwf-history-scrub` in the CwF project: the two options of c-, made by the owner

## What the owner does, and when
1. Before Step 5: the CwF change on CwF's `main`.
2. Before Step 5: two new lines in the term list, with the labels of D2 in c-. The owner writes them; no one else reads the file.
3. Before Step 5: the four verdicts. The exact commands are written to one file for the owner to run.
4. In Step 5, after `scrub list` has run: read the known-items list, add each private item to the term list, and run `scrub list` again until it is right. The owner then replies only that it is done, and never names an item in the session.
5. After the merge: `tools/scrub list`, with a look at what is new; `tools/rehearse`; `tools/scrub run`; then the push from the notes.

The agent does not open the term list, the known-items list, the scan reports or the private notes. It works from the kinds, counts and labels that the script prints.

## Implementation Steps
In each step the tests come first. They run in a temporary home with a made-up term list, through CwF's own test module for that (`t/lib/CWFTest/PrivacyHome.pm` in the CwF checkout), so they never touch the owner's term list or verdicts.

### Step 1: Skeleton and refusals
- [x] Tests: each refusal of `run` step 1 on a small repository, and a second run after it works; `run` and `restore` with `GIT_DIR` and `GIT_OBJECT_DIRECTORY` naming a second repository, which stays untouched and is not the one checked; a setting injected through each configuration variable, which git started by the script does not see
- [x] `tools/scrub` runs its main routine only when started as a program, so the tests can load it. CwF's modules are loaded at run time, by `list` and `run` only
- [x] Every command first removes from its environment the variables that `git rev-parse --local-env-vars` prints, and stops if that prints nothing; then `GIT_CONFIG_GLOBAL`, `GIT_CONFIG_SYSTEM` and `GIT_EXTERNAL_DIFF`, which it does not print; then it turns replacement refs and grafts off. `tools/rehearse` does the same
- [x] Find the CwF checkout from `cwf_source` in `.cwf/version`: a local `file://` source, absolute or home-relative, as CwF's `source_form` defines them; refuse any other. Have its code check itself with `CWF::Privacy::verify_running`, as the scrub tool does. Refuse if the tool's usage text does not name both new options
- [x] Refusals of `run` step 1, the exchange test on two empty directories included, each with the three-line message and the exit codes of c-
- [x] Record of the start state, and its comparison

### Step 2: Swap and restore
- [x] Tests, with a made-up scrub result, so they do not wait for the CwF change:
  - every row of the restore table, run from the copied script with no CwF checkout in reach
  - a kill at each named point, for `run` and for `restore`: before and after exchange, refresh and block; between two files of the refresh; between write and rename; during the rebuild of a missing directory
  - an edited, a deleted and an untracked file, with and without `--discard-later-work`; a second restore changes nothing
  - the last check of `run` fails after the swap: without later work the original is back and the exit code is 1; with an edited file the exit code is 3, with the next command and the warning not to push
  - the exchange fails after pushes were blocked: the push address is as it was before the run, with and without a block from an earlier restore
  - after each, no file is left that was not there before
- [x] The exchange by system call on x86_64; refuse on other machine types
- [x] Changed-files list, refresh, marker, push block. Replacement files are written in the scrub directory and renamed into place
- [x] `restore` with its table, later-work check and `--discard-later-work`; core Perl and git only; copied to the scrub directory before the swap
- [x] The kill points are calls to one function that does nothing. The test replaces it, in a child process, with one that sends itself `SIGKILL`, and first checks that the child died of it. The script has no option or variable for this

### Step 3: Checks on the result
- [x] Tests (`tools/check-plants`): each plant of AC3, and one broken result per check: a lost commit, a changed date, a changed mode, a wrong id, an unlisted id, a changed run key, changed text, a changed binary file
- [x] Object walk through one `git cat-file --batch` per repository, driven by the tool's map. It follows `cat_file_batch` in the scrub tool, protections included; that one cannot be loaded, and `pinned_git` does not stream
- [x] Commits and tags, trees and snapshots, text, quoted ids, binary files, fixed ids, as listed in c-. Old and new text are compared first; only where they differ is the old text redacted
- [x] List of ref names, paths and identity lines, scanned in one go; scan of the install refs against the known-items list

### Step 4: The rest of `list`, `run` and `rehearse`
- [x] Tests, on small repositories with the made-up scrub result:
  - the choice of kept refs, with a stash and an unrelated branch left out; the tags of decision 2 moved
  - an incomplete answer from GitHub leaves no record (a local repository stands in for GitHub)
  - without a rehearsal marker, a run stops on a missing record, a record for another `main`, and a different map
  - a run stops on an unseen item, and on a ref or a file that changed during the run
  - `run` after `restore` works, and its result carries no push block
  - the push command names exact commits, and an unusual ref name is refused
- [x] `list`: GitHub's refs, known items, seen labels
- [x] Kept refs by the rule of b-; tags of decision 2 to `refs/local-tags/`
- [x] Additions of D6, proofs of `run` step 9, notes and push command. The update source is proved with `cwf-manage list-releases`, with `CWF_SOURCE` removed from its environment so that the recorded value is the one used
- [x] `tools/rehearse` as in c-. It refuses changed tracked files before it copies. On a branch other than `main` it moves `main` to that branch in the stand-in only, by fast-forward or not at all, checks `main` out there, and writes no record: this is how the task rehearses before the merge

### Step 5: Rehearsal on the real history
- [x] Stop here until the owner's points 1 to 3 are done
- [x] `tools/check-plants` once more, with the end-to-end case that uses the real tool. Before the CwF change that case is skipped with the reason; from here on a skip counts as a failure
- [x] `tools/scrub list`; stop for the owner's point 4
- [x] Commit f-, then `tools/rehearse`, outside Claude's sandbox with the owner's permission or run by the owner
- [x] Record times, counts by kind, tests passed, failed and skipped, and the differences between rehearsal and real run in f-. No private text, and no list of what the scrub replaced

### Step 6: Clean up
- [x] Delete the stand-in and every copy that holds real history; say what is left and where
- [x] Build, full Go tests and `cwf-manage validate` in the real repository: nothing there has changed except this task's files

## Code Changes
All files are new, so there is no "before". Three points that are easy to get wrong:
- Made-up private text in `tools/check-plants` is put together at run time from harmless pieces. Otherwise the committed test would itself be a finding.
- `fix_clear` takes the locations of the original repository, also when it judges the result. Each call starts a process, so results for names, paths and identity lines are remembered; file contents are not.
- A name from old history may hold any byte but NUL. Git is read with `-z`, and nothing is decoded.

## Test Coverage
**See e-testing-plan.md for complete test plan**

## Validation Criteria
**See e-testing-plan.md for validation criteria and test results**

## Scope Completion
**IMPORTANT**: Complete all planned implementation before marking task Finished.

The real run and the push are the owner's, after the merge; they are not deferred work of this task.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 38
**Blockers**: Step 5 waits for the owner's points 1 to 3

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All six steps are done. The scripts have about 2,500 lines, tests included, against 900 planned. The CwF change was ready first, so the made-up scrub result was not needed.

## Lessons Learned
Restore, refusals and their tests are most of the code. An estimate for a script that must not lose data should start from those, not from the main path.
