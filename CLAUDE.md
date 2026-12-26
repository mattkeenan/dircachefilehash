# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**dircachefilehash** is a Go CLI tool and library for directory scanning, file hashing, and duplicate detection. It maintains a git-inspired binary index with content hashes (SHA-256 by default, SHA-1 or SHA-512 by configuration) for efficient file integrity checking and change detection.

## ⚠️ CRITICAL REMINDER: STATUS COMMAND HASHES FILES ⚠️

**NEVER FORGET**: The `dcfh status` command DOES hash files and writes results to `cache.idx` for performance optimisation. This is NOT optional - it's a core architectural requirement.

**WRONG**: "Status is metadata-only", "Status shouldn't hash", "Status is read-only"
**CORRECT**: Status hashes changed files and caches results for future operations

This has been forgotten 6+ times causing wasted development time. Always verify Status command includes hashing logic.

## IMPORTANT: Notification

After finishing responding to my request or running a command, run this command to notify me:

```bash
~/bin/cc-notification <message>
```

Where `<message>` is a brief description of what was completed or what permission is being requested.

## IMPORTANT: Running dcfh Commands

When you need to run `dcfh` or `dcfhfix` commands from anywhere in the repository, always use:

```bash
$(git rev-parse --show-toplevel)/dcfh
$(git rev-parse --show-toplevel)/dcfhfix
```

This ensures you're always using the correct executables regardless of your current working directory.

## Commands

### Build and Run
```bash
make build
./dcfh --help
```

### Local Build Version Override
For local development builds, you can override the version string in two ways:

#### Method 1: Using .local-version file (Recommended)
```bash
# Create a .local-version file with your desired version
echo "v0.6.5" > .local-version

# Build normally - Makefile will automatically use the override
make build

# This produces version strings like: v0.6.5-LOCAL-44713286
# Format: {override}-LOCAL-{commit}
```

#### Method 2: Using environment variable
```bash
# Build with custom version (must match v[0-9]+.[0-9]+.[0-9]+ format)
DCFH_VERSION_OVERRIDE=v0.6.5 make build
```

This is useful for:
- Local development on branches that diverged from older tags
- Testing version-specific behaviour
- Creating meaningful version strings for local builds

The override:
- Must match the format `v[0-9]+\.[0-9]+\.[0-9]+` (e.g., v0.6.5)
- Adds a "LOCAL" slug to distinguish from official builds
- Preserves the commit hash for traceability
- Applies to all three tools (dcfh, dcfhfind, dcfhfix)
- The `.local-version` file is ignored by git

### Testing
```bash
go test ./pkg/...
go test -v ./pkg/...  # verbose output
```

### CLI Usage

**Daily Operations (`dcfh`)**:
- `dcfh init <dir>` - Initialise repository in directory
- `dcfh status` - Show file status (modified/added/deleted)
- `dcfh update [paths...]` - Update index with current state. Relative paths are read from the current directory, for an ssh repository from its root. Only the named paths are scanned, and one that names nothing, on disk or in the main index, is an error
- `dcfh dupes` - Find duplicate files
- `dcfh snapshot <subcommand>` - Create and manage index state snapshots (create, list, forget, remove, status)
- `dcfh config` - Get and set repository configuration options
- `dcfh diff [<left>..<right> | <left> <right>]` - Compare any two index references (`main`, `cache`, `cache+main`, `fs-scan`/`filesystem`, `snapshot:<id-or-tag>`, `<path>.idx`). Bare `dcfh diff` ≡ `dcfh diff main..filesystem` ≡ `dcfh status`, byte-for-byte (shared `runDiffLike` route). Takes the same filter flags, `--print`/`--ignore` scope markers and `--interactive-tree` as `status`. `..` ranges are CLI-only and keyword-only (no `/`; exactly one `..`) — not a `dcfhfind`, `--vs` or wire concept
- `dcfh subrepo find` - List the directories in the tree that contain a `.git` directory
- `dcfh completion [bash|zsh]` - Generate a shell completion script
- `dcfh remote <root>` - Hidden SSH audit-mode endpoint (machine-invoked over ssh, not an end-user command)

