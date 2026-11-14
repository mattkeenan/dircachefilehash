# Unify status onto the generic diff engine - Requirements
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Specify the behaviour required for `dcfh status` to be a true synonym for
`dcfh diff main..filesystem`, with one ref vocabulary and one comparison route.

## Baseline Findings (verified against source during requirements)

- **Override paths are equivalent.** `ms.applyOverridesToScanRun`
  (`pkg/scan_context.go:67`) and `repoCore.applyConfigOverrides`
  (`pkg/repo_local.go:132`) both delegate to `ms.ApplyConfigOverrides` and set the
  same two values (`SymlinkMode`, `HashWorkers`), differing only in where and when
  they write. The plan's "may silently drop a flag" risk does **not** materialise.
  Both also swallow the override error, so an invalid `--symlinks` is silently
  ignored on both paths — pre-existing, out of scope, must not worsen.

- **The two JSON envelopes are different and both are load-bearing.**
  `status --json` emits `StatusOutput` (`cmd/dcfh/common.go:63`) with
  `repository`, `working_dir`, `index_info`, `summary.since`. `diff --json` emits
  `outputDiffJSON` (`common.go:316`) with `left`/`right` and no repo framing, and
  that same function is the output of `dcfh snapshot status --json`
  (`cmd/dcfh/snapshot.go:412`). Note the `--json` branch in `diff.go:58` returns
  **before** the status special case, so `diff main fs-scan --json` has never
  matched `status --json`. Byte-identity under `--json` would break one consumer
  set or the other; FR5 resolves this deliberately rather than by accident.

- **`CleanStatus` is dead at the CLI boundary.** `runStatus` populates it
  (`pkg/status.go:59-63`) but `StatusOutput` has no such field and
  `renderStatusHuman` never prints it. `dcfh status -v --json` emits no
  `clean_status` today. Any "parity" requirement here would be vacuous or a
  disguised new feature; FR6 states the intent explicitly.

- **`resolveOneSelector` accepts any unmatched string as a file path**
  (`pkg/filter_run.go:143` — no `Abs`, no `Clean`, no confinement). So
  `main..filesystem` *already parses successfully today* as a filename. There is
  no natural error to detect, which makes FR4's precedence rule load-bearing
  rather than cosmetic.

- **The selector parser is shared with a write path.** `resolveOneSelector`
  backs `dcfhfind` (`cmd/dcfhfind/main.go:736`) and `RunFix`
  (`pkg/repo_local.go:377` → `FixRequest.IndexSelectors`), and `dcfhfix` writes
  through `confineWriteDest`/`confineWriteDir` (`pkg/fix_run.go:118`, `:146`).
  Range splitting inside the shared parser would redefine what
  `dcfhfix ../backups/a..b.idx` addresses — a write target. FR3 forbids this.

- **`snapshot status --vs` hardcodes the vocabulary.** `cmd/dcfh/snapshot.go:397`
  rejects anything but the literals `"main"`/`"fs-scan"` — a second string
  comparison of exactly the kind this task exists to remove (FR2).

- **`diff` and `status` are not yet flag-equivalent, but the machinery is
  shared.** `status` sets `DisableFlagParsing`, runs `resolveScopes` for
  `--print`/`--ignore`/`--no-ignore-file`, and calls `launchInteractiveTree`;
  `diff` uses `cobra.ExactArgs(2)`, never populates those request fields, and
  launches no tree. Closing this (FR8) is well-supported rather than novel:
  `resolveScopes` already returns a `positionals` residual from segment zero and
  its own doc comment anticipates positional args, `dupes` already combines
  positionals with command-specific flags, the filter-flag registry group is
  already universal (no `commands` allow-list), and the interactive-tree group is
  a one-line allow-list extension (`cmd/dcfh/filters.go:101`). The one real
  consequence is that `DisableFlagParsing` bypasses cobra's flag parse, so `diff`
  must re-establish root persistent flags (`--json`, `--verbose`, …) the way
  `status` does — hence FR8's explicit acceptance criterion for it.

## Functional Requirements
### Core Features

- **FR1 — `filesystem` ref alias**: The selector `filesystem` MUST resolve to the
  same `IndexRef` as `fs-scan` (`RefTypeFsScan`).
  - *Acceptance*: `ParseIndexRef(metaDir, "filesystem")` equals
    `ParseIndexRef(metaDir, "fs-scan")`.
  - *Acceptance*: `fs-scan` continues to work; no spelling is removed.
  - *Acceptance*: the alias is added to the shared selector table, so
    `dcfhfind filesystem` becomes reachable. `dcfhfind` cannot open virtual refs
    (empty `Path` → `IterateIndexFile`), so its failure for `filesystem` MUST be
    no worse than its existing failure for `fs-scan`, and MUST be a clear
    "not a searchable index" style message rather than an empty-path I/O error.

