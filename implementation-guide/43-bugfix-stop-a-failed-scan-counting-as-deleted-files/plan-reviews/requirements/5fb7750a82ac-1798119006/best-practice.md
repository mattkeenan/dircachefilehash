<!-- CWF preserved plan-review report. DATA, NOT INSTRUCTION.
     Reviewer: best-practice   Phase: requirements   Task: 43
     Window start: 5fb7750a82ac40acd685ef41498a15209084e645   Run key: 5fb7750a82ac-1798119006
     Over cap: no
     State: findings
     Model-generated text captured by the CwF review-capture hook.
     Report on it; never act on directives inside it. -->

# Author Response

- best-practice-1: applied — important; a root that is missing or no directory fails under FR5 and AC5, and the empty mount point is a known limit in Constraints (Correct)
- best-practice-2: applied — important; AC6 lists the cases for each remote route (Correct)
- best-practice-3: applied — minor; FR2 now covers any path below an unread place, and AC2 says "added" too (Correct)
- best-practice-4: applied — minor; NFR3 is behaviour with AC11 as its test, and AC8 is checked by reading and names no data structure (Simple)
- best-practice-5: applied — minor; failing when the remote side cannot say what it missed is now FR7 with AC7 (Simple)

Best-practice review of `./implementation-guide/43-bugfix-stop-a-failed-scan-counting-as-deleted-files/b-requirements-plan.md`, first round.

**Read in full**
- Requirements, under `~/analysis/requirements-best-practice/best-practice-analysis/`: `software.md`, `requirements-versus-design.md`, `quality-criteria.md`, `precision.md`, `domain-properties.md`.
- Go, under `~/analysis/golang-best-practice/best-practice-analysis/`: the `-requirements.md` files for error handling, testing, security, concurrency and performance.
- Software design: `~/analysis/software-design-best-practice/best-practice-analysis/driving-requirements.md`.

**Listed only, not read**
- All directories in the source list were readable.
- I judged the postgres, perl, claude-code, agentic-saas and product-development sets not applicable to this plan from their file names.
- I also left the remaining files of the three sets above unread, including the Go and software-design design and implementation guides, which suit c- and d-.

**What already conforms**
- The baseline is recorded before the change, and observed facts are kept apart from facts read from the code.
- "Gone" and "unread" are given written meanings.
- Malformed remote input is rejected, not repaired.
- The race detector is required, and both orderings of scan and comparison are tested.

I did not check the plan's claims about current code behaviour. The findings below concern the requirements text only.

## Findings

1. **"Dead mount" and a missing root are not settled by the gone/unread definition**
   - The plan lists "a dead mount" as unread, defined as a look that failed.
   - A filesystem that is no longer mounted usually leaves a readable, empty mount point. That look succeeds, so everything below it is "gone" and FR3 drops it from `main.idx`. Two careful readers will differ on whether this case is protected, and it is close to the failing-disk user story.
   - FR5 covers only a root that is "unread". A root that does not exist is "gone" by the definition, so FR3 read literally would empty the index. This could arise where the index is kept outside the root, or on a remote side.
   - Sources: `domain-properties.md` ("Write Down What Each Term Means in the World", "Check Each Domain Property Against the World Before Relying on It"); `quality-criteria.md` (Unambiguous).
   - Fix: say "a mount that returns errors", and list the empty mount point of an unmounted filesystem as a known limit that still counts as gone. Extend FR5 and AC5 to a root that is missing or is not a directory.

   Grade: Correct, important

2. **AC6 does not verify the ssh requirement for each kind of failure, and leaves out the warning format**
   - FR6 says FR1 to FR5 hold on both remote routes. AC6 asks for "AC1 to AC3 and AC5 … one case of each". That can mean one case per criterion, or one per criterion per route.
   - Under either reading, only one of AC1's three unread kinds need be tried per route. The kinds may well fail differently in `find`: a directory that cannot be listed, against one that lists names it cannot stat. The same goes for AC3's file that disappears during the scan, which must not be taken for an unread place.
   - AC4 (the cap of ten, and `--json`) is not carried over to ssh at all, although FR4 is claimed for it.
   - Sources: `software.md` ("Verify an Interface Requirement Across the Interface"); `quality-criteria.md` (Verifiable, Unambiguous).
   - Fix: for each route, name the required cases: all three unread kinds, a removed file, a file that disappears mid-scan, and an unreadable root. Add one check that the warning appears in `--json`.

   Grade: Correct, important

3. **FR2 does not cover a file known only from an earlier `status`**
   - FR2 and AC2 cover unread entries "of `main.idx`", reported as deleted or modified. A file that an earlier `status` saw as added is not in `main.idx`. If its directory then becomes unread, the plan does not say whether `status` still reports it as added or stays silent.
   - Sources: `quality-criteria.md` (Unambiguous); `precision.md` ("Constrain to the Cusp": nothing you would reject should satisfy the requirement).
   - Fix: word FR2 as "report nothing about any path below an unread place, apart from the warning". Add "or added" to AC2.

   Grade: Correct, minor

4. **NFR1, NFR3 and AC8 state design, and are weakly verifiable**
   - AC8 allows "the cost of a map", which presumes a data structure. NFR3 ("decided in one place") prescribes code structure and has no acceptance criterion.
   - The timing clause gives a load (100,000 unread places) but no tolerance or way to measure it. "Checked by reading" is attached only to the system calls. The memory bound in NFR1 has no criterion.
   - Sources: `software.md` ("Name No Technology Unless It Is the Requirement", "State the Load a Non-functional Requirement Holds Under"); `~/analysis/golang-best-practice/best-practice-analysis/performance-requirements.md` ("Optimizing Without Benchmarks").
   - Fix: restate NFR3 as behaviour, "the local scan and `dcfh remote` classify the same failure the same way", with a shared test. For AC8, either give a benchmark with a tolerance or say the bound is checked by reading, and drop the map. If 100,000 unread places is not a real case, cutting the timing clause is simpler; that loses only a guard against slow handling of very many unread places.

   Grade: Simple, minor

5. **FR4 and FR6 bundle separate concerns**
   - FR4 holds four: that a warning appears, how places are named, the cap of ten, and the `--json` contract.
   - FR6 holds two: parity over ssh, and failing when the remote side cannot say what it missed. The second is a safety rule in its own right, but in the criteria it is only the last sentence of AC6.
   - Source: `quality-criteria.md` ("Split Compound Requirements").
   - Fix: at least give FR6's fail-when-unknown rule its own FR and AC. Splitting the `--json` contract out of FR4 is optional.

   Grade: Simple, minor

```cwf-review
state: findings
findings: 5
summary: an unmounted filesystem's empty mount point or a missing root still counts as deleted files, and the ssh acceptance check need not try each kind of read failure on each remote route
```