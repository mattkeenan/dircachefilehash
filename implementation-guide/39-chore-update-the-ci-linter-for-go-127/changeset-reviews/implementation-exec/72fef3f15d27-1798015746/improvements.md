<!-- CWF preserved changeset-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: implementation-exec   Task: 39
     Window start: 72fef3f15d278018cbbfa478a17b0d3f5012618d   Run key: 72fef3f15d27-1798015746
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; The `cache-dependency-path` input exists at v7.

I reviewed the changeset for reuse and minimality, treating the live files as the subject: `.github/workflows/ci.yml`, `BACKLOG.md`, `go.mod` and `f-implementation-exec.md`.

**What I checked**
- **Size of the change.** The only production change is four one-token version bumps in `./.github/workflows/ci.yml` (lines 17, 51, 59, 61). There are no new steps, scripts, inputs or files.
- **Missed or duplicate pins.** `ci.yml` is the only file under `.github/`. A search outside `CHANGELOG.md` and `implementation-guide/` finds the CI linter version and the versioned `setup-go` and lint-action references only there. The repo has no existing version file, such as `.tool-versions`, that the linter pin could reuse. Adding one would add a file for a single consumer.
- **Go version.** It still comes from `go.mod` through the existing `go-version-file` input, so 1.27.5 is not repeated.
- **The repeated `setup-go` step.** It appears twice, once per job. Both jobs need Go: test builds, and lint runs `go generate`. A shared composite action would add more than it saves for two uses.
- **Fewer edits.** Each of the four lines maps to the owner's request: the linter version, plus the two actions with the Node.js 20 warning. None can be dropped.
- **Test scripts.** The plan keeps them in scratch and does not commit them. That is right, since CI repeats the same steps.

The workflow change is minimal. The one finding is about the supporting backlog edit.

## Findings

1. **The backlog bullet edited here asks for caching that CI already has**

   `./BACKLOG.md` lines 223-224 (task "CI enhancements deferred in Task 19") propose module/build caching through the `actions/setup-go` cache. This task only takes the version out of that bullet. Its own implementation plan says `setup-go` already has a build cache, keyed on `go.mod` in v7 instead of `go.sum`. The workflow sets no `cache` input, so that cache is the action's default behaviour. I took this from the plan's reading of the action's source and did not read that source myself.

   Dropping the bullet through `backlog-manager` would be simpler than rewording it, and would stop a later task from re-adding what exists. The removal loses only the note about keying on `go.sum`. If that still matters, narrow the bullet to it: set `cache-dependency-path: go.sum`, after checking that v7 still has that input. `BACKLOG.md` is not in the changeset I was given; I read it in the working tree.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 1
summary: the CI workflow change is minimal and duplicates nothing; the backlog bullet reworded alongside it still proposes setup-go build caching that the action already does by default, so it could be dropped or narrowed to the cache key
```