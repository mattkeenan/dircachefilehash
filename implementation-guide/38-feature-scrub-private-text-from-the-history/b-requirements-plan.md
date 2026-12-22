# Scrub private text from the history - Requirements
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Scrub private text from the history.

## Standing Requirements
<!-- These come first, in every task, and outrank this task's own requirements.
     Don't reword, reorder or delete them; your own go below, from FR1. A task
     may state different weighting factors, with a reason, in its own
     requirements; it does not edit this block.
     They belong to the project. To change them everywhere, edit
     .cwf/docs/conventions/standing-requirements.md, which also says how to
     apply them (existing code, goal ownership, security). Changing them here
     is reported at review as a difference from that file.
     They are the standard the work is judged against, not steps to carry out. -->
Four objectives, in order. Each is roughly 3–30× less important than the one
before; the factors cannot be measured, so treat them as fudge factors and salt
to taste. A decision says which objectives it trades against which, and roughly
by how much.
**Useful** — Is it worth having at all? Ask it of what exists, not only of what is added.
**Correct** — Does it work and give the right result? Security is part of this.
**Simple** — Is it simple to understand, and simple to use?
**Efficient** — Least code, least maintenance, least run time.

## Trade-offs
- Correct over Efficient, at the top of the usual range (about 30×): the script runs once, and a leak or lost history is hard to undo. Full scans and a full rehearsal are worth their minutes.
- Simple over completeness of scope: the older, separate history stays in the backup instead of being scrubbed.

## Owner Decisions
Made by the owner on 2026-12-20:
1. The commits already on GitHub are rewritten too. The owner force-pushes `main` and the old Task 19 branch.
2. Some published tags are deleted on GitHub, not moved. The scrubbed copies stay local. The private notes name them and give the reason.
3. Only `main`'s history stays in use. Older branches, tags and stashes live only in the backup.
4. The script switches on the commit-time privacy check, with the same two settings as the CwF project: `privacy.scanner` is `cwf` and `privacy.required` is `true`.
5. The plans and later documents of this task say that some published copies cannot be changed by a push, but not which. The private notes of FR13 name them. Saved review reports are kept unedited.
6. Of the five ambiguous texts, four are generic and stay: three example paths in CwF's code comments and one chance match in a checksum. One is private and is replaced.
7. One private detail in identity lines is replaced by its public equivalent. The private notes say which. CwF's scrub tool gets two options, one for this and one that limits the run to the kept refs. The owner makes them in the CwF project; this task writes the specification (in c-).

Made on 2026-12-22, during the rehearsal:

8. Two of the eight Task 35 snapshots live only in the backup. They were saved part-way through a CwF update, so most of their recorded hashes do not match their files, and CwF's scrub tool refuses to change such a file.
9. One old backup tag, `backup/main-pre-logtxt-scrub`, lives only in the backup. It alone still reaches `log.txt`, a debugging log committed by accident, and scrubbing that file would have needed a verdict that hides private text from the later scans.

## Terms
- **Identity line**: the author, committer or tagger line of a commit or tag.
- **Private text**: the owner's listed terms, the owner's home and repository paths in any spelling, the agent's scratch paths, and anything the owner calls private under FR1 or FR2, except an occurrence the owner has judged generic. It does not depend on whether a tool finds it.
- **Kept refs**, by rule:

  | Refs | What happens |
  |---|---|
  | Branches and tags that share `main`'s history | scrubbed and kept; one old backup tag backup only (decision 9) |
  | The six `v0.6.x` tags that are on GitHub | kept; measured: the scrub has nothing to change in them, so their ids must not change |
  | The Task 35 snapshots, which the owner asked to keep | six scrubbed and kept; two backup only (decision 8) |
  | The two CwF install refs | carried over unchanged: they name CwF's own public commits, which CwF compares by id. Measured: no private text, only example texts that CwF's project has published |
  | Other branches and tags, stashes, remote-tracking refs, review-round refs, reflogs | backup only |

- **Backup**: the original's refs, stashes, reflogs and objects, unchanged apart from the push block of FR9.