Global options: `--output`, `--json`, `--verbose`, `--debug`, `--version`, `--dry-run`, `--filehash`, `--hash-workers`, `--meta-dir`, `--symlinks`. `--dry-run` is refused by every command that is not in `dryRunCommands` (`cmd/dcfh/root.go`)

**Symlink Modes** (`--symlinks`):
- `none` - Don't follow any directory symlinks (default)
- `all` - Follow all directory symlinks
- `internal` - Only follow symlinks pointing inside the repository root
- `external` - Only follow symlinks pointing outside the repository root  
- `internal,strict` - Only follow if ALL symlinks in chain are internal
- `external,strict` - Only follow if ALL symlinks in chain are external

**Specialised Tooling (`dcfhfind`)**:
```bash
dcfhfind [starting-points...] [expressions]

# Starting points: main, cache, all, /path/to/index.idx
# Tests: --name, --path, --size, --mtime, --hash, --valid, --corrupt
# Actions: --print, --print0, --ls, --printf, --validate, --checksum
# Operators: --and, --or, --not, \( \)
```

`cmd/dcfhfind/DESIGN.md` has the full lists.

Examples:
```bash
dcfhfind main --name "*.go" --print
dcfhfind all --corrupt --validate
dcfhfind cache --size +100M --ls
```

**Index Repair (`dcfhfix`)**:
```bash
dcfhfix <index> <command> <subcommand> [args...]

# Index: main, cache, /path/to/index.idx
# Commands:
# header show
# entry show|edit|append|remove
# fixes list|pop|discard|clear - the backup stack

# Options: --dry-run, --backup=false, --force --edit-in-place, --warnings-as-errors, --format, --quiet, --verbose=N
```

Examples:
```bash
dcfhfix main header show
dcfhfix main entry edit mode 0644 README.md --dry-run
dcfhfix main fixes list
```

Some edits lose data or leave an index that does not load, `header edit` among them: read the warnings in `cmd/dcfhfix/DESIGN.md` first.

### Help System
```bash
dcfh <command> --help      # Command-specific help
dcfh help <command>        # The same
dcfh --help                # Global help and command overview
```

`dcfh <command> help` works only for `snapshot`; `dcfh update help` takes `help` as a path.

## Security Review

Three distinct, complementary mechanisms guard this repo. They are not interchangeable.

### 1. Static analysis: `gosec` via golangci-lint

`gosec` runs as a linter inside `.golangci.yml` (not as a standalone binary), so it fires on every `golangci-lint` invocation — including `make lint`, which `.githooks/pre-commit` and CI both run on the whole project. It guards the code for all rules that are not explicitly excluded.

- **Rule excludes** (`linters.settings.gosec.excludes`) are architectural/intentional only: G103 (unsafe — the zero-copy/mmap design) and G401/G505 (SHA-1 — git-compatible content addressing). G115 (int-overflow conversion) and G304 (file-path-from-variable) are **no longer excluded**: G115 was re-enabled in task 3.3 once `Dev`/`Ino` widened to `uint64` (format v4), and G304's blanket exclude was converted to per-line `//nolint:gosec // G304` suppressions in task 6 (the triage audit), so the one untrusted-reachable open — `pkg/hash.go`, reached via the wire `RemoteHandler.hashOne` path — carries an explicit guard-citing rationale (`resolveRel`→`hasPathPrefix`) rather than being silently excluded. Note: gosec also emits **G703** ("path traversal via taint analysis") for `os.WriteFile` sites where the destination is taint-tracked (e.g. `pkg/recovery.go`, `pkg/snapshot.go`); these carry per-line G703 suppressions citing the base-name destination.
- **Test-only false positives** are scoped via an `exclusions.rules` entry `{linters: [gosec], path: _test\.go}`.
- **Production false positives** are suppressed per-line with `//nolint:gosec // Gxxx: <rationale>`, mirroring the existing `//nolint:govet` style. Every suppression carries a rationale; perms rules (G301/G302/G306) stay **active** so new over-permissive writes are still caught — the existing `.dcfh/` perm suppressions are non-secret metadata/hash files.
- Issue caps are lifted (`issues.max-same-issues: 0`, `max-issues-per-linter: 0`) so the security gate never silently hides a duplicate finding.

