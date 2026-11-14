# Unify status onto the generic diff engine - Design
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Specify how ref resolution, CLI argument handling, and route convergence change
so that `dcfh status` is a synonym for `dcfh diff main..filesystem`, without
leaking range syntax into the shared selector vocabulary or changing any JSON
envelope.

## Architecture Choice

**Chosen**: keep the existing three-layer split and change one thing at each
layer — vocabulary in `pkg` (alias), argument shape in `cmd` (range), route in
`pkg` (convergence). No new package, no new abstraction, no ref registry.

**Rationale**: the generic engine (`pkg/diff.go`), the ref opener
(`pkg/openref.go`), and the selector parser (`pkg/filter_run.go`) already exist
and are correct. The task is subtraction — remove a duplicated route and a
hardcoded string test — plus two small parse rules.

**Rejected alternatives**:
- *Range syntax in `ParseIndexRef`/`resolveOneSelector`* — breaks the documented
  single-selector contract and leaks range syntax into `dcfhfind` selectors and
  into `repoCore.Fix`, which resolves the **same** vocabulary and then writes
  through `confineWriteDest` (`pkg/repo_local.go:377` → `pkg/fix_run.go:118`).
  *Correction to an earlier draft of this design*: the `dcfhfix` **CLI** is not
  affected — it builds `IndexRef{Path, RefTypeFile}` directly
  (`cmd/dcfhfix/main.go:124`) and never uses the selector parser. The exposed
  write path is the library/wire `Fix` verb, not the binary. The conclusion
  stands; the reason is narrower than first stated.
- *A `RefSpec`/alias-registry abstraction* — one alias does not justify a table
  (Rule of Three).
- *Unifying the JSON envelopes* — would break either `status --json` consumers or
  `diff`/`snapshot status --json` consumers. Rejected per FR5.

## Key Decisions

### KD1 — Renderer and labels keyed on resolved `IndexRef`, not typed strings
Add `func CanonicalName(sel string) string` beside the `RefType*` constants
(`pkg/openref.go`): an
alias-folder (`filesystem` → `fs-scan`) that returns every other selector
**verbatim** — file paths are not cleaned, snapshot tags are not resolved (A3).
A method on `IndexRef` would have to invert `resolveOneSelector` from
`Type`/`Path`/`SnapshotID`, and `filepath.Clean` would turn `./x.idx` into
`x.idx`, breaking FR5's "no-op for every existing caller".

- **Renderer selection**: `cmd/dcfh/diff.go` calls the exported
  `dcfh.ParseIndexRef(metaDir, s)` for each side and tests the resolved pair —
  `left.Type == RefTypeMain && right.Type == RefTypeFsScan`. So `main filesystem`
  and `main..filesystem` select the status renderer, which the current string
  comparison cannot do (FR5).
  - *Why a second parse is acceptable here, when KD6 rejects a second resolution
    path*: for every selector that can form the canonical pair, `ParseIndexRef` is
    a pure string switch with no I/O. **It is not pure in general** —
    `resolveScanSelector` globs `metaDir/scan-*.idx` (`pkg/filter_run.go:78-95`)
    and `all` recurses into it, over transient files. The claim is therefore
    narrowed to the canonical-pair selectors, which is all the renderer gate needs.
  - **CLI parse failure is non-authoritative**: if the CLI's own `ParseIndexRef`
    errors, the CLI **swallows it and falls back to the generic renderer**;
    `DiffRefs` remains the single error surface for bad refs. Without this rule the
    two layers would report the same bad ref with different wording, and for
    `scan`/`all` they can genuinely disagree.
- **JSON labels**: the diff envelope's `left`/`right` carry `CanonicalName()`, so
  spellings collapse to one value. No-op for existing callers, which already pass
  canonical strings.
  - **Canonicalisation happens at the two callsites, not inside the renderers.**
    `renderDiffHuman`/`outputDiffJSON` take plain strings and have no `metaDir`,
    and their signatures are contract-critical, so they cannot canonicalise.
    The callsites are `cmd/dcfh/diff.go` **and** `cmd/dcfh/snapshot.go` — the
    latter matters because KD3 widens `--vs`, so `--vs filesystem` would otherwise
    emit an uncanonicalised label and break this invariant on the snapshot route.
  - **Labels are sanitised, not merely normalised.** `CanonicalName()` for a file
    ref returns the argv string, which may carry control characters or ANSI
    escapes, and the label flows straight to stdout. Route `left`/`right` through the already-exported
    `dcfh.SanitiseLabel` (`pkg/treeview.go:124`, used today on the TUI path) at the
    canonicalisation point. Entry paths printed by the same renderers are
    unsanitised too — pre-existing, BACKLOG, and note that FR5's byte-identity
    means any future fix must land in **both** renderers at once.

**Snapshot tags are *not* resolved.** `IndexRef` carries only the user-typed
`SnapshotID` (tag or id, `pkg/filter_run.go:19`); tag→id resolution happens later,
on disk, in `openSnapshotRef` via `ResolveSnapshotID(ms.MetaDir, …)` and is never
written back. A pure method with no `metaDir` and no error return therefore
cannot return the resolved id. `CanonicalName()` returns `snapshot:<as-given>`.
This removes a user-visible output change that no requirement asked for.

*Residual*: file-ref labels echo the user's spelling; `SanitiseLabel` is what
makes that echo safe. No `Abs`/`Clean`, so no new confinement semantics.

### KD2 — `filesystem` alias in the shared vocabulary, with a symmetric guard
One `case "fs-scan", "filesystem":` in `resolveOneSelector`
(`pkg/filter_run.go:117`). Shared placement is deliberate: `snapshot status --vs`
(FR2) and `dcfhfind` inherit it without a second edit site.

Virtual refs carry an **empty `Path`**, and two consumers mishandle that today:
- `runFilterOnIndex` (`pkg/filter_run.go:199`) passes `ref.Path` straight to
  `IterateIndexFile` → empty-path I/O error.
- `repoCore.Fix` (`pkg/repo_local.go:377`) → `RunFix` sets `subject = ""` and
  calls `confineWriteDest("", metaDir)`, where `filepath.Abs("")` resolves to the
  **process cwd** — a confinement decision made about an unrelated directory. It
  errors incidentally, not by design, and would pass if cwd sat under `MetaDir`.

Both are pre-existing for `fs-scan`/`cache+main`/`snapshot:`; the alias adds a
second, more inviting spelling. Fix once, in the **plural** resolver
`ResolveIndexSelectors` (which already runs an existence filter at
`filter_run.go:49-53`): drop or reject empty-`Path` refs with a clear "not a
searchable/repairable index" error. This covers both consumers with one guard and
makes the write path fail closed by design.

`ParseIndexRef` (singular — used by `diff` and `--vs`) must keep passing virtual
refs through unchanged. Guard the plural resolver only.

### KD3 — Range splitting at the CLI layer, `diff`-only
New unexported helper in `cmd/dcfh`:

```
parseRefArgs(args []string, exists func(string) bool) (left, right string, err error)
```

`diff`'s cobra `Args` moves from `ExactArgs(2)` to `RangeArgs(1, 2)`, with
`parseRefArgs` producing the precise error for other counts.

**`snapshot status --vs` does not use it.** `--vs` carries a single selector and
never a range, so routing it through `parseRefArgs` would fail KD4.

**Correction to an earlier draft**: that draft said to delete the whitelist and
"let `DiffRefs` produce its named error — no new validation at all". That is
wrong. `resolveOneSelector` has **no error fallthrough**: any unmatched string
becomes `IndexRef{Path: sel, Type: RefTypeFile}` (`pkg/filter_run.go:143`), so
`--vs typo` would not error at parse time at all — it would become a file ref and
fail at open, *after* the snapshot side was opened, with
`diff: open right file: … no such file or directory` instead of today's clear
`--vs must be 'main' or 'fs-scan', got "typo"`.

**Decision**: replace the whitelist with a vocabulary check — `ParseIndexRef` the
value and **reject a `RefTypeFile` result** for `--vs`, since `--vs` names a
keyword/virtual side by definition. Cheap, preserves message quality, and still
widens the accepted set to the full keyword vocabulary per FR2.

`parseRefArgs` therefore has exactly one production callsite. That is justified
by KD8's testability seam, not by a second caller — stated plainly so the
single-callsite abstraction is a deliberate choice rather than an oversight.

