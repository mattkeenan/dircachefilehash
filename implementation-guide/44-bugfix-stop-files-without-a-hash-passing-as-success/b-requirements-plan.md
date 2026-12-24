# Stop files without a hash passing as success - Requirements
**Task**: 44 (bugfix)

## Task Reference
- **Tracker ID**: internal-44
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/44-stop-files-without-a-hash-passing-as-success
- **Template Version**: 2.2

## Goal
Define functional and non-functional specifications for Stop files without a hash passing as success.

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
`Correct` leads: no index may claim to know the content of a file that nobody could read, and no good hash may be lost for one. It costs a little `Efficient`: a file that cannot be read is tried again in every run. `Simple` decides between the rules that are correct: we take the rule of Task 43 for places that could not be read (keep the old entry, leave the file out of the report, warn), and not a second one for files. There are two exceptions:
- a file that disappears between the scan and the hashing is kept with a warning, where Task 43 drops what is gone. Shell mode cannot tell a missing file from an unreadable one, and the next run settles it
- an unknown error, or a want of resources, ends the run, where Task 43 calls the place unread. Hashing also meets errors of the connection and of the configuration, which would otherwise look like thousands of unreadable files

One limit follows from keeping the old entry. `dupes` reads only the index, so a file that was changed and then became unreadable is still listed by its old hash. Its last known content is all that the index can tell, as for every file that changed after the last `update`. The help of `dupes` says so.

## Baseline
Seen on `03552ad8` with the built tool, as an ordinary user, with two files of different content and size, both of mode 000:
- `dcfh update` exits with 0 and prints no warning
- `dcfh dupes` lists the two as duplicates
- after a second `update`, `status` says that the tree is clean

By reading the code:
- the hash pool drops every error, whether it comes from one file, from the connection or from the configuration, and the entry goes on without a hash
- a file that had a hash and is changed, or only made unreadable, loses the hash in `main.idx`
- `needsHash` compares metadata only, so an entry without a hash is taken as good, from `main.idx` and from `cache.idx`
- on ssh repositories a directory becomes an entry, and a symlink is read on the local machine. Neither gets a hash
- shell mode gives an error for the whole request, and not for the file, when the one file that it asks for cannot be read. A root that can no longer be entered gives the same exit code, 1, and no output either
- shell mode passes on what the remote hash tool writes to stderr, one line for each file that it cannot read, as it is

## Functional Requirements
### Core Features
**Unhashed** is a file that the scan saw and that has to be hashed, but whose content could not be read. This includes a file that disappeared after the scan saw it: the next run settles that.

**The failure belongs to the file** in these cases only:
- local: opening or reading the file fails with an error of the system, also an input or output error, but not for want of resources (too many open files, no memory)
- `dcfh remote`: the answer has an error for that file. It is only text, so nothing finer is possible
- shell mode: the hash tool ran in the root to its end, was not killed, and gave no hash for the file

**Every other failure belongs to the run**: a lost connection, in shell mode a root that can no longer be entered, an answer that does not fit the question, a missing tool, a bad configuration, and any error that nobody has classified. When the root is lost after the scan of a local repository, or of one with `dcfh remote`, its files are unhashed one by one. Nothing is lost by that, as all old entries stay.

**No hash** means that the entry has no hash type, or that all bytes of the hash are zero.