## Functional Requirements
### Core Features
- **FR1 — Verdicts**: each distinct text that the scanner calls ambiguous is put to the owner once, with where it occurs. A generic text stays and its verdict is recorded; a private one is replaced. Decision 6 settles the five known ones.
  - Check: the scrub honours every verdict in the rehearsal and in the real run, with CwF's check of who made the verdict in force both times.
- **FR2 — Blind spots**: the owner gets a list of the distinct email addresses, host names, account names and credential-shaped texts (private keys, access tokens, passwords in addresses or settings) in the kept refs, marked where one occurs in an identity line or a binary file, and answers it.
  - The owner adds each private item to the term list. Check: a scan of the unscrubbed refs, with the lists of FR3, then reports each of them.
  - The real run compares the list again. An item not seen in the rehearsal stops it.
  - A real credential that was ever published must be revoked as well; the scrub does not make it safe.
- **FR3 — Clean result**: no private text is reachable in the repository that the owner will push from: not in a file, file name, message, identity line or ref name.
  - Check: the scrub tool's own verification passes, and the same scanner finds nothing in a list of every ref name, file path and identity line. The tool's scan reads every file, binary ones included, but not those three.
  - Check: whatever is added after that verification is checked too. The commit of decision 4 is scanned; the install refs and the six `v0.6.x` tags must have the same ids as before. They are scanned again after the FR2 answers, and private text in them stops the run and goes to the owner.
  - Check: after the swap, the repository holds no object that the scrub replaced, whether a ref, reflog, stash, shared object store or nothing leads to it.
  - A finding the tool cannot fix stops the run and goes to the owner.
- **FR4 — Nothing else changes**: every kept ref has the same commits in the same order, with the same names and dates in identity lines, and the same file modes. File contents, file names, messages and ref names differ only where private text or a commit id was replaced, identity lines only as decision 7 says, and file contents also where a checksum covering such a change was recomputed.
  - Check: a comparison of every commit, tag and snapshot with its original, over all these fields.
  - The one exception is a single new commit on `main` for decision 4, made after this comparison.
- **FR5 — Commit ids still work**: a commit id quoted in a message or document names the matching rewritten commit. Ids that cannot be matched are listed for the owner.
  - Check: every id in the original text that names exactly one kept object is, at the same place in the result, the id of that object's rewritten version, or is on the list. CwF's review run keys and digest fields are exempt: the tool keeps run keys on purpose, and recomputes digests where needed. The real run must produce the same ids as the rehearsal, or it stops.
- **FR6 — The project still works**: on the scrubbed `main`, the build, the full tests and CwF's validation pass, a new CwF task can be created, and CwF can still find its update source.
- **FR7 — One command**: one command scrubs and checks, and only if every check passes puts the result in place at the same path.
  - Check: after a failed check before the swap, the repository is untouched. After a kill at any point in the swap, FR8 restores it.
  - If a check fails after the swap, the command restores the original by itself and says so.
- **FR8 — Way back**: one command, kept outside the repository, restores the original from any state the swap can leave, the repository's path or `.git` missing included. It can be killed at any point and run again.
  - Check: every ref, stash, reflog, tracked and untracked file equals the original, and a second restore changes nothing.
  - The scrubbed copy is set aside, not deleted. The command reports commits and changed files made since the swap, and stops unless told to go on.
- **FR9 — Old history cannot be pushed by accident**: pushing the unscrubbed history is blocked from the swap on. The block stays after a restore; the restore says why, and how the owner removes it. The scrubbed result never carries it, also when the script runs again after a restore.
- **FR10 — Local state survives**: untracked and ignored files, the git remote, local git settings and hooks are the same after the swap, apart from decision 4 and FR13's guard.
- **FR11 — Extra worktrees**: their files are left alone, but they stop being linked to the repository. The script names them before it starts. A restore links them again.
- **FR12 — Privacy check on**: in a throwaway clone of the result, a commit that adds a made-up home path is refused and an ordinary commit succeeds. This is proved before the swap. In the real repository the script only confirms that the settings and the hook are active. The backlog entry "Enable the privacy gate" is closed by this task.
- **FR13 — Push is the owner's**: the script never writes to GitHub. Only its `list` command reads from it, once, to record which refs it has. Pushing all tags at once cannot publish the tags of decision 2 again. The script writes private notes, outside the repository, which hold:
  - the exact push commands; each names its ref and the commit expected on GitHub, so a push refuses if GitHub has moved, and none pushes everything
  - a warning not to fetch or pull before the push, because that brings the old history back
  - what stays public afterwards, where, and what can be done about it
  - a check to run after the push: scan a fresh clone of GitHub, apart from what a private list names
  - which files to delete and when

