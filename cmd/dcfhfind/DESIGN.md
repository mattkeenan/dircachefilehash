# dcfhfind Design Specification

## Overview

`dcfhfind` is a Unix `find(1)`-style command-line tool for searching dcfh index files. It reads indices only; `dcfhfix` changes them.

## Design Philosophy

### Core Principles

1. **Unix find(1) Compatibility**: Familiar syntax and behaviour patterns
2. **Orthogonal Operations**: Each expression does one specific thing
3. **Composable**: Complex queries through boolean logic and piping
4. **Repository-aware**: Native understanding of dcfh index types and formats

### Command Structure

```bash
dcfhfind [starting-points...] [expressions]
```

**Key Differences from find(1)**:
- Uses `--flag` syntax instead of single `-` flags
- Starting points are index files, not directories; without one, `all` is searched
- Tests look at index entries, not at the filesystem
- Actions go after all tests, and run on every entry that matches the whole expression. An action before a test ends in a crash

## Starting Points Specification

### Index Type Resolution

| Starting Point | Description | Files Searched |
|---------------|-------------|----------------|
| `main` | Main index | `.dcfh/main.idx` |
| `cache` | Cache index | `.dcfh/cache.idx` |
| `scan` | All scan indices | `.dcfh/scan-*.idx` |
| `scan-PID-TID` | Specific scan index | `.dcfh/scan-PID-TID.idx` |
| `all` | All index files | main + cache + scan |
| `/path/to/file.idx` | Direct file path | Specified file |
| `.dcfh/*.idx` | Shell patterns | Files that the shell finds |

Current versions write no `scan-*.idx` files; `scan` and `scan-PID-TID` find those that an old version left behind.

### Repository Discovery

`dcfhfind` looks for a `.dcfh` directory in the current directory and those above it (like git), or starts from the one that `--repo DIR` names.

## Expression Types

### 1. Tests (Boolean Predicates)

#### Path Tests
```bash
--name PATTERN          # Filename match
--path PATTERN          # Full path match
--iname PATTERN         # Case-insensitive name
--ipath PATTERN         # Case-insensitive path
```

Patterns have gitignore syntax, as in `.dcfh/ignore`.

#### Hash Tests
```bash
--hash HASH             # Exact hash match
--hash-prefix PREFIX    # Hash starts with prefix
--hash-type TYPE        # Hash algorithm: SHA1, SHA256 or SHA512, in any case
```

#### Time Tests
```bash
--mtime [-+]N           # Modified N*24 hours ago
--ctime [-+]N           # Changed N*24 hours ago
--mmin [-+]N            # Modified N minutes ago
--cmin [-+]N            # Changed N minutes ago
--start-date DATE       # Modified at DATE or later
--end-date DATE         # Modified before DATE
```

`DATE` is a full or partial ISO 8601 date, with or without a zone: `2026-01-01`, `2026-01-01Z`, `2026-01-01T12:00+02:00`. Without one it is read in the zone that `--tz` names, or else in local time.

#### Size Tests
```bash
--size [-+]N[cwbkMG]    # Size: more than (+), less than (-) or exactly N
--min-size N[KMGT]      # Size is N or more
--max-size N[KMGT]      # Size is N or less
--empty                 # Size is 0
```

#### Entry State Tests
```bash
--deleted               # Entry marked as deleted
--valid                 # Entry passes validation
--corrupt               # Entry fails validation
```

### 2. Actions (Operations)

#### Output Actions
```bash
--print                 # Print path (default)
--print0                # Null-terminated paths
--printf FORMAT         # Custom format
--ls                    # Detailed listing
```

#### Validation Actions
```bash
--validate              # Validate entry
--checksum              # Hash the file again and compare (reads the file)
```

### 3. Operators (Boolean Logic)

```bash
--and                   # Logical AND (implicit)
--or                    # Logical OR
--not, !                # Logical NOT
\( ... \)               # Grouping (shell escaping)
```

Write `--and` before `--min-size`, `--max-size`, `--start-date` and `--end-date` when the expression holds `--or` or brackets. Without it, `--name a --or --name b --min-size 1M` means "(a or b) and size", unlike the same line with `--size`, and in brackets it is an error.

### 4. Global Options

```bash
--repo DIR              # Repository to search
--tz ZONE               # Time zone of --start-date and --end-date
--warn                  # Print warnings (default)
--nowarn                # Suppress warnings
```

Put `--tz` directly before a date test, and the other options after all tests: elsewhere they can end in a crash. With `--or`, `--not` or brackets, leave `--tz` out and give the zone in the date, as in `--and --start-date 2026-01-01Z`: next to `--and` or `--not`, `--tz` selects the wrong entries or crashes.

## Printf Format Specification

### Path and Name
- `%p` - Path in the repository
- `%f` - Filename only (basename)
- `%h` - Directory name (dirname)

### Size, Permissions and Ownership
- `%s` - Size in bytes
- `%m` - Permissions in octal
- `%u` - Numeric UID
- `%g` - Numeric GID

### Times
- `%t` - Modification time
- `%c` - Change time

### Hash and Index Info
- `%H` - Hash value (hex)
- `%Y` - Hash type (SHA1, SHA256, SHA512)
- `%i` - Index source (`main`, `cache`, ...)
- `%I` - Full index path
- `%d` - Device number

### Other
- `%%` - Literal %
- `\n`, `\t`, `\r`, `\\` - Newline, tab, carriage return, backslash

Anything else is printed as it stands. File names are not protected: one that itself holds `%s` or `\n` can come out changed. Use `--print0` for scripts.

## Enhanced --ls Format

ls-like format with index source and numeric owners:

```
-rw-r--r-- 1 1000 1000     4096 Jun 30 12:34 [main] path/to/file.txt
```

Format: `permissions links uid gid size mtime [index] path`. The number of links is always 1; the index does not record it.

## Usage Examples

```bash
# Find all Go files in main index
dcfhfind main --name "*.go"

# Find large files across all indices
dcfhfind all --size +100M --ls

# Find large media files that have not changed for 30 days
dcfhfind main \( --name "*.mp4" --or --name "*.avi" \) --size +100M --mtime +30

# List corrupted entries, with the reasons
dcfhfind all --corrupt --validate

# Compare the files with their hashes
dcfhfind main --name "*.txt" --checksum

# Sum of all sizes
dcfhfind main --printf "%s\n" | awk '{sum+=$1} END {print sum}'

# Files changed in 2026
dcfhfind main --tz UTC --start-date 2026-01-01 --end-date 2027-01-01
```

For passing the result to `dcfhfix`, see [`cmd/dcfhfix/DESIGN.md`](../dcfhfix/DESIGN.md).

## Implementation

`cmd/dcfhfind/main.go` parses the command line. The tests, operators and actions are in `pkg/filter.go`; `pkg/filter_run.go` resolves the starting points and runs the expression on each entry, behind `Repo.Filter`.

## Security Considerations

- A malformed index file is skipped with a warning, not read outside its bounds. The exit status stays 0, and `--nowarn` hides the warning, so a script cannot tell such an index from one without a match by the status
- Every action writes file names as they are, control characters included. `--print0` is for passing names to another program. Before names you do not trust reach a terminal, send them through `cat -v`
