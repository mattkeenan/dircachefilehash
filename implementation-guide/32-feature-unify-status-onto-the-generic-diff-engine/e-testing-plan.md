# Unify status onto the generic diff engine - Testing Plan
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Verify the four spellings are one behaviour, that convergence did not lose the
cache-refresh/hashing invariant or status filtering, and that the two engine
guards fix their defects without changing what any existing pair observes.

## Test Strategy

**Levels**
- **Unit** (`cmd/dcfh`, `pkg`): pure functions — `parseRefArgs`,
  `CanonicalName()`, selector resolution, `confineWriteDest`. No I/O, table-driven.
- **Integration** (`pkg`): `Diff` against real temp repositories — open ordering,
  guards, cache side-effects.
- **System / e2e** (`cmd/dcfh`): the real binary via `buildDcfhBinary(t)` +
  `exec.Command`, asserting on stdout bytes and on-disk state.
- **Regression**: the existing suite must pass **unmodified** (FR9), with one
  permitted exception — a test asserting the removed ref-string special case.

**Principles**
- The byte-equivalence test must be **proven to fail on current code** before the
  fix lands. A test that has never failed has not been shown to test anything.
- Golden values are written by hand from expected behaviour, never captured from
  the post-change run — a self-captured golden proves only self-consistency.
- On-disk index replacement is asserted via **dev/ino**, not mtime: the refresh
  ends in a rename, so inode identity is the sharp signal.

## Coverage Targets
| Area | Target | Rationale |
|---|---|---|
| `parseRefArgs` | 100% branch | Pure, total function; every rule in A2 is one branch |
| `CanonicalName()` | 100% of ref types | Small closed set |
| `Diff` guards (KD6/KD7) | Both guards + both order paths | New conditionals in the engine |
| Converged route | Every field forwarded (`Prints`/`Ignores`/`NoIgnoreFile`/`Filter`) | Silent-drop risk with no natural failure |
| `runDiffLike` | Both callers, both envelopes, both positional rules | The shared route is where a lost `status` guard would hide |
| Tree sourcing | Every ref type as the right side; fs-scan mapping + backstop | New data path feeding a TUI from untrusted input |
| Lifetime (KD12) | Memo liveness (Part 1) and provenance across every mapping + outlives-`Close` (Part 2) | A live memory-safety defect; value comparison cannot test it |
| Overall | No decrease vs baseline | Task is net-subtractive |

## Functional Test Cases

### TC1 — `filesystem` alias (FR1, AC1)
- **Given** a repository, **when** `ParseIndexRef` is called with `filesystem`
  and with `fs-scan`, **then** the returned `IndexRef` values are equal.
- **Given** the alias, **when** `CanonicalName()` is called on either,
  **then** both return `fs-scan`.
- **Given** any other selector, **when** `CanonicalName()` is called,
  **then** it is returned verbatim — pin explicitly that `snapshot:<tag>` is
  **not** resolved to an id and a file path is **not** cleaned (A3).

### TC2 — Range parsing (FR3, FR4, AC1)
Table-driven, pure, no filesystem access:

| Input | Expected |
|---|---|
| `[]` | (`main`, `fs-scan`) — bare `dcfh diff` ≡ `dcfh status` |
| `["main..filesystem"]` | (`main`, `filesystem`) |
| `["snapshot:base..main"]` | (`snapshot:base`, `main`) |
| `["a..b..c"]` | **error** — exactly-one-`..` rule; no silent last-split |
| `["main", "fs-scan"]` | (`main`, `fs-scan`) |
| `["../a.idx", "main"]` | unchanged — two-arg form **never** split |
| `["..", "main"]` | unchanged — `..` stays a path ref in two-arg form |
| `["main.."]`, `["..main"]`, `[".."]`, `[""]` | error naming the input |
| `["main"]` | error — one non-range arg is not a comparison |
| `["../a.idx..main"]` | error — contains `/`; points at the two-arg form |
| `["snapshot:releases/2026..main"]` | error — slash-bearing tag; two-arg form works |
| 3+ args | error |

