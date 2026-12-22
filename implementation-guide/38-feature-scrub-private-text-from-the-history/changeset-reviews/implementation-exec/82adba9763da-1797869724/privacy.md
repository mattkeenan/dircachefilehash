<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: privacy   Phase: implementation-exec   Task: 38
     Window start: c43a68570ad2cefa932bdd6d98c4d0b452f9c57f   Run key: 82adba9763da-1797869724
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- privacy-1: declined — minor; the owner judged it generic on 2026-12-21: the metadata is fine as long as the strings themselves are not included (Correct)

I read the whole changeset (3,006 lines): the five plan documents and the three tools. I did not open the term list, the verdict ledger, any scan report or the private notes.

**What I checked**

- **People, hosts, accounts, internal addresses:** none found in the plans or tools. The user, host, address and home-path values in `tools/check-plants`, and the one in the proof step of `tools/scrub`, are synthetic and put together at run time.
- **Paths:** the owner's locations appear only as derived or home-relative forms (computed from the repository, or `~`). I found no literal home or scratch path.
- **Copied tool output:** none. The plans give measured counts and times, not listings or logs.
- **Environment remarks:** the design plan mentions an old system utility, a process limit per core and a count of ignored entries. `tools/scrub` has a fixed worker count. I judge these generic, because they identify no machine, person or organisation.
- **Messages printed by the tools:** they name kinds, counts, scanner ids and file names. The notes and push-command files hold real paths, but they are written at run time to the owner-only directory and are not in the changeset.
- **Private text:** the plans describe it by kind and place, as the owner decided.

## Findings

1. **Several statements about published refs, read together, may say more than owner decisions 2 and 5 intend**
   - **Kind of knowledge:** how different kinds of published refs are treated. The owner reserved some of the detail and the reasons for the private notes.
   - **Issue:** each statement is harmless alone and quotes nothing private. A reader who combines them may be able to work out part of what was reserved. I do not say here what could be worked out.
   - **Places:**
     - `b-requirements-plan.md`, lines 39-40 and 43 (owner decisions), line 55 (the kept-refs table) and line 91 (FR13)
     - `c-design-plan.md`, lines 59-62 (D5)
     - `e-testing-plan.md`, lines 50 and 86
     - `tools/scrub`, line 35 (a constant and its comment)
   - **Owner's choice:** accept this as generic, since much of it follows from the owner's own recorded decisions and the refs are public names. Otherwise, make the plan wording less specific and leave the detail to the private notes. The constant in the script is functional, so only its comment could change without a design change.
   - This also bears on the planned reading of the task's own files against decision 5 (TC-15).

Grade: Correct, minor

```cwf-review
state: findings
findings: 1
summary: no names, hosts, accounts or private paths found; statements about how published refs are treated may, read together, reveal more than the owner reserved for the private notes, so the owner should judge them
```