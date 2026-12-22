# Scrub private text from the history - Design
**Task**: 38 (feature)

## Task Reference
- **Tracker ID**: internal-38
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/38-scrub-private-text-from-the-history
- **Template Version**: 2.2

## Goal
Define architecture and design decisions for Scrub private text from the history.

## Architecture Preferences
Composition over inheritance. Interfaces over singletons. Explicit over implicit.

## Key Decisions
### Existing code (from a-)
- Go code: stays, untouched.
- `BACKLOG.md`, `CHANGELOG.md`: change through `backlog-manager` only; the entry "Enable the privacy gate" is retired.
- CwF's shipped tools in this repository: stay, untouched. The scrub tool with the new options runs from the CwF checkout (see [The CwF change](#the-cwf-change-specification)).

### Architecture Choice
- **Decision**: one Perl script in this task's `tools/` directory drives CwF's scrub tool, checks the result and swaps it in. Everything it writes goes to one owner-only directory beside the repository, called the **scrub directory** below.
- **Rationale**: the scrub tool already rewrites, updates quoted ids, recomputes CwF's checksums and verifies. Measured on a published version of this repository: 293 commits in under 4 minutes, verified clean. What is missing is the choice of refs, identity lines, the swap and the checks around it.
- **Trade-offs**: Correct over Efficient: the script checks the tool's result again, in its own way. Simple over Efficient: one script with a few commands, no configuration file.

### D1. Swap only `.git`, in one atomic step
- The scrubbed `.git` and the current one trade places with a single exchange operation of the file system (`renameat2` with the exchange flag). `mv` here is too old to offer it, so the script makes the system call.
- There is never a moment without a `.git`, so a kill leaves either the old or the new one. Untracked and ignored files never move.
- After the exchange the tracked files are refreshed. Before the exchange the script writes a **changed-files list** to the scrub directory: every file that differs between the original `main` and the final scrubbed `main`, the commit of D6 included, with both contents' ids and modes. The refresh touches only these files, and each only while it still holds exactly the other version. It replaces a file by writing the new one in the scrub directory and renaming it into place, so nothing temporary is ever in the working directory. So it never overwrites an edit, a kill cannot leave half a file, and it can be repeated safely. A run whose scrub would rename a tracked file on `main` stops.
- A marker file inside the scrubbed `.git` says which one is in place.
- Trade-off: Simple and Correct over portability. It works on Linux with a file system that supports the exchange. The script tests this on two empty directories before it starts and refuses if it fails.
- Rejected: renaming the whole directory, which would have to carry over 27 ignored entries; and two renames, which leave a gap.

### D2. The term list holds every private value
- A line in the owner's term list can carry a label that replaces the term. The private path gets a neutral label. The private identity detail gets its public equivalent as the label.
- So the script needs no private value, no configuration file and no argument that holds one, and never reads the list itself.
- Trade-off: Simple and Correct. The cost is that the owner must add two lines before the rehearsal.
- Rejected: the tool's extra-location argument and a separate file of replacements. Each is a second home for private values.

### D3. Two new options in CwF's scrub tool
- The owner makes the change in the CwF project; the specification is below. The tool copies every ref it finds, and CwF's git wrapper drops git settings from the environment on purpose, so refs cannot be hidden from it without a change.
- The tool then reads the real repository at its real path, so the owner's verdicts count and no check is weakened.
- Trade-off: Simple and Correct over Efficient: the real run waits for the CwF change.
- Rejected: a reduced copy shown at the real path through a private mount in the real run, which adds moving parts to the one run that matters; and an altered copy of the tool, which would have to get past its own integrity check.

