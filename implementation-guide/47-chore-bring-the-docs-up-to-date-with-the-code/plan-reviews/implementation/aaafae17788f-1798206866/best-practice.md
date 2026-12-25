<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation   Task: 47
     Window start: aaafae17788fc1d838e026791f4df4d81f4aa4ca   Run key: aaafae17788f-1798206866
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — important; Step 2 has an item each for the constraints and the locking section (Correct)
- best-practice-2: applied — important; Step 2 has an item; the owner has already decided this, on 2026-06-09: main is the trunk and carries CwF (Correct)
- best-practice-3: applied — minor; as improvements-1 (Simple)
- best-practice-4: applied — minor; as robustness-6 (Simple)
- best-practice-5: applied — minor; backlog Seecr5YsOzctS3-CUFIX4A leaves the choice to the owner (Efficient)

# Best-practice review: Task 47 implementation plan

**What I read.** The plan, the requirements file as it now stands (including its edits in the changeset), and the sources that bear on a docs task:
- Claude Code: the three `claude-md-*` files
- agentic-saas: `documentation-conventions.md`
- software-design: `traceability.md`, `existing-systems.md`
- Go: `ai-coding-tools.md` and the documentation part of `project-organization-design.md`
- Perl: `documentation.md`

I listed all nine source directories. I did not open the Postgres, requirements or product-development files, or the rest of the others, because their titles do not bear on a docs-only plan. No source I tried to read failed.

**Consistent with the sources:**
- Current docs are checked against the code, whatever the age of the statement.
- Always/never statements and figures come first.
- Code is cited by name, not by line number.
- The last checked commit is recorded.
- Planned features are separated from existing ones.
- Examples are run, not only read.

`CLAUDE.md` stays far above the sources' 200-line ceiling. That is already an owner decision (backlog `OmPc7973SU9ZSXd4Rdog9g`), so I do not raise it as a finding.

## Findings

1. **The "Critical Constraints" and locking sections of `CLAUDE.md` have no step, and one constraint is false**

   "Files to Modify" lists "constraints" for `CLAUDE.md`, but no Step 2 item covers them. The "Must Be Enforced" list says `TempIndexWriter` is the only writer of binary entries to disk, and that index files are only written by vectorio.
   - `ApplyHeaderEdit` in `pkg/fix_header.go` calls `writeHeaderAndEntries`. That writes the header and all entry bytes with plain `file.Write` to a temp file, which is then promoted. This is the `dcfhfix` header edit path, so both statements are broader than the code.
   - "Memory Protection and Locking Mechanism" also has no item, apart from its `--index-lock-timeout` sentence. It contradicts itself: it says the write side of the lock has no producer in production code, then says `Cleanup()` takes the write lock.

   Source: `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/documentation-conventions.md`, "Re-Audit Authoritative Documents on Triggers and on a Schedule". It says to audit normative sentences first and never to state a rule broader than the code.

   Do: add a Step 2 item that checks each numbered constraint and the locking section. Name the header-edit exception in constraints 1 and 3. If the second writer is unwanted, that is a backlog entry.

   Grade: Correct, important

2. **The branch rules in `CLAUDE.md` have no step and seem to contradict the repository**

   "Branch Management and AI Tools" says GitHub branches, `main` included, must not hold AI-specific files. `CLAUDE.md` and `.cwf/` are checked in, tasks land on `main`, and the CwF upgrade (Task 35) is in the plan's own list of commits. An agent that follows the section literally would strip those files or use a branch model that is no longer in use. FR4 covers this, but the plan does not name it, and it is a policy statement that code cannot settle.

   Source: the same file, "When Documents and Code Disagree, Verify Both and Fix Both"; also `~/analysis/claude-code-best-practice/best-practice-analysis/claude-md-requirements.md`, "Stale instructions".

   Do: add a Step 2 item to put the current branch rule to the owner, then correct the section. Do not rewrite the policy by inference.

   Grade: Correct, important

3. **Step 2 adds to the file-by-file list in `CLAUDE.md`**

   The "Layers" item adds "the files added since", and Step 3 adds the same files to the tables in `docs/ARCHITECTURE.md`. The backlog entry leaves removal of the duplicate to the owner, but correcting in place does not require making it larger. It also works against the 651-line limit.

   Source: `~/analysis/claude-code-best-practice/best-practice-analysis/claude-md-design.md`, "What Belongs in CLAUDE.md", which excludes file-by-file descriptions; also "Keep `CLAUDE.md` an Index" in `documentation-conventions.md`.

   Do: in `CLAUDE.md`, correct or drop the wrong names, and add only `pkg/format/` and one line for the wire layer, which Step 4 relies on. Put the other new files only in `docs/ARCHITECTURE.md`, with a link. What is lost: a session must open that doc to see the newer files.

   Grade: Simple, minor

4. **`--index-lock-timeout` is an open question in Step 1 and settled in Step 2**

   Step 1 adds the option to `README.md` "if it has an effect". Step 2 says it is accepted and stored, and nothing reads it. My search of the non-test Go code agrees: the value is parsed, validated and stored, and I found no use of it. Under FR2 such an option does not count as existing.

   Source: `documentation-conventions.md`, "Keep `CLAUDE.md` an Index, and Give Every Concept One Canonical Home" (state each fact once).

   Do: drop the option from the Step 1 item. Keep the "no effect" note in `CLAUDE.md`, and the backlog entry.

   Grade: Simple, minor

5. **The name checker is thrown away, so the same drift can return unseen**

   Step 8 uses `checknames.py` from scratch space. The baseline shows what happens without such a check: 30 task commits, after which `CLAUDE.md` named functions and a recovery system that no longer exist. The plan leaves neither a repeatable check nor an entry that proposes one.

   Source: `documentation-conventions.md`, "Re-Audit Authoritative Documents on Triggers and on a Schedule" and "Mark Planned and Superseded Content Explicitly" (a grep check in every documentation task); also `~/analysis/perl-best-practices/best-practice-analysis/documentation.md`, guideline 98 (make doc checks a gate).

   Do: do not widen this task. Add one backlog entry in Step 8 that asks the owner whether to keep the checker and its exception list in the repository, or to repeat the audit at an interval.

   Grade: Efficient, minor

```cwf-review
state: findings
findings: 5
summary: CLAUDE.md's must-enforce rule that one writer produces all index entries is false for dcfhfix header edits and no plan step checks it; its rule against AI files on main also has no step
```
