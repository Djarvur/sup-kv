---
phase: 08-performance
verified: 2026-11-29T10:16:33Z
status: passed
score: 20/20 must-haves verified
covered_files:
  - ".github/workflows/ci.yml"
  - ".github/workflows/scheduled.yml"
  - ".golangci.yml"
  - ".planning/PROJECT.md"
  - ".planning/REQUIREMENTS.md"
  - ".planning/ROADMAP.md"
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
  - "Makefile"
  - "cmd/sup-kv/broadcast_probe_test.go"
  - "cmd/sup-kv/examples_test.go"
  - "cmd/sup-kv/main_test.go"
  - "cmd/sup-kv/performance_test.go"
  - "cmd/sup-kv/readme_test.go"
  - "docs/API.md"
  - "docs/OPERATIONS.md"
  - "docs/PERFORMANCE.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "docs/adr/0003-dump-policy-unchanged.md"
  - "go.mod"
  - "internal/app/persist/codec.go"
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
covered_digest: "v4:sha256:5b85f7fd0684a98926b4672d519e9b828e04ef7aa6a750052d668543186ca4cc"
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
**Verified:** 2026-11-29T10:16:33Z
**Tree:** `ee9f2e45dd801a23f6096019e1754996c755ad59` (`master`)
**Status:** passed
**Re-verification:** Yes — stale-fingerprint regeneration against the final post-Phase-9 tree. The previous report was passed, 20/20, with no gaps. This pass found no regression.

## Evidence Scope

1. **Current-tree execution, not summary trust.** `make lint`, `make test`, `make buf-lint`, `make buf-breaking`, `make client-example`, darwin build/vet, `make bench-smoke`, and a complete `make perf` all exited 0 on this tree. Fresh uncached deterministic gates, the 100-run dumpNotify scenario, documentation guards, both perf skip paths, the tmpfs refusal, and the full red-runner also ran first-hand.
2. **Host conditions.** Intel i9-9980HK, 16 logical CPUs, 62.7 GiB RAM, Go 1.27.4, ext4/LVM over the workstation NVMe, race off for `make perf`. The CPU governor was `powersave`; load at the perf target's start was 1.64/2.01/2.20 and the individual rows logged loads from 2.50 to 5.07 on the one-minute average. Every threshold passed without relaxation or rerun.
3. **Published ledger provenance.** `docs/PERFORMANCE.md` is unchanged since `e16cdd8`; its rows remain the two green `make perf` runs recorded at `9cdc0f1`. The measurement implementations (`internal/stand/perf_test.go`, both core/API benchmark files, `internal/testutil/perf.go`, `perf_linux.go`, `ports.go`) are likewise unchanged since `e16cdd8`. This pass's green full `make perf` independently confirms those bounds on the final tree; it does not rewrite the ledger's historical measurements.
4. **Later-phase changes were re-adjudicated.** Phase 9 added a systemd CI job, changed the S-FAIL-15 status token to `implemented`, expanded OPERATIONS/API documentation, and changed only a comment in the replication core. The Phase 8 invariants still hold: CI contains no `make perf`/`SUPKV_PERF`, scheduled `make bench-smoke` remains threshold-free, the registry row still cites all three tests and both bounds, and no performance behavior changed. The old plan wording “workflows unchanged/only lint and test” and “keep `fixed-in-v1.1(PERF-02)`” is therefore superseded detail, not a current gap.
5. **Target media remains an accepted gap.** No eMMC/SD target device is attached. PERF-03 explicitly permits recording that gap; the ledger does so and labels its 14.36× row as workstation NVMe/ext4, not target-grade.
6. **Working-tree note.** The verifier changed no source file. The red-runner uses temporary copies/overlays and wrote only its normal untracked evidence directory. An unrelated Phase 1 verification report was modified externally during this session; it is not in this report's covered set and was left untouched.

## Goal Achievement

### Observable Truths

