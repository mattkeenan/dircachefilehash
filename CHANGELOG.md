# Changelog

Per-task record of changes to dircachefilehash, maintained through the CWF workflow. Entries are added as tasks complete.

Pre-CWF history — organised by release version under Keep a Changelog / Semantic Versioning, plus the earlier rejected-design log — is preserved in [`docs/changelog-old.md`](docs/changelog-old.md).

## Task 52: update docs for changes since last release

### Status: Complete (2026-12-26; about 0.3 active hours measured by CwF, estimate 0.9)
### Impact: The docs match the code again after Tasks 48 to 51, and no longer offer a command that always fails.

### Changes
- **`README.md`, `CLAUDE.md`**: `dcfh subrepo add` is gone from the lists of commands, since it is not implemented, and `subrepo find` is described by what it looks for.
- **`CLAUDE.md`**: says that a command refuses `--dry-run` unless it is in `dryRunCommands`.
- **`docs/README.md`**: names both checks of the docs, with commit, date and what the second one left out.

## Task 51: make every dcfh command honour or refuse dry run

### Status: Complete (2026-12-26; about 0.5 active hours measured by CwF, estimate 0.8)
### Impact: A `dcfh` command that cannot do a dry run refuses `--dry-run`. `init`, `config` and `snapshot create` used to take the option and write.

### Changes
- **`--dry-run`**: works with `dupes`, `snapshot forget`, `snapshot remove` and `update`. Every other command ends with an error that names these four, before it looks for a repository. That includes `status` and `diff`, which write `cache.idx`.
- **New commands**: refuse the option until they are put on the list in `cmd/dcfh/root.go`.
- **Help and `README.md`**: name the four commands.

### Notable
- A script that passes `--dry-run` to another command now fails; before, the option had no effect there.

### Retired Backlog Items
#### dcfh init, config and snapshot create ignore --dry-run

<!-- UID: RzCLN7JdbLWjIDqYITr0vA -->

The help of the global option says "show what would be done without actually doing it". Tried on 2026-12-25, before Task 50:

- `dcfh --dry-run init .` creates the `.dcfh` folder
- `dcfh --dry-run config verbose.level 2` changes the config file
- `dcfh --dry-run snapshot create` creates a snapshot

Task 50 mends `update` alone. For these, either say what would be done or refuse the option. A command that does not know the option should not take it in silence, so a check in one place for all commands may be the smaller change.

<!-- Note: Every command but dupes, snapshot forget, snapshot remove and update refuses the option. -->

## Task 50: make dcfh dry run update leave mainidx alone

### Status: Complete (2026-12-25; about 0.7 active hours measured by CwF, estimate 0.8)
### Impact: `dcfh --dry-run update` no longer replaces `main.idx`. It lists the entries that the update would add, modify and delete.

### Changes
- **`dcfh --dry-run update`**: hashes what the update would hash, lists each entry that would change, and writes nothing in the meta dir. The hashes are not kept; `dcfh status` keeps them.
- **`--json`**: a dry run has the additional fields `dry_run`, `added`, `modified` and `deleted`.
- **Damaged `main.idx`**: a dry run warns that the update would replace it and that every file counts as new.
- **`.dcfh/ignore`**: only `dcfh init` creates it. Opening a repository used to create a missing one.
- **`UpdateResult`**: stays valid after the repository is closed; its deleted paths pointed into the index mapping.

### Notable
- `dcfh init`, `config` and `snapshot create` still ignore `--dry-run`; the backlog has an entry.

### Retired Backlog Items
#### Implement dry-run mode for `dcfh update`

<!-- UID: ySDqq0U4Jb-Cm84hX4KYgw -->

The global `--dry-run` flag is honoured by `snapshot` and `dupes` but `cmd/dcfh/update.go` has no dry-run plumbing. Wiring `update` to preview effects without writing would close the consistency gap.

<!-- Note: A dry run of update writes nothing in the meta dir and lists the entries that would change. -->

## Task 49: add warnings as errors to dcfhfix

### Status: Complete (2026-12-25; about 0.5 active hours measured by CwF, estimate 0.8)
### Impact: `dcfhfix --warnings-as-errors` stops a repair that would leave out entries it cannot read, before anything is written.

### Changes
- **`--warnings-as-errors`**: `entry edit`, `append` and `remove` fail if they do not read every entry that the header counts, up to the end of the file. Index and backup stack stay as they are. The error is printed with `-q` too. With `--dry-run` it is a check without a change.
- **Default**: the commands go on as before and write the same index. A new warning gives the number of entries read and counted, if they differ or data is left; recovery prints it too.
- **Backups**: a refused `entry append` or `header edit` no longer leaves one, except where `header edit` finds an unusable header.
- **`entry append --dry-run`**: refuses JSON that it cannot use.
- **Damaged headers**: an index shorter than its header gives an error instead of a crash, and `entry append` no longer allocates memory by the count in the header.

### Notable
- The option does not prove that an index is sound: a wrong value inside an entry goes unnoticed.

### Retired Backlog Items
#### dcfhfix entry commands drop unreadable entries of a damaged index

<!-- UID: tw79jSmDuZd7503NCT1riw -->

`entry append`, and `entry edit` and `remove` if a path matches, write the whole index anew and leave out every entry that they cannot read, up to 100 (`pkg/fix_entry_workflow.go`). After an entry with a wrong size, the walk can lose its place, and all entries behind it are gone as well.

Tried in Task 47: an index of six entries, the size of the third one damaged, then `entry edit mode 0600 a`. Exit status 0, two entries left. The warnings go to stderr and `-q` hides them. The `.pre-fix` file and the backup still hold the old index. Since Task 48 a command without a match writes nothing.

Decide: refuse to write when entries would be lost, unless an option allows it. Then correct the warning in `cmd/dcfhfix/DESIGN.md`.

#### dcfhfix entry append makes its backup before it checks the JSON

<!-- UID: A5SVt3aTwvA3UJTMVdgtkQ -->

`RunFix` calls `backupSubject` before `runEntryAppend` parses the JSON. An `entry append` that is refused, for example because it got the whole output of `entry show --format=json`, has then already put a backup on the stack. After `entry remove` and a refused `entry append`, `fixes pop` brings back the index without the entry, and says that it worked. If both run in the same second, the second backup overwrites the first.

Parse the JSON first, then make the backup, as `entry edit` and `entry remove` do since Task 48. The bullet in `cmd/dcfhfix/DESIGN.md`, "Backup Management", then goes. `header edit` also makes its backup before its checks in `RunFix`; the command checks the value earlier.

## Task 48: stop dcfhfix entry edit removing the entry

### Status: Complete (2026-12-25; about 0.4 active hours measured by CwF, estimate 1.0)
### Impact: `dcfhfix entry edit` no longer removes an entry when it is asked for a field that it cannot edit, and a command that matches nothing leaves index and backups alone.

### Changes
- **Refused fields**: `entry edit` of `dev`, `ino`, `hash` or `hash_type` is an error that names the way by `entry remove` and `entry append`. All refusals come before anything is read or written, and with `--dry-run` too.
- **No match**: `entry edit` and `entry remove` then write neither the index nor a backup, so the next `fixes pop` restores the state before the last real edit.
- **Library**: `RunFix` checks every `entry edit` of a request before the first command. New: `ValidateEntryEdit`. Gone, as nothing called them: `ProcessEntriesWithAppend`, `ProcessEntriesWithRemoval`.
- **Help and `DESIGN.md`**: they list the seven fields that can be edited and the time formats that are read.

### Notable
- On a damaged index, `entry append`, and `entry edit` and `remove` with a match, still drop the entries that cannot be read (`tw79jSmDuZd7503NCT1riw`).

### Retired Backlog Items
#### dcfhfix entry edit on dev, ino, hash or hash_type removes the entry

<!-- UID: d11ORcBnUKr-i0RX5Ou5-A -->

`dcfhfix main entry edit dev 1 a` prints a warning ("unsupported field: dev"), then "no matching entries found", exits 1, and writes `main.idx` without the entry for `a`. The same happens with `ino`, `hash` and `hash_type`. With names piped in from `dcfhfind`, every selected entry goes. `fixes pop` brings them back. Reproduced in Task 47 for all four fields.

The command checks the field against `entryFieldValidators` in `cmd/dcfhfix/main.go`, which accepts these four. `ApplyFieldFix` in `pkg/fix_validated_entry.go` does not know them, and `processSingleEntry` in `pkg/fix_entry_workflow.go` then discards the entry as damaged. A dry run says "Would edit".

##### Fix
- Refuse a field that cannot be edited before anything is read or written, from one list that both sides use; or implement the four fields.
- An edit that fails must never discard the entry it was asked to change.
- Correct the `entry` help text, which offers `dev`, `ino` and `hash`.

##### No path matches
`dcfhfix main entry remove nosuch` exits 1 with "no matching entries found", but by then it has written the index again, left a `.pre-fix-<UTC>` file and added a backup. The next `fixes pop` takes back this empty step, not the last real one. It should stop before it writes.

## Task 47: bring the docs up to date with the code

### Status: Complete (2026-12-25; about 0.6 active hours measured by CwF, estimate 2.0)
### Impact: The docs describe the tools as they are again: names, options and examples were checked against the code and the built programs.

### Changes
- **Corrected**: `README.md`, `CLAUDE.md`, `docs/README.md`, `docs/ARCHITECTURE.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md`, `docs/ssh-shell-mode.md` and the `DESIGN.md` of `dcfhfind` and `dcfhfix`, against the changes since Task 17.
- **`dcfhfix`**: the examples use the current `header`, `entry` and `fixes` commands, with warnings about the edits that lose entries.
- **`dcfhfind`**: the reference lists the tests, actions and options that exist, and the option orders that crash.
- **`CLAUDE.md`**: 651 lines became 473; what `docs/ARCHITECTURE.md` or the code says better is gone.

### Notable
- No code changed. Faults found on the way are backlog entries; two of them lose index entries in `dcfhfix`.

### Retired Backlog Items
#### Refresh stale sections of CLAUDE.md

<!-- UID: L2ishs89WDnnFwn_Nfn-Sw -->

Doc-only. (1) The dcfhfix examples still document the pre-28.2 surface (scan/header example syntax); the shipped surface is the header|entry|fixes families, so match dcfhfix --help (Task 28). (2) The Security Review section describes one cwf-security-reviewer-changeset agent. Since CwF v2.0.328 six changeset lenses run after implementation-exec (security, best-practice, improvements, robustness, misalignment, privacy), and six plan lenses run too. .githooks/pre-commit also runs CwF hook parts, and there are new commit-msg and post-checkout hooks. Describe these, and the privacy gate once it is enabled (Task 35).

## Task 46: stop update accepting paths it cannot use

### Status: Complete (2026-12-25; about 0.7 active hours measured by CwF, estimate 0.7)
### Impact: `dcfh update <path>` no longer reports success for a path that names nothing, and in a subdirectory it finds the files that are named from there.

### Changes
- **Relative paths**: `dcfh update` reads them from the current directory. On an ssh repository they are still read from the root of the remote tree.
- **Unknown paths**: a path that names nothing, on disk or in `main.idx`, is an error. Nothing is hashed or written then, whatever other paths are given.
- **Verbose output**: control characters in path arguments are escaped.

### Notable
- A script that runs `dcfh update` in a subdirectory with paths from the root now gets an error, or updates another file if the name exists in both places.
- A second `dcfh update gone.txt` for a deleted file is an error, as the first one has dropped its entry.
- `dcfh dupes` still reads its path arguments in its own way.

### Retired Backlog Items
#### update accepts path arguments that it cannot use

<!-- UID: JrU1x-sqeDknF76jgjK4GA -->

Seen on `f8e90aa6` while planning Task 42, which stops these cases from emptying `main.idx` but still accepts them:

- `dcfh update nothere` reports success, although nothing has that name on disk or in the index.
- A relative path is read from the repository's root, not from the current directory. `cd in; dcfh update a.txt` looks for `a.txt` at the root and reports success.

Decide: read relative paths from the current directory, as git does, and refuse a path that names nothing on disk or in the index.

## Task 45: stop a long path making mainidx unloadable

### Status: Complete (2026-12-25; about 0.6 active hours measured by CwF, estimate 0.7)
### Impact: One file with a path of 3952 bytes or more no longer disables a repository: `update` reported success, but the `main.idx` that it wrote could not be loaded.

### Changes
- **Long paths**: every path that Linux can open, up to 4095 bytes, is recorded and loads again. An index that an older version wrote with such a path loads too.
- **Longer paths**: a file whose path is too long to open gives a warning, its old entry stays, and the rest of the tree is recorded. A scan over ssh with such a name no longer fails.
- **Writing**: no command writes an entry that the loader would refuse. `dcfhfix` reports the path and its length, and leaves the index as it is.
- **`dcfhfix`**: entries with a long path are no longer skipped or dropped while another entry is repaired.
- **Library**: `TempIndexWriter.WriteIoVecBatch` and `ValidationConfig.MaxPathLength` are removed, and four methods of the skiplist wrapper that returned iovecs.

### Notable
- An older `dcfh` still cannot load an index that has a path of 3952 bytes or more.
- `dcfh remote` sends names as JSON, which replaces bytes that are not UTF-8. A file name over 4095 bytes that was changed in this way still fails the scan, because the real name is not known. `ssh+shell://` is not affected.

### Retired Backlog Items
#### A very long file path makes main.idx unloadable

<!-- UID: h8dKO4dp-oUROShDLHEEww -->

Found in Task 42 by reading the code, not tried.

The loader refuses an index that has an entry larger than 4096 bytes (`validateEntryChaining` in `pkg/index.go`, and `pkg/format/codec.go`). Nothing that writes an index checks this. A path of about 3950 bytes relative to the repository, which Linux allows, makes such an entry. The update reports success, and the next command cannot load `main.idx`. An update without a path then starts from an empty index, and the old record is gone.

Task 42 refuses such a name when it comes from a remote side. A local scan still accepts it.

Decide: raise the limit to what Linux allows, or skip or refuse the file with a message. Whichever it is, the writer should not write an entry that the loader refuses.

## Task 44: stop files without a hash passing as success

### Status: Complete (2026-12-24; about 0.9 active hours measured by CwF, estimate 1.3)
### Impact: Files that cannot be hashed no longer pass as success: they keep their old entry in `main.idx` with a warning, where they lost their hash without a word and `dupes` then listed them all as copies of each other.

### Changes
- **Unreadable files**: `update` keeps the old entry, and makes none for a new file. `status`, `diff` and `snapshot status` leave the file out. Each gives a warning, on stderr or in the `warnings` list of the JSON output, and the exit code stays 0. A file that disappears before it is hashed is treated the same way.
- **Entries without a hash**: they are hashed by the next run that can read the file, and `dupes` leaves them out until then.
- **Any other failure of hashing**, such as a lost ssh connection, a missing hash tool or a hash that cannot be right, fails the command. `main.idx` does not change.
- **ssh**: directories are no longer recorded as files; the first `update` drops those of older versions, and `status` reports them as deleted. Symlinks get the hash of the target that the remote side reports, where the link was looked up on the local machine.
- **Error messages**: control characters in the final error of a command are escaped.

### Notable
- An older `dcfh remote` that is interrupted still reports each remaining file as unreadable, so upgrade the remote side too.
- `dcfh remote` reports a lack of open files or memory as an error of the file, so the caller warns and goes on.
- Tried over a stand-in for `ssh` on the same machine, not over a real connection.

### Retired Backlog Items
#### Files left without a hash are reported as success and never repaired

<!-- UID: Mq7VI6gjUT1peZ0JrsFNww -->

Two faults that together can leave files without a hash for good.

1. `hashPool.worker` (`pkg/hash_pool.go`) drops every hashing error and lets the entry through with an empty hash. For one unreadable file that is the intended behaviour. It also happens when the whole ssh connection is lost: every remaining file gets an empty hash, `main.idx` is replaced, and the update reports success.
2. `needsHash` (`pkg/binary_entry_interface.go`) compares metadata only. An unchanged file whose entry has no hash is carried forward, so a later update does not fill it in. This affects local repositories too.

Seen while planning Task 37: before its fix, an update of an ssh repository through the library reported success with no hash for any of 50 files. Task 37 fixes that cause, but a connection that drops for another reason still ends this way.

Decide: should a lost connection fail the update and leave `main.idx` alone, and should an update hash entries that have none?

Also found in Task 40, by reading only: an interrupted `status` on an ssh repository. Ctrl-C reaches the `ssh` process as well. If it ends before dcfh has cancelled its own context, the hashes under way fail as ordinary errors, and their entries can reach the kept `cache-<timestamp>.idx` with empty hashes. Later runs trust them, because they compare metadata only. Treating a cached entry with an empty hash as a miss in the sink's lookup (`emitHashed`) would cover this, a dropped connection and an unreadable file, for `status`.

## Task 43: stop a failed scan counting as deleted files

### Status: Complete (2026-12-24; about 1.1 active hours measured by CwF, estimate 1.4)
### Impact: Files that a scan could not look at no longer count as deleted: `dcfh update` keeps their entries in `main.idx` and warns, where it dropped them without a word.

### Changes
- **Unreadable places**: `update` keeps every entry below them. `status`, `diff` and `snapshot status` report nothing about them. Each place gives a warning, on stderr or in the `warnings` list of the JSON output, and the exit code stays 0.
- **Unreadable root**: the command fails, and `main.idx` does not change. Before, `update` emptied it and exited with 0.
- **ssh**: the same holds for `dcfh remote` and shell mode. An `update` through an older remote `dcfh`, which cannot say what it missed, fails and asks for an upgrade; `status` warns.
- **Shell mode**: names with tabs work. An error of `find` that names no place fails the command instead of being hidden.
- **`--symlinks`**: link chains are judged by where the kernel goes. `internal,strict` no longer follows a link that leaves the root through another link.
- **`--interactive-tree`**: the viewer opens in spite of warnings, which are printed after it closes.

### Notable
- The empty mount point of a disk that is not mounted can be read, so what was below it still counts as deleted.
- Tried over a stand-in for `ssh` on the same machine, not over a real connection, and not with csh or fish as login shell.

### Retired Backlog Items
#### A failed filesystem scan can be mistaken for an empty tree

<!-- UID: B2zncaxt_na-alnrACpvZQ -->

`FilesystemScanIterator.startScan` stores the walker's error after `Walk` has returned, but every walker closes the result channel before it returns. The reader can see the closed channel first, find no error, and treat the failed scan as a finished one. If the scan failed at the start, the tree looks empty.

Measured with a walker that always fails: the error was lost 7 times in 2,000 under the race detector, which also reports the data race, and 0 times in 200,000 without it. By reading the code, an update that hit it would write `main.idx` without the files the scan did not reach, and report success.

Fix: make the error visible before the reader can see the end of the scan, for example by letting the iterator close the channel after it stores the error.

Found while planning Task 37, which does not fix it.

Also found in Task 42, by reading only: errors below the start of the scan are dropped as well. `statAndFilter` and `enqueueDirChildren` in `pkg/scan.go` skip a path whose `Lstat` or `ReadDir` fails, whatever the error is. The files below a directory that cannot be read then count as deleted, and an update leaves them out of `main.idx`. Only "does not exist" should count as gone.

Task 40 (`a4c2afba`) has fixed the first part of this entry: `getNextScannedFile` in `pkg/iterator_filesystem.go` now waits for the walker to return before it reports the end of the scan. What remains is the unreadable path or directory described above.

Shell mode has the same fault, found in Task 42 by reading only: `buildFindPipeline` in `pkg/wire_client_shell.go` sends the errors of `find` to `/dev/null` and returns the exit status of `sort`. A `find` that fails, for example one without `-printf`, looks like an empty tree.

<!-- Note: The lost error of the walker was fixed in Task 40. This task fixed the rest: errors below the root of the scan, and a root that cannot be read. -->

## Task 42: stop update dropping files from mainidx

### Status: Complete (2026-12-24; about 1.3 active hours measured by CwF, estimate 1.2)
### Impact: `dcfh update` no longer drops files from `main.idx` when it is given a path, or when a file comes back after a `status` recorded it as deleted.

### Changes
- **`update <path>`**: scans only the path, once. Entries outside it stay in `main.idx` unchanged, and `cache.idx` is carried over without a scan. Changes elsewhere show up with the next `status`.
- **Files that come back**: a deletion mark in the cache no longer keeps an existing file out of `main.idx`, and is no longer a source for a hash.
- **`--ignore`**: directories are judged by name and path only. Before, `--max-size` or an age could skip the root and empty `main.idx`.
- **Paths**: an empty path, or one outside the repository, is refused.
- **ssh**: one listing of the whole tree instead of two. A reply with names that are out of order, repeated or not valid is refused.
- **Damaged `cache.idx`**: an update with a path drops it with a warning, instead of failing.

### Notable
- `dupes` and other readers of the cache know changes outside the path only as the last `status` saw them.
- A symlink that `--ignore` names is looked up before it is skipped, which can wait on a dead mount. The ignore file is still asked first.

### Retired Backlog Items
#### Path-scoped update rewrites main.idx with only the in-scope entries

<!-- UID: 57_H_ak7LB-6rfHmTrV5Gw -->

On the baseline (be0aaecb), `dcfh update sub/` writes a `main.idx` that holds only entries under `sub/`. Out-of-scope entries such as `a.txt` are dropped, so the next full status reports them as added. Confirm whether this is intended. If it is a bug, merge the out-of-scope main entries through unchanged. `TestUpdateTotalsMatchStats/path-scoped` and `TestApplyRenameFaultWarns/path-scoped` encode the current behaviour and need updating with the fix.

#### update with paths drops all other files from main.idx

<!-- UID: zQc7v1EjtP1tr2sQwYnEgQ -->

`dcfh update <path>` writes a `main.idx` that holds only the files inside the path. Confirmed with a run on `9306db33`: after `dcfh update in`, `dcfhfind main --print` lists only `in/`, and `dcfh status` shows every other file as untracked. The second pass of the command writes the others to `cache.idx`, so their hashes are kept there or made again. If that pass is interrupted, the hashes that were only in the old `main.idx` are gone.

Cause: the canonical sink (`scanWriteSink.OnLeftOnly` in `pkg/comparison_sink.go`) drops every entry that the scan did not see, and a scan of one path sees only that path. An entry outside the given paths should be copied to the new index.

The "path-scoped" case in `pkg/update_stats_test.go` expects this behaviour and refers to baseline `be0aaecb`, so first decide whether it is intended. The help text says that `update [paths...]` updates the index with the current state, which suggests that it is not.

#### A recreated file is missing from main.idx after update

<!-- UID: IrGqFHnGqMeHZ5NYrPxaNQ -->

`update` leaves a file out of `main.idx` when an earlier `status` recorded it as deleted and it was then created again. Confirmed with a run on `9306db33`:

1. `dcfh update` on a tree that holds `in/a.txt`.
2. Remove `in/a.txt`, then `dcfh status`. The cache now marks it as deleted.
3. Create `in/a.txt` again, then `dcfh update`.
4. `dcfhfind main --print` does not list `in/a.txt`, and `dcfh status` shows it as untracked.

Cause: `scanWriteSink.OnMatch` in `pkg/comparison_sink.go` returns without emitting anything when the old entry is marked as deleted. A match with such an entry should be handled as a new file, like `diffComparisonSink` does. `update` removes `cache.idx` at the end, so a second `update` should add the file; that was not tested.

Second cause, found by reading the code and not yet confirmed with a run: `scanWriteSink.emitHashed` looks up a new file in the old cache without checking whether the entry there is marked as deleted. When a file comes back with unchanged metadata, change time included (an ignore pattern that is added and later removed, or a parent directory that is moved away and back), `status` writes it to the new cache as deleted again.

#### update with a path still scans the whole repository

<!-- UID: QEtUXE192Ozx9Cvy_Vvt0w -->

After `dcfh update <path>` has replaced `main.idx`, `updateSpecificPaths` (`pkg/update.go`) calls `refreshFsScanCache`, which scans the whole repository and hashes every changed file that the cache does not hold. On a large tree the path saves little.

One way out is to remove `cache.idx`, as an update without a path does. That loses the hashes already made for changes outside the path, and `dupes` no longer sees those changes until the next `status`. Another is to carry the cache's entries outside the path over to a new cache without a scan.

A third way, from the design review of Task 42, needs one scan and no cleaning up. Task 42 makes the first pass scan the whole tree too, so both passes see the same files. Swap them: renew `cache.idx` first, then build the new `main.idx` from the old one and the view of cache over main (`mainCacheIterator`), as `OpenRef` does it for `status`. The rule for what a path covers stays the same.

- gains: one scan instead of two, and nothing slow or remote is left to fail after `main.idx` has been replaced
- costs: changes outside the path are hashed before `main.idx` is replaced, not after. `cache.idx` keeps entries that the new `main.idx` makes superfluous, until the next `status`. A damaged `cache.idx` stops the update

