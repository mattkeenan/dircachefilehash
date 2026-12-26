# Documentation

This directory holds the architecture and design documentation for
`dircachefilehash`. Each document is tagged **Current** (verified against the
shipped code) or **Historical** (a superseded design, a proposal, a study or an
old record, kept for context). The historical documents of the first table also
carry a banner at the top.

The current documents, the root [`README.md`](../README.md) and
[`CLAUDE.md`](../CLAUDE.md) included, were last checked in full against the code
of `main` at `4d677099`, on 2026-12-25. What changed after that, and the names
and commands in them, were checked at `0f7970fa`, on 2026-12-26, except for the
examples of `dcfhfind` and what needs an ssh server, a terminal or reflinks.

## Architecture & design

| Document | Status | What it covers |
|----------|--------|----------------|
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | **Current** | The canonical architecture overview: the five layers, the index file types, and the core system metaphors (Hwang-Lin merge, the four-stage pipeline, status-writes-cache, atomic temp+rename). Start here. |
| [`ARCHITECTURE-IMPROVEMENTS.md`](ARCHITECTURE-IMPROVEMENTS.md) | **Current** | The system metaphor, and rough edges found in the architecture, each naming the code concerned. All numbered items are resolved. |
| [`architecture-v0.7.md`](architecture-v0.7.md) | **Historical** | The v0.6→v0.7 migration design spec. The shipped scan path is a four-stage channel pipeline, not the callback/iterative-write model described here. |
| [`streaming-iterator-architecture.md`](streaming-iterator-architecture.md) | **Historical** | A proposal for iterator↔hash-job notification coordination that was not shipped as described. |
| [`design.md`](design.md) | **Historical** | Pre-v0.7 design rationale. The philosophy still holds; concrete names and the write pipeline have since changed. |

## Reference

| Document | Status | What it covers |
|----------|--------|----------------|
| [`ssh-shell-mode.md`](ssh-shell-mode.md) | **Current** | The `ssh+shell://` no-deployment audit-mode variant. |
| [`cmd/dcfhfind/DESIGN.md`](../cmd/dcfhfind/DESIGN.md) | **Current** | Reference of `dcfhfind`. |
| [`cmd/dcfhfix/DESIGN.md`](../cmd/dcfhfix/DESIGN.md) | **Current** | Reference of `dcfhfix`. |
| [`changelog-old.md`](changelog-old.md) | **Historical** | Older changelog entries, archived from the root `CHANGELOG.md`. |
| [`feasibility/posix-support.md`](feasibility/posix-support.md) | **Historical** | Feasibility notes on POSIX support. |
| [`feasibility/fideduperange.md`](feasibility/fideduperange.md) | **Historical** | Feasibility notes on `FIDEDUPERANGE`-based deduplication. |
