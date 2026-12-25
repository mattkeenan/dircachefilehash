<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 45
     Window start: d8f96ae7491701bcea86169a49a111a042a3f7c8   Run key: d8f96ae74917-1798199048
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — important; FR3c is limited to dcfh remote, with the right reason, and AC5a tests shell mode (Correct)
- improvements-2: applied — minor; the sentence is gone, and AC5b has the case that can exist (Simple)
- improvements-3: applied — minor; AC10 searches the code. The guard in RelativePath stays, as the rule says now: lowering it gains nothing and could turn an error into a panic (Simple)

## Improvements review: requirements, task 45 (second round)

**Read in full:** `b-requirements-plan.md`, `a-task-plan.md` (the only prior phase), my previous report and the changeset. I did not open the supplied history of `.cwf/docs/workflow/phases.md`, because no finding depends on it. Code claims come from reading the source. I ran no program or test.

**Previous findings:** all three are applied in the current file. NFR3 and FR5 cover the separate path limits. AC6 says the size field is intact. AC5 tests the shared check once, plus one real tree for each transport.

**Premise: still sound.** Raising the limit remains smaller than skipping or refusing the file. FR2 is still needed, because `dcfhfix` can append a path that no scan produced.

**Alternative weighed and rejected:** dropping the U+FFFD exception in FR3, so that such a name only warns. It is simpler, but the real name can be shorter than 4096 bytes and have an entry in the index. That entry would then be treated as deleted. Failing also matches what `WireClient.ScanMetadata` already does for unread places. The exception should stay, with the narrower scope in finding 1.

## Findings

1. **The U+FFFD exception also covers shell mode, where it is not needed and brings the fault back**

   Where: FR3 ("a file name from a remote side that is too long and holds U+FFFD"), and AC5, which does not name a transport.

   The reason given is JSON, and only `dcfh remote` uses JSON for the names. Shell mode reads the raw bytes, so its names are exact. `TestUnreadPlaceWithReplacementCharacter` in `pkg/unread_remote_test.go` relies on that. As written, one over-long file name with U+FFFD in it stops every command on a shell-mode repository. If the check uses `strings.ContainsRune`, as the existing code does, any single byte that is not UTF-8 has the same effect. NFR4 already limits the matching rule for unread places to `dcfh remote`.

   Do: write "a file name from `dcfh remote`" in FR3 and AC5, and add to AC5 that the same name in shell mode only warns. The check then belongs beside the existing one in `WireClient.ScanMetadata` (`pkg/wire_client.go:96`), not in `checkScanReply`, which both transports share. Nothing is lost.

   Also correct the reason. "The wrong entries would be kept" cannot happen here, because no index entry can match a name over 4095 bytes. The actual harm is that the entry with the real, shorter name would be treated as deleted.

   Grade: Correct, important

2. **AC5 asks for a case that cannot exist**

   Where: AC5, "An old entry inside that place stays", where the place has a path of 4096 bytes.

   An entry inside that place needs a path of at least 4098 bytes. By FR1, FR2 and FR4, no index that loads can hold one, so the test cannot be built. Old entries matter only when the path relative to the repository fits but the absolute path is too long to open. AC4 covers that for a local repository, with the moved tree.

   Do: remove the sentence from the 4096-byte case. If the ssh side should be covered, attach it to the real-tree case at the end of AC5: an old entry whose file can no longer be opened stays. This also tells the design that a reply name over 4095 bytes needs only the warning and no protection of entries.

   Grade: Simple, minor

3. **Reading the diff cannot show that there is only one limit**

   Where: AC10 ("by reading the diff: one limit") against NFR3 ("There is no other limit on either").

   A limit that the change misses does not appear in the diff. One candidate is not named in the plan: `RelativePath` in `pkg/format/entry.go:108` has its own maximum entry size of 65535, repeated in its message and in two comments. `MaxPathLength: 4096` in `pkg/recovery.go:97` is another copy, and the plan does not name it either.

   Do: check NFR3 by searching the production code for the remaining numbers (4000, 4096, 65535), and keep the diff for NFR1 and NFR2. In `RelativePath`, use the shared constant in place of 65535. That is a changed number and no new code. The cost is that a caller that reads an entry between the two sizes without checking it first would now panic, so the design should confirm that none does.

   Grade: Simple, minor

No requirement looks unnecessary. The additions of this round (FR4 "by everything that checks entries", AC2's list of checks, AC8) add tests but no new parts.

```cwf-review
state: findings
findings: 3
summary: the rule that fails a command on an over-long remote file name with U+FFFD should apply only to dcfh remote, since shell mode reads exact bytes and one file would again stop every command; one ssh criterion asks for an old entry inside a 4096-byte place, which no index can hold; a single limit must be checked by searching the code, as the diff hides missed copies such as 65535
```