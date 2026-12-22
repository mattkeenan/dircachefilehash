<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: testing-exec   Task: 38
     Window start: d12fe6712f8f0d61f179599e3673f51fb02f6276   Run key: c30d7382f080-1797949005
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; the message says to make the copy anew, and the test pushes to the stand-in and clones again (Correct)
- best-practice-2: applied — minor; a listed name that the copy lacks stops the check before the scan, and c- names the list (Useful)
- best-practice-3: applied — minor; `file_version` itself treats a file behind a link as not in place, so every comparison agrees and the two special cases go; this also covers the security reviewer's note on `run` (Correct)
- best-practice-4: applied — minor; a scalar beside the case that uses it (Simple)

# Best-practice review: testing-exec changeset, task 38

Paths are repository-relative, and sources are cited by collection and file name, because this report will be public. "The script" is `tools/scrub` in the task directory; "the tests" is `tools/check-plants`.

## What I checked

I read the whole changeset. I also read the design plan, all of `tools/check-plants`, and the parts of `tools/scrub` that the changeset touches or that call them. I did not run anything.

**Sources read in full**
- `perl-best-practices`: io, error-handling, testing-debugging, builtin-functions, values-expressions, control-structures, code-layout, naming-conventions, variables, subroutines, command-line, regular-expressions, documentation, modern-perl-preamble, miscellanea.
- `requirements-best-practice`: precision, quality-criteria, requirements-versus-design, software.
- `software-design-best-practice`: interfaces, validation, simplicity, decomposition, existing-systems, abstraction.
- `agentic-saas`: testing-conventions.
- `claude-code`: coding-best-practices.

**Sources listed but not opened**
- The golang, postgres and product-development collections, and the claude-code explainers.
- The remaining files of the collections above.
- I judged them by directory listing only. The changeset is Perl and planning prose, with no Go, SQL, agent configuration or product decision in it. None of them failed to open.

**Consistent with the sources**
- The skip list is a hash used for string membership (values-expressions, guideline 50).
- The new refusal to write through a link comes with tests that can fail. The fixture gained a file whose content the refresh must change, so the "nothing is written through the link" case would fail without the guard (testing-debugging 232 to 234; testing-conventions, "Watch Every New Guard Fail").
- The hand-written helper that removed one object from a pack is replaced by a git command that builds a tree with a missing entry. That is less code for the same check (simplicity, "The Best Part Is No Part").
- The scratch-directory stop now carries CwF's own cause text through an existing helper, which exists and returns an empty string when it has no hint (error-handling 177).
- The usage comment, notes, requirement and design all describe the new scope of `check` in the same way (command-line 190).

## Findings

1. **The advice after a failed check does not work as printed, and the test hides that**
   In `cmd_check`, the new `next:` line says, for generic text, "commit a verdict, push, check again". `check` reads a local mirror copy, and a push to GitHub does not change that copy. Following the line literally gives the same exit 3 again. Repeating the notes' clone command also fails, because its target directory already exists.
   The test for this path (the `$add` helper in `end_to_end`) pushes straight into the mirror copy, not into the stand-in for GitHub, so the missing step never shows. The failure is safe but confusing, at a point where the owner is deciding whether the published history is clean.
   Suggested fix: say "make the copy anew" in the message, as two other stops of the same command already do. In the test, push to the stand-in and refresh the copy.
   Sources: `perl-best-practices/error-handling.md` 177 and 178; `requirements-best-practice/software.md`, "Derive Tests From the Requirement" and "Verify an Interface Requirement Across the Interface".
   Grade: Correct, minor

2. **A line in the `left-out` list that matches nothing is ignored in silence**
   `cmd_check` splits the file on newlines and uses each line as a hash key. A misspelt name, a trailing space or a carriage return matches no ref and is not reported. The ref is then scanned, so no private text is missed. But the owner gets exit 3 with advice that includes going back with `restore` and starting again, when the real cause is a typing error. The only hint is a missing or lower count in a line that a failing check never prints.
   Suggested fix: stop before the scan when a listed name is not a ref of the copy, and say how many such lines there are, without printing them. Add one test case for it.
   The design's list of what the scrub directory holds also does not mention this file, though it is now an input to a command.
   Source: `software-design-best-practice/interfaces.md`, "Be Strict at an Interface From the First Release" (reject malformed input loudly; parse the whole input before acting on it).
   Grade: Useful, minor

3. **The link check was added to two places, but the final report of `restore` still looks through links**
   The changeset records that "through a link in the place of a directory a file can look right", and fixes `@edited` and `refresh`. The `@differ` list at the end of `cmd_restore` still uses `file_version` alone. When the original is already in place and a tracked directory has become a link to files with the original content, `restore` exits 0 and names no differing file. The design says that at the end it names every tracked file that still differs.
   The new test "a link, with the original in place" sets up nearly this state, but checks only that nothing was written through the link, not what was reported.
   The comparison in `refuse` has the same blind spot. A run would start and be stopped only by the last check after the swap, up to an hour later.
   Suggested fix: one small function that answers "is this tracked file in place with this version", including the link check, used by `refuse`, `@edited` and `@differ`. That is three uses, which meets the rule of three. Extend the existing test to look at the output.
   Sources: `software-design-best-practice/simplicity.md`, "Make a Wrong Line Look Wrong on Its Own"; `software-design-best-practice/abstraction.md`, "Introduce an Abstraction on the Third Case"; `agentic-saas` `testing-conventions.md`, "Assert Full Observable State With Discriminating Inputs".
   Grade: Correct, minor

4. **`%n` beside `$n` in `restore_table`**
   The changeset adds `my %n;` directly after `my $n = 0;`. The counter and the hash are unrelated, and the hash only ever holds one value, `$n{outside}`, which reads at first sight as if it belonged to the counter.
   Suggested fix: a scalar such as `my $outside_before;`, declared next to the case that uses it.
   Sources: `perl-best-practices/naming-conventions.md` 23, 30 and 31; `perl-best-practices/variables.md` 51 (tightest scope).
   Grade: Simple, minor

## Conclusion

Nothing here loses data or lets private text pass the check. Finding 1 is the one the owner is most likely to meet in use. Finding 3 is a gap in a fix this changeset makes.

```cwf-review
state: findings
findings: 4
summary: after a failed post-push check the printed advice omits re-making the local copy, so a re-check fails again; also, unmatched lines in the skip list are ignored silently, and restore's final report can miss files behind a link
```