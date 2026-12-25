<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: requirements   Task: 48
     Window start: 7f01f81673ef3d5838ddd28380d2d61030fef34e   Run key: 7f01f81673ef-1798209163
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: declined — minor; reverses best-practice-5 of round 1: the check is one line in either place, and a request that is half done is the worse result; FR2 now says that it covers entry edit only (Correct)
- improvements-2: applied — minor; json is one more refused field, its special code goes (Simple)
- improvements-3: applied — minor; AC8 keeps the backup folder and cites the present test for the index (Efficient)

I reviewed the requirements as they stand now for a smaller way to the same goal. I checked their claims against the code by reading only, and ran no build or test.

**Context read**
- In full: the plan, `a-task-plan.md`, the changeset, last round's report for this lens, `pkg/fix_run.go`, `pkg/fix_entry_workflow.go`, `pkg/fix_header.go`.
- In part: `pkg/fix_validated_entry.go`, `pkg/fix_run_test.go`, `cmd/dcfhfix/main.go`, `cmd/dcfhfix/main_test.go`, `BACKLOG.md` (the entries that the plan cites).
- Not opened: the three `plan_source_history` artefacts, as the current code answered my questions. The input says 7 paths supplied, but lists 3.

**Last round:** all four findings are in the current text.

**What holds**
- **Premise:** the task should be done, and refusing the four fields is still the smaller option.
- **NFR3:** `ProcessEntriesWithAppend` and `ProcessEntriesWithRemoval` have no caller in `cmd` or `pkg`, tests included. Removing them loses two exported names.
- **NFR1 and FR4:** these fit together without a second read: collect, stop if nothing matched, back up, write.
- **AC7:** none of the `RunFix` tests I read expects a backup or a write for a refused or unmatched edit, so I see no conflict.

## Findings

1. **Refusing a whole batch before its first command serves no present caller**

   Where: FR2, second sentence, and AC1, "also as the second command after a valid edit".

   No production code builds a request with more than one command. `runFixWrite` in `cmd/dcfhfix/main.go` always sends one, and `repoCore.Fix` only passes a request on. The only multi-command request in the tests is the one that recovery refuses. Neither a- nor the backlog entry asks for batch behaviour.

   The rule is also partial. A bad `header edit` or a bad `append` JSON as the second command still fails after the first has run, so `RunFix` would treat batches in two ways.

   Simpler: check the edit in `runOneFixCommand`, before the backup. That is the same check in one place, with no pass over all commands first. "A refused edit reads and writes no index" still holds for each command.

   Trade-off: a library caller that sends a valid edit followed by a bad one keeps the first edit, with its backup, as today. The cost of keeping the rule is small, a short loop and a test. If it stays, say that it covers `entry edit` only.

   Do: drop the sentence and the matching half-sentence in AC1.

   Grade: Simple, minor

2. **`entry edit json` can be one more refused field, not a separate path**

   Where: FR2, last sentence, FR1 and AC1.

   FR1 says that every other field is refused, which already covers `json`. FR2 then gives it its own rule. In the code it has three special cases today: `entryEditJSON` in `cmd/dcfhfix/main.go`, a branch in `runEntryEdit`, and the `-json` variants in `backupOperationName` and `backupDescription`. Once no backup is made for it, the two `entry-edit-json` backup texts can never be used.

   Do: say that `json` is refused by the same check as the other fields, with the message "not yet implemented". Then `entryEditJSON`, the branch in `runEntryEdit` and the two entry backup texts can go. The user sees the same message. The `header edit json` counterparts stay, because NFR5 keeps that command as it is. Whether the JSON form is wanted at all stays with `1V1eycSTpAESDEnTJFhp8Q`.

   Grade: Simple, minor

3. **Half of AC8 repeats a test that exists**

   Where: AC8, first half.

   `TestRepoFix_ThroughInterface` in `pkg/fix_run_test.go` already gives `Repo.Fix` an index outside the write root, and checks that it is refused and unchanged. AC7 keeps that test. "Without reading it" would need extra test machinery, for an order of calls that this task does not change.

   The second half is worth keeping. The backup and its folder check move behind the read, and the tests I read cover `confineWriteDir` alone, not a refused backup folder through `RunFix`.

   Do: reduce AC8 to the backup folder, and cite the existing test for the index. This removes a duplicate test only; the check itself stays.

   Grade: Efficient, minor

```cwf-review
state: findings
findings: 3
summary: Plan is sound and near minimal; it could drop whole-batch refusal, which no caller uses, treat the unimplemented JSON edit as one more refused field so its special code goes, and skip a write-root test that already exists
```