### KD4 — Ranges are keyword-only (purely syntactic, total)
An earlier draft disambiguated by probing the filesystem (`os.Lstat`, with
`IsNotExist`-vs-other-error semantics and an injected predicate seam). That is
replaced by a syntactic rule with no I/O:

For a **single** argument:
1. **It is a range only if it contains no `/`.** Keyword selectors are
   separator-free (`main`, `cache`, `cache+main`, `fs-scan`, `filesystem`,
   `snapshot:<id>`), so both sides of a legitimate range normally are.
2. **It must contain exactly one `..`, with both sides non-empty.** Anything else
   errors naming the input — including `a..b..c`. An earlier draft split on the
   *last* `..`, which silently picked one of two readings; FR4 requires ambiguity
   to resolve to an error, never a silent choice, and the "split on last"
   consequence was a documented surprise serving an input nobody types.
3. **A single argument containing `/`** errors, pointing at the two-argument form.
4. **No `..` at all** → error: `diff` needs two refs.
5. **The two-argument form is never split**, even when an argument contains `..`.
   Normative — it is the escape hatch. So `dcfh diff .. main` keeps treating `..`
   as a path ref, while single-argument `..` is an empty-side error.
6. **Zero arguments** default to `main`/`fs-scan` (`DiffRefsRequest` already
   documents those defaults), making bare `dcfh diff` ≡ `dcfh status`. Free, and
   it strengthens the synonym claim. Note the deliberate asymmetry with rule 4:
   *zero* args defaults both sides, but *one* non-range arg errors rather than
   defaulting the right side. `dcfh diff snapshot:x` meaning
   `snapshot:x..filesystem` is a plausible reading; it is rejected so that a
   single argument has exactly one meaning (a range). Stated as a decision.

*Why*: the probing rule needed `Lstat`-vs-`Stat` semantics, an `EACCES` fail-safe
direction, a test seam, and still carried a knowingly-wrong residual
(`/x/../y.idx` splitting when `y.idx` was absent). The syntactic rule is total and
needs none of it.

**Cost, both halves stated**: `diff ../old.idx..main` is unavailable in range
form — and so is a **snapshot tag containing `/`**. Tags are unvalidated
free-form strings (`ResolveSnapshotID` matches them verbatim), so
`snapshot:releases/2026..main` trips rule 3 and is told to use the two-argument
form, which works. Recorded in Known Behaviour Changes so it is not rediscovered.

### KD9 — `diff` adopts the scope-marker surface (FR8)
`diff` gains `--print`/`--ignore`/`--no-ignore-file` and the filter dialect by
joining the existing scope-marker convention, not by growing a parallel one:

- `diffCmd` sets `DisableFlagParsing: true` and `Args: cobra.ArbitraryArgs`
  (mirroring `statusCmd`), and its RunE preamble calls
  `resolveScopes(args, cmdDiff)`.
- **Positional refs come from segment zero's residual**, which `resolveScopes`
  already returns and whose doc comment already anticipates positional args.
  `dupes` is the working precedent. Refs after a marker land in a tail segment,
  which `parseTailSegment` rejects.
  - **Mechanism for the better message** (the generic text is *not* pflag's — it
    is `parseTailSegment`'s own `unexpected positional args: %v`,
    `cmd/dcfh/scope_markers.go:115`, shared by `status`/`update`/`dupes`):
    `parseTailSegment` returns a **typed error** carrying the residual args,
    `resolveScopes` wraps it exactly as today so those three commands' output is
    byte-unchanged, and `diff`'s RunE uses `errors.As` to add the
    refs-precede-the-first-marker hint. Editing the shared string in place would
    change three other commands' user-visible text.
- **Registry touchpoints** (a raw string silently skips a group): a `cmdDiff`
  constant beside `cmdStatus`/`cmdUpdate`/`cmdDupes`, `cmdDiff` added to the
  interactive-tree group's `commands` allow-list, **and** the two comments that
  hard-code the command set (`filters.go:23-24` and `:59-61`, both saying
  "status/update"), which would otherwise contradict the code. The filter-flag
  group is already universal, so it needs no change.
- **`Use:` string** changes from `diff <left-ref> <right-ref>` to
  `diff [left-ref] [right-ref]` — zero and one argument are now legal.
- **Help** via `registerHelpFlags(diffCmd.Flags(), cmdDiff)` in `init()`.
  `diff`'s `Long` **delegates** the grammar to `status --help`, as `dupes` does —
  a third copy would be a third thing to keep in sync.
- **Arity moves into RunE**, checked against `positionals` before any repo open —
  `DisableFlagParsing` removes cobra's `ExactArgs` enforcement, and NFR5 requires
  parse-time abort. `getOutputFormat()` in the current error path must move after
  `finaliseRootFlags`, which is what re-establishes the root persistent flags
  (`--json`, …) that `DisableFlagParsing` bypasses.
- **No pkg change**: `DiffRefsRequest` already carries `Prints`/`Ignores`/
  `NoIgnoreFile`/`Filter`, and `DiffRefs` already calls `configureFilters` — the
  same call `Diff` makes. The `--ignore` scan-walker push-down therefore works by
  construction. FR8 is pure CLI wiring.
- **Known limits, inherited not introduced**: `registerTailSegmentFlags` binds the
  **whole** root persistent dialect to throwaways, so it is not just `--json` that
  no-ops after the first scope marker — `--meta-dir` and `--dry-run` do too.
  `--meta-dir` is the one worth naming: it selects the repository/confinement
  root, and `diff` is a scope-marker command with a **write** side effect (the
  fs-scan `cache.idx` rename). `dcfh diff main filesystem --ignore --name x
  --meta-dir /other/repo` silently acts on the auto-discovered repo instead.
  The direction is fail-safe (falls back to discovery — no escape to an
  unintended root) but it is silent. Pre-existing for `status`/`update`; recorded
  here because `diff` is the first mutating command where `--meta-dir` matters.
  Preferred follow-up (BACKLOG, not this task): have `parseTailSegment` *reject* a
  recognised root persistent flag rather than accept-and-discard it.
- `--` is **not** a marker escape, since `splitArgs` runs pre-pflag. Documented,
  with the two-argument form as the way to pass an awkward ref.

### KD12 — Memoise `openFileRef`; clone once at `Diff`'s return (FR11, prerequisite)
**A live crash, reproduced on the baseline commit**, not a hypothetical:

```
$ dcfh diff main <copied>.idx
Added on <copied>.idx (800, 34.3 kB):
unexpected fault address 0x71d8ee2260f8
fatal error: fault
[signal SIGSEGV] … main.renderDiffHuman … cmd/dcfh/common.go:295   (exit 2)
```

`openFileRef`'s closer `DecRef`s → `munmap` when `Diff` returns
(`pkg/diff.go:28,34`), but `StatusResult.Added/Modified/Deleted` hold zero-copy
strings aliasing that mapping (`RelativePath()` is `unsafe`-backed). The renderer
then reads freed address space.

**Fix in two parts: remove the premature unmap, then establish the invariant.**

> **Revised.** An earlier draft made cloning the primary fix and listed three
> capture boundaries to clone at. That inverted the cost: it treated each *escape*
> rather than the *early unmap* that makes escapes fatal, and it had to enumerate
> boundaries — an enumeration that grows with KD10 and drifts with the next
> `OpenRef` consumer. The rejection rationale also asserted a memory cost that
> does not hold (see below).

**Part 1 (primary) — route `openFileRef` through `loadIndexShared`.**
`openFileRef` (`openref.go:87`) is the *only* `OpenRef` arm bypassing the read-only
mmap memo; `openSnapshotRef` nine lines below it (`:124`) already does exactly this
and returns `noopCloser`. Swapping the loader and dropping the `DecRef` closer
makes the two arms consistent and removes the entire escape class rather than each
escape: the memo owns lifetime, stat-mismatch evictions move the old `*Index` to
`orphanIndices` rather than unmapping, and `MetaStore.Close` drains both maps
(`index_loading.go:27-32,47-53`). Nothing derived from a file ref can be unmapped
while the MetaStore is open.

**Two consequences of routing user-supplied paths into the memo.** The memo was
built for repo-controlled paths (`ms.IndexFile`, `ms.CacheFile`,
`filepath.Join(MetaDir, …)`). `RefTypeFile` is the first caller to feed it argv,
and that widens two things which must be closed *in the same step*. The key
stays the literal path string, and `IndexRef.Path` is passed through unchanged.

