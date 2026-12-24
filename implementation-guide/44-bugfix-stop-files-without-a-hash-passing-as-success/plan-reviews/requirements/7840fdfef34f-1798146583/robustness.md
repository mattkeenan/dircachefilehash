<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 44
     Window start: 7840fdfef34fcda6004884e7d9a1d71637cdc2bd   Run key: 7840fdfef34f-1798146583
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; the rule stays, as dupes only ever knows the index; Trade-offs names the limit, the user story says "by their last known hashes", and NFR2 asks the help of dupes to say it (Correct)
- robustness-2: applied — minor; AC8 includes AC10 (Correct)
- step-back: no — one finding is about a limit that the core rule always had, the other two about missing tests; reversal: none

I checked the current plan against the comparison sinks, `unread.go`, `needsHash`, the hash requests of both ssh modes, `update` and `dupes`. This was a reading of the code; I ran nothing.

All three findings of round 2 are dealt with:
- **FR1a** limits an unhashed file to its own path, and AC1a tests both orders of hashing and comparison.
- **FR4 and AC5** keep the cause of a failed run in the error. The other stderr streams are explicitly out of scope and in the backlog.
- **The lost root** is limited to shell mode, with a sound reason: old entries stay.

The other new text also holds. FR8 fits how `covers` treats a listed directory (the entry itself goes, what is below stays). The new reason for the `cache.idx` rule in FR1 is right, as `dupes` reads cache over main. "To its end, was not killed" closes the partial-output case, where `HashFiles` now ignores the exit status when there is some stdout.

Two points are left. Neither changes the core rule.

## Findings

1. **`dupes` can still name a file whose content is known to have changed, and the plan does not say so**
   - Where: the first user story ("only files that are known to be the same"), against FR1, FR6 and AC1.
   - Wrong: AC1 has a file whose content changed and which is now unreadable, and keeps its old entry with the old hash. FR6 removes only entries without a hash. So:
     - `x` and `y` were both content A. `x` is rewritten as B, then made unreadable.
     - `update` warns, exits with 0 and keeps hash A for `x`.
     - `dupes` lists `x` and `y` as duplicates, with no warning, as it reads only the index. A user who then deletes `y` loses the only copy of A.
     - The comment on `runFindDuplicates` advises `dcfh update` first when the state on disk matters. Here that does not help, although the scan did see new metadata.
   - The rule itself is defensible: it is the one of Task 43, the old hash is wanted, and the format cannot mark such an entry. But the user story promises more than the requirements give, and NFR2 and AC13 ("up to date") do not make anyone write this down. I found no text on it in the present `dupes` help.
   - Do: keep FR1. Name this limit under Trade-offs, and word the user story to match (files whose last known hashes are the same). Let NFR2 and AC13 require that the `dupes` help says: a file that the last `update` warned about is listed by its old hash, so check it before deleting. If the owner wants the story as it is worded, that is a scope decision for them.

   Grade: Correct, important

2. **The exception for a file that disappears is not tested where its reason lies**
   - Where: AC10, against AC8 and the first exception under Trade-offs.
   - Wrong: the plan keeps a disappeared file because shell mode cannot tell it from an unreadable one. AC10 does not name a kind of repository, and AC8 extends only AC1 to AC3 and AC1a to ssh. A local test alone would pass AC10. The three sides find the missing file in different ways: ENOENT locally, a text from `Lstat` in `hashOne`, and a missing output line with exit code 1 in shell mode. The last must also not be taken for the lost root, which gives the same code and no output.
   - Do: add AC10 to the list in AC8. The runner that shell-mode tests inject can remove the file between the two requests.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: a changed file that became unreadable keeps its old hash, so the duplicates command can still pair it with the only remaining copy of the old content, which the user story denies and no help text is required to state; and the case of a file that disappears before hashing is not required to be tested over ssh, the reason for its rule
```