### D4. Rehearse at the real path, then require the same result
- A stand-in for the parent directory, holding a full copy of the working directory, a scrub directory and the CwF checkout (read-only), is shown at the real path inside a private mount (`bwrap`). It is one mount, because the exchange does not work across two. The rest of the home directory is read-only and the network is off.
- The owner's exact command then runs unchanged, with the same paths and the same verdicts. Verdicts need the ignored local Claude settings, so the stand-in is a full copy and not the fresh clone that a- first named: a clone's verdicts are refused.
- `tools/rehearse` runs `scrub run` and then `scrub restore` on the stand-in and checks that the original is back. Only if all of it passes does it write one record into the real scrub directory: the commit `main` was on and the tool's map from old to new ids.
- The real run refuses without a record for the same `main`, and stops if its own map differs. So what the rehearsal showed holds for the real run, and no list of results has to be carried over.
- A marker file that only `tools/rehearse` puts into the stand-in's scrub directory tells the script that it is a rehearsal. Without the marker the run is real and the two checks above apply.
- The owner therefore rehearses once more after the merge, since `main` has moved. It is one command.
- Differences from the real run: the mount, the read-only home, no network, the two checks of the rehearsal's record, and dates in the one commit that is added after the scrub. The build cache goes to the scrub directory in both.
- Trade-off: Correct over Efficient: one more rehearsal, about an hour, in exchange for a real run without surprises.

### D5. Published tags and pushes
- `scrub list` asks GitHub once, read-only, which refs it has, and records them if the answer holds the published `main`; otherwise it stops and writes no record. The record decides which local tags move and what the push expects.
- The tags of decision 2 of b- move to `refs/local-tags/`, which `git push --tags` does not send. Other tags stay, because the build takes its version from the nearest one.
- The script writes one ready push command to a file in the scrub directory; it is too long to paste. It is a single all-or-nothing `git push` that names, for each ref, the exact checked commit to send and the commit GitHub is expected to have. The notes say to run it with `--dry-run` first.
- It pushes only the two published branches and the tag deletions. Task branches, with the earlier drafts of this task's plans, stay local.
- After a restore the command cannot send unscrubbed history: the commits it names are not in the original.
- The original's push address is blocked just before the exchange, and set back to what it was if the run stops before it, so a block from an earlier restore stays. The result never carries the block.
- Trade-off: Simple over convenience: no program guides the push, and `git tag` no longer shows the moved tags.

### D6. What is added after the scrub
In this order, on the scrubbed copy, before the swap:
1. The two CwF install refs are fetched from the original, without tags. Their ids must not change.
2. The local git settings and the exclude file are copied, without any push block.
3. One commit on `main` switches the privacy check on. It is made with the hooks active, so it also shows that an ordinary commit passes.

## System Design
### Component Overview
- **`tools/scrub`** (Perl): the commands `list`, `run`, `check` and `restore`. All but `restore` load CwF's library from the CwF checkout, the same copy as the tools they call: `fix_clear` for CwF's redaction, with `locations` of the original repository and `scanner_probe` as the scrub tool calls it, `scan` for the scans, `verify_running` for the checkout's own hashes, and a few small ones for settings, quoting and the scratch directory. Git and file writes go through the script's own small functions, because `restore` needs them without CwF. The three stop unless the scanner is `configured`. `restore` needs core Perl and git only, because it may run from its copy with no repository in place.
- **Scrub directory**: `<repository>-scrub`, beside the repository, mode 0700. It holds the known-items list, the record of GitHub's refs, the rehearsal's record, the result or the backup `.git`, the reports, the list of refs that `check` leaves out, a copy of the script for `restore`, the push command and the private notes.
- **`cwf-history-scrub`** (CwF checkout): the rewrite and its own verification.
- **`cwf-privgrep`** (CwF checkout): the scans of histories, and of one file that lists ref names, paths and identity lines.
- **`tools/rehearse`** (shell): builds the stand-in in an owner-only directory beside the repository, with the known-items list and the record of GitHub's refs copied in; runs the rehearsal in the private mount; writes the record; copies the reports back, also after a failure; and deletes the stand-in. The directory has one fixed name and a marker: the next rehearsal removes a marked leftover and refuses any other, and the notes list it among the things to delete.
- **`tools/check-plants`** (Perl test): loads `tools/scrub` as a library, plants made-up private text in scratch repositories and shows that the check functions catch it.

### Data Flow
`scrub list`:
1. Record GitHub's refs.
2. Write the known-items list: each distinct address, host, account and credential-shaped text in the kept refs, how often it occurs, and whether in an identity line or a binary file; and each ambiguous scanner finding in the install refs.
3. Scan the kept refs, as they are before the scrub, with the owner's terms, and report which labels were seen. This shows that newly added terms work; a label the owner expects and does not see means the term is wrong.

The owner reads the list, adds private items to the term list, and runs it again until it is right.