- **FR1**: An `update` keeps the old entry of an unhashed file in `main.idx` exactly as it was, and writes no entry if there was none. So no run adds an entry without a hash, neither to `main.idx` nor to a cache file. When an `update` with paths writes the cache again, it leaves out old entries without a hash, as they would hide the hash in `main.idx` from `dupes`.
- **FR1a**: An unhashed file stands for its own path only. An old entry below that path is one of a directory that is gone: it is dropped, and reported as deleted.
- **FR2**: An entry without a hash never counts as up to date, wherever it is stored. The next `update` whose paths include the file hashes it, although the file has not changed. Until then `status` reports it as modified if it can read it, as `main.idx` does not say what is in it.
- **FR3**: `status`, `diff` and `snapshot status` against the file system, and the change lists of `update`, do not name an unhashed file as added, modified or deleted.
- **FR4**: `update` and the commands of FR3 warn about each unhashed file as they do about each unread place: with the same words, in the same list, with the same limit of ten lines in the text, and with exit code 0. In shell mode, what the remote side writes to stderr while it hashes is shown only if the run fails for it: then it is part of the error, up to a fixed length. Without unhashed files the output does not change.
- **FR5**: A failure that belongs to the run makes the command fail. `main.idx` and `cache.idx` do not change. A partial cache file may stay behind, as now after a failed run, but every entry in it that is not a deletion has a hash.
- **FR6**: `dupes` leaves out entries without a hash.
- **FR7**: FR1 to FR5 hold for ssh repositories, through `dcfh remote` and in shell mode.
- **FR8**: A scan of an ssh repository yields no directories. One that an old index holds is dropped by the next `update` that covers its place, and until then `status` reports it as deleted, unless the scan could not see the directory itself, as below an unreadable one. It is no old entry in the sense of FR1.
- **FR9**: A symlink in an ssh repository gets the hash that a local repository gives it, that of its target path. It is made from what the scan reported, without another request. If the scan could not report the target exactly, the symlink is unhashed: the target is empty, or it holds U+FFFD, which JSON puts for bytes that are not UTF-8, and is not as long as the size of the symlink says.

### User Stories
- **As a** user who deletes files by the output of `dupes` **I want** it to name only files whose last known hashes are the same **so that** I do not delete a file that was never compared.
- **As a** user with a file that I cannot read now **I want** the index to keep its old hash, and to catch up later **so that** a wrong permission costs me nothing.

## Non-Functional Requirements
### Performance (NFR1)
- No extra system call, and no extra request to a remote side, for a file that can be read. An unhashed file costs one attempt in each run, and a symlink no request.

### Usability (NFR2)
- The help of `update`, `status`, `diff`, `snapshot` and `dupes`, and `docs/ssh-shell-mode.md`, say what happens to unhashed files. That of `dupes` also says that a file which the last `update` warned about is listed by its old hash, and has to be checked before anything is deleted.

### Maintainability (NFR3)
- None beyond the standing requirements.

### Security (NFR4)
- Names in warnings are quoted and escaped, as in Task 43. In the error that ends a run, names and everything from a remote side are escaped too.
- What the scan of shell mode and `dcfh remote` write to stderr goes to the terminal as before (backlog, `tUbhZ_7EnsIUsXahAhVlUA`).
- A hash from a remote side that does not have the length of the algorithm, is not hexadecimal, or is all zeros, fails the run.

### Reliability (NFR5)
- `main.idx` stays in path order, with one entry per path, and is replaced in one step.
- The result does not depend on the order in which the hash workers finish.

## Constraints
- The index format does not change
- The wire format does not change, and an older `dcfh remote` works as before
- Shell mode needs no more on the remote side than now
- The comparison of two stored indices does not change: a file that has no hash in either of them counts as equal
- `dcfhfind`, `dcfhfix`, the recovery and the snapshots stay as they are. They show or copy an entry without a hash as it is, and the validation already calls it damaged
- Not in this task: a cancelled run (Task 40 settled it), the rest of `3n3TljbguIxB0dq4x2DH7Q`, and `ZYE-pxCIOzkUAXdVP2Y7Dw`

## Decomposition Check
No new signal (see a-).
- [ ] **Time**: Will this take >1 week? No
- [ ] **People**: Does this need >2 people working on different parts? No
- [ ] **Complexity**: Does this involve 3+ distinct concerns? No
- [ ] **Risk**: Are there high-risk components that need isolation? No
- [x] **Independence**: Can parts be worked on separately? Yes: local first, then ssh, within this task