### TC3 — Snapshot `--vs` vocabulary (FR2, AC1)
- **Given** a snapshot, **when** `dcfh snapshot status --vs filesystem` runs,
  **then** it succeeds and matches `--vs fs-scan` output byte-for-byte.
- **Given** `--vs typo`, **then** it fails with a **vocabulary** error that
  **enumerates the accepted set**. This is now the entire user-facing surface:
  `ParseIndexRef` never rejects an unknown word (it falls through to
  `RefTypeFile`), so the message quality rests wholly on the new allow-list.
- **Given** `--vs scan`, `--vs all`, and `--vs scan` with zero scan files,
  **then** each fails with that same vocabulary error — not today's
  `selector %q resolved to N refs (expected exactly 1)`.
- **Given** `--vs 'scan-x/../../../tmp/scan-y.idx'`, **then** it is **rejected**.
  A "reject `RefTypeFile`" guard would let this through: `resolveOneSelector`
  builds `RefTypeScan` via `filepath.Join`, which cleans `..`, yielding a ref
  outside `MetaDir`. The allow-list must be positive
  (`{main, cache, cache+main, fs-scan, snapshot}`).

### TC4 — Byte-equivalence across spellings (FR5, FR8, AC2) — **the headline test**
- **Given** a dirty repository, **when** each of `status`, `diff main fs-scan`,
  `diff main filesystem`, `diff main..filesystem`, and **bare `diff`** runs,
  **then** stdout is byte-identical across all five.
- **And under filters**: repeat the matrix with `--name '*.go'`, with a
  `--print`/`--ignore` segment pair, and with `--no-ignore-file`. Equivalence must
  hold filtered as well as bare — FR8 makes the synonym claim unconditional.
- **Pre-condition**: this test must **fail** on the pre-change binary for the
  alias and range spellings (the string special case cannot match them). Record
  the failure output in `g-testing-exec.md` as evidence the test has teeth.

### TC5 — Cache refresh and hashing survive convergence (FR9, NFR5, AC3)
**The repo's most-regressed invariant — CLAUDE.md records it forgotten 6+ times.**
- **Given** a repository with modified and new files, **when** `dcfh status` runs
  via the converged route, **then** `cache.idx`'s dev/ino has changed **and** the
  entries for the changed files carry non-empty hashes.
- **Given** the same, **when** run via `diff main..filesystem`, **then** the same
  holds — the side-effect is spelling-independent.

### TC6 — Filters narrow on both commands (FR8, FR9, AC3)
- **Given** a repo with `.go` and `.tmp` changes, **when** `status --name '*.go'`
  runs, **then** only `.go` paths are reported; likewise
  `diff main..filesystem --name '*.go'`.
- **When** `--ignore --name '*.tmp'` runs on either command, **then** `.tmp` paths
  are absent.
- **When** `--no-ignore-file` runs on either, **then** `.dcfh/ignore` is bypassed.
- Each asserts a field (`Prints`/`Ignores`/`NoIgnoreFile`) that convergence could
  silently drop with no other symptom.
- **Scan-side, not just report-side**: for
  `diff main..filesystem --ignore --name '*.tmp'`, assert the ignored files are
  **not hashed into `cache.idx`**. `--ignore` is the one filter that also
  short-circuits the walker, so this is where the new surface meets the CLAUDE.md
  hashing invariant — report-only assertions would pass with the push-down lost.

### TC12 — Scope-marker surface on `diff` (FR8, AC4)
- **Given** refs placed **after** a `--print`/`--ignore` marker, **when** `diff`
  runs, **then** it fails with a message stating that positional arguments must
  precede the first marker, rendering each residual ref with `%q` (cobra prints
  RunE errors unsanitised, so quoting is what escapes control bytes).
- **Given** refs interleaved with filter flags **within segment zero**, **then**
  they parse correctly in any order there.