`scrub run`:
1. **Refuse** if: tracked files changed, a git operation is in progress, `main` is not checked out, the tool lacks the new options, the exchange does not work, there is no known-items list or record of GitHub's refs, or the scrub directory holds a backup or a finished result. In a real run also if there is no rehearsal of this `main`. A leftover from a stopped run is removed only if it carries the script's own marker.
2. **Record** the start state: every ref, reflog tip, stash, `HEAD`, and name, size and time of each working file.
3. **Choose** the kept refs by the rule of b- and print kept and left-out counts by kind. Name the extra worktrees.
4. **Compare** the known-items list with a fresh one. A new item stops the run.
5. **Scrub** into the scrub directory with the tool, which then verifies its result. In a real run the map must equal the rehearsal's.
6. **Check** the result against the original (next section).
7. **Add** what D6 lists and move the tags of D5.
8. **Scan the final state**: every ref name, path and identity line; the content of the install refs, where only items on the known-items list may occur; and the added commit.
9. **Prove** it works: build, full tests and CwF's validation in the result's own working files, and CwF's update source resolves. Then, in a throwaway clone with the hooks active: a commit with a made-up home path is refused, an ordinary one succeeds, and a new CwF task can be created.
10. **Write** the changed-files list, the notes and the push command.
11. **Compare** the start state again and stop if anything changed. Block pushes from the original.
12. **Swap** (D1) and refresh the tracked files.
13. **Confirm**: no replaced object is left, the hooks and settings are active, git shows no changed tracked file, and every file outside the changed-files list is as before. If this fails, restore. Print where the notes are.

Steps 5, 6 and 8 scan independent parts; they run side by side where that shortens the run, with at most one process per two cores.

`scrub check <copy>` scans a fresh bare copy of GitHub after the push: contents, messages, names, paths and identity lines. It scans every ref, apart from those that a private list in the scrub directory names in full, and says how many it left out.

`scrub restore` acts on what it finds, can be killed and run again, and always ends with the refresh of D1 and the push block:

| Found | Action |
|---|---|
| Scrubbed `.git` in place | exchange back |
| Original `.git` in place | nothing to exchange: finish the refresh and the block. Files with later edits are left alone, so a second restore changes nothing |
| No `.git` | move the backup into place |
| No repository directory | write the files of `main` into a new directory inside the scrub directory, rename it into place, then go on as for no `.git`; say that untracked files are not part of the backup |
| No backup found | stop and say what was found |

- Before an exchange back it looks for later work: commits since the swap, and tracked files that match neither the original nor the scrubbed version. If there is any, it names them and stops. With `--discard-later-work` it goes on: the commits stay in the scrubbed `.git`, and each edited file is copied to the scrub directory and then replaced by the original version. A file or link that stands where a tracked directory belongs is moved there too. This holds in every row of the table. A refresh that was cut short leaves only whole files of either version, so it is not taken for later work. The automatic restore in step 13 follows the same rule.
- It compares files with the changed-files list, so it also works when the scrubbed `.git` is gone. At the end it names every tracked file that still differs from the original.
- It does not need git's index, so a lock left by a killed git command does not stop it. If it finds one it names it.
- The scrubbed `.git` is kept under a dated name that `run` ignores, so a second run works. No message ever suggests removing the whole scrub directory.
- It says that pushes are blocked, why, and how to remove the block.

### Checks on the result
The tool writes a map from each old object to its new one. The checks use it:
- **Commits and tags**: the same number, parents and order. Each identity line equals the old one after CwF's own redaction, with the date unchanged. Messages compared as text.
- **Trees and snapshots**: the same entries, modes and order, names compared as text.
- **Text**: where the id is unchanged, the content is too, and only its quoted ids are checked. Otherwise the old and new text are cut at every hex run and compared; where a piece between differs, it must be equal after CwF's redaction of the old text.
- **Quoted ids**, judged among the kept objects:
  - A hex run that names exactly one old object of any type must be the id of its new version, cut to the same length or longer, or be on the tool's list of ids it left alone.
  - CwF's review run keys must be unchanged.
  - A digest in a CwF record or in the install's checksum list may change only where the tool's `verify` confirms it.
  - Every other hex run must be unchanged.