The 63 atomic `must_haves.truths` across the 11 plans are grouped into the same 20 verification truths used by the previous report. All 63 are accounted for below and in the per-plan audit.

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | One compiled const table owns every perf threshold; no env thresholds, threshold file, second defaults table, or consumer-retyped bound | VERIFIED | `internal/testutil/perf.go:44-82` is the sole threshold block. `TestPerfThresholdRelations` and the doc anchors passed fresh. The only perf env reads are the gate and dump-base selector. |
| 2 | Perf rows run only through the operator target: missing `SUPKV_PERF` names `make perf`; `-race` names the race build | VERIFIED | `RequirePerf` at `perf.go:93-101`. Both no-env and `SUPKV_PERF=1 -race` runs of the burst and fast-profile rows printed the expected SKIP and exited 0. `make test` stayed green. |
| 3 | `make perf` is Linux-only, serial, race-off, runs the real-binary perf rows and then the ordinary stand suite, and prints hardware blocks | VERIFIED | `Makefile:55-73` has the named Linux guard, `.tmp/perf`, `-p 1`, 30-minute perf timeout, three perf packages, then `env -u` functional stand line. Current run: seven perf rows passed; functional stand passed in 6.397 s. |
| 4 | Every perf run logs CPU, logical CPUs, RAM, load, OS/arch, Go, module/VCS, race, GOMAXPROCS, root disk and dump media | VERIFIED | `internal/testutil/perf_linux.go:59-85`; every current row logged the full block and `perf dump dir` line. `TestHardwareBlock`/`TestPerfDump*` passed. VCS is honestly `unknown` in test binaries; the ledger records the measured commit beside each block. |
| 5 | The 1000 writes/s distinct-key burst is an operator-runnable standing bound identical to the frozen red contract | VERIFIED | `TestPerfBurstDistinctKeys` calls frozen `redRunBurst`; `TestPerfBurstBoundsMatchRedContract` pins 990/s and 5 s. Current result: 1000.1 writes/s, 162.34 ms drain, 10 000 keys, 1 KiB, zero failed writes. Frozen hash and full red-runner 7/7 passed. |
| 6 | Perf dumps use the repository filesystem, expose media facts, and amplification refuses tmpfs/ramfs | VERIFIED | `Makefile:71-72` sets `.tmp/perf`; `PerfDumpDir` creates per-test subdirectories. Current `/dev/shm` probe failed by name with `SUPKV_PERF_DUMP_DIR` and `tmpfs`, as required. |
| 7 | A per-key index makes fresh-key write/apply paths key-local at any pending size | VERIFIED | `core.go:821-831`, insert `:2442`, guarded delete `:3462`, key-local reads `:1688`, `:3480-3501`. Fresh-key write/apply gates reported exactly 0 visits at 10 and 10 000 pending. |
| 8 | The one-pair-per-key invariant and all pending observables survive; stale deletion cannot evict a newer pair | VERIFIED | `TestCore_pendingIndexInvariant`, `Differential`, and `ProductionPaths` passed fresh, covering supersession, Ack/drain, remote displacement, eviction/suspension, re-learn and stale-record removal. Field/accessor contracts are at `core.go:816-829`, `:3354-3364`. |
| 9 | `PendingVisits` is a copying test seam, counts the five inspected loops, and is not published as a metric | VERIFIED | Counter contract `core.go:945-956`; accessor `:3363`. No metrics/adapter consumer exists. Repeated-key write inspected exactly 2; due-retry/discovery counts remain honest. |
| 10 | Inbound store-cost gates use exact operation vectors, not wall-clock ratios | VERIFIED | `TestCore_keyCountCostFlat` passed fresh: DataRequest = 1000 Version + 1000 Lookup; DataSync = 1000 Observe + 16 000 Version; whole-store methods zero, identical at 1 000/50 000 keys. Legal version-domain fixture assertion passed. |
| 11 | Idle/write/apply flatness is deterministic, and absent/live cost is measured back-to-back under `make perf` | VERIFIED | `TestCore_unackedCostFlat`, `notifyWriteCostFlat`, `applyRemoteCostFlat` passed fresh at zero visits. `TestPerfAbsentPeerWriteCost`: absent 2121 ns/op vs live 2303 ns/op, ratio 0.92 ≤ 2.0, both 0 visits/op at 10 000 pending 1 KiB records. |
| 12 | Snapshot replay carries only `Version`; both discard-path clones are gone; live writes still clone; allocation stays below 1 KiB | VERIFIED | `server.go:412-425` and `loop.go:250-268`; live clone remains at `loop.go:239`. `TestReplaySeamCarriesVersionOnlyRecord` and both adapter replay gates passed fresh, including the 60 KiB allocation bound. |
| 13 | DumpNotify uses synctest barriers with one bubble per run; chunk capacity/no-alias tests have teeth | VERIFIED | `sim_dump_test.go` has 4 scenario bubbles and 5 `synctest.Wait()` calls, with no sleep/Gosched/settle remnants. `-race -count=100` passed in 1.527 s. `TestChunkSyncEntries_capacityFollowsEntries` passed fresh. |
| 14 | One claim-while-held port allocator serves all four socket packages with disjoint bands, network-keyed claims, sysctl assertion and bounded retry | VERIFIED | `internal/testutil/ports.go:35-56,88-180,203-276`; all five adopter files delegate to it and both private registries are gone. Band, UDP/TCP, registry, immediate-bind, exhaustion and ephemeral-range tests passed fresh. |
| 15 | Default-profile latency is measured scheduled-to-completion on the real binary/filesystem with the documented state, rate and hot-key conditions | VERIFIED | `TestPerfDefaultProfileLatency` at `perf_test.go:261-360`; current p50 583.30 ms ≤ 750 ms, p99 1.072 s ≤ 1.5 s, 1000.1 writes/s, 10 000 × 1 KiB state, 100 hot keys, `--sync-interval=10m`, race off. |
| 16 | Amplification uses dump count × size over logical bytes, cross-checks process `write_bytes`, requires a healthy window, and records the target-media gap | VERIFIED | Current `TestPerfAmplification`: 15 dumps, 14 977 341 B final dump, 14 979 072 B/dump ≤ 16 475 075 B bound, 15 645 000 logical bytes, 14.36×, failures 0. Ledger gap at `docs/PERFORMANCE.md:165-172`. |
| 17 | Memory is modeled from one-copy streaming and three measured state points, with two 60 KiB tripwires and one percentile implementation | VERIFIED | `scheduler.go:228-235`, streamed `EncodeTo`, 64 KiB adapter writer. Current points: 1k×1 KiB RSS 28 999 680 B/peak 0.07×; 10k×1 KiB 71 864 320 B/0.00×; 1k×60 KiB 280 977 408 B/0.15×, inside 12×+256 MiB and 2× gates. `LatencyPercentiles` test passed. |
| 18 | Both confirmation profiles share one benchmark body; fast-profile bounds are executable; core benchmarks are in bench and bench-smoke | VERIFIED | `internal/grpcapi/bench_test.go:69-126,142-326`; current fast mean 2.880 ms ≤ 25 ms, p99 6.670 ms ≤ 100 ms, 822 samples. `make bench-smoke` passed and listed core, dump, UDP and both confirmation arms. |
| 19 | Harness failures are diagnosable; readiness budgets are classified; spawned children are capped; heavyweight doc walkthroughs are serialized | VERIFIED | `stand.go:432-515` stores/diagnoses exit status and preserves genuine SIGKILL `-1`; `main_test.go:66-108,436-465` has 30 s start/log budgets, 8-slot release-after-reap semaphore and dead-child first-poll diagnosis. Fresh kill/readiness and doc tests passed. |
| 20 | The ledger, registry, ripple docs, frozen evidence, runtime graph and CI threshold-free contract are intact on the final tree | VERIFIED | Five per-section hardware blocks/commands and all anchors passed; S-FAIL-15 at `docs/SPEC-DEVIATIONS.md:205` cites all three tests and 990/s + 5 s with status `implemented`; OPERATIONS links the ledger. Frozen hashes, both sed targets, red-runner 7/7 + both mutants killed, pinned lint/runtime hashes, lint/test/buf/client/darwin all passed. CI has no perf gate; scheduled bench-smoke remains. |

