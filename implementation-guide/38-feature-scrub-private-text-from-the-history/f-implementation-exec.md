# Scrub private text from the history - Implementation Execution
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Execute the implementation following the plan in d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met (the CwF change is on CwF's `main`; the two term lines are in)
- [x] Execute implementation steps sequentially
- [x] Update "Step Results" for each step
- [x] Document any deviations from plan

## Step Results

### Steps 1 to 4: `tools/scrub`, `tools/rehearse`, `tools/check-plants`
- **Planned**: refusals, swap and restore, checks on the result, then the rest of `list`, `run` and `rehearse`; tests first, with a made-up scrub result until the CwF change exists.
- **Actual**: all three written. `prove tools/check-plants` passes: 15 top-level tests, nine groups side by side, about 30 seconds. `shellcheck` finds nothing in `tools/rehearse`. The private mount was tried on a made-up repository: files changed in the mount do not reach the original, the home directory is read-only, there is no network.
- **Deviations**:
  - The CwF change was there first, so every test uses the real scrub tool. The made-up scrub result and the skip of the end-to-end case were not needed.
  - The script runs git and other commands through one small function of its own, also in `list` and `run`, not through CwF's `capture_git` and `pinned_git`. `restore` needs that function anyway, and one is simpler than two.
  - Grafts are refused, not turned off: git prints a warning for each command when the graft file is redirected, and CwF's hooks read that output.
  - `run` also refuses without `stays-public`, a private note on what stays public. FR13 wants that text in the notes, and decision 5 keeps it out of this script.
  - `run` also refuses when the git name or address in use is on the term list, since the one added commit would carry it.
  - The case "a tool without the new options" is tested only through a checkout whose code does not match its hashes: CwF's own check stops first.
  - Size: about 2,200 lines, tests included, where d- expected 900. The script is 1,330 of them. Most of the difference is the restore, the refusals and their tests.
- **Found by the tests**: the scanner takes its term list from the login account, not from `HOME`, so the first test runs read the owner's list (read only, nothing printed). The tests now name a made-up list, and each plant must be found by its made-up label.

### Review round 1
- **Findings**: 28 from six reviewers: 27 fixed, one declined by the owner (generic). The important ones: private text left in identity lines or ref names after the push would have gone unnoticed; a full disk after the swap would have skipped the automatic restore; an input cut short by a full disk could have made a check pass; the rehearsal could have left its private copy behind without a word.
- **New in the script**: a command `scrub check <copy>` for the owner's check after the push, and a lock, so that two commands cannot run at once.
- **Tests**: still 15 top-level tests, now about 40 seconds, all passing. New cases: the check after the push with a planted identity line, a full disk after the swap, a second command at the same time, the mode of the git settings, a shallow file, a file in the place of `.git`, and later work that is a link or a directory.
- The rehearsal's before-and-after comparison was watched failing on a changed mode, a changed file, a failed `find` and a failed `git`.

### Review round 2
- **Findings**: 15 from six reviewers, all fixed. The important ones: a verdict that would have hidden a private text from the later scans; a signal during the rehearsal's clean-up could leave the private copy; `check` would have failed every time; `restore --discard-later-work` stopped half-way on a directory that had become a file or a link.
- The owner settled the first by leaving one old backup tag out (decision 9 in b-) and revoked the verdict.
- **Tests**: each new case fails on the old script, except the one with a link, which passed there too. An interrupted clean-up was tried on both versions of `rehearse`: the old one left the copy, the new one did not.

### Review round 3
- **Findings**: eight from five reviewers, none on privacy. Seven are accepted, one is declined (a simpler way to keep later work, which would lose file permissions). The two important ones concern `check`: it left out refs that a push can change, and its text said more about the published copies than decision 5 allows.
- This was the last round for this phase, so the fixes are made in g- and reviewed there.

### Step 5: Rehearsal on the real history
- **Owner's part**: the verdicts, the known-items list (223 items, answered "done") and the private note on what stays public (drafted by the agent, read and approved by the owner).
- **Result**: the full rehearsal passes, on commit `9e26184e` of this branch (after review round 2): scrub, checks, proofs, swap and restore, in 13 minutes 14 seconds. An earlier one passed on `d13faeaf`. d- expected about an hour.

  | Step | From minute |
  |---|---|
  | Comparing the known items | 0 |
  | Scrubbing | 5 |
  | Checks, additions, proofs, swap | 12 |

- **Counts**: the scrub tool replaced 69 identities and left 289 hex runs that name no object or not one of these. The result has 86 refs: 62 branches, 16 tags, six snapshots and two install refs.
- **Proofs on the result**: CwF's validation and list of releases; the build; all seven Go test packages, with an empty cache; a planted home path refused by the privacy check, an ordinary commit accepted; a new CwF task created. The restore brought back every ref, stash, reflog, file and mode.
- **Not covered**: this was a try before the merge, so it wrote no record. The owner rehearses again on `main`. That run and the real one differ from this one in `main`'s last commit, and the real one also in having network and a writable home.
- **Found by `list` and the rehearsal, and fixed**:
  1. `list` stopped on 20 findings in the CwF install refs. All were CwF's own example paths: in a bare copy the scanner takes every home path for the owner's. The copies are no longer bare. The same fault would have made `check` fail after the push.
  2. `run` stopped at once: CwF cannot resolve its scratch path while the parent directory is missing, as in the rehearsal's empty `/tmp` or after a reboot. The script now makes that directory.
  3. The scrub tool refused two of the eight Task 35 snapshots, saved part-way through a CwF update: most recorded hashes do not match their files. The owner left these two out (decision 8 in b-).
  4. The check on the result reported 167 ids as not updated. All were run keys, which CwF keeps on purpose; the check did not recognise them. The test had used a run key that names no commit, so it could not show this.
- **Deviation**: a fifth verdict was recorded, for an accidental log that only one old backup tag reaches. Review round 2 showed that it would also hide that text from the later scans. The owner then left the tag out (decision 9 in b-), so the verdict is not needed.

### Step 6: Clean up
- The rehearsal deleted its own copy. The agent deleted the copies and scan output it had made in the scratch directory while planning.
- Left, all outside the repository and for the owner only: the scrub directory, with the lists, the reports and the notes of the last rehearsal; and a bundle and patches of the first attempt at Task 35, in that task's own temporary directory, which hold unscrubbed history.
- In the real repository: the build, all Go tests and `cwf-manage validate` pass. Only this task's files, `BACKLOG.md` and `.privgrep-allow` have changed.

## Status
**Status**: Finished
**Next Action**: Testing, with the fixes of round 3
**Blockers**: None

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
The three scripts exist and the full rehearsal on a copy of the real history passes, restore included. The owner still has to rehearse on `main` after the merge, and then make the real run.

## Lessons Learned
The first rehearsals on real history found four faults that all the made-up tests had missed. Rehearse on real data as soon as the script runs at all.
