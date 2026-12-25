<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation-exec   Task: 47
     Window start: a7fc71090c3ce68f90d120ef9ff204d5db04aebe   Run key: a7fc71090c3c-1798208045
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; one opening paragraph, and the invitation to add findings is deleted (Simple)
- step-back: no — a leftover of the same subject, now settled for the whole file; reversal: none

I read the whole changeset and the previous round's improvements report. I then read the current `CLAUDE.md` (from line 50), `docs/ARCHITECTURE.md`, `docs/ARCHITECTURE-IMPROVEMENTS.md` and both `cmd/*/DESIGN.md` files, plus the relevant parts of `README.md`, `BACKLOG.md` and `pkg/fix_promote.go`.

The diff is documentation only. It adds no code or helper.

**Fixes from the previous round**
- `CLAUDE.md` now lists the pipeline steps once, under "Data Flow". The Walker and sink facts are folded in.
- The repeated rename, selection and I/O bullets named in that round are gone, and the writer's path moved to constraint 1.
- The pointer to `docs/ARCHITECTURE.md` now says "fuller list", and that table has rows for `pkg/fsdedupe/` and `pkg/api.go`.
- The three repeated bullets in `cmd/dcfhfix/DESIGN.md` are gone.
- The pointers to `docs/ARCHITECTURE-IMPROVEMENTS.md` now call it a record. Its own introduction is only partly corrected (finding 1).

**The new text**
- **Tool warnings:** the added cautions in the two `DESIGN.md` files (option and action order, the implicit "and", exit status, dropped entries) are not repeated in `README.md` or `CLAUDE.md`, which link there. `BACKLOG.md` has an entry for each of these defects.
- **Recovery advice:** `cmd/dcfhfix/DESIGN.md` points to the oldest `.pre-fix-<UTC>` file after a split `xargs` run. This relies on existing behaviour: `PreserveOriginal` in `pkg/fix_promote.go` never overwrites a sibling and adds a numeric suffix within the same second.
- **Overlap between `CLAUDE.md` and `docs/ARCHITECTURE.md`:** this remains, but the backlog entry `OmPc7973SU9ZSXd4Rdog9g` tracks it, so I do not count it.

## Findings

1. **The introduction of `docs/ARCHITECTURE-IMPROVEMENTS.md` contradicts itself**

   The diff replaces the "How to use this doc" paragraph with one that calls the items resolved and kept as a record (lines 8-9). Two older passages still describe a live list:
   - Lines 3-6 call it a "finding-grade list of rough edges", with items that give "enough evidence to act on".
   - Lines 49-51, at the end of "Verbs on a Repo", say that a mismatch between metaphor and code is "a finding for this doc". Line 8 now sends open work to `BACKLOG.md`.

   Smallest fix: merge the two opening paragraphs into one, reusing the wording already in `docs/ARCHITECTURE.md` §5 ("The system metaphor, and a record of rough edges that were found and resolved") and keeping the pointer to `BACKLOG.md`. Then delete lines 49-51. This loses only the invitation to add findings here, and the file gets shorter.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: Docs-only diff removes the earlier repetition and adds no avoidable text; one leftover: the introduction of the architecture improvements doc still calls it an actionable list of rough edges directly above the new paragraph saying all its items are resolved
```