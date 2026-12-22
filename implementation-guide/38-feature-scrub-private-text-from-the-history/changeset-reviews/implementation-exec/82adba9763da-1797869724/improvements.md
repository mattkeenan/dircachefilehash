<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation-exec   Task: 38
     Window start: c43a68570ad2cefa932bdd6d98c4d0b452f9c57f   Run key: 82adba9763da-1797869724
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; only `config` and `info/exclude` are copied (Simple)
- improvements-2: applied — minor; both loops over commits and tags list only those (Fast)
- improvements-3: applied — minor; the rehearsal's push file stays in the copy, and its notes are on the list of things to delete (Correct)
- improvements-4: applied — minor; as best-practice-6 (Simple)
- improvements-5: applied — minor; `set_paths` is shared by script and tests, and one push-address helper is left (Simple)

# Improvements review: Task 38, implementation-exec

I read the whole changeset: plans a- to e-, `tools/scrub`, `tools/rehearse` and `tools/check-plants`. I compared it with the CwF code installed in this repository: `cwf-history-scrub`, `cwf-privgrep`, and the `CWF::Common`, `CWF::IO`, `CWF::Privacy` and `CWF::ReportPreserve` modules. I also read f- for its recorded deviations. There was no earlier round. I did not open the term list, the verdict ledger or any scan report. Paths below are relative to the repository.

I read the installed copy of the scrub tool, which lacks the two new options. The CwF checkout is outside this repository, so I did not follow it. No finding depends on it.

## What I checked and accept

- **`spawn`, `git`, `slurp`, `spew` against `capture_cmd`, `pinned_git`, `read_bytes`, `write_bytes`.** These do overlap. `restore` must run on core Perl with no CwF in reach, so the script needs its own set, and one set is simpler than two. f- records this for the git calls.
- **`batch`, `parse_tree`, `parse_commit` against the same routines in `cwf-history-scrub`.** That file runs `exit main()` at load, so it cannot be used as a library. There is nothing to reuse without changing CwF.
- **`items_in` against the scanner's rules.** The core rules cover only terms and location shapes. No shipped rule finds addresses, hosts or credentials, so this is new work, not a copy.
- **The second check of the tool's result.** b- and c- buy this deliberately (Correct over Efficient). The repeated tracked-file checks in `refuse` and `confirm` cost little and do not trust git's stat cache.
- **The install-ref fetch**, written in both `copy_refs` and `add_to_result`. Two copies do not justify an abstraction.
- **Size.** About 2,200 lines against 900 expected. f- records it. Most of it traces to a named requirement; the findings below are what does not.

## Findings

1. **Copying `.git/hooks` and three optional files does nothing for this repository**

   `tools/scrub`, `add_to_result` (about lines 908 to 919), copies `config.worktree`, `info/attributes`, `info/sparse-checkout` and every file in `.git/hooks`.
   - The repository sets `core.hooksPath` to `.githooks`, so git never reads `.git/hooks`. That directory holds only git's `.sample` files, which a clone normally gets from git's own template.
   - `info/attributes` and `info/sparse-checkout` do not exist. The `config` file does not turn on `extensions.worktreeConfig`, so git ignores `config.worktree`.
   - No test covers any of this copying. The fixture uses `core.hooksPath` as well.

   The script runs once, on this repository (NFR3 of b-). Copy only `config` and `info/exclude`, which is what D6 of c- lists, and drop the hooks block. What is lost: a hook or one of those files added before the real run would not be carried over, and git would ignore the hook anyway. If that matters, one refusal in `refuse` is shorter than the copy.

   Grade: Simple, minor

2. **Two walks read every file's content only to learn that it is not a commit**

   `names_of` (about line 394) and the commit loop in `check_result` (about line 772) go through every id from `object_ids`. They fetch each object in full, then skip everything that is not a commit or tag.
   - `names_of` runs in `list` and again in `check_final`, so a rehearsal and a real run repeat it.
   - `git rev-list --objects --filter=tree:0` lists only commits and tags, plus any tree a ref names directly, which both loops already skip.

   Give `object_ids` an optional filter argument and use it in these two places. `check_result` still needs the full id list for `named_object`, and `known_items` does need every object. Nothing is lost. I have not measured the time saved.

   Grade: Efficient, minor

3. **`rehearse` copies back a push command that cannot work**

   `finish` in `tools/rehearse` (line 61) saves the stand-in's `push` file as `rehearsal-push`. Nothing reads it.
   - The commits it names exist only in the stand-in, which the same function then deletes.
   - TC-14 of e- needs the result as well as the command, so it cannot use this copy either.
   - It leaves a second push script beside the real one, and the "what to delete" list in the notes does not name it.

   Remove the line. c- asks only for the reports to be copied back. `rehearsal-notes` can stay as a preview for the owner, but it is missing from the delete list too. What is lost: a look at the command's form, which the real run writes again.

   Grade: Simple, minor

4. **A test line has no effect, and the comment above it claims more than the test shows**

   In `tools/check-plants`, `restore_table` (line 625) unlinks a file named `none` under `.cwf/`. The fixture never creates it, so the line does nothing. The group's comment says that no CwF checkout is in reach, but the checkout and the link to it stay where they were. What the test really shows is that the copied script works as its own process without the test's `PERL5OPT`.

   Remove the line and reword the comment. Nothing is lost.

   Grade: Simple, minor

5. **Two helpers in the tests repeat code that already exists**

   - `paths_for` (line 723) writes out the whole path table that `find_paths` in `tools/scrub` builds (about lines 212 to 214). If a path changes in the script, the kill tests for `restore` keep the old one without a warning. Move the table into a small function that takes the repository path, and call it from both.
   - `push_address` (line 163) and `push_address_of` (line 322) read the same setting, one from a working directory and one from a `.git` directory. Keep the second and pass it `"$repo/.git"`.

   Grade: Simple, minor

None of these blocks the rehearsal. Findings 1 and 3 remove code, 4 removes one line, and 2 and 5 are small edits.

```cwf-review
state: findings
findings: 5
summary: small cuts only: the scrub script copies git hooks and optional files this repository never uses, reads all file contents just to find commits, and saves a rehearsal push command that cannot work; the tests have one no-effect line and two repeated helpers
```