> **Key canonicalisation dropped.** An earlier draft canonicalised the memo key so
> that `x.idx` and `./x.idx` share one entry. Nothing depends on that: KD6 decides
> cache identity by `os.SameFile`, and the tree open reuses the diff's own `Path`
> string, so it hits the same key without help. What remains is a dedupe miss
> costing one extra mapping, `Refs` slice and fd per alternate spelling per run —
> two mappings of one file, both read-only and self-consistent. `Abs`+`Clean`
> could not deliver it anyway under a symlinked repo root (KD6's note). Rewriting
> `IndexRef.Path` instead is ruled out regardless: it feeds `filter_run.go:178`,
> `:192` and `fix_run.go:227`, and NFR4 forbids altering the string that reaches
> the write-side confinement helpers.

1. **Take memo identity from the opened fd — and keep the path stat as the
   comparison operand.** `loadIndexShared` stats the path
   (`index_loading.go:34-38`) and *separately* opens it (`:55`), with
   `loadIndexFromFileWithTracking` deliberately leaving `Stat` zero for the memo to
   fill (`index.go:607-608`). Storing the pre-open value records file A's
   `dev/ino/size/mtime` against file B's mapping if the path is swapped between the
   two calls, and the next lookup then serves B's bytes under A's identity.
   Populate `idx.Stat` from the `file.Stat()` already performed at `index.go:615`,
   at **both** return sites — the normal path *and* the legacy v2/v3 heap-transcode
   branch (`:697-710`); a zero `Stat` on legacy indices compares unequal on every
   call and produces an evict-and-reload loop.
   **The pre-open `os.Stat` stays**, as the *comparison* operand at `:47` ("does
   this path still name the file we mapped?"). Only the stored value moves.
   Removing it kills stat-mismatch invalidation outright.
   Rationale, stated accurately: this makes the cached entry **self-consistent** —
   the recorded identity describes the mapping actually held, which is what the
   hit/evict decision assumes. It is a correctness fix, **not** a privilege
   boundary: the path comes from the same user's argv.
2. **Reject non-regular files from the *opened fd*, with a non-blocking open.**
   `loadedMu` is held across open + mmap + parse + checksum verify
   (`index_loading.go:40-61`), and `os.Open` on a FIFO blocks indefinitely, so
   `dcfh diff main <fifo>` would go from stalling one caller to holding the memo
   mutex against every index load in the process — directly against task 30's
   graceful-interrupt work.

   > **Mechanism corrected.** An earlier draft relied on `info.Mode().IsRegular()`
   > on the pre-open `os.Stat` alone. That trusts the stat point 1 declares
   > non-authoritative, and a swap between check and open still lands `os.Open` on
   > a FIFO under `loadedMu`.

   Open with `os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)` (a no-op on a
   regular file; makes a FIFO open *return* rather than block), `file.Stat()` the
   fd, reject non-regular. That single fstat is point 1's identity source and this
   point's guard, and it replaces today's misleading `file too small: N bytes`
   for a directory or device. No flag clean-up is needed: the fd is only mmapped,
   never read, and `O_CLOEXEC` is set by `os.OpenFile` already. The pre-open
   `os.Stat` also rejects non-regular files (free, since it already exists), so
   devices are not opened at all outside a swap race. *Residual*: within that
   race, a device's open routine can still run (e.g. tape rewind) — same user,
   own argv, accepted.

**Error text.** The outer `OpenRef %s %s: %w` wrap and `errors.Is(err, fs.ErrNotExist)`
are preserved; the **inner wording changes** from `failed to open index file <p>`
(`index.go:612`) to `stat <p>` (recorded under Known Behaviour Changes). No test
pins the old inner text — `cmd/dcfhfix/main_test.go:253` asserts `dcfhfix`'s own
separate copy (`cmd/dcfhfix/main.go:504`) and is unaffected.

**Cost, stated accurately.** The retained mapping is `PROT_READ`/`MAP_PRIVATE`
clean file-backed memory (`index.go:626`) — reclaimable under pressure without
writeback, so retaining it is close to free and is already how main, cache and
snapshot refs behave. Two things are genuinely retained until `Close`: the parsed
`Refs` slice (`binaryEntryRef` = 16 bytes/entry, `binary_entry.go:23-26`), which is
anonymous dirty heap; and an **open file descriptor** per memoised path
(`index.go:652-657`) — unlike the mapping, an fd is not reclaimable under pressure
and has a hard rlimit, so it is the retained resource with a ceiling. Consequence
for the code: `openFileRef`'s comment at `:96-97` — "Capture only the mmap handle
into the closer so the parsed Refs slice can be GC'd" — becomes **false** and must
be removed with the closer it explains.

**Retention bound, as an invariant not an observation.** Distinct memoised paths
per process is "one or two per invocation" only because `OpenRef` has exactly one
caller today (`Diff`, `diff.go:24,30`) and KD10 adds a second. The rule to record:
*Each retained set is a mapping, a `Refs` slice and an fd. `loadedIndices` holds
one set per path spelling; `orphanIndices` adds one per stat change per path
(`index_loading.go:51`); neither drains before `Close`. The fd is the ceiling:
exhaustion surfaces as `EMFILE` process-wide, failing hash workers and the walker,
not only index loads.*
It is recorded in the **`loadIndexShared` doc comment** (NFR5's named location),
as a constraint so a future wire or daemon consumer sees a rule rather than
rediscovering a leak. It is acceptable only because selectors never reach the
wire (NFR4).
Failed loads are **not** memoised (`loadIndexShared` returns before the map
insert) — no negative caching, no poisoned entry; stated so nobody "optimises" it
later. Deferred lever if retention ever matters: `MADV_COLD`, filed in `BACKLOG.md`
(Low) with the reasoning, including why `MADV_DONTNEED` is wrong here.

**Part 2 (lifetime independence) — clone once, at `Diff`'s return boundary.**

> **Rationale corrected.** An earlier draft justified Part 2 as protection against
> "a future non-memoised `OpenRef` arm" — speculative generality with no second
> instance, which this plan rejects elsewhere. Part 2's real justification is
> concrete and present: it is what makes `*StatusResult` outlive `MetaStore.Close`.

`Repo.DiffRefs` is **exported** and returns `*StatusResult` with no lifetime hook,
so the idiomatic Go shape

```go
func changed() (*dcfh.StatusResult, error) { defer repo.Close(); return repo.DiffRefs(ctx, req) }
```

is a use-after-munmap under Part 1 alone — `Close` drains both memo maps and
unmaps (`index.go:840-849`) while the returned strings still alias them. Cloning
severs that: the result becomes plain heap, independent of any mapping, and the
exported API becomes safe to use the way its signature implies.

Use `strings.Clone` explicitly (Go 1.25; note there is **no** existing
`strings.Clone` usage in `pkg/` or `cmd/`, so "normalise" would otherwise invite a
no-op re-assignment that compiles and proves nothing). Apply it immediately before
`return sink.result` in `pkg/diff.go`. This is provably complete rather than an
enumeration: `newDiffComparisonSink` has exactly one caller (`diff.go:36`) and
`sink.result` is the only value escaping `Diff`, so one pass covers every path the
engine hands out. `Diff` returns `nil, err` on every error path
(`diff.go:26,32,39`), so no partially-aliased result escapes and the pass is needed
only on the success return. Error wrapping at
`comparison_sink.go:239`/`:273`/`:283` is untouched, preserving the three distinct
messages.

**The pass must rebuild `DeletedSizes`, not just walk the slices.** KD10's per-path
`map[string]int64` is keyed on `recordDeleted`'s `entry.RelativePath()`
(`comparison_sink.go:281-288`) — an mmap-aliased string. A normalisation pass can
rewrite slice elements in place but **cannot rewrite a map key**; the map has to be
rebuilt with cloned keys. Left as a slice-only pass, the keys stay aliased, which
is precisely the failure mode worth fearing: an aliased map key does not fault on
insert, it corrupts silently at lookup or iteration, far harder to diagnose than
the crash we started with.

**What Part 2 makes unnecessary.** With Part 1 in place the `BuildTree`
(`treeview.go:110`) and `scanWriteSink.record` (`comparison_sink.go:64-77`)
captures are no longer load-bearing — they receive already-cloned strings from
`StatusResult`, or read from memoised skiplists. They get the invariant **as doc
comments only**, not clones. In particular `treeview.go` must record that
**`sanitiseLabel` is not a copy**: its fast path returns the input verbatim
(`treeview.go:281-284`, `if labelClean(s) { return s }`), so "route it through
`sanitiseLabel`" reads like a copy and is the mitigation a future reader will
wrongly assume. `Size: e.FileSize` is a value copy and was always safe.

**Chosen over** holding an `IncRef` per consumer: `StatusResult` has no lifetime
hook, so that rule would be distributed across every consumer instead of living in
two places.

**Invariant wording — one edge, not two.** After Part 1 *every* `OpenRef` arm
returns `noopCloser` (`openref.go:53,60,67,105→noop,129,141`), so a "must not
outlive the closer" clause is dead on arrival: it sends a reader hunting for a
closer that does nothing. Phrase it against `Close` alone: *nothing derived from an
`OpenRef` iterator may outlive the owning `MetaStore`'s `Close` — except values the
engine has explicitly cloned (`Diff`'s return).* `Diff`'s two
`defer func() { _ = leftClose() }()` blocks become inert; keep them (the closer
stays in `OpenRef`'s exported signature for a future non-memoised arm) but say so,
rather than leaving four lines that read as load-bearing.

**Mirror hazard to name in the same comment**: `skiplistWrapper.DecRef`
(`skiplist.go:307-315`) DecRefs every index file its entries reference. Called on a
skiplist built from memoised refs it drives the memo's single construction ref
(`index.go:659-664`, `refCount: 1`) to zero and munmaps *underneath the memo*. It
has no production callsite today, which is exactly why a future caller will assume
it is safe.

**Why it is in this task and first**: FR2 adds a second route to it
(`--vs <path>.idx`), and KD10 escalates it from a transient print fault to
sustained reads of unmapped memory held for a whole TUI session. It is therefore
step 0 — its own commit, with a test that fails on the baseline.

**Invariant to record** — on the **producer** first: `OpenRef`'s doc comment in
`pkg/openref.go` is what a future caller reads. Mirror it in `pkg/diff.go`,
`pkg/comparison_sink.go` (including the `scanWriteSink` note) and `pkg/treeview.go`
(including the `sanitiseLabel`-is-not-a-copy note). The status path was unaffected
before this task only because its source was already the process-lifetime memo —
that was luck; Part 1 makes it design, and the invariant makes it stated.

**Two further comments go stale, and they are the dangerous ones** — both describe
the caller-owns-a-`DecRef` contract that is now fatal against the memo, and both
are what a future reader consults:
- `pkg/index_value.go:8-11` — "the read-only mmap memo, **or a one-shot load via
  `openFileRef`**".
- `pkg/index.go:659-663` — "for **direct callers like `openFileRef`**, the returned
  closer", the rationale for the `refCount: 1` construction ref.

With `openFileRef` moved, `loadIndexFromFileWithTracking`'s "or DecRef themselves"
half has no live consumer: the only other caller, `LoadIndexFileMmap`
(`binary_entry_index_file_mmap.go:358-367`), is exported with zero in-tree callers
including tests. State the contract as **memo-only** and leave the dead export
alone — flagging it is a separate backlog concern, not this task's.

**Also update the G304 suppression rationale** at `index.go:610`. After Part 1 that
open is reached by every memoised load *including arbitrary user paths*, so the
rationale must be worded against the function's inputs generally rather than
against `openFileRef` specifically (CLAUDE.md § Security Review requires every
suppression to carry a rationale that is actually true of its reachable callers).

**The regression test needs a determinism rule.** A use-after-munmap does not
reliably fault — the address range may remain readable or be re-mapped — so
"a test that fails on the baseline" is not, by itself, a gate: it can pass
spuriously and ship the fix unverified. Two consequences:

- **Assert provenance, never dereference.** Comparing string *values* after the
  closer either passes by luck (page still resident) or throws
  `unexpected fault address`, a fatal unrecoverable runtime throw that takes the
  whole test binary down instead of producing a `FAIL` line. Both predicates below
  are pointer comparisons, so neither can fault. **Name them concretely** — left as
  "assert provenance" an implementer will fall back to value comparison, the very
  test this rule exists to forbid:
  - *Part 1*: after the closer runs, `idx.File.RefCount() > 0` (`index.go:102`)
    **and** `ms.loadedIndices[key]` is the same `*Index`. This shape already
    exists — reuse `pkg/index_memo_test.go:95-98,124-127` rather than inventing one.
  - *Part 2*: `unsafe.StringData(result.Added[i])` lies **outside**
    `[&idx.File.Data[0], +len(Data))`, and **the same for every `DeletedSizes`
    key** — the map is the boundary a slice-only pass silently misses.
- **Pin the fixture to a v4 index**, and name the fixture helper, since the version
  is load-bearing for the evidence. A v2/v3 index is transcoded to a heap image
  (`index.go:697-705`) and `Cleanup` skips `munmap` when `heapBacked` (`:64`), so a
  legacy fixture passes on the baseline and the evidence is silently void.

**`-race` does not detect this** — it is not a data race. A clean `-race` run must
not be recorded as evidence.

### KD10 — `--interactive-tree` sources the tree from the right-hand ref

> **Corrected.** An earlier draft restricted the flag to the (main, fs-scan)
> pair and backlogged the rest. That was an unauthorised scope reduction: the
> requirement is that `diff` gains the flag, and restricting it to one pair is
> not that. It was also justified by a false premise — "sourcing from an
> arbitrary ref needs an engine change". It does not: `BuildTree` already accepts
> any skiplist; `PostRunTree` merely hardcodes `LoadMergedMainCacheIndex()`.

The tree renders the **right-hand ref** — the "after" state the changeset
describes. Left as-is, `diff snapshot:a snapshot:b --interactive-tree` would show
the *current* main+cache universe decorated with a changeset between two
unrelated refs: right-only entries invisible, sizes from the wrong index.

**Four mechanisms this needs, none of which exist yet:**

1. **A ref must reach `PostRunTree`.** It is an exported `Repo` method
   (`pkg/repo.go:199`) and the **only** one taking positional args rather than a
   request struct. **Widen it variadically** —
   `PostRunTree(ctx, ChangeSet, ...TreeOption)` with `WithTreeRef(ref IndexRef)` —
   *not* by swapping in a `TreeRequest` struct. The struct form matches the
   sibling methods stylistically but breaks every implementer and caller at
   compile time regardless of the zero value; the variadic form is additive, omits
   the option to keep today's `cache+main` behaviour, and leaves all four in-tree
   callsites untouched (`cmd/dcfh/common.go:43`,
   `pkg/treeview_enrichment_test.go:240,260,296`) — which is what the "no existing
   test modified" criterion requires. FR7 protects `Repo.Diff` and is silent here;
   the addition is deliberate and CHANGELOG-worthy.

   **Pass a resolved `IndexRef`, not a selector string.** A string would make
   `repoCore.PostRunTree` run `ParseIndexRef` a **third** time, after the diff has
   completed — and `resolveOneSelector` is not pure for `scan`/`all`: it globs
   `metaDir/scan-*.idx` (`filter_run.go:78-95`) over transient files that
   `finaliseStatusCache` may have removed in the interim, so the same selector can
   resolve differently before and after the run. `IndexRef` is an exported struct
   of exported fields, so it crosses the `Repo` boundary as cleanly as a string,
   matches `Diff(… leftRef, rightRef IndexRef …)` (`diff.go:23`), and lets the
   `RefTypeFsScan → RefTypeCacheMain` mapping below be expressed on a resolved ref
   rather than by re-parsing a string. It carries the same `Path` the diff used,
   so the tree open hits the same memo key — and the same entry while the file
   is unchanged (otherwise residual 7a(a)).
2. **A ref→skiplist path.** `BuildTree` takes `*skiplistWrapper`
   (`pkg/treeview.go:105`); `OpenRef` returns a `BinaryEntryIterator` that
   `hwangLin` has already **drained**, so it cannot be re-walked. Every `OpenRef`
   arm already builds a skiplist internally and wraps it
   (`buildSkiplistFromRefs`, `openref.go:144`), so extract a skiplist-returning
   core with `OpenRef` as a thin wrapper. Adding a second ref→data loader
   alongside `OpenRef` is the anti-pattern CLAUDE.md names.
   **The core returns three things** — `openRefSkiplist(ctx, ms, sr, ref)
   (*skiplistWrapper, string, error)`: each arm also supplies an iterator *name*
   (`"main"`, `"cache+main"`, `"snapshot-"+id`, `"scan-"+ScanID`), which the
   wrapper would otherwise have to re-derive in a second parallel dispatch.

   > **Corrected — this was a blocking contradiction with KD12.** An earlier draft
   > had the core return a fourth value, "a closer (no-op for memoised arms,
   > `DecRef` for `openFileRef`)", and instructed preserving `openFileRef`'s drop
   > of `idx.Refs`. Both describe the *pre*-KD12 `openFileRef`. After Part 1 the
   > memo holds the single construction ref (`index.go:659-664`, `refCount: 1`,
   > drained only by `Close`), so a caller `DecRef` drives it to zero and
   > `munmap`s **while `ms.loadedIndices[key]` still holds the `*Index` and hands
   > it to the next caller** — a shared, process-lifetime dangling mapping,
   > strictly worse than the per-invocation crash KD12 fixes. Every arm returns
   > `noopCloser`; the closer slot leaves the core entirely, and the `idx.Refs`
   > drop is impossible once the memo owns the `*Index`.
3. **Materialise the right ref exactly once — by ref mapping, not by handing a
   skiplist across the boundary.** A naive second `OpenRef` after `Diff` returns
   would re-enter `openFsScanRef` — a second walk, hash pass and `cache.idx`
   rename, on the plain `status --interactive-tree` path.

   An earlier draft said "hand the skiplist back from the diff run". **That was
   wrong twice over**, and all four reviewers caught it independently:
   `*skiplistWrapper` is unexported and `Repo` has a wire implementation, so it
   cannot cross that interface at all; and by the time `Diff` returns its
   deferred closers have already fired, so the skiplist's `binaryEntryRef`s point
   into an **unmapped** region — a use-after-munmap strictly worse than KD12's,
   because it would fault *after* entering the alternate screen and strand the
   terminal in raw mode.

   KD12 Part 1 removes the *second* of those two objections for file refs
   specifically (a memoised mapping is never unmapped mid-process), but not the
   first: the type still cannot cross `Repo`. The rule below is therefore
   unchanged — it was never resting on the lifetime argument alone.

   **Rule instead**: in `repoCore.PostRunTree`, resolve `RefTypeFsScan` →
   `RefTypeCacheMain`. Post-refresh, `cache+main` **is** the materialised fs-scan
   state — this is exactly what `PostRunTree` does today on the status path, and
   `TestPostRunTree_CrossPathByteIdentity`
   (`pkg/treeview_enrichment_test.go:193`) already pins it. Exactly-once becomes
   structural, `Diff`'s signature stays genuinely unchanged, and no skiplist
   crosses a boundary. Every other ref type re-opens through the memo/mmap with
   no walk and no rename.

   **Lifetime rule for the file/snapshot/scan arms**: there is nothing to hold.
   `openRefSkiplist` returns no closer, every arm is memoised, and the tree's
   labels stay valid for the whole TUI session because the mapping lives until
   `Close`. The only ordering constraint is against `Close` itself — see the
   KD11 constraint below.

   **Exported-API footgun**: a library caller passing a `RefTypeFsScan` ref
   would still trigger a walk and a `cache.idx` rename inside a method
   whose doc comment says "an mmap index read, not a filesystem walk"
   (`repo_local.go:322-325`). The fs-scan→cache+main mapping above resolves it;
   state that the comment stays true because of the mapping. And since `wireRepo`
   **embeds** `repoCore`, keeping the flag inert on the wire path needs a named
   enforcement point (CLI gate or a `wireRepo` override), not just a sentence.

   Mirrored hazard: `diff filesystem main --interactive-tree` has fs-scan on the
   **left**, so deleted sizes must come from entries already streaming through
   the diff, never from re-opening left.
4. **Deleted sizes via the existing channel — mirror it exactly, don't reinvent.**
   `ChangeSet.DeletedSizes` (`pkg/treeview.go:77-88`) exists for precisely this:
   the deleted entry is absent from the tree source, so the caller supplies its
   last-known size. It is nil on the status path only because `cache+main` still
   carries tombstones. Once the source is the right ref, tombstones are absent for
   every non-fs-scan pair, so the diff sink must emit **per-path** deleted sizes.
   The convention is already settled by `UpdateResult.DeletedSizes`
   (`pkg/repo.go:159-164`): same field name, `map[string]int64`, same
   `json:"deleted_sizes,omitempty"` tag, populated by a collector
   (`repo_local.go:317`) and consumed at `cmd/dcfh/update.go:143`.
   **Gate it** the way `ApplyRequest.CollectChanges` gates the update path
   (pinned by `TestApply_NoDeletedSizesByDefault`) — add the equivalent to
   `DiffRefsRequest`, so every `status`-scale diff does not allocate a per-path
   map for a tree nobody asked for. `omitempty` is load-bearing, not cosmetic:
   `StatusResult` is itself exported and json-tagged, so the "cannot reach either
   CLI envelope" argument does not cover its own marshalling by library callers.
   Precedence rules are pinned by `TestBuildTree_DeletedBytes_*`
   (`pkg/treeview_test.go:224,255`) — cite them, don't re-derive.

**Untrusted content reaches the TUI.** The new source is an arbitrary
user-supplied `.idx`, whose entry paths are attacker-controlled bytes bound for a
raw terminal. Scope the rule to *any* untrusted entry source, not to file refs:
a hostile **remote peer** already feeds attacker-controlled paths and sizes into
the same renderers via `ScanMetadata`, so a later reader must not read this as
"file refs only". The new source MUST feed `buildTreeFromEntries`/`sanitiseLabel`
rather than constructing `Node`s directly — that helper is the only thing
neutralising them, and a "build tree from arbitrary ref" shortcut is exactly
where it would be lost. Build the tree **fully before** entering the alternate
screen (as `launchInteractiveTree` does today), so a malformed index cannot
strand the terminal in raw mode; and `aggregate()`'s unchecked `int64` sums must
tolerate hostile `FileSize` values.

**Unchanged**: the TTY/`--json` guard (`interactiveTreeWanted` still silently
returns false — no divergence from `status`), best-effort failure handling, and
`status`'s rendered tree, whose right ref is `fs-scan` and so resolves to today's
source. Pin that last one **by test**: the two routes reach equal content by
different merges (`refreshFsScanCache`'s in-place `Merge` vs
`LoadMergedMainCacheIndex`), so they are equal in content, not the same object.
Extend the existing `TestPostRunTree_CrossPathByteIdentity` fixture.

**Already-plumbed, not open questions**: `launchInteractiveTree` already takes a
`title string` (`cmd/dcfh/common.go:39`), so the title is simply an argument —
`runDiffLike` passes it alongside the envelope kind. And `BuildTree` is the only
exported way into the builder and already routes every label through
`sanitiseLabel`, so the sanitisation requirement is just "do not add a second
builder entry point". Both were previously written as though they needed new
mechanism.

**Also settle**: the tree universe stays **unfiltered** while the changeset is
filtered (today's behaviour), so FR8's "identical under filters" and this KD do
not pull against each other.

**Additional Known Behaviour Changes this implies** (record, don't relitigate):
a *sparse* right ref renders a sparse tree — `diff main cache
--interactive-tree` shows only changed files, as if the repo held nothing else;
and inverted pairs like `diff filesystem main --interactive-tree` render `main`'s
universe with Added/Deleted still meaning left→right, i.e. diff semantics rather
than "what changed on disk".

**Hostile-`.idx` residuals — pick the resolution, don't leave "must tolerate"**:
`FileSize` is a signed `int64`, so an arbitrary index can carry negative or
near-`MaxInt64` sizes; `aggregate()` sums them unchecked. The consequence is
cosmetic (wrapped totals in the TUI and in `change_bytes` ordering), not
memory-unsafe — clamp negatives to zero at `leafStats`. Note also that entry
parsing is stronger than the Technical Constraints section claims:
`parseTrackedEntries` validates entry size and chaining with an explicit bounds
check (`pkg/index.go:717,752-759`) before any `RelativePath()` runs, which is the
load-bearing justification for accepting the hostile-`.idx` trust boundary.

### KD5 — Route convergence: one production path through `DiffRefs`
- `cmd/dcfh/status.go` builds a `DiffRefsRequest{Left: "main", Right: "fs-scan",
  Prints, Ignores, NoIgnoreFile, Filter}` and calls `repo.DiffRefs`.
- `repoCore.Diff` (the exported `Repo.Diff`/`DiffRequest` verb) survives as a
  **thin alias** forwarding to `DiffRefs` with the canonical pair (FR7).
- **`repoCore.Diff` retires `DiffRequest.Paths`.** It currently carries
  `_ = req.Paths` with a "keep for future use" comment; `DiffRefsRequest` has no
  `Paths`. Forwarding makes the field definitively unread — a knob with no
  operator. Behaviourally a no-op today; drop the field or BACKLOG the deferral
  rather than leaving the stale comment.
- `runStatus` **moves verbatim into a `_test.go` helper** in `pkg` rather than
  being deleted — **verbatim body, calling the package-level `Diff`**. It cannot
  "forward to `DiffRefs`" as an earlier draft's interface section said: `DiffRefs`
  is a method on `repoCore` needing a repo handle, whereas `runStatus`'s signature
  is `(ctx, ms, sr, flags, filter)` and the callsites pass `ms`/`sr` directly.
  **Consequence that must be covered**: the helper then keeps its own copies of
  override application and `CleanStatus` attachment, so all 28 tests would still
  pass if `DiffRefs` lost either. At least one assertion must therefore run
  through `DiffRefs` itself for the verbose/`CleanStatus` fold.
  It has no production caller besides `repoCore.Diff`, but **28
  callsites across 10 test files** (`symlink_test.go`, `cache_test.go`,
  `atomic_index_test.go`, `integration_test.go`, `ignore_test.go`,
  `benchmark_test.go`, `shutdown_test.go`, `diff_test.go`, `api_test.go`,
  `basic_integration_test.go`). Deleting it would breach FR9's "suite passes
  unmodified" for zero behavioural gain; FR7's acceptance explicitly allows "no
  non-test caller **or** removed". Production duplication is gone either way.
- Its three behaviours move into `DiffRefs`: `defer VerboseEnter()()`, override
  application, and `CleanStatus` attachment.
- **Override application is already correct in `DiffRefs`**: it calls
  `applyConfigOverrides` *before* `r.scanRun()`, which reads the overridden
  fields — equivalent to `runStatus` mutating an already-built `ScanRun`. Both
  paths discard the `ApplyConfigOverrides` error; convergence knowingly preserves
  that, and does not make it worse.
- `applyOverridesToScanRun` **stays** — it keeps live callers at
  `pkg/update.go:60` and `pkg/dupes.go:81`. Only its status caller goes.
- `VerboseEnter` is a level-3-only trace, so moving it adds a `-vvv` line to
  `diff`/`snapshot status` and nothing at normal verbosity.
- **`CleanStatus` is attached whenever `-v` is set**, without a canonical-pair
  condition. Both JSON envelopes are hand-built (`outputDiffJSON` is an explicit
  map; `StatusOutput` is a struct without the field), so it cannot leak into
  either — re-introducing a status-shaped conditional into the shared route would
  reinstate exactly what this task removes. Library callers marshalling
  `StatusResult` from a non-canonical `DiffRefs` would newly see `clean_status`;
  it is `omitempty` on a new path, so no existing consumer is affected. Note the
  field is **repo-scoped, not pair-scoped**: `collectCleanStatus(ms)` reports the
  repo's own main/cache clean flags, which for `diff snapshot:a snapshot:b -v`
  describe indices that were not compared. Compatible, but say so in the field's
  doc comment rather than implying it characterises the diff.

### KD11 — One shared CLI route for `status` and `diff`
After KD9, `diffCmd.RunE` and `statusCmd.RunE` become the same sequence:
`resolveScopes` → `finaliseRootFlags` → `findDcfhRepo` → `OpenRepo` → `DiffRefs`
→ `statusFraming` → `renderStatusHuman` → `launchInteractiveTree`. Only the JSON
envelope and the positional handling differ.

Leaving them as two copies would mean AC2's byte-identity is guaranteed *only* by
test — in exactly the place the plan calls the old string special case fragile.
So: extract one unexported `runDiffLike(cmd, positionals []string, envelope
envelopeKind)` in `cmd/dcfh/diff.go`; `statusCmd.RunE` calls it with the canonical
positionals and the `StatusOutput` envelope.

This makes byte-identity **structural** rather than asserted, and it means KD9 is
net-neutral on CLI code volume instead of adding a second copy of the preamble.

**Ordering constraint `runDiffLike` must preserve**: `launchInteractiveTree` runs
**before** `repo.Close()`. The KD12 invariant's `Close` edge is satisfied today
only by CLI call ordering — `cmd/dcfh/status.go:82` defers `repo.Close()` and
`:131` launches the tree before returning. `runDiffLike` is the single place that
could invert this, and KD10 makes the TUI hold ref-derived labels for a whole
session, so state it as a constraint on the extraction rather than leaving it as
an accident of the code it replaces.

### KD6 — Open the side-effecting ref last, except against cache-derived sides

> **Corrected during implementation planning.** An earlier draft of this section
> claimed `diff cache filesystem` currently observes the *post*-refresh cache. It
> does not: `Diff` opens **left first** and `OpenRef`'s cache case is **eager**
> (`loadCacheIndex()` builds the whole skiplist at open, `pkg/openref.go:55-60`),
> so that pair already reads the **pre**-refresh cache and no reorder affects it.
> The genuinely at-risk pair is the mirror — `diff filesystem cache`, fs-scan on
> the **left** — which today reads the post-refresh cache and which a blanket
> "fs-scan last" would silently flip. The rule below is stated accordingly:
> the exception means *keep the given order*, never *fs-scan first*.

`Diff` opens left then right, so `diff filesystem snapshot:bogus` refreshes and
renames `cache.idx` before failing (`pkg/diff.go:24-34`).

**The naive reorder is not semantics-preserving.** Opening `fs-scan` mutates
`cache.idx`, so `diff filesystem cache` and `diff filesystem cache+main` (fs-scan
on the **left**) currently have the cache side observe the *post*-refresh cache;
a blanket "fs-scan last" would make it observe the *pre*-refresh cache — a silent
change to results, not just to an error path.

**Rule**: reorder **only when fs-scan is on the left AND the other side is not
cache-derived**; otherwise keep the given left→right order. The exception means
"keep given order", never "fs-scan first".

**"Cache-derived" is by substance, not just type.** `RefTypeCache`/
`RefTypeCacheMain` are not the only cache-derived mates: `dcfh diff filesystem
.dcfh/cache.idx` resolves to `RefTypeFile` and today reads the **post**-refresh
cache, so a type-only test would silently flip it to pre-refresh — the exact
regression class this KD exists to prevent. Extend the exception to file refs
that are **the same file** as the repo's cache — by `os.SameFile` (dev/ino), not
by string comparison.

> **Basis corrected twice.** An earlier draft said "cleaned `Path`":
> `filepath.Clean` cannot work, since `ms.CacheFile` is a
> `filepath.Join(MetaDir, …)` result with `MetaDir` normally absolute, while a
> user-typed `.dcfh/cache.idx` cleans to a *relative* path — the equality never
> holds and the exception silently never fires. The replacement said
> `filepath.Abs` + `Clean`, which fails the same way one layer down:
> `DiscoverRepository` resolves the repo root with `filepath.EvalSymlinks`
> (`metastore.go:515-519`), so under a symlinked path `ms.CacheFile` is
> symlink-resolved and the user's spelling is not. Both drafts would have passed
> their own test vacuously.
>
> dev/ino is robust to symlinks, hardlinks and relative spellings; it is what
> `statForMemo` already extracts (`index_loading.go:16-26`); and it makes this
> guard speak the same language as KD6's own dev/ino assertions. (`EvalSymlinks`
> is itself TOCTOU, so it is not the answer.)

**When and on failure.** The check runs once, before either side is opened —
after the refresh, `cache.idx` is a new inode and would never match. If either
stat fails, **keep the given order**: that is today's behaviour, and it keeps
`diff filesystem .dcfh/cache.idx` working on a fresh repo, where the scan creates
`cache.idx` before the file side opens. Reordering on error would regress that
case to ENOENT. The cost is that a genuinely missing file ref fails after the
refresh has run — residual (a) below. A swap between check and open changes only
whether the same user's read is pre- or post-refresh.

**Knowingly accepted residuals**: (a) cache-derived left sides retain the
mutate-then-fail behaviour, so KD6 is not a blanket guarantee; (b) a file ref
naming a *timestamped* `cache-{ts}.idx` can still be renamed or cleaned out from
under the second open by `finaliseStatusCache` — out of scope, since those files
are transient by contract.

**Closer ordering**: the first-opened side's closer must be `defer`red before the
second `OpenRef` call, or the reorder introduces an mmap/DecRef leak on the
second-open error path. Today's code gets this right by construction; the
reordered version must do so explicitly.

### KD7 — Reject `fs-scan` on both sides, in `Diff`
`filesystem..filesystem` would enter `openFsScanRef` twice — two full walks, two
cache renames. Reject rather than memoise: comparing the filesystem against
itself is definitionally empty, so the operation has no meaning worth supporting,
and memoisation would add shared state to buy a useless result.

The guard goes in **`Diff`** (`pkg/diff.go`), keyed on resolved
`ref.Type == RefTypeFsScan` on both sides — not in `DiffRefs`. `Diff` is exported
and is where KD6's ordering already lives, so one chokepoint catches every
spelling combination (`fs-scan..filesystem`, `filesystem fs-scan`) and covers
library callers that bypass `DiffRefs`.

### KD8 — Testability
`parseRefArgs` is a **pure, total function** of `[]string` — no predicate
parameter, no filesystem access (KD4 removed the probe). It is therefore
table-testable directly, and no injection seam is introduced by this task.

## Component Overview

| Component | File | Responsibility | Change |
|---|---|---|---|
| Selector vocabulary | `pkg/filter_run.go` | selector → `IndexRef` | add `filesystem` alias (KD2) |
| Plural resolver | `pkg/filter_run.go` | selectors → refs | reject empty-`Path` refs (KD2) |
| Canonical naming | `pkg/openref.go` | selector → canonical spelling | **new** `CanonicalName`, alias-only, returning the `RefType*` constants it sits beside — not fresh literals in `filter_run.go`, which owns selector→`IndexRef` (KD1) |
| Tree option type | `pkg/repo.go` | `TreeOption` + `WithTreeRef` | additive variadic; struct form rejected as breaking (KD10) |
| Write confinement | `pkg/fix_run.go` | bound write dests | reject empty `dest` — **defence-in-depth only** (KD2) |
| Ref opener | `pkg/openref.go` | `IndexRef` → iterator | `openFileRef` → `loadIndexShared`, closer becomes no-op (KD12) |
| Diff engine | `pkg/diff.go` | drive comparison | open-order rule (KD6); double-fs-scan reject (KD7); **clone paths at return** (KD12) |
| Route | `pkg/repo_local.go` | `Diff`/`DiffRefs` | converge; `Diff` becomes alias (KD5) |
| Status verb | `pkg/status.go` | — | `runStatus` → test helper (KD5) |
| Arg parsing | `cmd/dcfh/diff.go` | argv → (left, right) | **new** `parseRefArgs` (KD3, KD4) |
| Scope parsing | `cmd/dcfh/diff.go` | argv → segments + positionals | **new** `resolveScopes(args, cmdDiff)`; `DisableFlagParsing` (KD9) |
| Flag registry | `cmd/dcfh/filters.go` | per-command flag groups | **new** `cmdDiff` const; tree group allow-list (KD9) |
| Renderer choice | `cmd/dcfh/diff.go` | pick renderer | key on parsed refs (KD1) |
| Shared CLI route | `cmd/dcfh/diff.go` | one RunE body | **new** `runDiffLike` (KD11) |
| Label canonicalisation | `cmd/dcfh/diff.go`, `cmd/dcfh/snapshot.go` | `left`/`right` labels | canonicalise + `SanitiseLabel` at **both callsites** — the renderers take strings and cannot do it (KD1) |
| Comparison sink | `pkg/comparison_sink.go` | capture paths | invariant doc comment only — cloning moved to `Diff`'s return (KD12) |
| Tree source | `pkg/repo_local.go`, `pkg/openref.go` | ref → tree skiplist | `WithTreeRef(IndexRef)`; skiplist-returning open core, no closer (KD10) |
| Tree builder input | `pkg/treeview.go` | deleted sizes | populate `ChangeSet.DeletedSizes` from per-path diff output (KD10) |
| Interactive tree | `cmd/dcfh/diff.go` | post-run viewer | pass the right ref; title settled (KD10) |
| Status command | `cmd/dcfh/status.go` | invoke route | delegate to `runDiffLike` (KD11) |
| Snapshot `--vs` | `cmd/dcfh/snapshot.go` | validate `--vs` | whitelist → `ParseIndexRef` + reject `RefTypeFile` (KD3/FR2) |

## Data Flow

```
argv ──► resolveScopes(args, cmdDiff)  DisableFlagParsing; segments + positionals (KD9)
          │                            finaliseRootFlags ⇒ --json et al usable
          ▼
       parseRefArgs(positionals)      0 → defaults; 1 → KD4 rules; 2 → pair, never split
          │                            arity errors BEFORE any repo open (NFR5)
          ├─► ParseIndexRef ×2 (pure) ──► renderer choice + JSON labels (KD1)
          │                            ──► --interactive-tree gate (KD10)
          ▼
       DiffRefsRequest{Left,Right,Prints,Ignores,NoIgnoreFile,Filter}
          │
          ▼
       repoCore.DiffRefs             applyConfigOverrides → scanRun
          │                          ParseIndexRef ×2
          ▼
       Diff(leftRef, rightRef)       reject fs-scan×2 (KD7)
          │                          open non-fs-scan side first unless cache-derived (KD6)
          │                          fs-scan open ⇒ cache.idx refresh (unchanged)
          ▼
       StatusResult (+CleanStatus when -v)
          │
          ├─ human: canonical pair → renderStatusHuman, else renderDiffHuman
          └─ json:  status cmd → StatusOutput; diff/snapshot → outputDiffJSON
                    with CanonicalName() labels
```

`repo.Diff` (library) enters at `DiffRefsRequest` with the canonical pair — the
same route, so there is exactly one production comparison path.

## Interface Design

**New (pkg, exported)**
- `func CanonicalName(sel string) string`

**New (cmd, unexported)**
- `func parseRefArgs(args []string) (left, right string, err error)` — pure, total.
- `cmdDiff` constant in `cmd/dcfh/filters.go`.

**New (pkg, exported)**
- `TreeOption` + `WithTreeRef(ref IndexRef)` — variadic option for `PostRunTree`.

**Changed (pkg)**
- `Repo.PostRunTree(ctx, ChangeSet)` → `PostRunTree(ctx, ChangeSet, ...TreeOption)`.
  **Additive**: existing implementers and all four in-tree callsites compile
  untouched. An earlier draft proposed `PostRunTree(ctx, TreeRequest)` with "empty
  `Ref` preserves today's behaviour" — false, since changing the parameter type
  breaks every implementer and caller regardless of zero value. CHANGELOG-worthy.
- `StatusResult` — gains per-path deleted sizes (cannot reach either JSON
  envelope; both are explicit literals).
- `Diff` — clones every escaping path (and rebuilds `DeletedSizes` with cloned
  keys) at its return boundary; `diffComparisonSink` itself is unchanged (KD12).
- `Diff(...)` — open order (KD6) + double-fs-scan reject (KD7); signature unchanged.
- `repoCore.Diff` — forwards to `DiffRefs`; `Repo` interface unchanged.
- `ResolveIndexSelectors` — **errors** on empty-`Path` refs (not a silent drop:
  dropping would make `dcfhfind main filesystem` search only `main` and exit 0).
- `confineWriteDest` — rejects empty `dest`. **Defence-in-depth**: once the
  resolver errors on empty-`Path` refs, `RunFix` can no longer reach it with `""`,
  so this branch is unreachable through the public path. Kept because that file's
  ethos is fail-closed at the enforcement point, not only at the caller; tested
  directly as a unit, not through `Fix`.
- `runStatus` — moves to a `_test.go` helper that forwards to `DiffRefs`.

**Changed (cmd)**
- `diffCmd`: `Args: ExactArgs(2)` → `ArbitraryArgs`, `DisableFlagParsing: true`;
  arity enforced in the RunE preamble.
- `diffCmd` RunE: `resolveScopes` preamble, `finaliseRootFlags`, scope-marker
  filter forwarding, `--interactive-tree` gate.
- `statusCmd` RunE: `repo.Diff` → `repo.DiffRefs` with the canonical pair.
- `snapshot status --vs`: literal whitelist replaced by a vocabulary check that
  preserves today's message quality.
- `init()`: `registerHelpFlags(diffCmd.Flags(), cmdDiff)`.

**Unchanged by design (inherited limits, documented)**
- Root persistent flags bind in segment zero only; tail-segment `--json` no-ops
  (pre-existing on `status`/`update`).
- `--` is not a marker escape (`splitArgs` runs pre-pflag).
- No selector string is added to the wire protocol — `pkg/wire.go`'s op set is
  unchanged, which is what keeps NFR4's "no untrusted-input surface" true now
  that `Repo.Diff` forwards to `DiffRefs`.

**Unchanged (contract-critical)**
- `StatusOutput`, `StatusSummary`, `IndexInfo`, `outputDiffJSON` field set.
- `Repo` interface method set; `DiffRequest`/`DiffRefsRequest` shapes.
- `renderStatusHuman` / `renderDiffHuman` signatures.
- `ParseIndexRef` single-selector contract.

## Design Priorities Applied
- **Testability**: `parseRefArgs` is pure and total (no seam needed); the
  byte-equivalence assertion runs through the existing CLI harness.
- **Readability**: renderer choice reads as "is this the canonical pair?".
- **Consistency**: the alias joins the other selectors; `diff` joins the existing
  scope-marker convention rather than growing a parallel one — the same
  `resolveScopes` + `finaliseRootFlags` pair and the same flag registry that
  `status`/`update`/`dupes` use.
- **Simplicity**: net removal — one duplicated production route and one special
  case out; two parse rules, one accessor, and three guard clauses in. KD4's
  syntactic rule replaced a filesystem probe with its own error taxonomy.
- **Reversibility**: reverting is deleting the alias case, the helper, the
  registry entry, and restoring `repoCore.Diff`'s body.

## Technical Constraints
- `resolveOneSelector` is shared with a write path via the **library** `Fix` verb
  (`repoCore.Fix` → `confineWriteDest`) — **not wire-exposed**: the op set is
  `ServerInfo`/`ScanMetadata`/`HashFiles` only. The range split must not reach it.
  (An earlier draft said "library/wire", which would imply a remote peer can reach
  `confineWriteDest` — it cannot, and the wrong claim invites either misplaced
  alarm or misplaced complacency later.)
- **G304 rationale correction (required, per CLAUDE.md § Security Review)**:
  widening `--vs` adds a third entry point by which a user-supplied path reaches
  `loadIndexFromFileWithTracking`, whose suppression at `pkg/index.go:610` still
  claims the path is "derived from repo discovery, not external input". That was
  already false for `dcfhfind <path>` and `dcfh diff <path> main`. Correct it to:
  *arbitrary user-supplied selector path; same-privilege read, header/signature
  validated before use*. Hostile-`.idx` parsing is an accepted pre-existing trust
  boundary — name it rather than leaving "grants no new capability" unexplained.
- No JSON field added, removed, or renamed.
- `Repo` interface is exported API — `Diff` must survive.
- Repo conventions: British spelling, gosec clean, single entry-writing path.

## Known Behaviour Changes (CHANGELOG-worthy)
1. A file literally named `filesystem` in the selector position now resolves to
   the virtual fs-scan ref rather than falling through to `RefTypeFile`. Fails
   closed in every direction; the two-argument form with a path prefix
   (`./filesystem`) remains addressable.
2. `diff --json` `left`/`right` labels collapse the `filesystem` alias to
   `fs-scan`. Alias-only (A3) — paths and snapshot tags are returned verbatim, so
   this is a no-op for every existing caller.
3. `dcfhfind`/`Fix` now reject virtual refs with a clear error instead of an
   empty-path I/O error or a cwd-based confinement decision. This is a **bug
   fix** — `dcfhfind cache+main` is broken today, not newly restricted.
4. `snapshot status --vs` widens from two literals to the full vocabulary. Grants
   no new capability (`dcfh diff <path> main` already offered it; no remote
   reach), but it is a recorded decision, not a side effect.
5. `dcfh diff` gains the filter dialect, scope markers, `--no-ignore-file`, and
   `--interactive-tree` (for **any** ref pair, per KD10). Bare `dcfh diff` now means
   `main..filesystem`, i.e. exactly `dcfh status`.
6. Range form is keyword-only: a single argument containing `/` — a path, or a
   **snapshot tag containing `/`** — is not a range. Use the two-argument form.
   Both halves documented so the tag case is not rediscovered as a bug.
7. **Bug fix**: `dcfh diff main <path>.idx` no longer segfaults (use-after-munmap
   on zero-copy paths; KD12). Present in shipped code, reachable today.
7a. **Behaviour changes from the fix** (KD12):
   - An arbitrary `.idx` opened by path is now memoised for the `MetaStore`'s
     lifetime, like main/cache/snapshot refs. Its mapping is clean file-backed and
     reclaimable; the retained costs are the parsed `Refs` slice and **an open
     fd**. Second and later opens of the same path in one process share the
     mapping and re-stat rather than re-mmap.
   - The memo key is the path as typed, so two spellings of one file get two
     read-only mappings (accepted). `IndexRef.Path` is **not** rewritten, so
     `--json` echoes, `dcfhfind` warnings, `--printf` output and `dcfhfix`
     confinement errors all keep the user's spelling byte-for-byte.
   - A non-regular file as a ref (directory, FIFO, device) is now **rejected with a
     clear error** instead of producing `file too small: N bytes` or blocking.
   - Inner error wording for a missing file changes from `failed to open index
     file <p>` to `stat <p>`; the outer wrap and `errors.Is(err, fs.ErrNotExist)`
     are unchanged.
   - *Accepted residuals* (NFR5). Worst case is the reader crashing — no write,
     no escalation, no wire reach. File refs are unconfined (NFR4), so a writer
     of a shared `.idx` can trigger (b) too; that does not change the impact. (a) a file ref that
     changes between the diff and the tree open stat-mismatches the memo, so the
     tree is built from a newer revision than the report's; (b) a mapped `.idx`
     truncated **in place** faults with SIGBUS on the next read, and the mapping
     now lives for the whole `--interactive-tree` session. A SIGBUS is fatal and
     skips defers, so under the TUI tcell's `Fini` never runs and the terminal is
     left in raw/alt-screen mode (`reset` recovers it). dcfh itself replaces
     main and cache only by rename, apart from `createEmptyIndex`'s truncating
     `os.Create` (`index.go:860`), which runs only after a not-exists stat; an
     external in-place `cp` over them is residual (b) as well.
8. `Repo.PostRunTree` gains a variadic `...TreeOption`; omitting it preserves the
   old behaviour and existing implementers compile unchanged. Library-facing.
9. `--interactive-tree` on `diff` renders the **right-hand ref's** universe, so
   `diff snapshot:a snapshot:b --interactive-tree` shows `snapshot:b`'s entries
   and sizes. `status`'s tree is unchanged.

## Decomposition Check
- [ ] **Time**: >1 week? No — ~2 days.
- [ ] **People**: >2? No.
- [x] **Complexity**: 3+ concerns? Yes — vocabulary, CLI parsing, route
      convergence, KD6/KD7 engine defects, the KD9 flag surface, KD10 tree
      sourcing, and the KD12 crash fix.
- [x] **Risk**: needs isolation? **Yes.** KD12 is a live memory-safety defect and
      KD10 widens an exported `Repo` method (additively). Isolated *within* the
      task: KD12 is step 0 with its own commit and a fails-on-baseline test.
- [x] **Independence**: separable? Yes.

**3 of 5 — above threshold.** Decomposition is now recommended. **User decision
this session: proceed as one task**, KD12 folded in as step 0.

Standing counter-argument, recorded not rationalised: KD10 is the one piece
orthogonal to the goal — the synonym claim does not need it, since `status`'s
pair already resolves to today's tree source — and it carries the exported
interface change, a new ref→skiplist path, and a `StatusResult` addition. If
execution shows it pulling the task out of shape, split **KD10** into a subtask.
KD12 is not separable: KD3's `--vs` widening and KD10 both widen exposure to it.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-plan 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Implemented as designed, with one correction. The KD8 claim "existing implementers compile unchanged" is false: a variadic parameter changes the interface method signature. The CHANGELOG is corrected. The security review added a single-component guard on snapshot IDs, which the design did not cover.

## Lessons Learned
- Design review caught two claims that were unimplementable as written
  (`CanonicalName()` cannot resolve snapshot tags — `IndexRef` has no `MetaDir`;
  the CLI had no source of resolved refs for renderer selection), one that was
  factually wrong (the `dcfhfix` **CLI** does not use the shared selector parser
   — the exposed write path is the library `Fix` verb), one uncosted (deleting
  `runStatus` = 28 test callsites), and one silent semantic regression (blanket
  open-reordering changes what cache-derived left sides observe). All verified
  against source before applying.
