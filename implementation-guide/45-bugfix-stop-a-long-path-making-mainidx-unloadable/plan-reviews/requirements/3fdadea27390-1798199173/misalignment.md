<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: requirements   Task: 45
     Window start: 3fdadea27390c1f4136c5e946bd42c1858da5002   Run key: 3fdadea27390-1798199173
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; FR3b will say that the length of a directory no longer refuses the reply (Correct)

I judged the requirements plan as it stands against the present code in `./pkg` and `./cmd`, and against the alignment set.

**Alignment set:** 13 entries, 0 dropped, 1 defect. The `applies-when` of `.cwf/docs/abstractions/central-template-pool.md` is truncated, so I could not read that condition in full. The plan touches no template, so I see no effect. `.cwf/docs/conventions/standing-requirements.md` applies: its block is present, and the trade-offs cite the objectives by name.

**Previous round:** my one finding is resolved. NFR3 now exempts the guard in `RelativePath` with a reason, and AC10 checks for leftover limits by searching the production code.

I ran the AC10 search. It finds every limit I named last round:
- `pkg/recovery.go:97`
- `pkg/fix_validated_entry.go:37`
- `pkg/fix_entry_workflow.go:324` and `:342`
- `pkg/format/entry.go:20` and `:108`

It also finds the 4096 in `cmd/dcfh/dupes.go:29`, which is a minimum file size for deduplication. That is not a limit on a path or an entry, so AC10 still holds as worded.

**What aligns:**
- FR3 and FR3a reuse the rules of Tasks 43 and 44, and add no new category or message.
- FR3c follows the existing distinction between JSON names and exact shell-mode names (`targetIsExact` in `pkg/walker_wire.go`, and the U+FFFD check in `pkg/wire_client.go`).
- The reasons for refusal that NFR4 keeps match `checkReplyName`, `checkScanReply` and `addReplyUnread`.

**For the design, not a finding:** `golang.org/x/sys/unix` is already a dependency and may have a path-length constant to derive the one limit from. I did not check this.

## Findings

1. **FR3b says "as now" for behaviour that does not exist yet**

   FR3b says a directory that a remote side lists "is passed over whatever its length, as now". Today `Walk` calls `checkScanReply(resp.Files)` (`pkg/walker_wire.go:131`) before it skips directories (line 148). `checkReplyName` applies the length check to every listed name, directories included (line 195). So a directory that is too long refuses the whole reply today. The baseline says the same of any such path.

   Directories are passed over now only when their length is acceptable. AC5 tests the new behaviour, so the error should not reach the code unnoticed. But a design that trusts "as now" would treat this as unchanged code.

   What to do: say that directories are passed over as now, and that a directory's length no longer refuses the reply.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: the plan says an over-long directory listed by a remote side is already skipped today, but the present code refuses the whole scan reply for it, so this is a behaviour change and not existing behaviour
```