## Acceptance Criteria
"Kept" means that the entry in the new `main.idx` is byte for byte the same as in the old one.
- [ ] AC1 (FR1, FR3, FR4): with a file that has an entry and whose content has changed since, one that has no entry, and one whose entry has no hash, all unreadable, `update` exits with 0, keeps the first and the third, writes no entry for the second, names none in its change lists and all three in its warnings. It records a change to another file. Each unreadable file is tried once
- [ ] AC1a (FR1a): a directory with entries is replaced by an unreadable file of the same name. `update` drops the entries below it, and `status` and a `diff` against a snapshot report them as deleted, whether the hashing runs ahead of the comparison or behind it
- [ ] AC2 (FR1, FR3, FR4): in the same tree `status` exits with 0, names none of the three as changed, warns about all three, and leaves none of them in `cache.idx`. `diff main..filesystem` gives the same output, byte for byte. With a snapshot on the left that has another hash for the first file, neither `diff` nor `snapshot status --vs filesystem` names it
- [ ] AC3 (FR2): once the files can be read, `status` reports the second as added and the others as modified, and `update` gives each its hash. A file that was only made unreadable, and then readable again, keeps its hash throughout and is not reported. An entry without a hash in `main.idx`, or in `cache.idx`, is replaced although the metadata of the file is the same. An `update` with a path does this inside the path only, leaves an entry of `main.idx` outside it alone, and drops one of `cache.idx`
- [ ] AC4 (FR4): twelve unhashed files give ten names and "2 more" in the text, and twelve warnings in the JSON. There is no new key when there is nothing to warn about. In shell mode, stderr as a whole holds nothing else
- [ ] AC5 (FR5, FR7), for `dcfh remote` and for shell mode: the connection ends after some files are hashed. `update` and `status` fail, `main.idx` and `cache.idx` stay the same, and a partial cache file has a hash in every entry that is not a deletion. In shell mode, the same for a hash tool that is missing, for one that is killed, and for a root that cannot be entered any more. The error names the cause
- [ ] AC6 (FR5): a hash algorithm in the configuration that does not exist, EMFILE, and an error that is none of the system fail the run. EACCES, ENOENT, EIO and ESTALE leave the file unhashed
- [ ] AC7 (FR6): two entries without a hash are not in the output of `dupes`, and two files with the same content still are, also two empty files
- [ ] AC8 (FR7): AC1 to AC3, with AC1a, and AC10 for `dcfh remote` and for shell mode
- [ ] AC9 (FR8, FR9), for both kinds of remote side: a tree with directories and symlinks gives the same paths and hashes as a local update of it, and no warning. The remote side gets one hash request for each regular file, and none for a symlink or a directory. An old index with a directory in it loses the directory, also when it cannot be read, and keeps the files below it then. It keeps a directory that lies below an unreadable one. A symlink whose target is not valid UTF-8 has the right hash in shell mode, and is unhashed through `dcfh remote`. One whose target holds a real U+FFFD has the right hash in both. An empty target is unhashed
- [ ] AC10 (FR1): a file that disappears between the scan and the hashing is kept with a warning, and the next `update` drops it
- [ ] AC11 (NFR4): a remote hash that is too short, too long, not hexadecimal or all zeros fails the run. An escape sequence in a name in a warning, and in the error that ends a run (a local name, a message of `dcfh remote`, stderr of the hash tool), is shown escaped. A hash tool that writes more than the limit to stderr and then fails gives an error that is cut there. The refused hashes are tested in shell mode too
- [ ] AC12 (NFR5): `main.idx` is in order with several workers and unhashed files between hashed ones
- [ ] AC13 (NFR2): the help and `docs/ssh-shell-mode.md` are up to date
- [ ] AC14: the whole test suite passes. Of the present tests, only those change whose expectation a requirement here contradicts, or that call code with another signature, each named in f-
- [ ] AC15 (NFR1): by reading: no new system call for a local file that can be read

The tests that take away permissions cannot run as root. They are skipped there, and f- and g- say whether they ran.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan
**Blockers**: None identified

**See `.cwf/docs/workflow/phases.md#status-values` for valid status values**

## Actual Results
All requirements are met; g- names the test for each case.

## Lessons Learned
"Which failures belong to one file" was the question that decided the rest.
