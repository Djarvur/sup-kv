---
phase: 02-stand-and-simulator-as-tests
verified: 2026-11-29T11:06:43Z
status: passed
score: 38/38 must-haves verified
covered_files:
  - ".github/workflows/ci.yml"
  - ".github/workflows/scheduled.yml"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-01-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-01-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-02-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-02-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-03-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-03-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-04-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-04-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-05-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-05-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-06-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-06-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-07-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-07-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-08-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-08-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-09-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-09-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-10-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-10-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-11-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-11-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-12-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-12-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-13-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-13-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-14-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-14-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-15-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-15-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-16-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-16-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-17-PLAN.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-17-SUMMARY.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-CONTEXT.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-DISCUSSION-LOG.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-PATTERNS.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-RESEARCH.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-REVIEW-DISPOSITION.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-REVIEW.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/02-VALIDATION.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261121T145156Z/go-test.json"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261121T145156Z/summary.txt"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261123T033923Z/go-test.json"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261123T033923Z/summary.txt"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101344Z/go-test.json"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101344Z/summary.txt"
  - "Makefile"
  - "cmd/sup-kv/broadcast_probe_test.go"
  - "cmd/sup-kv/examples_test.go"
  - "cmd/sup-kv/main.go"
  - "cmd/sup-kv/main_test.go"
  - "cmd/sup-kv/performance_test.go"
  - "cmd/sup-kv/readme_test.go"
  - "docs/OPERATIONS.md"
  - "docs/PERFORMANCE.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "internal/app/internal/simnet/simnet.go"
  - "internal/app/internal/simnet/simnet_ext_test.go"
  - "internal/app/internal/simnet/simnet_test.go"
  - "internal/app/internal/testutil/bench.go"
  - "internal/app/internal/testutil/rng.go"
  - "internal/app/persist/bench_test.go"
  - "internal/app/persist/codec.go"
  - "internal/app/persist/codec_test.go"
  - "internal/app/persist/engine.go"
  - "internal/app/persist/engine_blocking_test.go"
  - "internal/app/persist/engine_test.go"
  - "internal/app/persist/fuzz_dump_test.go"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_00_accepted_with_tombstone"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_01_accepted"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_02_generation_fault"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_03_generation_fault"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_04_per_record_discard"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_05_generation_fault"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_06_generation_fault"
  - "internal/app/persist/testdata/fuzz/FuzzDumpDecode/seed_07_per_record_discard"
  - "internal/app/repl/bench_test.go"
  - "internal/app/repl/config_internal_test.go"
  - "internal/app/repl/core.go"
  - "internal/app/repl/decision_coverage_test.go"
  - "internal/app/repl/retransmit_test.go"
  - "internal/app/repl/sim_chaos_test.go"
  - "internal/app/repl/sim_dump_test.go"
  - "internal/app/repl/sim_scenario_test.go"
  - "internal/app/repl/testdata/chaos-seeds.txt"
  - "internal/app/storage/doc.go"
  - "internal/app/storage/prop_small_space_test.go"
  - "internal/app/storage/store.go"
  - "internal/grpcapi/bench_test.go"
  - "internal/grpcapi/gate.go"
  - "internal/grpcapi/gate_test.go"
  - "internal/grpcapi/red_gate_test.go"
  - "internal/grpcapi/replay_seam_internal_test.go"
  - "internal/grpcapi/server_test.go"
  - "internal/grpcapi/wait_integration_test.go"
  - "internal/grpcapi/watch.go"
  - "internal/grpcapi/watch_senderr_test.go"
  - "internal/metrics/metrics.go"
  - "internal/persistfile/dumpfile.go"
  - "internal/persistfile/fsops.go"
  - "internal/persistfile/fsops_test.go"
  - "internal/persistfile/open_seed_test.go"
  - "internal/persistfile/red_value_limit_test.go"
  - "internal/persistfile/snapshot.go"
  - "internal/stand/kill_and_reap_test.go"
  - "internal/stand/perf_test.go"
  - "internal/stand/persist_test.go"
  - "internal/stand/stand.go"
  - "internal/stand/stand_buffers_test.go"
  - "internal/stand/stand_delete_test.go"
  - "internal/stand/stand_form_test.go"
  - "internal/stand/stand_metrics_test.go"
  - "internal/stand/stand_nondarwin_test.go"
  - "internal/stand/stand_red_test.go"
  - "internal/stand/stand_test.go"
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
  - "internal/udprepl/bench_test.go"
  - "internal/udprepl/codec.go"
  - "internal/udprepl/decode_negative_test.go"
  - "internal/udprepl/fuzz_decode_test.go"
  - "internal/udprepl/loop.go"
  - "internal/udprepl/replay_notify_internal_test.go"
  - "internal/udprepl/reuseport_darwin.go"
  - "internal/udprepl/reuseport_other.go"
  - "internal/udprepl/smoke_test.go"
  - "internal/udprepl/socket.go"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_00_valid_hello"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_01_valid_data_replication"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_02_valid_tombstone"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_03_valid_ack"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_04_valid_data_request"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_05_valid_data_sync"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_06_corruption_undecodable"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_07_corruption_bad_crc"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_08_corruption_undecodable"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_09_corruption_undecodable"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_10_corruption_wrong_proto_version"
  - "internal/udprepl/testdata/fuzz/FuzzDecode/seed_11_corruption_undecodable"
  - "scripts/red-expectations.tsv"
  - "scripts/red-runner"