Decided on 2026-12-24: Task 42 does this itself, by the second way above. An update with a path scans only the path, and carries the cache's entries outside it over without a scan. The third way is dropped. Retire this entry with Task 42.

## Task 41: remove javascript actions from ci

### Status: Complete (2026-12-24; about 1.3 active hours measured by CwF, estimate 1.4)
### Impact: CI no longer runs JavaScript actions, so no npm package that this project chose runs beside its code. The pre-commit hook and CI now run the same checks, each from its own list.

### Changes
- **CI**: the three actions are shell steps. The linter's download is checked against a SHA-256 in the workflow, the job token can only read, nothing is cached between runs, and each job stops after 15 minutes. The `lint` job is now called `checks`, and also runs the vulnerability scan and the race tests.
- **Shared checks**: `lint-config`, `fix-check`, `lint`, `vulncheck` and `test-race` are `make` targets. The last line of `.githooks/pre-commit` and one line of `ci.yml` say which of them each runs.
- **Hook**: any change to a Go file, `go.mod` or `go.sum` runs its whole list, on the whole project. It refuses a partly staged Go file instead of committing the unstaged part. The gopls step and `--all` are gone.
- **README**: how to turn the hook on, and the tools it needs.

### Notable
- A new linter version now means two changes in `ci.yml`: the version and its checksum.
- The hook takes about 21 s for a Go commit, as before.
- The new workflow first runs on GitHub at the next push.

### Retired Backlog Items
#### CI runs the tests without the race detector

<!-- UID: cqKPtmBLsj8KCn2Kq-1DhQ -->

CI runs `make test`, which is `go test ./...`. Only `.githooks/pre-commit` uses the race detector (`go test -race -short ./...`). The viewer tests fixed in Task 37 failed only under the race detector, so CI would not have shown it, and a commit made without the hook gets no race test at all.

A possible fix is one more step in the `test` job of `.github/workflows/ci.yml` with the hook's command. It takes well under a minute on a developer's machine.

#### Pre-commit lint misses staged Go code when the tree is dirty

<!-- UID: 8FPC32hCuYTeRJeZD9NG5Q -->

.githooks/pre-commit runs golangci-lint run --new. With any unstaged or untracked file present, --new looks only at those changes, so staged Go code is reported as "0 issues" and committed unlinted. Seen with golangci-lint 2.15.0: a staged file with an ignored error passes while another tracked file is modified, and is caught (gosec G104) when it is untracked. Predates Task 35. Likely fix: --new-from-rev=HEAD; check it in a clean tree, a dirty tree and one with untracked files.

<!-- Note: The hook now lints the whole project with `make lint`, instead of narrowing the run with `--new-from-rev`. -->

#### Pre-commit commits unstaged hunks of partly staged Go files

<!-- UID: ge64QpiJf10o4xEYFFQsZg -->

In staged mode .githooks/pre-commit runs git add on every staged Go file that gofmt reformats or that differs from the index, so hunks left out with git add -p are committed without a message. Predates Task 35, which only made CwF check the re-staged content. Likely fix: before gofmt, refuse if a staged Go file also has unstaged changes. Best done with "Pre-commit lint misses staged Go code when the tree is dirty", which is in the same hook.

#### pre-commit --all fails at gopls on the non-Linux fsdedupe files

<!-- UID: 8fbBzcbkgQjJGL3L-vCdZg -->

`.githooks/pre-commit --all` stops at the gopls step with 37 errors such as "unknown field Mtim in struct literal of type syscall.Stat_t [darwin]". The cause is `pkg/fsdedupe/fsdedupe_other.go` and its test (`//go:build !linux`): naming them on the gopls command line makes it load a darwin view of `pkg`, which does not build there. Without those two files gopls reports nothing. Commits are not affected unless they stage one of the two. Reproduce: `git ls-files '*.go' | xargs gopls check -severity=error`. It fails the same way with go1.27.4 and go1.27.5. A possible fix is to pass gopls only the files that build on the current platform.

<!-- Note: Settled by removing both the gopls step and `--all`; the files gopls loads are not filtered. -->

## Task 40: bound the update reorder buffer

### Status: Complete (2026-12-23; about 1.4 active hours measured by CwF, estimate 3.2)
### Impact: The peak memory of `dcfh update` no longer depends on where a changed large file sorts, and an interrupted `dcfh status` no longer passes for a complete one.

### Changes
- **Limit**: at most 65,536 entries wait behind a long hash; the scan stops until there is room. On 500k small files with a large one first, the peak of `update` went from 319 to 74 MiB, and its time from 11.1 to 11.6 s.
- **Interrupted `status`**: returns an error and leaves `cache.idx` as it was. The finished hashes are kept for the next run, and no entry whose hash the interrupt cut short is kept.
- **Failed walk**: a directory walk that fails near its end is no longer taken for a complete one.
- **Page drops**: index pages that late writes bring back into memory are released again.

### Notable
- Large files more than 65,536 entries apart are no longer hashed at the same time. With six of them spread over the tree, `update` went from 8.3 to 14.0 s. Making the limit a setting is in the backlog.
- The index format is unchanged.

## Task 39: update the ci linter for go 127

### Status: Complete (2026-12-23; about 0.6 active hours measured by CwF, estimate 0.7)
### Impact: CI's lint job can check the code again, security rules included. It had failed on every push because its linter was too old for Go 1.27.

### Changes
- **Linter**: golangci-lint v2.11.2 to v2.15.0, the version used by the pre-commit hook here. No rule changed.
- **Actions**: `golangci-lint-action` v7 to v9 and `setup-go` v5 to v7. The old versions target Node.js 20, which GitHub warns about on every run.

### Notable
- `setup-go` v7 installs the Go version on `go.mod`'s `toolchain` line and stops later steps from switching to another.
- The linter must be built with a Go minor version at least as new as the project's, so a move to Go 1.28 needs a newer linter here too.
- CI itself first runs with these versions at the next push.

## Task 38: scrub private text from the history

### Status: Complete (2026-12-22; about 3.6 active hours measured by CwF, estimate 5.8)
### Impact: The owner has a rehearsed script that removes private text from the history, and can undo it until the push. The history itself changes only when the owner runs it.

