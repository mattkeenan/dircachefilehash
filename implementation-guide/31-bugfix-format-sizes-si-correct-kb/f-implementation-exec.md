# Format sizes with SI-correct kB not KB - Implementation Execution
**Task**: 31 (bugfix)

## Task Reference
- **Task ID**: internal-31
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: bugfix/31-format-sizes-si-correct-kb
- **Template Version**: 2.1

## Goal
Execute the implementation following d-implementation-plan.md and e-testing-plan.md.

## Execution Checklist
- [x] Read d-implementation-plan.md and e-testing-plan.md thoroughly
- [x] Verify all prerequisites met
- [x] Execute implementation steps sequentially
- [x] Update "Actual Results" for each step
- [x] Document any deviations from plan
- [x] Update status to "Implemented" when complete

## Actual Results

### Step 2: Tests first (red)
- **Planned**: Add `kB` assertions (9400) + boundary probes (1024→kB,
  1048576→MB) for all three formatters; add `ParseHumanSize` decoupling pin.
- **Actual**: Added `pkg/human_size_test.go` (new: `TestFormatHumanSize_UsesLowercaseKilo`
  + `TestParseHumanSize_KilobyteSpellingsDecoupled`), `cmd/dcfh/common_test.go`
  (new, package main: `TestFormatFileSize_UsesLowercaseKilo`), and extended
  `pkg/snapshot_test.go` (`TestFormatSize_UsesLowercaseKilo`). Ran targeted
  tests: all three `kB` tests failed on `"9.2 KB"`/`"1.0 KB"` (red); the parse
  pin passed (confirming parse is decoupled, as predicted).
- **Deviations**: None.

### Step 3: Apply the fix (green)
- **Planned**: One-letter edit at three sites.
- **Actual**:
  - `pkg/human_size.go:84` — units table `"KB"` → `"kB"`
  - `cmd/dcfh/common.go:367` — `"KMGTPE"` → `"kMGTPE"`
  - `pkg/snapshot.go:609` — `"KMGTPE"` → `"kMGTPE"`
  - `go test ./pkg/... ./cmd/...` → all green.
- **Deviations**: None.

### Step 4: Sweep + generated-artefact verification
- **Planned**: grep test files for stale `KB`; lint clean.
- **Actual**:
  - Source sweep (`"KB"`/`KMGTPE`, production only): sole remaining hit is
    `pkg/human_size.go:46` `case "K", "KB":` in `ParseHumanSize` — correct,
    input is upper-cased before matching. No production formatter emits `KB`.
  - **Generated artefact** (gotcha #2): built the real binary; `dcfh snapshot
    create -vv` on a 60-file repo rendered `Copying main.idx (9.0 kB)` — live
    `formatSize` output confirms `kB`. Source-grep + rendered-output both checked.
  - `golangci-lint run ./...` → `0 issues` (gosec floor clean).
- **Deviations**: None.

### Step 5: Backlog follow-up
- **Planned**: BACKLOG chore to fold the three formatters into one.
- **Actual**: Deferred to rollout phase (h) per plan; not a no-op (divide-loop
  vs `bits.Len64` needs parity-check before collapsing). Recorded here as
  pending for the rollout/backlog step.

## Blockers Encountered
None.

## Deferral Check
- [x] All steps from d-implementation-plan.md executed
- [x] All success criteria from a-task-plan.md met (kB emitted; larger units
  and `B` unchanged; parse still accepts both spellings; tests pass)
- [ ] b-requirements-plan.md — N/A (bugfix workflow has no requirements step)
- [x] All design guidance in c-design-plan.md followed (all three formatters)
- [x] No planned work deferred without approval (consolidation was explicitly
  out of scope from the design phase; tracked as a follow-up chore)

## Status
**Status**: Finished
**Next Action**: /cwf-testing-exec
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
Plan-review subagents earned their keep: manual survey found two formatters;
the review surfaced a third byte-identical copy (`formatSize`) on the snapshot
path that would have been left inconsistent and re-reported. The gotcha-#2
generated-artefact check (`snapshot -vv`) confirmed the fix end-to-end, not
just at unit level.

## Security Review

**State**: no findings

I have the full changeset and the threat model. Let me review the actual code changes against the five threat categories.

The changeset is small: three one-character edits to display formatters (`KB` → `kB` / `KMGTPE` → `kMGTPE`), three new test files, and a set of CWF process markdown docs (task/design/implementation/testing plans, exec/testing/retrospective records).

Reviewing against the threat categories:

**(a) Bash injection / unsafe command construction** — No shell commands are constructed in any of the code changes. The formatter edits are pure Go string-table/`fmt.Sprintf` display changes with a fixed format string (`"%.1f %cB"`) and a constant prefix source. No interpolation of slugs, paths, or branch names into a shell. Nothing to flag.

**(b) Perl helpers consuming git/user output** — No Perl helpers are touched or added. Not applicable.

**(c) Prompt injection via user-supplied strings** — The changed Go code takes an `int64` and returns a display string; no untrusted strings flow into LLM context. The added markdown docs contain only author-written process prose (task descriptions, design notes) — static content, no `{arguments}` substitution surface or verbatim untrusted input being fed forward. Nothing to flag.

**(d) Unsafe environment-variable handling** — No env vars are read or handled anywhere in the diff. Not applicable.

**(e) Pattern-based risks (safe-here-but-risky-elsewhere)** — Worth a moment on the `fmt.Sprintf("%.1f %cB", ..., "kMGTPE"[exp])` pattern. The `%c` verb indexes a constant ASCII string by `exp`. This is safe because `exp` is bounded by the divide-loop, and the same bound existed before this change — the diff only swaps the leading letter `K`→`k`. No new out-of-bounds exposure, no user-controlled index, no format-string injection (the format literal is fixed; user data lands only through `%.1f`/`%c` value args). No finding.

Conclusion: display-only relabel plus tests and process docs. No injection surface, no secrets, no auth/authz logic, no env-var handling, no prompt-injection surface introduced. The diff is clean.

```cwf-review
state: no findings
summary: Display-only kB relabel plus tests and process docs; no injection, secrets, auth, env-var, or prompt-injection surface.
```