covered_digest: "v4:sha256:63d4ef25040050a1e39185f2af9b95ff2fc6c26b18189f6ce527e6b2ad5fcd99"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 38/38
  gaps_closed: []
  gaps_remaining: []
  regressions: []
  note: "Stale-fingerprint regeneration on master ee9f2e4. The previous report covered a7ed021; Phase 9 subsequently changed covered inputs including Makefile, ci.yml, executable docs, core/store documentation and darwin socket reuse. All code-tree gates below were re-evaluated. No new local count=20 pass is claimed: TEST-11's recorded acceptance remains cited and the scheduled race-flake job is the standing repetition owner."
---

# Phase 02: Stand and Simulator as Tests — Verification Report

**Phase Goal:** The review's verdict is reproducible by machine — every claimed miss (recovery, burst) and every Critical finding is pinned by an automated test on real sockets or a hardened simulator, RED where the code is wrong. The tests are expected to fail against v1.0 code; that is the point — Critical findings get failing tests before fixes, and Phases 3–5 turn them green.

**Verified:** 2026-11-29T11:06:43Z

**Status:** passed

**Re-verification:** Yes — stale-fingerprint regeneration over the current final tree, `ee9f2e4`. No gap closure was pending; the prior report was `passed` 38/38.

**Evidence scope:** all 17 PLAN/SUMMARY pairs, REQUIREMENTS.md TEST-01…TEST-16, CONTEXT/RESEARCH/PATTERNS, review and validation records, committed red evidence, and fresh executions on this tree. The host remained on `powersave`; no governor change was made. The fresh full red-runner passed R-01 as well as every other row. The maintainer-approved 03-12/03-13 host-speed disposition remains recorded for future local misses.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | A real-socket stand spawns the real binary over loopback UDP + gRPC on Linux, and CI runs it with `-race`. | VERIFIED | `internal/stand/stand.go` builds `cmd/sup-kv` once, probes broadcast fatally on Linux, owns process lifecycle and uses the shared claim-while-held port allocator. `ci.yml` retains the explicit `go test -race ./internal/stand/` step. Fresh red-runner exercised the full stand package. |
| 2 | F9: an empty-disk node recovers 10 000 × 1 KiB keys within the derived nightly bound. | VERIFIED | `TestStand_emptyDiskRecovery` selects 10 000 keys, 1 KiB values and documented timers under `SUPKV_STAND_NIGHTLY=1`; the bound remains `N/rate + margin`. Recorded 02-11 evidence: 10 000 keys in 55.6 s inside 85 s. Default-scale scenario passed fresh today. |
| 3 | F9b/R-01: pure-resync recovery is pinned by the documented bound; red on v1.0 and green after the Phase 3 flip. | VERIFIED | `TestRed_R01_pacedSync20k` derives `2×sync_interval + N/sync_response_rate + margin`, restarts A to remove pending state, and uses real sockets. Committed `20261121T145156Z` records red; fresh `20261129T101344Z` records pass in 41.71 s. The scheduled `red-r01-x20` job owns 20/20 documented-scale repetition. |
| 4 | F14/R-03: the replaced node stays closed until the full listing, never overwrites the peer value, answers `AlreadyExists` after listing, and takes a greater version. | VERIFIED | Gate-level and stand-level tests assert the full observable PROTO-01 contract. Committed red evidence records both failures; fresh red-runner passed both (stand 3.59 s). Flip: `a44e661`. |
| 5 | The 1000 writes/s × 15 s burst over 10 000 distinct keys pins ≥990 writes/s and an empty unacked set after the send window. | VERIFIED | `TestRed_R02_burst` keeps the open-loop schedule, measures the send window separately from drain, and asserts the 5 s drain bound. Committed red evidence records 27.8 writes/s; fresh red-runner passed in 15.89 s. |
| 6 | F2c is pinned by an automated stand test, including the fixed behavior and positive boundary. | VERIFIED | Current `TestStand_oversizeKeyF2c` asserts `InvalidArgument` for key-bound rejection, `ResourceExhausted` for transport-envelope rejection, no record on either node or B's dump, and successful replication of the maximum key/value boundary. Fresh pass. |
| 7 | No stand socket test silently skips on Linux; the darwin cell carries a named loud report. | VERIFIED | Zero `Skipf` in `internal/stand`; probe miss and build failure are fatal. `TestPlatform_darwinReplicationUntested` passes while reporting the limitation and checks the build-tag boundary. Darwin vet and test-binary compile passed fresh. |
| 8 | R-01 fails against v1.0 with recorded evidence. | VERIFIED | `red-evidence/20261121T145156Z/summary.txt`: expected red, observed `fail,run`, verdict OK. |
| 9 | R-02 unacked-set cost and burst drain fail against v1.0. | VERIFIED | Same committed summary records both R-02 rows red; the detailed output names the drain timeout and 27.8 writes/s burst. |
| 10 | R-03 fails against v1.0 at gate and stand levels. | VERIFIED | Same summary records `want Unavailable, got OK` at gate level and `got NotFound` on the stand. |
| 11 | P-01 fails against v1.0 at process and engine levels. | VERIFIED | Same summary records both P-01 rows red; tests prove the dump contains the confirmed record before reopen loses it. |
| 12 | Every red test skips without `SUPKV_RED_TESTS=1`, keeping normal gates green. | VERIFIED | All seven bodies begin with the env gate; `make test` passed, and the runner exports the gate itself. |
| 13 | `scripts/red-runner` asserts the expectation table from `go test -json`, records evidence, and rejects mismatches. | VERIFIED | Fresh full run checked exactly seven rows with zero errors and wrote `20261129T101344Z/{go-test.json,summary.txt}`. The table is all `green` after the Phase 3–5 flips. |
| 14 | `TestChaos_convergence` is mutation-sensitive: both named mutants die on fixed corpus seeds while controls pass. | VERIFIED | Fresh runner stage: four controls passed; `sync-without-tombstones` and `periodic-sync-disabled` were both killed on corpus seed `848612892191557850`; source tree stayed clean. |
| 15 | Simulator `Cluster.Delete` replicates a tombstone and no-op deletes burn no version. | VERIFIED | `TestSim_Delete_replicatesTombstone` passed in the fresh uncached simnet suite; peer tombstone, `ErrNotFound`, zero-record return, write-log and counter assertions are active. |
| 16 | `Cluster.ReplaceNodeWithState` restarts with preserved state. | VERIFIED | `TestSim_ReplaceNodeWithState_preservesState` passed; seeded replacement retains exact records and plain `ReplaceNode` provides the empty-boot control. |
| 17 | The simulator enforces and counts a per-node incoming-datagram budget. | VERIFIED | `TestSim_recvBudget_refusesAndCounts` passed: one delivery accepted, two refused and counted, two sender entries remain unconfirmed. |
| 18 | The simulator refuses oversize datagrams measured through the real protobuf encoder. | VERIFIED | `TestSim_sizeRefusal_byRealEncoder` passed; the test injects generated `replproto` encoding and asserts under-limit delivery plus exact oversize refusals. `simnet.go` itself imports no adapter. |
| 19 | Record announcements can be delayed by virtual dump latency. | VERIFIED | `TestSim_announceDelay_virtualDumpLatency` passed with absent-at-arrival−1 ms, present-at-arrival and non-delayed Ack assertions. |
| 20 | Same-seed replay is byte-identical with all simulator extensions active. | VERIFIED | `TestSim_determinism_withExtensions` passed with identical trace, fault counters and stores; nonzero refusal counters prove the extensions fired. |
| 21 | Chaos runs a drift-checked fixed corpus plus fresh seeds; the 10 000-seed sweep is dispatchable. | VERIFIED | 16 committed seeds, byte-exact generator, corpus + `SUPKV_SIM_FRESH_SEEDS` iteration, deletion/empty-state probes and determinism replay all passed fresh. `scheduled.yml` accepts `seeds=10000`; the scheduled job owns the operational 10k observation. |
| 22 | Combined failures and partitions longer than `peer_timeout` converge within documented bounds with no fresh loss. | VERIFIED | `TestScenario_combinedFailures` and `TestScenario_longPartition` passed in the fresh uncached repl suite; divergence teeth, eviction boundary, two-sided bounds and byte-equal record preservation are asserted. |
| 23 | The fsops seam records write → fsync → rotate → rename → dir-fsync and surfaces failure at each step with hygiene intact. | VERIFIED | `fsops.go` drives the production save path; order, rotation-chain, failure-matrix and empty-round-trip tests passed fresh in the red-runner's persistfile package. |
| 24 | A blocking dump Save prevents `Set` from returning. | VERIFIED | `TestEngine_blockingSaveHoldsSet` passed in the fresh uncached `internal/app/persist` suite using the deterministic synctest fake. |
| 25 | `persist.Open` seeds the clock from the dump watermark on the real composition path. | VERIFIED | `TestOpen_clockSeededFromDumpWatermark` passed all five rows fresh: ahead, boundary-equal, empty, equal-max-l and restart idempotence, using real FileStore + codec + Open. |
| 26 | Corrupted datagrams have verdict/counter coverage and deletion survives the codecs. | VERIFIED | `TestDecode_negativeTable` and `TestWire_deleteRoundTrip` passed in the fresh uncached udprepl suite; current table includes the later-phase validation classes. |
| 27 | `FuzzDecode` and `FuzzDumpDecode` exist with committed corpora and invariant-only assertions. | VERIFIED | Both targets and all 12 + 8 committed seeds passed fresh under plain `go test`; scheduled deep-fuzz steps carry `-fuzztime=10m`. |
| 28 | Deletion replication is proven at codec, simulator, two-process and dump levels, including node-down recovery. | VERIFIED | Codec and simulator tests passed fresh; `TestStand_deleteReplication` and `TestStand_deleteWhileNodeDown` passed in the fresh stand run, including tombstone-in-dump and exactly-one-record assertions. |
| 29 | Watch cut/backpressure and Send-error branches are covered. | VERIFIED | `TestWatch_sendErrorDisconnectsSubscriber` and existing Watch tests passed fresh in the red-runner's grpcapi package; fake-stream branch tests and real-transport isolation are both present. |
| 30 | Metrics and configuration are tested by observed effect. | VERIFIED | `TestStand_metricsByEffect` asserts exact conflict/discard values and retransmit lower bound; five parameter-effect subtests passed fresh. |
| 31 | Every decision 14.1–14.11 is name-referenced by tests, with a meta-test that names omissions. | VERIFIED | `TestDecisions_referencedByTests` passed fresh; independent scan found all 11 tokens across 17 test files. |
| 32 | Property tests draw half their versions from a small `(l,c,node)` space and execute the printed replay command. | VERIFIED | `TestProp_mergeSmallSpace` and `TestProp_replayCommandExecutes` passed fresh; the replay command is package-scoped and re-runs the same test. |
| 33 | A scheduled workflow exists with the D-09 job set, nightly cron, dispatch, timeouts, pinned actions and least privilege. | VERIFIED | `scheduled.yml` parses to seven jobs: chaos, bench, red, race, nightly stand, R-01 ×20 and deep fuzz. Every job has a timeout; actions match CI; permissions are `contents: read`. |
| 34 | TEST-16's acceptance tokens are on schedule. | VERIFIED | Chaos uses `-shuffle=on -count=3` with default 1000; `make bench-smoke` supplies `-bench . -benchtime=1x`; cron is `30 2 * * *`. |
| 35 | The nightly real-socket run executes the review's section-15 set at documented scale. | VERIFIED | Both stand jobs export `SUPKV_STAND_NIGHTLY=1`; nightly-stand owns green F9/F2c, red-run owns R-01/R-02/R-03/P-01, and the dedicated R-01 job owns 20/20. Recorded F9 full-scale evidence is green. |
| 36 | Benchmarks report p50/p99 without self-pacing on real paths, and the smoke is CI-runnable. | VERIFIED | Fresh `make bench-smoke` passed 12 benchmarks across persist/repl/udprepl/grpcapi; every latency benchmark emitted `p50-ms` and `p99-ms`. Dump uses real persistfile; measured sections add no pacing. |
| 37 | TEST-11's command is defined as `make race-soak` with `COUNT ?= 20` and includes `internal/stand`. | VERIFIED | Makefile target covers cmd, udprepl, repl, persist, persistfile, grpcapi and stand; scheduled `race-flake` invokes the target without an override. |
| 38 | TEST-11's recorded acceptance is green three times in a row, with the scheduled soak owning continuing repetition. | VERIFIED | STATE.md records the Phase-8 acceptance green three runs after the allocator/readiness follow-ups. Fresh single-run race coverage passed on this tree. No new local ×20 pass is claimed in this regeneration; `race-flake` remains the standing acceptance owner. |

