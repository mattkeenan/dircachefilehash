# Unify status onto the generic diff engine - Implementation Plan
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Execute KD1–KD11 in dependency order, with tests written before each behavioural
change, keeping the suite green at every step.

> The design amendments previously recorded here (keyword-only ranges,
> corrected open-ordering, alias-only canonicalisation) are now folded into
> `c-design-plan.md` itself. This file no longer carries a separate amendment
> section.

## Patterns to Follow (surveyed before planning)
- **Selector cases**: `resolveOneSelector` (`pkg/filter_run.go:97`) is a flat
  `switch` — the alias is one extra case label.
- **Scope-marker command**: `statusCmd` (`cmd/dcfh/status.go:50-137`) is the
  template for `DisableFlagParsing` + `resolveScopes` + `finaliseRootFlags`;
  `dupes` (`cmd/dcfh/dupes.go`) is the template for combining that with
  **positionals** and for `Long`-delegating the grammar to `status --help`.
- **pkg diff tests**: `pkg/diff_test.go:49` — extend the existing equivalence
  pattern rather than inventing one.
- **CLI e2e**: `buildDcfhBinary(t)` (`cmd/dcfh/symlink_cli_test.go:442`) +
  `exec.Command`.
- **Errors**: `fmt.Errorf` with `%q` around the offending value.

## Files to Modify

