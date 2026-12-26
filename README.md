# dircachefilehash

A fast directory-scanning, file-hashing, and duplicate-detection tool. `dcfh`
maintains a compact, git-inspired binary index (content hashes plus full Unix
metadata; SHA-256 by default, SHA-1 or SHA-512 by choice) so that integrity
checks, change detection, and duplicate identification stay quick even on trees
of tens of millions of files.

## Features

- **Block-level filesystem dedupe** — reclaim disk space from duplicate files
  without deleting them (`dcfh dupes --fs-dedupe`; see below).
- **Change-tracking tree viewer** — `--interactive-tree` shows what changed at a
  glance, in colour (see below).
- **Fast by design** — tracks change, not content: `dcfh status` runs roughly 9×
  faster than `git status` on the same tree.
- **Snapshots, diffs, and nested-repo discovery** on top of the mmap-loaded
  index.

## The tools

`dircachefilehash` ships three command-line programs:

- **`dcfh`** — daily operations: initialise a repository, check status, update
  the index, find duplicates, manage snapshots and configuration.
- **`dcfhfind`** — a find(1)-style search tool for index files, with pattern,
  size, time, hash, and validity predicates and AND/OR/NOT expressions.
- **`dcfhfix`** — an editor for index files: show, edit and remove entries, with
  dry-run, backups and undo.

## Installation

### From a release package (Linux)

Releases are built for Linux (amd64 and arm64) as `.deb`, `.rpm`, and `.tar.gz`
artefacts:

- **Debian/Ubuntu**: `sudo dpkg -i dcfh_*.deb`
- **Fedora/RHEL**: `sudo rpm -i dcfh_*.rpm`
- **Other**: extract the `.tar.gz` and place the binaries on your `PATH`.

### From source

Requires Go 1.26 or later on a Unix-like system (the tool uses `syscall.Stat_t`
and mmap, so it is Linux/Unix-only).

```bash
make build      # produces ./dcfh, ./dcfhfind, ./dcfhfix
./dcfh --help
```

## Quick start

```bash
# Initialise a repository for a directory
dcfh init /path/to/dir

# See what has changed (status hashes changed files and caches the results)
dcfh status

# Record the current state of the tree in the index
dcfh update

# Find duplicate files by content hash
dcfh dupes
```

`status` is not read-only: it hashes files whose metadata changed and persists
those hashes to the cache index, so subsequent operations stay fast.

## `dcfh` commands

| Command | Purpose |
|---------|---------|
| `init <directory>` | Initialise a new dcfh repository. |
| `status` | Show the status of files in the repository. |
| `update [paths...]` | Update the index with current file states. Relative paths are read from the current directory. |
| `dupes [paths...]` | Find and display duplicate files. |
| `snapshot <subcommand>` | Create and manage index-state snapshots (`create`, `list`, `forget`, `remove`, `status`). |
| `config [key] [value]` | Get and set repository configuration options. |
| `diff [<left>..<right> \| <left> <right>]` | Compare any two index references. Without arguments it does what `status` does. |
| `subrepo find` | List the directories in the tree that contain a `.git` directory. |
| `completion [bash\|zsh]` | Generate a shell completion script. |
| `version` | Show version information. |

Every command has detailed help: `dcfh <command> --help` or
`dcfh help <command>`.

### Duplicate detection and dedupe

`dcfh dupes` finds files with identical **content** (matched by hash, not by
name) and supports size-, date-, and hardlink-aware selection — see
`dcfh dupes --help` for the full flag set.

On Linux, `--fs-dedupe` goes a step further: after listing duplicates it asks
the kernel, via `FIDEDUPERANGE`, to share the underlying extents copy-on-write
on reflink-capable filesystems (btrfs, XFS with `reflink=1`, bcachefs). This
**frees space without removing any files** — each path stays independent and a
later write transparently triggers copy-on-write. It implies
`--ignore-hardlinks` and defaults `--min-size` to 4096 (sub-block files save
nothing). On a filesystem without `FIDEDUPERANGE` support, dcfh skips that
device and reports it rather than failing.