**Score:** 38/38 truths verified; 0 behavior-unverified.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|---------|--------|---------|
| `internal/stand/stand.go` | Linux real-socket harness | VERIFIED | Build-once binary, fatal probe, lifecycle, deadline-clamped waits, dump/log seams, shared allocator. |
| `internal/stand/stand_test.go` | Migrated scenarios + F2c + nightly scale | VERIFIED | All five original scenarios plus current F2c and startup-gate proofs passed fresh; nightly selection is wired. |
| `internal/stand/stand_red_test.go` | R-01/R-02/R-03/P-01 red tests | VERIFIED | Five env-gated tests; all passed fresh under the runner. |
| `internal/stand/stand_delete_test.go` | Two-process deletion levels | VERIFIED | Fresh pass, including dump and node-down cases. |
| `internal/stand/stand_metrics_test.go` | Metrics/config by effect | VERIFIED | Fresh pass with exact-value and parameter-effect assertions. |
| `internal/stand/stand_nondarwin_test.go` | Darwin loud report | VERIFIED | Named passing report plus build-tag boundary guard; darwin compile passed. |
| `scripts/red-runner` + TSV | Expected-red gate + mutants | VERIFIED | Seven green rows, JSON-event parser, append-only evidence and overlay mutation stage. |
| `red-evidence/*` | Recorded red and green runs | VERIFIED | Original all-red `20261121T145156Z`, committed all-green `20261123T033923Z`, fresh all-green `20261129T101344Z`. |
| `internal/app/internal/simnet/simnet.go` | Additive simulator API | VERIFIED | Delete, state-preserving restart, budget, size gate, announce delay and counters; deterministic and boundary-clean. |
| `simnet_ext_test.go` | Six extension tests | VERIFIED | All required tests plus WR-02 regression pins passed fresh. |
| `sim_chaos_test.go` + corpus | Stable, replayable chaos | VERIFIED | 16 seeds, drift gate, fresh-seed parameter, deletions, model equality and determinism. |
| `sim_scenario_test.go` | TEST-09 scenarios | VERIFIED | Combined failures and long-partition bounds passed fresh. |
| `fsops.go` + tests | Five-op durability seam | VERIFIED | Production Save path, order, rotation, failure matrix and empty round trip. |
| `engine_blocking_test.go` | Blocking-Save proof | VERIFIED | Fresh pass. |
| `open_seed_test.go` | TEST-07 composition proof | VERIFIED | Five rows on real FileStore + codec + Open. |
| `decode_negative_test.go` + fuzz targets/corpora | Decoder negative/fuzz proof | VERIFIED | Current negative table, deletion codec and 20 committed fuzz seeds passed fresh. |
| `watch_senderr_test.go` | Watch Send-error proof | VERIFIED | Fresh pass. |
| `decision_coverage_test.go` | TEST-13 meta-test | VERIFIED | 11/11 decisions; self-excluded, word-bounded scan. |
| `prop_small_space_test.go` + `rng.go` | TEST-15 proof | VERIFIED | Small-space draws and executable replay passed fresh. |
| `internal/testutil/bench.go` + call sites | p50/p99 reporter | VERIFIED | Shared nearest-rank implementation wired into all benchmark packages. |
| `scheduled.yml` + `ci.yml` | Scheduled and PR gates | VERIFIED | Seven scheduled jobs, explicit stand step, unchanged four-cell matrix. |
| `Makefile` | red/bench/soak targets | VERIFIED | `red-run`, `bench-smoke`, `race-soak COUNT ?= 20`; stand included. |
| `cmd/sup-kv/scenario_test.go` | Deleted after move | VERIFIED | File absent; no `TestExec_` functions remain in cmd/sup-kv. |