- **Given** a root persistent flag in a **tail** segment, **then** it now errors
  rather than being silently discarded. `--meta-dir` is the case that matters:
  it selects the repository that gets opened and **written**, and `diff` has a
  `cache.idx` rename side effect, so silently ignoring it means acting on a
  different repo than the user named. Assert for `status`/`update`/`dupes` too —
  the fix is in the shared parser.
- **Given** `dcfh diff --help`, **then** it renders the filter dialect and scope
  markers, and `--interactive-tree`'s help states the canonical-pair restriction.
- **Given** bad arity or a malformed range, **then** the error is raised **before**
  any repo open — assert `cache.idx` dev/ino unchanged.

### TC13 — Interactive tree sourced from the right-hand ref (FR8a, AC4)
- **Given** `diff snapshot:a snapshot:b --interactive-tree`, **then** the tree
  renders **`snapshot:b`'s** entries and sizes — including entries present only
  in `snapshot:b` — not the current main+cache universe.
- **Given** `status --interactive-tree` and `diff main..filesystem
  --interactive-tree`, **then** the rendered tree is byte-identical to today's.
  Pin by test, not inspection: the two routes reach equal content by *different*
  merges, so they are equal in content, not the same object. Extend
  `TestPostRunTree_CrossPathByteIdentity`.
- **Given** any spelling with an fs-scan side, **then** **exactly one** scan and
  **one** `cache.idx` rename occur for the whole invocation (dev/ino asserted
  once). The `RefTypeFsScan` → `RefTypeCacheMain` mapping makes this structural;
  assert the backstop error fires if the mapping is bypassed.