### Primary — pkg
| File | Change | KD |
|---|---|---|
| `pkg/openref.go` | **`openFileRef` → `loadIndexShared`, closer → `noopCloser`**; `openRefSkiplist` core (no closer return); `OpenRef` invariant doc comment; `CanonicalName` beside the `RefType*` constants | KD12, KD10, KD1 |
| `pkg/index_loading.go` | memo key stays the literal path (no canonicalisation); pre-open stat is the *comparison* operand and an early non-regular reject; record the retention bound on the doc comment | KD12 |
| `pkg/index.go` | `O_NONBLOCK` open + fstat-based regular-file rejection; populate `idx.Stat` from that fstat at **both** return sites incl. the legacy transcode branch (`:697-710`); reword the G304 rationale (`:610`); correct the `refCount: 1` (`:659-663`) and "Stat is left zero" (`:603-608`) comments | KD12, Constraints |
| `pkg/index_value.go` | correct the stale "one-shot load via `openFileRef`" ownership comment (`:8-11`) | KD12 |
| `pkg/diff.go` | **`strings.Clone` pass at the success return** (slices + rebuilt `DeletedSizes`); double-fs-scan reject; open-order rule incl. the `os.SameFile` cache-file exception (stat error keeps given order); note the now-inert closers | KD12, KD6, KD7 |
| `pkg/comparison_sink.go` | invariant doc comment only — **no clones** (cloning moved to `Diff`'s return) | KD12 |
| `pkg/treeview.go` | note `sanitiseLabel` is not a copy; clamp negative sizes | KD12, KD10 |
| `pkg/repo.go` | `TreeOption` + `WithTreeRef(IndexRef)`; variadic `PostRunTree`; `StatusResult` deleted-sizes + gate | KD10 |
| `pkg/filter_run.go` | `filesystem` alias; **error** on empty-`Path` refs in `ResolveIndexSelectors` + delete the now-dead virtual-dedupe branch (40-44) | KD2 |
| `pkg/fix_run.go` | `confineWriteDest`: reject empty `dest` (defence-in-depth) | KD2 |
| `pkg/repo_local.go` | `Diff` → thin alias over `DiffRefs`; `VerboseEnter` + `CleanStatus` into `DiffRefs`; retire `DiffRequest.Paths` | KD5 |
| `pkg/status.go` | `runStatus` out of production | KD5 |

### Primary — cmd
| File | Change | KD |
|---|---|---|
| `cmd/dcfh/diff.go` | `parseRefArgs`; `DisableFlagParsing`+`ArbitraryArgs`; `resolveScopes` preamble; renderer keying; pass the right ref + title to the tree; `Use:` string | KD3, KD4, KD9, KD10 |
| `cmd/dcfh/common.go` | `launchInteractiveTree` carries the ref/title; `PostRunTree` callsite | KD10 |
| `pkg/repo_wire.go` | named enforcement point keeping the tree inert on the wire path (`wireRepo` embeds `repoCore`) | KD10 |
| `pkg/treeview_enrichment_test.go` | `PostRunTree` callsites (3) — **unchanged**, which the variadic form guarantees | KD10 |
| `cmd/dcfh/common.go` | **`runDiffLike`** (shared cmd helpers live here, not in a sibling command's file); `displayLabel`; stale comments at 274-275 and 336-337 | KD11, KD1 |
| `cmd/dcfh/status.go` | keep its positional rejection, then delegate to `runDiffLike` | KD11 |
| `cmd/dcfh/filters.go` | `cmdDiff` const; tree-group allow-list; fix the "status/update" comments (22-24, 59-61) | KD9 |
| `cmd/dcfh/scope_markers.go` | improve the shared residual-args message; reject root persistent flags in tail segments | KD9 |
| `cmd/dcfh/snapshot.go` | `--vs`: whitelist → **positive type allow-list**; canonicalise + sanitise labels; update usage string (441) and `Long` examples (362-364); drop the redundant `right == ""` fallback (394-396) | KD3, KD1 |

### Stale references to fix in the same commits
`pkg/scan_context.go:62-66`, `pkg/diff_test.go:46`, `pkg/repo.go:67,181`,
`pkg/doc.go:18,84`, and `cmd/dcfh/common.go:274-275` + `:336-337` (both describe
the ref-string special case that step 5.12 deletes).

## Fixed CLI Sequence (pin this order)

Every ordering constraint in steps 4–5 resolves to one sequence. Deviating from
it breaks a specific requirement, noted:

```
resolveScopes(args, cmd)          per-command registry view
  → positional check              status: reject any; diff: parseRefArgs/arity
  → finaliseRootFlags(cmd)        BEFORE any getOutputFormat() (today's diff
                                  error path calls it too early); also surfaces
                                  the --json/--output conflict error
  → findDcfhRepo / OpenRepo
  → runDiffLike(...)              renders report, THEN best-effort tree
```

There is **no tree gate** — KD10 removed the canonical-pair restriction, so
`interactiveTreeWanted` is the only tree predicate and is unchanged. Any
remaining "tree gate" wording elsewhere in this plan is stale; delete on sight.

`runDiffLike` must render the human report **before** attempting the tree, and a
`PostRunTree` error stays **non-fatal** — a sanitised stderr line, exit status
and stdout untouched. That is today's `status` behaviour, and KD10 makes tree
construction markedly more failure-prone (arbitrary index paths, snapshot
resolution, EISDIR).

### Tests
| File | Change |
|---|---|
| `pkg/status_helpers_test.go` (**new**) | `runStatus` verbatim (calls package-level `Diff`); named to match the package's `<subject>_test.go` convention |
| `cmd/dcfh/diff_args_test.go` (**new**) | `parseRefArgs` table tests |
| `cmd/dcfh/diff_scope_test.go` (**new**) | scope-marker surface, arity, help, tree across ref pairs |
| `cmd/dcfh/diff_equivalence_test.go` (**new**) | byte-equivalence (bare **and filtered**); JSON envelopes; cache-refresh invariant |
| `pkg/diff_test.go` | `CanonicalName()`; fs-scan×2 reject; open order incl. `diff filesystem cache`; `DiffRefs` verbose/`CleanStatus` fold |
| `pkg/filter_run_test.go` | alias; empty-`Path` rejection |
| `pkg/fix_run_test.go` | `confineWriteDest("")` unit |
| `pkg/index_memo_test.go` | Part 1 memo-liveness after the closer + non-regular-file rejection — these assert on **memo internals**, so they belong beside the existing `:95-98,124-127` shape, not in a new file |
| `pkg/lifetime_test.go` (**new**) | Part 2 only: pointer-provenance for `Added`/`Modified`/`Deleted` (`DeletedSizes` keys added by step 4.12e) + the subprocess outlives-`Close` test — a genuinely different subject from memo mechanics |
| `pkg/treeview_test.go` | tree from an arbitrary right ref; hostile-path label; negative-size clamp |

### Docs
`CLAUDE.md`, `docs/ARCHITECTURE.md` (78, 215), `CHANGELOG.md`, `BACKLOG.md`, and
help texts for `diff`, `status`, `snapshot status --vs`.

## Implementation Steps

### Step 0 — Fix the use-after-munmap (KD12) — **prerequisite, own commit**
A reproduced SIGSEGV in shipped code: `dcfh diff main <path>.idx` faults in
`renderDiffHuman` (exit 2). `openFileRef`'s closer `munmap`s on `Diff`'s return
while `StatusResult` holds zero-copy strings into the mapping.

**Approach (revised — see KD12).** Two parts, in this order. **Part 1** removes the
premature unmap by routing `openFileRef` through the read-only mmap memo, which is
what actually closes the crash. **Part 2** clones once at `Diff`'s return, which is
what lets an exported `DiffRefs` result outlive `MetaStore.Close`. Cloning at
capture sites — the earlier approach — is *not* done: it treats each escape instead
of the cause, and the enumeration drifts.

**Do not add a caller-side `DecRef` anywhere.** After Part 1 the memo holds the
single construction ref (`index.go:659-664`, `refCount: 1`, drained only by
`Close`). A caller `DecRef` drives it to zero and unmaps while
`ms.loadedIndices[key]` still serves that `*Index` to the next caller — a shared,
process-lifetime dangling mapping, worse than the bug being fixed.

**There is no release path, by design — record the bound.** The memo was built for
a fixed, small key set (main, cache, timestamped caches, snapshots); Part 1 opens
it to arbitrary user-supplied paths. Each retained set is a mapping, a `Refs` slice
and an fd. `loadedIndices` holds one set per path spelling; `orphanIndices` adds
one per stat change per path (`index_loading.go:51`); neither drains before
`Close` (`index.go:845`). The fd is the ceiling: exhaustion surfaces as `EMFILE`
process-wide, failing hash workers and the walker, not only index loads (use
c- KD12's text verbatim). Bounded by argv for the one-shot CLI, and acceptable only because
selectors never reach the wire (NFR4); a long-lived library consumer running many
`DiffRefs` over distinct index files now accumulates where `openFileRef`
previously released. Put this text in `loadIndexShared`'s doc comment (NFR5's
named location), next to the `DecRef` prohibition, because that is where a future
reader will go looking for the release path. Backlog the unbounded case in step
6.5.

**Part 1 — remove the premature unmap**

1. [ ] Test first, **memo-liveness, never a dereference**: drive `openFileRef`,
       run its returned closer, then assert `idx.File.RefCount() > 0`
       (`index.go:102`) **and** that `ms.loadedIndices[key]` is still the same
       `*Index`. Reuse the shape in `pkg/index_memo_test.go:95-98,124-127` rather
       than inventing one. Both are pointer/counter checks, so neither can fault.
2. [ ] **Pin the fixture to a v4 index** and assert the load took the mmap path
       (non-nil `File`, `!heapBacked`) before running the closer. A v2/v3 fixture
       is transcoded to a **heap** image (`index.go:697-705`) and `Cleanup` skips
       `munmap` when `heapBacked` (`:64`) — so on a legacy fixture the test
       passes on the baseline and the evidence is silently void. Name the fixture
       helper in the test; the version is load-bearing for the evidence.
3. [ ] Baseline evidence: run the end-to-end case (item 4) on the baseline commit
       and record the **full** crash output in `g-testing-exec.md` — capture it
       whole, since the fatal-error header precedes the goroutine dump and a
       tail-only capture reads as a clean run. **`-race` does not detect
       use-after-munmap** — it is not a data race; a clean `-race` run is not
       evidence.
4. [ ] Test end-to-end: `dcfh diff main <path>.idx` renders its full report and
       exits 0. **The fixture's contents must *differ* from `main`** — build it by
       copying `.dcfh/main.idx`, then modifying the tree and running `update`, or
       use a snapshot's `main.idx`. An identical copy yields an empty
       `Added`/`Modified`, so `renderDiffHuman` never dereferences an aliased
       string, the test passes on the baseline, and item 3 records a clean run as
       "the crash". Assert ≥1 added-or-modified entry in the rendered report so
       the test cannot go vacuous later. (`Deleted` comes from `main`, which was
       always memoised — the crash lives on the **right** ref's mapping.)
5. [ ] Implement: `openFileRef` calls `ms.loadIndexShared(ref.Path)` and returns
       `noopCloser`, matching `openSnapshotRef` (`openref.go:124-129`). Delete the
       `mmap := idx.File` capture and its closer, **and the comment at `:96-97`**
       explaining the `Refs`-GC rationale — the memo now retains `Refs` and the
       comment becomes false.
6. [ ] **No key canonicalisation** (KD12, dropped): the memo key stays the literal
       `ref.Path`, and `IndexRef.Path` is passed through unchanged. Two spellings
       of one file get two read-only mappings — accepted. Do not "fix" it by
       normalising `IndexRef.Path`: it feeds `filter_run.go:178`, `:192` and
       `confineWriteDest`'s `%q` error, which NFR4 forbids altering. Step 1.4b
       pins this.
7+8. [ ] Implement: **one mechanism for the regular-file guard and memo identity.**
       These were two items in an earlier draft and contradicted each other: item 7
       checked `Mode().IsRegular()` on the *pre-open* `os.Stat` while item 8 argued
       that same stat is not authoritative. Both cannot hold — a swap between check
       and open still lands `os.Open` on a FIFO **inside `loadedMu`**, the exact
       process-wide stall the guard exists to prevent — so the pre-open stat must
       not be the *only* guard. The **fd check in (b) is the guard**; (d)'s
       pre-open reject is a cheap early-out. (a)–(c) are in
       `loadIndexFromFileWithTracking`, (d) in `loadIndexShared`:
       a. `os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)` (`index.go:610`).
          `O_NONBLOCK` is a no-op on a regular file and makes a FIFO open *return*
          rather than block. No clear afterwards (the fd is only mmapped, never
          read) and no `O_CLOEXEC` (`os.OpenFile` sets it).
       b. `file.Stat()` (fstat on the fd, already performed at `:615`) → reject
          `!Mode().IsRegular()`. The decision now refers to the object actually
          mapped, and it replaces today's misleading `file too small: N bytes` for
          a directory or device. `file.Close()` before returning, as the early
          returns at `:617,622` do — a leaked fd per rejected ref spends the
          retention bound's ceiling. The error is a plain error, **never**
          `fs.ErrNotExist`: `LoadMainIndex` (`index_loading.go:67`) answers
          not-found with `createEmptyIndex`, which truncates the path. Use the
          same wording here and in (d), so tests need not know which check fired.
       c. Populate `idx.Stat` from that same fstat. **Both return sites** — the
          normal path *and* the legacy v2/v3 heap-transcode branch
          (`index.go:697-710`). Missing the transcode branch leaves every legacy
          index with a zero `Stat`, which compares unequal on every call →
          evict-and-reload loop, and `pkg/index_memo_test.go`'s orphan-count
          assertions start failing.
       d. **Keep the pre-open `os.Stat` in `loadIndexShared` as the *comparison*
          operand** (`index_loading.go:47`, "does this path still name the file we
          mapped?"). Only the *stored* value moves to the fd. Deleting the
          path-stat outright silently kills stat-mismatch invalidation and the memo
          serves a replaced file's mapping for the process lifetime. Also reject
          non-regular on that stat — free (it runs before `loadedMu`), and keeps
          devices from being opened at all outside a swap race.
       Rationale, stated accurately: this makes the cached entry **self-consistent**
       — the recorded `dev/ino/size/mtime` describes the mapping actually held,
       which is what the next call's hit/evict decision assumes. With the pre-open
       value stored, a stat-then-open swap records file A's identity against file
       B's mapping and then serves B's bytes under A's name. Real, but *not* a
       privilege boundary: the path comes from the same user's argv.
9. [ ] Verify: `dcfh diff main <differing>.idx` exits 0 and prints ≥1 entry; the
       item-1 test passes; `dcfh diff main <dir>`, `dcfh diff main <fifo>` and `dcfh diff main /dev/null` fail
       cleanly and promptly; `pkg/index_memo_test.go` still green (item 7+8c).
       Those CLI cases are caught by (d)'s early-out, so they never reach the
       guard. Also test (b) and the `O_NONBLOCK` open directly: call
       `loadIndexFromFileWithTracking` on a `syscall.Mkfifo` FIFO and assert a
       non-regular, non-`ErrNotExist` error within a short timeout, so a
       regression fails rather than hangs.

**Part 2 — make the result independent of the mapping**

> **What Part 2 is and isn't.** It does **not** fix the crash — Part 1 does, on its
> own. Part 2 fixes a **pre-existing** defect of the whole ref API: `DiffRefs` is
> exported, returns `*StatusResult`, and the memo-backed arms have *always* handed
> back strings aliasing the mapping, so `defer repo.Close(); return repo.DiffRefs(…)`
> has never been safe. This task neither introduced nor worsened it. It is fixed
> here because the task doubles the number of routes into the aliasing and because
> a one-line pass at the single escape point is cheap. Cost: one allocation per
> changed path, on `status`'s hot path.

10. [ ] Test: pointer-provenance. `unsafe.StringData(result.Added[i])` lies
        **outside every live mapping** — iterate `ms.loadedIndices` *and*
        `ms.orphanIndices`, not one `idx`. `Added`/`Modified` come from the right
        ref's mapping and `Deleted` from the left's, so asserting against a single
        index proves nothing about the other slices. Guard the empty-string case
        (`strings.Clone("")` has no meaningful data pointer) and keep the mappings
        reachable across the comparison so the arithmetic is not checkptr- or
        GC-sensitive. Pointer comparison only — never compare string values after a
        release, which either passes by luck (page still resident) or throws
        `unexpected fault address`, a fatal unrecoverable throw that takes down the
        whole test binary instead of producing a `FAIL` line.
10a. [ ] Test the property Part 2 actually exists for, which item 10 does not
        cover: run `DiffRefs`, then `Close`, then read every string and map key.
        Do it in a **re-exec'd subprocess** under an env guard, so a fault becomes
        a non-zero child exit and a normal `FAIL` line rather than killing the
        parent test binary. Item 10 proves non-aliasing at one instant; this pins
        the guarantee, and catches a future `StatusResult` string field added
        after the clone pass — where the completeness argument holds structurally
        today but has nothing guarding it tomorrow.
11. [ ] Implement: a `strings.Clone` pass immediately before `return sink.result`
        in `pkg/diff.go`. Provably complete rather than an enumeration:
        `newDiffComparisonSink` has one caller (`diff.go:36`) and `sink.result` is
        the only value escaping `Diff`. `Diff` returns `nil, err` on every error
        path (`:26,32,39`), so only the success return needs it. Use
        `strings.Clone` **by name** — there is no existing usage in `pkg/` or
        `cmd/`, and "normalise" invites a no-op re-assignment that compiles and
        proves nothing.
12. [ ] **Forward pointer only — no work in this step.** `StatusResult` has no
        `DeletedSizes` field yet (`pkg/status.go:30-38`); it arrives in step
        4.12e. **Step 4.12e owns the map rebuild and its provenance assertion**,
        so items 10/10a here cover the three slices only. Recorded here because
        the obligation is easy to lose between steps: a map key cannot be
        rewritten in place, so extending the slice pass will not cover it, and an
        aliased map key does not fault on insert — it corrupts silently at lookup.
13. [ ] Implement: record the invariant on the **producer** — `OpenRef`'s doc
        comment in `pkg/openref.go` is what a future caller reads. Phrase it
        against **one** edge, not two: *nothing derived from an `OpenRef` iterator
        may outlive the owning `MetaStore`'s `Close`, except values the engine has
        explicitly cloned (`Diff`'s return).* Every arm now returns `noopCloser`,
        so a "must not outlive the closer" clause sends readers hunting for a
        closer that does nothing. Name the `skiplistWrapper.DecRef` mirror hazard
        (`skiplist.go:307-315`) in the same comment: called on a memoised skiplist
        it unmaps underneath the memo, and it has no production callsite today,
        which is exactly why someone will assume it is safe.
14. [ ] Implement: mirror the invariant where it adds something item 13 doesn't.
        **`pkg/treeview.go`** — `sanitiseLabel` sanitises but does **not** copy
        (fast path returns the input verbatim, `treeview.go:281-284`); this is a
        genuine trap and the one mirror worth its space. **`pkg/diff.go`** — one
        line noting the two deferred closers are now inert but retained, since the
        closer stays in `OpenRef`'s exported signature. **`pkg/comparison_sink.go`**
        — the `scanWriteSink` note (comment only, **no clone**), recording the
        asymmetry it creates: `scanWriteSink.record` (`:64-77`) feeds
        `UpdateResult.Added/…/DeletedSizes` (`repo_local.go:314-317`) with
        un-cloned `RelativePath()` strings, safe only because main/cache are
        memo-backed. So a `DiffRefs` result may outlive `Close`; an `UpdateResult`
        may **not** — despite 4.12e deliberately mirroring the field name and JSON
        tag. Say so, or the mirrored naming implies a guarantee that isn't there.
15. [ ] Implement: correct **four** now-false ownership comments, all describing
        the caller-owns-a-`DecRef` contract that item 5 removes, or the stat
        ownership item 7+8 moves —
        `pkg/index_value.go:8-11` ("a one-shot load via `openFileRef`"),
        `pkg/index.go:659-663` ("direct callers like `openFileRef`"), and
        `pkg/index.go:603-608` ("Stat is left zero — the memo fills it from its
        own os.Stat after this call returns"), which item 7+8c directly falsifies.
        State `loadIndexFromFileWithTracking`'s contract as **memo-only**: its
        only other caller, `LoadIndexFileMmap`
        (`binary_entry_index_file_mmap.go:358-367`), is exported with zero in-tree
        callers. Leave that dead export alone — backlog it in step 6.5.
15a. [ ] Implement: reword the G304 suppression at `pkg/index.go:610`. **Not a
        consequence of step 0** — `openref.go:87` already passes `ref.Path`
        straight from argv today, so the current rationale is already stale; the
        task merely touches it. There is no confinement guard to cite
        (`resolveOneSelector`'s `RefTypeFile` fall-through is unconfined *by
        design*), so unlike `pkg/hash.go`'s guard-citing form the honest rationale
        is **provenance-based** and must state the wire-unreachability it depends
        on: `RemoteHandler` exposes only `ServerInfo`/`ScanMetadata`/`HashFiles`
        (`wire_handler.go:71,90,117`), none of which reach `OpenRef`. Step 5.15
        pins that claim — cross-reference it, so rationale and evidence cannot
        drift apart.
16. [ ] Verify: suite green; both provenance tests pass; `golangci-lint run ./...`
        clean (the G304 rationale is a gosec-gated edit).

### Step 1 — Vocabulary, canonical naming, guards (KD1, KD2)
1. [ ] Test: `filesystem` ≡ `fs-scan` via `ParseIndexRef`.
2. [ ] Test: `CanonicalName` — both fs-scan spellings → `fs-scan`; **everything
       else verbatim** (pin that snapshot tags are not resolved and paths are not
       cleaned).
       **Shape**: a small `func CanonicalName(sel string) string` adjacent to
       `resolveOneSelector`, **not** a method on `IndexRef`. `IndexRef` does not
       retain the selector that produced it, so a method would have to
       reconstruct selector spellings from `Type`/`Path`/`SnapshotID` — an inverse
       re-implementation of `resolveOneSelector` that would drift, and one that
       cannot satisfy "paths are not cleaned" without extra care. A string→string
       alias-folder is exactly what A3 narrowed the requirement to.
3. [ ] Test: `ResolveIndexSelectors` **errors** naming the selector on a virtual
       ref (not a silent drop — that would make `dcfhfind main filesystem` search
       only `main` and exit 0).
4. [ ] Test: `confineWriteDest("", root)` rejects (unit; unreachable via `Fix`
       once step 1.6 lands — defence-in-depth by design).
4b. [ ] Test (FR3, NFR4): `Fix` with a `..`-bearing selector
       (`../backups/a..b.idx`) **and** a plain relative `.idx`; assert the
       confinement error's `%q` path is byte-identical to the input. The only
       guard against a later "fix" that normalises `IndexRef.Path` (step 0.6).
5. [ ] Implement: alias case; `CanonicalName`. (`SanitiseLabel` is **already
       exported** at `pkg/treeview.go:124` and already used by
       `launchInteractiveTree` — reuse it, do not write one.)
6. [ ] Implement: empty-`Path` error in `ResolveIndexSelectors`; delete the dead
       virtual-dedupe branch and its comment.
7. [ ] Implement: `confineWriteDest` empty-`dest` guard.
8. [ ] Verify: suite green; `dcfhfind main --print` still works.

### Step 2 — Engine guards (KD6, KD7)
1. [ ] Test: fs-scan on both sides errors; `cache.idx` **dev/ino** unchanged
       (proves no scan ran, not merely that one was deduplicated).
2. [ ] Test: `diff filesystem snapshot:bogus` fails with `cache.idx` dev/ino +
       content unchanged.
3. [ ] Test — **the pairs the exception exists for**: `diff filesystem cache`,
       `diff filesystem cache+main`, **and `diff filesystem .dcfh/cache.idx`**
       (the by-path case a type-only test would miss), each against **hand-written
       expected added/modified sets**, not a post-change golden.
4. [ ] Test: `diff cache filesystem` unchanged.
4a. [ ] Test — **fresh repo, no `cache.idx` yet**: `diff filesystem
       .dcfh/cache.idx` succeeds (the scan creates `cache.idx` before the file side
       opens). Run with cwd at the repo root (`t.Chdir`), since the selector is
       relative. Pins the stat-error rule in step 2.6; reordering on error regresses
       this to ENOENT.
5. [ ] Implement: fs-scan×2 reject at the top of `Diff`, on resolved types.
6. [ ] Implement: open-order rule — reorder only when fs-scan is left AND the
       other side is not cache-derived **by type, or by file identity equal to the
       repo cache file**. Use **`os.SameFile` (dev/ino)**, not string or path
       comparison (why: c- KD6 "Basis corrected twice"). Stat only when the left
       is fs-scan and the right is `RefTypeFile`, so other pairs pay no syscalls.
       Run the check once, **before either side opens** (after the refresh
       `cache.idx` is a new inode). **If either stat fails, keep the given order**
       — today's behaviour; item 4a. **Preserve** (not add)
       the existing deferred-closer
       arrangement: `pkg/diff.go:28` already defers the first closer before the
       second `OpenRef`; the reorder must not lose it, even though after step 0
       both closers are inert.
7. [ ] Verify: suite green. Item 3's by-path case must actually take the exception
       branch — assert it directly rather than inferring it from the expected
       sets, since the pre-step-0 basis passed that test vacuously.

### Step 3 — CLI argument parsing (KD3, KD4)
1. [ ] Test (table-driven, no I/O): `main..filesystem`; `snapshot:base..main`;
       two-arg pair; two-arg **never** split even with `..`; `dcfh diff .. main`
       keeps `..` as a path ref; `a..b..c` → **error** (exactly-one-`..` rule);
       `main..`, `..main`, `..`, `""` → error naming input; single arg with no
       `..` → error; single arg containing `/` → error pointing at the two-arg
       form; **zero args → (`main`, `fs-scan`)**; 3+ → error.
2. [ ] Implement: `parseRefArgs(args []string) (left, right string, err error)` —
       pure and total. Doc comment records the argv-only invariant (`RefTypeFile`
       paths get no confinement on the read path; never call with wire-supplied
       refs).
3. [ ] Verify by hand: `dcfh diff main..filesystem`; bare `dcfh diff`.

### Step 4 — Scope-marker surface (KD9, KD10)
1. [ ] Test: `diff --name '*.go'`, `--print`/`--ignore` segments,
       `--no-ignore-file` narrow the report identically to the `status` forms.
       **Also assert the scan-side effect**, not just the report: for
       `diff main..filesystem --ignore --name '*.tmp'`, ignored files must not be
       hashed into `cache.idx` — `--ignore` is the one filter that also
       short-circuits the walker, and this is where step 4 meets the CLAUDE.md
       hashing invariant.
2. [ ] Test: refs **after** a marker fail with a message stating the
       precede-the-first-marker rule and rendering each residual ref with `%q`
       (cobra prints RunE errors to stderr unsanitised, so `%q` is what escapes
       control bytes).
3. [ ] Test: `--interactive-tree` works for **every** ref pair (KD10 replaces the
       earlier canonical-pair restriction). `diff snapshot:a snapshot:b
       --interactive-tree` renders `snapshot:b`'s entries and sizes, not the
       current main+cache universe. `status`'s tree is byte-identical to before.
4. [ ] Test: `status --json --interactive-tree` stays **silently inert**, as
       today. Nothing else pins that `status` keeps the old behaviour once it
       routes through the gated shared function — and that is exactly what this
       refactor can break.
5. [ ] Test: arity and scope-parse errors precede any repo open.
6. [ ] Test: a root persistent flag in a **tail** segment now errors rather than
       being silently discarded.
7. [ ] Test: `dcfh diff --help` renders the filter dialect and scope markers.
       (No canonical-pair restriction to document — KD10 removed it.)
8. [ ] Implement: `cmdDiff` const; tree-group allow-list; fix the stale registry
       comments.
9. [ ] Implement: **improve the shared residual-args message** rather than adding
       a typed error. The design proposed a typed error + `errors.As` to keep the
       existing string byte-identical, but no test pins that string (verified:
       zero hits in `cmd/dcfh/*_test.go`) and the message is poor for
       `status`/`update`/`dupes` today too. One better string —
       `unexpected positional args %q: positional arguments must precede the
       first --print/--ignore marker` — fixes all four commands and deletes the
       machinery. **This supersedes the design's typed-error mechanism.**
10. [ ] Implement: reject root persistent flags in tail segments (error if the
       tail FlagSet reports `Changed`). Promoted from BACKLOG into this step on
       security grounds: `--meta-dir` selects the repository that gets opened and
       **written** to, and `diff` is a scope-marker command with a `cache.idx`
       rename side effect — silently ignoring it means operating on a different
       repo than the user named. A few lines, and it closes the misdirection for
       `status`/`update`/`dupes` at the same time.
11. [ ] Implement: `diffCmd` → `DisableFlagParsing: true`, `Args: ArbitraryArgs`,
       `Use: "diff [left-ref] [right-ref]"`; `resolveScopes(args, cmdDiff)`
       preamble; `registerHelpFlags(diffCmd.Flags(), cmdDiff)` in `init()`;
       the whole RunE following the **Fixed CLI Sequence** above.
12. [ ] Implement the tree source (KD10) — **no gate; `interactiveTreeWanted` is
       unchanged** and still silently returns false under `--json`/non-TTY:
       a. Extract `openRefSkiplist(ctx, ms, sr, ref) (*skiplistWrapper, string,
          error)` from `OpenRef`'s arms, with `OpenRef` reducing to one
          `NewBinaryEntrySkiplistIterator` call. **Three returns, not four** — each
          arm supplies the iterator *name*, which the wrapper would otherwise
          re-derive in a second parallel dispatch, but **no closer**. After step 0
          every arm is memoised and returns `noopCloser`; a `DecRef`-returning core
          would drive the memo's construction ref to zero and unmap underneath it
          (see step 0's "Do not add a caller-side `DecRef`"). The `idx.Refs` drop
          is likewise gone — the memo owns the `*Index`. Carry the KD12 invariant
          on its doc comment.
       a2. No clone at `BuildTree`'s `treeEntry` boundary. The tree reads from a
          memoised skiplist whose mapping lives until `Close`, and its `ChangeSet`
          strings are already cloned at `Diff`'s return. Add the doc comment
          instead: `sanitiseLabel` is **not** a copy, so clean labels, `dirs` keys,
          `seenDeleted` keys and `strings.Split` components alias the mapping —
          which is safe *because* of the memo, and would stop being safe if any
          arm ever stopped being memoised. `Size: e.FileSize` is a value copy.
       b. **Extend `PostRunTree` variadically, not by changing its parameter
          type**: `PostRunTree(ctx, cs ChangeSet, opts ...TreeOption)` with
          `WithTreeRef(ref IndexRef)`. An earlier draft proposed
          `PostRunTree(ctx, TreeRequest)` and claimed "empty `Ref` keeps external
          implementers compiling" — **that is false**: changing the parameter
          type breaks every external implementer *and* caller at compile time
          regardless of the zero value, and in-tree it forces edits to
          `cmd/dcfh/common.go:43` and three sites in
          `pkg/treeview_enrichment_test.go` (`:240,:260,:296`), contradicting the
          validation criterion "no existing test modified". The variadic form
          leaves all four callsites untouched.
          The option carries a **resolved `IndexRef`**, not a selector string.
          A string would make `repoCore.PostRunTree` run `ParseIndexRef` a *third*
          time, after the diff has completed — and `resolveOneSelector` is not pure
          for `scan`/`all`: it globs `metaDir/scan-*.idx` (`filter_run.go:78-95`)
          over transient files `finaliseStatusCache` may have removed in the
          interim, so the same selector can resolve differently before and after
          the run. `IndexRef` is an exported struct of exported fields, so it
          crosses `Repo` as cleanly as a string, matches
          `Diff(… leftRef, rightRef IndexRef …)` (`diff.go:23`), lets 12c's
          `RefTypeFsScan → RefTypeCacheMain` mapping act on a resolved type rather
          than a re-parsed string, and carries the same `Path` the diff used, so
          the tree open hits the **same memo entry** while the file is unchanged
          (otherwise design residual 7a(a): tree from a newer revision). `DiffRefs` remains
          the single *selector-parsing* error surface — `cmd` passes on the ref it
          already resolved rather than parsing a second one.
          Carry the argv-provenance invariant on the exported option too: the ref's
          `Path` originates from `resolveOneSelector`'s unconfined `RefTypeFile`
          fall-through, exactly as `DiffRefsRequest.Left/Right` does.
       c. In `repoCore.PostRunTree`, map `RefTypeFsScan` → `RefTypeCacheMain`,
          **and add a structural backstop**: pass `sr = nil` and an explicit
          `if ref.Type == RefTypeFsScan { return error }` *after* the mapping.
          Two lines that convert a bypassed mapping — which would run a second
          full walk plus a `cache.idx` rename inside a method documented as "an
          mmap read, not a filesystem walk" — from a silent double-scan into a
          test failure.
          Post-refresh that **is** the materialised fs-scan state, so
          exactly-once is structural, no skiplist crosses the interface, and
          `Diff`'s signature stays unchanged. This is what makes the method's
          "an mmap read, not a filesystem walk" doc comment stay true.
       d. No closer to hold — `openRefSkiplist` returns none and every arm is
          memoised, so the tree's labels stay valid for the whole TUI session.
          The one ordering constraint is against `Close`: `runDiffLike` must launch
          the tree **before** `repo.Close()`, as `cmd/dcfh/status.go:82,131` does
          today. Pin it in step 5, not here.
       e. Populate `StatusResult`'s per-path deleted sizes mirroring
          `UpdateResult.DeletedSizes` exactly — same name, `map[string]int64`,
          `json:"deleted_sizes,omitempty"`. **Ungated, lazily allocated** in
          `recordDeleted`. An earlier draft proposed a `CollectChanges`-style
          gate, but there is no route from `DiffRefsRequest` to
          `newDiffComparisonSink` — `DiffRefs` calls the exported
          `Diff(ctx, ms, sr, left, right, filter)` — so gating would change
          `Diff`'s signature, contradicting 12c and making step 5.8's "move
          `runStatus` **verbatim**" impossible. The gate buys little anyway: the
          map's cardinality equals `result.Deleted`, which is allocated
          unconditionally today. No envelope leak — both JSON envelopes are
          hand-built (`outputDiffJSON` map, `StatusOutput` struct), so step 5.3's
          exact-key-set assertion still holds.
          **Extend step 0's return-boundary pass to rebuild this map**: a map key
          cannot be rewritten in place, so the slice-only pass leaves these keys
          aliased. Rebuild with `strings.Clone`d keys and extend the item-10
          provenance assertion to cover them. An aliased map key corrupts silently
          at lookup rather than faulting at insert.
       e2. Add the `diff filesystem main --interactive-tree` case: right = `main`,
          so on-disk-only files land in `cs.Deleted` and render as **Deleted** in
          the viewer. `renderDiffHuman` avoids the confusion by labelling its
          section "Missing on `<right>`"; the tree has no equivalent, so pass a
          title of `displayLabel(left) + " -> " + displayLabel(right)` for `diff`
          while `status` keeps the literal `"status"` (byte-identity, step 4.3).
       e3. Record what actually survives of the "double-open". **The old note here
          was stale and dangerous**: it said `RefTypeFile`/`RefTypeScan` "re-enter
          `loadIndexFromFileWithTracking` (not memoised)", so the file is "mmapped
          and parsed once for the diff and again for the tree". After step 0 those
          arms **are** memoised and 12b depends on it, so the second open hits the
          same memo entry — no second mmap, no re-parse. Left as written, an
          implementer could "restore" a non-memoised load in the tree path and
          reintroduce the use-after-munmap exactly where the TUI holds ref-derived
          labels for a whole session — faulting *after* entering the alternate
          screen and stranding the terminal in raw mode.
          What remains: a stat mismatch between the two opens evicts and remaps
          (one retained orphan), and a snapshot **tag** may re-resolve to a newer
          snapshot. Cosmetic; record rather than fix.
       f. Keep `--interactive-tree` inert on the wire path via a named
          enforcement point — `wireRepo` embeds `repoCore`, so a sentence is not
          enough.
       g. Clamp negative `FileSize` to zero at `leafStats` **and saturate in
          `aggregate`** (`treeview.go:226-245` does plain `+=` on
          `Bytes`/`AddedBytes`/`ModifiedBytes`/`DeletedBytes`, so a handful of
          near-`MaxInt64` entries overflows every ancestor to a negative total).
          Clamping the leaf alone resolves half the hazard it names. Consequence
          is cosmetic either way, but pick the resolution rather than leaving
          "must tolerate" to the implementer.
13. [ ] Implement: `Long` **delegates** the grammar to `status --help` (as `dupes`
       does) — no third copy.

### Step 5 — Route convergence + shared CLI route (KD5, KD11)
1. [ ] Test first, and **prove it fails on current code**: byte-equivalence across
       `status`, `diff main fs-scan`, `diff main filesystem`,
       `diff main..filesystem`, and bare `diff` — human stdout, **bare and under
       a filter**.
2. [ ] Test — **the repo's most-regressed invariant** (CLAUDE.md: "STATUS COMMAND
       HASHES FILES"): `status` on a dirty tree changes `cache.idx`'s inode **and**
       the new entries carry non-empty hashes; same via `diff main..filesystem`.
3. [ ] Test: `status --json` → `StatusOutput`; `diff --json` and
       `snapshot status --json` → the diff envelope. Assert **exact key sets** so
       an accidental addition fails. `clean_status` in **no** envelope.
4. [ ] Test: canonical + sanitised labels — `diff main..filesystem --json` ≡
       `diff main fs-scan --json`; `snapshot status --vs filesystem` ≡
       `--vs fs-scan`.
5. [ ] Test: `--vs typo` fails with a **vocabulary** error enumerating the
       accepted set, not an open-time I/O error. Also pin `--vs scan`, `--vs all`,
       and `--vs scan` with zero scan files — today those yield
       `selector %q resolved to N refs (expected exactly 1)`, a poor message on a
       `--vs` flag; the allow-list must give a better one.
6. [ ] Test: `dcfh status somefile.idx` **still errors** with "status accepts no
       positional arguments" — the guard that step 5.11 must not lose.
7. [ ] Test: `dcfh diff .. main` — `..` becomes `RefTypeFile{Path: ".."}` and
       `OpenRef` tries to open a directory. Assert the failure **names the ref**
       comprehensibly rather than surfacing a raw EISDIR/short-read/mmap error.
       This is the one user-reachable path where the
       everything-unrecognised-is-a-file fall-through is visible.
8. [ ] **Renumber this step's items before execution** — the list currently has
       duplicate numbers (two 6s, 8s, 9s, 10s, 14s), which makes the "step 5.11"
       cross-references in this file ambiguous and the checklist unusable for
       tracking during exec.
9. [ ] Test: **override isolation** — two `Diff` calls on the same `Repo` handle
       with different `Options` must not cross-contaminate. `runStatus` applied
       overrides to a throwaway `ScanRun`; `DiffRefs` calls
       `applyConfigOverrides`, which **persistently mutates**
       `r.symlinkMode`/`r.hashWorkers` on the handle. Forwarding `Diff` therefore
       leaks `--symlinks`/`--hash-workers` from one call into every subsequent
       `Apply`/`Groups` on that handle. Irrelevant for the one-shot CLI, real for
       library callers. Pin it, and BACKLOG the fix if the leak is confirmed.
6. [ ] Test: **`DiffRefs` directly** for the verbose/`CleanStatus` fold — the
       `runStatus` test helper keeps its own copies, so all 28 callsites would
       still pass if `DiffRefs` lost either.
9. [ ] Test: pin `--hash-workers=abc` (argv-validation surface only). **Do not
       pin `--hash-workers=0`** — the swallowed override sends 0 workers into
       `newHashPool`, so a test asserting that behaviour may **hang CI rather
       than fail**. Assert the `=abc` error text; BACKLOG the propagation fix,
       noting its blast radius is now two commands.
10. [ ] Test: config-vs-flag precedence. `applyViperDefaults` gates on
       `cmd.Flags().Changed("hash-workers")`, but on a `DisableFlagParsing`
       command the value is parsed by the segment-zero FlagSet, which never marks
       cobra's flag changed — so `[performance] hash_workers` may silently beat an
       explicit `--hash-workers`. Pre-existing on `status`/`update`/`dupes`;
       `diff` newly inherits it by adopting `DisableFlagParsing`. Pin and BACKLOG.
8. [ ] Move `runStatus` **verbatim** into `pkg/status_helpers_test.go`
       (calling package-level `Diff` — it cannot forward to `DiffRefs`, which is a
       `repoCore` method needing a repo handle). Confirm all 28 callsites compile
       untouched.
9b. [ ] Note as a behaviour change: `VerboseEnter` uses `runtime.Caller(1)`, so
       moving it into `DiffRefs` changes the `-vvv` trace text from `runStatus`
       to `DiffRefs` **and** makes it fire for every `DiffRefs` caller
       (`snapshot status --vs`, library callers). It goes to stderr, so step
       5.1's stdout byte-equivalence will not catch it.
9c. [ ] Pull "sanitise entry paths in **both** renderers" out of BACKLOG into this
       step. Step 0 makes `dcfh diff main <path>.idx` actually reach
       `renderDiffHuman` with paths from an arbitrary index, and those print
       verbatim (`common.go:288,295,302` and `:237,247,257`) — a crafted ESC/CSI
       path is drawn raw. After this task the *tree* view of an arbitrary ref
       would be sanitised while the *default human* view of the same ref is not.
       `SanitiseLabel` keeps `/` (printable per `safeRune`), so it applies to a
       whole path with no shape change. Both renderers must change together or
       FR5's byte-identity breaks. JSON is already safe.
9d. [ ] Implement: `VerboseEnter` + `CleanStatus` into `DiffRefs`, **replicating the
       existing gate verbatim** (`strconv.Atoi` on `flags["v"]`, `level > 0`), no
       canonical-pair condition. Do **not** add override application — `DiffRefs`
       already calls `applyConfigOverrides` before `scanRun()`. Note the field is
       repo-scoped, not pair-scoped, in its doc comment.
10. [ ] Implement: `repoCore.Diff` → thin forward to `DiffRefs`; retire
       `DiffRequest.Paths` (drop the field or BACKLOG, not a stale comment).
11. [ ] Implement: `runDiffLike` in **`cmd/dcfh/common.go`** (where every shared
       cmd helper already lives — putting it in `diff.go` would make `status.go`
       import a sibling command's file).

       **Signature — the three-parameter form is wrong.** It carries neither the
       filters nor the tree toggle nor `repoRoot`, so only a fragment would be
       shared and KD11's "byte-identity is structural" would not follow. Take a
       **request struct** (matching the repo's `DiffRefsRequest` convention):
       `left`, `right`, `prints`, `ignores`, `noIgnoreFile`, `filter`,
       `treeWanted`, `envelope`, `repoRoot`.

       **`resolveScopes` stays in each RunE** — the two commands need different
       registry views (`cmdStatus` vs `cmdDiff`) and have different positional
       rules — and each does its **own** arity check before delegating.

       **Lifetime constraint the extraction must preserve**: the interactive tree
       launches **before** `repo.Close()`. Today that holds by accident of call
       ordering — `cmd/dcfh/status.go:82` defers `repo.Close()` and `:131` launches
       the tree before returning — and `runDiffLike` is the one place that could
       invert it. Step 0's invariant is stated against `Close`, and KD10 makes the
       TUI hold ref-derived labels for a whole session, so inverting this would
       fault *after* entering the alternate screen and strand the terminal in raw
       mode. Write it as a constraint in the doc comment, not an accident.

       ⚠️ **`status` MUST keep its `len(positionals) > 0` rejection**
       (`status.go:63-65`) and pass a fixed canonical pair. If it forwarded
       positionals to `parseRefArgs`, `dcfh status ../../elsewhere/main.idx main`
       would silently become a two-ref diff: `resolveOneSelector` falls through to
       `RefTypeFile` with **no confinement** and `openFileRef` mmaps it. That
       would hand `status` an arbitrary-path index-read surface it does not have
       today, by accident, in a refactor.

       Carry step 3.2's argv-only invariant onto `runDiffLike`'s doc comment too —
       it is now the reusable route, so it is the function a future caller grabs:
       *safe because `left`/`right` originate in `os.Args`; audit any caller
       sourcing them from config, a request struct, or the wire.*
12. [ ] Implement: renderer keyed on parsed refs; **delete** the
       `left == "main" && right == "fs-scan"` test; CLI `ParseIndexRef` failure is
       swallowed with a fallback to the generic renderer (`DiffRefs` stays the
       single error surface).
13. [ ] Implement: one unexported `displayLabel(sel string) string` in `common.go`
       (`SanitiseLabel(CanonicalName(sel))`), called from both `diff.go` and
       `snapshot.go` — rather than repeating the composition at each site.
14. [ ] Implement: `--vs` as a **positive type allow-list** —
       `{main, cache, cache+main, fs-scan, snapshot}` — not "reject
       `RefTypeFile`". Rejecting only `RefTypeFile` misses the `scan-` branch:
       `resolveOneSelector` builds `RefTypeScan` via `filepath.Join(metaDir, sel)`,
       and `Join` **cleans** `..`, so `--vs 'scan-x/../../../tmp/scan-y.idx'`
       survives the prefix/suffix re-check and yields a ref pointing **outside**
       `MetaDir` — through a gate whose stated intent is "vocabulary only".
       Low impact (argv-scoped, same user), but the guard must match its intent.
       The rejection message MUST enumerate the accepted vocabulary; it is now the
       entire user-facing surface, since `ParseIndexRef` never rejects an unknown
       word on its own.
14. [ ] Verify: `pkg/example_repo_test.go` passes **unmodified**;
       `applyOverridesToScanRun` still has its `update.go`/`dupes.go` callers.
15. [ ] Verify: wire op set unchanged (`ServerInfo`/`ScanMetadata`/`HashFiles`) —
       no selector string reaches the remote surface.

### Step 6 — Documentation (FR10)
1. [ ] `CLAUDE.md`: full `diff` vocabulary; `status` ≡ `diff main..filesystem`;
       `..` ranges are a **CLI-only** concept (not `dcfhfind`/`--vs`/wire).
2. [ ] `docs/ARCHITECTURE.md:78,215`; fix the stale `dc.Status` reference.
3. [ ] Help texts: `diff` (forms, keyword-only range limit, two-arg escape hatch,
       delegated grammar), `status`, `snapshot status --vs`.
4. [ ] `CHANGELOG.md` — the **six** known behaviour changes from the design's
       Known Behaviour Changes list.
5. [ ] `BACKLOG.md`: tree from an arbitrary right ref; propagate
       `applyConfigOverrides` error (blast radius now two commands); sanitise
       entry paths in **both** renderers together; config-vs-flag precedence under
       `DisableFlagParsing`; override-isolation leak on a reused `Repo` handle (if
       step 5.8 confirms it); deprecate `DiffRequest` in favour of
       `DiffRefsRequest` (recording that `repoCore.Diff` is now
       advertised-surface-only). *`parseTailSegment` rejecting root persistent
       flags moved out of BACKLOG into step 4.10.*
       **Four deferred decisions from step 0 that must be filed, not forgotten**:
       (a) unbounded memo/fd retention over an arbitrary key space for long-lived
       library consumers (the `MADV_COLD` lever is already filed, `BACKLOG.md`,
       Low); (b) `OpenRef`'s closer return value is now
       advertised-surface-only — every arm returns `noopCloser`; (c)
       `LoadIndexFileMmap` (`binary_entry_index_file_mmap.go:358-367`) is exported
       with zero in-tree callers, made visible by this task rather than created by
       it; (d) a SIGBUS from an in-place-truncated `.idx` under
       `--interactive-tree` leaves the terminal raw (design 7a(b), accepted);
       candidate remedy to evaluate: `debug.SetPanicOnFault` on the goroutine(s)
       that dereference mapped entries during the session, so `Fini` runs. Each is a reasonable deferral; none is currently recorded anywhere.
       Also file `resolveOneSelector`'s `RefTypeScan` containment gap: the
       `filepath.Join(metaDir, sel)` cleans `..`, so the base-name re-check passes
       for a path outside `MetaDir` (`filter_run.go:128-141`). Argv-scoped, so low
       impact — but step 0 makes `RefTypeScan` a memoised arbitrary-path open and
       the resolved type now crosses `Repo` via `WithTreeRef`. One condition
       (`filepath.Dir(joined) != metaDir`) fixes `dcfhfind` and `--vs` together;
       alternatively record explicitly that `RefTypeScan` carries no containment
       guarantee.
6. [ ] Decide and record `CleanStatus`'s status. It reaches **no** CLI envelope
       and, after step 5.8, its production path exists solely for `DiffRefs`,
       which nothing renders. Either keep it as advertised library surface
       (`StatusResult` is exported with a `clean_status` tag and `pkg/doc.go`
       advertises the API) or drop it — but state the verdict rather than
       treating it as a behavioural invariant it isn't at the CLI.

## Test Coverage Summary
- **Unit**: `parseRefArgs` (~12 cases); `CanonicalName()`; alias; empty-`Path`
  rejection; `confineWriteDest("")`.
- **Integration (pkg)**: fs-scan×2 reject; no-cache-write-on-failure; open order
  incl. the by-path cache case; `DiffRefs` verbose/`CleanStatus` fold.
- **E2E (cmd)**: five-spelling byte-equivalence bare **and filtered**; cache
  refresh + hashing; scope-marker surface; tree across ref pairs; JSON envelopes
  and labels; `--vs` message quality; `--hash-workers` edge pin; `--help`;
  `diff main <copy>.idx` exits 0 (the crash case); non-regular ref rejected.
- **Lifetime (KD12)**: memo-liveness after the closer (Part 1); pointer-provenance
  for the three slices **and `DeletedSizes` keys** (Part 2). Both pinned to a v4
  fixture. `-race` is **not** evidence for either.
- **Regression**: existing suite unmodified (FR9); `example_repo_test.go`
  unmodified (FR7); `status`/`update`/`dupes` tail-segment messages unchanged.

## Validation Criteria
- [ ] `make build` clean.
- [ ] `go test ./...` green — no existing test modified except one asserting the
      removed special case.
- [ ] `go test -race -gcflags=all=-d=checkptr=0 ./pkg/...` green.
- [ ] `golangci-lint run ./...` → 0 (watch `cyclop` on `parseRefArgs`,
      `resolveOneSelector`, and the new `runDiffLike`). **No new
      `//nolint:gosec`** — the change adds no `Open`/`ReadFile`/`WriteFile` site.
      The existing G304 suppression at `pkg/index.go:610` is **re-worded and its
      open modified** (`O_NONBLOCK`), not added; the `//nolint` moves with the
      call. That open is already reachable with arbitrary user paths on `main`, so
      the reword corrects a pre-existing stale rationale rather than covering
      something step 0 introduces.
- [ ] `govulncheck ./...` → 0.
- [ ] Manual: five spellings identical; `diff snapshot:base..main`;
      `snapshot status --vs filesystem`; `dcfhfind main --name '*.go' --print`;
      `diff --print --name '*.go' --ignore --name '*_test.go' main..filesystem`
      (refs in segment zero).
- [ ] AC1–AC5 demonstrably met.

## Rollback
Seven sequenced commits (0–6). Step 0 is the crash fix and should **never** be
reverted — it is a standalone bug fix that the rest builds on. Steps 4 and 5
carry the feature blast radius; reverting step 5 alone restores the previous
route while keeping the alias, range parsing, engine guards, and flag surface.
If KD10 (tree sourcing) proves oversized during execution, it is the clean cut:
split it into a subtask, keeping step 0 and everything else.

## Decomposition Check
- [ ] **Time**: >1 week? No — ~2 days.
- [ ] **People**: >2? No.
- [x] **Complexity**: 3+ concerns? Yes.
- [x] **Risk**: needs isolation? **Yes** — KD12 is a live memory-safety defect,
      KD10 widens an exported `Repo` method (additively). Both isolated within the
      task: KD12 is step 0 with its own commit and a deterministic
      fails-on-baseline test.
- [x] **Independence**: separable? Yes.

**3 of 5 — above threshold.** User decision this session: proceed as one task.
Seven sequenced commits (0–6). KD10 is the recorded split point if it slips.

## Status
**Status**: Finished
**Next Action**: /cwf-testing-plan 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Actual Results
Steps 0–6 landed in order, one commit per step. Deviations are recorded in f-:
- `runDiffLike` landed in step 4.
- A second existing test was rewritten.
- The wire enforcement point is structural.
- The CHANGELOG was deferred to rollout.

## Lessons Learned
- Implementation review overturned a design premise that had survived design
  review: the claim about which cache state `diff cache filesystem` observes was
  backwards, and the design's own regression test would have passed while the
  actually-affected pair went untested. "Open order doesn't affect results" is
  only true when every open is lazy — this one is eager.
- The FR8 amendment (adding the flag surface to `diff`) turned out to be pure CLI
  wiring: `DiffRefsRequest` already carried `Prints`/`Ignores`/`NoIgnoreFile` and
  `DiffRefs` already called `configureFilters`. Checking that before planning
  turned an apparent feature into a registry entry plus a RunE preamble — and
  surfaced KD11, which makes the byte-identity guarantee structural.