**Artifacts:** 31/31 plan-declared artifacts passed the CLI artifact gate.

### Key Link Verification

| From | To | Via | Status |
|------|----|-----|--------|
| `scripts/red-runner` | grpcapi/stand/persistfile red tests | `go test -p 1 -race -count=1 -json` matched to TSV | WIRED |
| `scripts/red-runner` | storage/repl mutation sources | temp-copy sed + `go test -overlay`, compile/no-op/timeout/clean-tree guards | WIRED |
| `internal/stand/stand.go` | `cmd/sup-kv` | build-once `go build` of the real package path | WIRED |
| `stand_red_test.go` | review bounds | expressions derived from selected flags and scale | WIRED |
| `simnet.go` | production store/core | real `storage.Store` and `repl.Core`; no protocol reimplementation | WIRED |
| `simnet_ext_test.go` | real encoder | generated `replproto` body/envelope marshaling injected through `Policy.SizeOf` | WIRED |
| `fsops.go` | dump/snapshot save path | `saveAtomically` calls the five seam methods in order | WIRED |
| `open_seed_test.go` | `persist.Open` | real FileStore, codec, watermark and returned engine | WIRED |
| `decode_negative_test.go` | adapter/core | real decoder and `Adapter.Discards()` counter deltas | WIRED |
| `stand_metrics_test.go` | metrics exporter | live HTTP `/metrics` rendered samples | WIRED |
| `decision_coverage_test.go` | ADRs/tests | 11-row index, ADR existence and word-bounded citations | WIRED |
| `prop_small_space_test.go` | `testutil.ReplayCommand` | exact printed command executed through `sh -c` | WIRED |
| `scheduled.yml` | runner/Makefile/stand/corpora | plain job commands with both scale gates where required | WIRED |
| `ci.yml` | `internal/stand` | explicit mandatory race step before the full suite | WIRED |

