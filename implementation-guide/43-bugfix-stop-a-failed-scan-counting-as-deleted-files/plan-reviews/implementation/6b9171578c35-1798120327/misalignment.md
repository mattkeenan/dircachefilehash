<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: implementation   Task: 43
     Window start: 6b9171578c355b190c747787fbae77007a1607ed   Run key: 6b9171578c35-1798120327
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; badReplyName builds the message with the hint, and its three users return its result (Simple)
- step-back: no — the finding completes the split of checkScanReply from round 1, at the same place; reversal: none

I checked the plan as it stands, and the b- and c- edits in the changeset. I read `pkg/scan_symlinks.go`, `scan.go`, `walker_wire.go` and its test, `wire_client.go`, `wire_client_shell.go`, and parts of `fix_run.go` and `metastore.go`. This was by reading only; I ran no code.

**Alignment set:** 13 entries, 0 dropped, 1 defect (the `central-template-pool` applies-when text is truncated). The plan changes no template or phase set, so the defect has no bearing here. Two entries apply, `.cwf/docs/conventions/standing-requirements.md` and, loosely, `.cwf/docs/conventions/shell-hygiene.md`. I found no conflict with either.

**Round 1 findings, all fixed:**
- **misalignment-1 (nil list):** holds. `covers` returns early on nil, its comment says so, and the sink section says when `Diff` leaves the list nil.
- **misalignment-2 (root behind a symlink):** holds. Both kinds of mode compare resolved paths with the resolved root. Relative and absolute targets go through `whereIs`. The tests cover both kinds of root and an absolute target.
- **misalignment-3 (stale `sort` comments):** holds. The comments on `shellClient` and `parseFindOutput` are listed. The search for `sort` in the two files also finds line 20 of `docs/ssh-shell-mode.md`.
- **misalignment-4 (finding a place among the files):** holds. The binary search runs after `checkScanReply`, which has by then refused any reply that is out of order.

**What changed since round 1:**
- **`whereIs`:** `confineWriteDest` in `pkg/fix_run.go` also resolves a parent and adds the last element back. It cleans the path first, which is what `whereIs` must avoid, so this is not a parallel implementation. `resolveRoot` in the same file is close to the plan's one `EvalSymlinks` call on the root. Using that call directly is fine, as `isPathContained` already makes paths absolute.
- **Order of steps 3 and 4:** sound. Both senders of the list come before the walker that insists on it.
- **U+FFFD check in `WireClient`:** the right layer, as only the JSON transport can change a name. Shell mode reads the bytes as they are.
- **NFR1 and AC8:** the new exception matches what the symlink check now does.

## Findings

1. **`checkReplyName(name) error` cannot supply the shared message to all the places that need it**

   Where: Step 4, third and fourth items.

   The plan says that both callers share the message and the hint through `checkReplyName`. `checkScanReply` also refuses a name that is "repeated or out of order". That check needs the previous name, so it stays outside the helper. It still needs the same text and the same U+FFFD hint: `TestCheckScanReply` has the case "repeated U+FFFD", which expects the hint. `WireClient.ScanMetadata` needs the hint a third time, for a name that `checkReplyName` accepts. As written, the format string and the hint would be copied into two more places.

   Fix: move the text into one small function, for example `badReplyName(name, wrong string) error`, which adds the hint if the name holds U+FFFD. `checkReplyName`, the order check and `WireClient.ScanMetadata` then all call it.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: all four earlier fixes hold and the new symlink and wire steps reuse what exists; one small gap: the planned name-check helper cannot give its error text and UTF-8 hint to the out-of-order check or the JSON client, so that text would be copied unless a small message function is shared
```