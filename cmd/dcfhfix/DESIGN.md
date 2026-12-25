# dcfhfix Design Document

## Overview

`dcfhfix` shows and edits dcfh index files. It works alone, and together with `dcfhfind` for bulk operations: `dcfhfind` selects entries, `dcfhfix` edits them. The code is `RunFix` in `pkg/fix_run.go`, with the other `pkg/fix_*.go`.

It works on the local `.dcfh`, also when the repository itself is on an ssh server.

## Command Structure

```bash
dcfhfix [options] <index> <command> <subcommand> [args...]
```

`<index>` is `main`, `cache` or the path of an index file.

### Header Commands
```bash
dcfhfix <index> header show [--format=human|json]
dcfhfix <index> header edit <field> <value>
```

Editable fields: `signature`, `version`, `flags`, `checksum_type`.

**Warning**: `header edit` can leave an index that no command loads, or one that is loaded without a checksum check, and it cannot repair a damaged signature.

### Entry Commands
```bash
dcfhfix <index> entry show <path>... [--format=human|json]
dcfhfix <index> entry edit <field> <value> <path>...
dcfhfix <index> entry append <json>
dcfhfix <index> entry remove <path>...
```

Editable fields: `ctime`, `mtime` (Unix seconds, or UTC as `2006-01-02T15:04:05Z`), `mode`, `uid`, `gid`, `file_size`, `flag_is_deleted`.

To change `dev`, `ino`, `hash` or `hash_type`, take the entry out with `entry remove` and put it back with `entry append`.

**Warning**: On a damaged index, `entry append`, and `entry edit` and `remove` if a path matches, also **drop every entry they cannot read**, and possibly all entries after it, because they write the index anew. The warnings go to stderr, and `-q` hides them. With `--warnings-as-errors` the command fails instead and changes nothing; add `--dry-run` to check an index without a change.

`entry append` takes one JSON object, such as one element of the `entries` list, with the keys that `entry show --format=json` prints, and `ino`, which it does not print. Without `ino` the entry gets the inode 0.

### Backup Management
```bash
dcfhfix <index> fixes list [--format=human|json]
dcfhfix <index> fixes pop [--dry-run]
dcfhfix <index> fixes discard [--dry-run]
dcfhfix <index> fixes clear [--dry-run]
```

Each edit first puts a copy of the whole index on a stack in `.dcfh/fixes/<index-type>/`, the latest on top, unless `--backup=false` is given. `fixes pop` puts the top copy back and takes it off the stack. Look at `fixes list` before that:

- Everything since that copy is lost, a later `dcfh update` and edits with `--backup=false` included.
- Of two edits in the same second, only the later one has a backup.

The `.pre-fix` file is the second way back; see Safety Features.

### Options

| Option | Meaning |
|--------|---------|
| `-n, --dry-run` | Show what would be done without doing it. |
| `-b, --backup` | Put a backup on the stack before a change (default). `--backup=false` switches it off. |
| `-f, --force` | Needed for `--edit-in-place`. |
| `--edit-in-place` | Do not keep the `.pre-fix` file. |
| `--warnings-as-errors` | `entry edit`, `append` and `remove` fail, before anything is written, if they cannot read the whole index: every entry that the header counts, up to the end of the file. With `--dry-run` they then read the index, which a dry run does not do otherwise, and fail where the command itself would. This does not prove that the index is sound: a wrong value inside an entry goes unnoticed. |
| `--format` | `human` (default) or `json`, for the `show` and `list` commands. |
| `-q, --quiet` | Print errors only. |
| `-v`, `-vv`, `--verbose=N` | Print more. Put `-v` last: it takes a number that follows it as its level. |
| `-h, --help`, `--version` | Show help or the version. |

## Integration with dcfhfind

Names can hold spaces, quotes and newlines, or start with a dash. So separate them with NUL, and put `./` in front of each so that none is read as an option (`sed -z` is GNU sed):

```bash
# Remove all .tmp files from the index
dcfhfind main --name "*.tmp" --print0 | sed -z 's|^|./|' | xargs -0 -r dcfhfix main entry remove

# Set a field of all entries below build/
dcfhfind main --path "build/" --print0 | sed -z 's|^|./|' | xargs -0 -r dcfhfix main entry edit mode 0600
```

`xargs` passes many paths to each run. Do not start one run per path (`xargs -I {}`, a shell loop): each run rewrites the index, and runs in the same second overwrite each other's backup.

A long list, from a few thousand paths on, is split into several runs all the same. `fixes pop` then undoes the last run only. The way back is the oldest `.pre-fix-<UTC>` file of that command: rename it to the index with `mv`. Do not copy it over the index, which another `dcfh` may be reading.

## Design Considerations

### Path Handling
- **Entry identification**: Entries are identified by their relative path within the repository; there are no patterns
- **Paths without an entry**: `entry edit` and `entry remove` skip them without a message if another path matches. If none does, the command fails, and neither the index nor the backups change

### Safety Features
- **Non-destructive default**: Before the repaired index atomically replaces the
  original, the pre-repair index is preserved at a visible, timestamped
  `<index>.pre-fix-<UTC>` sibling. Preservation strictly precedes the rename, so
  the original is never lost. Opt out with `--force --edit-in-place`, which
  keeps no sibling and prints a destructive-action warning. The siblings stay
  until you delete them.
- **Atomic operations**: Changes are written to a new file, which then replaces the index by rename
- **Validation**: The form of a value is checked before writing, not what the edit does to the index; see the warnings above
