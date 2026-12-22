<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 38
     Window start: 7c2ac2b3257618f60efdfce79fc8d344b316cc1e   Run key: 012e46ae6509-1797788602
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; FR13 requires that pushing all tags cannot publish the deleted tags again, and no printed command pushes everything (Correct)
- robustness-2: applied — important; FR3 checks what is added after the tool's verification, and says object, not commit; the install refs were measured: no private text (Correct)
- robustness-3: applied — important; a failed check after the swap restores by itself, and the restore can be killed and run again and reports changed files (Correct)
- robustness-4: applied — minor; the owner was asked: one of the two addresses is private, which is decision 7 and a new constraint for the design (Correct)
- robustness-5: applied — minor; the push block stays after a restore until the owner removes it (Correct)
- robustness-6: applied — minor; decision 5 names FR13 (Correct)

I read the requirements plan, the task plan, this round's changeset and the cited-source history. I also read my previous report, whose marker names the robustness lens. I checked the plan against the shipped `cwf-history-scrub` (its header and the rewrite path), the ledger path code in `.cwf/lib/CWF/Privacy.pm`, and the repository's refs. I did not open any scan report, term list or ledger.

The nine earlier findings are addressed in the current text:
- FR8 covers every state the swap can leave.
- NFR5 compares the state again just before the swap.
- FR11 chooses one outcome for worktrees.
- AC3 plants leaks in every place FR3 promises to cover.

I also confirmed two points. The old Task 19 branch exists locally at the same commit as its remote-tracking ref, so the rewritten branch has a source to push from. The scrub tool does rewrite the snapshots, which are tree refs.

What remains are gaps in what is checked after the last change, and in what happens after the swap.

## Findings

1. **The scrubbed copies of the four deleted tags can be republished by accident**
   - Where: owner decision 2, FR9, FR13.
   - Problem:
     - The scrubbed `v0.13.18` to `v0.13.21` stay in the repository the owner pushes from. One `git push --tags` would put them back on GitHub under the same names with new ids, which is the checksum failure decision 2 avoids.
     - GitHub will no longer have those tags, so nothing would refuse the push.
     - FR9 blocks only the backup. The earlier rule that the printed commands "never push everything" was dropped in this round.
   - Fix: require the FR13 notes to warn against pushing all tags. Better, have the design keep these four out of a bulk push, for example under a local-only ref namespace or behind a push guard. Restore the "never push everything" wording.

   Grade: Correct, important

2. **FR3 does not say that its checks run on the final content**
   - Where: FR3, FR4, owner decision 4, and the install-refs row of "Kept refs".
   - Problem:
     - The scrub tool verifies its own output at the end of its rewrite. Two things can enter the result after that: the install refs, which must bypass the rewrite to stay unchanged, and the new commit for decision 4. As written, the checks could pass and neither would have been scanned.
     - It is also unclear what happens if the install refs do have a finding, because they may not be rewritten.
     - The check after the swap says "no commit from before the scrub", but the snapshots are tree refs. A leftover tree, file or tag object would pass a check that looks only at commits.
   - Fix: require the FR3 scan to run once on the result exactly as it will be swapped in, install refs and the decision 4 commit included. State the outcome for a finding in an install ref. Change "no commit" to "no object".

   Grade: Correct, important

3. **No outcome is defined for a failure after the swap, or for an interrupted restore**
   - Where: FR7, FR8, FR12.
   - Problem:
     - FR7 covers a failed check before the swap and a kill during it. FR3's leftover-object check and FR12's confirmation of the settings and hook run after the swap. The plan does not say whether a failure there rolls back, or leaves the new repository in place with a warning.
     - FR8 covers "any state the swap can leave", but not a restore that is itself killed part-way. "A second restore changes nothing" covers only a completed one.
     - The restore reports commits made since the swap, but not uncommitted or untracked changes. Those would be set aside without a word.
   - Fix: state the outcome of a failed check after the swap. Require the restore to be re-runnable after an interruption at any point, and test that in AC4. Have it report changed files as well as commits.

   Grade: Correct, important

4. **A private text in an identity line or a binary file leads to a stop with no way forward**
   - Where: FR2, FR3 last bullet, FR4, Constraints.
   - Problem: FR2 invites the owner to call an email address private. The scrub tool keeps author and committer lines byte for byte, and FR4 requires the same authors. If the owner lists such an address, every run stops and FR3 and FR4 cannot both hold. The previous wording settled this by treating identities as public unless listed, and it has been removed.
   - Fix: have the FR2 list mark which entries appear in identity lines or binary files, and say that calling one private reopens the scope. Get that answer before the design is settled. `main` has only two distinct identity addresses, so it is a short question.

   Grade: Correct, minor

5. **The way back also re-arms pushing of the unscrubbed history**
   - Where: FR9 ("the way back removes the block"), FR13.
   - Problem: after a restore, the working path holds the original history with pushing enabled and the privacy check off. If the owner has already pushed the scrubbed history, pushing an old branch or tag would publish the private text again. Nothing warns of this.
   - Fix: have the restore command say that the history is unscrubbed and must not be pushed, or keep the push block until the owner removes it on purpose. If the block stays, name it as an allowed difference in FR8.

   Grade: Correct, minor

6. **Decision 5 points to the wrong requirement**
   - Where: owner decision 5.
   - Problem: it says "the private notes of FR12", but FR12 is now the privacy check and the notes are in FR13. A later phase that follows the reference finds no notes requirement.
   - Fix: change it to FR13.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 6
security: 1,2,5
summary: Scrubbed copies of the four tags to be deleted could be republished by a bulk tag push, the clean-result scan is not required to run on the final content after later additions, and failures after the swap or during a restore have no defined outcome.
```