<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: implementation   Task: 38
     Window start: 850678dad0d928b7312ecce86b43075c655b7a07   Run key: d561071531bf-1797791099
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- step-back: no — two recovery paths lacked a test; reversal: none
- robustness-1: applied — minor; both cases are added to the Step 2 tests (Correct)

I read the current d-, c-, my round-1 report (its marker names the robustness lens) and this round's changeset, and checked the kept-refs rule in b-. I opened no scan report or term list, and ran no experiment.

**Round-1 findings: all four are resolved in the current text.**
- robustness-1: Step 5 now stops for points 1 to 3 only and then runs `scrub list`. It stops again for point 4, which includes adding terms and repeating the list. Point 5 starts with `scrub list`. The list made on the task branch also covers that branch's commits, because b- keeps every branch that shares `main`'s history. So the branch rehearsal does not stop on them as new.
- robustness-2: the kill is now a real `SIGKILL`, and the test checks that the child died of it. Kill points cover the gap between files, between write and rename, and the rebuild of a missing directory. Replacement files are written in the scrub directory, so a kill leaves nothing stray in the working directory. c- D1 says the same.
- robustness-3: Step 4 starts with tests for each case I named.
- robustness-4: the stand-in moves `main` by fast-forward or not at all and checks it out. Changed tracked files are refused before the copy, and f- is committed first.

**Other changes: sound for this lens.**
- Clearing git's location variables in every command is tested against a second repository.
- Refusing any machine type but x86_64 is simpler and loses nothing here.
- A skipped end-to-end test counts as a failure from Step 5 on.
- Redacting old text only where it differs from the new text drops no check: equal text needs none, and the scans judge the redaction.

## Findings

1. **The failure paths around the swap that are not kills have no test**
   - Where: the tests items of Step 2 and Step 4.
   - Problem: c- defines two automatic recoveries inside `run`:
     - If the confirmation after the swap fails (`run` step 13), the script restores by itself. If later work blocks that restore, it ends with exit code 3 and prints the exact next command.
     - If the run stops after blocking pushes but before the exchange, the push address is set back to what it was, and a block from an earlier restore stays (D5).

     The planned tests cover kills, `restore` started by hand, and stops on a missing record, a different map, an unseen item or a change during the run. None makes the confirmation fail, and none checks the push address after a stop. A successful rehearsal does not reach either path, so each would first run in the owner's hands, in the real run.
   - Fix: add two cases to the Step 2 tests, with the made-up scrub result:
     - The confirmation fails after the swap: once with no later work (the original is back, exit code 1), and once with an edited file (exit code 3, with the next command and the warning not to push).
     - The exchange itself fails after pushes were blocked: the push address is as it was before the run, both with and without a block from an earlier restore.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: All four earlier findings are resolved; one small gap remains: no test makes the confirmation after the swap fail, or stops the run between blocking pushes and the swap, so the automatic restore and the reset of the push address would first run in the owner's real run.
```