**Score:** 20/20 grouped truths verified; 63/63 atomic plan truths verified; 0 present-but-behavior-unverified.

### Required Artifacts

| Artifact | Expected | Status | Details |
| --- | --- | --- | --- |
| `internal/testutil/perf.go` | Sole threshold table and perf/race gate | VERIFIED | 137 lines; 11 threshold constants; only `SUPKV_PERF` and `SUPKV_PERF_DUMP_DIR` env reads. |
| `perf_linux.go`, `perf_other.go`, `race_on.go`, `race_off.go` | Hardware/media probes and race predicate | VERIFIED | Present, substantive, platform signatures agree; tests and darwin vet pass. |
| `internal/stand/perf_test.go` | Burst, default latency, amplification, memory and drift guard | VERIFIED | 823 lines; five rows, all executed green by current `make perf`. |
| `internal/app/repl/bench_test.go`, `retransmit_test.go` | Exact count gates and paired benchmark | VERIFIED | 680-line benchmark/gate surface plus compile-complete counting double; fresh gates green. |
| `internal/app/repl/core.go`, `pending_index_internal_test.go` | Per-key index, counter and invariants | VERIFIED | Two maintenance sites; 674-line invariant/differential/production-path proof. |
| `sim_dump_test.go`, `config_internal_test.go` | Deterministic scenario and chunk teeth | VERIFIED | Synctest-only sequencing; capacity/no-alias assertions; 100-run and fresh unit gates green. |
| `server.go`, `loop.go`, replay tests | Version-only replay seam | VERIFIED | Both production hops and both fail-first shape/allocation gates present; live clone preserved. |
| `internal/testutil/ports.go`, `ports_test.go` | Shared allocator | VERIFIED | 276-line implementation, 266-line tests, four bands and all adopter wrappers. |
| `internal/grpcapi/bench_test.go` | Two-profile benchmark and fast bound | VERIFIED | 400 lines; shared body, real default dump, in-memory fast arm, required metrics. |
| `stand.go`, `kill_and_reap_test.go`, `main_test.go`, doc tests | Diagnostics, budgets, serialization | VERIFIED | Current named tests and full packages pass; genuine kill assertion retained. |
| `docs/PERFORMANCE.md`, `cmd/sup-kv/performance_test.go` | Measurement ledger and drift guards | VERIFIED | 270-line ledger, 372-line guard; three named guards pass fresh. |
| `docs/OPERATIONS.md`, `docs/SPEC-DEVIATIONS.md`, `docs/API.md`, `.planning/PROJECT.md` | Ripple links and conditioned claims | VERIFIED | Memory summary links ledger; registry row closed; API links model; PROJECT carries fast-profile conditions. |
| `Makefile` | Perf and complete benchmark targets | VERIFIED | Current target shape and all bench/perf executions pass. |
| Frozen red tests, expectation table and runner | Mutation-sensitive standing evidence | VERIFIED | All three planning-time hashes reproduce; 7/7 rows and both mutants killed on current tree. |