- **Binary files**: unchanged.
- **Fixed ids**: the install refs and the `v0.6.x` tags have their old ids.
- **After the swap**: no old object that has a new version exists in the repository, unless an install ref reaches it.

What this adds to the tool's own `verify`: it finds lost content, wrong ids and changed metadata. It does not judge the redaction itself, which it shares with the tool; the scans do that. The scan of identity lines repeats one in `verify` on purpose, because it also covers the commit added later.

## Interface Design
### Commands
- `tools/scrub list | run | check <copy> | restore [--discard-later-work]`. No other options.
- One command at a time: each holds a lock on the scrub directory's marker, as does `tools/rehearse`.
- Exit codes: 0 done; 1 stopped, the original is in place; 2 wrong use; 3 needs attention: the scrubbed `.git` is in place unconfirmed, or a restore failed. The message for 3 gives the exact next command and says not to push. From `check`, 3 means that GitHub holds private text, or text without a verdict.
- Every stop prints three lines: what failed, the state of the repository, what to do next. It names kinds, places and scanner ids, never the text.
- `tools/rehearse [<command>...]`: rehearses run and restore; with a command, runs that in the private mount instead and writes no record. The tests use the second form.
- After a kill the owner runs `restore`. A result that step 13 has not confirmed counts as unconfirmed; the notes say not to push it.

### The CwF change (specification)
For `cwf-history-scrub rewrite` in the CwF project:
1. **`--refs-from=FILE`**: full ref names, one per line. After the clone, every other ref is deleted from the copy and what only they reach is pruned, before anything is scanned or read. `HEAD`'s branch must be listed. A name that does not exist, a malformed line or an empty file stops the run. Without the option nothing changes.
2. **`--identities`**: each author, committer and tagger line gets the same term replacement as text; dates are untouched. The result must still be a well-formed identity, or the run stops. The report lists the changed objects as `identity`. `verify` scans identity lines when the report says the option was used. Without the option they stay byte for byte as now.
3. Both leave the origin untouched, and neither takes private text as an argument.
4. Tests: kept and dropped refs, a dropped ref's finding not reported, a missing name, a term replaced in each kind of line, a quoted id of a commit changed only by its identity line, and unchanged behaviour without the options.

## Constraints
- A full run is expected to take up to an hour: one tool run over about three times the measured history, a check of every changed text that costs about as much again, and the scans. Each distinct name, path and identity line is redacted once and remembered. The time is measured in the rehearsal.
- The private mount does not work inside Claude's sandbox. The rehearsal runs outside it, with the owner's permission, or is run by the owner.
- Commands get file names and ref names as separate arguments or NUL-separated input, never through a shell string. The push command file is the one exception: the script refuses to write a ref name that holds anything but letters, digits, `.`, `_`, `/` and `-`.
- Git runs with replacement refs and grafts off. Every command first drops the variables that point git at another repository or inject settings.
- Text from old history is data: it is compared and counted, never run or used as a path.
- Copies that hold private text live in owner-only directories beside the repository, never in the shared scratch directory, and the rehearsal's are deleted at its end. Scratch holds only made-up private text.

## Decomposition Check
Review these signals to determine if this task should be broken into subtasks:
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No: one procedure
- [x] **Risk**: Are there high-risk components that need isolation? Yes; the private mount isolates them
- [ ] **Independence**: Can parts be worked on separately? The CwF change can, and is made in the CwF project

## Validation
- [x] Term labels replace the private path and the identity detail (scratch term list)
- [x] The private mount shows a full copy at the real path; inside it the exchange, the build, the full tests and trusted verdicts all work
- [x] Verdicts are refused in a plain clone
- [x] The scanner reads a list of names and identity lines
- [x] Refs cannot be hidden from the tool by git settings, so the first option is needed
- [x] The tool scrubs and verifies a published version of this repository
- [x] The CwF change is released or on CwF's `main`

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 38
**Blockers**: The full rehearsal and the real run wait for the CwF change

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
Built as designed. f- added a command, `scrub check`, for the copy of GitHub after the push, and a lock against two commands at once. A run takes 15 to 30 minutes, not an hour.

## Lessons Learned
Showing a full copy at the real path let the owner's exact command be rehearsed with its real verdicts. That found faults which small test repositories could not.