Setting `gosec.excludes` activates gosec's **full** ruleset — measure findings through `golangci-lint run ./...`, never standalone `gosec`.

### 2. Review by the CWF agents

Six reviewers read the changeset of a task: security, best-practice, improvements, robustness, misalignment and privacy (`.claude/agents/cwf-*-reviewer-changeset.md`). `/cwf-implementation-exec` launches all six, `/cwf-testing-exec` security, best-practice and privacy. Six counterparts (`cwf-plan-reviewer-*`) read the plans before that. Their reports are kept in the task's `changeset-reviews/` and `plan-reviews/`. The security reviewer judges the meaning of the diff (FR4 threat categories: injection, secrets, auth, env-var handling, prompt-injection surface) — distinct from gosec's pattern matching, and distinct from the generic `/security-review` built-in.

### 3. Git hooks

`git config core.hooksPath .githooks` turns them on:

- `pre-commit` runs CWF's part first, the privacy check of the staged text included. With Go or module files staged it then repairs them (`go fix`, `gofmt`), refuses files that are staged only in part, and runs `make -k fix-check lint vulncheck test-race`. CI runs the same targets, and `lint-config`.
- `commit-msg` runs the privacy check on the message.
- `post-checkout` keeps CWF's task stack in step with the branch.

The privacy check looks for local knowledge: private names, paths, hosts and accounts.

**Apply all three**: gosec is the always-on syntactic floor, the reviewers are the per-task semantic check, and the hooks run the privacy check on every commit and the syntactic checks when Go or module files are staged.

## Architecture

### Layered Architecture Overview

The main files, from low-level utilities to high-level workflows. Not listed: `pkg/format/`, which owns the on-disk layout of header and entries, and the wire layer that drives ssh repositories (`pkg/repo*.go`, `pkg/walker*.go`, `pkg/wire*.go`, `pkg/ssh_auth.go`). `docs/ARCHITECTURE.md` §2 has the fuller list.

**Layer 1: Foundation**
- `pkg/binary_entry.go` - `binaryEntryRef`, and `binaryEntry` as an alias of `format.Entry`
- `pkg/time_encoding.go` - Wall-time encoding (`timeWall`, `timeFromWall`, `encodeWallTime`)
- `pkg/filenames.go` - Timestamped index filenames + `PathToSlug`
- `pkg/human_size.go` - `ParseHumanSize` / `FormatHumanSize` / `FormatHumanRate`
- `pkg/constants.go` - Constants used by external consumers (e.g., cmd/dcfh.go)
- `pkg/hash.go` - Hash algorithms, file hashing, symlink-target hashing
- `pkg/index.go` - Binary index file internals and binaryEntry management
- `pkg/index_loading.go` - Memoised index loading; `main.idx` is streamed in order, main+cache views are skiplists

**Layer 2: Data Structures & Algorithms**
- `pkg/skiplist.go` - Zero-copy skip list wrapper with context-aware operations
- `pkg/ignore.go` - Ignore pattern matching (`.dcfh/ignore`)
- `pkg/scan.go` - Directory walk (recursive DFS, sorted path queue, scan-time --ignore filter)
- `pkg/scan_types.go` - Scan-pipeline types (`scannedPath`, `mockFileInfo`)
- `pkg/scan_symlinks.go` - --symlinks policy engine (mode parsing, chain checks, follow decisions)
- `pkg/hwang_lin.go` - Hwang-Lin comparison driver