**Artifacts:** 33/33 plan-declared artifact entries verified (grouped into 14 rows above).

### Key Link Verification

| From | To | Via | Status | Details |
| --- | --- | --- | --- | --- |
| `Makefile perf` | `internal/testutil/perf.go` | `SUPKV_PERF=1`, dump base, compiled thresholds | WIRED | Current full target exited 0. |
| `TestPerfBurstDistinctKeys` | frozen `redRunBurst` | direct helper/constants reuse | WIRED | Same generator; constant-drift guard green. |
| `TestPerfDefaultProfileLatency` | real binary, `/metrics`, real dump | stand pair, scheduled timestamps, percentile helper | WIRED | Current p50/p99/rate/drain logged. |
| `TestPerfAmplification` | metrics + dump stat + `/proc/<pid>/io` | baseline/final tuple | WIRED | Current raw inputs and 14.36× logged; tmpfs refusal verified. |
| `TestPerfMemoryPoints` | RSS metric + `/proc/<pid>/status` | three fresh pairs and forced-dump sampler | WIRED | Three current points and both ratios logged. |
| `trackLocalWrite`/`removePending` | `pendingByKey` | one insert, equality-guarded delete | WIRED | Invariant/differential/production-path tests green. |
| `notifyReplayedWrite` | adapter replay queue | version-only record | WIRED | Shape and allocation gates green; live path unchanged. |
| `TestPerfAbsentPeerWriteCost` | `PerfAbsentPeerRatio` | back-to-back `testing.Benchmark` arms | WIRED | Current ratio 0.92; zero visits in both arms. |
| `TestPerformanceDoc` | threshold consts | literals formatted from Go values | WIRED | Fresh guard passes on current ledger. |
| `docs/OPERATIONS.md` | `docs/PERFORMANCE.md#memory-model` | explicit link | WIRED | Current link at OPERATIONS:224. |
| `Makefile bench-smoke` | scheduled workflow | target invoked by name | WIRED | `scheduled.yml:78`; no thresholds or copied package list. |
| Red-runner sed targets | core timer gate + store version view | exact literal shapes | WIRED | Both targets present; full mutation stage green. |

