<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: design   Task: 42
     Window start: 80a61ee67527a521dba1fa79d6137520a6f7858f   Run key: 80a61ee67527-1798104009
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; as improvements-1. The two tests in `pkg/fix_entry_workflow.go` stay (Simple)
- misalignment-2: applied — minor; the UID is corrected (Correct)
- misalignment-3: applied — minor; both architecture lines and both sink comments are listed (Correct)

I reviewed the design against the alignment set and the current update, status, sink, wire and format code. This was by reading and searching only; nothing was run.

**Alignment set:** `dropped: 0`, `defects: 1`. The defect is the truncated `applies-when` of `.cwf/docs/abstractions/central-template-pool.md`. The plan touches no template, so the result is unaffected. The entry that applies is `.cwf/docs/conventions/standing-requirements.md`, and the plan follows it.

**Earlier reports:** both markers name my lens. The three requirements findings are answered in b-. Of last round's three design findings, two are applied in the current text. The third, `shouldIndex`, is in the backlog under a UID that exists. I do not raise them again.

**Sources:** 8 of 19 cited histories were supplied. I did not read those files; I read current source instead, and no finding depends on history.

**What aligns with existing code:**
- D2 matches `refreshFsScanCache` (`pkg/status.go`): `mainIterator` on the left, the cache as `hashLookup`.
- Setting the paths as a sink field leaves the other callers of `newScanWriteSink` alone (`pkg/pipeline_status.go` and one test).
- `hasPathPrefix` means "at or below".
- D4 now names `normaliseDupePaths` and `ParseRepoURI`, and gives sound reasons for staying separate.
- D5 sits at the one point that both remote kinds share, and reuses `BESizeFromPathLen`.

## Findings

1. **The entry-size constant is planned for `pkg/index.go`, but the format package owns this limit**

   Location: "Not named in a-", the `pkg/index.go` item; D5, "Fit".

   The plan turns the loader's 4096 into a constant in `pkg/index.go`. The same limit is also a bare literal in:
   - `pkg/format/entry.go:88` and `:163`
   - `pkg/format/codec.go:82`
   - `pkg/format/transcode.go:66`
   - `pkg/recovery.go:218`

   `pkg/format` cannot use a constant from `pkg`, because `pkg` imports `pkg/format`. So a constant in `pkg/index.go` can never become the single definition. The project's pattern is the reverse: `HeaderSize` and `ChecksumSize` are defined in `pkg/format` and re-exported in `pkg/constants.go`, and `BESizeFromPathLen` lives in `pkg/format` too.

   What to do: define the maximum in `pkg/format` beside `BESizeFromPathLen`, and use it in `validateEntryChaining` and D5. Replacing the other literals listed above is a mechanical change with the same value. Do it here, or leave it to the backlog entry on long paths. `pkg/fix_entry_workflow.go:324` and `:342` use `< 4096`, not `<=`, so they are not a plain substitution.

   Grade: Simple, minor

2. **The backlog UID for long local paths is mistyped**

   Location: D5, "Fit", last sentence.

   The plan cites `h8dKO4dp-oUROShDLHEeww`. The entry at `BACKLOG.md:750`, "A very long file path makes main.idx unloadable", is `h8dKO4dp-oUROShDLHEEww`, with a capital E before `ww`. A search for the plan's UID finds nothing in the backlog, so the deferral looks unrecorded. The other backlog UIDs in the plan do resolve.

   What to do: correct the UID.

   Grade: Correct, minor

3. **Two more places state the merged rule, next to lines the plan already changes**

   Location: "Not named in a-", the last item; "Existing code", the `pkg/comparison_sink.go` item.

   - The plan changes "the line on what `update` writes" in `docs/architecture-v0.7.md`, which is line 1011. Line 1012 repeats the rule as the "Key principle": main includes cache entries, after merging. Changing only line 1011 leaves the two lines contradicting each other.
   - In `pkg/comparison_sink.go`, the comment on `hashLookup` (lines 32-35) says to pass nil for the canonical case, which D2 reverses. The policy comment (lines 14-16) says canonical writes "every on-disk entry", which D3's outside column makes untrue.

   What to do: say "lines" for the architecture document and include line 1012. Add the two comments to the `comparison_sink.go` item, as the plan already does for the `overlayCache` comment.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 3
summary: the maximum index-entry size would become a constant in the main package although the format package owns that limit and cannot import it from there; the backlog reference for over-long local paths has a mistyped UID that matches no entry; one more architecture line and two sink comments would still describe update as merging the cache or taking no hash lookup
```