### Phase Evidence: Red → Green

| Expectation row | Committed 2026-11-21 red evidence | Current tree | Flip commit |
|-----------------|-------------------------------|--------------|-------------|
| `TestRed_R03_gateClosedUntilFullList` | red / `fail,run` | fresh pass | `a44e661` |
| `TestRed_R01_pacedSync20k` | red / `fail,run` | fresh pass, 41.71 s | `4a83919` |
| `TestRed_R02_unackedDrain` | red / `fail,run` | fresh pass, 43.18 s | `276c0b3` |
| `TestRed_R02_burst` | red / `fail,run` | fresh pass, 15.89 s | `4a83919` |
| `TestRed_R03_f14ReplacedNode` | red / `fail,run` | fresh pass, 3.59 s | `a44e661` |
| `TestRed_P01_valueLimit` | red / `fail,run` | fresh pass, both sizes | `7851cfc` |
| `TestRed_P01_valueLimitEngine` | red / `fail,run` | fresh pass | `7851cfc` |

The expectation table contains exactly these seven rows, all `green`. The red-runner still enforces the contract in both directions and records a new evidence directory on every run.

### Plan-Level Must-Have Coverage

| Plan | Requirement(s) | Outcome | Status |
|------|----------------|---------|--------|
| 02-01 | TEST-04 | Env-gated R-03 gate test, JSON-event runner, TSV and evidence capture | VERIFIED |
| 02-02 | TEST-05, TEST-03 | Stand harness, four migrated scenarios, F2c, fatal Linux probe | VERIFIED |
| 02-03 | TEST-06, TEST-02 | Simulator Delete/restart/budget/size/delay API | VERIFIED |
| 02-04 | TEST-03 | Five-op fsops seam, failure matrix and blocking Save | VERIFIED |
| 02-05 | TEST-04 | Four stand Critical tests with derived bounds and nightly scale | VERIFIED |
| 02-06 | TEST-01 | Drift-checked corpus, fresh seeds, deletions and model polling | VERIFIED |
| 02-07 | TEST-02, TEST-08 | Decoder table, deletion codec and two-process levels | VERIFIED |
| 02-08 | TEST-14, TEST-12 | Watch Send errors, metrics and parameter effects | VERIFIED |
| 02-09 | TEST-13, TEST-15 | Decision meta-test, small-space properties and replay executor | VERIFIED |
| 02-10 | TEST-10, TEST-11 | Percentiles, benchmark smoke, soak target and flake audit | VERIFIED |
| 02-11 | TEST-16, TEST-06, TEST-08, TEST-11 | Nightly scale, scheduled jobs, fuzz and CI wiring | VERIFIED |
| 02-12 | TEST-04 | P-01 process/engine tests and complete seven-row red run | VERIFIED |
| 02-13 | TEST-01, TEST-09 | Combined/long-partition bounds and overlay mutant stage | VERIFIED |
| 02-14 | TEST-05 | Loud non-Linux report and build-tag guard | VERIFIED |
| 02-15 | TEST-06, TEST-02 | Six simulator extension tests and determinism replay | VERIFIED |
| 02-16 | TEST-07 | Five-row real-composition clock-seeding proof | VERIFIED |
| 02-17 | TEST-08 | Two fuzz targets and 12 + 8 committed seeds | VERIFIED |