**Wiring:** 12/12 representative connections verified; all 33 plan-declared key-link entries checked.

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Current Result | Status |
| --- | --- | --- | --- | --- |
| Burst row | achieved rate, drain | real gRPC open loop + unacked gauge | 1000.1 writes/s; 162.34 ms | FLOWING |
| Default latency | p50, p99, rate | scheduled-to-completion samples on real binary | 583.30 ms; 1.072 s; 1000.1/s | FLOWING |
| Amplification | dumps, bytes/dump, logical bytes | metrics, file stat, `/proc/<pid>/io` | 15; 14 979 072; 15 645 000; 14.36× | FLOWING |
| Memory points | logical, dump, RSS, peak | real processes, metrics, `/proc/<pid>/status` | 3 points; 60 KiB peak ratio 0.15× | FLOWING |
| Absent/live | ns/op, visits/op | real core, 10 000 pending records | 2121/2303 ns; ratio 0.92; 0/0 visits | FLOWING |
| Fast profile | mean, p50, p99, max | shared confirmation benchmark body | 2.880/2.615/6.670/9.715 ms; 822 samples | FLOWING |
| Hardware block | CPU/RAM/load/disk/build | `/proc`, runtime, build info | Full block on every row; ext4 NVMe; race off | FLOWING |
| Published ledger | historical measured rows | green `make perf` runs at `9cdc0f1` | Unchanged ledger; current threshold run independently green | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Standing gate | `make lint && make test` | exit 0; repl fresh 31.581 s, 93.2% coverage; other unchanged packages valid cache hits | PASS |
| Proto/public-client gates | `make buf-lint && make buf-breaking && make client-example` | exit 0 each | PASS |
| Darwin cell | `GOOS=darwin go build ./... && GOOS=darwin go vet ./...` | exit 0 each | PASS |
| Benchmark smoke | `make bench-smoke` | exit 0; all four packages and both profile arms listed | PASS |
| Full performance target | `make perf` | exit 0; 7 perf rows plus functional stand suite | PASS |
| Fresh deterministic gates | named repl/grpcapi/udprepl/testutil/stand tests with `-race -count=1` | all five packages ok, 1.037-2.720 s | PASS |
| DumpNotify stability | `go test -race -count=100 -run '^TestScenario_dumpNotify$' ./internal/app/repl/` | ok, 1.527 s | PASS |
| Documentation guards | performance/families/registry/operations/API/examples/README with `-race -count=1` | ok, 13.829 s | PASS |
| No-env skip | burst and fast rows without `SUPKV_PERF` | SKIP naming `make perf` | PASS |
| Race skip | both rows with `SUPKV_PERF=1 -race` | SKIP naming race build | PASS |
| Memory-backed dump refusal | `SUPKV_PERF=1 SUPKV_PERF_DUMP_DIR=/dev/shm ... TestPerfAmplification` | expected exit 1 naming tmpfs and `SUPKV_PERF_DUMP_DIR` | PASS |
| Frozen/mutation evidence | `bash scripts/red-runner` | 7 rows, 0 errors; control passed; both mutants killed | PASS |
| Doc-cited test linkage | every `TestPerf*` name in ledger checked with anchored `go test -list` | all six names exist | PASS |
| Frozen/config/runtime pins | three content hashes, two sed shapes, lint-body and first runtime require block hashes | all exact | PASS |