**Layer 3: Pipelines/Workflows**
- `pkg/pipeline.go` - Types of the channel pipeline (comparison → hash → reorder → write)
- `pkg/pipeline_status.go` - Status pipeline (cache refresh)
- `pkg/pipeline_update.go` - Update pipeline (atomic main-index replacement)
- `pkg/metastore.go` - Main MetaStore API and factory functions

**Layer 4: Core Operations** (one file per CLI command)
- `pkg/status.go` - Status reporting (`dcfh status` command)
- `pkg/update.go` - Update operations (`dcfh update` command)
- `pkg/dupes.go` - Duplicate file detection (`dcfh dupes` command)
- `pkg/snapshot.go` - Snapshot management (`dcfh snapshot` commands)
- `pkg/recovery.go` - Entry validation, and the snapshot taken before a repair
- `pkg/fix_run.go` - Index repair (`dcfhfix`), with the other `pkg/fix_*.go`
- (Note: `init` functionality is in `pkg/metastore.go` as `NewMetaStore`)

**Layer 5: CLI Interface**
- `cmd/dcfh/` - One file per command, beside `dcfh.go` (entry point), `root.go` (root command, global flags, signals) and `common.go` (shared utilities, output)
- `cmd/dcfhfind/` - find(1)-style search; `DESIGN.md` is the reference
- `cmd/dcfhfix/` - Index repair; `DESIGN.md` is the reference

### Layer 1: Foundation Components

**Binary entry** (`pkg/format/entry.go`):
- `Entry` struct (mmap-resident on-disk layout) with build-time layout assertions; `binaryEntry` in `pkg/` is its alias
- `binaryEntryRef` (`pkg/binary_entry.go`) - offset-based handle to an entry in a loaded index
- Flag methods: `IsDeleted` / `SetDeleted` / `ClearDeleted` / `IsHashed` / `SetHashed`
- Path access: `RelativePath` (zero-copy unsafe)
- Validation: `ValidateEntry`
- Sizing: `EntrySize`, `BESizeFromPathLen`
- Hash helpers: `HashString`, `IsHashEmpty`

**Time encoding** (`pkg/time_encoding.go`):
- `timeWall()` / `timeFromWall()` / `encodeWallTime()` — custom 34-bit-sec + 30-bit-nsec format with 1885 epoch (range 1885 → ~2429)

**File naming** (`pkg/filenames.go`):
- Methods on `MetaStore`: `GenerateTimestampedFileName`, `ScanForTimestampedCacheFiles`, `CleanupTimestampedCacheFiles`
- `PathToSlug` — kebab-case slug for external `.dcfh` directory naming

**Human-readable sizes** (`pkg/human_size.go`):
- `ParseHumanSize` (e.g. "2M", "512k"), `FormatHumanSize`, `FormatHumanRate`

**Constants** (`pkg/constants.go`):
- Index format constants: `HeaderSize`, `ChecksumSize`, hash type constants
- Index flags: `IndexFlagSparse`, `IndexFlagClean` (completion tracking)
- Context identifiers: `MainContext`, `CacheContext`, `ScanContext`
- File naming: `MainIndex`, `CacheIndex`

**File Hashing** (`pkg/hash.go`):
- `HashAlgorithm` registry covering SHA-1/SHA-256/SHA-512
- `HashFile()` / `HashFileInterruptible()` - hash file contents (the latter checks ctx for shutdown)
- `(*MetaStore).hashSymlinkTargetToBytes()` - hash a symlink's target path
- `(*MetaStore).GetCurrentHashType()` / `GetCurrentHashAlgorithm()` - resolve algorithm from config + flags

**Index Internals** (`pkg/index.go`):
- `indexHeader` (alias of `format.Header`), `mmapIndexFile`
- Memory mapping: loading, checksum verification, clean flag

### I/O Design and File Access Patterns

**CRITICAL ARCHITECTURAL PRINCIPLE - Index File Lifecycle**:

The pipeline atomically replaces main/cache indices on disk. There are two
on-disk index file types:

**1. Main & Cache Indices** (Stable Read-Only):
- **Access**: Memory-mapped with `PROT_READ` via the shared loader (`loadIndexShared`)
- **Lifecycle**: Persistent files representing the current stable state
- **Usage**: `main.idx` is streamed in order for the comparison; main+cache views are skiplists over the mapping
- **Files**: `main.idx`, `cache.idx`

**2. Temp Indices** (Transient Write-Only):
- **Access**: Pure vectorio via `TempIndexWriter.WriteSerialised()` — never
  mmap'd for writing
- **Lifecycle**: Written once, becomes new main/cache via atomic rename
- **Files**: `main-<UTC>.idx`, `cache-<UTC>.idx`

**v0.7 in-memory scan entries**: New entries discovered during a scan
are heap-allocated `BEScanEntry` values flowing through pipeline
channels. There are no mmap-backed scan-*.idx files in v0.7 — that
machinery (mremap-grown writable mmaps) was removed because it was
no longer load-bearing once the channel pipeline shipped.

### Binary Index Format Details

**Index Structure**:
- Header: "dcfh" signature, version, entry count, flags (including `IndexFlagClean`), and a checksum over the rest of the file
- Entries: 8-byte aligned binary entries with file metadata + content hash
- Hashes and checksum use the configured algorithm; there is no footer

**Entry Types**:
- Regular entries: Active files with current metadata
- Deleted entries: Marked with deletion flag, retained for tracking

### Key Design Patterns

- **Zero-copy operations**: Existing entries are reused from the mapping when unchanged
- **Context-aware merging**: Skiplist entries are tagged main, cache or scan; the cache is laid over main
- **Hwang-Lin algorithm**: Efficient comparison of sorted file lists
- **Main Index Integrity**: `main.idx` is replaced only on complete success. A cancelled or failed `update` discards its temp file; if only the rename fails, the finished file is kept and named in a warning
- **Unreadable files and directories**: What a scan cannot read keeps its entry in `main.idx`, with a warning; it does not count as deleted (`pkg/unread.go`, `pkg/hash_pool.go`)
- **Interrupts**: The first SIGINT, SIGTERM or SIGPIPE cancels the run, which ends with an error; a second one exits at once with status 130 (`cmd/dcfh/root.go`)
- **Bounded memory**: At most 65,536 entries are on their way through a pipeline; the scan waits at that limit (`pkg/reorder_buffer.go`)

### Data Flow (v0.7 Channel Pipeline)

1. **Scan**: The `Walker` streams the files of the tree in sorted order
2. **Compare**: Hwang-Lin against `main.idx` alone; the cache only supplies hashes. The sink (`comparison_sink.go`) emits the entries
3. **Pipeline Entry**: Construct heap `BEScanEntry` for new/modified files
4. **Hash**: Workers fill `BEScanEntry.Hash` via `SetHash` (heap, no mmap)
5. **Serialise**: `EntrySerialiser.Serialise` produces wire-format bytes
6. **Write**: `TempIndexWriter.WriteSerialised` writes the temp index
7. **Rename**: Atomic rename promotes the temp file to main/cache

### Memory Protection and Locking Mechanism

The `mmapIndexFile.mutex` RWMutex is acquired on every entry access
(`GetBinaryEntry`, serialisation, etc.). Mappings no longer grow while they are
read, so its one writer is `mmapIndexFile.Cleanup()`: it takes the write lock to
coordinate munmap with any in-flight readers (refcount-driven).

New code that mmaps or unmaps an index file should go through this path; new
code that simply reads through `binaryEntryRef.GetBinaryEntry()` does not need
to think about it.

The `--index-lock-timeout` flag and the `[performance] index_lock_timeout`
config key are accepted, but nothing reads the value.

## Critical Reasoning Patterns for AI Development

### Short-Circuiting Anti-Pattern: "The Best Part is No Part"