### User Stories
- **As** the owner **I want** to rehearse the scrub on a copy **so that** the real run holds no surprises.
- **As** the owner **I want** to know the history is clean **so that** I can push to a public repository again.

## Non-Functional Requirements
### Performance (NFR1)
- No limit: it runs once. The notes state the time measured in the rehearsal. Baseline: one scan of the kept refs takes 5 min 13 s.

### Usability (NFR2)
- The owner types one short command to run and one to go back. Each stop says what failed, what state the repository is in and what to do next.

### Maintainability (NFR3)
- The script runs once, so it calls the tools CwF ships and adds only what they lack. It is not added to the product or its build.

### Security (NFR4)
- Nothing this task commits or prints holds private text. Findings are described by kind, place and scanner id, within decision 5.
- The backup, rehearsal copies, stopped copies, scan reports, the scrub's report and id map, the private notes and the FR2 list are readable by the owner only and stay outside the repository's files.
- The owner's terms and verdict ledger are read only by CwF's own tools. They are never printed, copied or passed as arguments, and no verdict check is weakened to make a rehearsal pass.

### Reliability (NFR5)
- The original's refs, stashes and objects are never modified, and an interruption at any point leaves them recoverable.
- The script refuses to start if tracked files have uncommitted changes, a git operation is in progress, or `main` is not checked out.
- Just before the swap it compares refs, `HEAD` and working files with the state it started from, and stops if anything changed.
- A second run after a stopped one works without manual cleaning, or names what to remove.

## Constraints
- The real run, the verdicts, every push, any waiver and any change to the term list or the other privacy trust files are the owner's acts.
- The rehearsal uses copies only. It never writes to the original or to GitHub.
- Today the scrub tool takes every ref of the repository, so the real run also waits for the option that limits it. The tool treats that repository's path as private. Verdicts count only in the repository path where the owner made them, and only with CwF's sandbox settings in place.
- The scrub tool keeps identity lines as they are today, so the real run waits for the new option of decision 7. It must be in the tool: the change alters commit ids that documents quote, and only the tool updates them and CwF's record checksums together. The tool can run from the CwF checkout, so this repository needs no CwF upgrade.
- The scrub tool does not change binary files. Measured on the kept refs: six binary files, none with a finding.
- CwF's review seals name commit ids, so a scrub can break them; the owner waives once if CwF asks.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No: one procedure
- [x] **Risk**: Are there high-risk components that need isolation? Yes; the copies isolate them
- [ ] **Independence**: Can parts be worked on separately? No

## Acceptance Criteria
- [x] AC1: the owner has given every FR1 verdict and answered the FR2 list, and the scan of the unscrubbed refs reports every private item
- [x] AC2: FR3 to FR6 and FR12 hold on a rehearsal result made from the original by the owner's script
- [x] AC3: the FR3 checks fail for private text planted in a file, a binary file, a file name, a second name of the same file content, a commit message, a tag message, an identity line and a ref name
- [x] AC4: the script, run from start to finish on a stand-in for the working repository, meets FR7, FR9, FR10, FR11 and FR13, and the restore meets FR8, also after being killed part-way. Every file NFR4 lists is owner-only and outside the repository's files. Any difference between the rehearsed and the real run is listed
- [x] AC5: each refusal of NFR5 and the FR2 stop for an unseen item is triggered once, its message meets NFR2, and a second run works after a stop and after a restore
- [x] AC6: a scan of this task's own files and messages finds no private text, and its plans and later documents keep to decision 5

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 38
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
AC1 to AC6 are met; g- names the case for each. Decisions 8 and 9 were added during f-, after the rehearsals met refs that could not or should not be scrubbed.

## Lessons Learned
A verdict that calls a text generic also hides it from every later scan. Leaving a ref out is safer than accepting what it holds.