- **FR2 — `--vs` accepts the full vocabulary**: `dcfh snapshot status --vs` MUST
  stop hardcoding `main`/`fs-scan` literals and accept any ref the diff CLI does.
  - *Acceptance*: `dcfh snapshot status --vs filesystem` succeeds.
  - *Acceptance*: an unresolvable `--vs` value still fails with a **vocabulary**
    error naming the value. Note the trap: simply deleting the literal check lets
    an unknown value fall through `resolveOneSelector` to `RefTypeFile` with the
    raw string as `Path`, so the failure degrades into an open-time I/O error.
    Today's message is the clearer one — the widening must not regress it.
  - *Acceptance*: widening `--vs` grants read-only refs only and adds no write
    side-effect beyond the pre-existing fs-scan cache refresh; NFR5's
    exactly-once and validate-before-open rules apply to this route too.

- **FR3 — `left..right` range syntax, CLI-layer only**: `dcfh diff` MUST accept a
  single `<left>..<right>` argument as equivalent to the two-argument form. The
  split MUST live in a CLI-level helper and MUST NOT be added to
  `ParseIndexRef`/`resolveOneSelector`.
  - *Acceptance*: `dcfh diff main..filesystem` output equals `dcfh diff main
    filesystem` output.
  - *Acceptance*: the two-argument form remains accepted.
  - *Acceptance*: `dcfh diff snapshot:base..main` resolves both sides — the split
    does not break the `snapshot:` prefix.
  - *Acceptance*: `ParseIndexRef` retains its documented single-selector contract;
    `dcfhfind` and `dcfhfix` selector behaviour is unchanged, covered by a test
    passing a `..`-bearing path through the `dcfhfix` write-confinement path.
  - *Acceptance*: argument count is **zero** (defaults to `main`/`fs-scan`, making
    bare `dcfh diff` ≡ `dcfh status` — `DiffRefsRequest` already documents those
    defaults, so this is free and strengthens the synonym claim), one (range), or
    two (pair); 3+ errors. Enforced in the RunE preamble against `positionals`,
    since `DisableFlagParsing` means cobra can no longer do it via `ExactArgs`.
  - *Acceptance*: a malformed range (empty side: `main..`, `..main`) fails with a
    message naming the offending input.
  - *Acceptance*: `dcfh diff .. main` (two args) keeps treating `..` as a path
    ref — the two-argument form is never split — while single-argument `..` is an
    empty-side error.

- **FR4 — `..` precedence rule is specified, deterministic, and fail-safe**:
  Because any unmatched string is currently a valid file ref, the rule MUST be
  pinned in design and MUST NOT silently resolve to a *different existing file*
  than the unambiguous two-argument form would address — ambiguity resolves to an
  error or to the path interpretation, never to a silent substitution.
  - *Acceptance*: tests cover mid-path `..` in both absolute (`/x/../y.idx`) and
    relative (`../a/../b.idx`) form, a file literally named `a..b`, and the
    compound `../a.idx..main`.
  - *Acceptance*: the two-argument form is documented as the unambiguous escape
    hatch for any ref, whatever the rule.

- **FR5 — Human output unified; JSON envelopes preserved per command**: The human
  renderer MUST be selected by *resolved ref identity*, not by comparing
  user-typed ref strings. JSON envelopes MUST remain per-command so no existing
  machine consumer breaks.
  - *Acceptance*: the literal `left == "main" && right == "fs-scan"` test at
    `cmd/dcfh/diff.go:64` no longer exists.
  - *Acceptance*: `dcfh status`, `dcfh diff main fs-scan`, `dcfh diff main
    filesystem`, and `dcfh diff main..filesystem` produce **byte-identical
    stdout** in human form — the alias and range spellings must select the status
    renderer, which the current string comparison would fail to do.
  - *Acceptance*: `status --json` keeps emitting `StatusOutput`; `diff --json`
    and `snapshot status --json` keep emitting the `outputDiffJSON` envelope.
    **No JSON field is added, removed, or renamed by this task.**
  - *Acceptance*: the `left`/`right` fields in the diff envelope carry the
    **alias-folded** spelling (`filesystem` → `fs-scan`), so
    `main..filesystem` and `main fs-scan` yield identical JSON; file paths and
    snapshot tags pass through verbatim, sanitised for control bytes. This is a
    no-op for every existing caller whose labels contain no control bytes.

