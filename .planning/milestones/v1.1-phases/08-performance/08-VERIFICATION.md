---
phase: 08-performance
verified: 2026-11-29T12:58:06Z
status: passed
score: 20/20 must-haves verified
covered_files:
  - ".github/workflows/ci.yml"
  - ".github/workflows/scheduled.yml"
  - ".golangci.yml"
  - ".goreleaser.yaml"
  - ".planning/PROJECT.md"
  - ".planning/REQUIREMENTS.md"
  - ".planning/ROADMAP.md"
  - ".planning/STATE.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101549Z/go-test.json"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101549Z/summary.txt"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T112220Z/summary.txt"
  - ".planning/phases/03-transport/deferred-items.md"
  - ".planning/phases/04-protocol/deferred-items.md"
  - ".planning/phases/05-persistence/deferred-items.md"
  - ".planning/phases/06-api-and-semantics/deferred-items.md"
  - ".planning/phases/07-observability-and-configuration/deferred-items.md"
  - ".planning/phases/08-performance/08-01-PLAN.md"
  - ".planning/phases/08-performance/08-01-SUMMARY.md"
  - ".planning/phases/08-performance/08-02-PLAN.md"
  - ".planning/phases/08-performance/08-02-SUMMARY.md"
  - ".planning/phases/08-performance/08-03-PLAN.md"
  - ".planning/phases/08-performance/08-03-SUMMARY.md"
  - ".planning/phases/08-performance/08-04-PLAN.md"
  - ".planning/phases/08-performance/08-04-SUMMARY.md"
  - ".planning/phases/08-performance/08-05-PLAN.md"
  - ".planning/phases/08-performance/08-05-SUMMARY.md"
  - ".planning/phases/08-performance/08-06-PLAN.md"
  - ".planning/phases/08-performance/08-06-SUMMARY.md"
  - ".planning/phases/08-performance/08-07-PLAN.md"
  - ".planning/phases/08-performance/08-07-SUMMARY.md"
  - ".planning/phases/08-performance/08-08-PLAN.md"
  - ".planning/phases/08-performance/08-08-SUMMARY.md"
  - ".planning/phases/08-performance/08-09-PLAN.md"
  - ".planning/phases/08-performance/08-09-SUMMARY.md"
  - ".planning/phases/08-performance/08-10-PLAN.md"
  - ".planning/phases/08-performance/08-10-SUMMARY.md"
  - ".planning/phases/08-performance/08-11-PLAN.md"
  - ".planning/phases/08-performance/08-11-SUMMARY.md"
  - ".planning/phases/08-performance/08-CONTEXT.md"
  - ".planning/phases/08-performance/08-PATTERNS.md"
  - ".planning/phases/08-performance/08-RESEARCH.md"
  - ".planning/phases/08-performance/08-VALIDATION.md"
  - ".planning/phases/09-documentation-and-release/09-UAT.md"
  - ".planning/v1.1-MILESTONE-AUDIT.md"
  - "CHANGELOG.md"
  - "Makefile"
  - "cmd/sup-kv/archive_test.go"
  - "cmd/sup-kv/broadcast_probe_test.go"
  - "cmd/sup-kv/deviations_test.go"
  - "cmd/sup-kv/examples_test.go"
  - "cmd/sup-kv/main_test.go"
  - "cmd/sup-kv/multi_node_docs_test.go"
  - "cmd/sup-kv/performance_test.go"
  - "cmd/sup-kv/readme_test.go"
  - "docs/04-MULTI-NODE.md"
  - "docs/API.md"
  - "docs/OPERATIONS.md"
  - "docs/PERFORMANCE.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "docs/adr/0003-dump-policy-unchanged.md"
  - "docs/setup/release-procedure.md"
  - "go.mod"
  - "internal/app/persist/codec.go"
  - "internal/app/persist/doc.go"
  - "internal/app/persist/engine_test.go"
  - "internal/app/persist/scheduler.go"
  - "internal/app/persist/snapshot.go"
  - "internal/app/repl/bench_test.go"
  - "internal/app/repl/config_internal_test.go"
  - "internal/app/repl/core.go"
  - "internal/app/repl/pending_index_internal_test.go"
  - "internal/app/repl/retransmit_test.go"
  - "internal/app/repl/sim_dump_test.go"
  - "internal/app/storage/store.go"
  - "internal/config/config.go"
  - "internal/grpcapi/bench_test.go"
  - "internal/grpcapi/red_gate_test.go"
  - "internal/grpcapi/replay_seam_internal_test.go"
  - "internal/grpcapi/server.go"
  - "internal/grpcapi/wait_integration_test.go"
  - "internal/metrics/metrics.go"
  - "internal/metrics/rss_linux.go"
  - "internal/persistfile/dumpfile.go"
  - "internal/persistfile/fsops.go"
  - "internal/stand/kill_and_reap_test.go"
  - "internal/stand/perf_test.go"
  - "internal/stand/stand.go"
  - "internal/stand/stand_red_test.go"
  - "internal/testutil/bench.go"
  - "internal/testutil/bench_test.go"
  - "internal/testutil/perf.go"
  - "internal/testutil/perf_linux.go"
  - "internal/testutil/perf_linux_test.go"
  - "internal/testutil/perf_other.go"
  - "internal/testutil/perf_test.go"
  - "internal/testutil/ports.go"
  - "internal/testutil/ports_test.go"
  - "internal/testutil/race_off.go"
  - "internal/testutil/race_on.go"
  - "internal/udprepl/loop.go"
  - "internal/udprepl/replay_notify_internal_test.go"
  - "internal/udprepl/smoke_test.go"
  - "scripts/red-expectations.tsv"
  - "scripts/red-runner"