### Requirements Coverage

| Requirement | Status | Evidence |
|-------------|--------|----------|
| TEST-01 | SATISFIED | Corpus/fresh-seed chaos, determinism, both mutants killed; 10k dispatch is scheduled. |
| TEST-02 | SATISFIED | Codec, simulator, live two-process, dump and node-down deletion proofs. |
| TEST-03 | SATISFIED | fsops order/failures, blocking Save and SIGKILL restart. |
| TEST-04 | SATISFIED | All four Criticals recorded red on v1.0 and flipped green by committed fixes. |
| TEST-05 | SATISFIED | Fatal Linux stand probe, named darwin report, race-built CI step. |
| TEST-06 | SATISFIED | All simulator extensions plus documented-scale nightly selection and recorded F9 run. |
| TEST-07 | SATISFIED | Real FileStore + codec + Open clock-seeding proof. |
| TEST-08 | SATISFIED | Negative table, two fuzz targets, committed corpora and scheduled deep fuzz. |
| TEST-09 | SATISFIED | Combined-failure and long-partition bounds with no-fresh-loss teeth. |
| TEST-10 | SATISFIED | Real-path benchmarks, p50/p99 and fresh 12-benchmark smoke. |
| TEST-11 | SATISFIED | Recorded three-run acceptance; shared allocator/readiness fixes; scheduled soak owns continuing ×20 evidence. |
| TEST-12 | SATISFIED | Exact metrics-by-effect and five parameter-effect tests. |
| TEST-13 | SATISFIED | 11/11 decisions independently confirmed and meta-test green. |
| TEST-14 | SATISFIED | Snapshot/live cut, slow-subscriber shed and Send-error cleanup/isolation. |
| TEST-15 | SATISFIED | Half-small-space draws and executable package-scoped replay. |
| TEST-16 | SATISFIED | Seven-job nightly/dispatch workflow with all acceptance tokens. |