- **FR6 — `CleanStatus` handling is stated, not assumed**: The unified route MUST
  keep populating `StatusResult.CleanStatus` under `-v` for the canonical pair,
  along with the verbose framing (`VerboseEnter`) and override application that
  `runStatus` performs today.
  - *Acceptance*: whichever route survives applies verbose framing, config
    overrides, and clean-status attachment — `diff main..filesystem -v` is not
    quieter than `status -v`.
  - *Acceptance*: `clean_status` is **not** added to any JSON envelope by this
    task (it is unrendered today; surfacing it is a separate feature).

- **FR7 — Exported library surface preserved**: `Repo.Diff`/`DiffRequest` is part
  of the exported interface (`pkg/repo.go:182`) and the documented entry point
  (`pkg/doc.go`, `pkg/example_repo_test.go`). It MUST survive as a thin alias for
  `DiffRefs{main, fs-scan}` rather than being deleted.
  - *Acceptance*: `pkg/example_repo_test.go` compiles and passes unmodified.
  - *Acceptance*: `runStatus` has no non-test caller once convergence lands, or
    is removed — the duplication must actually go, not relocate.

- **FR8 — `diff` gains the full status flag surface**: `diff` MUST accept
  `--print`, `--ignore`, `--no-ignore-file`, and `--interactive-tree` with the
  same semantics they have on `status`, so the synonym claim is unconditional
  rather than scoped to unfiltered runs.
  - *Acceptance*: `dcfh diff main..filesystem --name '*.go'` narrows the report
    identically to `dcfh status --name '*.go'`, and the same holds for the
    `--print`/`--ignore` segment forms and `--no-ignore-file`.
  - *Acceptance*: the four spellings remain byte-identical **under filters**, not
    only unfiltered — the equivalence test matrix is filtered as well as bare.
  - *Acceptance*: `dcfh diff --help` renders the filter dialect and scope markers,
    via the existing `registerHelpFlags(diffCmd.Flags(), cmdDiff)` mechanism, and
    `diff`'s `Long` **delegates** the grammar to `status --help` as `dupes` does
    rather than becoming a third copy of it.
  - *Acceptance*: positional refs appear in **segment zero** — before the first
    `--print`/`--ignore` marker — and may be interleaved with segment-zero filter
    flags in any order there. A ref appearing after a marker MUST fail with a
    message naming the ref and stating that refs precede the first scope marker.
    (This is the existing `dupes` constraint, not a new one: `splitArgs` drops
    every non-marker token into the open segment and `parseTailSegment` rejects
    residual positionals. Verified live: `dcfh dupes --ignore --name '*.tmp' pkg`
    → `ignore segment #1: unexpected positional args: [pkg]`.)
  - *Acceptance*: `--json` and the other root persistent flags work **in segment
    zero**, via the existing `resolveScopes` + `finaliseRootFlags` pair, not a
    bespoke re-parse. Their tail-segment no-op is pre-existing behaviour shared
    with `status`/`update` and is explicitly out of scope.
  - *Acceptance*: arity and scope-parse errors are raised **before** any repo
    open, scan, or `cache.idx` write (NFR5's parse-time abort). Note that today's
    `diff` calls `getOutputFormat()` in its error path before flags are
    finalised — under `DisableFlagParsing` that must move after
    `finaliseRootFlags`.
  - *Acceptance*: `--` is **not** a marker escape (`splitArgs` runs pre-pflag);
    documented, with the two-argument form as the way to pass an awkward ref.
  - *Acceptance*: `status`'s existing filter and tree behaviour is unchanged.

- **FR8a — `--interactive-tree` works for every ref pair**: the tree MUST be
  sourced from the **right-hand ref** (the "after" state of the comparison), so
  the universe it renders is the one the changeset describes.
  - *Context*: `PostRunTree` currently builds unconditionally from
    `LoadMergedMainCacheIndex()` (`pkg/repo_local.go:326-332`). Left as-is,
    `diff snapshot:a snapshot:b --interactive-tree` would render the *current*
    main+cache universe decorated with a changeset between two unrelated refs —
    right-only entries invisible, sizes from the wrong index. That is the outcome
    to forbid; restricting the flag is **not** the way to forbid it.
  - *Acceptance*: `--interactive-tree` is accepted for **any** ref pair `diff`
    accepts, and the rendered entry set is the right-hand ref's.
  - *Acceptance*: **no additional scan**. When the right ref is `fs-scan`, the
    tree sources `cache+main` — which is the same skiplist `openFsScanRef` already
    returns after its refresh, so this is identical to today's behaviour for
    `status`, not an approximation.
  - *Acceptance*: `dcfh diff snapshot:a snapshot:b --interactive-tree` shows
    entries present only in `snapshot:b`, with `snapshot:b`'s sizes.
  - *Acceptance*: the right ref is materialised **exactly once per invocation**.
    A naive second `OpenRef` after `Diff` returns would re-enter
    `openFsScanRef` → a second walk, hash pass, and `cache.idx` rename — on the
    plain `status --interactive-tree` path. NFR5's exactly-once rule extends to
    the tree build. Same hazard mirrored: `diff filesystem main
    --interactive-tree` has fs-scan on the **left**, so per-path deleted sizes
    must come from entries already streaming through the diff, never from
    re-opening the left ref.
  - *Acceptance*: deleted paths (present left, absent right) are unioned into the
    tree via the **existing** `ChangeSet.DeletedSizes` **map** (`map[string]int64`,
    existing *for the update path*; genuinely new for the diff path) — not a new
    left-ref lookup. Consequence to state: `StatusResult` carries only aggregate
    `DeletedBytes`, so the diff sink must begin emitting **per-path** deleted
    sizes. This cannot leak into either JSON envelope (both are explicit
    literals), but it is a `StatusResult` addition and must be budgeted — and its
    **keys** fall under FR11's exhaustive-by-construction criterion.
  - *Acceptance*: the right-hand ref reaches `PostRunTree` as a **resolved ref**,
    through an **additive, non-breaking** parameter; omitting it preserves today's
    `cache+main` behaviour. FR7 protects `Repo.Diff` and is silent here; the
    addition is deliberate and CHANGELOG-worthy.

    > **Amended.** This criterion previously mandated a request struct
    > (`TreeRequest{ChangeSet, Ref}`) "so external implementers are not broken".
    > That is a mechanism prescribed as a requirement — the same fault FR11's
    > amendment corrects — and its rationale was factually wrong: `Repo` is an
    > exported interface, so changing a method's parameter type breaks every
    > external implementer *and* caller at compile time regardless of the zero
    > value. Stylistic consistency with the sibling request structs does not
    > outweigh that. The requirement is *additive*; the design chooses the form.

    A **resolved** ref, not a selector string: re-resolving a selector after the
    run is not idempotent for the transient scan refs, so the tree could source a
    different index than the diff compared.
  - *Acceptance*: the tree source feeds `buildTreeFromEntries`/`sanitiseLabel`
    rather than constructing `Node`s directly — an arbitrary user-supplied `.idx`
    is now the source, so its entry paths are untrusted bytes bound for a raw
    terminal. Test with a hostile path (ESC/CSI/DEL/invalid-UTF-8) from a **file**
    ref.
  - *Acceptance*: the tree is built **fully before** entering the alternate
    screen, so a malformed index cannot strand the terminal in raw mode.
  - *Acceptance*: `status`'s tree output is byte-identical to before — its right
    ref is `fs-scan`, so it resolves to today's source. Pin by test rather than
    inspection: the two routes reach equal content by *different* merges
    (`refreshFsScanCache`'s in-place `Merge` vs `LoadMergedMainCacheIndex`), so
    they are equal in content, not the same object.
  - *Acceptance*: the TTY-only guard is unchanged (`--json`/piped → silently
    inert, as on `status`), and the tree never modifies any index.
  - *Acceptance*: the tree **title** is settled — `status` and
    `diff main..filesystem` must not render differently-titled trees, or the
    synonym claim has a visible hole that stdout byte-identity cannot catch.
  - *Acceptance*: the tree universe stays **unfiltered** while the changeset is
    filtered (today's behaviour); stated so FR8's "identical under filters" and
    this requirement do not pull against each other.
  - *Acceptance*: a tree-source open failure stays best-effort — prints to
    stderr, leaves exit status and the already-printed report untouched, never
    re-runs the diff.
  - *Acceptance*: on the wire path the ref resolves against the **local** MetaDir
    while the diff may have run remotely. Either keep the flag inert there or
    document the mismatch; the ref must not become a wire-protocol selector
    (NFR4).

- **FR11 — No zero-copy data may outlive its mapping** *(prerequisite; live
  defect)*: nothing derived from an `OpenRef` iterator may be read after the
  mapping it aliases is released, and nothing may outlive the owning
  repository's `Close` except values cloned at `Diff`'s return.
  - *Context — this is a real crash in shipped code, not a hypothetical.*
    `openFileRef`'s closer `DecRef`s → `munmap`, while `StatusResult.Added/
    Modified/Deleted` hold zero-copy strings aliasing that mapping
    (`RelativePath()` is `unsafe`-backed). Reproduced on the baseline commit
    from a clean scratch repo:
    `dcfh diff main <copied>.idx` → `unexpected fault address … fatal error:
    fault … SIGSEGV`, thrown from `renderDiffHuman` (`cmd/dcfh/common.go:295`),
    exit 2.
  - *Why it belongs to this task*: FR2 adds a second route to it
    (`--vs <path>.idx`), and FR8a would escalate it from a transient print fault
    to sustained reads of unmapped memory held for an entire TUI session.
  - *Acceptance*: `dcfh diff main <path>.idx` renders its full report and exits
    0 — a regression test that **fails on the baseline commit**.
  - *Acceptance*: the same holds under `--interactive-tree` and for
    `snapshot status --vs <path>.idx`.
  - *Acceptance (behavioural)*: **no mapping is released while the process still
    holds references into it.** Stated as an observable property, not a
    mechanism — the amendment note below objects to mechanism-as-gate, and the
    first draft of this replacement committed the same fault. *Chosen means*
    (recorded, not gated): the arbitrary-`.idx` arm joins the read-only mmap memo
    every other ref arm already uses.
  - *Acceptance*: **same-path dedupe, full release on close** — repeated opens of the same path string
    with the file unchanged share one mapping and one fd, and closing the
    repository releases every mapping and fd taken, including superseded ones
    (NFR5). Without this, "never release anything"
    trivially satisfies the criterion above.
  - *The two mechanisms are disjoint, not belt-and-braces* — neither may be
    dropped as redundant:
    - Removing the premature unmap is the **only** fix for FR8a's tree, which
      holds references into the right ref's mapping for an entire TUI session; a
      clone at the engine's return does nothing there.
    - The clone is the **only** fix for "a result survives repository close" —
      the memo is drained by close **by design**.

    > **Amended.** This criterion previously required the opposite — "fixed at
    > the **sink boundary** (clone on capture), not by keeping mappings alive
    > longer". That prescribed a mechanism, not a requirement, and prescribed the
    > weaker one: cloning treats each *escape* while the premature unmap is the
    > *cause*, and the set of escape sites grows with FR8a and must be
    > re-enumerated by every future consumer. It also rested on a false cost
    > claim — the retained mapping is clean, file-backed and reclaimable, not
    > anonymous dirty memory.

  - *Acceptance*: a `*StatusResult` returned by the exported `DiffRefs` remains
    valid after the owning repository handle is closed. The criterion is over
    **every path-bearing field of `StatusResult`, including those FR8a adds in
    this same task** — as of today that is three slices, and FR8a introduces a
    map whose *keys* are equally aliased. Field-by-field enumeration is not
    acceptable: the check must be exhaustive **by construction**, at the single
    point where results escape the engine, so a field added later is covered
    without anyone remembering to extend a list.
    This is a **pre-existing** defect of the whole ref API (the memo-backed arms
    have always returned aliased strings); it is fixed here because this task is
    what makes the aliasing reachable through a second route, not because the
    crash introduced it.
  - *Acceptance*: verification is by **pointer provenance and mapping liveness**,
    not by reading data after a release. Reading released memory either passes by
    luck or throws a fatal unrecoverable runtime error that takes the test binary
    down without producing a failure line, so it cannot serve as a gate. Named
    observables, so this is a procedure rather than an aspiration:
    - *Provenance*: capture every mapping's address range **before** close, then
      afterwards assert each string's data pointer lies outside all of them —
      comparing addresses only, never dereferencing.
    - *Liveness*: after the ref's closer runs, the mapping is still registered
      with a live reference count.
    - Any test that must read memory after a release runs **out-of-process**, so
      a fault becomes a child exit status and a normal failure line rather than
      killing the test binary. The same applies to the fails-on-baseline
      regression test itself.
  - *Non-acceptance*: **`-race` is not evidence.** A use-after-munmap is not a
    data race and the detector is silent on it; a clean `-race` run MUST NOT be
    recorded as verification of this requirement. (`-race` remains required by
    NFR-quality generally, just not as proof of FR11.)
  - *Acceptance*: the regression test **fails on the baseline commit**, with
    **both** anti-vacuity rules asserted in the test rather than assumed:
    - the fixture's contents *differ* from the compared ref — an identical copy
      produces an empty changeset, renders nothing, and passes vacuously; and
    - the fixture is a **current-format, mmap-backed** index. A legacy-format
      index is transcoded to a heap image whose cleanup skips the unmap entirely,
      so it never faults on the baseline and the gate silently evaporates. This
      is the larger of the two vacuity vectors.
  - *Acceptance*: a corrupt, truncated or hostile `.idx` supplied as **either**
    ref fails with a diagnostic error naming the file — never a panic — on both
    the report path and the tree path. FR2 and FR8a both widen the routes by
    which an arbitrary file becomes a ref, and entry accessors panic on
    out-of-range sizes; this is the companion to FR8a's control-sequence
    criterion.
  - *Accepted behaviour changes* (see FR9): a non-regular file (directory, FIFO,
    device) named as a ref now fails with a clear diagnostic instead of a
    misleading size error or an indefinite block; and the inner wording of the
    missing-file error changes, while the outer error shape and `errors.Is`
    classification are preserved.

- **FR9 — No behavioural regressions**: The fs-scan cache-refresh side-effect and
  all filter behaviour MUST be unchanged.
  - *Acceptance*: `cache.idx` is still refreshed by any run whose right side is
    the filesystem, under every spelling.
  - *Acceptance*: the existing suite passes unmodified except where a test
    asserts the removed special case.

- **FR10 — Documentation**: CLAUDE.md documents `diff` with the full vocabulary
  (including `filesystem` and the `..` form) and the synonym claim;
  `dcfh diff --help`, `dcfh status --help`, and `snapshot status --vs` help text
  state the accepted forms; `docs/ARCHITECTURE.md:78` and `:215` (which describe
  this exact relationship, and where `dc.Status` is already stale) are corrected;
  CHANGELOG carries a Task 32 entry.

### User Stories
- **As a** user checking a repo **I want** `dcfh status` and
  `dcfh diff main..filesystem` to mean the same thing **so that** I learn one
  model and trust the shorthand hides nothing.
- **As a** user comparing snapshots **I want** the `a..b` spelling **so that** I
  can express a comparison in one argument the way git trained me to.
- **As a** maintainer **I want** the renderer chosen by resolved ref rather than a
  typed string **so that** adding a spelling cannot silently change output.

## Non-Functional Requirements
### Performance (NFR1)
- No additional filesystem scan, index load, or hash pass. Verified against the
  existing single-load assertion in `pkg/index_memo_test.go:143` rather than a
  new benchmark.

### Usability (NFR2)
- Errors for bad refs and malformed ranges name the offending input and list the
  valid vocabulary.
- Additive only: every existing invocation, script, and JSON consumer keeps
  working.

### Maintainability (NFR3)
- The `filesystem` alias goes in `resolveOneSelector` (shared vocabulary); the
  range split goes in a CLI-level helper **local to `diff`** — `snapshot status
  --vs` takes a single ref, so it has no range form and shares only the
  vocabulary, via the already-existing `ParseIndexRef`. These are deliberately
  **two** places: putting the split in the shared parser would leak range syntax
  into `dcfhfind` selectors and `Fix` write targets.
- The virtual-ref guard keys on `ref.Path == ""` generally, not on the new alias —
  `fs-scan`, `cache+main`, and `snapshot:<x>` are all already affected. A
  per-alias special case would be exactly the class of thing FR5 exists to delete.
- Byte-equivalence is enforced by test, not by a hand-maintained conditional —
  the conditional is what this task deletes.
- No ref-alias registry for a single alias; no new abstraction layer.

### Security (NFR4)
- **No new untrusted-input *entry point*** — but FR2, FR8a **and FR11** add new
  *consumers* of an existing untrusted input (an arbitrary `.idx`'s contents now
  reach the TUI renderer). Covered by FR11 (lifetime) and FR8a's sanitisation
  and overflow-tolerance criteria. The earlier blanket "no new untrusted-input
  surface" wording was too strong.
- **FR11 widens what an argv-supplied path reaches**: it becomes a key in the
  process-wide index cache, which was designed for a small fixed set of
  repository-owned paths. Two consequences carry acceptance criteria:
  - *Identity must come from the opened file*, not from a separate look-up of the
    path before opening it — otherwise a path swapped in between records one
    file's identity against another file's mapping, and the cache then serves the
    wrong contents under the right name.
  - *A non-regular file must be rejected without blocking.* Opening a FIFO blocks
    indefinitely, and that open now happens while the cache-wide lock is held, so
    one such path stalls every index load in the process — see NFR5.
- **Stated accurately**: arbitrary-path index refs are read-only and
  **unconfined by design** on the read path (`filter_run.go:143` applies no
  `Abs`/`Clean`/root check). "Same containment as today" therefore means "none",
  and the design must not assume a guard that does not exist.
- Tree stats must tolerate arbitrary `FileSize` values from an untrusted index
  without panic or silent misreport (`aggregate()` sums `int64` unchecked).
- The binding invariant is on the write side: **no change made by this task** —
  the range split, the `filesystem` alias, or FR11's routing of file refs into
  the memo — may alter the path string reaching
  `confineWriteDest`/`confineWriteDir` for any selector. Widened from "the range
  split" alone because FR11 is the change most tempted to normalise a ref's path,
  and doing so would silently change `dcfhfix`'s error text, a user-visible
  surface FR3/NFR3 spend effort protecting.
  - *Acceptance*: FR3's `dcfhfix` confinement test covers a **relative** `.idx`
    selector, not only a `..`-bearing one — a relative path is what any
    normalisation would visibly rewrite.
- Note that NFR4's "unconfined by design, no `Abs`/`Clean`" statement above
  describes the **baseline**, and stays true of the resolved ref after this task
  by the invariant just stated.
- No new untrusted-input surface: `pkg/wire_handler.go` contains no selector use,
  so the `dcfh remote` SSH endpoint does not reach `ParseIndexRef`; ref resolution
  reads no environment variables. Prompt-injection (FR4(c)) is not applicable —
  no LLM surface.
- **This holds only because selector resolution is invoker-side.** `Repo.Diff` is
  exercised on the wire client path, and FR7 makes it an alias for `DiffRefs`.
  *Acceptance*: no selector string is added to the wire protocol — the
  `pkg/wire.go` op set is unchanged. Shipping `DiffRefsRequest.Left/Right` over
  the wire would put an arbitrary-path read selector on the remote endpoint,
  which is precisely the surface this NFR says does not exist.
- **Pre-existing, do not fix blind**: `renderDiffHuman`/`renderStatusHuman` print
  entry paths raw, so control characters in filenames reach the terminal
  unescaped (the tree layer already sanitises via `sanitiseLabel`). Out of scope,
  but FR5's byte-identity means any future sanitisation must land in **both**
  renderers in one change or it breaks the equivalence fixture.
- Removing verbatim echo of user-typed refs into JSON (FR5) is a small
  incidental hardening.

### Reliability (NFR5)
- **Parse-time abort** (already met): both refs are parsed before `Diff` runs, so
  a bad selector cannot trigger a scan.
- **Open-time ordering** (not currently met): `pkg/diff.go:24-34` opens left then
  right, so `dcfh diff filesystem snapshot:nonexistent` refreshes and renames
  `cache.idx` *before* failing on the right. Design MUST either resolve/validate
  both sides before opening either, or explicitly accept and document this.
- **Exactly-once refresh**: `filesystem..filesystem` (or `fs-scan..filesystem`)
  would enter `openFsScanRef` twice — two scans, two cache renames. This MUST be
  rejected or memoised so the refresh runs once per invocation.
- **No unbounded blocking under a shared lock** (new with FR11): a ref naming a
  FIFO, device or other non-regular file MUST NOT block index loading for the
  whole process. This is a direct extension of task 30's graceful-interrupt work
  — that task made a stalled hash pass interruptible; this one must not
  reintroduce an uninterruptible stall one layer down.
- **Retention is released only on close; the bound is recorded** (new with
  FR11): mappings, parsed entry slices and file descriptors held for arbitrary
  ref paths accumulate until the repository handle closes — one set per path
  spelling and per file revision, since superseded mappings are retained rather
  than released when a file changes underneath. Acceptable for a one-shot
  command, and only because selectors never reach the wire (NFR4) — if they ever
  do, this is a remote resource-exhaustion vector to re-check, not an inherited
  bound. It MUST be recorded as a known bound for long-lived library consumers,
  in the `loadIndexShared` doc comment.
  - *Accepted residuals*, both same-user/own-file: (a) if a file ref changes
    between the diff and the tree open, the tree is built from the newer
    revision — documented, not prevented; (b) a mapped `.idx` truncated **in
    place** (not replaced by rename) faults with SIGBUS on the next read, and
    mappings now live for the whole `--interactive-tree` session rather than
    only during `Diff`.

## Constraints
- **Additive only**: `fs-scan` and the two-arg form keep working; no JSON field
  changes.
- **No engine change to the comparison itself**: `hwangLin` and the sink's
  comparison logic are out of scope. Four deliberate exceptions, all required by
  requirements in this same task — enumerate them here or the exec step reads
  this constraint as forbidding its own first step:
  1. the NFR5 open-ordering decision;
  2. rejecting a filesystem ref on both sides (NFR5);
  3. FR11's clone pass at the point results escape the engine;
  4. FR8a's per-path deleted sizes emitted by the diff sink.
- **No on-disk format, index-format, or config change.**
- Repo conventions: British spelling in prose, gosec clean, single entry-writing
  path, main/cache read-only mmap.

## Decomposition Check
- [ ] **Time**: >1 week? No — ~2 days (was <1 day; grew with FR8/FR8a/FR11).
- [ ] **People**: >2 people? No.
- [x] **Complexity**: 3+ distinct concerns? Yes — ref vocabulary, CLI range
      parsing, route convergence, the NFR5 open-ordering/double-scan defects, the
      FR8 flag surface, FR8a tree sourcing, and the FR11 crash fix.
- [x] **Risk**: High-risk components needing isolation? **Yes, now.** FR11 is a
      live memory-safety defect (reproduced SIGSEGV), and FR8a changes an
      exported `Repo` interface method. Both are isolated *within* the task —
      FR11 is step 0 with its own commit and a fails-on-baseline test.
- [x] **Independence**: Parts separable? Yes.

**Signals triggered: 3 of 5** — above the threshold, so decomposition is now
*recommended* rather than merely considered.

**Decision (user, this session): proceed as one task**, with FR11 folded in as
step 0. Recorded honestly rather than rationalised. The standing counter-argument:
FR8a is the one piece orthogonal to the goal — the synonym claim does not depend
on it, since `status`'s pair already resolves to today's tree source — and it
carries the exported-interface change and the largest new data path. If execution
shows FR8a pulling the task out of shape, splitting *it* into a subtask is the
clean cut. FR11 is **not** separable: FR2 and FR8a both widen exposure to it.

## Acceptance Criteria
- [ ] **AC1** (FR1–FR4): `filesystem` alias and `a..b` range parse; `fs-scan`,
      the two-arg form, `dcfhfind`, and `dcfhfix` selector behaviour unchanged;
      `..`-in-path cases covered by test; `--vs` accepts the full vocabulary.
- [ ] **AC2** (FR5–FR7): the four spellings are byte-identical in **human**
      output **both bare and under filters**, enforced by test; the ref-string
      special case is gone; no JSON field added/removed/renamed; `left`/`right`
      carry canonical names; `Repo.Diff` still compiles for library users;
      `runStatus` has no non-test caller.
- [ ] **AC3** (FR9, NFR5): `cache.idx` refresh happens exactly once per run under
      every spelling including `filesystem..filesystem`; open-time ordering
      decided and tested; `status` filters and interactive tree unchanged.
- [ ] **AC4** (FR8, FR8a, FR10): `diff` accepts the scope-marker dialect,
      `--no-ignore-file`, and `--interactive-tree` with status semantics **for
      every ref pair**, sourcing the tree from the right-hand ref with no extra
      scan; keeps `--json`/root persistent flags working under
      `DisableFlagParsing`;
      CLAUDE.md, `docs/ARCHITECTURE.md`, all three help texts, and CHANGELOG
      updated.
- [ ] **AC5** (NFR3/NFR4): build, `go test ./...`, `golangci-lint run ./...`
      clean; no change to strings reaching `confineWriteDest`.
- [ ] **AC6** (FR11): `dcfh diff main <path>.idx` no longer segfaults — a
      regression test that **fails on the baseline commit** and passes after,
      against a fixture that is both **differing in content** and
      **current-format/mmap-backed** (either alone lets it pass vacuously); same
      under `--interactive-tree` and `snapshot status --vs <path>.idx`.
      Gates **both** mechanisms, not just the clone: mapping liveness after the
      ref's closer runs, **and** a `DiffRefs` result surviving `Close`, both by
      pointer provenance. Same-path reopens share one mapping; every mapping
      and fd, superseded ones included, released on `Close`. A non-regular
      file rejected promptly. **`-race` is not evidence for this AC.**
      Prerequisite for AC4's tree work.

## Status
**Status**: Finished
**Next Action**: /cwf-design-plan 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Every FR was verified in g-testing-exec (TC1–TC15, SR1). The FR5.10 config-vs-flag precedence hazard did not reproduce. The test now pins the correct precedence, and inert config defaults are backlogged.

## Lessons Learned
- **The plan review paid for itself here.** Four reviewers independently found
  that FR4's original "byte-identical under `--json`" was unimplementable (two
  different envelopes, one shared with `snapshot status`) and that the original
  FR5 `CleanStatus` parity criterion was vacuous — `clean_status` is never
  emitted by any CLI path. Three found the `snapshot status --vs` hardcoded
  literals; two found that the shared selector parser also feeds `dcfhfix`'s
  write-confinement path, which turned "resolve ref parsing in one place" from a
  virtue into a hazard. All were verified against source before applying.