```bash
dcfh dupes --min-size 1M       # only consider files ≥ 1 MiB
dcfh dupes --fs-dedupe         # share extents of duplicates (Linux, reflink FS)
dcfh dupes --fs-dedupe --dry-run   # show the dedupe plan without changing anything
```

### Interactive tree viewer

`dcfh status` and `dcfh update` accept `--interactive-tree`, which opens a
gdu-style full-screen tree of the result after the run. Unlike a plain
disk-usage browser it is **change-tracking**: each row carries a coloured status
glyph — `+` added (green), `~` modified (blue), `-` deleted (red), and `*` for a
directory mixing several states — so you can see at a glance what moved.

Press `z` to hide unchanged entries, `c`/`f`/`a`/`m`/`d`/`n` to sort (by changed
bytes, changed files, added, modified, deleted, or name) and `r` to reverse,
`→`/`←` to expand and collapse, `↑`/`↓` to move, and `q` to quit. It requires an
interactive terminal (TTY).

## `dcfhfind`

A Unix `find`-style interface for searching index files:

```bash
dcfhfind main --name "*.go" --print
dcfhfind all --corrupt --validate
dcfhfind cache --size +100M --ls
```

See [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) and
[`cmd/dcfhfind/DESIGN.md`](cmd/dcfhfind/DESIGN.md) for the full predicate and
action surface.

## `dcfhfix`

Shows and changes the entries of an index file:

```bash
dcfhfix main header show
dcfhfix main entry show src/main.go
dcfhfind main --name "*.tmp" --print0 | sed -z 's|^|./|' | xargs -0 -r dcfhfix main entry remove
dcfhfix main fixes pop    # undo the last run of dcfhfix
```

The index as it was before a change stays beside the new one as
`main.idx.pre-fix-<UTC>`. Read the limits in
[`cmd/dcfhfix/DESIGN.md`](cmd/dcfhfix/DESIGN.md) before you change an index.

## Global options

These persistent flags apply across `dcfh` commands, `--dry-run` only to some:

| Flag | Meaning |
|------|---------|
| `-o, --output` | Output format: `human` (default), `json`, `fdupes`. |
| `-j, --json` | Shorthand for `--output=json`. |
| `-v, --verbose` | Increase verbosity (repeat: `-v`, `-vv`, `-vvv`). |
| `-D, --debug` | Debug options, comma-separated. |
| `--symlinks` | Directory-symlink handling: `none` (default), `all`, `internal`, `external`, `internal,strict`, `external,strict`. |
| `-s, --follow-symlinks` | Alias for `--symlinks=all`. |
| `-w, --hash-workers` | Number of concurrent hash workers (`0` = config default). |
| `-f, --filehash` | Hash-algorithm override (e.g. `default:sha256`). |
| `--dry-run` | Show what would be done without doing it. Only `dupes`, `snapshot forget`, `snapshot remove` and `update` take it; all other commands refuse it. |
| `--meta-dir` | Use an external `.dcfh` directory instead of auto-discovery. |

## Documentation

Architecture and design documentation lives under [`docs/`](docs/):

- [`docs/README.md`](docs/README.md) — index of all documentation, with a
  current/historical marker for each document.
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — the current architecture
  overview: layers, index file types, and the core system metaphors.

## Contributing

Contributions are welcome — pull requests, bug reports, and feature suggestions
alike. Please ensure `make build` and `make test` pass before submitting.

`git config core.hooksPath .githooks` turns on the pre-commit hook. It runs most
of the checks that CI runs, and needs `golangci-lint` and `govulncheck` on the
`PATH`, in the versions that [`ci.yml`](.github/workflows/ci.yml) names.

## License

MIT License — see the [LICENSE](LICENSE) file for details.