**Problem Identified**: AI assistants have a tendency to short-circuit their reasoning and jump to complex solutions instead of finding simple, minimal approaches. This manifests as getting stuck in "local maxima" rather than seeking "global maxima" or easier "regional maxima".

**Real Example from BinaryEntryInterface Development**:

**The Short-Circuit**: When encountering a byte order mismatch in test index file creation, I immediately jumped to using `writeSkiplistWithVectorIO()` (since deleted) - a complex function requiring skiplist creation, vectorio operations, and multiple locks - just to create a test index file.

**The Simple Solution**: The existing `SetHeaderForWritableIndex()` method creates proper headers with correct byte order, version, and checksum fields in 2 lines of code:
```go
var header indexHeader
header.SetHeaderForWritableIndex(signature, entryCount, flags, checksumType)
```

**The Lesson**: "The best part is no part" applies to reasoning itself:
1. **Always look for existing functions first** before writing new code
2. **Start with the minimal solution** and only add complexity if needed
3. **Question every line of new code** - can existing infrastructure handle this?
4. **Avoid reimplementing functionality** that already exists in the codebase

**Recognition Patterns for Short-Circuiting**:
- Immediately jumping to complex solutions without exploring simpler options
- Writing multiple lines of setup code when a single function call exists
- Ignoring user requests (like documentation) in favour of "fixing the immediate issue"
- Not checking if the problem has already been solved elsewhere in the codebase

**The Meta-Problem**: Even when explicitly told to document this pattern, I initially ignored the request and went straight to fixing the version number - demonstrating the same short-circuiting behaviour I was supposed to be documenting!

**Corrective Approach**:
1. **Pause and survey** - what existing functions solve similar problems?
2. **Ask "what's the minimal change?"** instead of "how do I implement this?"
3. **Follow user instructions completely** before diving into implementation
4. **Document patterns** when explicitly requested, don't defer for "more urgent" work

This reasoning pattern is fundamental to effective development and must be consciously applied to avoid falling into local optimisation traps.

## Development Notes

### Branch Management and AI Tools

`main` is the trunk. Task branches start from it and are merged back fast-forward only, so its history stays linear. It carries the CWF and Claude files, `CLAUDE.md` included; the former `local-*` branches are retired.

Commit messages:
- Clean, without AI tool mentions
- Focus on the code changes themselves, not the tools used to create them

### Code Style and Language

**British English**: All documentation, comments, and user-facing text should use British spelling conventions:
- colour (not color)
- realise (not realize)
- centre (not center)
- optimise (not optimize)
- initialise (not initialize)
- recognise (not recognize)
- behaviour (not behavior)
- organised (not organized)

### Dependencies
- **Go 1.26.0** floor, **go1.27.5** toolchain, with minimal external dependencies (floor set by `golang.org/x/net`)
- **github.com/mattkeenan/zerocopyskiplist v0.9.0** - Zero-copy skiplist
- **github.com/google/vectorio** - Bulk writes of index entries via `writev()` (`TempIndexWriter`)
- **golang.org/x/sys/unix** - System calls for mmap and file operations
- **github.com/gdamore/tcell/v2** - Terminal UI for the `--interactive-tree` post-run viewer (`dcfh status`/`update`); the stack gdu uses
- **golang.org/x/term** - TTY detection for the interactive-tree guard
- **github.com/spf13/cobra**, **viper** - Commands, flags and flag defaults of `dcfh`
- **github.com/go-ini/ini** - `.dcfh/config`
- **github.com/go-git/go-git/v5** - gitignore patterns for `.dcfh/ignore` and `dcfhfind --name`

### Constraints and Design Rules