### Changes
- **`tools/scrub`** (in the task's directory): `list` records what GitHub has and what the owner must judge, `run` scrubs a copy, checks it and swaps it in, `restore` goes back, and `check` scans a copy of GitHub after the push.
- **`tools/rehearse`**: runs the same command on a full copy of the repository, at its real path, without a network. The real run refuses without a passed rehearsal of the same `main`.
- **`tools/check-plants`**: 15 tests, with private text planted in every kind of place and a kill at every critical point.
- **Privacy check**: the script also switches on CwF's check of each commit.

### Notable
- The order of the real run is in the task's `h-rollout.md`. Nothing may be pushed before it.
- The run changes nearly all commit ids. Other clones and worktrees must be made anew afterwards.
- Only `main`'s history stays in use. Older branches, tags and stashes live in the backup.
- Some published copies cannot be changed by a push.

### Retired Backlog Items
#### Enable the privacy gate

<!-- UID: yVMYeTMSFttC57PpR_kgAg -->

CwF v2.0.328 ships a commit-time privacy check (privgrep). It scans whole staged files, and Task 35 left it off because the tree has never been scanned. Steps: (1) scan the tree and settle each finding with the owner, generic or private, testing any clean-up with a history-filtering tool on a copy first; (2) enable the gate (privacy.scanner cwf, privacy.required true in cwf-project.json) once the tree is clean; (3) the owner decides what else needs filtering and does it (owner-only step).

<!-- Note: The findings are settled and the script switches the check on. It takes effect with the owner's run after the merge. -->

## Task 37: fix govulncheck gap and flaky tests

### Status: Complete (2026-12-20; about 1.2 active hours measured by CwF, estimate 2.2)
### Impact: `dcfh update` works on `ssh://` repositories, a repository's ssh address can no longer run a command, commits of `go.mod` or `go.sum` alone are scanned for known vulnerabilities, and two causes of randomly failing tests are gone.

### Changes
- **ssh connection**: it now lasts as long as the repository is open. It used to end with the file scan, before hashing, so updates failed. Closing waits at most 2 seconds for ssh, then kills it.
- **ssh addresses**: the host and user may contain only letters, digits and `_ : - . + %`, and cannot start with `- . + %`. The port must be a number. The path is quoted for the remote shell.
- **Cancelled requests**: they report "context canceled", not a closed pipe.
- **`.githooks/pre-commit`**: commits with module files and no Go files get the vulnerability scan alone. A scan that cannot finish is told apart from one that finds something, and a missing scanner gives a warning.
- **CI**: runs govulncheck v1.9.0 as the last step of the `test` job.
- **Tests**: the viewer tests no longer send keys while the screen is starting.
- **`docs/ssh-shell-mode.md`**: the rule for host and user names.

### Notable
- A user name such as `DOMAIN\user` can no longer be written in an ssh address. Use a host alias from `~/.ssh/config`.
- Not tested: a real ssh server, and fish or csh as the remote shell. The CI step first runs at the next push.

### Retired Backlog Items
#### Flaky TestWireRepoDiffAndApplyAgainstInProcessRemote

<!-- UID: VO0wqGeZWBrkU8Kb11Po7g -->

Fails about 3.5 % of runs (7/200 at 51cfeb35, before 34.3; 7/200 at 9c1c0831) with "comparison stage: right iterator initial read failed: wire client closed", from Apply or the post-apply Diff (fs-scan over the in-process wire remote). Reproduce: go test -count=200 -run TestWireRepoDiffAndApplyAgainstInProcessRemote ./pkg/. Suspected race between wire client close and the first walker read.

#### govulncheck never runs on a commit that changes only go.mod or go.sum

<!-- UID: dbwA9u8gwDIEZzzSFNSMBA -->

`.githooks/pre-commit` exits with "No staged Go files, skipping checks." before it reaches `govulncheck`, so a commit that stages only `go.mod` and `go.sum` is never scanned. CI (`.github/workflows/ci.yml`) does not run `govulncheck` at all. A downgrade, or a move to a version with a known vulnerability, shows up only at the next commit that stages a Go file.

Fix: run `govulncheck` in the hook when `go.mod` or `go.sum` is staged, and consider a CI step that runs it on every push. CI would also report vulnerabilities published after a commit was made.

Found by the best-practice reviewer in Task 36's implementation review. Task 36 ran the scan by hand, so its result is not affected.

## Task 36: Move to Go 1.27.5 and x/net v0.64.0

### Status: Complete (2026-12-20; about 0.5 active hours measured by CwF, estimate 1.7)
### Impact: Clears the four vulnerabilities that dcfh's code reached (GO-2026-7052, GO-2026-7039, GO-2026-7038, GO-2026-7037), so pre-commit accepts commits that stage Go files again.

### Changes
- **Toolchain**: go1.27.4 to go1.27.5. The `go` floor stays at 1.26.0.
- **Modules**: `golang.org/x/net` v0.60.0 to v0.64.0, with the versions it requires: x/sys v0.50.0, x/term v0.48.0 and x/text v0.44.0.
- **`CLAUDE.md`**: names the new toolchain, and the notification command uses `~`.
- No Go source changes.

### Notable
- The pre-commit hook does not scan a commit that stages only `go.mod` and `go.sum`, and CI never runs the scan. This task ran it by hand; the gap is in the backlog.
- go-git stays at v5.19.1, which has two vulnerabilities that dcfh's code does not reach (GO-2026-6213, GO-2026-6214; fixed in v5.19.2).

### Retired Backlog Items
#### Move to Go 1.27.5 and x/net v0.64.0 for four vulnerabilities

<!-- UID: oFZ6DCUnhIdIXlCEk6jk0A -->

govulncheck fails with go1.27.4: GO-2026-7052 (net/http http2, also golang.org/x/net v0.60.0), GO-2026-7039 (mime/multipart), GO-2026-7038 (encoding/json, reached from ServeWire and ParseEntryFromJSON) and GO-2026-7037 (net/http). Fixed in go1.27.5; GO-2026-7052 also needs golang.org/x/net v0.64.0. Until then .githooks/pre-commit refuses every commit that stages Go files. Update the toolchain line in go.mod, the dependency and the versions named in CLAUDE.md.

## Task 35: Update CwF to v2.0.328

### Status: Complete (2026-12-20; about 1.8 active hours measured by CwF, estimate 3–5)
### Impact: Upgrades the vendored CwF tooling from v1.1.201 to v2.0.328, which brings sealed review and git hook parts. No product code changes.

### Changes
- **CwF trees**: laid down by `cwf-manage update` (read-tree) and proved equal to the release commit.
- **`.githooks/pre-commit`**: calls the CwF hook dispatcher before the early exits, and again after re-staging Go files.
- **`implementation-guide/cwf-project.json`**: `max-lines-exclude-paths` becomes `exclude-paths.cap`; `source-management` and the empty `wf_step_config` are removed.
- **`.claude/settings.json`**: new CwF hooks and deny rules; the stale verdict-guard hook is removed.
- **`CHANGELOG.md`** repaired for the stricter `backlog-manager`: Task 14's two entries merged, and the Status and Impact of 3.1, 3.2 and 3.3 moved back from Task 3. Older entries in both files gained UIDs.
- **Task 35** is in CwF format v2.2. Tasks 1–34 stay on v2.1.

### Notable
- The plans, the upgrade commit and the migration were not reviewed by the exec reviewers: the owner's start seal covers them. The CwF trees were checked against the release instead.
- govulncheck fails on go1.27.4, so pre-commit refuses commits that stage Go files until the Go 1.27.5 task lands. The owner accepted this.
- A first attempt at this task, on v2.0.320 to v2.0.322, was deleted because its reviews could not be closed.

### Retired Backlog Items
#### Configure security.review.test-paths to exclude upstream-shipped CWF directories

<!-- UID: X0eadGbbYfwHd2VSnR5xyw -->

The exec-phase security-review changeset helper (T168 in CWF v1.1.168) caps the review at 500 production-weighted lines, where "production" means added+deleted lines outside any `security.review.test-paths` glob in `cwf-project.json`. This repo currently declares no `test-paths` patterns, so every line counts as production — including upstream-shipped CWF content laid down by `cwf-manage update`. Task 5's f-exec and g-exec both recorded `error: cap exceeded: 1632 production lines > 500` for this reason, even though the actually-new-in-task surface was tiny (settings.json hook entries + .cwf/version + workflow MD). **Task 9 (v1.1.169→v1.1.177 upgrade) is a second data point** — f-exec `1759` / g-exec `1906` production lines, an even-purer case where the *only* consumer-authored surface was `.cwf/version` + the task's own workflow MD.

**Caveat surfaced by Task 9 (weigh before implementing):** the (renamed) `security.review.max-lines-exclude-paths` only discounts paths from the *cap count* — the **full changeset is always emitted to the subagent regardless of the cap**. So adding `.cwf/**` et al. to the exclude list would, for a *pure* CWF-upgrade task, flip its disposition from "cap exceeded → error → subagent skipped" to "cap not reached → subagent **invoked on the entire vendored delta**" (reviewing all of upstream's source change). For a pure upgrade the current error/skip outcome — backed by the deterministic `cwf-manage validate` (sha256 + perms) integrity gate — may be preferable to spending a subagent pass on upstream-vetted code. The config fix is best-aimed at *mixed* tasks where CWF laydown is incidental to consumer-authored work; the two cases deserve separate consideration.

**Task 14 (v1.1.177→v1.1.183 upgrade) empirically confirms the caveat.** This repo *already* lists `implementation-guide/**` in `max-lines-exclude-paths`, yet both exec phases still tripped the cap (1302 / 1305 production lines) on the vendored `.cwf/` delta alone. The user chose to raise the cap once per phase (`--max-lines=5000`, no persistent config) and let the `cwf-security-reviewer-changeset` subagent review the full delta — outcome `no findings` both phases, at ~95–100k subagent tokens each. So the Task-9 prediction is now observed fact: excluding `.cwf/**` would route every CWF self-upgrade through a full subagent pass over upstream-vetted code at real token cost. Decision still pending: for *pure* upgrades the cheap deterministic `cwf-manage validate` gate may be preferable; reserve the exclude for *mixed* tasks.

**Task 29 (v1.1.189→v1.1.201 upgrade) is the fourth data point.** Both exec phases exited 2 (`1384 production lines > 500`) on the relaid `.cwf/**` delta — consistent with Tasks 5/9/14. Handling differed from Task 14: rather than raise the cap and spend a full subagent pass on upstream-vetted code, Task 29 built a **55-line inter-repo-only changeset** (`.claude/settings.json` + `.gitignore` + `CLAUDE.md`) and reviewed *that* with `cwf-security-reviewer-changeset` → `no findings`, recording the mechanical exit-2 verbatim alongside the scoped verdict. This is the cheapest defensible option for a *pure* upgrade (it reviews exactly the consumer-authored surface) and reinforces the standing decision: reserve any `.cwf/**` exclude for *mixed* tasks; pure upgrades are better served by the scoped review + the deterministic `cwf-manage validate` integrity gate than by routing the whole vendored delta through a subagent.

Scope when picked up:
- Add `security.review.test-paths` to `implementation-guide/cwf-project.json` covering upstream-shipped CWF directories (candidate patterns: `.cwf/**`, `.cwf-skills/**`, `.cwf-rules/**`, `.cwf-agents/**`, `.claude/skills/**`, `.claude/agents/**`).
- Verify the cap measures only consumer-authored code by re-running `security-review-changeset --max-lines=500` against a CWF-upgrade-shaped changeset.
- Document the conscious decision that consumer overrides under `.claude/` (if any) are reviewed only when they sit *outside* these prefixes.

Rationale: the cap is a useful gate for consumer-authored code, but tripping it on upstream-vetted laydown content is noise that masks signal. The fix is configuration, not code.

Identified in: Task 5 retrospective.

<!-- Note: Superseded, not implemented. CwF no longer has `test-paths`, and since CwF Task 309 the review sets aside vendored files that match the release exactly. -->

## Task 34: Reduce update RSS memory usage

### Status: Complete (2026-12-06; 2026-11-14 to 2026-12-06 calendar, estimate 4–6 days). Delivered as subtasks 34.1–34.4; 34.5 and 34.6 not needed.
### Impact: Peak RSS on the Task 33 corpus (2.25M entries, `main.idx` ≈ 570 MB) falls from 2.2× to 0.04× `main.idx` for fresh update and from 4.2× to 0.30× for incremental update; status is 0.32–0.75×. `majflt` unchanged; wall time within run-to-run spread.

### Changes (via subtasks; detail in the entries below)
- 34.1: global `--meta-dir` honoured by every subcommand.
- 34.2: `Stats()` no longer reloads the index after update.
- 34.3: streaming merge-iterator with drop-behind for update and status.
- 34.4: measurement decided milestones 5 and 6 against building them.

### Notable
- Whole-task security review exceeded the 500-production-line cap; each subtask was reviewed separately.
- Follow-ups in BACKLOG: stream `cache.idx`, the status `--json` end-of-run spike, a lower default GOGC.

## Task 34.4: Re-measure idle heap after streaming merge

### Status: Complete (2026-12-06, about 0.5 day; estimate 0.5 day). Discovery subtask of Task 34. No product code change.
### Impact: Decides Task 34 milestones 5 and 6 on measurements from the Task 33 corpus (go1.27.4), so 34.5 and 34.6 are not needed.

- **Milestone 5 (return freed heap to the OS) is not built.** Idle heap at the peak is 96.5 MiB for incremental update and 92.2 MiB for clean status, above the 0.1× `main.idx` threshold, but it is GC headroom, not garbage left between phases. `GOGC=50` cut peak RSS by 15–26 % on three shapes but added 9 % wall time to fresh update; `GOMEMLIMIT=320MiB` made three shapes worse. The trial was inconclusive.
- **Milestone 6 is re-scoped.** Only status with changes still builds a skiplist from a loaded index: the cache, 47.5 MB (19 MB of keys). Streaming `cache.idx` would remove all of it.

### Changes
- **Harness** (task `tools/` only): `rssprobe-34.4.patch` adds a commit-pinned binary check, `status` runs, cache-write checks, smaps on every tick, and peak-adjacency and gap checks; `measure.sh` drives setup and the four run shapes.

### Notable
- Removes the BACKLOG entry "Return freed heap to the OS between update phases", and moves "Zero-copy skiplist keys for mmap-backed entries" to Very Low.
- Adds BACKLOG entries "Stream cache.idx through the sorted-refs iterator", "Find and remove the status --json end-of-run memory spike" and "Evaluate a lower default GOGC for update and status".
- The status-with-changes peak (about 400–420 MiB) falls in the last ~100 ms, while the 23.6 MB `--json` output is produced.

## Task 34.3: Streaming merge-iterator for update and status

### Status: Complete (2026-12-06, under 1 day; estimate 2–3 days). Subtask of Task 34.
### Impact: Update and status now compare against a cursor merge over the mapped `main.idx` and `cache.idx`, releasing pages behind the cursor, instead of building a skiplist. Peak RSS on the Task 33 corpus (2.25M entries, 570 MB index):

- incremental update: 1647 → 162 MiB;
- status with 10 % changed: 2962 → 407 MiB;
- clean status: 2642 → 176 MiB;
- fresh update: unchanged at about 24 MiB.

Output is byte-identical to the baseline.

### Changes
- **`pkg/index.go`**:
  - `dropPages` releases pages with `MADV_DONTNEED`, in 8 MiB windows, under the read lock. Only read-only file mappings are released.
  - The checksum and entry parse release pages behind them as they go.
  - `Index.Sorted` records whether paths are strictly ascending.
- **`pkg/iterator_sorted_refs.go`**: adds `sortedRefsIterator`, which releases pages behind its cursor, and `mergeIterator`, in which the overlay wins on equal paths and errors persist on later calls.
- **`pkg/index_loading.go`**, update and status:
  - add `mainIterator`, `overlayCache` and `mainCacheIterator`;
  - `OpenRef` routes `main`, `cache+main` and `fs-scan` to iterators;
  - `refreshFsScanCache` no longer reloads `main.idx`.
- **`MetaStore.Length()`** counts `len(Refs)` for a sorted index.
- **Diff results** clone each path as it is recorded. `detachResult` is removed.
- **Index files are only ever replaced by rename:**
  - `NewTempIndexWriter` removes the old temp, then opens with `O_EXCL`;
  - `PopBackup` restores through a temp file and a rename;
  - `ListBackups` skips metadata that names a file outside its backup directory.
- **Tests:** TC-1…TC-15, using pagemap residency, A/B equivalence, corruption, cancellation and in-place-writer checks. Also `TestLengthMatchesSkiplist`, `TestPopBackupIgnoresPlantedTempSymlink` and `TestPopBackupRefusesBackupOutsideStack`.

### Notable
- Retires the BACKLOG entries:
  - "Streaming merge-iterator for the update/status comparison side";
  - "Sorted-slice iterator instead of skiplist for read-only loaded indices";
  - "Release or drop-behind retained read-only index mappings";
  - "Path-scoped update still reloads main.idx in refreshFsScanCache".
- Fixes a baseline defect. A run starting in the same second as a leftover `cache-<ts>.idx` truncated that file while it was mapped.
- An index that is unsorted or has duplicate paths still goes through the skiplist.
- Incremental wall time 7.3 → 8.1 s median, within the run-to-run spread (6.2–9.5 s).

## Task 34.2: Stop Stats() reloading the index after update

### Status: Complete (2026-12-06, under 1 day; estimate 0.5 day). Subtask of Task 34.
### Impact: `dcfh update` no longer reloads the `main.idx` it has just written in order to report its totals. On the Task 33 corpus (2.25M entries, 570 MB index):

- fresh peak RSS: 1.19 GB → 25 MB;
- incremental peak RSS: 2.35 GB → 1.65 GB.

### Changes
- **`pkg/pipeline_update.go`**:
  - `runWriteStage` counts file count and total size from the serialised entries.
  - `promoteMainIndex` and `discardMainIndexTemp` replace the rename tail.
  - A failed rename returns `*indexRetainedError`. A vanished temp is now a hard error; before, it returned nil.
- **`pkg/repo_local.go`**: `Apply` uses the pipeline totals instead of `ms.Stats()`. A retained index becomes a warning in `UpdateResult.Warnings`.
- **`cmd/dcfh/update.go`**: the warning is printed on stderr, sanitised, and appears in `--json` as `warnings`. The tree is skipped and the exit code stays 0.
- **Tests:** `TestUpdateTotalsMatchStats`, `TestApplyDoesNotReloadMainIndex`, `TestApplyRenameFaultWarns`, `TestApplyVanishedTempFails` and `TestRenderUpdateResult`.

### Notable
- Retires the BACKLOG entry "Stats() after update reloads the new index".
- Re-scoped the remaining RSS work into "Streaming merge-iterator for the update/status comparison side".
- Added four BACKLOG findings:
  - path-scoped update writes only the in-scope entries;
  - the `refreshFsScanCache` reload;
  - the swallowed status cache rename;
  - an exit code for warnings.

## Task 34.1: Honour global --meta-dir in subcommands

### Status: Complete (2026-11-14, under 1 day; estimate 0.5 day). Subtask of Task 34.
### Impact: `dcfh --meta-dir <ext> update` now reads and writes only `<ext>`. Before, it wrote to whichever repo the cwd discovered, and failed outside a repo.

### Changes
- `cmd/dcfh/update.go`: `RunE` resolves the repo after `resolveScopes` and `finaliseRootFlags`, the order `status`, `diff` and `dupes` already use. A single run also no longer mixes the cwd repo with `<ext>/config`.
- `cmd/dcfh/common.go`: a comment on `findDcfhRepo` stating the ordering rule for `DisableFlagParsing` commands.
- `cmd/dcfh/meta_dir_cli_test.go`: `TestGlobalMetaDirHonoured` covers `update` (flag before and after the subcommand, a cwd outside any repo, a missing meta dir) and `status`/`dupes` in both flag positions. Every case asserts the cwd repo's index bytes are unchanged.

### Notable
- Narrower than the BACKLOG entry, which this retires ("Global --meta-dir ignored by update, status, diff and dupes"). Only `update` was wrong; `status`, `diff` and `dupes` already honoured the flag.
- A missing `--meta-dir` reports `repository not found: <path> does not exist`. `ResolveRepository` doesn't stat the directory, so the failure comes when the repository is opened.

## Task 33: Discovery — dcfh update RSS memory usage

### Status: Complete (2026-11-14, 1 day; estimate 1–2 days). Top-level discovery task; no decomposition signals.
### Impact: No product change. Explains the multi-GB RSS of `dcfh update` on a 570 MB `main.idx` (2.25M entries): incremental peak 4.2× index size, fresh 2.2×. Six ranked fixes are now in BACKLOG.

### Changes
- `implementation-guide/33-…/tools/rssprobe.go` (`//go:build ignore`): an RSS and pprof harness. It generates a synthetic repo, saves and restores meta dirs, samples `/proc` with live pprof, attributes RSS against smaps and MemStats, and guards the test bed.

### Notable
- Peak attribution (multiples of index size):
  - retained read-only mappings 2.0×
  - idle heap 1.1–1.3×
  - skiplist keys 0.44× and nodes 0.38×
  - Refs 0.07×
- `Stats()` reloading the new index after update causes most of the fresh peak and the final incremental spike.
- Found a bug: the global `--meta-dir` is ignored by `update`, `status`, `diff` and `dupes` (`DisableFlagParsing`). It wrote the read-only test bed during measurement; the originals were restored exactly from verified saves. The BACKLOG entry is Very High.
- BACKLOG: new fix entries, plus a rule that sorted-ref views are used only by read-only consumers, chosen by an access mode the caller declares. The MADV_COLD entry is folded into "Release or drop-behind retained read-only index mappings".

## Task 32: Unify status onto the generic diff engine

### Status: Complete (completed 2026-11-14, planning opened 2026-08-12; implementation and testing ran in about two sessions against the `<1 day` estimate, so it overran). Top-level feature. It met 3 of the decomposition signals, but was kept as one task because the concerns land in a single route.
### Impact: `dcfh status` and `dcfh diff` now run through one route (`runDiffLike`), and bare `dcfh diff` is byte-for-byte `dcfh status`. `diff` picks up the status flag surface. The task also fixes a segfault in `dcfh diff main <path>.idx` that is present in shipped code. The on-disk format is unchanged. Two library signatures change (see below). The toolchain moves to go1.27.4, and the `go` floor to 1.26.0.

### Changes
- **Segfault fix (KD12)**: `dcfh diff main <path>.idx` read freed memory. File refs now go through the memoised `loadIndexShared`, and their results are detached (`strings.Clone`) before the mapping can go away. An arbitrary `.idx` stays mapped for the `MetaStore`'s lifetime. Two spellings of the same path get two mappings. A directory, FIFO or device given as a ref is now rejected with a clear error. A missing file's inner error now reads `stat <p>`; `errors.Is(err, fs.ErrNotExist)` is unchanged.
- **Ref vocabulary**: `filesystem` is now an alias for `fs-scan`, so a file literally named `filesystem` needs `./filesystem`. `--json` labels show `filesystem` as `fs-scan`; paths and tags are echoed unchanged. `dcfhfind` and `Fix` now reject virtual refs with a clear error. Previously `dcfhfind cache+main` failed with an empty-path error.
- **`dcfh diff`**: gains the filter flags, `--print`/`--ignore` scope markers, `--no-ignore-file` and `--interactive-tree`. The tree works for any ref pair and shows the right-hand ref. The `left..right` range form is CLI-only and keyword-only: an argument containing `/`, including a snapshot tag with `/`, is not a range, so use the two-argument form. When the right-hand ref is cheaper to open it now opens first (`os.SameFile`), and `fs-scan` on both sides is rejected.
- **`snapshot status --vs`**: now accepts any ref from the vocabulary, checked against an explicit allow-list. A typo, `scan`, `all`, a path or an empty value is rejected with a message listing the vocabulary.
- **Scope markers**: a root flag inside a `--print`/`--ignore` tail segment used to be silently dropped. It is now rejected.
- **Library**: `Repo.PostRunTree` gains a variadic `...TreeOption` (`WithTreeRef`). Callers compile unchanged, but **external `Repo` implementers must add the parameter**. The design said otherwise, which was wrong. `DiffRequest.Paths` is removed. `repoCore.Diff` is now a thin alias over `DiffRefs`, which folds in `VerboseEnter` and `CleanStatus`.
- **Rendering**: both human renderers sanitise entry paths with `SanitiseLabel`.
- **Snapshot IDs**: `ResolveSnapshotID` takes the exact-ID shortcut only for a single path component other than `.` or `..`. Before this, `snapshot:../../x` could resolve outside `MetaDir`. Tags containing `/` still resolve through the tag lookup.
- **Toolchain**: go1.27.4, `go` floor 1.26.0 (`golang.org/x/net` v0.60.0), and go-git v5.19.1 (GO-2026-5496).

### Notable
- **Tests**: 1348 test lines added. Coverage went from 67.3% to 69.0% in `pkg` and from 23.2% to 32.6% in `cmd/dcfh`. Each fix was mutation-checked: removing the clone, the ordering or the snapshot guard makes its test fail. A baseline worktree reproduced the SIGSEGV before the fix.
- **Security**: the changeset was larger than the review helper's cap, so the review was run manually. It found one low issue, the snapshot-ID escape, which is fixed in this task.
- **Accepted residuals**: a mapped `.idx` truncated in place raises SIGBUS. Under `--interactive-tree` that leaves the terminal in raw mode until `reset`. A file ref that changes between the diff and the tree open gives a tree from a newer revision than the report.
- **Follow-ups (BACKLOG)**: nine items:
  - per-call override leak on a reused `Repo`
  - a swallowed override error
  - inert `.dcfh/config` defaults
  - deprecating `DiffRequest`
  - memo and fd retention
  - the `OpenRef` closer
  - `LoadIndexFileMmap`
  - the SIGBUS raw terminal
  - `RefTypeScan` containment

## Task 31: Format sizes with SI-correct kB not KB

### Status: Complete (completed 2026-07-04, ~1 session vs the `<1 hour` / Low estimate — within estimate). Top-level bugfix; 0 decomposition signals. Reported from live `dcfh dupes --fs-dedupe` output printing `9.4 KB`.
### Impact: Human-readable byte sizes now use the SI-correct lowercase kilo prefix (`kB`) instead of `KB`, across every output path — `dcfh dupes`/fs-dedupe, `status`/`update` summaries and interactive tree, and `snapshot` verbose logging. Larger units (`MB`/`GB`/…) and the `B` base unit are unchanged. Display-only: no on-disk format, config, or flag change, and `ParseHumanSize` is untouched (it upper-cases input, so `kB`/`KB`/`k`/`K` all still parse). 3 one-character production edits + 3 regression tests.

### Changes
- **Root cause — three duplicate formatters**: the kilobyte label is produced by three byte-identical implementations that had drifted; the bug lived in all three. Fixed each: `FormatHumanSize` units table (`pkg/human_size.go`, `"KB"`→`"kB"`; TUI + hash progress), `formatFileSize` (`cmd/dcfh/common.go`, `"KMGTPE"`→`"kMGTPE"`; the reported fs-dedupe/status path), and `formatSize` (`pkg/snapshot.go`, same; snapshot verbose path).
- **Plan-review catch**: the manual survey found two formatters; three of the four design/impl plan-review subagents independently surfaced the third (`formatSize`), which would otherwise have been left printing `KB` on the snapshot path and re-reported.
- **Tests**: new `pkg/human_size_test.go` (`FormatHumanSize` `kB` + boundary; `ParseHumanSize` decoupling pin), new `cmd/dcfh/common_test.go` (`formatFileSize`), extended `pkg/snapshot_test.go` (`formatSize`). Each pins `kB` at 9400 bytes and the k→M boundary (1024→`kB`, 1048576→`MB`), covering both the divide-loop and `bits.Len64` unit algorithms.

### Notable
- **End-to-end verification**: beyond unit tests, `dcfh snapshot create -vv` on a 60-file repo rendered `Copying main.idx (9.0 kB)` — confirming the fix through the real CLI, not just the formatter functions.
- **Security**: both exec-phase `cwf-security-reviewer-changeset` runs → **no findings** (display-only literal change; no injection/secret/env/prompt surface).
- **Follow-up (BACKLOG, Low)**: consolidate the three duplicate formatters into one. Deferred because it is *not* a no-op — the divide-loop and `bits.Len64` implementations must be parity-checked across the 1024-boundary before the duplicates can be deleted.

## Task 30: Graceful interrupt when storage stalls hash workers

### Status: Complete (completed 2026-06-21, ~2.75h wall-clock vs the `<1 day` / Low–Medium estimate — within estimate). Top-level bugfix; 1 decomposition signal (independence only — both fixes ship together). Triggered by a live incident: a btrfs volume on a budget SATA SSD stalled mid-`dcfh status`, and ^C could not break the hang.
### Impact: `dcfh` now exits promptly on Ctrl-C when a hash worker is parked in a slow/erroring `file.Read()`, instead of hanging behind the stalled pipeline. Two independent fixes; 72 insertions / 17 deletions across three production files. No on-disk format change, no config/flag surface, no CLI behaviour change beyond the new prompt-exit path and a second-^C force-quit escape. Honest hard-limit caveat retained: neither fix interrupts a thread genuinely stuck in uninterruptible D-state — they convert "infinite hang" into "exits as soon as the kernel releases the thread".

### Changes
- **Defect 1 — pipeline join (`pkg/hash_pool.go`)**: `hashPool.Run` now moves `wg.Wait()` into a goroutine closing a `done` channel and `select`s `done` vs `ctx.Done()`. On cancel it returns `ctx.Err()` and leaves `hp.output` **open** — a late-returning worker still selects on `ctx.Done()` in its send, so there is no send-on-closed; the only consumer has already returned on ctx. Safe because dcfh is a one-shot CLI (process exit reaps the abandoned worker); the inline comment carries the long-lived-consumer caveat.
- **Defect 2 — signal escalation (`cmd/dcfh/root.go`)**: replaced single-shot `signal.NotifyContext` with `context.WithCancel` + `signal.Notify` on a buffered(≥2) channel driving a new pure `handleSignals(sigCh, cancel, notify, exit)`. First signal cancels + prints `interrupting… press Ctrl-C again to force-quit`; second `os.Exit(130)`. `setupSignalContext` keeps its signature, so `dcfh.go` wiring is unchanged.
- **Test-seam hardening (`pkg/io_seam.go`)**: `hashPreReadHook` moved from a plain `func(string)` var to `atomic.Pointer[func(relPath string)]` — a `-race` correctness fix forced by defect 1 (an abandoned worker can read the seam after `runUpdate` returns, racing test teardown). Production value stays `nil`, never assigned outside `_test.go`; the index-write-override invariant is preserved.
- **Tests**: new `pkg/hash_pool_cancel_test.go` (TC-1, parks a worker on a non-ctx release channel, cancels, asserts return-not-hang); extended `cmd/dcfh/signal_test.go` (TC-2/TC-3, two-stage `handleSignals` over fake channel + capturing exit); `pkg/fault_inject_test.go` `withHashPreReadHook` rewritten to atomic store/restore.

### Notable
- **All 5 success criteria met**: SC1 (TC-1 returns, not hangs), SC2 (two-stage signal; `handleSignals` 100% cover), SC3 (TC-4 — `main.idx` intact at 80104 bytes after mid-update interrupt), SC4 (no send-on-closed under `-race`), SC5 (build + plain + race + `golangci-lint` 0 + `govulncheck` 0).
- **Exec-time `-race` regression (deviation D1)**: defect 1's abandon-on-cancel silently revoked the latent "`runUpdate` returns ⟹ all workers quiesced" invariant that `TestScanEdge_MidScanCancel` leaned on, surfacing a hard `-race` failure (pre-change passes 3/3, post-change fails ~2/3). Diagnosed and fixed within the phase via the atomic seam; a `ctx` pre-check was considered and rejected (narrows but cannot eliminate the race — no happens-before). Lesson: an abandon-on-cancel design revokes the join⟹quiesced guarantee test harnesses rely on; any test-controlled global a leaked worker can still touch must be synchronised even when the production value is inert.
- **Security**: both exec-phase `cwf-security-reviewer-changeset` runs → **no findings**. Two category-(e) pattern-risks (abandon-worker goroutine leak; force-exit-on-2nd-signal bypassing deferred cleanup) are safe under the one-shot-CLI + atomic-rename invariants and documented inline.
- **Out of scope**: write-path/`fsync` D-state stalls (the same FS stall can park the write stage) — operator-owned, partially addressed by the separate "Chunked index writes (cap bytes-per-writev)" BACKLOG item (Medium, from the same incident triage).

## Task 29: Upgrade CwF from v1.1.189 to v1.1.201

### Status: Complete (completed 2026-06-14, ~1.25h wall-clock vs the `<1 day` / Low estimate — within estimate). Top-level chore; 0 decomposition signals.
### Impact: Bumps vendored CWF tooling `.cwf/` from v1.1.189 → v1.1.201 (`cwf_sha=2933eba8…`, read-tree) and reconciles the inter-repo integration surface. No Go code touched; no on-disk format change. The user-visible delta in *this* repo is confined to `.claude/settings.json` (hook reshape + one new hook), `.gitignore` (+1 defensive line), and the relaid `.cwf/**` tree.

### Changes
- **Upgrade (`db226f1b`)**: `cwf-manage update v1.1.201` read-tree laydown → single non-merge commit. Tool tightened script/lib perms (0700→0500, 0600→0444 — v1.1.201's stricter posture, enforced by `cwf-manage validate`) and removed legacy `.cwf/utils/*.md`.
- **`.claude/settings.json` (Task 195 + Task 201 migration)**: the legacy dead `PreToolUse matcher=="UserPromptSubmit"` group was reshaped — the rules-inject command (`cat .cwf/rules-inject.txt 2>/dev/null || true`) moved **byte-identical** to a proper top-level `UserPromptSubmit` hook; one new `PreToolUse/Bash` group invokes `pretooluse-bash-tool-check` (timeout 5), plus its minimal allowlist entry `Bash(.cwf/scripts/hooks/pretooluse-bash-tool-check)` (no `:*`).
- **`.gitignore`**: +1 line `.cwf/tool-check/*/settings.local.json` (the gitignored operator-local live-rules path for the new hook). `CLAUDE.md`: no diff.

### Notable
- **All 5 success criteria met**: version recorded, single non-merge commit (linear history), `cwf-manage validate` clean, workflow helper + `security-review-changeset` ran clean against the task baseline, no untracked/unexpected files.
- **Testing**: TC-1…TC-7 all PASS plus full regression (`make build` all three binaries + `go test ./pkg/... ./cmd/...` green — upgrade touched no Go paths).
- **Security scope (per user instruction)**: CWF internals were *out of scope* (3 prior upstream reviews); this task's review checked only the inter-repo surface. The `cwf-security-reviewer-changeset` agent reviewed a scoped 55-line `settings.json`/`.gitignore`/`CLAUDE.md` changeset → **no findings** (fail-open/inert/timeout-bounded Bash hook, minimal perm grant, rules-inject byte-identical, defensive gitignore).
- **Cap mismatch (4th data point)**: both exec-phase `security-review-changeset` runs exited 2 (`1384 production lines > 500`) because relaid `.cwf/**` counts as production. Handled with the scoped in-scope review rather than a `--max-lines` raise. This is the same upstream-laydown-vs-cap mismatch tracked in the open BACKLOG item (Tasks 5/9/14); Task 29 appended as a further data point.

## Task 28: Fix primitive + dcfhfix restructure (coordinating parent)

### Status: Complete (completed 2026-06-14, ~3 days wall-clock across plan+subtasks+integration, far under the ~1.5–2 week / High estimate; variance ≈ −75%). Top-level task; decomposed into 28.1/28.2/28.3 (4/5 decomposition signals).
### Impact: Completes the `Repo` library primitive set with the symmetric `Fix` primitive (fsck-shaped counterpart to `Filter`), relocates the bounds-checked repair helpers from `cmd/dcfhfix` into `pkg/`, reduces dcfhfix to a thin CLI→`FixRequest` translator, and re-lands the v0.7 recovery write path as a multi-source `recovery-rebuild` Fix op. No on-disk format change; dcfhfix CLI surface behaviour-preserving. The parent itself is a **coordinating/integration** task — it adds **zero production lines**; all production code landed via the three subtask squashes.

### Changes (integration only — subtask entries below carry the production detail)
- **Integration only** — assembled the three subtask squashes onto one branch with linear history (ff-only, no merge commits): `fb504037` (28.1) → `00d840e8` (28.2) → `dee32b48` (28.3). The parent's working phases verify the whole rather than author new code.
- **f-implementation-exec**: LSP symbol-coexistence check (no collision/import cycle), clean build of all three binaries, full gate green, SC1–SC5 each mapped to a landed/tested symbol, dcfhfix translator round-trip smoke.
- **g-testing-exec**: union regression gate (IT-1…IT-5 all PASS) — pre-existing dcfhfix/recovery suites + new `fix_*`/`fix_recovery_*` suites pass in one run; `-race -d=checkptr=0` exit 0; 460 test functions.

### Notable
- **Success criteria SC1–SC5 all met** on the assembled branch: `Repo.Fix` + single `RunFix` engine; fsck helpers in `pkg/` + thin translator (no behaviour change); multi-source recovery rebuild with mutual-exclusion + library-only confinement guards; both fsck modes (auto-fix new-file write; manual deferred fail-closed); existing tests pass + new coverage in one run.
- **−75% time variance**: decomposition into three tightly-scoped, independently-shippable subtasks (each beating its own estimate) drove the under-run; the parent's integration phases added no code.
- **Security**: each subtask changeset reviewed under-cap with `no findings` (28.3) or focused-surface review standing in for an over-cap split (28.1/28.2). The parent union (3732 production lines) trips the 500-line `cwf-security-reviewer-changeset` cap by construction — recorded as the expected exit-2 `error` in f/g, not a skipped review (the parent adds no new surface). `golangci-lint`(0) / `govulncheck`(0) on the assembled whole.
- **Process recommendation**: the changeset security-review cap is a poor fit for a coordinating parent (anchored at the pre-decomposition baseline, it always diffs the union); it should anchor at the last child squash so the parent diff is empty. Captured in j-retrospective.md.

### Retired Backlog Items
#### Phase 1b-2: Fix primitive + dcfhfix restructure

<!-- UID: TecwlB9cSMWOtfHO6xmmjw -->

Phase 1b landed the Filter primitive and moved the find DSL behind
`Repo.Filter`. The symmetric Fix primitive (`Repo.Fix(FixRequest) → FixResult`)
and the dcfhfix migration were deferred.

Why deferred: dcfhfix is analogous to `fsck`. The rest of dcfh trusts the
on-disk format — parse errors are fatal — whereas dcfhfix explicitly assumes
an index may be corrupt and must still make forward progress (bounds-checked
field reads via `pkg/format.SafeEntry`, entry-by-entry validation via
`ValidatedEntry`, backup-stack rollback). Reshaping that around a batch-mode
`FixRequest{commands}` primitive is a different workflow from the Diff/
Apply/Filter path and warrants its own design pass.

Why medium, not high: given dcfh's scan speed, the pragmatic recovery in
most situations is `rm -rf .dcfh && dcfh init . && dcfh update` (or `dcfh
status` for a dry view). That short-circuits the need for targeted repair
in the common case. `dcfhfix` remains useful for forensic/audit scenarios
where the index is the evidence and reinitialising would destroy state,
but that's a narrower use case than daily operation.

Scope when picked up:
- Define `FixRequest{IndexSelector, Commands, DryRun, Backup}` and
  `FixResult{RepairsApplied, EntriesDiscarded, BackupID}` as batch-mode
  encodings of the current interactive subcommands (header show/edit,
  entry show/edit/append/remove/resort, fixes list/pop/discard/clear).
- Move the fsck-shape helpers (`ValidatedEntry`,
  `processEntriesWithWorkflow`, backup stack) from cmd/dcfhfix into
  pkg/ so the Repo implementation can drive them. (The bounds-checked
  accessor is already done — Task 3.1 moved it to `pkg/format.SafeEntry`.)
- Add `Repo.Fix` to the interface; `localRepo.Fix` delegates to the
  moved helpers. Interactive dcfhfix subcommands translate CLI input
  into one or more `FixRequest` batches.
- Two operating modes, mirroring the historical evolution of `fsck`:
  per-entry interactive (ask once per change, the legacy default) and
  auto-fix (apply all safe repairs in one shot). Auto-fix is safe by
  default *because* the entry below makes `dcfhfix` write to a new
  index file rather than overwriting — there is no in-place mutation
  to roll back, so "auto" doesn't carry the historical risk it had
  with on-disk filesystems.
- Land the v0.7 recovery write path here too. Rebuilding `main.idx`
  from whatever combination of `main.idx` / `cache.idx` /
  timestamped-cache files is readable is conceptually a Fix batch
  with a multi-source `IndexSelector`. The orchestration shell in
  `pkg/recovery.go` was deleted in the ARCHITECTURE-IMPROVEMENTS
  item #4 cleanup; the validation/processor and snapshot helpers
  that survived are reusable from this work.
- Preserve existing dcfhfix tests (main_test.go, options_test.go).

Dependency: none blocking — Phase 2 (audit mode) does not need Fix since
the remote host holds no dcfh state to repair.

<!-- Note: Done by Task 28: `Repo.Fix` and `RunFix` exist, and `dcfhfix` uses them. -->

## Task 28.3: Multi-source recovery rebuild

### Status: Complete (completed 2026-06-13, ~1 day, under the 2–3 day / High estimate). Subtask of Task 28 (Fix primitive + dcfhfix restructure); lands on the parent 28 branch. Completes parent Task 28.
### Impact: Lands the v0.7 recovery write path as a multi-source `recovery-rebuild` Fix op — the first real consumer of the 28.2 `Repo.Fix` batch path. Rebuilds `main.idx` from a precedence-ordered merge of surviving sources (timestamped caches newest→oldest > `cache.idx` > `main.idx`) through the single-writer atomic path, gated by an empty-merge guard, a mandatory pre-recovery snapshot with fatal readback, and fault-injection-proven atomicity (closes parent FR8/AC5/NFR5). Library-only (`writeRoot != ""` asserted — structurally off the unconfined CLI exemption); no on-disk format change; no CLI surface change.

### Changes
- **M1 (864295e6, merge core)**: `pkg/fix_recovery.go` — `orderedSourcePaths` (precedence ladder; every candidate `confineWriteDest`-checked to MetaDir before any open; `Lstat`-rejects non-regular leaves) and `mergeSourcesIntoEntries` (per-source read via `collectForEdit` with an empty pathSet — keep-all + truncation-tolerant; union-by-path keep-first; tombstone-drop; sort; returns `contributing` sources for the readback).
- **M2 (864295e6, RunFix recovery branch)**: `FixOpRecoveryRebuild` const (write-by-omission, out of `fixOpMutatesIndex`) + an op-gated batch branch in `pkg/fix_run.go` lifting the single-ref guard; `runRecoveryRebuild` sequence — `writeRoot != ""` assert → order → merge → empty-guard → dry-run short-circuit → `createPreRecoverySnapshot` + fatal `verifyRecoverySnapshot` readback → ctx check → confine → `writeRepairedIndex` (`EditInPlace`/`Force`; the snapshot is the backup of record, and a removed `main.idx` cannot be `PreserveOriginal`-preserved).
- **M3 (864295e6, fault-injection)**: TC-16 reuses the Task-23 `withSyncFault` seam (isolated to `writeRepairedIndex` because the snapshot copy uses `os.WriteFile`) — a sync fault leaves no `main.idx`/no `.fix.tmp`, and a clean rebuild after loads valid.
- **Tests** (`pkg/fix_recovery_test.go`, `pkg/fix_recovery_run_test.go`): TC-1…TC-16 — merge union/precedence/truncation/tombstone/sort/mixed-checksum/empty, out-of-MetaDir reject (both unit and through `Repo.Fix`), dry-run, op-mixing reject, snapshot-gate, empty-guard, ctx-cancel, fault-injection atomicity.

### Notable
- **Concrete checksum policy (refines design LD5)**: the first *contributing* source establishes the output checksum type; a later source whose header type differs is skipped with its entries counted as discards (no abort, no re-hash).
- **Verify *contributing*, not *ordered***: the snapshot readback gates only on sources that fed ≥1 entry, so a present-but-zeroed `main.idx` cannot force a false abort — resolves the AC1↔AC4 tension.
- **Documented residual (LD6)**: `verifyRecoverySnapshot` checks presence + non-emptiness, not byte-integrity, with an acknowledged TOCTOU window. Safe today (runs entirely inside the user's MetaDir, atomic rename bounds blast radius); flagged for audit if ever reachable across a privilege boundary or with an attacker-writable `recovery/`.
- **Security**: gosec floor clean (`golangci-lint run ./...`, 0 issues); `govulncheck` 0 applicable; no new gosec suppressions (reused confined paths). Both exec-phase `cwf-security-reviewer-changeset` reviews returned **no findings** — the 288-line production changeset stayed under the auto-cap (unlike 28.1/28.2), so no over-cap split review is owed.
- **Process note**: the first f-exec review saw only the 23-line RunFix branch because `pkg/fix_recovery.go` was untracked and invisible to `git diff`; staging the net-new file and re-running gave the full 288-line surface and a clean verdict.

## Task 28.2: Add the Repo.Fix primitive and re-express dcfhfix as a thin translator

### Status: Complete (completed 2026-06-13, ~1 day, under the 3–4 day / High estimate). Subtask of Task 28 (Fix primitive + dcfhfix restructure); lands on the parent 28 branch.
### Impact: Adds `Repo.Fix(ctx, FixRequest) → FixResult`, symmetric to `Repo.Filter`, giving library consumers a batch-mode index-repair primitive with write-destination confinement to `MetaDir`. dcfhfix becomes a thin translator that builds single-command `FixRequest`s and calls one shared `RunFix`; its CLI surface (subcommands, flags, help, exit codes, backup artefacts) is behaviour-preserving. The backup stack is relocated from `cmd/dcfhfix` into `pkg/` (FR3, descoped from 28.1). Out of scope: multi-source recovery rebuild (`mergeSourcesIntoEntries`, → 28.3); Manual interactive mode (deferred, returns `ErrManualModeUnimplemented`).

### Changes
- **M1 (ac4d0399, FR3, behaviour-preserving)**: relocated the backup-stack cluster into `pkg/fix_backup.go` (`BackupMetadata`, `BackupIndexType`, `BackupDir`, `CreateBackup`, `ListBackups`, `PopBackup`, `DiscardBackup`, `ClearBackups` + unexported `copyFile`/metadata helpers); `cmd/dcfhfix` imports them. Resolved a `copyFile` collision with the `recovery_test.go` duplicate (deleted, callers rebound).
- **M2 (86f54695, FR1/2/5/6, D2)**: `pkg/fix_run.go` — `FixOp`/`FixCommand`/`FixRequest`/`FixResult` types; fail-closed op classification (`readOnlyFixOps` allow-list, `default`-is-write); `confineWriteDest`/`confineWriteDir` (symlink-resolved, `hasPathPrefix`, fail-closed); `RunFix` (single-source); collect/write split (`collectForEdit/Append/Removal`); shared `capExceeded` (>100, the 101st trips). `Repo.Fix` added to the interface; `repoCore.Fix` passes `MetaDir` as the confinement root (inherited by `localRepo` + `wireRepo`). Header edits keep a surgical writer relocated to `pkg/fix_header.go` (the bulk single-writer path cannot express version/flags/signature edits).
- **M3 (3b558e69, FR4)**: dcfhfix handlers parse args → single-command `FixRequest` → `RunFix` (`writeRoot==""` = CLI explicit-subject exemption); dry-run for non-json edits short-circuits with the preview; `entry edit json` stub preserved. Deleted dead machinery (`headerFieldEditors`, `loadIndexIntoSkiplist`, `getIndexHeader`, `writeIndexWith{Modified,Custom}Header`, `EntryData`, `parseUint16`, per-handler `createBackup`).
- **Tests** (`pkg/fix_run_test.go`, `pkg/fix_header_test.go`): TC-R1 + TC-1…TC-12; confinement accept/reject both sides, fail-closed classification, cap boundary, dry-run gate, all 10 op families, `Repo.Fix` through the interface rejecting an out-of-MetaDir selector before any write.

### Notable
- **Write-destination confinement is the security deliverable (D2/NFR4)**: the `writeRoot` positional parameter encodes the CLI explicit-subject exemption such that `Repo.Fix` (always `MetaDir`) structurally cannot reach it. The focused `cwf-security-reviewer-changeset` review of the confinement surface returned **no findings**.
- **AC6 test-driven fix**: `FixResult.EntriesDiscarded` now reflects discards even on a cap-trip (collectors return partial counts on error).
- **AC5 resolved by dropping `BackupID`** from `FixResult` — `fixes-list` already exposes the equivalent.
- **Load-bearing maintenance invariant**: three `os.Create` temp writers (`writeHeaderAndEntries`, `copyFile`, `writeRepairedIndex`) are symlink-safe only because their destination is confined first — any future unconfined caller must be audited (i-maintenance.md).
- **Pre-existing limitation documented**: backup filenames are second-granularity, so same-second edits collide into one stack entry (not a regression; surfaced by `TestRunFix_FixesDiscardAndClear`).
- **Security**: gosec floor clean (`golangci-lint run ./...`, 0 issues); the CWF changeset review capped out in both exec phases (~1700 production lines > 500) — recorded `error`, with the focused confinement-surface review (no findings) standing in. A full split/manual changeset pass at landing is recommended.

## Task 28.1: Relocate fsck helpers to pkg/ and correct the dcfhfix entry writer

### Status: Complete (completed 2026-06-13, ~2 days, within the 2–3 day / Medium estimate). Subtask of Task 28 (Fix primitive + dcfhfix restructure); lands on the parent 28 branch.
### Impact: Behaviour-preserving prerequisite that unblocks `Repo.Fix` (28.2). Fixes FR9 — the broken `O_APPEND` entry writer that dropped variable-length paths — by routing dcfhfix entry edits through the production single-writer path, and relocates the fsck helpers into `pkg/` so 28.2 can build on them.

### Changes
- **M1 (8e205bd4, behaviour-preserving)**: relocated the validated-entry / entry-processing workflow / promote / parse helpers from `cmd/dcfhfix` into `pkg/` (`fix_options.go`, `fix_parse.go`, `fix_validated_entry.go`, `fix_entry_workflow.go`, `fix_promote.go`); `cmd/dcfhfix` now imports rather than defines them.
- **M2 (f6428b31, FR9)**: deleted `appendValidatedEntryToTmpIndex`/`createTempIndexWithHeader`/`finalizeTempIndex`; entry edit/append now serialise via `EntrySerialiser.Serialise` → `TempIndexWriter.WriteSerialised` → atomic rename. `newFixMetaStore` seeds the hash type from the subject header's `checksum_type` and hard-asserts `writer-type == subject-type` before write; `beScanEntryFromValidated` maps fields → v4 layout.
- **Tests** (`pkg/fix_writer_test.go`): variable-length/CJK/long-path round-trip, `checksum_type` preserved (sha1/256/512), checksum-type assertion, legacy v3→v4 upgrade, abort-discards-temp, forward-progress past a mid-stream corrupt entry.
- **Lint**: 11 `errorlint` findings surfaced by the relocation fixed with `%v`→`%w`.

### Notable
- Single-writer invariant preserved — the repair "writer" is just survivor-set serialisation; the produced index is valid-or-absent, never partial (new abort-discards-temp invariant).
- Backup stack descoped to 28.2 (user-approved); `FixEntryFlags` stays `{Quiet, EditInPlace, Force}`.
- Per-path lint carve-outs do not follow relocated code: the `cmd/dcfhfix` `errorlint` exclusion stopped applying once code moved to `pkg/`, caught only by the full `golangci-lint run ./...`.
- Security: gosec floor clean (0 issues); the CWF changeset review capped out (1804 production lines, relocation-dominated) — the net-new M2 surface was assessed manually (no new FR4 exposure).

## Task 27: Add scan edge-case integration tests (discovery→hash boundary races)

### Status: Complete (completed 2026-06-12, single session, on the ~0.5 day / Low estimate)
### Impact: Pins dcfh's existing tolerant behaviour at the discovery→hash boundary with three deterministic integration tests, closing the residual concurrent-modification coverage gaps Task 23 left open. Together with Task 23 (delete/modify/cancel + atomic write-path faults) this retires the High-priority "comprehensive integration tests for edge cases" backlog item: mid-scan interrupts (TC-9), partial writes (`atomic_index_test.go`), and concurrent modification during scan (TC-7/8 + the new TC-10/11/12) are now all exercised. Test-only — no production (`.go` non-test) change. Both exec-phase `cwf-security-reviewer-changeset` reviews returned no findings. Branch: a/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`pkg/scan_edge_cases_test.go`** — three new functions appended alongside the TC-7/8/9 family, each driving a full `runUpdate` scan/hash/promote cycle against a `seedMainRepo` temp dir and re-reading the promoted main, reusing Task 23's `hashPreReadHook` seam:
  - `TestScanEdge_GrowBeforeHash_Tolerated` (TC-10) — file grows between scan-time stat and read; the read over the grown bytes succeeds → success, clean load, present entry, non-empty hash.
  - `TestScanEdge_ShrinkBeforeHash_Tolerated` (TC-11) — mirror with strictly shorter (still non-empty) contents → same coherence-only oracle.
  - `TestScanEdge_FileToDirBeforeHash_Tolerated` (TC-12) — file replaced by a directory; `entry.Mode()` returns the scan-time regular mode so the entry stays on the non-symlink `HashOne` branch, the read fails `EISDIR` and is swallowed → success, clean load, present entry, **empty** hash (mirrors TC-7's delete tolerance).
- **`pkg/scan_edge_cases_test.go`** (`freshFind` helper) — comment expansion plus `//nolint:unparam // rel kept general for future edge-case tests`.

### Notable
- **Coherence-only oracle, not exact bytes.** Grow/shrink assert hash *presence* (success + clean load + parseable entry), not recorded-size equality — the stamped scan-time size and the hashed bytes legitimately diverge, so an equality assertion would be brittle (the TC-8 philosophy, flagged as Risk 1 in the plan and borne out).
- **One swallow mechanism, two tolerances.** The hash-error swallow (`hash_pool.go:87-94`) is the single mechanism behind both delete-tolerance (TC-7) and file→dir-tolerance (TC-12); coverage confirms TC-12 reaches it.
- **`unparam` is whole-program.** Adding the third+ all-`"z.txt"` `freshFind` call site tipped `unparam` into reporting the shared helper's `rel` param in a full-repo audit — invisible to the `--new` staged gate, caught only by full `golangci-lint run ./...`. Suppressed with rationale rather than churning the clean TC-7/8/9 call sites.
- **Walk-phase race deferred (approved at plan time).** The readdir→lstat mid-walk disappearance (`scan.go:224`) has no seam; testing it deterministically would need a new production walk-phase hook for a narrow, arguably-correct silent-skip. Deferred test-only and carried to BACKLOG.md.
- **Testing.** TC-10/11/12 PASS; full `go test ./pkg/...` green; `-race -gcflags=all=-d=checkptr=0` green; full-repo pre-commit `-race`/`govulncheck`/`golangci-lint` clean; gosec G306/G301 suppressions scoped to test temp paths.

### Retired Backlog Items
#### Add comprehensive integration tests for edge cases

<!-- UID: rFy6rhpo1AxpVYZEZ4j3nA -->

Edge-case coverage (mid-scan interrupts, partial writes, concurrent modification) is uneven across packages. `pkg/shutdown_test.go` covers context cancellation; partial writes and concurrent modification during scan are not exercised.

<!-- Note: Fully covered across Task 23 (delete/modify-before-hash TC-7/8, mid-scan cancel TC-9, atomic write-path faults in atomic_index_test.go) and Task 27 (grow/shrink/file→dir TC-10/11/12). Residual walk-phase lstat-ENOENT race re-filed as its own Low-priority item. -->

## Task 26: Add runnable Repo library usage examples

### Status: Complete (completed 2026-06-12, single session, within the <1 day / Low estimate)
### Impact: Gives external consumers of the `Repo` library surface runnable, godoc-rendered usage guidance instead of having to read source for the entry points. Adds one new black-box test file `pkg/example_repo_test.go` (`package dircachefilehash_test`) with eight `Example*` functions covering the whole consumer surface — `CreateRepo`, `OpenRepo`, and `Repo.Diff`/`Apply`/`Groups`/`Filter`/`Config`/`Snapshots` — each with a verified `// Output:` block so `go test` executes and asserts them. Because the file lives in an external test package and compiles only against the exported API, it doubles as a compile-time guard against public-surface signature drift. No production (`.go` non-test) change; existing tests unaffected. Both exec-phase `cwf-security-reviewer-changeset` reviews returned no findings. Branch: a/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`pkg/example_repo_test.go`** (new) — black-box `package dircachefilehash_test` importing `pkg` under its consumer alias `dircachefilehash`; the first external-test-package file in `pkg/` (all prior tests are white-box). Eight `Example*` functions plus an unexported `mustExampleRepo()` helper that builds a throwaway repo in an `os.MkdirTemp` dir, seeds three literal-named files (two identical `.go` → one duplicate group, one `.txt`), and returns the open `Repo` plus a `Close()`-then-`RemoveAll` cleanup. One seed set drives every example deterministically: Diff (3 added), Apply (3 indexed), Groups (1 dupe group), Filter (2 sorted `*.go` matches). Only stable derived values appear in `// Output:` — no timestamps, temp paths, or unsorted slices.

### Notable
- **One fixture, every verb.** A single seed set satisfies Diff/Apply/Groups/Filter simultaneously, keeping the helper minimal.
- **Two pre-code plan-review catches held in exec, no failed runs.** (1) Index-reading verbs (`Groups`/`Filter`) operate on the main index, not the live filesystem, so the examples must `Apply` first or counts come back 0; (2) `Filter` errors on empty `Actions`, so each passes `Actions: []FilterAction{&PrintAction{}}`.
- **`go vet`, not `go doc`, is authoritative.** The `go doc` CLI does not render `Example*` bodies (only the godoc HTTP server does); the example↔symbol association is checked by `go vet`'s examples analyser, which passed.
- **Opportunistic godoc edit correctly dropped at d-plan review.** The a-plan's plan to fold doc comments onto five filter-DSL AST nodes (`MMinTest`, `CTimeTest`, `CMinTest`, `OrExpression`, `NotExpression`) was abandoned: those nodes are already documented by deliberate group comments (`filter.go:445`, `:523`) — the survey's "undocumented" finding was a heuristic miss. This kept the task purely additive and zero-production-change.
- **Testing.** TC-1..TC-5 all PASS; 8/8 examples execute with matching output; `-count=2` determinism stable; `go vet ./pkg/...` clean; full `go test ./pkg/...` green; `make build` OK; pre-commit `-race`/`govulncheck`/`golangci-lint` clean on the implementation commit.
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent — **no findings**. The only note (category e) is that the helper's `os.WriteFile` uses literal-constant seed names (taint-free); audit if a future maintainer parameterises them from caller input.

### Retired Backlog Items
#### Add usage examples for library consumers

<!-- UID: ypLdksVsxZOGh3cFTEoMHA -->

`pkg/` has no `example_*_test.go` files and no `examples/` directory; consumers must read source to figure out the entry points.

<!-- Note: Delivered as 8 runnable godoc Example* functions in pkg/example_repo_test.go covering the full Repo consumer surface. -->

#### Update API documentation with current architecture

<!-- UID: Ys-7ORNW1xae6_sgSGp7Nw -->

`pkg/doc.go` and exported-symbol godoc pre-date the layered/pipeline architecture and the scan-index workflow; library consumers see stale guidance.

<!-- Note: Superseded by Task 17, which rewrote pkg/doc.go to v0.7 and resynced docs/; the Repo consumer surface in pkg/repo.go was already fully godoc-documented. No outstanding doc work remained. -->

## Task 25: Fix CHANGELOG Task 14 round 2 heading defect

### Status: Complete (completed 2026-06-12, single session, on the <0.5 day / Low estimate)
### Impact: Restores `backlog-manager validate --all` to exit 0 — the gate had been failing at the Task 14 (round 2) entry with `CHANGELOG-003` (subsections out of order), which blocked the format check every subsequent CWF checkpoint commit runs. Root cause (re-attributed during planning): `## Task 14 (round 2):` fails the entry regex (`Backlog.pm:231` requires the colon immediately after the digits), so the heading and its body were absorbed into the preceding `## Task 15` entry, producing a duplicate `Changes` subsection — the actual `CHANGELOG-003` trigger. The heading rename is the load-bearing edit. Documentation-only change confined to two CHANGELOG entries (4 insertions / 5 deletions); no product code, no build. Both exec-phase security reviews returned no findings. Branch: a/d/e/f/g/h/j phase checkpoints, squashed.

### Changes
- **`CHANGELOG.md`** — renamed `## Task 14 (round 2): Upgrade CWF subtree to v1.1.185` → `## Task 14: Upgrade CWF subtree to v1.1.185 (round 2)` so it parses as a real entry (colon right after the digits); added the round-2 entry's own `### Status:`/`### Impact:` pair before its `### Changes`; removed two byte-identical stray v1.1.185 Status/Impact pairs that had been absorbed under `## Task 15`.

### Notable
- The symptom (`CHANGELOG-003` at the round-2 entry) and the cause (the heading one entry earlier failing the regex) were one entry apart — diagnosis, not the edit, was the work. The d-plan's empirical verification corrected the initial "missing Status/Impact anchor" framing.
- The fix used a raw `Edit` because `backlog-manager` has no heading-rename/relocate subcommand; safe here only because `validate --all` ran afterwards as a blocking acceptance gate (TC-1). TC-2 independently reproduced the baseline red state (`7482c34f`) via a Perl harness driving `parse_changelog_tree`/`validate_changelog_tree`.
- Known-acceptable quirk carried forward: two `## Task 14:` entries now coexist (round 1 "v1.1.183" + renamed round 2 "v1.1.185"). The validator accepts both, but `find_changelog_entry_by_task_num` resolves task-14 lookups to round 1. Pre-existing; no action taken.

## Task 24: Reconcile RelativePath vs calculatePathLength pathStart discrepancy

### Status: Complete (completed 2026-06-11, single session, on the <1 day / Low estimate)
### Impact: Reconciles the two `pkg/format/entry.go` readers that disagreed on where an entry's variable-length path begins, and fixes a latent dead validator surfaced in the process. Empirical layout measurement showed the discrepancy is **12 bytes, not the backlog's "8"** (`Sizeof(Entry)=144`, `Offsetof(Path)=132` → 4 bytes tail padding; path data is written at `Sizeof`). `calculatePathLength` started its scan 12 bytes early at `&be.Path[0]`; the canonical offset (writer `EntrySerialiser` + `RelativePath` + `SafeEntry.GetPath`) is `Sizeof(Entry)`. The same false "Path is the last 8 bytes" premise also made `validateLayout` (asserting `Offsetof(Path)==Sizeof-8`) panic on every well-formed entry — swallowed by `ValidateEntry`'s `recover()`, so `ValidateEntry` had been a no-op that always returned `nil`. User-approved scope widening fixed both. Read-side only: on-disk format and the default (non-`extravalidation`) path are unchanged. Net removal of duplicate `unsafe` code; two CWF security reviews returned no findings. Branch: a/c/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`pkg/format/entry.go`** — `calculatePathLength()` now `return len(be.RelativePath())`, deleting ~15 lines of duplicate checkptr-sensitive `unsafe` pointer arithmetic and a `//nolint:gosec` G115 site so the path-start offset has a single owner. `validateLayout()` asserts `unsafe.Offsetof(be.Path)` instead of `unsafe.Sizeof(*be)-8`, so it no longer panics on valid entries and `ValidateEntry`'s size/hash-type checks execute again. Comments corrected to describe the real layout (4-byte tail padding; path data at `Sizeof`).
- **`pkg/format/entry_test.go`** (new) — `TestEntry_PathLength_MatchesRelativePath` (positive pin across mod-8 path lengths: `RelativePath`, `calculatePathLength==len(path)`, `validateLayout` no-panic, genuine `ValidateEntry()==nil`) and `TestEntry_ValidateEntry_RejectsCorruptSize` (negative liveness pin; corrupts `Size` downward-only to stay in-bounds).

### Notable
- The "8-byte" figure in the backlog (and Task 10's note) was imprecise; the over-count is 12 because `Path[8]` is not the last 8 bytes of the struct. Re-derived empirically with a throwaway `go test` layout diagnostic before building the fix.
- `ValidateEntry`'s broad `recover()` that discards its value (`_ = r`) silently converted "always panics" into "always passes" — `validateLayout` had been latently dead. The negative test pins that `ValidateEntry` rejects corruption again, not merely that it returns `nil`.
- The mandatory plan-review panel was load-bearing twice: it corrected the 8→12 byte model / surfaced the no-op, and caught an out-of-bounds read in an earlier negative-test draft (`Size += 8` past an exactly-sized buffer → `checkptr` fatal under `-race`).
- `calculatePathLength`/`ValidateEntry` are only reachable under the `extravalidation` debug flag (`pkg/index.go:437,745`), which is why the bug stayed latent.

### Retired Backlog Items
#### Reconcile RelativePath vs calculatePathLength 8-byte pathStart discrepancy

<!-- UID: LgsYEqvGaGF5j8aArecMWw -->

RelativePath() computes pathStart as entryStart+Sizeof(Entry); calculatePathLength() uses &be.Path[0] (= Sizeof-8). They disagree by 8 bytes over the same entry memory. Task 10 preserved both byte-for-byte (checkptr-clean only). Audit which offset is canonical against the on-disk writer (EntrySerialiser) and fix the wrong one; add a test pinning path-start.

<!-- Note: Scope corrected during design: the discrepancy is 12 bytes (4-byte tail padding after Path), and the same false premise also broke validateLayout, making ValidateEntry a swallowed-panic no-op. Both fixed. -->

## Task 23: Fault-injection tests for atomic replacement

### Status: Complete (completed 2026-06-11, single session, ~1 day vs the 1.5-2 day / Medium estimate)
### Impact: Proves the atomic index-replacement invariant ("main index is only updated on complete success") holds under injected I/O failures, and closes the previously-uneven scan edge-case coverage. Adds a test-only function-pointer seam (`pkg/io_seam.go`) for the os-level write primitives so tests can inject `os.Rename`/`os.OpenFile`/`*os.File.Sync` failures without a real failing disk, plus 9 fault-injection tests (TC-1..TC-9). Also fixes one real bug found in scope: a mid-scan context cancellation was promoting a partial index. Production footprint is 37 lines across 5 files (four inert os-primitive seam swaps + one nil-guarded pre-read hook + the FR6 `ctx.Err()` guard); the rest is `_test.go` and process docs. Branch: a/d/e/f/g/h/i/j phase checkpoints, squashed.

### Changes
- **`pkg/io_seam.go`** (new): four unexported package-level seam vars — `fsRename`/`fsOpenFile`/`fsSync` defaulting to the real `os` primitives, and `hashPreReadHook` (nil in production). Doc comment encodes the INVARIANT: never assigned outside `_test.go`, never wired to env/config/flag — a production assignment would turn these into a runtime index-write-failure / pre-read-injection override vector.
- **`pkg/pipeline_update.go`**: `os.Rename`→`fsRename`; plus the FR6 fix — an `if ctx.Err() != nil { return ctx.Err() }` guard in `performPipelineScan` so a cancelled run takes the cleanup (`!ok`) branch instead of promoting a partial index.
- **`pkg/status.go`**: cache-path `os.Rename`→`fsRename`.
- **`pkg/temp_index_writer.go`**: `os.OpenFile`→`fsOpenFile`, `Sync()`→`fsSync` (G302 `//nolint:gosec` rationale preserved verbatim across the rename).
- **`pkg/hash_pool.go`**: nil-guarded `hashPreReadHook(relPath)` call, fired once the entry's relative path resolves (the seam point for delete/modify/cancel-before-hash injection).
- **`pkg/fault_inject_test.go`, `pkg/atomic_index_test.go`, `pkg/scan_edge_cases_test.go`** (new): a generic `swapFn[T](t, *T, T)` + `t.Cleanup` restore helper, four `with*` fault installers, and TC-1..TC-9.

### Notable
- **The minimal seam held — no interface needed.** The planned package-level `var` indirection (Risk-1 mitigation) was sufficient; resisting a threaded `FileOps` interface kept the production diff at 37 lines with near-zero blast radius. The wire-handler write site (`wire_handler.go:445`, audit-mode SSH path) was deliberately left unseamed, keeping the seam off the untrusted surface.
- **Deterministic fault injection, zero flakes.** Driving delete/modify/cancel through `hashPreReadHook` at a known pipeline stage (Risk-2 mitigation) gave a clean 20× `-race` loop with no wall-clock sleeps in any assertion.
- **`-race` earned its keep.** It caught a multi-goroutine race in the TC-9 cancel hook (the hook fires on every hash worker; a plain bool was a data race) — fixed with `sync.Once` around the one-shot `cancel()`. The race even cascaded a spurious failure into an unrelated wire test until fixed.
- **Teeth checks confirm the suite bites.** Reverting each guard (T-A FR6 guard, T-B `finaliseMainIndex` `!ok` cleanup, T-C the seam itself) failed exactly the expected test. T-B notably left TC-2 green — correct, because an open fault never creates a temp, so TC-3 carries the cleanup-path teeth.
- **Three test-oracle corrections (D1-D3), all from existing-code reality.** D1: the repair-path `ValidateIndexHeader`/`validateHeaderChecksum` disagrees with the production writer and fails even a normally-promoted `main.idx`, so the "loads clean" oracle uses the production loader `loadIndexFromFileWithTracking`. D2: "modify before hash" yields a *coherent non-empty* hash (the re-read succeeds), not the empty hash of the delete case. D3: the cancel-hook race above.
- **Testing.** TC-1..TC-9 all PASS; `go test ./pkg/...` and `go test -race -gcflags=all=-d=checkptr=0 ./pkg/...` green; `golangci-lint run ./...` 0 issues; `govulncheck` clean.
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent — **no findings**. The only note (category e) is the seam-invariant audit framing, already documented inline in `io_seam.go`: audit any future non-test assignment of the seam vars or reuse of the test hooks against a non-temp path.

### Retired Backlog Items
#### Validate atomic index replacement under failure conditions

<!-- UID: C8Si5G_lMuvi616Jrwsg0A -->

Atomicity of the temp-write + rename path needs explicit failure-injection coverage (crash mid-write, rename failure, full disk). No `os.Rename` fault-injection tests exist today.

<!-- Note: Delivered as a function-pointer seam (io_seam.go) + 9 fault tests (TC-1..TC-9) covering rename/open/sync faults on both main and cache paths; also fixed the FR6 mid-scan-cancel partial-promotion bug. -->

## Task 22: Upgrade CwF to v1.1.189

### Status: Complete (completed 2026-06-11, single session + one plan-review pause, well under the ~0.5 day / Low estimate)
### Impact: Bumps the installed CWF subtree from v1.1.185 to v1.1.189 via the merge-free `read-tree` laydown, keeping `.cwf/version` consistent, the tree `cwf-manage validate`-clean, and the task branch linear (no merge commit). The 185→189 delta is four upstream tasks (186 reviewer-agents-prefer-tools-over-Bash, 187 low-effort exec wf-step skills, 188 retire vestigial `version`/`_version-note` from `cwf-project.json`, 189 docs sync). No product Go code touched — `.cwf/**` content, agent/skill frontmatter, `script-hashes.json`, and one consumer-config reconciliation. Branch: a/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`.cwf/**`, `.cwf-skills/`, `.cwf-rules/`, `.cwf-agents/`, `.claude/` artefacts** (tool-produced): laid down by `cwf-manage update v1.1.189` — docs, agent/skill rules, templates, refreshed symlinks, and `.cwf/security/script-hashes.json`. `.cwf/version` now records `cwf_version=v1.1.189`, `cwf_ref=v1.1.189`, `cwf_sha=6af636e32ad1ffaebd2601c7101dd46c8a3c30b7`, `cwf_method=read-tree`.
- **`implementation-guide/cwf-project.json`** (manual, task-188 reconciliation): removed the vestigial top-level `version` (`v0.13.0`) and `_version-note` keys to match the new schema. Deliberately retained `cwf-version`/`_cwf-version-note` (upstream task-188 kept them) and the `versioning` block (`last_released=v0.13.21`, `major_minor=v0.13` — the dircachefilehash project version, not CWF's).

### Notable
- **Merge-free read-tree held end-to-end.** `cwf_method=read-tree` created no commit; `git log --merges 5fd7759..HEAD` stayed empty. The headline linear-history risk was retired by checking `--merges` immediately after laydown rather than only at the end.
- **First CWF self-upgrade that did *not* trip the review cap.** Unlike Tasks 5/9/14 (1632/1759/1302 production lines → cap exceeded → subagent skipped), this delta measured only 78–79 production lines (684/801 total), so both exec-phase `cwf-security-reviewer-changeset` subagents ran on the full diff. Cause: a genuinely small vendored delta (frontmatter + `script-hashes.json` + one doc) combined with task-20's `implementation-guide/**`/`docs/**`/`*.md`/`**/*_test.go` cap excludes. A useful data point for the open BACKLOG item on excluding `.cwf/**` — a small upgrade clears the cap without that exclude.
- **Empirical verification over plan text.** The task-188 config edit was driven by diffing the *laid-down* `cwf-project.json.template` to confirm exactly two keys were dropped, not by trusting the plan's quoted excerpt. Plan review had earlier split the edit into two non-adjacent edits (the keys sit at file lines 3 and 50, not together).
- **Annotated-tag dereferencing pre-empted a false blocker.** `v1.1.189` is annotated; bare `git rev-parse v1.1.189` yields the tag object (`ba42ab1…`) while the recorded `cwf_sha` is the dereferenced commit (`6af636e…`).
- **Testing.** TC-1 (version pinned), TC-2 (no merge commit), TC-3 (`cwf-manage validate` OK), TC-4 (config reconciled — `version`/`_version-note` absent, `cwf-version`/`_cwf-version-note`/`versioning` present, valid JSON), TC-5 (workflow tooling functional) all PASS; `go test ./pkg/...` green (regression sanity). One test-command usage correction (TC-5 helper takes positional `TASK_PATH`, not `--task-path`); no product defect.
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent — **no findings**. Each independently surfaced the same documented awareness item: the v1.1.189 reviewer agents widen their tool grant to include `Bash`, which CWF's own `security-review.md` records as a deliberate FR4(c) posture choice (mitigated by no `Edit`/`Write` + tool-tier guidance). Not blocking; no local action.

## Task 21: Harden env-fragile dcfhfind and dcfhfix CI tests

### Status: Complete (completed 2026-06-11, single session, within the <0.5 day / Low estimate)
### Impact: Fixes two false-negative test failures that task 19's repaired CI surfaced the first time `make test` ran on a clean checkout (`go test ./...` without a prior `make build`). Both tests assumed ambient developer-machine state: `cmd/dcfhfind` `TestPerformanceWarning` `t.Fatal`-ed on a missing `./dcfhfind` build artifact, and `cmd/dcfhfix` `TestHandleFixesCommand/List` depended on the repo's gitignored `.dcfh/` being discoverable up the tree. Test-only — no production code touched (`getBackupDir`/`listBackups`/`handleFixesCommand` unchanged). Branch: a/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`cmd/dcfhfind/integration_test.go`**: all four `t.Fatal("dcfhfind executable not found"…)` binary-missing guards → `t.Skip("dcfhfind executable not found. Run 'make build' first.")`. A missing build artifact is a "cannot run" not a "test failed" condition; only `TestPerformanceWarning` was failing CI (the other three were shielded by an earlier `t.Skip` on the missing `test-data/test-repo`), but all four shared the latent bug and are unified.
- **`cmd/dcfhfix/main_test.go`**: `TestHandleFixesCommand` made hermetic — adds `os`/`path/filepath` imports, creates `t.TempDir()` + `os.Mkdir(.../.dcfh, 0755)`, gives each case its own `indexFile`, and points the `list` case at an index path inside that temp dir so `getBackupDir` resolves the test's own `.dcfh/` rather than the ambient repo's.

### Notable
- **Ambient-state coupling is invisible until a clean-checkout CI runs the suite.** A gitignored `.dcfh/` and an in-place build artifact both make tests pass on a developer machine; the stale CI repaired in task 19 hid the gap until it ran the v0.7 tree clean for the first time. Hermetic `t.TempDir()` roots and skip-on-missing-artifact remove the coupling.
- **`getBackupDir`'s parent-walk is hermetic only if the index path sits directly in the temp dir** — so `filepath.Dir(indexFile) == tmpDir`, the walk terminates on iteration one and never escapes to system-temp ancestors. Mirrors the existing precedent at `cmd/dcfhfix/promote_integration_test.go:157-163` (a plan-review finding: reuse, don't reinvent).
- **Verified the CI condition directly.** Moved `cmd/dcfhfind/dcfhfind` aside and confirmed all four integration tests report `--- SKIP` (not FAIL); restored it and confirmed `TestPerformanceWarning` still *executes* on the developer path.
- **Testing.** TC-1 (clean-checkout SKIP), TC-2/TC-3 (dcfhfix list hermetic + error-case assertions intact), TC-4 (`make test` green, dev path). Pre-commit gate clean: golangci-lint 0 issues, govulncheck 0 affecting, `go test -race` green.
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent (0 production-weighted lines — the changeset is test files + `implementation-guide/**`) — **no findings**: no shell/env/injection surface; the `0755` `t.TempDir` `.dcfh` mkdir is test-scoped (gosec `_test.go`-excluded) and matches the verified precedent.

## Task 20: Exclude test and docs globs from review line cap

### Status: Complete (completed 2026-06-11, single session + one compaction, within the <0.5 day / Low estimate)
### Impact: Restores the exec-phase `cwf-security-reviewer-changeset` gate on test-heavy and docs-heavy tasks. The helper caps its semantic review at 500 production-weighted lines (added+deleted outside any `security.review.max-lines-exclude-paths` glob); with only `implementation-guide/**` excluded, `_test.go` and prose lines counted as production, so test/docs-heavy tasks tripped the cap and the subagent was **skipped** (recorded `State: error`) — observed on Task 12 (565/577 lines) and Task 17 (2604/2632 lines). This appends `**/*_test.go`, `docs/**`, and `*.md` so the cap measures only consumer production code and the semantic review runs on the real code delta. Config-only — single key in `implementation-guide/cwf-project.json`; no `.go`/`Makefile`/build-contract change. Branch: a/d/e/f/g/j phase checkpoints, squashed. Resolves the Task 12 and Task 17 BACKLOG items.

### Changes
- **`implementation-guide/cwf-project.json`**: `security.review.max-lines-exclude-paths` gains `**/*_test.go` (root + nested test files), `docs/**` (the docs tree), and `*.md` (root-level Markdown only) alongside the existing `implementation-guide/**`.

### Notable
- **Excluding a path changes only the cap *count*, never what the subagent reads.** The full changeset is always emitted to the reviewer; the glob only discounts those lines from the 500-line trip-wire. Net effect is strictly *more* review coverage — a test/docs-heavy task flips from "cap exceeded → subagent skipped" to "subagent invoked on the full diff". Both exec-phase reviews confirmed this and returned **no findings**.
- **`*.md` is deliberately root-only, and that is the security boundary.** A bare `*` does not cross `/` in git pathspec semantics, so `:(glob)*.md` matches only `README.md`/`CHANGELOG.md`/`CLAUDE.md`/`BACKLOG.md` — **not** the 287 vendored `.cwf/**`/`.claude/**`/`.cwf-*` mirror prompt files. `**/*.md` was explicitly rejected: the vendored prompt-injection surface is exactly where a malicious edit would hide, so keeping it cap-counted means a bulk edit there still trips the cap and forces an error/halt. Verified by TC-3 (`git ls-files -- ':(glob)*.md'` returns only the four root files).
- **`.cwf/**` exclude left out of scope** (the Task 5/9/14 caveat): excluding the vendored CWF surface would flip pure-upgrade tasks from "error→skipped" to "subagent on the full vendored delta" at real token cost. Reserved for *mixed* tasks; the deterministic `cwf-manage validate` gate covers pure upgrades. `docs/**` is content-agnostic (discounts everything under `docs/`, not just Markdown) — accepted consciously, flagged as a watch-item.
- **Testing.** Config-only, so no Go unit tests — verification is config-validation + git-pathspec resolution + helper cap-count behaviour. TC-1…TC-5 all PASS (4 criticals clean): `cwf-manage validate` OK; the three globs resolve as intended; `*.md` confirmed root-only (TC-3, security); the discount mechanism measured **exactly** at 830 lines = the excluded files' own added+deleted total over range `fe26bb9..5714735` (TC-4, proving git's `:(glob,exclude)` engine discounts precisely those paths); helper exit 0 with N=526 full-diff lines (>0 → subagent invoked) and 0 production lines (TC-5).
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent (0 production-weighted lines — this task's own changed files sit under `implementation-guide/**`) — **no findings**. The change is data (git pathspecs) flowing into git's `:(glob,exclude)` engine, never a shell; fail-safe in direction (any unmatched path counts as production, so the cap fires earlier not later).

## Task 19: Repair stale CI workflow to match cleaned v0.7 repo

### Status: Complete (completed 2026-06-10, single session, within the <0.5 day / Low estimate)
### Impact: Repairs the GitHub Actions CI that broke when the cleaned public-release history was force-pushed to `origin/main` this session and ran against the v0.7 tree for the first time. The workflows predated the architecture refactor and were mismatched on five points; the rewrite makes CI track the build contract (`make`, `go.mod`, `.golangci.yml`) rather than re-spelling stale commands. CI-config-only — no `.go`/`Makefile`/`go.mod`/`.golangci.yml` change. Branch: a/d/e/f/g/j phase checkpoints, squashed. The authoritative green `pull_request` run is the merge gate (executed when the branch is pushed and a PR to `main` is opened; `main` is protected).

### Changes
- **`.github/workflows/ci.yml`** (rewrite): triggers `[main]` only (dropped `claude-code-experiment`); `test` job = `actions/checkout@v5` → `actions/setup-go@v5` (`go-version-file: go.mod`, so CI tracks Go 1.25 from `go.mod`) → `go mod verify` → `make build` → `make test` → CLI smoke (`./dcfh --version`/`--help`) → `run_benchmarks.sh -t small`. `lint` job = checkout@v5 → setup-go@v5 → standalone `go generate ./...` → `golangci/golangci-lint-action@v7` with concrete `version: v2.11.2`. Dropped the gotags steps and the dead `go build -o dcfh cmd/dcfh.go`; `@v5`/`@v7` actions clear the Node 20 deprecation.
- **`.github/workflows/tags-check.yml`** (removed): gated on an untracked editor `tags` artefact (`git diff tags` always empty → always passed) — no code-health value; removal also drops a `go install …@latest` fetch from CI.

### Notable
- **Root cause: gitignored generated files are a CI contract.** `cmd/*/constants_version.go` defines `getVersionString`/`getGitCommit` and is produced only by `go generate` (driven by `make`); CI ran `go test` directly → `undefined: getVersionString`. Every lane that compiles the packages — build, test, *and* golangci-lint — must generate first. The lint lane needs its own `go generate ./...` because `golangci-lint-action` manages its own binary and never goes through `make`.
- **golangci-lint v2 config needs a v2 action/binary.** `.golangci.yml` `version: "2"` against the old `golangci-lint-action@v3` + `version: latest` produced exit 3 (config-parse). Pinned `v2.11.2`.
- **Plan review caught a real defect.** The robustness reviewer flagged that `golangci-lint-action`'s `version` input takes `latest` or a concrete tag — a `v2.x` wildcard would error. Pinned the concrete patch instead; that would otherwise have been a red CI run discovered only on GitHub.
- **Testing.** Two layers — local CI-step reproduction (TC-1…TC-6 all PASS: clean build/test with regenerated constants, golangci-lint v2.11.2 = 0 issues, CLI smoke, benchmarks, no stale refs, CI-config-only scope) + the authoritative GitHub `pull_request` run (TC-7, the merge gate, pending push).
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent (133 production-weighted lines, under the 500 cap) — **no findings**: no `${{ }}`→shell interpolation, triggers limited to push/PR on `main` (no `pull_request_target`), removes a `@latest` tool fetch. Floating major-tag action pins match documented repo policy (no SHA-pin in force).

## Task 18: Showcase key features in README

### Status: Complete (completed 2026-06-10, single session, within the <0.5 day / Low estimate)
### Impact: Makes the root `README.md` *sell* the two undersold differentiators — block-level filesystem dedupe and the change-tracking interactive-tree viewer — while keeping every claim grep-verified against shipped source (task 17's honesty bar). Three additive edits: a new `## Features` highlights section (teaser bullets), a `### Duplicate detection and dedupe` subsection documenting `--fs-dedupe` accurately, and an expanded `### Interactive tree viewer` reframed from "disk-usage browser" to change-tracking. Docs-only — `README.md` is the sole source change; no `.go`/config/test change. Branch: a/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`README.md` — `## Features`** (new, before `## The tools`): four one-line teasers (block-level dedupe, change-tracking tree viewer, fast-by-design ~9×, snapshots/diffs/nested-repo). Detail deferred to the dedicated subsections — no duplicated FS/glyph lists.
- **`README.md` — `### Duplicate detection and dedupe`** (new, after the command table): `dcfh dupes` matches by content with size-/date-/hardlink-aware selection (pointer to `dcfh dupes help`); `--fs-dedupe` documented as **Linux-only**, block-level via `FIDEDUPERANGE`, copy-on-write extent sharing on reflink filesystems (btrfs, XFS `reflink=1`, bcachefs), implies `--ignore-hardlinks`, defaults `--min-size` 4096, **frees space without removing files**, and **skips and reports** unsupported devices (not a silent no-op). Three-line fenced example.
- **`README.md` — `### Interactive tree viewer`** (expanded): reframed as change-tracking; coloured status glyphs `+` added / `~` modified / `-` deleted / `*` mixed-directory; `z` hide-unchanged; `c/f/a/m/d/n` sort (changed-bytes/changed-files/added/modified/deleted/name) + `r` reverse; nav keys; TTY requirement kept.

### Notable
- **Verify-at-exec caught the one defect.** The first draft of the interactive-tree edit mislabelled the `c/f/a/m/d/n` sort keys; re-reading `cmd/dcfh/internal/tui/sort.go` at edit time corrected them to changed-bytes/changed-files/added/modified/deleted/name before commit — exactly the "sell-copy drifts ahead of code" risk the plan flagged.
- **Plan review removed two inaccuracies before any prose was written.** It dropped `--exclusive` from the sell copy (path-scoped, not a flat filter) and corrected "no-ops on unsupported FS" → "skips and reports the device" (pinned to `dupes.go:281`), and de-duplicated the Features teasers against the detail subsections.
- **Lesson: pin semantics, not just surface.** The d-plan pinned the footer key string and glyphs but not the sort-key *meaning* (the `sort.go` switch); a definition-site pin would have made the first draft correct. Recorded for future doc chores.
- **Testing.** Static verification (no runtime code): TC-1…TC-7 all PASS — claim-to-source greps, link sweep 7/7, invented-flag/removed-API negatives clean, `go build`/`go test ./...` green, diff = `README.md` only.
- **Security review.** Both exec phases ran the `cwf-security-reviewer-changeset` subagent (41 production-weighted lines, well under the 500 cap) — **no findings**. Docs-only: no code, secrets, auth, env, or prompt-injection surface.

## Task 17: Review and refactor docs into doc directory

### Status: Complete (completed 2026-06-10, single session, under the 1–2 day / Medium estimate)
### Impact: Brings the repository's documentation back into sync with the shipped v0.7 CLI and tidies the root. Five architecture/design docs (`ARCHITECTURE.md`, `ARCHITECTURE-IMPROVEMENTS.md`, `architecture-v0.7.md`, `design.md`, `streaming-iterator-architecture.md`) move under `docs/` via history-preserving `git mv`, leaving the root with only `README.md`, `CHANGELOG.md`, `BACKLOG.md`, `CLAUDE.md`. The root README is rewritten from the removed `DirectoryCache`/`FileEntry` library API to the actual CLI trio (`dcfh`/`dcfhfind`/`dcfhfix`) plus `--interactive-tree`; `docs/ARCHITECTURE.md` is corrected against source; the three superseded docs gain "Historical — superseded." banners; and a new tagged `docs/README.md` indexes everything Current/Historical. Docs-only — the sole `.go` change is two comment lines in `pkg/doc.go`. Unblocks a clean public release. Branch: a–j phase checkpoints, squashed.

### Changes
- **Relocation (`git mv`)**: the five docs into `docs/`; root Markdown reduced to the four canonical files. `--follow` history preserved across the rename.
- **`README.md`** (root): full CLI-first rewrite — tools overview, install (Go 1.25, `make build`, goreleaser deb/rpm/tar.gz for linux amd64+arm64), Quick Start, `dcfh` command table, global-options table, `dcfhfind`/`dcfhfix` sections, Documentation links. Zero `DirectoryCache`/`FileEntry`/`NewDirectoryCache`; `remote` omitted (it is `Hidden: true`).
- **`docs/ARCHITECTURE.md`**: dropped the deleted `BEIndexFileIOEntry` / `binary_entry_index_file.go` row (kept the live `_mmap.go` neighbour); struck the phantom `AppendEntryToScanIndex@index.go:1008`; "four entry storage modes" → "three concrete + one conceptual"; §6 RWMutex reframed load-bearing → defensive (per CLAUDE.md); §5 doc table relinked by target.
- **Historical banners**: `architecture-v0.7.md`, `streaming-iterator-architecture.md`, `design.md` (line 3, under H1).
- **`docs/README.md`** (new): single tagged index — Architecture & design (Current/Historical) + Reference tables; root README "Documentation" section points to it (≤2 clicks to any doc).
- **`pkg/doc.go`**: two comment edits — ARCHITECTURE.md locator "at the repo root" → "in docs/"; RWMutex framing "now a defensive guard, since the `mremap`'d scan path it once protected has been removed".
- **`CLAUDE.md`**: CLI Usage command list gains `diff`/`subrepo`/`completion` + `remote` (flagged hidden); Security Review section untouched.

### Notable
- **Verify-before-edit caught two phantom citations.** Treating the drifted docs as untrusted input and grepping every cited symbol/file/line against `cmd/`/`pkg/` surfaced that not just `AppendEntryToScanIndex@index.go:1008` but also §6's `appendEntryToNamedIndex@index.go:967` were non-existent — so §6's stale mremap paragraph was replaced wholesale, not merely reframed. A trust-the-doc pass would have copied both errors.
- **FR3 code-grounded classification was the leverage point.** Doing the CURRENT/HISTORICAL/NEEDS-REWRITE triage with file/line evidence in the design phase made implementation a checklist and beat the estimate.
- **Honest history preserved.** The optional `:93` `architecture-v0.6.md` mention in `ARCHITECTURE-IMPROVEMENTS.md` was deliberately left untouched — it sits inside a struck-through *closed-item* record describing a past action; editing it would falsify a history note. That file stayed a pure rename.
- **Testing.** Static verification (no runtime code): 9/9 test cases PASS; link-integrity sweep 0 broken; removed-API grep clean; `go build`/`go test ./...` green; only `pkg/doc.go` `.go`-changed.
- **Security review.** Both exec phases hit the 500-line cap (2604 / 2632 production lines) because no `docs/`/`*.md` glob is in `security.review.max-lines-exclude-paths`, so prose counts as production — the `cwf-security-reviewer-changeset` subagent did **not** run (recorded `State: error`). Benign: the only non-Markdown change is two `pkg/doc.go` comments. Logged a low-priority BACKLOG item to add a docs exclude glob.

## Task 16: `z` key hides unchanged entries in the interactive tree

### Status: Complete (completed 2026-06-09, <0.5 day, within the <0.5 day / Low estimate)
### Impact: Adds a `z` toggle to the `--interactive-tree` post-run viewer (`dcfh status`/`update`) that hides unchanged entries, collapsing the tree to only what changed. The mode is OFF by default (the viewer still launches with the full tree); pressing `z` hides every unchanged file and every wholly-unchanged directory, pressing it again restores them. A directory stays visible whenever its subtree contains any change (so the path to a changed leaf is never broken) and is **not** force-expanded. The footer help line advertises the binding (`z hide`). Render-layer only — no on-disk format change, no change to `Stats`/`Node`, no effect on `--json` or any non-interactive path. Branch: a–j phase checkpoints, squashed.

### Changes
- **`cmd/dcfh/internal/tui/render.go`**: new `hideUnchanged bool` field on `model`; new pure predicate `hasChange(n) = n.Stats.Added+n.Stats.Modified+n.Stats.Deleted > 0` (next to `nodeStyle`, the exact complement of its `set == 0` unchanged arm); one `if m.hideUnchanged && !hasChange(c) { continue }` guard inside `rebuildRows.walk`, before append/recurse, so a wholly-unchanged subtree is pruned in one step; footer help string gains ` z hide`.
- **`cmd/dcfh/internal/tui/tui.go`**: `case 'z':` in `handleRune`, a line-for-line analogue of the `r` reverse toggle (capture `current()` → flip `hideUnchanged` → `rebuildRows()` → `selectNode(cur)`), so selection-preservation and clamp-on-hidden fall out of existing machinery.
- **`cmd/dcfh/internal/tui/render_test.go`**: `TestHasChange` (pure table incl. the deletion-only case) + TC-1…TC-9 simulation/event tests (toggle round-trip, unchanged-leaf hide, deletion-only collapsed dir stays, wholly-unchanged dir hidden, composition with sort+reverse, selection preserved, selection clamped, footer advertises `z`, all-hidden empty-state + navigation-no-panic). Two new fixtures (`treeWithUnchangedDir`, `treeAllUnchanged`) + helpers (`simModelFor`, `pressZ`).

### Notable
- **The `Stats.Files` deletion trap, pre-empted.** Keying the predicate on `Added+Modified+Deleted` (never `Stats.Files`, which excludes deletions) is what keeps a deletion-only directory visible in hide mode. The trap was recorded in task 15's retrospective and designed against from the first line; TC-U1 (deleted-only) and TC-3 (deletion-only collapsed dir) guard it.
- **Directory visibility is free.** Because a directory's `Stats` already aggregate its whole subtree, filtering a directory by its own change-sum keeps the path to a changed leaf without an ancestor walk and without force-expanding — a derived consequence, not extra code.
- **One choke point.** Filtering inside `rebuildRows` (the one function every view-mutating key already calls) makes hide compose with sort/reverse/expand with no second code path (TC-5).
- **Coverage / gates.** `hasChange` and the `rebuildRows` hide branch 100% covered; package total 88.1%. Full `cmd`+`pkg` regression and `go test -race ./...` green; `golangci-lint run ./cmd/dcfh/internal/tui/...` → 0 issues; `govulncheck` → 0 called. Both exec-phase `cwf-security-reviewer-changeset` runs recorded **no findings** (261 production lines, under the 500 cap) — read-only TUI, no new node-derived strings rendered. The selection-clamp path was the only pattern note (panic-only ceiling, covered by TC-7/TC-9).

## Task 15: Interactive-tree status colour coding

### Status: Complete (completed 2026-06-09, ~1 day, within the 1–2 day / Low–Medium estimate)
### Impact: Makes change status legible at a glance in the `--interactive-tree` post-run viewer (`dcfh status`/`update`). Every changed node now carries a status glyph (`+` added / `~` modified / `-` deleted / `*` mixed-directory), a status colour, and bold weight; unchanged nodes show no glyph, default colour, non-bold. Directory rows blend their descendants' statuses additively (presence-based, channels R=deleted / G=added / B=modified): added=green, modified=blue, deleted=red, add+mod=cyan, mod+del=magenta, add+del=yellow, all-three=white — a single changed descendant flips the channel. The glyph is the primary (colour-vision-deficiency-safe) signal; colour reinforces. The stats pane gains a glyph-prefixed, colour-matched legend (`+ Added` / `~ Modified` / `- Deleted` + `* mixed`). Render-layer only — no on-disk format change, no change to `Stats`/`Node` or non-interactive output. Branch: a–j phase checkpoints, squashed.

### Changes
- **`cmd/dcfh/internal/tui/render.go`**: replaced `categoryStyle(n) tcell.Style` (which special-cased `IsDir`→default) with a single pure `nodeStyle(n) (rune, tcell.Style)` — one `switch` over the 3-bit present-set derived from `Stats.{Added,Modified,Deleted} > 0`, returning glyph and colour together so they can't drift; bold iff the set is non-empty. `drawRow` inserts a fixed-width glyph slot after the expand marker (`"%*s%s%c %s"`); the selection `Reverse` compose and the `colX > x+1` value guard are unchanged. `styleModified` recoloured yellow→blue (frees yellow for the add+del blend; updates the stats pane in lockstep). `drawStats` gains the glyph-prefixed legend lines + a dimmed `* mixed (directory)` note, with a 2-col leading slot on every line to keep colons aligned.
- **`cmd/dcfh/internal/tui/render_test.go`**: `TestNodeStyle` (8-set table: glyph, colour, bold, safe-alphabet, `bold==set≠∅`) + simulation tests TC-S1…S10 (glyph placement, leaf colour/bold, directory blend, all-three dir via a `treeAllThreeDir` fixture, selection compose, stats-pane modified=blue, narrow-width value-drop, legend). New helpers: `expandAllVisible`, `rowYOf`, `styleOfRuneInRow`, `fgBoldReverse`.

### Notable
- **One resolver for leaves and directories.** Keying on `Added+Modified+Deleted` counts (not `Stats.Files`, which **excludes** deletions) is what makes a deleted-only directory render as changed (AC9) rather than unchanged — the canonical trap, now guarded by a dedicated test.
- **Plan review earned its keep.** Three of four reviewers flagged the modified=yellow→blue collision (the additive model needs the B channel); review also caught that tcell has no `ColorCyan`/`ColorMagenta` (cyan=`ColorAqua`, magenta=`ColorFuchsia`) before any code was written.
- **Scope addition mid-flight.** An on-screen legend (FR9) was added with user approval and folded back into the b–e plans before exec, so the plans stayed authoritative.
- **Test-plan gap caught at test-writing.** TC-S3/S6 assumed an all-three "root row", but the implicit root (label "") is never rendered (`rebuildRows` walks `m.root.Children`); covered instead by the pure table plus a `treeAllThreeDir` fixture. Recorded as a lesson (e-/j-).
- **Coverage / gates.** `nodeStyle` and `drawRow` 100% covered; package total 84.4%. Full `cmd`+`pkg` regression and `go test -race` green; `golangci-lint run ./cmd/dcfh/internal/tui/...` → 0 issues; `govulncheck` → 0 called. Both exec-phase `cwf-security-reviewer-changeset` runs recorded **no findings** (388 production lines, under the 500 cap) — TUI-only, glyph constrained to a closed alphabet pinned by `TestNodeStyle`.

## Task 14: Upgrade CWF subtree to v1.1.183, then v1.1.185

### Status: Round 2 (v1.1.185): Complete (completed 2026-06-09, ~0.5 day, within the ~0.5 day / Medium estimate). Round 1 (v1.1.183): Complete (completed 2026-06-07, ~1 day, within the <0.5–1 day / Low estimate)
### Impact: Round 2 (v1.1.185): Upgrades the vendored CWF workflow tooling from v1.1.183 to v1.1.185 **merge-free**, layered as a single linear commit on top of the preserved 183 landing (`700baba`). v1.1.185 is the release that replaces `git subtree` with a `read-tree` laydown ("Task 185: Replace git-subtree with merge-free read-tree laydown") — the root-cause fix for the subtree merge-commit bug recorded against this repo. The recorded laydown method migrates `subtree`→`read-tree`. No dircachefilehash product code changes (no `*.go` diff). Branch: a–g + j phase checkpoints (incl. the b/c phases run at user request, normally skipped for a chore), squashed. Round 1 (v1.1.183): Upgrades the vendored CWF workflow tooling from v1.1.177 to v1.1.183 via `cwf-manage update v1.1.183` (subtree method). No dircachefilehash product code changes — `.cwf/`, `.cwf-skills/`, `.cwf-rules/`, `.cwf-agents/`, `.claude/{skills,agents}` symlinks, `.cwf/version`, `.claude/settings.json`, and `.gitignore` only. Brings in the v1.1.178→183 deltas: Claude Code sandboxing substrate (T179), the phase-scoped planning-write PreToolUse guard (T180), the guarded-worktree convention (T181), the `security-review-changeset` `--wf-step=` contract (T182), and the permission-drift fix-on-sight rule (T183). All new sandbox/guard surface is **inert** in this repo. Branch: a/d/e/f/g/j phase checkpoints, squashed.

### Changes
- **`.cwf/version`**: `cwf_version=v1.1.185`, `cwf_ref=v1.1.185`, `cwf_sha=6659c1cca72ef033d92546fcd9d42a0f4d817dd9` (commit form, consistent with the 183 record); **`cwf_method=read-tree`** (was `subtree`).
- **`.cwf/scripts/cwf-manage`**: gains `read-tree` as an accepted method and the `subtree`→`read-tree` migration in `cmd_update`; wires in the new merge-advisory helper.
- **`.cwf/scripts/command-helpers/cwf-detect-merges`** (new): read-only Perl helper that fingerprints subtree-install merges; counts-only output, list-form git spawn, `-z`/`%x1f` porcelain.
- **`.cwf/lib/CWF/Backlog.pm`**: adds a CHANGELOG-005 stale-brand warning check (constant-needle `index`, intro-array scoped).
- **`.cwf/security/script-hashes.json`**: re-pinned by the installer atomically with the scripts it hashes (hence `validate: OK` on first run, no separate hash refresh).
- **`.claude/settings.json`**: settings-merge added **exactly one** scoped Bash allowlist entry — `Bash(.cwf/scripts/command-helpers/cwf-detect-merges:*)` — and **zero** hook entries.
- **Round 1 (v1.1.183):**
  - **`.cwf/` (+ `.cwf-skills/`, `.cwf-rules/`, `.cwf-agents/`)**: replaced at v1.1.183 by the subtree remove-then-add laydown. New runtime surface: `.cwf/scripts/hooks/pretooluse-planning-write-guard`, `.cwf/scripts/hooks/pretooluse-sandbox-logging`, `.cwf/lib/CWF/PlanningGuard.pm`, plus docs (`sandboxing.md`, `worktree-process.md`) and the rewritten `security-review-changeset` helper.
  - **`.cwf/version`**: `cwf_version=v1.1.183`, `cwf_ref=v1.1.183`, `cwf_sha=faf92479fac564f241ce10afb8ec00c986ad37f1` — the **commit** SHA, recorded by the outer post-T175 v1.1.177 `cwf-manage` whose `resolve_sha` uses `^{commit}`.
  - **`.claude/settings.json`**: the only mutation was removal of a stray empty `"deny": []` array (net −1 line). The settings-merge added **0 hook entries** — the new hooks ship as on-disk files but stay unregistered until a project enables sandbox.
  - **`.gitignore`**: `+.cwf/sandbox-violations.log` (the sandbox-logging hook's output path).
  - **`.claude/skills/cwf-*` / `.claude/agents/cwf-*`**: 20 skill + 5 agent symlinks recreated (incl. the T182-hardened `cwf-security-reviewer-changeset`).

### Notable
- **The forward-only gap was the crux, caught in planning.** The *installed* 183 `cwf-manage` reads `cwf_method=subtree` and passes `CWF_METHOD=subtree`, which 185's `install.bash` hard-refuses (`:82-83`) — the `subtree`→`read-tree` translation lives only in 185's `cmd_update`. Three of four b-phase plan reviewers independently flagged this. Resolved by the user's suggestion: materialise a throwaway v1.1.185 checkout and drive the upgrade with **its** migration-aware `cwf-manage` (FindBin loads 185 libs while `$git_root` resolves to this repo via cwd) — CWF's documented forward-only recovery.
- **Merge-free landing achieved.** read-tree (`git fetch` + `git read-tree --prefix`) stages the four `.cwf*` prefixes with no commit; our single consumer commit is single-parent. `git log --merges 700baba..HEAD` stayed empty.
- **Fail-closed migration confirmed.** `cwf_method` is rewritten to `read-tree` only after laydown/artefacts/perms succeed — a mid-update abort leaves `subtree` intact. Driver exited 0 first attempt; the design's bare-bootstrap fallback was not needed.
- **detect-merges advisory (expected).** Flagged the 4 pre-existing subtree-install merges (`103537c`/`28cfb50`/`a2c7635`/`75e3ae4`), all in base history before `700baba` — advisory only; relates to the parked `.githooks`/re-linearisation decision, out of scope here.
- **Security review: both exec phases `no findings`.** The changeset stayed under the production-weighted cap (209 lines), unlike the 183 round — the 183→185 source delta is small (4 files). The new `cwf-detect-merges` helper was reviewed in full and judged clean.
- **Round 1 (v1.1.183):**
  - **The `cwf_sha` form is the exact inverse of Task 9.** Task 9 recorded the tag-object SHA (pre-T175 writer); this upgrade records the commit SHA because the authoritative writer is now post-T175. Pinned in planning by reading the installed `cwf-manage` `resolve_sha` by sub name (drift-proof), not the changelog headline — making exec a confirmation pass.
  - **The top settings-merge risk failed safe.** The +260-line merge was expected to inject two PreToolUse hooks; it added none (hooks opt-in, unregistered with sandbox off). Verifying hook *registration state* — not just a behaviour knob — was the right check.
  - **T183 perms fix-on-sight ran in-laydown.** The exact-perms pass clamped the 5 pre-existing floor-drift files (agent `.md` 0600→0444, helper scripts 0700→0500), so `cwf-manage validate` was exit 0 on the first run with no `fix-security` pass.
  - **Security review: both exec phases `no findings`.** `security-review-changeset` (T182 `--wf-step=`) exited 2 (cap exceeded: 1302/1305 production lines > 500 — the vendored `.cwf/` delta; `implementation-guide/**` already excluded). Per user direction the cap was raised once per phase (`--max-lines=5000`, no persistent config change) and the `cwf-security-reviewer-changeset` subagent reviewed the full delta → `no findings` both times. This is a fresh data point for the standing BACKLOG item on excluding upstream CWF dirs from the cap (Task 5/9): it confirms excluding `.cwf/**` would route every CWF self-upgrade through a full ~100k-token subagent pass over upstream-vetted code.

## Task 13: Interactive-tree size column tracks the active sort metric

### Status: Complete (completed 2026-06-07, single session, within the <0.5 day / Low estimate)
### Impact: Fixes a display bug shipped in task 12. The `--interactive-tree` viewer's right-aligned per-row number now reflects the **active sort metric** instead of the directory's on-disk footprint. Under the default `change_bytes(desc)` sort a directory shows its **change volume** (Added+Modified+Deleted bytes), so the number matches its position in the order — e.g. a directory with ~112 MB of churn no longer renders its 51.9 GB disk size. Toggling the sort key swaps the column to match: `change_bytes`/`name` show a humanised size, `change_files`/`added`/`modified`/`deleted` show the integer count; the header sort indicator already names the active metric so the unit is unambiguous. Render-layer only — no on-disk format change, no change to `Stats`/`ChangeSet` or non-interactive `status`/`update` output. Branch: a–j phase checkpoints, squashed.

### Changes
- **`cmd/dcfh/internal/tui/sort.go`**: new `columnText(n, key)` helper, co-located with `metric()`. It reuses `metric()` (the same value the comparator ranks on) so the displayed number can never diverge from the order; `change_bytes` formats via `dcfh.FormatHumanSize`, count keys via `strconv.FormatInt`. `name` has no numeric key (`metric()` returns 0), so it is remapped to `change_bytes` **before** the value is read.
- **`cmd/dcfh/internal/tui/render.go`**: `drawRow` now draws `columnText(row.node, m.sortKey)` instead of the hardcoded `dcfh.FormatHumanSize(row.node.Stats.Bytes)`; locals renamed `size`→`colVal`, `sizeX`→`colX`. The stats pane still shows `Stats.Bytes` as the live `Size:` line (unchanged).
- **`cmd/dcfh/internal/tui/sort_test.go`**: `TestColumnText` — per-key matrix incl. the `name`→change-bytes guard (must not regress to `0 B`) and a deleted-only discriminator (Stats.Bytes 0 vs change_bytes 900).
- **`cmd/dcfh/internal/tui/render_test.go`**: `TestColumnTracksActiveSortMetric` — headless SimulationScreen test asserting the `docs/` row (deleted child) shows `900 B` under `change_bytes` and the count after `f`. Incidental cleanups: `rowLine` helper uses `strings.SplitSeq`; the dead `h` parameter on `newSimModel` was dropped (cleared a pre-existing full-tree `unparam`).

### Notable
- **Root cause: a metric/display split from task 12.** Task 12 changed the default sort to `change_bytes` but left `drawRow` rendering `Stats.Bytes`; the ordering was correct while the visible number contradicted it. The fix re-points the column at the same `metric()` the sort uses, making divergence structurally impossible.
- **The `name`→0 trap was caught before code.** Three of four design plan-reviewers independently flagged that `metric(n, sortName)` returns 0, so the fallback had to remap the key first; promoted to an explicit ordered requirement and locked by a test.
- **Genuine regression guard.** Tests assert on the `docs/` node where `Stats.Bytes` (0) and change_bytes (900) differ — the old code drew `0 B`, the fix draws `900 B`. A colliding node (`src`, 250==250) was explicitly rejected.
- **Coverage / gates.** `columnText` 100% covered; package 82.1%. Full `cmd`+`pkg` regression and `go test -race` green; `golangci-lint run ./...` → 0 issues; `govulncheck` → 0 called. Both exec-phase `cwf-security-reviewer-changeset` runs recorded **no findings** (132 production lines, under the 500 cap — unlike task 12).
- **Process learning.** Task 12's render tests asserted header/legend/stats-pane text but never a per-row data cell, so the column could silently disagree with the sort. Recommendation recorded: for sort/aggregation-metric changes in a viewer, assert the rendered per-row value, not just the chrome.

## Task 12: Byte-weighted default sort for the interactive-tree viewer

### Status: Complete (completed 2026-06-06, single session, within the 0.5–1 day / Medium estimate)
### Impact: The `--interactive-tree` viewer now sorts by **volume of change** by default instead of count. A new `change_bytes` metric (Added+Modified+Deleted **bytes**) is the default sort, so the directories where the most *data* changed — large deletions included — surface first; the header opens at `sort:change_bytes(desc)`. The former count metric is renamed `change_files` and reachable on the `f` key (`c` now selects bytes); `a`/`m`/`d`/`n`/`r` unchanged. The right-hand stats pane annotates each change line with its bytes (`Added: 12 (3.4 MB)` …) so the order is self-explaining. No on-disk format change; non-interactive `status`/`update` output and index bytes are byte-identical (proven). Retires the **Low** BACKLOG item "Byte-weighted sort option for interactive-tree viewer". Branch: f–j phase checkpoints, squashed.

### Changes
- **`pkg/treeview.go`**: `Stats` gains `AddedBytes`/`ModifiedBytes`/`DeletedBytes` (`int64`), aggregated up every directory; `leafStats` retains the deleted leaf's last-known size (still excluded from live `Files`/`Bytes`); `ChangeSet` gains `DeletedSizes map[string]int64` and the deleted-union step uses it.
- **`pkg/update.go`, `pkg/comparison_sink.go`**: `changeCollector` gains `deletedSizes`; the single `add` write site is widened to `add(op, path, size)` (preserving the lock-free single-writer invariant); `scanWriteSink.record` captures the left entry's `FileSize()` (err→0) on `OpDeleted` — the only no-extra-walk source for the update path, since the entry is gone after the atomic rename.
- **`pkg/repo.go`, `pkg/repo_local.go`**: additive `UpdateResult.DeletedSizes` (`json:"deleted_sizes,omitempty"`), copied from the collector in `Apply`. `status.go` needs no change — the deleted size comes from the in-index tombstone the cache refresh retains (KD2 dual-source, one "last-known size" rule).
- **`cmd/dcfh/internal/tui/sort.go`**: add `sortChangeBytes` (default/zero value), rename `sortChange`→`sortChangeFiles`; `metric()` widened to `int64` (no overflow on large trees, no new G115 suppression); `label()` + `keyForRune` (`c`→bytes, `f`→files).
- **`cmd/dcfh/internal/tui/render.go`**: default `sortKey: sortChangeBytes`; footer legend `c/f/a/m/d/n`; stats-pane per-category byte annotations via `FormatHumanSize`.
- **`cmd/dcfh/update.go`**: threads `ChangeSet.DeletedSizes = result.DeletedSizes`.

### Notable
- **Dual-source deleted bytes resolve to one value.** `status` reads the deletion tombstone the cache-delta refresh keeps (with its `FileSize`); `update` carries the captured size on `ChangeSet.DeletedSizes`. Both resolve to "last-known size", so a single `Stats.DeletedBytes` total is consistent across launch paths — proven by one cross-path fixture (`TestPostRunTree_CrossPathByteIdentity`, status + update subtests against a real temp repo) rather than two divergent paths. On a path present in both sources the tombstone wins (the existing `seenDeleted` guard).
- **The #1 design risk became the most-tested seam.** The deleted-byte attribution asymmetry was flagged in planning and settled in design (KD2) before exec, so implementation had zero plan deviations.
- **Stats-pane bytes close the loop on the originating confusion.** The task was triggered by "why did this sort here?" — the pane now shows the bytes behind the order.
- **Security review: both exec-phase `cwf-security-reviewer-changeset` runs recorded `error` (cap exceeded).** This repo does not list `**/*_test.go` in `security.review.max-lines-exclude-paths`, so the four new test suites (411 lines) pushed the production-weighted count over the 500 cap even though the production code is ~154 low-risk lines (deleted sizes are `int64` from the index/collector, carried in a map, rendered only via numeric `FormatHumanSize`; `sanitiseLabel` untouched). Recorded as `error` per the CWF contract, not silently downgraded. `golangci-lint run ./...` → 0 issues; `-race -d=checkptr=0 ./pkg/` clean. A config follow-up to add test globs to the exclude list is filed to BACKLOG.
- **Incidental `go fix` modernisation** (pre-commit ran `go fix ./...`, rewriting `pkg/wire_handler.go` + `pkg/binary_entry_interface_test_framework_test.go` from `wg.Add`/`go func` to `sync.WaitGroup.Go`) is included in this task's squash — the change was produced during Task 12, so it lands with Task 12 rather than being curated out.

### Retired Backlog Items
#### Byte-weighted sort option for interactive-tree viewer

<!-- UID: eCnovEaVtApieCvmalPQNQ -->

Sorting is by change COUNTS (added+modified+deleted) because per-category byte sizes are not retained for deleted/old-modified files (design KD8). A byte-weighted sort would need the update collector to capture the left-entry size at OnLeftOnly/OnMatch and thread an aggregated byte delta onto the tree Stats. Deferred from task 11 as out-of-scope plumbing.

<!-- Note: Implemented as the new default change_bytes sort with change_files rename; deleted-byte plumbing added (collector left-size capture + dual-source builder). -->

## Task 11: `--interactive-tree` gdu-style post-run viewer for status/update

### Status: Complete (completed 2026-06-05, single session, under the 3–5 day / Medium-High estimate)
### Impact: `dcfh status` and `dcfh update` gain an opt-in `--interactive-tree` flag that, after the normal run, opens a full-screen gdu/Midnight-Commander-style viewer: a navigable directory tree on the left and a width-gated before/after stats pane on the right. Default-off and TTY-only (inert with `--json` or when piped), so existing behaviour is byte-for-byte unchanged (proven). Read-only — navigating never touches the index or filesystem. Sort is runtime-switchable (default = sum of added+modified+deleted, plus per-category and name, with reverse), which matters because `update` is destructive and the change snapshot is one-shot. No on-disk format change. **Raises the minimum Go toolchain to 1.25.0** (tcell requirement). Branch: f–j phase checkpoints, squashed.

### Changes
- **`pkg/treeview.go`** (new): terminal-free data layer — exported `Tree/Node/Stats/Category/ChangeSet`, the pure `buildTreeFromEntries` (path-split + up-tree aggregation; deleted paths unioned in count-only for the full-update case), the `BuildTree` skiplist adapter, and `sanitiseLabel`/`SanitiseLabel` (reject-by-default printable allowlist neutralising C0/C1/DEL/ESC/CSI/OSC and invalid UTF-8).
- **`pkg/repo.go`, `pkg/repo_local.go`**: `Repo.PostRunTree(ctx, ChangeSet)` (reloads the merged main+cache index via mmap — no second filesystem walk); additive `UpdateResult.Added/Modified/Deleted` and `ApplyRequest.CollectChanges`.
- **`pkg/update.go`, `pkg/comparison_sink.go`, `pkg/pipeline_update.go`, `pkg/pipeline_status.go`**: a lock-free `changeCollector` threaded through the canonical update pass only (never the cache-refresh delta pass), populating the change-set labels when requested.
- **`cmd/dcfh/internal/tui/`** (new package): tcell render layer — `Run`/`runScreen`, two-pane width-gated layout, navigation (arrows + hjkl + Enter), sort keys (`c/a/m/d/n` + `r` reverse), idempotent `sync.Once` teardown, rune-aware truncation of sanitised labels.
- **`cmd/dcfh/filters.go`, `status.go`, `update.go`, `common.go`**: per-command `--interactive-tree` flag, the `flag ∧ !--json ∧ IsTerminal(stdout)` guard, and the post-run launch.
- **`go.mod`/`go.sum`**: add `github.com/gdamore/tcell/v2` + `golang.org/x/term`; `go` directive 1.24.3 → 1.25.0. **`CLAUDE.md`** dependencies section updated to match.

### Notable
- **Two-layer split by purpose, not package.** The data layer lives *inside* `package dircachefilehash` (so it can name the unexported skiplist/entry types) but imports no terminal; only the exported `Tree` crosses to the `tui` package. This resolved the package-boundary blocker the plan-review caught, while keeping all correctness logic unit-testable without a TTY.
- **"No second filesystem walk" was reframed to "no second *filesystem* walk".** The stats pane needs the full file set with sizes, which the thin result structs discard; reloading the merged index (an mmap read) supplies it without re-scanning the tree.
- **Escape-injection defence verified in a real terminal.** A `pty.fork()` harness drove the actual `tcell` screen; a filename carrying `ESC[2J` + an OSC title-injection was escaped to inert text and rendered harmlessly — the allowlist (not a blocklist) is what makes this hold for bytes outside any enumerated sequence.
- **Collector is lock-free and provably so**: single comparison-goroutine writer, read after `wg.Wait()`; `-race` clean and independently confirmed by the FR4 security review.
- **Security review: f-phase `cwf-security-reviewer-changeset` → no findings.** The g-phase (testing) review hit the production-weighted line cap (exit 2) because that phase counts test files as production — recorded as `error` per the CWF contract; the production code was already cleared in f. `golangci-lint run ./...` → 0 issues (one rationale-bearing `//nolint:gosec // G115` on the bounded stdout-fd narrowing).
- **Deferred** (filed to BACKLOG, Low): wide-rune (CJK) column-width accounting (cosmetic) and a byte-weighted sort option (needs deleted/old-size capture). Counts are exact today; byte figures for changed files are current-state.

## Task 10: Re-enable checkptr in the race gate

### Status: Complete (completed 2026-06-04, ~1 day, within the 1–2 day estimate)
### Impact: The pre-commit `-race` gate now runs with **checkptr ON** (the Go default) — the `GOFLAGS="-gcflags=all=-d=checkptr=0"` suppression is gone. The gate can again catch genuine pointer-arithmetic bugs tree-wide; the zero-copy mmap accessors were made checkptr-clean rather than the checker being disabled (option 1, not the document-and-accept option 2). No on-disk format change, no public API change, zero-copy preserved (0 allocs/op on the accessor path). Retires the **Very High** BACKLOG item "Re-enable checkptr in the race gate". Branch: f/g phase checkpoints (`29667d0`, `61fff80`) + j-retro, squashed.

### Changes
- **`pkg/binary_entry.go`** (C1, `GetBinaryEntry`): replaced the `uintptr`-round-trip pointer computation with `unsafe.Add(unsafe.Pointer(&Data[0]), headerSize+Offset)`. Both operands are `int`, so the dead `//nolint:gosec // G115` and `//nolint:govet` suppressions were removed.
- **`pkg/format/entry.go`** (C2 `RelativePath`, C3 `calculatePathLength`): the trailing-NUL scan now walks an **integer length** over a single in-bounds base pointer (`base`/`&be.Path[0]`), materialising the result pointer only in the final `unsafe.String`/return expression. C3 preserves its `&be.Path[0]` start byte-for-byte (the pre-existing 8-byte disagreement with C2 is intentionally **not** unified here).
- **`pkg/entry_serialiser_test.go`**: the round-trip assertion now calls `RelativePath()` on the heap-backed buffer (was a raw byte scan with a now-false checkptr comment) — turning the headline acceptance scenario into a live, named regression for the heap-backed C2 path.
- **`.githooks/pre-commit`**: dropped the `GOFLAGS=...checkptr=0` prefix; comment rewritten to cite `unsafe.Add` provenance. The gate now runs `go test -race -short ./...`.
- **`implementation-guide/cwf-project.json`**: added `security.review.max-lines-exclude-paths: ["implementation-guide/**"]` so the exec-phase security-review cap measures production code, not CWF plan docs.

### Notable
- **`unsafe.Add` clears checkptr's *arithmetic* check but not the GC's pointer-validity check.** The first implementation attempt (holding `pathEnd = base+Size` live as an `unsafe.Pointer`) cleared the original "pointer arithmetic result points to invalid allocation" abort but introduced a *different* fatal — `found bad pointer in Go heap` — because the GC scans a live past-the-end pointer. Fixed by never holding an out-of-bounds pointer in a live variable (integer-length trim). The full-runtime acceptance bar (`go test -race ./...`, not a grep) is what caught this.
- **checkptr only bites heap-backed memory.** For true mmap regions `checkptrBase` returns 0 and the check is skipped — which is exactly why production never crashed and the disabled gate could hide the issue. TC-2 deliberately exercises the heap-backed path.
- **A pre-existing latent bug was found and preserved, not silently "fixed".** `RelativePath` starts the path at `Sizeof(Entry)`; `calculatePathLength` starts it at `&be.Path[0]` (= `Sizeof(Entry)-8`) — an 8-byte disagreement over the same memory. Preserved byte-for-byte and filed as a Medium backlog item for a proper canonical-offset audit.
- **Security review: f-phase and g-phase `cwf-security-reviewer-changeset` → both no findings** (the reviewer independently re-derived the C2 underflow guard and C3's guarded non-dereference). `golangci-lint run ./...` → 0 issues (one rationale-bearing `//nolint:gosec // G115` on a bounded `Sizeof-8` constant in C3).

### Retired Backlog Items
#### Re-enable checkptr in the race gate: make zero-copy accessors checkptr-clean

<!-- UID: temDXDAeF_GU-NDG1U4GlQ -->

The `.githooks/pre-commit` gate runs `go test -race` with checkptr globally
disabled (`GOFLAGS="-gcflags=all=-d=checkptr=0"`) because the zero-copy core
does intentional `unsafe.Pointer` arithmetic that checkptr flags. As a result
the race gate cannot catch genuine pointer-arithmetic bugs anywhere in the tree
— a real coverage hole.

Running `go test -race ./...` *with* checkptr enabled (the default) fails with
`checkptr: pointer arithmetic result points to invalid allocation` at multiple
zero-copy accessors, e.g.:
- `pkg/binary_entry.go:53-54` — `(*binaryEntryRef).GetBinaryEntry` (uintptr
  round-trip; `unsafe.Add` fixes this one).
- `pkg/format/entry.go` — `RelativePath` / `calculatePathLength` read the
  trailing variable-length path past the fixed `Entry` struct; checkptr objects
  when the test's backing allocation is struct-sized (`unsafe.Add` does NOT fix
  these — it is the struct+trailing-data pattern itself).

Goal: make the zero-copy accessors checkptr-clean (or scope them precisely with
`//go:nocheckptr` and/or adjust how the test framework backs entries so the
whole struct+path lives in one allocation checkptr can see), then re-enable
checkptr in the race gate so it catches real defects. Investigate whether any
checkptr hit reflects a genuine out-of-bounds read versus a tracking false
positive.

Acceptance: `go test -race ./...` passes with checkptr ENABLED (drop the
`-d=checkptr=0` flag from `.githooks/pre-commit`), with rationale recorded for
any `//go:nocheckptr` retained.

Identified during task 8 (dcfhfix non-destructive default), 2026-06-04, when a
manual `go test -race` surfaced the failures the gate's disabled-checkptr config
otherwise hides.

<!-- Note: Delivered as option 1 (fix): unsafe.Add + integer-length trimming made the zero-copy accessors checkptr-clean; gate re-armed (dropped -d=checkptr=0). -->

### New Backlog Items
- **Reconcile RelativePath vs calculatePathLength 8-byte pathStart discrepancy** (Medium) — the two accessors disagree by 8 bytes on where the path begins; audit which offset is canonical against the on-disk writer (`EntrySerialiser`) and fix the wrong one.

### Backlog Items Touched
- The `implementation-guide/**` exclude addresses CWF *process docs* tripping the security-review production-line cap. It is adjacent to — but does **not** close — the open Task-5/Task-9 Low item about discounting upstream-vendored `.cwf/**` from the cap; that remains open (a different path set with different trade-offs for pure-upgrade tasks).

## Task 9: Upgrade CWF to v1.1.177 via cwf-manage update

### Status: Complete (completed 2026-06-04, ~1 day, within the <0.5–1 day estimate)
### Impact: The installed CWF tooling subtree moves v1.1.169 → v1.1.177 (8 upstream tasks: T170–T177). `cwf-manage update v1.1.177` applied in a single clean pass — no artefact-conflict prompt, no perms abort, no `fix-security` pass — and `cwf-manage validate` is exit 0. No dircachefilehash source changed (`git diff --stat <baseline>..HEAD -- pkg cmd go.mod go.sum` empty); the only consumer-authored writes were `.cwf/version` and this task's workflow docs. CWF lives only on the `local-*` line, so the CWF-free public `main` is untouched.

### Changes
- **CWF subtree v1.1.169 → v1.1.177** via subtree remove-then-re-add (`.cwf/`, `.cwf-skills/`, `.cwf-rules/`, `.cwf-agents/`), driven by `cwf-manage update`. 20 skill + 5 agent + 1 rule symlinks recreated; settings-merge added 0 entries.
- **`.cwf/version`**: `cwf_version`/`cwf_ref` → `v1.1.177`; `cwf_sha` → the **annotated-tag object** `1cae055bf1b52bea0fd9b0cfce63871893757ab7`.
- **T176 doc-split landed**: `.cwf/docs/workflow/workflow-steps.md` is now a ToC pointing at 10 per-phase files under `workflow-steps/`; the plan-phase SKILL Step-5 references repoint accordingly (all symlinks resolve).

### Notable
- **`cwf_sha` records the tag-object SHA, not the commit — by design for *this* upgrade.** T175 (ships *in* v1.1.177) changes the writer to record `git rev-parse <ref>^{commit}`, but it is **forward-only**: the authoritative `.cwf/version` write is performed by the *outer*, currently-installed **v1.1.169** cwf-manage (pre-T175), whose `resolve_sha` has no `^{commit}`. The commit form (`ed664b25…`) will land only on the *next* upgrade. Predicted by reading the installed `cwf-manage` source during planning (lines 209/448/502–510) — not the T175 changelog headline — and confirmed live. Same pattern as T159 (`git_describe_version`).
- **T170 perms-ceiling self-cleaned the laydown.** The exact-perms pass tightened drifted modes (agent `.md` 0600→0444, `.cwf/scripts/**` 0700→0500) back to the recorded ceiling during the update, so `validate` was clean on the first run with no separate `fix-security`.
- **Clean run, unlike Task 5.** The v1.1.163 `rules-inject` artefact defect that aborted Task 5's first attempt was fixed by T167; this span (170→177) carried no analogous packaging defect and the retained revert escape hatch was never needed.
- **Security review recorded `error` in both exec phases — the documented contract, not a finding.** `security-review-changeset` exited `2` (1759 / 1906 production lines > the 500 cap) because the changeset is entirely upstream-vendored CWF content with no `max-lines-exclude-paths` discount configured; the deterministic `cwf-manage validate` (sha256 + perms) is the integrity gate and passed.

### Backlog Items Touched
- **Augmented** (not retired) the Task 5 follow-up *"Configure security.review.test-paths to exclude upstream-shipped CWF directories"* (Low) with Task 9's second data point and a caveat: discounting `.cwf/**` from the cap would flip a *pure* upgrade task from "error/skip" to "invoke the subagent on the entire vendored delta" — so the config fix is better-aimed at *mixed* tasks. No new backlog item created (the concern was already tracked).

## Task 8: dcfhfix — default to non-destructive fix-to-new-file

### Status: Complete (completed 2026-06-04, ~1 day, within the 1–2 day estimate)
### Impact: `dcfhfix` no longer mutates a potentially-corrupt index in place by default. Every write path now preserves the pre-repair original at a visible `<index>.pre-fix-<UTC>` sibling *before* the atomic rename, matching the safety posture of `fsck -n`/`git fsck`. The legacy in-place behaviour survives behind a `--force`-gated `--edit-in-place` opt-out. The on-disk contract is purely additive — the repaired index still lands at the original path — so the change is backwards-compatible for anything that reads the result and trivially reversible. Retires the **Medium** BACKLOG item of the same name. Branch: 9 phase checkpoints (a `2a21d23` … i `14594ea`) + j-retro, squashed.

### Changes
- **`cmd/dcfhfix/promote.go`** (new, 143 LOC): `promoteRepairedIndex` is the single choke-point all four write paths route through. `preserveOriginal` copies the original to a `.pre-fix-<UTC>` sibling via `os.OpenFile(O_WRONLY|O_CREATE|O_EXCL)`, classifying any EEXIST occupant with `Lstat` (regular → advance a bounded `-1`…`-100` counter; non-regular → hard refusal) and cleaning up the partial sibling on any copy/sync failure (NFR5: preserve-before-rename, never consume the temp on a failed preserve). `validateEditInPlaceGate` refuses lone `--edit-in-place` without `--force`; `reportDryRunPreservation` previews the action.
- **`cmd/dcfhfix/{main,entry_workflow_main,entry_append_remove}.go`**: replaced the four raw `os.Rename` promotions (header edit, entry edit, entry append, entry remove) with `promoteRepairedIndex`; un-blanked the header path's `*ParsedOptions`; added the `--edit-in-place` option, the gate call, and dry-run previews; removed a stale `entry resort` reference from usage/help.
- **`cmd/dcfhfix/DESIGN.md`**: non-destructive default recorded under Safety Features.
- **`go.mod`**: Go toolchain `go1.26.3 → go1.26.4` (forced — govulncheck hard-failed on GO-2026-5039/5037 in the 1.26.3 stdlib during the f-phase commit).
- **Tests** (`promote_test.go` +399, `promote_integration_test.go` +340): unit coverage of the helpers (naming, byte-identical preserve, symlink/dir refusal, EEXIST counter, bound exhaustion, gate matrix) and a per-write-path integration matrix (default preserves / `--edit-in-place` suppresses), plus force-gating refusal, dry-run, `fixes`-stack coexistence (FR5), message/quiet matrix, and NFR5 failure-ordering.

### Notable
- **One choke-point made the behaviour change a four-line call-site diff.** Routing all four paths through `promoteRepairedIndex` kept the change small, reviewable, and rollback-trivial (additive on-disk contract).
- **`O_EXCL` + Lstat-classify is the safe sibling-write idiom.** EXCL prevents clobbering; classifying the EEXIST occupant (advance on regular, refuse on symlink/dir/device) prevents writing through a non-regular path. Bounded retry (100) prevents spinning.
- **Self-inflicted process error, caught in-task.** A plain `go test -race` checkptr failure was briefly mistaken for a commit blocker before reading `.githooks/pre-commit` — which *deliberately* disables checkptr (`-d=checkptr=0`) for the zero-copy core. Not a regression; the gate's reduced power is now tracked by a **Very High** backlog item.
- **Security review: f-phase `cwf-security-reviewer-changeset` → no findings; `golangci-lint run ./...` → 0 issues** (rationale-bearing `//nolint:gosec // G304/G302` on the O_EXCL open).

### Retired Backlog Items
#### dcfhfix: default to non-destructive fix-to-new-file

<!-- UID: 6f6JEDE3gTRBfqGMXtr-Iw -->

Medium-priority item proposing `dcfhfix` preserve the original and require an explicit opt-in for in-place edits. Delivered as specified: non-destructive default across all four real write paths (header/entry-edit/append/remove — the docs' `scan` path does not exist), original preserved at a timestamped `.pre-fix-<UTC>` sibling, `--edit-in-place` gated behind `--force`, with help/DESIGN updated. Reconciled against the *existing* `--backup`/`fixes` stack during requirements: the sibling **complements** the backup stack rather than replacing it.

### New Backlog Items
- **Re-enable checkptr in the race gate** (Very High) — make the zero-copy accessors checkptr-clean so the `-race` gate (currently `-d=checkptr=0`) can catch genuine pointer-arithmetic bugs tree-wide.
- **`.pre-fix-*` sibling retention/GC** (Low) — optional cleanup subcommand if preserved siblings accumulate enough to annoy.
- **Fault-injection seam for `preserveOriginal`** (Low) — to cover the residual Sync/Close/Lstat defensive branches (75.8% → 100%).

## Task 7: Clear pre-existing full-tree golangci-lint failures (cyclop, unparam)

### Status: Complete (completed 2026-05-31, < 0.5 day, on estimate)
### Impact: Makes `golangci-lint run ./...` green across the whole tree — 0 issues, down from 3. These three findings were masked by the `.githooks/pre-commit` `--new` staged mode and only surfaced on a full-tree run, blocking any future `--all` CI lint gate. All fixes are behaviour-preserving; on-disk index format and CLI output are byte-identical. Branch: 3 planning checkpoints (a/d/e) + f-exec (`77af72c`) + g-exec (`4e25ada`) + j-retro.

### Changes
- **`pkg/filter_run.go`**: extracted the `case "scan":` body of `resolveOneSelector` into a new unexported `resolveScanSelector(metaDir)` helper. The recursive `case "all":` inherits it unchanged. cyclop 21 → within threshold; pure code movement.
- **`cmd/dcfhfind/main.go`**: extracted the four state-dependent cases (`--min-size`/`--max-size`/`--start-date`/`--end-date`) of `parseTestToken` into `(p *ExpressionParser) parseStatefulArgTest`. `parseTestToken` delegates and returns early when `handled`. cyclop 21 → within threshold.
- **`pkg/binary_entry_scan_test.go`**: removed the unused `t *testing.T` parameter from `(*scanTestHelper).createTestEntry` (unparam) and updated its 4 call sites. The two sibling `createTestEntry` methods (`skiplistTestHelper`, `indexFileMmapTestHelper`) legitimately use `t` and were left untouched.
- **`cmd/dcfhfind/expressions_test.go`**: added `TestParseStatefulArgTest` (7 sub-cases) covering the four stateful tokens and pinning the `handled=true`-on-error invariant — closing the only coverage gap the refactor touched.

### Notable
- **The `handled=true`-on-error invariant.** Each moved case returns `handled=true` even on its error paths, so a malformed `--min-size`/`--start-date` surfaces its error rather than falling through to the `argTestTable` lookup. Preserved verbatim and now guarded by TC-4.
- **Name-collision caveat (flagged by plan review).** Three distinct `createTestEntry` methods share the name across receivers; only `scanTestHelper`'s `t` is unused. A blanket find-replace would have broken ~9 unrelated call sites — the per-receiver scope avoided it.
- **Security review: empty changeset.** Go-source-only change; the CWF changeset reviewer scopes to CWF-internal/shebang-script files, so Go is covered by the always-on gosec floor (`golangci-lint run ./...` = 0 issues), not the semantic changeset pass.

### Retired Backlog Items
#### Clear pre-existing full-tree golangci-lint failures (cyclop, unparam)

<!-- UID: FSbUFTiZg7IAcai0sJW1Kg -->

Identified in Task 2 (Low priority) when gosec was wired into `.golangci.yml`, and explicitly carved out of Task 6's gosec scope. The three non-gosec findings — `parseTestToken`/`resolveOneSelector` cyclop overruns and the `createTestEntry` unparam — are now fixed via behaviour-preserving extract-method refactors plus an unused-parameter removal. `golangci-lint run ./...` is green tree-wide, unblocking a future hooks `--all` CI lint mode.

## Task 6: Triage deferred gosec findings (perms, subprocess, pprof, http timeout, G304 paths)

### Status: Complete (completed 2026-05-31, ~1 day within the 0.5–1 day estimate)
### Impact: Closes out the gosec security gate. The backlog premise (written at Task 2) was largely stale — perms (G301/G302/G306), subprocess (G204), pprof (G108) and http (G114) had all been handled per-line in Tasks 3–5; only **G304** (file-path-from-variable) remained a blanket exclude. This task audits every gosec exclude and per-line suppression against empirical ground truth, converts the G304 blanket exclude to **23 per-line, trust-classified `//nolint:gosec // G304` suppressions**, and corrects mislabelled comments — leaving `golangci-lint run ./...` gosec-clean with no untriaged debt. No project runtime behaviour changes (comment/config/doc only; on-disk index format and CLI output byte-identical). Branch: 5 planning checkpoints + f-exec (`90ff0f2`) + g-exec (`60e79d4`) + j-retro.

### Changes
- **`.golangci.yml`**: removed `G304` from `gosec.excludes` (now G103/G401/G505 only); added an inline note documenting the conversion. G115 already active (Task 3.3); perms rules already active (Tasks 3–5).
- **21 G304 per-line suppressions** added at the previously blanket-excluded sites: `cmd/dcfhfix/{entry_append_remove,entry_workflow_main,main}.go` (CLI-arg index paths), `pkg/index.go` (own `.dcfh` index opens), `pkg/recovery.go`/`pkg/snapshot.go` (`.dcfh`-internal reads), `pkg/fsdedupe/fsdedupe_linux.go` (scan candidate, `O_NOFOLLOW`), `pkg/hash.go:82/186` (generic hasher — the one untrusted-reachable open, suppression **cites** the `resolveRel`→`hasPathPrefix` wire guard), `pkg/wire_handler.go:398` (operator cache path).
- **2 comment corrections** `G703`→`G304`: `cmd/dcfh/dcfh.go:26,43` (`os.Create` of `DCFH_CPUPROFILE`/`DCFH_MEMPROFILE` env vars) — these emit G304, not G703.
- **CLAUDE.md** Security Review section: removed the stale "G115 is a real deferred bug" wording; recorded the final exclude set (G103/G401/G505), the G304 conversion, and a G703 note.

### Notable
- **Empirical method overturned the plan's central FR4 assumption.** Phases a–e assumed `G703` was *not* a gosec rule and that the `os.WriteFile(dst,…,Mode())` sites would emit **G306**. The scratch ground-truth run proved **G703 is a real gosec rule** in v2.11.2 ("Path traversal via taint analysis"): `pkg/recovery.go:414` and `pkg/snapshot.go:448` already cite the **correct** rule → **accept** (the base-name `dst` origin was verified, not rubber-stamped). The genuinely mislabelled comments were the *other* pair (the env-var `os.Create` sites). Design Decision 1 ("trust the tool, not the comment text") is exactly why this surfaced.
- **G304 policy = CONVERT.** Decision 4 forces conversion when any *untrusted live* G304 site exists. `pkg/hash.go:82/186` is reachable from wire-supplied `req.Paths` via `RemoteHandler.hashOne`; its per-line suppression cites the existing `resolveRel`/`hasPathPrefix` escape guard rather than letting a blanket exclude silence a trust-boundary site. No code `fix` was needed — the guard already existed.
- **G304 live-site count was 21, not the backlog's "27"** (a stale Task-2 figure).
- **Process incident, fully recovered.** A `cd` into the disposable scratch worktree left the shell CWD there, so subsequent `cd "$(git rev-parse --show-toplevel)"` resolved to the *worktree* root: the implementation edits, lint, and tests all ran in the worktree and were deleted with it. The work survived as a dangling `git stash` commit (`a49e33b`, "task6-verify") taken during verification, recovered via `git fsck --unreachable`, re-applied to the main tree, and re-verified from scratch (gosec-clean, `go build`, full `go test -race` green). The committed changeset is provably identical to what passed verification.

### Retired Backlog Items
#### Triage deferred gosec findings (perms, subprocess, pprof, http timeout, G304 paths)

<!-- UID: -tIVnom0KHZGMhDBae3Iew -->

Identified in Task 2 when gosec was wired into `.golangci.yml`. The deferred rules were triaged across the intervening tasks (perms/subprocess/pprof/http handled per-line in Tasks 3–5; G115 re-enabled in Task 3.3); this task closed the remaining work — the G304 blanket exclude — by converting it to 23 trust-classified per-line suppressions and reconciling all suppression-comment rule IDs against gosec's actual emission. Gate verified gosec-clean. (The separate Low-priority "cyclop/unparam full-tree lint" backlog item is explicitly **not** part of gosec scope and remains open.)

## Task 5: Upgrade CWF to v1.1.169

### Status: Complete (completed 2026-05-29, ~1 day across 2 sessions vs <0.5 day estimate — ~2× variance attributable entirely to the v1.1.163 packaging defect)
### Impact: Operational chore — upgrades the installed CWF subtree from v1.1.155 to v1.1.169 (SHA `473baea2dd1d77bac9f100a1036f091eeccd0a4b`, the annotated-tag object SHA). Retires the **Medium**-priority BACKLOG item "Upgrade CwF v1.1.155 to v1.1.163" — repointed forward to v1.1.169 mid-task because the original target carried a packaging defect (upstream T167) that aborted `cwf-apply-artefacts` under non-TTY on every consumer. The pivot resolved that blocker by construction (T167 dropped the offending `rules-inject` manifest artefact entirely) and picked up T164/T165/T166/T168 as side benefits. Branch tip: 9 install.bash auto squash commits + 1 post-laydown metadata commit + 6 phase checkpoints. `cwf-manage validate: OK` on completion; all 6/6 success-path TCs pass.

### Changes
- **`.cwf/`, `.cwf-skills/`, `.cwf-rules/`, `.cwf-agents/`**: replaced wholesale at v1.1.169 via `cwf-manage update v1.1.169` (subtree path; the v1.1.155 wrapper delegates laydown to the target ref's `scripts/install.bash`). 9 auto-generated squash commits, no manual edits.
- **`.cwf/version`**: rewritten with `cwf_version=v1.1.169`, `cwf_ref=v1.1.169` (flipped from `HEAD`), `cwf_sha=473baea2…`, plus new field `cwf_install_manifest_sha=e1926a2f…` (added in v1.1.169 as part of T167's INV-1/INV-2 plumbing).
- **`.claude/settings.json`**: settings-merge added 1 `SubagentStop` hook entry (matcher `cwf-security-reviewer-changeset`, command `.cwf/scripts/hooks/subagentstop-security-verdict-guard`, timeout 5; T162 contract) plus 3 allowlist entries for new helper scripts. Existing `Stop` hook intact.
- **No project source code touched.**

### Notable
- **The v1.1.163 attempt failed at `cwf-apply-artefacts`** because that version's manifest's `rules-inject` source pointed at an empty placeholder file (`.cwf/templates/install/rules-inject.txt`, SHA `e3b0c442…`) while the subtree shipped `.cwf/rules-inject.txt` populated (331 bytes). `apply_replace` saw on-disk ≠ baseline ≠ new and aborted on the 3-way conflict under no-TTY. Upstream Task 167 (in v1.1.167) acknowledged this as a packaging defect and dropped the artefact entry entirely (subtree becomes the sole distribution mechanism). We pivoted forward to v1.1.169 rather than working around with `CWF_UPGRADE_RESOLVE=keep`.
- **Recovery from the half-applied v1.1.163 state was non-destructive.** Soft-reset + targeted `git checkout -- .cwf .cwf-skills .cwf-rules .cwf-agents .claude` + `git checkout -- .cwf/version` + drop 3 orphan untracked helper files. No `git reset --hard` (the user had explicitly denied that). The pattern is now codified in d-plan Step 2 as the documented escape hatch for any future laydown abort.
- **T166's subtask-aware fix delivered observable consumer-side value.** Same branch state under v1.1.155 had `task-context-inference` returning `inconclusive, uncorrelated, task_nums: 2,5`. Under v1.1.169 it returns `conclusive, correlated, task_num: 5, workflow_step: f-implementation-exec`. First in-band confirmation of T166 in this consumer.
- **Plan-prediction correction**: `cwf_sha` is the **annotated-tag object** SHA from `git rev-parse v1.1.169` (= `473baea2…`), not the dereferenced commit from `git rev-list -n1` (= `0764380…`). The v1.1.163 attempt's TC-1 had this inverted; the v1.1.169 plan corrected and observed it.
- **Plan-review subagents found real gaps.** 4-parallel reviewers (improvements/misalignment/robustness/security) against the d-plan caught 8 substantive issues: precondition HEAD gate, deterministic half-applied probe, per-invocation (not per-artefact) `CWF_UPGRADE_RESOLVE` semantics, `git clean -fdx --dry-run` in revert path, hook-helper executable check, smoke-test pass/fail rubric, named-path staging in commit, and the manifest/hashes-ride-the-subtree-commit clarification. None fired on the clean v1.1.169 run — they're insurance for future consumer upgrades.
- **Security-review state recorded as `error: cap exceeded`** in both f-exec and g-exec. The helper reports `reviewed 19 files, 2252 lines (1632 production), anchor=07366ad`. Anchor at the task baseline includes the entire v1.1.169 laydown as production. The actually-new-in-this-task surface (settings.json hook entries, .cwf/version, workflow MD) is small and surfaced inline. Filed BACKLOG follow-up: configure `security.review.test-paths` to exclude upstream-shipped CWF directories so future upgrades don't trip the cap by construction.

### Retired Backlog Items
#### Upgrade CwF v1.1.155 to v1.1.163

<!-- UID: UsIEldHP_llCWdO2O3mCNA -->

The installed CwF tooling was v1.1.155, pinned via the subtree method from `file://~/repo/coding-with-files`. The original BACKLOG item targeted v1.1.163 to pick up a `security-review-changeset` empty-changeset fix observed during Task 3.3's f-phase. Landed as v1.1.169 instead — the v1.1.163 target carried an unrelated `rules-inject` packaging defect (upstream T167) that aborted `cwf-apply-artefacts` under non-TTY. Pivoting to v1.1.169 resolved that defect by construction and also picked up: T164 (hierarchy-aware validation), T165 (template-reference linter), T166 (subtask-aware context inference — *observably broken* on this branch under v1.1.155, *fixed* under v1.1.169), and T168 (production-weighted security-review cap). Verified end-to-end: `cwf-manage status` reports v1.1.169 with `cwf_sha=473baea2…`; `cwf-manage validate` exit 0; all 6/6 success-path TCs PASS.

## Task 4: Move FileSize/ByteSize to int64 in v4 and core

### Status: Complete (completed 2026-05-27, ~0.5 day — within the 0.5–1 day estimate)
### Impact: `os.FileInfo.Size()` is `int64`, but the on-disk `ByteSize` was `uint64`, so every bridge between them was a gosec-G115-flagged signed↔unsigned conversion. Task 3.3 had annotated 7 of these on the `FileSize`/`.Size()` path. This task reinterprets the on-disk size field as signed `int64` throughout `pkg/format` and core, retiring those 7 suppressions **by removing the conversions** rather than re-suppressing. It is a signedness reinterpretation of an already-8-byte field — **not** a format bump: `CurrentIndexVersion` stays 4 and v4 indices round-trip byte-identical.

### Changes
- **`pkg/format/vocabulary.go`**: `ByteSize` alias `uint64`→`int64` (the single load-bearing edit). The `Entry`/v2/v3/v4 struct fields, codec `Get/SetFileSize`, and `transcode.go` follow transparently via the alias.
- **Interfaces + 7 implementors** retyped to `int64`: `BinaryEntryInterface.FileSize`, `FilterEntry.FileSize`, and their `binaryEntryAdapter`/`entryInfoAdapter`/`scanFilterEntry`/`BEScanEntry`/`BESkiplistEntry`/`BEIndexFileMmapEntry`/`mockBinaryEntry` implementations. `needsHash` compares FileSize inline as `int64` (pulled out of the `uint64`-typed field slice) to avoid re-introducing a conversion.
- **Signed size-threshold plumbing**: `ParseSizeBound`→`int64` (with an explicit leading-sign guard preserving the unsigned-magnitude grammar `ParseUint` enforced), `SizeBoundString`, `FilterOptions.MinSize/MaxSize`, `MinSizeTest.Min`, `MaxSizeTest.Max`, `FindOptions.ExactSize`, `dedupeDefaultMinSize`. `EntryInfo`/`EntryJSON` `FileSize`, `ValidationConfig.MaxFileSize`, and the dcfhfix repair parse (`parseInt64`) all signed end-to-end.
- **Corruption floor (SC3)**: a negative `FileSize` (the only value the signed reinterpret can newly produce, from a corrupt/≥2⁶³ legacy field) is rejected fail-closed by `validateFileSizeBounds` (recovery.go) and the dcfhfind corruption checks — mirroring the pre-1885 wall-time underflow guard.
- **7 size G115 suppressions retired** (binary_entry_scan:74, scan:262, filter SizeTest, comparison_sink ×3, metastore) by deleting the cast. `golangci-lint run ./...` reports **0 G115** whole-tree; the `--new` staged gate is clean.

### Notable
- All four success criteria verified (g-testing-exec.md): SC1 v4 byte-identical + large-positive round-trip, SC2 0 G115 whole-tree + `--new` clean + the 7 lines suppression-free, SC3 legacy decode unchanged + negative-size fail-closed, SC4 full suite + race green. 0 escaped defects.
- `fsdedupe` byte totals (`BytesReclaimed`/…, `fileTarget.size`) and the dupes.go formatting casts are a **distinct `uint64` type** with its own JSON contract — deliberately out of scope (3 suppressions retained there), recorded not deferred.
- The four-reviewer implementation-plan pass converted a "looks like one line" change into a correctly-counted 27-file compiler-driven ripple before exec; the two in-flight additions (`ParseSizeBound` sign guard, `validateFileSizeBounds` cyclop extraction) were second-order interactions only the build/lint gate surfaces.
- Closes the **Medium** BACKLOG item "Move FileSize/ByteSize to int64 in v4 + core" (carried the stale "subtask 3.4" naming; landed as top-level Task 4).

## Task 3: Fix inode/device truncation and re-enable gosec G115

### Status: Complete (parent task; completed 2026-05-26 — ~4 calendar days across 3 subtasks vs a ~1.5–2 week single-task estimate)
### Impact: `dcfh` stored `Dev`/`Ino` as `uint32` and keyed hardlink dedup on a truncated `[2]uint32`, silently collapsing distinct files as hardlinks on large-inode filesystems (XFS, Btrfs, large ext4). This parent task eliminates that by widening `Dev`/`Ino` to 64-bit and, to make the change single-sited, first encapsulates the entire versioned on-disk format behind one module (`pkg/format`) — then re-enables the gosec G115 gate Task 2 had deferred. Closes the **Very High** inode/device-truncation backlog item.

### Changes (delivered across three subtasks — see their entries below for detail)
- **3.1 (chore)** — extract `pkg/format` as the single, cycle-free owner of the on-disk layout (vocabulary, canonical `Entry`/`Header`, bounds-checked codec, version constants/validation); migrate core + dcfhfix onto it; delete both dcfhfix duplicates and the parallel offset table. No width/version/behaviour change.
- **3.2 (feature)** — add the owned `version → DecodeStrategy` dispatch seam and give `pkg/format` ownership of the write version, so the v4 bump becomes "flip one dispatch arm". No format change.
- **3.3 (bugfix)** — widen `DevID`/`Inode` to `uint64` (on-disk format **v4**); legacy v2/v3 read via a bounds-checked heap transcode; `dupes` key `[2]uint64`; ingest truncation removed; gosec G115 re-enabled and whole-tree clean.

### Notable
- All five parent success criteria verified end-to-end on the merged branch (f-implementation-exec.md): full-width dev/ino + full-width dupes key, single-module format ownership, v2/v3→v4 heap-transcode round-trip, G115 active with 0 whole-tree findings, full race suite green.
- The decomposition retired both named high-priority risks structurally: the no-behaviour-change extraction (3.1) landed and was verified green before any width/version change (3.3), and the type-alias vocabulary made the widen a compiler-driven audit rather than a manual cross-codebase sweep.
- Five pre-existing latent defects (dcfhfix `GetPath` offset + header over-read, a v3-header truncation over-read, a use-after-munmap, and a `GetDev`/`GetIno` width over-read) were found and fixed in-flight via planned gates; 0 escaped.
- G115's whole-tree count went 63 → 52 → 52 → **0**; the Dev/Ino class fixed structurally (zero suppressions on it). Three pre-existing non-G115 findings (cyclop ×2, unparam ×1) in untouched functions remain backlogged — not regressions; the enforcing `--new` gate is clean.

## Task 3.3: Widen Dev/Ino to uint64 and re-enable gosec G115

### Status: Complete (subtask of Task 3; completed 2026-05-25, within the 2–3 day estimate)
### Impact: dcfh stored `Dev`/`Ino` as uint32 and keyed hardlink dedup on a truncated `[2]uint32`, so on large-inode filesystems (XFS, Btrfs, large ext4) two distinct files whose low 32 bits collided were silently treated as hardlinks and one was dropped from `dcfh dupes`. This widens `DevID`/`Inode` to `uint64` (on-disk format **v4**), removes the ingest truncation, and re-enables the gosec G115 gate that was disabled to land Task 2. Closes the parent's **Very High** backlog item.

### Changes
- `pkg/format`: `DevID`/`Inode` `uint32`→`uint64`; `CurrentIndexVersion` 3→4 (every entry field after `Ino` shifts +8). v4 is written exclusively.
- Legacy read-as-transcode: v2/v3 indices load via a new bounds-checked `TranscodeLegacyIndex` into a v4-layout heap image (never cast in place); `StrategyForVersion`'s legacy arm flipped `DecodeZeroCopy`→`DecodeHeap`; both mmap loaders branch on the strategy and back the index with a `heapBacked` `mmapIndexFile` (`Cleanup` never munmaps the GC buffer).
- Per-version layout split: `entry_layout.go` + `v2_layout.go`/`v3_layout.go`/`v4_layout.go`, with build-time assertions pinning v3==v2 and v4==v2+8; `layoutForVersion` is a fail-closed per-version switch. `SafeEntry`/dcfhfix reads are version-aware; `GetDev`/`GetIno` read legacy fields as uint32 and widen (`narrowDevIno`).
- Ingest/consumers: removed both truncation casts (`binary_entry_scan.go`, `scan.go`); `dupes` dedup key is `[2]uint64`; the two accessor interfaces, their implementers, and backing struct fields widened.
- dcfhfix: read-old/write-v4 — `createTempIndexWithHeader` stamps a v4 header (fixing a corrupt v3-header-over-v4-entries output), version threaded into `NewValidatedEntry`/`NewSafeEntry`, two size floors made version-aware.
- Deleted dead `BEIndexFileIOEntry` (a parallel cast site).
- Re-enabled gosec **G115** (`.golangci.yml`): `golangci-lint run ./...` reports 0 G115; the Dev/Ino truncation class fixed structurally (zero suppressions on it), 55 provably-safe sites annotated per-line with rationale.
- Tests: v3 decode-via-`DecodeHeap` (both loaders, every field), v4 round-trip byte-identity, `TranscodeLegacyIndex` positive + fail-closed (incl. oversized `EntryCount` with no allocation), `layoutForVersion` table, dupes-correct-on-large-inodes, heap-backed `Cleanup` no-munmap, dcfhfix v4 stamp. Committed goldens `testdata/v3.idx` (genuine, captured pre-bump) + `testdata/v4.idx`, and `.gitattributes *.idx binary`.

### Notable
- The width fix is structural, not suppression: G115 stays active and the Dev/Ino/EntryCount/Size conversions were resolved by widening, not `//nolint`.
- A real decode defect was caught in exec: `GetDev`/`GetIno` read 8 bytes regardless of version, over-reading a legacy entry's Dev into Ino — fixed with the per-layout `narrowDevIno` flag.
- Accepted degradation: pre-existing v3 entries already lost their high Dev/Ino bits at ingest; the v4 bump rewrites them on the next `update`, so there is no separate migration tool.
- The changeset security review returned an empty changeset (CwF v1.1.155 uncommitted-diff bug + by-design Go-code scoping); reviewed manually (no findings, two category-(e) pattern notes) and a v1.1.163 upgrade was backlogged.
- Follow-up subtask 3.4 backlogged: move `FileSize`/`ByteSize` to `int64` and ring-fence the uint64→int64 cast in the transcoder, retiring ~6 G115 suppressions (on-disk-compatible).

### Retired Backlog Items
#### Inode/device truncation makes dcfh dupes under-report on large-inode filesystems

<!-- UID: G8wMPKWk30TCjT_SwlQUtQ -->

Retired from BACKLOG (was **Very High**, identified in Task 2). Closed by this task: `DevID`/`Inode` widened to `uint64` (format v4), both ingest truncation casts removed, dedup key now `[2]uint64`, and gosec G115 re-enabled and structurally clean.

## Task 3.2: Add version-aware read/write dispatch seam in pkg/format

### Status: Complete (subtask of Task 3; completed 2026-05-24, within the 1–2 day estimate)
### Impact: The index load path's "cast the mmap to the entry layout" step was implicitly correct only because every shipped version (v2, v3) has a byte-identical entry layout — there was no owned decision tying a version to *how* it is materialised, and no gate rejecting an out-of-range version byte before use. Task 3.2 makes that decision an explicit, single-owned, tested seam (`StrategyForVersion`) and gives `pkg/format` ownership of the write version, so Task 3.3's v4 becomes "flip one dispatch arm", not "add a new load-path branch". No on-disk format, width, or version change.

### Changes
- Added `pkg/format/version_dispatch.go`: `StrategyForVersion(version) → (DecodeStrategy, error)`, a switch-with-default that maps current/recognised-legacy versions to `DecodeZeroCopy` and rejects everything else — never raw-indexed by the untrusted version byte. (`DecodeHeap` is intentionally absent until v4 gives a legacy entry layout to decode in 3.3.)
- `SetHeaderForWritableIndex` dropped its `version` parameter and now sources `CurrentIndexVersion` from `pkg/format`; all three production writers migrated (compiler + grep confirmed no caller passes a version).
- Consolidated the version gate and a header-size bounds guard into one shared `checkEntryRegionAccess`, called by both top-level mmap loaders (`openAndValidateIndex`, `loadIndexFromFileWithTracking`); extracted `parseTrackedEntries` to keep the tracking loader under the cyclop limit.
- Added `pkg/format/version_dispatch_test.go` (resolver table, 100% coverage) and `pkg/version_dispatch_load_test.go` (out-of-range rejection + v3-header truncation, both loaders, race-clean).

### Notable
- The header-size guard closed a **latent v3-header truncation over-read**: an 88–103-byte file with a v3 header passed the old `V2HeaderSize` size check and then panicked slicing `data[104:]`. It now fails closed. The planned truncation test (TC-4) caught a use-after-munmap in the first guard cut — reading `header.Version` after the mmap was released — fixed by forming the error before any unmap.
- gosec G115 unchanged at 52 (the 3.1 baseline); no on-disk format change, so v2/v3 indices still load and write byte-identically.
- Deliberately the *non-speculative* half of the parent's read-old/write-new model: the concrete legacy entry decoder, dcfhfix repair read-path resolver adoption, `BEIndexFileIOEntry.readEntryData` routing, the `Dev`/`Ino` widening, and re-enabling G115 are deferred to Task 3.3, where v4 gives them a divergent layout to exercise.

## Task 3.1: Extract pkg/format as single owner of on-disk layout

### Status: Complete (subtask of Task 3; completed 2026-05-24, well under the 2–4 day estimate)
### Impact: The on-disk layout (entry/header structs, field widths, offset tables, version constants/validation) was duplicated across `pkg` and `cmd/dcfhfix`, so the upcoming inode/device width change (Task 3.3) would have had to be applied in several places. A new `pkg/format` package is now the single, cycle-free owner of that layout; core and dcfhfix alias onto it. No on-disk format, field-width, version, or behaviour change.

### Changes
- Added `pkg/format`: vocabulary aliases (`DevID`/`Inode`/`WallTime`/… — same-width, single owner of width/signedness), canonical `Entry` + `Header` (with all methods), version constants + `headerSizeForVersion`/`ValidateVersion`, and a two-tier bounds-checked `SafeEntry` codec (generic `readField`/`writeField`). Verified cycle-free via `go list`.
- Migrated `pkg` (`type binaryEntry = format.Entry`, `type indexHeader = format.Header`, thin forwarders, `asFilterEntry` → free function, exported clean-bit methods) and `cmd/dcfhfix` (deleted the duplicate `binaryEntry`/`indexHeader` + the parallel `unsafe.Offsetof` table; now imports `pkg/format`).
- Fixed two latent dcfhfix defects surfaced by the consolidation: `GetPath` read the path from the unused trailing `Path[8]` field instead of after the fixed struct; the 96-byte header duplicate over-read 8 bytes when cast to `[104]byte` in the write path.
- Added round-trip (v3 byte-identity), version-offset (v2 entries at 88, v3 at 104), header-size-invariant, and codec bounds-tier tests.

### Notable
- The type-alias strategy (`type T = U`) made the migration a compile-checked near-zero-diff — the compiler, not manual auditing, found every width-coupled call site. Go's prohibition on declaring methods on an alias to an out-of-package type was the one wrinkle: resolved by owning the type in `pkg/format` and aliasing everywhere else.
- gosec G115 went 63 → 52 (the narrowing conversions were consolidated, not added); the gate's "must not increase" intent is satisfied. G115 stays excluded until Task 3.3 widens `Dev`/`Ino` to `uint64`.
- Does not complete the Very High backlog item (inode/device truncation + re-enable G115) — that is Task 3.3; 3.1 is the enabling extraction. Partially advances "Fix primitive + dcfhfix restructure" by moving the bounds-checked accessor into `pkg/`.

## Task 2: Adopt full Go pre-commit hook and security review

### Status: Complete
### Impact: The repo ran without a security-focused static-analysis gate. `gosec` is now wired into `.golangci.yml` (so it fires on every `golangci-lint` run, including the staged `--new` pre-commit path) and contributes zero findings to a clean tree while staying active for new code. Adopting it immediately surfaced one genuine latent bug (inode/device truncation in `dcfh dupes`, now backlogged Very High).

### Changes
- Enabled `gosec` in `.golangci.yml`. Architectural/intentional rules excluded with documented rationale (G103 unsafe/mmap, G304 file-scanner paths, G401/G505 git-compatible SHA-1) plus G115 deferred to a backlogged bug fix. Test-only false positives scoped via `{linters:[gosec], path: _test\.go}`.
- Suppressed 26 production false positives with per-line `//nolint:gosec // Gxxx: rationale` (perms on non-secret `.dcfh/` files, `DirEntry.Name()` base paths, opt-in localhost pprof, fixed-`"ssh"`-binary subprocess) — never a blanket disable; perms/subprocess rules stay active for new code.
- Lifted golangci-lint's issue-display caps (`max-same-issues: 0`, `max-issues-per-linter: 0`) so the security gate never silently hides a duplicate finding.
- Bumped the Go toolchain to `go1.26.3` (go.mod `toolchain` directive) to clear `GO-2026-4971`, which the hook's govulncheck step correctly blocked on.
- Documented the dual security-review process (gosec floor + CWF `cwf-security-reviewer-changeset`) in `CLAUDE.md`.

### Notable
- Measure security linters through the enforcement path, not standalone: setting `gosec.excludes` activates gosec's full ruleset, and golangci-lint's default `max-same-issues: 3` had hidden over half the findings during planning (true count was 26 sites, not ~12).
- Read the code, don't trust the verdict: per-finding review found exactly one real bug among ~230 raw findings and kept suppression precise rather than blanket.
- The pre-commit gate proved itself — govulncheck blocked a freshly-published CVE on unchanged code; resolved via toolchain bump with no `--no-verify`.
- Follow-ups backlogged: Very High (inode/device truncation fix + re-enable G115), High (deliberate suppression-review pass), Low (clear 3 pre-existing non-gosec lint failures).

## Task 1: Conform BACKLOG and CHANGELOG to CWF format

### Status: Complete
### Impact: The 15 existing BACKLOG entries were invisible to the `backlog-manager` tooling — they used the legacy `## Entry:` heading, so `list` returned nothing and `validate` passed only because it recognised zero entries. After conversion all entries are tool-visible and the heading-tree contract is enforced on every change.

### Changes
- Converted `BACKLOG.md` to the CWF heading-tree schema: `## Entry:` → `## Task:`, added a `### Task-Type:` to each of the 15 entries (feature ×8, chore ×6, bugfix ×1), and replaced the self-documenting template header with a one-line intro. All titles and bodies preserved verbatim.
- Archived the version-based `CHANGELOG.md` (Keep a Changelog / SemVer, plus the `## Rejected` design log) to `docs/changelog-old.md` byte-identically, and started this fresh CWF by-task changelog.

### Notable
- The `list` count, not the `validate` exit code, is the real conformance oracle for this kind of migration — a clean `validate` on zero recognised entries is a false positive.
- Archive-then-recreate at the same path defeats git's `R100` rename detection; archive integrity was verified by blob-hash equality instead.
- `pkg/ignore.go:106`'s stale "see CHANGELOG" reference was left untouched (out of scope for a docs chore) and logged as a Low-priority follow-up.