### Probe Execution

No conventional `scripts/*/tests/probe-*.sh` files are declared. The phase's executable probe is `scripts/red-runner`; its full current-tree run is recorded above. Its generated evidence is under `.planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101549Z/` and remains untracked.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
| --- | --- | --- | --- | --- |
| PERF-01 | 08-01, 08-03, 08-07, 08-08, 08-10, 08-11 | Write-latency model for both profiles | SATISFIED | Ledger model and disk cost; current default p50/p99 and fast mean/p99 inside bounds; doc guard green. |
| PERF-02 | 08-01, 08-06, 08-09, 08-10, 08-11 | 1000 writes/s distinct-key burst is a tested bound | SATISFIED | Frozen red row + perf twin + deterministic cadence test; current 1000.1/s and 162 ms drain; guarantee/non-guarantee text and registry closure present. |
| PERF-03 | 08-07, 08-10, 08-11 | Amplification measured on target media or gap recorded | SATISFIED | Current 14.36× workstation NVMe/ext4 measurement and per-dump bound; target eMMC/SD gap explicitly recorded. |
| PERF-04 | 08-07, 08-10, 08-11 | Memory model from stand measurements | SATISFIED | One-copy streaming derivation, three current points, both 60 KiB gates green, OPERATIONS links ledger. |
| PERF-05 | 08-02, 08-04, 08-05, 08-10, 08-11 | Absent-peer cost near live-peer, benchmark-proven | SATISFIED | Per-key index, zero-visit gates, replay allocation gate, current paired ratio 0.92 ≤ 2.0. |
| PERF-06 | 08-01, 08-03, 08-06, 08-08, 08-09, 08-10, 08-11 | `make perf` with thresholds and hardware descriptions | SATISFIED | Full current target green; one const table; per-section blocks/commands; CI remains perf-threshold-free. |

**Coverage:** 6/6 requirements satisfied. No ORPHANED requirement: REQUIREMENTS.md maps exactly PERF-01…PERF-06 to Phase 8, and the 11 plans collectively cover all six.

### Atomic Must-Haves Audit

