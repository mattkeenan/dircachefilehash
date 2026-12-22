<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 38
     Window start: 566483712d0bbe27bd60fcab2f3ff422a8f03999   Run key: c5ef1147025b-1797790964
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; as improvements-1, and point 5 starts with scrub list (Correct)
- robustness-2: applied — important; kills are real, the points inside the refresh and the rebuild are added, and replacement files are written in the scrub directory so none can be left behind (Correct)
- robustness-3: applied — important; Step 4 starts with tests for each case named (Correct)
- robustness-4: applied — minor; fast-forward only, main is checked out in the stand-in, changed files are refused before the copy, and f- is committed first (Correct)

I reviewed d-, the late fixes to c-, b-, my design report (its marker names the robustness lens), and the parts of `.cwf/scripts/command-helpers/cwf-history-scrub` and `.cwf/lib/CWF/Privacy.pm` that the plan relies on. I opened no scan report or term list. I ran no experiment, so the findings come from reading the plan and code.

**Fixes to c-**: sound for this lens.
- The changed-files list includes the added settings commit, and step 13 requires that git shows no changed tracked file.
- The list still works when the scrubbed `.git` is gone.
- Building a missing directory aside and renaming it leaves only states the restore table covers.
- `--discard-later-work` now says what happens to each edited file.

**Sound in d-**:
- The integrity check matches how the scrub tool calls `verify_running`.
- Results of `fix_clear` are remembered per distinct text, which fits its process per call.
- Unknown machine types are refused.
- Git is read NUL-separated, without decoding.

## Findings

1. **Step 5 waits for an answer that only Step 5 can produce**
   - Where: "What the owner does", points 4 and 5, and the first item of Step 5.
   - Problem:
     - Step 5 begins with "Stop here until the owner's points 1 to 4 are done". Point 4 happens during Step 5 and needs the list that `scrub list` writes. No item in Step 5 runs `scrub list`, so as written the step cannot proceed.
     - Point 4 ends at "say which items are private". FR2 also needs the owner to add those items to the term list, and a repeat of `scrub list` to show each one is now seen. AC1 depends on that.
     - After the merge, `main` also holds the later phase files and review reports. One new address or host in them stops the run at its step 4. Point 5 does not include `scrub list`, so the owner meets this as an unexpected stop.
   - Fix:
     - Stop for points 1 to 3 only. Then run `scrub list`, let the owner answer and add terms, repeat until the list is right, then rehearse.
     - Start point 5 with `tools/scrub list` and a look at what is new.

   Grade: Correct, important

2. **The kill tests do not behave like a kill, and miss the middle of the refresh**
   - Where: Step 2, the tests item and the kill-points item.
   - Problem:
     - The test replaces the marking function with one that exits. Perl's `exit` flushes open files, runs `END` blocks and removes temporary files. A real kill does none of that, so an unflushed changed-files list or a missed cleanup would pass the test.
     - Kill points are only "before and after each of exchange, refresh and block". The refresh is a loop over files, and each file is written beside the old one and then renamed. A kill between two files, or between write and rename, is the case D1 of c- is designed for, and it is not tested. The same goes for a kill while restore rebuilds a missing directory.
     - A kill between write and rename leaves a stray untracked file in the working directory. After a killed restore it can hold unscrubbed text. Neither c- nor d- says who removes it, and FR8 and FR10 require the untracked files to be the same as before.
   - Fix:
     - Have the test function send `SIGKILL` to its own process.
     - Add kill points between two files, between write and rename, and during the rebuild.
     - Give the temporary file a fixed, recognisable name derived from the changed-files list. The next refresh or restore then removes it, and the test checks that none is left.

   Grade: Correct, important

3. **Step 4 has no tests, and the checks that only the real run makes are never exercised**
   - Where: Step 4, and the branch rule for `tools/rehearse`.
   - Problem:
     - Steps 1 to 3 each list tests. Step 4 lists none, though it builds the choice of refs, the record of GitHub's refs, the push command and the proofs.
     - The rehearsal before the merge writes no record, and a rehearsal skips the two record checks by design. So writing the record, refusing without one for this `main`, and stopping when the map differs would first run in the owner's hands after the merge. The map check is the one guard that makes the rehearsal binding.
     - AC5 also needs the stop for an unseen item, and a second run after a restore. The stop for a change made during the run (NFR5) is a refusal too. All of these come after `run` step 1, so Step 1's "each refusal" does not cover them.
   - Fix: add a tests item to Step 4, on small repositories with the made-up scrub result, covering:
     - the choice of kept refs, a left-out stash and an unrelated branch included
     - an incomplete answer from GitHub leaves no record
     - a missing record, a record for another `main`, and a differing map each stop a run that has no rehearsal marker
     - an unseen item, and a ref or file changed during the run, each stop it
     - `run` after `restore` works, and its result carries no push block
     - the push command names exact commits and refuses an unusual ref name

   Grade: Correct, important

4. **The rehearsal on a task branch must also check out `main`**
   - Where: Step 4, last item.
   - Problem:
     - The stand-in is a full copy, so its `HEAD` is the task branch. Moving only `main` forward leaves it there, and `run` step 1 refuses because `main` is not checked out.
     - Nothing says what happens if `main` has moved and cannot be fast-forwarded to the branch. Forcing it would rehearse a history the real run will not have.
     - `run` also refuses when tracked files have changed, and f- is likely to be open for edits during Step 5.
   - Fix: say that the stand-in moves `main` by fast-forward only, otherwise stops, and then points `HEAD` at `main`. Check for changed tracked files before the copy is made, and commit f- first.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 4
summary: The rehearsal step waits for an owner answer that needs a list no step produces; the kill tests use a clean exit and skip the middle of the file refresh, where a stray unscrubbed file could stay; the ref choice, rehearsal record and id-map comparison have no tests and would first run in the owner's hands; the branch rehearsal never checks out main, so it would be refused.
```