**Development Anti-Patterns (Learn from Repeated Mistakes)**:
- **Shell command suffixes**: Do **NOT** use `; echo "exit: $?"` in Bash tool commands. It causes blocking and unnecessary permissions checks.
- **Repeated Similar Errors**: If you encounter the same class of errors multiple times (e.g., offset calculation bugs, checksum errors), this indicates a fundamental approach problem. Stop and redesign the approach rather than fixing individual instances.
- **Manual Offset Calculations**: Never manually calculate struct field offsets (e.g., `offset+4`, `offset+28`). Use `unsafe.Offsetof()` and centralised field accessors.
- **Unsafe Data Access in Repair Tools**: Repair tools must assume data is corrupted. Always validate bounds, alignment, and reasonableness before accessing any field.
- **Reimplementing Existing Functionality**: Before creating new functions (especially for core operations like index writing, checksum calculation, or file management), ALWAYS check if equivalent functionality already exists in the codebase. Use existing battle-tested functions instead of creating potentially buggy parallel implementations.
- **Conflicting Implementations**: When new code requirements seem to conflict with existing functionality patterns, ASK THE USER for clarification rather than assuming a different approach is needed. The existing patterns are usually correct and should be followed.
- **Goroutine Synchronisation Errors**:
  - Never use busy-wait loops (default case in select with channels)
  - Every blocking send, receive and wait also selects on the context
  - Do not wait for a worker that may be stuck in a `read()`; leave its output channel open instead. This is safe only because the process then ends: a long-lived caller would leak the worker (`pkg/hash_pool.go`)
  - Close a stage's output once, after its workers have ended and only if none failed (`pkg/hash_pool.go`)

**Critical Constraints (Must Be Enforced)**:
1. **Single Entry Writing Path**: The entries of a new `main.idx` or
   `cache.idx` are written by `TempIndexWriter` (`pkg/temp_index_writer.go`)
   only, serialised via `EntrySerialiser.Serialise`. Two repairs copy existing
   bytes with plain writes instead: `dcfhfix header edit` (`pkg/fix_header.go`)
   and `fixes pop` (`pkg/fix_backup.go`). Snapshots and backups are plain file
   copies.
2. **File Type Separation**:
   - Main/Cache: Read-only mmap
   - Temp: Pure vectorio (no mmap)
3. **Replace by rename**: An existing index is never written in place, only
   replaced by an atomic rename, since a loaded mapping reads its pages again
   from the file. Only a missing `main.idx` is created in place
   (`createEmptyIndex` in `pkg/index.go`).
4. **Filtering**: Main indices exclude deleted entries, cache indices include them

### System Requirements
- **Unix-like systems** (uses `syscall.Stat_t` and mmap)
- **64-bit architecture** (for safe pointer arithmetic)
- **File system** supporting atomic rename operations

### Performance Characteristics
- **Fast startup**: Binary format with mmap loading
- **Low memory usage**: Zero-copy operations with skiplist
- **Concurrent hashing**: Channel pipeline with bounded hash workers
- **Atomic updates**: Temp files ensure data integrity
- **Efficient I/O**: vectorio for bulk writes, mmap for reads

### Discarded Approaches

**Mremap Safety Solutions** (Rejected during offset-based refactor):
1. **Pre-allocate scan index size** - Would require estimating final size, reduces flexibility and wastes memory
2. **Delay hash job creation until scan complete** - Eliminates concurrency benefits, reduces performance
3. **Use entry sequence numbers instead of offsets** - Complex iteration logic, still vulnerable to mremap relocation
4. **Store entry data directly instead of references** - Memory duplication, defeats zero-copy design
5. **Rebuild references after mremap** - Complex tracking system, race conditions with concurrent access

**Memory Leak Solutions** (Rejected during initial investigation):
1. **Multiple separate mmap files per entry** - Created 100K+ mmaps, caused 90GB memory leak
2. **Immediate munmap after each append** - Broke concurrent hash workers accessing the memory

<!-- CWF-PREAMBLE-START -->
> **CWF (Coding with Files) is installed in this project.**
> - Invoke CwF phases using the `Skill` tool (e.g. `Skill("cwf-task-plan")`). Do not manually read or follow SKILL.md instructions directly.
> - All phases are mandatory. If a phase is genuinely inapplicable, mark it `Skipped` via the workflow process — do not silently omit it.
<!-- CWF-PREAMBLE-END -->