| Plan | Truths | Artifacts | Key links | Prohibitions | Result |
| --- | ---: | ---: | ---: | ---: | --- |
| 08-01 | 6 | 7 | 3 | 5 | All verified; current `make perf` and gate/skip tests pass. |
| 08-02 | 5 | 2 | 3 | 5 | All verified; index/invariant/differential/production paths green. |
| 08-03 | 4 | 2 | 2 | 4 | All verified; 100 synctest runs and chunk teeth green. |
| 08-04 | 5 | 4 | 3 | 4 | All verified; version-only shape/allocation and live-copy preservation green. |
| 08-05 | 6 | 2 | 3 | 5 | All verified; exact vectors and paired current ratio green. |
| 08-06 | 6 | 2 | 3 | 5 | All verified; shared allocator and all adopters green. |
| 08-07 | 6 | 2 | 3 | 5 | All verified; current latency/amplification/memory rows green. |
| 08-08 | 5 | 2 | 3 | 4 | All verified; both profiles and benchmark targets green. |
| 08-09 | 5 | 4 | 2 | 5 | All verified; diagnostics, budgets, semaphore and serialization green. |
| 08-10 | 8 | 5 | 3 | 5 | All verified semantically; Phase 9 status-token supersession noted above. |
| 08-11 | 7 | 1 | 4 | 5 | All verified semantically; full current gate, perf, red and mutation evidence green. |
| **Total** | **63** | **33** | **33** | **52** | **63/63 truths; no failed artifact, link or prohibition.** |

### Later-Phase Disposition

| Earlier literal expectation | Current tree | Disposition |
| --- | --- | --- |
| CI workflows unchanged; CI runs only lint and `go test -race` | Phase 9 added systemd-unit verification | Superseded by approved later scope. No perf/threshold entered CI; scheduled bench-smoke remains. Not a PERF gap. |
| S-FAIL-15 keeps `fixed-in-v1.1(PERF-02)` | Phase 9 normalized closed registry statuses to `implemented` and updated the guard | Stronger closure state; all test citations and both bounds remain. Not a PERF gap. |
| No covered file changes after the phase gate | Phase 9 intentionally changed Makefile/docs/guards and a core comment | Re-verified here on `ee9f2e4`; no performance regression. |
| Target-grade amplification row | Target hardware still absent | Explicit D-03/PERF-03 accepted gap, documented in the ledger. |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| --- | --- | --- | --- | --- |
| — | — | `TBD`/`FIXME`/`XXX` in covered implementation/ledger files | None | No hits. |
| — | — | Stub or placeholder performance implementation | None | Measurement rows produce real process, metric, file and benchmark data. |
| — | — | Relaxed threshold or narrowed gate | None | Constants unchanged; complete current `make perf` passed. |
| — | — | New direct runtime dependency | None | First runtime require block still contains exactly gRPC and protobuf; pinned hash reproduces. |

No blocker anti-patterns.

### Advisory (New Scope, Unevidenced)

None. No new-scope concern was raised without deterministic evidence.

### Human Verification Required

None for this phase's acceptance. Every behavior-dependent truth has a passing named test or a current full `make perf` measurement. Attaching target eMMC/SD and replacing the recorded gap is future hardware work explicitly permitted by PERF-03/D-03; it does not make the current documentation-and-measurement phase `human_needed`.

### Deferred Items

None beyond the already accepted target-media measurement gap, which is recorded in `docs/PERFORMANCE.md` rather than deferred to another milestone phase.

### Gaps Summary

No gaps found. All six PERF requirements and all 63 atomic plan truths remain satisfied on the final tree. The stale fingerprint was regenerated after later phases changed covered files; the current full performance suite, deterministic suite, documentation guards, frozen evidence and mutation checks all pass.

## Verification Metadata

**Verification approach:** Goal-backward, re-verification of the previous 20 grouped truths against 63 atomic plan must-haves.
**Must-haves source:** All 11 Phase 8 PLAN.md files, REQUIREMENTS.md, CONTEXT/RESEARCH/PATTERNS/VALIDATION, and current code/evidence.
**Automated checks:** All executed checks passed; the sole intentional nonzero was the required tmpfs refusal probe.
**Human checks required:** 0.
**Fingerprint:** Computed through `gsd-tools.cjs query verification.fingerprint`; `covered_files` and `covered_digest` copied verbatim. The CLI automatically included all 22 plan/summary artifacts; 85 total files are covered.
**Source modifications:** None.

---

_Verified: 2026-11-29T10:16:33Z_
_Verifier: ZCode (gsd-verifier)_