covered_digest: "v4:sha256:773fb5f6abbd343f744741f8e7c56750b44011ed39b786d829c0fd0d388101dc"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 20/20
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 8: Performance Verification Report

**Phase Goal:** Performance claims are measurements with documented conditions — the write-latency model, burst bound, disk amplification, memory model and absent-peer latency are documented and standing-tested.
**Verified:** 2026-11-29T12:58:06Z
**Tree:** `37f358ceca66b15b23977972d9adbcb0cf46385a` (`master`, post-v1.1.2 milestone audit)
**Status:** passed
**Re-verification:** Yes — final pre-archive refresh after the milestone audit, v1.1.2 release, scheduled acceptance, and pre-close acknowledgments/disclosure. The previous report was passed, 20/20, with no gaps. This pass found no regression.

## Evidence Scope

1. **Current artifacts re-read.** All 11 PLAN.md and 11 SUMMARY.md files, CONTEXT, RESEARCH, PATTERNS and VALIDATION were re-read. The plans, summaries, context, research and patterns are byte-identical to the prior verified tree; VALIDATION's only change is `status: draft` → `validated`. The same 63 atomic truths, 33 artifact entries, 33 key links and 52 prohibitions remain the contract.
2. **Current-tree execution.** `make lint`, `make test`, `make buf-lint`, `make buf-breaking`, `make client-example`, darwin build/vet, `make bench-smoke`, and a complete `make perf` all exited 0. Fresh deterministic gates, the 100-run dumpNotify scenario, current documentation guards, the frozen R-02 burst, both perf skip paths and the tmpfs refusal also ran first-hand.
3. **Performance code unchanged.** `Makefile`, `docs/PERFORMANCE.md`, the stand/perf benchmark implementations, threshold/hardware/port helpers, replication core, frozen red files and runner are byte-identical from `ee9f2e4` through this tree. Later commits changed acceptance comments, validation/audit/release records and non-performance documentation/tests, not the measured paths.
4. **Host conditions.** Intel i9-9980HK, 16 logical CPUs, 62.7 GiB RAM, Go 1.27.4, ext4/LVM over the workstation NVMe, race off for `make perf`. The governor was `powersave`. The host was busier than the prior pass: row load averages ranged from 7.69 to 11.22 on one minute. Every threshold passed without relaxation or rerun.
5. **Published ledger provenance.** `docs/PERFORMANCE.md` remains unchanged and still publishes the second of two green runs at `9cdc0f1`. This pass independently re-established every bound on the final tree. Its amplification was 15.32× because 16 dumps occurred in the window; the ledger's 14.36× row used 15 dumps. That is ordinary cadence variation, not contradictory evidence or a failed gate.
6. **Scheduled acceptance and release.** GitHub Actions run [46259552727](https://github.com/Djarvur/sup-kv/actions/runs/46259552727) at `b7f06a2` completed all seven jobs successfully, including bench-smoke, red-run with mutants, race-flake, nightly-stand, red-r01-x20 and both fuzz targets. Release run [46262169684](https://github.com/Djarvur/sup-kv/actions/runs/46262169684) at `f13f95f` also succeeded. The milestone audit records 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 flows, with no blockers.
7. **Red evidence without new planning writes.** To honor the instruction that only this report may change, the local red-runner was not invoked again because it creates planning evidence directories. Instead, the current frozen R-02 burst ran directly and passed; the checked-in `20261129T101549Z` evidence records 7/7 rows plus both mutants killed; the later scheduled red-run job is green; and all mutation-target sources plus the runner are byte-identical. The checked-in `20261129T112220Z` R-01 local miss remains disclosed as the adjudicated powersave/host condition, superseded for hosted acceptance by the green 20/20 scheduled job.
8. **Accepted hardware gap.** The milestone audit explicitly carries PERF-03's target eMMC/SD measurement as accepted tech debt. No target device is attached; the ledger labels its available-media row as workstation NVMe/ext4 and records the method/gap.
9. **Working-tree boundary.** Pre-existing pre-close edits to STATE, deferred-item ledgers and Phase 9 UAT/verification files were left untouched. This verifier changed no source or planning file other than `08-VERIFICATION.md`; perf output stayed in gitignored `.tmp/perf` and logs in `/tmp`.

## Goal Achievement

### Observable Truths

The 63 atomic `must_haves.truths` are grouped into the same 20 verification truths used by the previous report.

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | One compiled const table owns every perf threshold; no env thresholds, threshold file, second defaults table, or consumer-retyped bound | VERIFIED | `internal/testutil/perf.go:44-82` remains the sole 11-constant threshold block. `TestPerfThresholdRelations` and threshold-derived doc anchors passed fresh. |
| 2 | Perf rows run only through the operator target: missing `SUPKV_PERF` names `make perf`; `-race` names the race build | VERIFIED | `RequirePerf` at `perf.go:93-101`. Current no-env and `SUPKV_PERF=1 -race` runs printed the expected SKIPs and exited 0. |
| 3 | `make perf` is Linux-only, serial, race-off, runs real-binary perf rows and then the ordinary stand suite, with hardware blocks | VERIFIED | `Makefile:55-73` is unchanged. Current run passed all seven perf rows; the final threshold-free stand suite passed in 6.371 s. |
| 4 | Every perf run logs CPU, logical CPUs, RAM, load, OS/arch, Go, module/VCS, race, GOMAXPROCS, root disk and dump media | VERIFIED | `perf_linux.go:59-85` and all current row logs carry the full block plus dump path/fs/device. `TestHardwareBlock`/`TestPerfDump*` passed. |
| 5 | The 1000 writes/s distinct-key burst is a standing operator bound identical to the frozen red contract | VERIFIED | Current `TestPerfBurstDistinctKeys`: 1000.1 writes/s, 249.28 ms drain, 10 000 keys, 1 KiB, zero failed writes. Constant-drift guard and direct frozen R-02 burst passed. |
| 6 | Perf dumps use the repository filesystem, expose media facts, and amplification refuses tmpfs/ramfs | VERIFIED | Current dumps were ext4. `/dev/shm` failed by name with `SUPKV_PERF_DUMP_DIR` and `tmpfs`, as required. |
| 7 | A per-key index makes fresh-key write/apply paths key-local at any pending size | VERIFIED | `core.go:821-831`, insert `:2442`, guarded delete `:3462`, key-local reads `:1688`, `:3480-3501`. Current fresh-key gates reported exactly 0 visits at 10 and 10 000 pending. |
| 8 | The one-pair-per-key invariant and pending observables survive; stale deletion cannot evict a newer pair | VERIFIED | Current invariant, differential and production-path tests passed across supersession, Ack/drain, displacement, eviction/suspension, re-learn and stale-record removal. |
| 9 | `PendingVisits` is a copying test seam, counts the five inspected loops, and is not a published metric | VERIFIED | Counter/accessor contracts at `core.go:945-956`, `:3354-3364`; repeated-key write counted exactly 2; no metrics/adapter consumer. |
| 10 | Inbound store-cost gates use exact operation vectors, not wall-clock ratios | VERIFIED | Current key-count gate passed: DataRequest 1000 Version + 1000 Lookup; DataSync 1000 Observe + 16 000 Version; whole-store methods zero at both 1 000/50 000 keys. |
| 11 | Idle/write/apply flatness is deterministic, and absent/live cost is measured back-to-back under `make perf` | VERIFIED | Current zero-visit gates passed. Paired result: absent 2298 ns/op vs live 4029 ns/op, ratio 0.57 ≤ 2.0, both 0 visits/op at 10 000 pending 1 KiB records. |
| 12 | Snapshot replay carries only `Version`; discard-path clones are gone; live writes still clone; allocation stays below 1 KiB | VERIFIED | `server.go:412-425`, `loop.go:250-268`; live clone remains at `loop.go:239`. Current shape and 60 KiB allocation gates passed. |
| 13 | DumpNotify uses synctest barriers with one bubble per run; chunk capacity/no-alias tests have teeth | VERIFIED | Four scenario bubbles, five `synctest.Wait()` calls, no sleep/Gosched/settle remnants. Current `-race -count=100` passed in 2.295 s; chunk teeth passed. |
| 14 | One claim-while-held allocator serves all socket packages with disjoint bands, network-keyed claims, sysctl assertion and bounded retry | VERIFIED | `internal/testutil/ports.go` and all adopters unchanged. Current band, UDP/TCP, registry, immediate-bind, exhaustion and ephemeral-range tests passed. |
| 15 | Default-profile latency is sampled scheduled-to-completion on the real binary/filesystem under documented conditions | VERIFIED | Current p50 598.41 ms ≤ 750 ms, p99 1.089 s ≤ 1.5 s, 1000.1 writes/s, 10 000 × 1 KiB state, 100 hot keys, `--sync-interval=10m`, race off. |
| 16 | Amplification uses dump count × size over logical bytes, cross-checks `write_bytes`, requires a healthy window, and records the target-media gap | VERIFIED | Current 16 dumps, 14 977 479 B final dump, 14 979 072 B/dump ≤ 16 475 227 B, 15 645 000 logical bytes, 15.32×, failures 0. Accepted eMMC/SD gap remains explicit. |
| 17 | Memory is modeled from one-copy streaming and three measured points, with two 60 KiB tripwires and one percentile implementation | VERIFIED | Current RSS: 28 782 592 B (1k×1 KiB), 72 822 784 B (10k×1 KiB), 239 939 584 B (1k×60 KiB); 60 KiB ratio 3.90× and peak 0.28×, both inside bounds. Percentile test passed. |
| 18 | Both confirmation profiles share one benchmark body; fast bounds are executable; core benchmarks are in bench and bench-smoke | VERIFIED | Current fast mean 2.783 ms ≤ 25 ms, p99 5.341 ms ≤ 100 ms, 805 samples. Current bench-smoke listed every package and both profile arms. |
| 19 | Harness failures are diagnosable; readiness budgets are classified; spawned children are capped; doc walkthroughs are serialized | VERIFIED | Exit diagnosis/genuine SIGKILL `-1`, 30 s start/log budgets, 8-slot release-after-reap semaphore and dead-child first-poll diagnosis remain. Current package and fresh named tests passed. |
| 20 | Ledger, registry, ripple docs, frozen evidence, runtime graph, CI threshold-free contract, scheduled acceptance and release evidence are intact | VERIFIED | Five ledger blocks/commands and current doc guards passed; S-FAIL-15 cites all tests/bounds; frozen hashes and sed targets match; scheduled run 46259552727 and release run 46262169684 succeeded; no perf gate entered CI. |

**Score:** 20/20 grouped truths verified; 63/63 atomic plan truths verified; 0 present-but-behavior-unverified.

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/testutil/perf.go` | Sole threshold table and perf/race gate | VERIFIED | 137 lines; 11 constants; only gate/dump-base env reads. |
| `perf_linux.go`, `perf_other.go`, `race_on.go`, `race_off.go` | Hardware/media probes and race predicate | VERIFIED | Present; tests and darwin vet pass. |
| `internal/stand/perf_test.go` | Burst, latency, amplification, memory and drift rows | VERIFIED | 823 lines; all rows executed green by current `make perf`. |
| `internal/app/repl/bench_test.go`, `retransmit_test.go` | Exact count gates and paired benchmark | VERIFIED | Current deterministic gates and paired ratio green. |
| `core.go`, `pending_index_internal_test.go` | Index, counter and invariants | VERIFIED | Two maintenance sites; invariant/differential/production-path proofs green. |
| `sim_dump_test.go`, `config_internal_test.go` | Deterministic scenario and chunk teeth | VERIFIED | Current 100-run and capacity/no-alias gates green. |
| `server.go`, `loop.go`, replay tests | Version-only replay seam | VERIFIED | Both hops and allocation gate green; live clone preserved. |
| `ports.go`, `ports_test.go` | Shared allocator | VERIFIED | Four bands, five adopters, all allocator tests green. |
| `internal/grpcapi/bench_test.go` | Two-profile benchmark and fast bound | VERIFIED | Shared body; real default dump; current fast bound green. |
| `stand.go`, `kill_and_reap_test.go`, `main_test.go`, doc tests | Diagnostics, budgets, serialization | VERIFIED | Current tests and full packages green. |
| `docs/PERFORMANCE.md`, `performance_test.go` | Ledger and drift guards | VERIFIED | Unchanged 270-line ledger; current guards green. |
| OPERATIONS/API/SPEC-DEVIATIONS/PROJECT | Ripple links and conditioned claims | VERIFIED | Memory link, closed S-FAIL-15 row and profile conditions remain. |
| `Makefile` | Perf and complete benchmark targets | VERIFIED | Current full perf and bench-smoke passed. |
| Frozen red tests, TSV, runner and checked-in evidence | Mutation-sensitive standing evidence | VERIFIED | Hashes match; checked-in 7/7 + both mutants; current R-02 burst and scheduled red-run green. |
| Milestone audit, release and acceptance records | Pre-archive context | VERIFIED | Audit has no blockers; all seven scheduled jobs and v1.1.2 release succeeded. |

**Artifacts:** 33/33 plan-declared artifact entries verified, plus current acceptance/release evidence.

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `Makefile perf` | threshold table | env gate, dump base, compiled consts | WIRED | Full current target exited 0. |
| Perf burst | frozen `redRunBurst` | direct helper/constants reuse | WIRED | Current perf and direct red burst passed. |
| Default latency | real binary, metrics, real dump | scheduled timestamps and percentiles | WIRED | Current p50/p99/rate/drain logged. |
| Amplification | metrics, dump stat, `/proc/<pid>/io` | baseline/final tuple | WIRED | Current raw inputs and 15.32× logged; tmpfs refusal verified. |
| Memory points | RSS metric and `/proc/<pid>/status` | three fresh pairs and forced-dump sampler | WIRED | Three current points and ratios logged. |
| Pending insert/delete | `pendingByKey` | one insert and equality-guarded delete | WIRED | Current invariant/differential/production tests green. |
| Replay seam | adapter queue | version-only record | WIRED | Current shape/allocation gates green. |
| Paired absent/live test | `PerfAbsentPeerRatio` | back-to-back benchmark arms | WIRED | Current ratio 0.57; zero visits. |
| Performance doc guard | threshold consts | formatted literals | WIRED | Current guard green. |
| OPERATIONS | performance ledger | explicit memory-model link | WIRED | Current link at OPERATIONS:224. |
| Scheduled workflow | `make bench-smoke` and red evidence | target/job by name | WIRED | Run 46259552727 all jobs green. |
| Red mutation seds | core timer gate and store version view | exact literal shapes | WIRED | Targets present; checked-in and scheduled mutation stages green. |

**Wiring:** 12/12 representative connections verified; all 33 plan-declared links checked.

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Current Result | Status |
| --- | --- | --- | --- | --- |
| Burst | rate, drain | real open-loop gRPC + unacked gauge | 1000.1/s; 249.28 ms | FLOWING |
| Default latency | p50, p99, rate | scheduled-to-completion real-binary samples | 598.41 ms; 1.089 s; 1000.1/s | FLOWING |
| Amplification | dumps, bytes/dump, logical bytes | metrics, file stat, process IO | 16; 14 979 072; 15 645 000; 15.32× | FLOWING |
| Memory | logical, dump, RSS, peak | real processes, metrics, proc status | 3 points; 60 KiB peak 0.28× | FLOWING |
| Absent/live | ns/op, visits/op | real core at 10 000 pending | 2298/4029 ns; 0.57; 0/0 visits | FLOWING |
| Fast profile | mean, p50, p99, max | shared benchmark body | 2.783/2.654/5.341/5.861 ms; 805 samples | FLOWING |
| Hardware | CPU/RAM/load/disk/build | `/proc`, runtime, build info | Full blocks; ext4 NVMe; race off | FLOWING |
| Scheduled acceptance | seven job verdicts | GitHub Actions run 46259552727 | All success at `b7f06a2` | FLOWING |
| Release | workflow verdict | GitHub Actions run 46262169684 | Success at `f13f95f` | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Standing gate | `make lint && make test` | exit 0; repl fresh 47.389 s, 93.2% coverage | PASS |
| Proto/public-client gates | `make buf-lint && make buf-breaking && make client-example` | exit 0 each | PASS |
| Darwin cell | `GOOS=darwin go build ./... && GOOS=darwin go vet ./...` | exit 0 each | PASS |
| Benchmark smoke | `make bench-smoke` | exit 0; all four packages and both profiles | PASS |
| Full performance target | `make perf` | exit 0; seven perf rows plus functional stand | PASS |
| Fresh deterministic gates | named repl/grpcapi/udprepl/testutil/stand tests, `-race -count=1` | all five packages ok | PASS |
| DumpNotify stability | `-race -count=100` | ok, 2.295 s | PASS |
| Current doc guards | performance/families/registry/structure/operations/API/examples/README/multi-node | ok, 13.847 s | PASS |
| Frozen R-02 burst | `SUPKV_RED_TESTS=1 go test -race -count=1 -run '^TestRed_R02_burst$'` | ok, 17.358 s | PASS |
| No-env and race skips | burst and fast rows | named SKIPs, exit 0 | PASS |
| Tmpfs refusal | amplification on `/dev/shm` | expected exit 1 naming tmpfs and env var | PASS |
| Scheduled acceptance | GitHub Actions run 46259552727 | 7/7 jobs success | PASS |
| v1.1.2 release | GitHub Actions run 46262169684 | success | PASS |
| Frozen/config/runtime pins | three hashes, two sed shapes, lint/runtime block hashes | all exact | PASS |

### Probe Execution

The local red-runner was deliberately not rerun because it writes new planning evidence, which this task forbids. Its checked-in `20261129T101549Z/summary.txt` records all seven expectation rows OK, four controls passing and both mutants killed. The current direct R-02 burst passed, and scheduled run 46259552727's red-run job repeated the full expectation/mutation stage successfully. The later local R-01 miss in `20261129T112220Z/summary.txt` is disclosed, not hidden; the scheduled red-r01-x20 job is the authoritative hosted 20/20 acceptance and is green.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| PERF-01 | 08-01, 08-03, 08-07, 08-08, 08-10, 08-11 | Write-latency model for both profiles | SATISFIED | Ledger model/disk cost; current default and fast bounds green; doc guard green. |
| PERF-02 | 08-01, 08-06, 08-09, 08-10, 08-11 | 1000 writes/s distinct-key tested bound | SATISFIED | Current 1000.1/s and 249 ms drain; frozen red row, perf twin and cadence proof; guarantee/non-guarantee text. |
| PERF-03 | 08-07, 08-10, 08-11 | Amplification measured or gap recorded | SATISFIED | Current 15.32× available-media measurement and per-dump bound; accepted target eMMC/SD gap recorded in ledger and milestone audit. |
| PERF-04 | 08-07, 08-10, 08-11 | Memory model from stand measurements | SATISFIED | One-copy streaming model, three current points, both 60 KiB gates green. |
| PERF-05 | 08-02, 08-04, 08-05, 08-10, 08-11 | Absent-peer cost near live-peer, benchmark-proven | SATISFIED | Index, zero-visit gates, replay allocation gate and current paired ratio 0.57 ≤ 2.0. |
| PERF-06 | 08-01, 08-03, 08-06, 08-08, 08-09, 08-10, 08-11 | `make perf` with thresholds and hardware descriptions | SATISFIED | Full current target green; one const table; per-section blocks/commands; CI remains perf-threshold-free. |

**Coverage:** 6/6 satisfied. No ORPHANED requirement; REQUIREMENTS.md maps exactly PERF-01…PERF-06 to Phase 8.

### Atomic Must-Haves Audit

| Plan | Truths | Artifacts | Key links | Prohibitions | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| 08-01 | 6 | 7 | 3 | 5 | All verified; current perf/gate/skip tests pass. |
| 08-02 | 5 | 2 | 3 | 5 | All verified; index and invariant proofs pass. |
| 08-03 | 4 | 2 | 2 | 4 | All verified; 100 synctest runs and chunk teeth pass. |
| 08-04 | 5 | 4 | 3 | 4 | All verified; version-only shape/allocation and live-copy preservation pass. |
| 08-05 | 6 | 2 | 3 | 5 | All verified; exact vectors and current paired ratio pass. |
| 08-06 | 6 | 2 | 3 | 5 | All verified; allocator and adopters pass. |
| 08-07 | 6 | 2 | 3 | 5 | All verified; current latency/amplification/memory rows pass. |
| 08-08 | 5 | 2 | 3 | 4 | All verified; both profiles and benchmark targets pass. |
| 08-09 | 5 | 4 | 2 | 5 | All verified; diagnostics, budgets, semaphore and serialization pass. |
| 08-10 | 8 | 5 | 3 | 5 | All verified semantically; registry status remains `implemented`. |
| 08-11 | 7 | 1 | 4 | 5 | All verified semantically; full current gate/perf plus checked-in and scheduled red evidence. |
| **Total** | **63** | **33** | **33** | **52** | **63/63 truths; no failed artifact, link or prohibition.** |

### Pre-Archive Disposition

| Item | Current evidence | Disposition |
| --- | --- | --- |
| Milestone audit | `.planning/v1.1-MILESTONE-AUDIT.md`: 83/83 requirements, 9/9 phases, 8/8 integration, 8/8 flows; no blockers | Phase 8 remains passed. |
| PERF-03 target media | Audit and ledger carry accepted eMMC/SD gap; available-media method and measurements present | Accepted tech debt, not a phase gap. |
| Scheduled acceptance | Run 46259552727: all seven jobs success, including bench-smoke/red-run/race-flake/nightly-stand/R-01×20/fuzz | Standing acceptance green. |
| v1.1.2 release | Run 46262169684 success; audit records exact archive/checksum/SBOM/binary verification | Release evidence green. |
| Pre-close acknowledgments/disclosure | STATE, deferred ledgers and Phase 9 UAT acknowledge resolved flakes, manual boundaries and accepted debt | No hidden Phase 8 gap; files left untouched. |
| Historical local R-01 miss | Checked-in failed local summary remains disclosed; hosted 20/20 job is green | Adjudicated host condition, not a performance regression. |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| — | — | `TBD`/`FIXME`/`XXX` in covered implementation/ledger files | None | No hits. |
| — | — | Stub or placeholder measurement path | None | Current rows produce real process, metric, file and benchmark data. |
| — | — | Relaxed threshold or narrowed gate | None | Constants unchanged; complete current `make perf` passed under load. |
| — | — | New direct runtime dependency | None | First runtime require block still exactly gRPC + protobuf; pinned hash reproduces. |

No blocker anti-patterns.

### Advisory (New Scope, Unevidenced)

None.

### Human Verification Required

None for Phase 8 acceptance. Every behavior-dependent truth has a passing named test or current full `make perf` evidence. Target eMMC/SD measurement remains future hardware work explicitly accepted by PERF-03/D-03 and the milestone audit; it does not route this phase to `human_needed`.

### Deferred Items

None beyond the accepted target-media measurement gap. The milestone's v2 feature deferrals and Phase 9 manual boundaries do not absorb or reopen any Phase 8 deliverable.

### Gaps Summary

No gaps found. All six PERF requirements and all 63 atomic plan truths remain satisfied after the milestone audit, v1.1.2 release, scheduled acceptance and pre-close disclosure. The refreshed fingerprint covers 104 current files, including the acceptance/release/audit records and disclosed local red evidence.

## Verification Metadata

**Verification approach:** Goal-backward pre-archive re-verification of the prior 20 grouped truths against 63 atomic must-haves.
**Must-haves source:** All current Phase 8 plans/summaries, REQUIREMENTS, CONTEXT/RESEARCH/PATTERNS/VALIDATION, current code and acceptance evidence.
**Automated checks:** All executed checks passed; the sole intentional nonzero was the required tmpfs refusal.
**Human checks required:** 0.
**Fingerprint:** Computed through `gsd-tools.cjs query verification.fingerprint`; `covered_files` and `covered_digest` copied verbatim. The CLI automatically included all 22 plan/summary artifacts; 104 total files are covered.
**Files changed by verifier:** `.planning/phases/08-performance/08-VERIFICATION.md` only.

---

_Verified: 2026-11-29T12:58:06Z_
_Verifier: ZCode (gsd-verifier)_