**Requirement accounting:** the PLAN frontmatter union is exactly TEST-01…TEST-16: 16/16, zero orphaned, zero extra.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Strict lint/config gate | `make lint` | exit 0 | PASS |
| Go vet | `go vet ./...` | exit 0 | PASS |
| Full race/coverage suite | `make test` | exit 0; 15 tested packages | PASS |
| Fresh uncached phase suites | `go test -race -count=1 ./internal/app/internal/simnet/ ./internal/app/repl/ ./internal/app/storage/ ./internal/app/persist/ ./internal/udprepl/` | all exit 0 | PASS |
| Fresh command package | `go test -race -count=1 ./cmd/sup-kv/` | exit 0, 26.548 s | PASS |
| Full red + mutation gate | `bash scripts/red-runner` | 7/7 rows OK, zero errors, both mutants killed, controls passed; evidence `20261129T101344Z` | PASS |
| Benchmark smoke | `make bench-smoke` | exit 0; 12 benchmarks with p50/p99 | PASS |
| Darwin stand compile | `GOOS=darwin go vet ./internal/stand/` and `GOOS=darwin CGO_ENABLED=0 go test -c ./internal/stand/` | both exit 0 | PASS |
| Scheduled workflow parse | Ruby YAML parse | seven jobs and nightly cron | PASS |
| Artifact declarations | `query verify.artifacts` over 17 plans | 31/31 passed | PASS |
| Decision citations | independent bounded scan | 11/11 present | PASS |
| TEST-11 standing evidence | recorded Phase-8 ledger + scheduled `race-flake` | recorded three-run green acceptance; no new local ×20 claim | PASS |

