<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: implementation-exec   Task: 45
     Window start: 17ba155a022ced13232a182eb616a21de50d7288   Run key: 17ba155a022c-1798200479
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — minor; the fixture skips for EILSEQ and EINVAL only, and fails for the rest (Correct)
- best-practice-2: applied — minor; the doc comment names the refusal (Simple)
- best-practice-3: applied — minor; the same line as misalignment-1. The number is corrected, not dropped, as the rest of the document has them (Correct)
- best-practice-4: applied — minor; each of the two comments names the other function (Simple)

# Best-practice review: Task 45, implementation-exec

First round, so there is no prior report. I had no shell, so nothing was run: no tests, linter or fuzzing. The findings come from reading the diff, the current tree and the source documents.

## Sources consulted

All nine listed directories could be enumerated. I read the files that bear on a Go bugfix with a binary format, a wire boundary and tests:

- `~/analysis/golang-best-practice/best-practice-analysis/`: `coding-best-practices.md`, `error-handling-requirements.md`, `error-handling-implementation.md`, `testing-requirements.md`, `testing-design.md`, `testing-implementation.md`, `api-design-requirements.md`, `api-design-design.md`, the opening parts of `api-design-implementation.md` and `performance-implementation.md`, `security-requirements.md`, `security-implementation.md`
- `~/analysis/software-design-best-practice/best-practice-analysis/`: `data.md`, `interfaces.md`, `simplicity.md`, `abstraction.md`, `existing-systems.md`, `design-for-change.md`, `validation.md`
- `~/analysis/requirements-best-practice/best-practice-analysis/software.md`
- `~/analysis/agentic-saas-platform-go-postgres-bulma-llm-best-practice/best-practice-analysis/`: `go-conventions.md`, `testing-conventions.md`, `documentation-conventions.md`, `process-conventions.md`, `pitfalls.md`

I did not open the Perl, Postgres, Claude Code or product-development files. Judged by title, they do not apply to this changeset.

## What is consistent

- **One source of truth** (`data.md`): the separate 4000 and 4096 limits are gone. `MaxEntrySize` is a literal, but a build-time assertion ties it to `MaxPathLen` and the struct size (144 + 4095 + 1 = 4240), so the two cannot drift. A search of `cmd/` and `pkg/` for 4000, 4095, 4096, 4240 and 65535 finds no other path or entry-size limit in production code, apart from the memory guard in `RelativePath`.
- **No panic/recover as try/catch, no swallowed errors** (`error-handling-implementation.md`, `error-handling-requirements.md`): removing `validateLayout` and the discarding `recover` fixes exactly this anti-pattern.
- **Removal over abstraction** (`simplicity.md`, `coding-best-practices.md`): `WriteIoVecBatch`, the four iovec methods and `MaxPathLength` have no remaining Go references. Removing exported names without a deprecation step is acceptable at v0.x (`api-design-requirements.md`). The design promises a changelog note, which is not in this diff yet.
- **Validate the whole input before acting** (`interfaces.md`): `WriteSerialised` checks the full batch before writing any of it. `Walk` settles all unread places before it sends the first file.
- **Fuzzing input-handling code** (`testing-implementation.md`, `testing-conventions.md`): `FuzzScanReplyNames` checks properties. Its size oracle (`BESizeFromPathLen`) is independent of the production predicate (`len > MaxPathLen`).
- **Testing across the interface** (`software.md`): the tests run local, wire and shell transports over real trees.
- **`_ = unread.add(...)`** in `takeTooLong` discards an error, but the comment gives the reason and the lengths involved rule that error out. Not a finding.

## Findings

1. **The test fixture skips on any `mkdirat` error, so the main regression tests can pass without running**

   `writeLongFile` (`./pkg/long_path_test.go:47-48`) calls `t.Skipf("the file system refuses the name: ...")` for every error except `EEXIST`. That includes `EACCES`, `ENOSPC` and a bug in the fixture itself. `TestLongPathIsRecorded`, `TestTooLongPathIsUnread` and `TestPathBecomesTooLong` all use the helper with plain ASCII names, where a refusal is not normally expected. If it happens, `go test` still prints `ok` for the package.

   `testing-conventions.md` § "Report Database Tests That Did Not Run as Skipped, Never as `ok`" is written for databases, but the hazard is the same. The nearest precedent, `./pkg/unread_remote_test.go:179`, skips only in a test about names that are not plain ASCII.

   Suggested fix: skip only for the errno values that mean the name was refused (such as `EILSEQ` or `EINVAL`), and `t.Fatal` otherwise. While there, use `errors.Is(err, unix.EEXIST)` in place of `err != unix.EEXIST`. `error-handling-implementation.md` § "errors.Is" prefers it, and `./pkg/fsdedupe/fsdedupe_linux.go:116-118` already does this.

   Grade: Correct, minor

2. **The doc comment of `WriteSerialised` does not mention the new refusal**

   `WriteSerialised` is exported (`./pkg/temp_index_writer.go:198-203`) and is now the single enforcement point for "nothing is written that the loader refuses". It rejects the whole batch if one entry exceeds `format.MaxEntrySize`. The only mention is a comment inside the body.

   `interfaces.md` § "Comment an Interface With What It Does, and an Implementation With Why" and `api-design-requirements.md` § "What Documentation Must Communicate" ("What can go wrong") both put this in the doc comment. One sentence would do: an entry larger than `format.MaxEntrySize` fails the call, and nothing of the batch is written.

   Grade: Simple, minor

3. **The edited line in `docs/ARCHITECTURE.md` keeps a wrong line reference**

   The changeset edits line 61 of `./docs/ARCHITECTURE.md` but leaves `pkg/skiplist.go:39`. The `skiplistWrapper` type is now at line 35. The reference was already off by two, and removing two imports moved it further. Line 151 of the same file has the same reference.

   `documentation-conventions.md` § "Keep `CLAUDE.md` an Index, and Give Every Concept One Canonical Home" says to cite mutable documents by heading, never by line number. Applying that to source files is my extension. Dropping `:39` in both places is enough, since the type name is already given.

   Grade: Correct, minor

4. **The "long file becomes an unread place" rule is written twice, and only one copy points to the other**

   `takeTooLong` (`./pkg/walker_wire.go:237-247`) and `WireClient.ScanMetadata` (`./pkg/wire_client.go`, the new loop over `resp.Files`) each state the condition "longer than `MaxPathLen` and not a directory". They must agree. The second refuses names that JSON may have altered, precisely because the first would turn them into unread places. If `takeTooLong` changes alone, that guard could stop covering the names it exists for, and a real file could be reported as deleted.

   Two copies are below the Rule of Three, so extraction is not required. `go-conventions.md` § "Copy at the Second Use With a Marker; Extract at the Third" asks for a comment at both sites. `ScanMetadata` has one, though it names `Walk` rather than `takeTooLong`. `takeTooLong` has none. A one-line cross-reference there would meet the convention.

   Grade: Simple, minor

## Considered and not raised

- Several new tests match error substrings, where `go-conventions.md` prefers sentinel errors. The neighbouring tests match substrings the same way, and no caller branches on these errors, so sentinels would add parts nothing needs.
- `./CLAUDE.md:276` still names `validateLayout`. The plan deliberately leaves that file to the owner.

```cwf-review
state: findings
findings: 4
summary: No best-practice problem in the fix itself; four minor points: long-path test fixture skips on any mkdir error so regression tests can pass unrun, index writer's doc comment omits its new size refusal, a stale line number in the architecture doc, and a duplicated long-file rule lacking a cross-reference
```