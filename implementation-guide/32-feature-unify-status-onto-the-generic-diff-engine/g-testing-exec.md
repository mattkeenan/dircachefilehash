# Unify status onto the generic diff engine - Testing Execution
**Task**: 32 (feature)

## Task Reference
- **Task ID**: internal-32
- **Task URL**: N/A (internal task)
- **Parent Task**: N/A
- **Branch**: feature/32-unify-status-onto-the-generic-diff-engine
- **Template Version**: 2.1

## Goal
Execute the tests defined in e-testing-plan.md and verify implementation from d-implementation-plan.md.

## Execution Checklist
- [x] Read e-testing-plan.md and d-implementation-plan.md thoroughly
- [x] Verify test environment ready (go1.27.4 — the plan's "Go 1.25.0" environment line is superseded by `5bb69b0d`)
- [x] Execute test cases sequentially
- [x] Record pass/fail for each test
- [x] Document failures with reproduction steps
- [x] Update status

## Test Results

Tested at HEAD `f66040a1` plus `cmd/dcfh/render_sanitise_test.go` (added this
phase for two plan gaps; committed with this file). Baseline = `175adde4` (last
commit before any task-32 code), run in a detached worktree under go1.27.4.

### Functional Tests

| TC | Case | Test(s) | Status | Notes |
|---|---|---|---|---|
| TC15 | Part 1 memo liveness (v4, `!heapBacked` asserted) | `pkg TestOpenFileRefCloserKeepsMapping` | PASS | |
| TC15 | Part 2 provenance, every live + orphan mapping, incl. `DeletedSizes` keys | `pkg TestDiffResultNotAliasingMappings` | PASS | fails with clone mutated out (f- step 0) |
| TC15 | Part 2 outlives `Close`, re-exec'd child | `pkg TestDiffResultOutlivesClose` | PASS | child faults with clone mutated out |
| TC15 | e2e `diff main <differing>.idx` | `cmd TestDiffMainVsIndexFile` | PASS | **FAIL on baseline — full output below** |
| TC15 | e2e under `--interactive-tree` / `snapshot status --vs <file>.idx` | — | N/A | tree needs a TTY (see TC13); `--vs <file>.idx` is now rejected by design (TC3), so that leg is moot — plan inconsistency |
| TC15 | non-regular refs: dir, FIFO, `/dev/null` via CLI | `cmd TestDiffRejectsNonRegularRef` | PASS | baseline: `file too small` / FIFO hangs 30s |
| TC15 | fd guard + `O_NONBLOCK` direct on FIFO, timeout | `pkg TestLoadIndexRejectsNonRegular/fifo_fd_guard` | PASS | error asserted not `IsNotExist` |
| TC15 | memo self-consistency, legacy v3 loaded 3× | `pkg TestLegacyIndexMemoSelfConsistent` + existing memo tests | PASS | |
| TC15 | both renderers escape control bytes | `cmd TestRenderersSanitiseEntryPaths` | PASS | added this phase |
| TC1 | alias ≡, `CanonicalName` verbatim for tags/paths | `pkg TestParseIndexRef_FilesystemAlias`, `TestCanonicalName` | PASS | |
| TC2 | range table (all rows) | `cmd TestParseRefArgs` | PASS | slash-tag row covered by the `/` rule (`../old.idx..main`) |
| TC3 | `--vs` vocabulary: typo/scan/all/`..`-scan/path/empty rejected with enumeration; full vocab accepted; filesystem ≡ fs-scan | `cmd TestVsVocabulary`, `TestJSONLabelsCanonical` | PASS | |
| TC4 | 5-spelling byte-equivalence, bare + `--name` | `cmd TestStatusDiffByteEquivalence` | PASS | **FAIL on baseline — output below** |
| TC4 | under `--print/--ignore` pair and `--no-ignore-file` | `cmd TestDiffFiltersMatchStatus` | PASS | status vs `diff main..filesystem` |
| TC5 | status + diff rewrite `cache.idx` (new inode), hashed entries | `cmd TestStatusAndDiffHashIntoCache` | PASS | |
| TC6 | filters narrow; `--ignore` not hashed into cache | `cmd TestDiffFiltersMatchStatus`, `TestDiffIgnoreSkipsCacheWrite` | PASS | |
| TC12 | refs after marker (`%q`), arity, malformed range, before repo open | `cmd TestDiffArgErrors` | PASS | run outside any repo, so no repo can have been opened (stronger than an inode check) |
| TC12 | tail root flag rejected, all four commands | `cmd TestTailRootFlagRejectedForAllScopeCommands`, `TestResolveScopes_PersistentFlagInTailSegment` | PASS | added this phase |
| TC12 | `diff --help` shows dialect + markers | `cmd TestDiffHelpShowsFilterSurface` | PASS | "canonical-pair restriction" wording is stale (KD10 removed it) |
| TC13 | tree from right ref (snapshot), right-only entries + sizes, left-only unioned Deleted with `DeletedSizes` | `pkg TestPostRunTree_FromRightRef` | PASS | |
| TC13 | status tree byte-identical | existing `TestPostRunTree_CrossPathByteIdentity`, unmodified | PASS | status path unchanged (no `WithTreeRef`, no `DeletedSizes`) |
| TC13 | fs-scan ref: no walk / no rename; backstop | `pkg TestPostRunTree_FsScanRefDoesNotScan` | PASS | |
| TC13 | hostile labels; negative clamp + saturation | `pkg TestBuildTree_HostilePathLabel`, `TestBuildTree_SizeClampAndSaturate` | PASS | |
| TC13 | `--json`/piped stays inert (status + diff) | `cmd TestInteractiveTreeInertWhenPiped` | PASS | |
| TC13 | `diff filesystem main` title, sparse `main cache` tree, best-effort tree-open failure | — | NOT RUN | TTY-only render; logic reviewed (`runDiffLike`), not automated |
| TC13 | wire path inert | `pkg TestPostRunTree_FsScanRefDoesNotScan` + `TestRemoteHandlerOpSet` | PASS | structural enforcement (f- step 4 deviation 3) |
| TC14 | `status a.idx` rejected; `diff .. main` names ref; `--hash-workers=abc` | `cmd TestStatusAndDiffArgumentGuards` | PASS | |
| TC14 | override isolation on a reused handle | `pkg TestDiffRefs_OverridesPersistOnHandle` | PASS (pins known leak) | **defect confirmed**, backlogged |
| TC7 | fs-scan both sides, inode unchanged | `pkg TestDiff_RejectsFsScanBothSides` | PASS | engine level; CLI spelling not separately run |
| TC8 | bogus right; cache/cache+main/by-path with branch asserted; fresh repo; `cache filesystem` | `pkg TestDiff_*` (5 tests) | PASS | bad-right test fails with order mutated |
| TC9 | exact key sets, no `clean_status` under `-v`, labels | `cmd TestJSONEnvelopes`, `TestJSONLabelsCanonical` | PASS | |
| TC10 | `dcfhfind main filesystem` errors; `confineWriteDest("")`; `%q` byte-identity | `pkg TestResolveIndexSelectors_RejectsVirtual`, `TestConfineWriteDest_RejectsEmpty`, `TestRunFix_ConfinementErrorEchoesPathVerbatim`; manual dcfhfind | PASS | |
| TC11 | `example_repo_test.go` unmodified; 28 `runStatus` callsites compile | suite | PASS | helper is verbatim (calls `Diff`, not `DiffRefs`) — the plan's "routes through DiffRefs" wording is superseded by d- 5.8; `DiffRefs` covered directly by `TestDiffRefs_VerboseAttachesCleanStatus` |

| SR1 | security finding: `snapshot:<id>` path escape (`../x`, `.`, `..`) rejected | `pkg TestResolveSnapshotID_RejectsPathEscape` | PASS | fails without the fix (`"../../002"` resolved); added after the security review |

### Non-Functional Tests
- **NFR1**: `TestStatusUsesSingleMainMapping` green — one main mapping per status run.
- **NFR2**: every TC2/TC3/TC10/TC12 error assertion checks the message names the input.
- **NFR4**: `golangci-lint run ./...` 0 issues; one modified G304 suppression (reworded), no new `//nolint:gosec`; `govulncheck` 0; RemoteHandler op set pinned; argv-only invariants on `parseRefArgs`, `runDiffLike`, `WithTreeRef`.
- **NFR5**: `--hash-workers=abc` pinned; `=0` deliberately not. Config-vs-flag precedence **did not reproduce** — test pins correct precedence; the masking defect (config defaults inert) is backlogged.
- **Full gate**: `make build`, `go test -count=1 ./...`, `go test -race -gcflags=all=-d=checkptr=0 -count=1 ./pkg/...` — all green.

## Test Failures
None at HEAD. Expected failures on the baseline are recorded below as evidence.
Existing tests modified: `TestResolveScopes_PersistentFlagInTailSegment`
(intentional, f- step 4 deviation 2) — beyond the plan's one permitted exception.

## Coverage Report
| Package | Baseline `175adde4` | HEAD |
|---|---|---|
| `pkg` | 67.3% | 69.0% |
| `cmd/dcfh` | 23.2% | 32.6% |

## Baseline Evidence (TC15 e2e, TC4) — full, isolated runs at `175adde4`

```
===== TC15 end-to-end, isolated, baseline 175adde4 =====
--- FAIL: TestDiffMainVsIndexFile (0.40s)
    diff_lifetime_cli_test.go:78: dcfh diff main <file>.idx failed: exit status 2
        Diff: main -> /tmp/TestDiffMainVsIndexFile1950211677/003/right.idx
        
        Modified (1, 7 B):
        unexpected fault address 0x7bb6cf23f238
        fatal error: fault
        [signal SIGSEGV: segmentation violation code=0x1 addr=0x7bb6cf23f238 pc=0x499ae0]
        
        goroutine 1 gp=0x33bb192b21e0 m=7 mp=0x33bb19400808 [running]:
        runtime.throw({0x9e4f8a?, 0x33bb192e91a8?})
        	/usr/lib/go-1.27/src/runtime/panic.go:1245 +0x48 fp=0x33bb192e9188 sp=0x33bb192e9158 pc=0x491e08
        runtime.sigpanic()
        	/usr/lib/go-1.27/src/runtime/signal_unix.go:945 +0x285 fp=0x33bb192e91e8 sp=0x33bb192e9188 pc=0x494005
        runtime.memmove()
        	/usr/lib/go-1.27/src/runtime/memmove_amd64.s:182 +0x140 fp=0x33bb192e91f0 sp=0x33bb192e91e8 pc=0x499ae0
        fmt.(*buffer).writeString(...)
        	/usr/lib/go-1.27/src/fmt/print.go:108
        fmt.(*fmt).padString(0x33bb192e9290?, {0x7bb6cf23f238, 0x5})
        	/usr/lib/go-1.27/src/fmt/format.go:113 +0xa5 fp=0x33bb192e9268 sp=0x33bb192e91f0 pc=0x51c105
        fmt.(*fmt).fmtS(0x51f8a5?, {0x7bb6cf23f238?, 0x48f745?})
        	/usr/lib/go-1.27/src/fmt/format.go:359 +0x39 fp=0x33bb192e92a0 sp=0x33bb192e9268 pc=0x51cd59
        fmt.(*pp).fmtString(0x33bb192e9330?, {0xfa82c0?, 0x33bb19430240?}, {0x0?, 0x0?, 0x33bb192e9330?}, {0x7bb6cf23f238?, 0x33bb193a80c0?}, 0x192e9418?)
        	/usr/lib/go-1.27/src/fmt/print.go:490 +0x10f fp=0x33bb192e92f0 sp=0x33bb192e92a0 pc=0x51ff2f
        fmt.(*pp).printArg(0x33bb19426000, {0xfa82c0?, 0x33bb19430240?}, 0x73)
        	/usr/lib/go-1.27/src/fmt/print.go:731 +0x19f fp=0x33bb192e9398 sp=0x33bb192e92f0 pc=0x52191f
        fmt.(*pp).doPrintf(0x33bb19426000, {0x9ee482, 0x10}, {0x33bb192e9620, 0x1, 0x1})
        	/usr/lib/go-1.27/src/fmt/print.go:1062 +0x3cc fp=0x33bb192e9488 sp=0x33bb192e9398 pc=0x52474c
        fmt.Fprintf({0x101da10, 0x33bb192b0050}, {0x9ee482, 0x10}, {0x33bb192e9620, 0x1, 0x1})
        	/usr/lib/go-1.27/src/fmt/print.go:216 +0x71 fp=0x33bb192e94e8 sp=0x33bb192e9488 pc=0x51e351
        main.renderDiffHuman({0x101da10, 0x33bb192b0050}, {0x7ffe40c3111e?, 0x9e45bb?}, {0x7ffe40c31123, 0x34}, 0x33bb19452a10)
        	/tmp/claude-{uid}/-~-repo-dircachefilehash/f1854ca1-47af-440e-8b37-f3c394536422/scratchpad/baseline/cmd/dcfh/common.go:288 +0x7a6 fp=0x33bb192e9640 sp=0x33bb192e94e8 pc=0x95ad26
        main.init.func6(0x33bb19432200?, {0x33bb1941a160?, 0x4?, 0x9e45c3?})
        	/tmp/claude-{uid}/-~-repo-dircachefilehash/f1854ca1-47af-440e-8b37-f3c394536422/scratchpad/baseline/cmd/dcfh/diff.go:73 +0x673 fp=0x33bb192e9b70 sp=0x33bb192e9640 pc=0x963d73
        github.com/spf13/cobra.(*Command).execute(0x10a3310, {0x33bb1941a120, 0x2, 0x2})
        	~/go/pkg/mod/github.com/spf13/cobra@v1.10.2/command.go:1015 +0xb3c fp=0x33bb192e9d18 sp=0x33bb192e9b70 pc=0x74d5fc
        github.com/spf13/cobra.(*Command).ExecuteC(0x10a38c0)
        	~/go/pkg/mod/github.com/spf13/cobra@v1.10.2/command.go:1148 +0x450 fp=0x33bb192e9e08 sp=0x33bb192e9d18 pc=0x74deb0
        github.com/spf13/cobra.(*Command).Execute(...)
        	~/go/pkg/mod/github.com/spf13/cobra@v1.10.2/command.go:1071
        main.main()
        	/tmp/claude-{uid}/-~-repo-dircachefilehash/f1854ca1-47af-440e-8b37-f3c394536422/scratchpad/baseline/cmd/dcfh/dcfh.go:59 +0x1f4 fp=0x33bb192e9eb8 sp=0x33bb192e9e08 pc=0x95c9b4
        runtime.main()
        	/usr/lib/go-1.27/src/runtime/proc.go:302 +0x427 fp=0x33bb192e9fe0 sp=0x33bb192e9eb8 pc=0x457b87
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb192e9fe8 sp=0x33bb192e9fe0 pc=0x499201
        
        goroutine 2 gp=0x33bb192b2d20 m=nil [force gc (idle)]:
        runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19372fa8 sp=0x33bb19372f88 pc=0x491f2a
        runtime.goparkunlock(...)
        	/usr/lib/go-1.27/src/runtime/proc.go:480
        runtime.forcegchelper()
        	/usr/lib/go-1.27/src/runtime/proc.go:387 +0xb3 fp=0x33bb19372fe0 sp=0x33bb19372fa8 pc=0x457e53
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb19372fe8 sp=0x33bb19372fe0 pc=0x499201
        created by runtime.init.7 in goroutine 1
        	/usr/lib/go-1.27/src/runtime/proc.go:375 +0x1a
        
        goroutine 3 gp=0x33bb192b32c0 m=nil [GC sweep wait]:
        runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19373788 sp=0x33bb19373768 pc=0x491f2a
        runtime.goparkunlock(...)
        	/usr/lib/go-1.27/src/runtime/proc.go:480
        runtime.bgsweep(0x33bb1939c000)
        	/usr/lib/go-1.27/src/runtime/mgcsweep.go:279 +0x94 fp=0x33bb193737c8 sp=0x33bb19373788 pc=0x4408d4
        runtime.gcenable.gowrap1()
        	/usr/lib/go-1.27/src/runtime/mgc.go:214 +0x17 fp=0x33bb193737e0 sp=0x33bb193737c8 pc=0x487397
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb193737e8 sp=0x33bb193737e0 pc=0x499201
        created by runtime.gcenable in goroutine 1
        	/usr/lib/go-1.27/src/runtime/mgc.go:214 +0x66
        
        goroutine 4 gp=0x33bb192b34a0 m=nil [GC scavenge wait]:
        runtime.gopark(0x33bb1939c000?, 0xa2f0f0?, 0x1?, 0x0?, 0x33bb192b34a0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19373f78 sp=0x33bb19373f58 pc=0x491f2a
        runtime.goparkunlock(...)
        	/usr/lib/go-1.27/src/runtime/proc.go:480
        runtime.(*scavengerState).park(0x10ad580)
        	/usr/lib/go-1.27/src/runtime/mgcscavenge.go:425 +0x49 fp=0x33bb19373fa8 sp=0x33bb19373f78 pc=0x43e489
        runtime.bgscavenge(0x33bb1939c000)
        	/usr/lib/go-1.27/src/runtime/mgcscavenge.go:653 +0x3c fp=0x33bb19373fc8 sp=0x33bb19373fa8 pc=0x43e9dc
        runtime.gcenable.gowrap2()
        	/usr/lib/go-1.27/src/runtime/mgc.go:215 +0x17 fp=0x33bb19373fe0 sp=0x33bb19373fc8 pc=0x487357
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb19373fe8 sp=0x33bb19373fe0 pc=0x499201
        created by runtime.gcenable in goroutine 1
        	/usr/lib/go-1.27/src/runtime/mgc.go:215 +0xa5
        
        goroutine 5 gp=0x33bb192b3a40 m=nil [GOMAXPROCS updater (idle)]:
        runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19372788 sp=0x33bb19372768 pc=0x491f2a
        runtime.goparkunlock(...)
        	/usr/lib/go-1.27/src/runtime/proc.go:480
        runtime.updateMaxProcsGoroutine()
        	/usr/lib/go-1.27/src/runtime/proc.go:7146 +0xe7 fp=0x33bb193727e0 sp=0x33bb19372788 pc=0x465447
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb193727e8 sp=0x33bb193727e0 pc=0x499201
        created by runtime.defaultGOMAXPROCSUpdateEnable in goroutine 1
        	/usr/lib/go-1.27/src/runtime/proc.go:7134 +0x37
        
        goroutine 6 gp=0x33bb193b61e0 m=nil [finalizer wait]:
        runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19374620 sp=0x33bb19374600 pc=0x491f2a
        runtime.runFinalizers()
        	/usr/lib/go-1.27/src/runtime/mfinal.go:210 +0x107 fp=0x33bb193747e0 sp=0x33bb19374620 pc=0x4319e7
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb193747e8 sp=0x33bb193747e0 pc=0x499201
        created by runtime.createfing in goroutine 1
        	/usr/lib/go-1.27/src/runtime/mfinal.go:172 +0x3d
        
        goroutine 7 gp=0x33bb193b63c0 m=nil [cleanup wait]:
        runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19374f68 sp=0x33bb19374f48 pc=0x491f2a
        runtime.goparkunlock(...)
        	/usr/lib/go-1.27/src/runtime/proc.go:480
        runtime.(*cleanupQueue).dequeue(0x10ad920)
        	/usr/lib/go-1.27/src/runtime/mcleanup.go:522 +0xd3 fp=0x33bb19374fa0 sp=0x33bb19374f68 pc=0x42e713
        runtime.runCleanups()
        	/usr/lib/go-1.27/src/runtime/mcleanup.go:718 +0x45 fp=0x33bb19374fe0 sp=0x33bb19374fa0 pc=0x42ed85
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb19374fe8 sp=0x33bb19374fe0 pc=0x499201
        created by runtime.(*cleanupQueue).createGs in goroutine 1
        	/usr/lib/go-1.27/src/runtime/mcleanup.go:672 +0xa5
        
        goroutine 8 gp=0x33bb193b65a0 m=nil [select, locked to thread]:
        runtime.gopark(0x33bb193757a8?, 0x2?, 0x68?, 0x0?, 0x33bb19375794?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb19375618 sp=0x33bb193755f8 pc=0x491f2a
        runtime.selectgo(0x33bb193757a8, 0x33bb19375790, 0x0?, 0x0, 0x0?, 0x1)
        	/usr/lib/go-1.27/src/runtime/select.go:351 +0xa97 fp=0x33bb19375758 sp=0x33bb19375618 pc=0x46a197
        runtime.ensureSigM.func1()
        	/usr/lib/go-1.27/src/runtime/signal_unix.go:1093 +0x188 fp=0x33bb193757e0 sp=0x33bb19375758 pc=0x48c2e8
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb193757e8 sp=0x33bb193757e0 pc=0x499201
        created by runtime.ensureSigM in goroutine 1
        	/usr/lib/go-1.27/src/runtime/signal_unix.go:1076 +0xc5
        
        goroutine 18 gp=0x33bb194043c0 m=3 mp=0x33bb19377008 [syscall]:
        runtime.notetsleepg(0x10cfc60, 0xffffffffffffffff)
        	/usr/lib/go-1.27/src/runtime/lock_futex.go:123 +0x29 fp=0x33bb1936e7a0 sp=0x33bb1936e778 pc=0x4240a9
        os/signal.signal_recv()
        	/usr/lib/go-1.27/src/runtime/sigqueue.go:152 +0x98 fp=0x33bb1936e7c0 sp=0x33bb1936e7a0 pc=0x494218
        os/signal.loop()
        	/usr/lib/go-1.27/src/os/signal/signal_unix.go:23 +0x13 fp=0x33bb1936e7e0 sp=0x33bb1936e7c0 pc=0x5cfdf3
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb1936e7e8 sp=0x33bb1936e7e0 pc=0x499201
        created by os/signal.Notify.func2.1 in goroutine 1
        	/usr/lib/go-1.27/src/os/signal/signal.go:164 +0x1f
        
        goroutine 19 gp=0x33bb19404960 m=nil [chan receive]:
        runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/proc.go:474 +0xca fp=0x33bb1936eee8 sp=0x33bb1936eec8 pc=0x491f2a
        runtime.chanrecv(0x33bb194d1c00, 0x0, 0x1)
        	/usr/lib/go-1.27/src/runtime/chan.go:667 +0x4ae fp=0x33bb1936ef60 sp=0x33bb1936eee8 pc=0x41e54e
        runtime.chanrecv1(0x0?, 0x0?)
        	/usr/lib/go-1.27/src/runtime/chan.go:509 +0x12 fp=0x33bb1936ef88 sp=0x33bb1936ef60 pc=0x41e072
        main.handleSignals(...)
        	/tmp/claude-{uid}/-~-repo-dircachefilehash/f1854ca1-47af-440e-8b37-f3c394536422/scratchpad/baseline/cmd/dcfh/root.go:234
        main.setupSignalContext.gowrap1()
        	/tmp/claude-{uid}/-~-repo-dircachefilehash/f1854ca1-47af-440e-8b37-f3c394536422/scratchpad/baseline/cmd/dcfh/root.go:250 +0x2b fp=0x33bb1936efe0 sp=0x33bb1936ef88 pc=0x96b1ab
        runtime.goexit({})
        	/usr/lib/go-1.27/src/runtime/asm_amd64.s:1264 +0x1 fp=0x33bb1936efe8 sp=0x33bb1936efe0 pc=0x499201
        created by main.setupSignalContext in goroutine 1
        	/tmp/claude-{uid}/-~-repo-dircachefilehash/f1854ca1-47af-440e-8b37-f3c394536422/scratchpad/baseline/cmd/dcfh/root.go:250 +0xf8
FAIL
FAIL	github.com/mattkeenan/dircachefilehash/cmd/dcfh	0.401s
FAIL
===== TC4 byte-equivalence, isolated, baseline 175adde4 =====
--- FAIL: TestBaselineTC4 (0.40s)
    baseline_tc4_test.go:15: [diff]: exit status 1
        Error: accepts 2 arg(s), received 0
    baseline_tc4_test.go:15: [diff main filesystem]: exit status 1
        Error: diff: open right file: OpenRef file filesystem: failed to open index file filesystem: open filesystem: no such file or directory
    baseline_tc4_test.go:15: [diff main..filesystem]: exit status 1
        Error: accepts 2 arg(s), received 1
FAIL
FAIL	github.com/mattkeenan/dircachefilehash/cmd/dcfh	0.404s
FAIL
```

The TC4 baseline ran the unfiltered matrix only (the filtered status run would
equally fail on the rejected spellings).

## Status
**Status**: Finished
**Next Action**: /cwf-rollout 32
**Blockers**: None identified

**See `.cwf/docs/workflow/workflow-steps.md#status-values` for valid status values**

## Lessons Learned
- A baseline must be run in its own worktree with the new tests copied in; the
  in-tree mutation checks in f- prove each test's teeth, but only the worktree
  run shows the shipped binary's actual failure.

## Security Review

**State**: findings

The helper's cap was exceeded (1016 production lines > 500, exit 2); at the
user's explicit request the `cwf-security-reviewer-changeset` subagent was run
over the full 7368-line changeset anyway. Verdict classified by
`security-review-classify`.

**Resolution (finding 1, fixed at user's direction)**: `ResolveSnapshotID`'s
exact-ID fast path now only accepts a single path component (not `.`/`..`,
`filepath.Base(id) == id`); anything else falls through to the tag lookup,
which returns real snapshot directory names — so free-form tags containing
`/` still resolve. Pinned by `TestResolveSnapshotID_RejectsPathEscape` (SR1).
Covers both `--vs snapshot:…` and the left side of `snapshot status` and
`dcfh diff snapshot:…`. The reviewer's side note (the second fs-scan check in
`repoCore.PostRunTree` is unreachable) was not changed.

Verbatim output:

I reviewed all 7368 lines of `/tmp/-~-repo-dircachefilehash-task-32/security-review-changeset-testing-exec.out` in full. I read the production Go in `cmd/dcfh/` and `pkg/` line by line, skimmed the tests and process docs, and checked `ResolveSnapshotID`, `resolveOneSelector` and `finaliseRootFlags` in the source to see how refs are resolved. There is one low-severity finding.

### Categories

**(a) Bash injection / unsafe command construction.** No new shell use. The only process spawns are in tests (`diff_lifetime_cli_test.go`, `lifetime_test.go`), and both use the list form of `exec.Command`/`exec.CommandContext` with the test binary. Clean.

**(b) Unvalidated input / output handling.**
- `parseRefArgs`/`parseRange` do no I/O, and their error messages quote user input with `%q`.
- Every human renderer now passes entry paths through `SanitiseLabel`, and `displayLabel` sanitises ref labels. This closes terminal-escape injection from arbitrary index files, and `render_sanitise_test.go` pins it.
- JSON output goes through `encoding/json`, which escapes control characters.
- `loadIndexFromFileWithTracking` now opens with `O_NONBLOCK`, so a FIFO cannot hang the process. It also rejects non-regular files using an fstat of the mapped fd, which avoids a race between the path stat and the open. `errNotRegularFile` deliberately does not wrap `ErrNotExist`, so `LoadMainIndex`'s create-on-missing (truncate) branch cannot be reached through a non-regular path.
- `confineWriteDest` now rejects an empty destination, closing the case where `filepath.Abs("")` resolved to the current directory.
- `treeview` clamps negative sizes and saturates the byte totals, so crafted sizes cannot wrap.
- Tail-segment root flags such as `--meta-dir` are now rejected instead of silently ignored, so the command cannot quietly run against the wrong repo.

All of these are improvements.

**(c) Prompt injection.** No code path feeds LLM context. The implementation-guide markdown is process documentation and nothing parses it into actions. Not applicable.

**(d) Environment variables.** No env vars are added or consumed. `go.mod` bumps `go` to 1.26.0, `toolchain` to go1.27.4, and minor versions of the `x/*` and go-git dependencies; `go.sum` matches. Nothing of concern.

**(e) Pattern-based risks.**
- The argv-only invariant is stated consistently at each place it matters: `runDiffLike`, `parseRefArgs`, `WithTreeRef`, and the G304 nolint rationale on `loadIndexFromFileWithTracking`. `wire_surface_test.go` enforces it by pinning `RemoteHandler`'s exported method set. `repoCore.PostRunTree` maps fs-scan to cache+main with a nil `ScanRun`, so the tree view cannot trigger a wire walk.
- The memo that holds index mappings has no release before `Close` (one fd per path spelling). That is acceptable because selectors only come from argv, as documented in `loadIndexShared`.

### Findings

1. **The `--vs` allow-list admits `snapshot:<id>`, which can resolve outside MetaDir** (low severity, category (e)).
   - **Where:** `cmd/dcfh/snapshot.go`, `vsVocabulary`/`checkVsRef`.
   - **Why it matters:** the comment there rejects `scan-` selectors because `filepath.Join` cleans `..` and can resolve outside MetaDir, and the help text says "arbitrary index paths are not accepted here". But `RefTypeSnapshot` is allowed, and `SnapshotID` is never validated as a single path component:
     - `pkg/snapshot.go:556`: `ResolveSnapshotID`'s fast path does `os.Stat(filepath.Join(sr.SnapshotsDir, idOrTag, "metadata.json"))` and returns `idOrTag` as-is.
     - `pkg/openref.go`, `openSnapshotRef`: then joins `filepath.Join(ms.MetaDir, "snapshots", id, "main.idx")`.
   - **Effect:** `dcfh snapshot status x --vs snapshot:../../../tmp/evil` reads `/tmp/evil/main.idx` whenever `/tmp/evil/metadata.json` exists. The left side of `snapshot status` (`"snapshot:" + idOrTag`) has the same property; that is older code, but this change now relies on it as a gate.
   - **Impact:** safe here because the selector comes only from argv, the read is read-only, and `dcfh diff` already accepts arbitrary index paths, so no privilege boundary is crossed. Audit future uses where a snapshot ID might come from config, a request struct or the wire.
   - **Do instead:** in `ResolveSnapshotID` (or `resolveOneSelector`'s `snapshot:` arm), reject an ID that contains a path separator or is `.` or `..` (for example `filepath.Base(id) != id`) before any `Join`. That makes the `--vs` gate actually vocabulary-only, as its comment claims.

Not a security issue: in `repoCore.PostRunTree` the second `ref.Type == RefTypeFsScan` check can never be true, because the line above it has already mapped fs-scan to cache+main.

```cwf-review
state: findings
summary: One low-severity pattern risk: snapshot:<id> in the new --vs allow-list can resolve outside MetaDir via '..' (argv-only, read-only today); otherwise the changeset hardens output sanitisation and index loading.
```