### Test Quality Audit

- All seven requirement-linked red tests are active under `SUPKV_RED_TESTS=1`; normal `make test` stays green because the gate is closed.
- No requirement is proven only by a skipped test. The later-phase root-permission skip in `internal/stand/persist_test.go` is not a socket test and names its cause.
- Assertions are behavioral or exact-value checks: real sockets/dumps, model equality, counter deltas, operation order, rendered metrics and executed replay.
- No circular assertion pattern was found. Bounds come from configured timers or constructed single events; the retransmit metric uses a documented lower bound because Ack timing is scheduler-dependent.
- Coverage quantities are substantive: 16 chaos seeds, 12 + 8 fuzz seeds, seven expectation rows, 11 decision citations, five clock-seeding rows and six simulator extension tests.

### Anti-Patterns and Non-Blocking Review Residuals

No `TBD`, `FIXME`, `XXX`, `TODO`, placeholder, coming-soon or not-implemented marker was found in the covered implementation files. No source file was modified by this verification.

The Phase-2 review disposition still lists non-critical warnings/info items. None blocks a Phase-2 must-have, but the following remain visible on the current tree and should not be mistaken for closed work:

- WR-01: the red-runner still ignores package-level fail events without a `Test` name; a package crash after expected rows needs the review's proposed guard.
- WR-03: the decision meta-test still walks hidden/cache directories; it skips `docs`, `.git` and `testdata`, but not `.gomodcache`.
- WR-04: the scheduled seed validation remains line-oriented and echoes the raw invalid input in a warning.
- IN-08: the simulator size test mirrors the adapter's message-to-proto mapping; it uses the real generated protobuf encoder but has no parity test against the adapter's private mapping.

### External CI Observation

The on-disk scheduled workflow is valid and complete, but no GitHub Actions run is used as evidence here. At verification time the repository Actions API listed CI, release and vulncheck, but did not expose `scheduled.yml`; therefore cron registration/execution, the `seeds=10000` dispatch, the dedicated R-01 ×20 run and the macOS cell remain operational CI observations rather than claimed local results. This does not change the code-tree verification status.

### Human Verification Required

None. All Phase-2 artifacts and programmatic acceptance checks are verifiable from the repository and were evaluated on the current tree. Scheduled execution is an operational CI duty, not human UAT.

### Gaps Summary

No gaps found. The stand, hardened simulator, red-gate machinery, mutation probes, seam proofs, corpora, benchmarks and scheduled workflow are present and wired on `ee9f2e4`. The seven Critical tests have committed v1.0 RED evidence and fresh current-tree GREEN evidence. Later phases changed covered inputs, so this report uses a newly computed covered-input fingerprint rather than carrying forward the stale digest.

---

_Verified: 2026-11-29T11:06:43Z_

_Re-verified: 2026-11-29 — stale-fingerprint regeneration over the final Phase-9 tree; no gaps existed or remain_

_Verifier: ZCode verification subagent_
