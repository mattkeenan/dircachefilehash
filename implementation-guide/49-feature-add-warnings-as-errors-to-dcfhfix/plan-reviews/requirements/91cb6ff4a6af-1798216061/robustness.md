<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 49
     Window start: 91cb6ff4a6af24c200e353f20eeccd93e245da7f   Run key: 91cb6ff4a6af-1798216061
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — minor; FR4 names the backup folder and what cannot be foreseen, AC3 tests it (Correct)
- robustness-2: applied — minor; as best-practice-1 (Correct)

I read the current plan and checked it against `pkg/fix_run.go`, `pkg/fix_entry_workflow.go`, `pkg/fix_header.go`, `pkg/fix_backup.go`, `pkg/fix_promote.go`, `pkg/temp_index_writer.go`, `pkg/format/codec.go`, `cmd/dcfhfix/main.go` and `cmd/dcfhfix/DESIGN.md`. This is from reading the code; I ran no tests.

Both round-2 robustness findings are resolved:
- FR5 puts the path length and the checksum type before the backup, and AC3 and AC4 test them.
- AC4 and AC8 now name the failing cases. The 96-byte version 4 index does reach the slice that panics.
- The late refusals of `header edit` are stated under Constraints.

The completeness rule (count read, and end of file) covers all five kinds of damage in AC1. Two small gaps remain.

## Findings

1. **A strict dry run still succeeds where the real command refuses for lack of a backup place**
   Where: FR4, AC3.
   - FR4 says the dry run fails "wherever the real command would refuse". `dcfhfix` also takes the path of any index file. If that file has no `.dcfh` folder above it, the real command refuses by default with "could not find .dcfh directory" (`BackupDir`, called from `CreateBackup`).
   - `backupSubject` returns at once on a dry run, so the dry run reports success. For a library caller with a write root, it also skips the confinement of the backup folder.
   - Neither case is in the input or the index, so the FR5 wording does not cover them, and no criterion tests them. FR4 as written also promises failures that no dry run can foresee, such as a full disk.
   - Fix: limit FR4 to what can be known without writing, and name the backup folder (found and confined, unless `--backup=false`). Add to AC3 an index outside any `.dcfh`: it fails with the default and succeeds with `--backup=false`.

   Grade: Correct, minor

2. **The criterion for the damaged count can pass without the fix**
   Where: AC8, second half of FR9.
   - The reservation now is `make([]*ValidatedEntry, 0, int(header.EntryCount)+1)`. The largest count asks for about 32 GiB of address space, which is not touched. On a machine with enough memory, or with generous overcommit, that can succeed.
   - "`append` works on a small index whose header has the largest count" may then already hold today, so the test would prove nothing there. It would fail only on smaller machines.
   - Fix: have AC8 bound the memory that the run allocates, for example to a few MiB, measured in the test with `runtime.MemStats.TotalAlloc`.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: a strict dry run still reports success for an index with no .dcfh folder above it, although the real command refuses because it cannot make a backup; the test for a damaged entry count can pass without the fix, since the 32 GiB reservation may succeed on a large machine
```