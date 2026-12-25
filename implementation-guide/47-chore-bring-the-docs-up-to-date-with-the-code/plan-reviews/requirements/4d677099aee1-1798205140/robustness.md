<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: robustness   Phase: requirements   Task: 47
     Window start: 4d677099aee1e0be429cc4f6ccefc1874bac9798   Run key: 4d677099aee1-1798205140
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- robustness-1: applied — important; the definition of "exists" is now that it has the described effect (Correct)
- robustness-2: applied — important; an example uses only what is implemented (Correct)
- robustness-3: applied — important; as best-practice-1 (Correct)
- robustness-4: applied — important; AC2 asks for a definition or a parse site outside comments and tests (Correct)
- robustness-5: applied — minor; this task's directory is excepted (Correct)
- robustness-6: applied — minor; FR7 and AC6 include line counts, and docs/README.md is named (Correct)
- robustness-7: applied — minor; AC3 records what was not run, with the reason and the source checked instead (Correct)

I reviewed the requirements plan against the eight current docs, the changeset, and the option parsing and stub paths of `dcfhfind` and `dcfhfix`. I did not run the built tools, and I did not read the supplied source-history artefacts. The findings rest on the current files.

The scope split, baseline and trade-offs are clear. The commit count of 30 matches `git log 35718304..4d677099`. The weakness is in the acceptance criteria: several can pass while the docs are still wrong, and two fail on correct work.

## Findings

1. **"Accepted" and "in the tool" pass for options that parse but do nothing**

   FR3, FR6, AC3 and AC5 test only that an option or argument form is recognised. Known cases where that is not enough:
   - `dcfhfind --maxdepth N` is parsed and then ignored (`cmd/dcfhfind/main.go:199`, `// TODO: Parse integer`).
   - `--fix auto` runs `FixAction`, which `pkg/filter.go:734` calls "a placeholder action".
   - `dcfhfix … header edit json` and `entry edit json` pass argument parsing, then return "not yet implemented" (`pkg/fix_run.go:295` and `:312`). `cmd/dcfhfix/DESIGN.md` documents both and gives a bulk example.

   FR3 as written ("does not fail on an unknown command, option or argument form") would pass all of these.

   Fix: define "exists" as "has the documented effect". A parsed no-op or a "not yet implemented" result counts as not implemented. Say so in FR3, FR6, AC3 and AC5.

   Grade: Correct, important

2. **FR3/AC3 conflict with FR6 on examples of planned options**

   FR6 lets `cmd/dcfhfind/DESIGN.md` keep options marked as not implemented. AC3 needs every example to be accepted. That file's examples use `--export`, `--missing` and `--in-index`, which the parser has no case for. `cmd/dcfhfix/DESIGN.md` also pipes from `dcfhfind … --uid 0`, and `--uid` has no case either. An example kept under FR6 fails AC3.

   Fix: state the rule for examples. The simplest is that an example using an unimplemented option is removed or rewritten, and only the option's reference entry may stay, marked.

   Grade: Correct, important

3. **Behaviour statements older than the baseline are never checked**

   FR4 covers behaviour only "for each subject in the change list". The Trade-offs section widens names and examples beyond the baseline, but not behaviour. The plan itself says some errors are older than the baseline.

   Example: `CLAUDE.md` lines 597-610 describe three recovery modes and four strategies as "Complete". `docs/ARCHITECTURE-IMPROVEMENTS.md` item 4 says that code was deleted, and I found no recover command in `cmd/dcfh`. FR2 catches the command name `dcfh index recover`, but not the prose about modes and strategies, which holds few checkable names. `docs/README.md` meanwhile defines "Current" as "verified against the shipped code".

   Fix: either extend FR4 to every behaviour statement in the current docs, or state the limit and require at least that any section whose named command, function or file is gone is re-checked as a whole. AC4 needs a matching clause, since it only follows change-list rows.

   Grade: Correct, important

4. **AC2's "a search of the code finds it" gives false passes**

   A text search also hits comments, tests and longer names. For example, `cmd/dcfhfind/DESIGN.md` lists `LoadIndexFromFile()` as a required export. No such exported function turned up, but the string matches `LoadIndexFromFileForValidation`. A deleted name that survives in a comment or a test passes in the same way.

   Fix: AC2 should require a definition (whole name, non-test code) for functions and types. It should require a registration or parse site for commands, options, config keys and environment variables, and presence on disk for files.

   Grade: Correct, important

5. **AC7 fails on correct work, because the record set includes this task's own files**

   The Records row lists all of `implementation-guide/`. AC7 allows only `CHANGELOG.md` to change among the record docs. This task's own phase files are under `implementation-guide/47-…/`, so its diff always breaks AC7.

   Fix: exclude this task's directory in the Records row and in AC7.

   Grade: Correct, minor

6. **AC6 covers less than FR7 and the Trade-offs section promise**

   The Trade-offs section says line counts go as well as line numbers, but no FR or AC covers counts. `docs/ARCHITECTURE-IMPROVEMENTS.md` has several, such as "~424 lines", "711 lines" and "626 to 431 lines". In addition, `docs/README.md` describes that file as "each naming a specific file/line", which becomes false once FR7 is applied.

   Fix: add line counts to FR7 and AC6, or drop them from Trade-offs. Say whether counts inside resolved history items stay. Name the `docs/README.md` description as a follow-on edit.

   Grade: Correct, minor

7. **No outcome is defined for examples that a throwaway repository cannot exercise**

   AC3 says each example is run against a throwaway repository or index. Some examples need more than that:
   - `dcfh dupes --fs-dedupe` shares extents only on a reflink filesystem.
   - `--interactive-tree` needs a TTY.
   - ssh addresses need a remote host.
   - The `dcfhfix` pipelines need matching entries, otherwise they return "no matching entries found". That is a data error, not a syntax error.

   Without a rule, these are either skipped silently or recorded as passes.

   Fix: require each example to be recorded as run, or as not run with the reason and the source location checked instead. Require the fixture to hold entries that the examples match.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 7
summary: doc checks can pass while docs stay wrong: options that parse but do nothing count as existing, plain text search accepts deleted names, and behaviour prose older than the baseline is unchecked; two criteria also fail on correct work
```