- **Given** `diff filesystem main --interactive-tree`, **then** on-disk-only
  files render as **Deleted** (diff semantics, left→right — not "what changed on
  disk"), and the tree title carries `left -> right` so the framing is legible.
  `status` keeps the literal `"status"` title.
- **Given** `diff main cache --interactive-tree`, **then** the tree is **sparse**
  — the cache is a delta, so only changed files appear. Recorded behaviour, not
  a defect.
- **Given** a hostile entry path (ESC/CSI/DEL/invalid-UTF-8) in a **file** ref,
  **then** the label renders escaped — the new source must feed
  `buildTreeFromEntries`/`sanitiseLabel`, not construct `Node`s directly.
- **Given** an index carrying negative and near-`MaxInt64` sizes, **then**
  leaf stats clamp and `aggregate` saturates — no negative ancestor totals.
- **Given** a tree-source open failure (unreadable/corrupt/removed `.idx`),
  **then** it stays **best-effort**: sanitised stderr line, exit status and
  stdout untouched, diff not re-run.
- **Given** `status --json --interactive-tree`, **then** it stays **silently
  inert**, exactly as today — `interactiveTreeWanted` is unchanged and there is
  no gate. Nothing else pins that `status` keeps its old behaviour once it routes
  through the shared function.
- **Given** the wire path, **then** the tree stays inert via the named
  enforcement point (`wireRepo` embeds `repoCore`, so it would otherwise inherit
  ref-honouring behaviour and resolve against the *local* MetaDir).

### TC15 — Use-after-munmap regression (FR11, AC6) — **runs first**
Two mechanisms, each gated separately (d- step 0 Parts 1 and 2). Rules for every
case below:
- **Fixture is v4 and mmap-backed** — assert non-nil `File` and `!heapBacked`
  before acting. A v2/v3 fixture is transcoded to heap and `Cleanup` skips
  `munmap`, so the baseline passes and the evidence is void.
- **Fixture content differs from `main`** — assert ≥1 added-or-modified entry.
  An identical copy renders no aliased string and passes on the baseline.
- **Pointers and counters, never dereferences.** Reading a string after release
  throws `unexpected fault address`, a fatal throw that kills the test binary
  without a `FAIL` line.
- **`-race` is not evidence** — use-after-munmap is not a data race.

Cases:
- **Part 1, memo liveness.** **Given** `openFileRef` on the fixture, **when** its
  returned closer runs, **then** `idx.File.RefCount() > 0` **and**
  `ms.loadedIndices[path]` is the same `*Index`.
- **Part 2, provenance.** **Given** a `DiffRefs` result, **then** every path in
  `Added`/`Modified`/`Deleted` has an `unsafe.StringData` pointer outside
  **every** live mapping's `[base, base+len)` — main, cache, timestamped caches
  and the file ref, not only the right side. (`DeletedSizes` joins in step 4.12e.)
- **Part 2, outlives `Close`.** **Given** a `DiffRefs` result, **when** the repo
  is `Close`d and the result is then rendered, **then** the subprocess exits 0
  with the report. Runs in a re-exec'd child (`os.Args[0]` + env gate) because a
  fault is fatal; the parent asserts exit status and stdout.
- **End-to-end.** **When** `dcfh diff main <differing>.idx` runs, **then** it
  renders the full report and exits 0. Same under `--interactive-tree` and
  `snapshot status --vs <differing>.idx`.
- **Baseline.** **Given** the baseline commit, **when** the end-to-end and
  outlives-`Close` cases run in an **isolated** `go test -run <name>`, **then**
  they fail; record the **full** output in `g-testing-exec.md` (the fatal header
  precedes the goroutine dump, so a tail-only capture reads as a clean run).
- **Non-regular refs.** **When** `dcfh diff main <dir>`, `<fifo>` and
  `/dev/null` run, **then** each fails promptly with a non-`ErrNotExist` error
  naming the ref. These hit the pre-open early-out, so **also** call
  `loadIndexFromFileWithTracking` directly on a `syscall.Mkfifo` FIFO and assert
  the same error within a short timeout — that is the only case reaching the fd
  guard and the `O_NONBLOCK` open, and the timeout makes a regression fail rather
  than hang. `main.idx` is untouched afterwards (a not-found error would trigger
  `createEmptyIndex`).
- **Memo self-consistency.** `pkg/index_memo_test.go` stays green, including a
  legacy v2/v3 fixture loaded twice with no reload (both return sites populate
  `idx.Stat`).
- **Given** entry paths from an arbitrary index, **when** rendered by
  `renderDiffHuman` **or** `renderStatusHuman`, **then** control bytes are
  escaped — both renderers change together, or FR5's byte-identity breaks.

### TC14 — Shared route preserves `status`'s guards (FR7, AC2) — **security-relevant**
- **Given** `dcfh status somefile.idx`, **then** it **still errors** with "status
  accepts no positional arguments". If `status` forwarded its positionals to
  `parseRefArgs`, `dcfh status ../../elsewhere/main.idx main` would silently
  become a two-ref diff — `resolveOneSelector` falls through to `RefTypeFile`
  with **no confinement** and `openFileRef` mmaps it, handing `status` an
  arbitrary-path index-read surface it does not have today.
- **Given** `dcfh diff .. main`, **then** the failure **names the ref**
  comprehensibly rather than surfacing a raw EISDIR/short-read/mmap error — the
  one user-reachable path where the everything-unrecognised-is-a-file
  fall-through is visible.
- **Given** two `Diff` calls on the same `Repo` handle with different `Options`,
  **then** they do not cross-contaminate. `runStatus` applied overrides to a
  throwaway `ScanRun`; `DiffRefs` persistently mutates `r.symlinkMode`/
  `r.hashWorkers` on the handle, so forwarding could leak `--symlinks`/
  `--hash-workers` into a later `Apply`/`Groups`. Irrelevant for the one-shot CLI,
  real for library callers. Pin it; BACKLOG the fix if confirmed.

### TC7 — Double fs-scan rejected (NFR5, AC3)
- **Given** `filesystem..filesystem` (and `fs-scan filesystem`), **when** `diff`
  runs, **then** it errors, **and** `cache.idx` dev/ino is unchanged — proving no
  scan ran at all, not merely that one was deduplicated.

### TC8 — Open ordering (NFR5, AC3)
- **Given** `diff filesystem snapshot:bogus`, **when** it runs, **then** it fails
  **and** `cache.idx` dev/ino + content are unchanged (the KD6 fix).
- **Given** `diff filesystem cache` and `diff filesystem cache+main` — **the pairs
  the A1 exception exists for** — **then** results match **hand-written expected
  added/modified sets**, confirming fs-scan still opens first and the cache side
  still observes post-refresh state.
- **Given** `diff filesystem .dcfh/cache.idx` (cwd at repo root), **then** the
  same hand-written sets hold **and** the test asserts the `os.SameFile`
  exception branch was taken — a type-only or path-string check passes this
  vacuously.
- **Given** a **fresh repo with no `cache.idx`**, **when** `diff filesystem
  .dcfh/cache.idx` runs, **then** it succeeds (a stat error keeps the given
  order; reordering would fail with ENOENT).
- **Given** `diff cache filesystem`, **then** results are unchanged (guards
  against a reorder that overreaches).

### TC9 — JSON envelope stability (FR5, FR6, AC2)
- **When** `status --json` runs, **then** the object has `repository`,
  `working_dir`, `index_info`, `summary.since` — the `StatusOutput` shape.
- **When** `diff --json` and `snapshot status --json` run, **then** each emits the
  `outputDiffJSON` shape with `left`/`right`.
- **Then** no field is added, removed, or renamed anywhere; assert the exact key
  sets, so an accidental addition fails.
- **Then** `clean_status` appears in **no** envelope (FR6).
- **When** `diff main..filesystem --json` and `diff main fs-scan --json` run,
  **then** the JSON is identical (alias-folded labels), and the same holds across
  `snapshot status --vs filesystem` / `--vs fs-scan` (shared boundary).

### TC10 — Virtual-ref rejection (FR1, AC1)
- **Given** `dcfhfind main filesystem`, **when** it runs, **then** it **errors
  naming the selector** — it must not silently search only `main` and exit 0.
- **Given** a `Fix` request with a virtual selector, **then** it errors rather
  than making a cwd-based confinement decision.
- **Given** `confineWriteDest("", root)`, **then** it rejects.
- **Given** a `Fix` request with `../backups/a..b.idx` and with a plain relative
  `.idx`, **then** the confinement error's `%q` path is **byte-identical** to the
  input (FR3, NFR4) — the guard against any later normalisation of
  `IndexRef.Path`.
- **Given** `dcfhfind main --name '*.go' --print`, **then** it still works
  (regression: the guard must not break real indices).

### TC11 — Exported surface preserved (FR7, AC2)
- **Given** `pkg/example_repo_test.go` and `pkg/doc.go`'s example, **when** the
  suite runs, **then** they compile and pass **unmodified**.
- **Given** the 28 `runStatus` callsites across 10 test files, **then** they
  compile unmodified against the forwarding test helper, and the helper routes
  through `DiffRefs` so pkg-level coverage of the production route is retained.

## Non-Functional Test Cases

### NFR1 — Performance
- No new benchmark. Assert via the existing single-load pin
  (`pkg/index_memo_test.go:143`) that `main.idx` is still loaded once per status
  run — ref parsing must add no I/O.

### NFR2 — Usability
- Every error path in TC2, TC3, TC7, TC10 asserts the message **names the
  offending input**, not just that an error occurred.

### NFR4 — Security
- `golangci-lint run ./...` → 0, gosec included. **No new `//nolint:gosec`** —
  the change adds no `Open`/`ReadFile`/`WriteFile` site, so a gosec hit is signal.
  The one modified open (`pkg/index.go:610`, now `O_NONBLOCK`) keeps its G304
  suppression with the reworded rationale (d- step 15a).
- Confirm the widened `--vs` is not newly reachable from the ssh audit-mode
  surface (`RemoteHandler` exposes only `ScanMetadata`/`HashFiles`).
- `parseRefArgs` carries its argv-only doc invariant.
- `govulncheck ./...` → 0.
- Exec-phase `cwf-security-reviewer-changeset` → recorded verdict.

### NFR5 — Reliability
- TC5, TC7, TC8, TC13, TC14 are the reliability suite.
- Pin `--hash-workers=abc` (the argv-validation surface). **Do not pin
  `--hash-workers=0`**: the swallowed override sends 0 workers into
  `newHashPool`, so a test asserting that behaviour could **hang CI rather than
  fail**. Not a regression either way; BACKLOG the propagation fix, noting the
  blast radius is now two commands.
- Pin config-vs-flag precedence: `applyViperDefaults` gates on
  `cmd.Flags().Changed("hash-workers")`, which a `DisableFlagParsing` command
  never sets, so `[performance] hash_workers` may silently beat an explicit
  `--hash-workers`. Pre-existing on `status`/`update`/`dupes`; `diff` newly
  inherits it. Pin and BACKLOG.

## Test Environment
- Go 1.25.0, Unix, 64-bit (repo constraints).
- Temp repositories via `t.TempDir()`; e2e binary via `buildDcfhBinary(t)`.
- No production data, no network. Every index written is under a temp dir.
- Race runs use the repo's `-gcflags=all=-d=checkptr=0` (zero-copy unsafe is
  incompatible with checkptr; this is the established project gate).

