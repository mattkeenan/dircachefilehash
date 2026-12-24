<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: misalignment   Phase: design   Task: 44
     Window start: a552e297468c4795d4dce6d3be3626a3b5bc4248   Run key: a552e297468c-1798146874
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- misalignment-1: applied — minor; named as staying, its helper keeps the signature, and removing it is in the backlog as t3VoKnf8GJSx_qPLLmn9gg (Simple)

I read the plan, the requirements, the changeset and the alignment set, then checked the plan's reuse claims against the current source by reading code. I ran no tests, and I did not open the eight supplied plan-source history files. `pkg/pipeline_status.go`, `pkg/status.go`, `pkg/diff.go`, `pkg/reorder_buffer.go` and the docs were not read in full.

**Alignment set:** it has 13 entries, none dropped, and 1 defect: the `applies-when` of `central-template-pool` is truncated. What remains of it concerns workflow templates, which this plan does not touch.
- The `standing-requirements` entry applies, and the plan states its trade-offs in those terms.
- The `shell-hygiene` entry could be read as covering the D6 command. From its headings, it covers agent and tool command idioms, not product ssh pipelines. I raise nothing against it.

**Reuse that holds up:**
- D2 fits the existing pipeline. The status and update pipelines share `newHashPool` and `runWriteStage`, so leaving `pipeline_status.go` alone is plausible. Leaving the output channel open on failure follows the pool's existing cancel behaviour.
- D3 extends `unreadPlaces`, so `ScanRun.warnings`, the ten-line limit and the JSON are reused.
- D4 uses the rule of `format.Entry.IsHashEmpty`. The new interface method is justified, as `Hash()` returns only 20 bytes.
- D5 fills `ScanRun` before the first file is sent, as `addReplyUnread` already does. It uses `FileMeta.LinkTarget`, which is already on the wire.
- `BEScanEntry.SetHash` does refuse a wrong length, as D1 says.
- D7 reuses `SanitiseLabel`. Its escapes are plain ASCII, so the second pass in `main` leaves already escaped text unchanged. The reason-extraction step is shared with `rootError`.

## Findings

1. **A second hash worker with the same fault is missing from "Existing code"**

   `pkg/algorithm_hash_manager.go` is a parallel implementation of the hash pool. Its worker (lines 360-385) picks symlink or file hashing, and on failure only writes a debug line and signals completion. That is the dropped error this task removes from `hash_pool.go`.

   It also calls `hashSymlinkTargetToBytes` and `HashFileInterruptibleToBytes`. D1 and D5 plan to change `pkg/hash.go`, where both live, so a signature change there breaks this file too.

   A grep over the Go files in `pkg` and `cmd` finds `newAlgorithmHashManager` called only from `pkg/algorithm_hash_manager_test.go`. Outside Go code, the name appears in several documents, including `docs/ARCHITECTURE.md` and `docs/architecture-v0.7.md`. I did not read those passages.

   What to do: add the file to the "Existing code" list with a decision.
   - **It stays:** keep the signatures of the two helpers, and say that the file has no production caller, so FR1 to FR5 do not reach it.
   - **It goes:** this removes a second copy of the logic D1 and D5 change. It loses the manager's own tests and needs those documents checked. It also widens the task, so it is the owner's decision; a backlog entry would do as well.

   The plan-time heuristic "Parallel implementation" in `.cwf/docs/dead-code-audit.md` asks for this to be stated.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: the design reuses existing pipeline, warning and escaping code well, but omits a second, test-only hash worker (pkg/algorithm_hash_manager.go) that drops hash errors the same way and calls the helpers being changed
```