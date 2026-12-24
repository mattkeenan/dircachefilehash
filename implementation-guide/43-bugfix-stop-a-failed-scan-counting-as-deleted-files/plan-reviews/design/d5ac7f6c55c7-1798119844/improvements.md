<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: improvements   Phase: design   Task: 43
     Window start: d5ac7f6c55c7b37c9bad64dacebf04d1b3ae691c   Run key: d5ac7f6c55c7-1798119844
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- improvements-1: applied — minor; the same change as robustness-1 (Simple)
- improvements-2: applied — minor; os.Stat has worked by then, so every error of the chain check counts as unread, and the check that asks only for the final target goes straight to EvalSymlinks (Correct)

# Improvements review, design plan, Task 43, round 2

## What I read
- **In full:** the c- plan, the prior plans a- and b- (both written), the changeset file, and my lens's round 1 report (its marker names improvements). In the code: `pkg/scan.go`, `scan_symlinks.go`, `comparison_sink.go`, `wire_handler.go`, `wire_client_shell.go` and `walker_wire.go`.
- **Not supplied:** any source history (`plan_source_paths`). No finding needs it.
- **Not run:** any experiment, as those need fixture files. Both findings come from reading the code.

## Round 1 findings
- **1 (symlinked root through `dcfh remote`): settled.** D5 resolves the root, and AC6 has the case. Finding 1 below is about a smaller way to do it, which the new D8 makes possible.
- **2 (`sha1sum` on stdin): declined, and I accept the reason.** Undoing two escapes is less change than one command per path with failure markers.
  - One point from it was not answered: a file named `-` at the root is hashed as stdin by `sha1sum -- -`. That fault exists today and is outside this goal, so it belongs in the backlog at most.
- **3 (ignore rule below an unread place): settled.** D3, b- and AC9 agree, and the sink no longer asks the ignore manager.

## Assessment
The core is still the smallest design I found that meets b-. The other round 2 additions earn their place:
- The second look with `/.` after `EACCES` costs one system call per unread directory, and stops one foreign mount point from marking its whole parent as unread.
- Refusing file names with a newline is smaller than making them safe for every login shell.
- Failing on the place `.` during parsing is needed, because the ignore filter runs afterwards.

## Findings

1. **The remote root can use the look that D8 already defines, instead of `EvalSymlinks`**

   Where: D5, "A root behind a symlink", and D8.

   I proposed `EvalSymlinks` in round 1, when D8 used a plain `os.Stat`. D8 now looks at the root with `/.` added. That look follows a symlink, and it fails for a root that is missing, a file, or not enterable. If `walkOne` looks at the root in the same way, it sees a directory and goes on. `os.ReadDir` on the unresolved path follows the link, and so do the looks at the paths below it. `hashOne` already works with the unresolved root.

   What to do: put the root look into one small function that the local walk and `walkOne` both call, and drop the `EvalSymlinks` step from D5. Build the path by appending the string, as `filepath.Join` removes the `/.`.

   What it gains: one mechanism for the root instead of two, the same judgement on both sides (NFR3), and no cold start of the hash cache. What it loses: `EvalSymlinks` pins the target for the session, so a link that is switched between scan and hashing would be noticed less well. The local walk has the same limit today.

   Grade: Simple, minor

2. **Wrapping `ELOOP` in `checkSymlinkChain` is not needed, and can turn a readable target into "gone"**

   Where: D1, "Symlinks": "The loop that `checkSymlinkChain` finds itself wraps `ELOOP`".

   The plan itself says that `os.Stat` has met any real loop before. So this error is left only for a link that changes during the scan, or for a false loop. A false loop is possible, because the function joins targets by text (`filepath.Join(filepath.Dir(currentPath), target)`), which resolves `..` differently from the kernel below a followed directory symlink.

   Example: `d` links to `sub/e`, and `sub/e/l` links to `../d/l`. The kernel goes from `d/l` to `sub/d/l`, which may be a real directory. The function goes from `d/l` to `d/l` and reports a loop. With `ELOOP` that means "gone", so `update` drops the entries below it. The same textual step can also end in a false `ENOENT`, with the same result.

   What to do:
   - Drop the `ELOOP` wrapping. The error then counts as unread, which is the careful side that D1 prefers.
   - In the non-strict modes, skip the loop and go straight to `filepath.EvalSymlinks`. The loop decides nothing there: its result is thrown away unless it fails. This removes the false `ENOENT` for these modes too.
   - In the strict modes the false `ENOENT` remains. Since `os.Stat` has just succeeded, the design could count any error of the chain check as unread. A link removed in between would then be kept, with a warning, until the next update.

   What it loses: the "gone" answer for a link that turns into a loop between two system calls. The next update corrects that.

   Grade: Correct, minor

```cwf-review
state: findings
findings: 2
summary: round 1 findings are settled; the remote root could reuse the local root check instead of resolving symlinks separately, and treating the symlink-chain checker's own loop error as gone is unneeded and can drop entries below a readable link
```