## Automation / CI
- All tests are `go test`; no new tooling.
- `.githooks/pre-commit` runs `golangci-lint --new` on staged Go, so lint gates
  each of the five step commits.
- Full gate before rollout: `make build`, `go test ./...`,
  `go test -race -gcflags=all=-d=checkptr=0 ./pkg/...`,
  `golangci-lint run ./...`, `govulncheck ./...`.

## Success Criteria for the Testing Phase
- [ ] TC1–TC15 implemented and passing.
- [ ] TC15 demonstrated failing on the baseline commit, in an isolated run, with
      the crash output recorded — and on a **v4** fixture, so the evidence is
      real.
- [ ] TC4 demonstrated failing on pre-change code, with output recorded.
- [ ] TC5 (cache refresh + hashing) passing under both spellings.
- [ ] Existing suite unmodified except the one special-case assertion.
- [ ] Coverage no lower than baseline.
- [ ] Full gate green; security review verdict recorded.
- [ ] AC1–AC5 from requirements each mapped to a passing test.

## Traceability
| AC | Test cases |
|---|---|
| AC1 | TC1, TC2, TC3, TC10 |
| AC2 | TC4, TC9, TC11, TC14 |
| AC3 | TC5, TC6, TC7, TC8 |
| AC4 | TC12, TC13 (surface + tree sourcing); docs verified in rollout, not by test |
| AC5 | NFR4 gates |
| AC6 | TC15 (runs first; gates everything else) |

## Decomposition Check
- [ ] **Time**: >1 week? No.
- [ ] **People**: >2? No.
- [x] **Complexity**: 3+ concerns? Yes — unchanged since requirements.
- [ ] **Risk**: needs isolation? No.
- [x] **Independence**: separable? Yes.

**2 of 5 — unchanged.** One task, five sequenced commits.

## Status
**Status**: Finished
**Next Action**: /cwf-implementation-exec 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
TC1–TC15 pass. The baseline worktree reproduced the SIGSEGV and the TC4 failures. Coverage went from 67.3% to 69.0% in pkg and from 23.2% to 32.6% in cmd/dcfh. SR1 was added after the security review.

## Lessons Learned
- Mutation-checking each fix confirmed that the tests are not vacuous. Removing the clone, the ordering or the guard makes the matching test fail.
- The baseline-worktree comparison needed a baseline-only test file, because the new tests use identifiers that do not exist on the baseline.
