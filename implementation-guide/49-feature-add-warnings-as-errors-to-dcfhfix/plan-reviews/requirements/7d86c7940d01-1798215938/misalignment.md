<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 49
     Window start: 7d86c7940d018044beda8563d717e949cef0d127   Run key: 7d86c7940d01-1798215938
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; as best-practice-1 (Correct)

I checked the current requirements against `pkg/fix_run.go`, `pkg/fix_entry_workflow.go`, `pkg/fix_header.go`, `pkg/fix_recovery.go`, the index readers in `pkg/index.go` and `pkg/format/transcode.go`, the `dcfhfix` CLI, `cmd/dcfhfix/DESIGN.md` and the backlog items. This is from reading the code; I ran nothing.

**Alignment set**: It has one defect: the `applies-when` of `central-template-pool` is truncated. This change touches no templates, so that does not affect the review. Of the listed conventions, only `.cwf/docs/conventions/standing-requirements.md` applies. The plan follows it: the trade-offs name the objectives they trade.

**Round 1**: All four of my findings are resolved in the current text.
- `header edit` is in FR5, with AC4 and AC9.
- `entry append --dry-run` checks its JSON without the option too, like its siblings.
- NFR3 says what `EntriesDiscarded` counts, and why there is no error value.
- FR7 and AC7 name `CLAUDE.md`.

**What fits existing code**
- FR2's definition of a whole index is the rule that both strict readers already use: every counted entry is read, and the last one ends where the file ends (`collectEntryRefs` in `pkg/index.go`, `TranscodeLegacyIndex` in `pkg/format/transcode.go`). It is not a new notion of soundness.
- FR9 follows `TranscodeLegacyIndex`, which checks the size against the header of that version and never sizes an allocation from `EntryCount`.
- "Backup only when about to write" (FR5) follows `runEntryRewrite`.
- The recovery exemption (FR6) is needed, because `mergeSourcesIntoEntries` reuses `collectForEdit`.

I found no existing option or helper that already does what is proposed.

## Findings

1. **The two numbers in the error can be equal, so it does not show what is wrong**
   Where: FR3 and AC1. The error gives the entries read and the entries the header counts. The walks stop at the header's count. So with a count that is too low, which FR2 and AC1 include, both numbers are the same: a file of three entries whose header says two gives "2 read, 2 counted", and is refused. With `-q` the warning is hidden, and this error is all the user sees. The existing readers name the bytes for this case: "data size mismatch: consumed %d bytes, expected %d bytes" in `collectEntryRefs`, and "consumed %d of %d entry bytes (EntryCount %d)" in `TranscodeLegacyIndex`.
   Fix: have FR3 also require the error to say when data is left after the last counted entry, for example with the bytes read and the bytes present, as those two messages do. Have AC1 check it for the low count.
   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the refusal error gives only entries read and entries counted, which are equal when the header count is too low, so the message (the only output with -q) does not show the fault; existing index readers report consumed versus present bytes for this case
```