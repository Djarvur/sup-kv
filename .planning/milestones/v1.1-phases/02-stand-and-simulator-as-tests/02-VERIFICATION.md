---
phase: 02-stand-and-simulator-as-tests
verified: 2026-11-29T12:57:18Z
status: passed
score: 38/38 must-haves verified
covered_files:
  - ".github/workflows/ci.yml"
  - ".github/workflows/scheduled.yml"
  - ".goreleaser.yaml"
  - ".planning/STATE.md"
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
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T112220Z/go-test.json"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T112220Z/summary.txt"
  - ".planning/phases/03-transport/deferred-items.md"
  - ".planning/phases/04-protocol/deferred-items.md"
  - ".planning/phases/05-persistence/deferred-items.md"
  - ".planning/phases/06-api-and-semantics/deferred-items.md"
  - ".planning/phases/07-observability-and-configuration/deferred-items.md"
  - ".planning/phases/09-documentation-and-release/09-UAT.md"
  - ".planning/v1.1-MILESTONE-AUDIT.md"
  - "CHANGELOG.md"
  - "Makefile"
  - "cmd/sup-kv/archive_test.go"
  - "cmd/sup-kv/broadcast_probe_test.go"
  - "cmd/sup-kv/deviations_test.go"
  - "cmd/sup-kv/examples_test.go"
  - "cmd/sup-kv/main.go"
  - "cmd/sup-kv/main_test.go"
  - "cmd/sup-kv/multi_node_docs_test.go"
  - "cmd/sup-kv/performance_test.go"
  - "cmd/sup-kv/readme_test.go"
  - "docs/04-MULTI-NODE.md"
  - "docs/OPERATIONS.md"
  - "docs/PERFORMANCE.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "docs/adr/0005-interface-closed-until-full-key-list.md"
  - "docs/setup/release-procedure.md"
  - "internal/app/internal/simnet/simnet.go"
  - "internal/app/internal/simnet/simnet_ext_test.go"
  - "internal/app/internal/simnet/simnet_test.go"
  - "internal/app/internal/testutil/bench.go"
  - "internal/app/internal/testutil/rng.go"
  - "internal/app/persist/bench_test.go"
  - "internal/app/persist/codec.go"
  - "internal/app/persist/codec_test.go"
  - "internal/app/persist/doc.go"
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
covered_digest: "v4:sha256:c638e311cb05f33c98186eda55c96617e4a3db3e228b951116fab823b94c4197"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 38/38
  gaps_closed: []
  gaps_remaining: []
  regressions: []
  note: "Final pre-archive refresh on master 37f358c after the milestone audit, v1.1.2 release, successful scheduled acceptance and pre-close acknowledgments/disclosure. The previous report covered ee9f2e4. Current PLAN/SUMMARY/CONTEXT/RESEARCH/PATTERNS/VALIDATION artifacts are byte-identical to the prior full read; the final tree adds release/audit evidence, active scheduled acceptance and close-out acknowledgments. All non-mutating code-tree gates were rerun. No new local count=20 or red-runner evidence was generated; committed and scheduled authoritative evidence is cited."
---

# Phase 02: Stand and Simulator as Tests — Verification Report

**Phase Goal:** The review's verdict is reproducible by machine — every claimed miss (recovery, burst) and every Critical finding is pinned by an automated test on real sockets or a hardened simulator, RED where the code is wrong. The tests are expected to fail against v1.0 code; that is the point — Critical findings get failing tests before fixes, and Phases 3–5 turn them green.

**Verified:** 2026-11-29T12:57:18Z

**Status:** passed

**Re-verification:** Yes — final pre-archive refresh over `37f358c`, the merge that records the passed milestone audit. The prior report covered `ee9f2e4`. No gap closure was pending; the prior report was `passed` 38/38.

**Evidence scope:** all current Phase 2 artifacts, TEST-01…TEST-16, the milestone audit, v1.1.2 release record, scheduled acceptance run, and pre-close acknowledgments/disclosure. The source tree matches `HEAD`; only this report was modified. The scheduled workflow is active on master, and manual run `46259552727` completed all seven jobs successfully.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | A real-socket stand spawns the real binary over loopback UDP + gRPC on Linux, and CI runs it with `-race`. | VERIFIED | `internal/stand/stand.go` builds `cmd/sup-kv` once, probes broadcast fatally on Linux, owns lifecycle and uses the shared allocator. `ci.yml` retains the explicit race step. Fresh uncached stand tests passed. |
| 2 | F9: an empty-disk node recovers 10 000 × 1 KiB keys within the derived nightly bound. | VERIFIED | Nightly selection and bound remain wired in `TestStand_emptyDiskRecovery`. Recorded 02-11 evidence is green; scheduled `nightly-stand` completed successfully in run `46259552727`. |
| 3 | F9b/R-01: pure-resync recovery is pinned by the documented bound; red on v1.0 and green after the Phase 3 flip. | VERIFIED | `TestRed_R01_pacedSync20k` uses real sockets and the derived bound. Committed `20261121T145156Z` records red; `20261129T101344Z` records 7/7 green. Scheduled `red-r01-x20` passed 20 000 keys × 20 in 1 727 s. |
| 4 | F14/R-03: the replaced node stays closed until the full listing, never overwrites the peer value, answers `AlreadyExists` after listing, and takes a greater version. | VERIFIED | Gate and stand tests assert full PROTO-01 behavior. Original red evidence is committed; current package tests and scheduled red-run are green. Flip: `a44e661`. |
| 5 | The 1000 writes/s × 15 s burst over 10 000 distinct keys pins ≥990 writes/s and an empty unacked set after the send window. | VERIFIED | `TestRed_R02_burst` retains the open-loop schedule and separate 5 s drain assertion. Original red evidence is committed; current package tests and scheduled red-run are green. |
| 6 | F2c is pinned by an automated stand test, including fixed behavior and the positive boundary. | VERIFIED | Current test asserts key-bound `InvalidArgument`, transport `ResourceExhausted`, no local/peer/dump record, and maximum-boundary replication. Fresh stand suite passed. |
| 7 | No stand socket test silently skips on Linux; the darwin cell carries a named loud report. | VERIFIED | Zero `Skipf` in `internal/stand`; probe/build misses are fatal. Darwin vet and test-binary compile passed fresh. |
| 8 | R-01 fails against v1.0 with recorded evidence. | VERIFIED | `red-evidence/20261121T145156Z/summary.txt`: expected red, observed `fail,run`, verdict OK. |
| 9 | R-02 unacked-set cost and burst drain fail against v1.0. | VERIFIED | Same summary records both R-02 rows red, including drain timeout and sub-bound burst throughput. |
| 10 | R-03 fails against v1.0 at gate and stand levels. | VERIFIED | Same summary records `Unavailable` contract failures at both layers. |
| 11 | P-01 fails against v1.0 at process and engine levels. | VERIFIED | Same summary records both P-01 rows red; tests separate dump presence from loader loss. |
| 12 | Every red test skips without `SUPKV_RED_TESTS=1`, keeping normal gates green. | VERIFIED | All seven bodies begin with the env gate. `make test` and fresh uncached package tests passed; runner exports the gate. |
| 13 | `scripts/red-runner` asserts the TSV from `go test -json`, records evidence, and rejects mismatches. | VERIFIED | Committed `20261129T101344Z` checked seven rows with zero errors; scheduled `red-run` also completed successfully. |
| 14 | `TestChaos_convergence` is mutation-sensitive: both named mutants die on fixed corpus seeds while controls pass. | VERIFIED | `20261129T101344Z` records four controls passing and both mutants killed; scheduled `red-run` repeated the full mutation stage successfully. |
| 15 | Simulator `Cluster.Delete` replicates a tombstone and no-op deletes burn no version. | VERIFIED | Fresh uncached `simnet` suite passed, including peer tombstone, `ErrNotFound`, zero-record and counter assertions. |
| 16 | `Cluster.ReplaceNodeWithState` restarts with preserved state. | VERIFIED | Fresh test passed with exact seeded records and plain-`ReplaceNode` empty-boot control. |
| 17 | The simulator enforces and counts a per-node incoming-datagram budget. | VERIFIED | Fresh test passed: one accepted delivery, two refused/counted, two sender entries unconfirmed. |
| 18 | The simulator refuses oversize datagrams measured through the real protobuf encoder. | VERIFIED | Fresh test passed with generated `replproto` encoding, under-limit delivery and exact refusal counts; `simnet.go` imports no adapter. |
| 19 | Record announcements can be delayed by virtual dump latency. | VERIFIED | Fresh exact-instant test passed: absent before delay, present at arrival, Ack not delayed. |
| 20 | Same-seed replay is byte-identical with all simulator extensions active. | VERIFIED | Fresh determinism test passed with identical trace, counters and stores; nonzero refusal counters prove activation. |
| 21 | Chaos runs a drift-checked fixed corpus plus fresh seeds; the 10 000-seed sweep is dispatchable. | VERIFIED | 16-seed corpus, generator, fresh-seed parameter, deletion/empty-state and replay tests passed fresh. Scheduled `chaos-seeds` completed 1 000 seeds × `-count=3`; `seeds=10000` remains the dispatch path. |
| 22 | Combined failures and partitions longer than `peer_timeout` converge within documented bounds with no fresh loss. | VERIFIED | Fresh uncached repl suite passed both scenarios with divergence teeth, eviction boundary, two-sided bounds and record preservation. |
| 23 | The fsops seam records write → fsync → rotate → rename → dir-fsync and surfaces failure at each step with hygiene intact. | VERIFIED | Production save path and order/rotation/failure/empty tests passed fresh. |
| 24 | A blocking dump Save prevents `Set` from returning. | VERIFIED | `TestEngine_blockingSaveHoldsSet` passed fresh in `internal/app/persist`. |
| 25 | `persist.Open` seeds the clock from the dump watermark on the real composition path. | VERIFIED | All five rows passed fresh using real FileStore + codec + Open. |
| 26 | Corrupted datagrams have verdict/counter coverage and deletion survives the codecs. | VERIFIED | Negative table and deletion round-trip passed fresh in `internal/udprepl`. |
| 27 | `FuzzDecode` and `FuzzDumpDecode` exist with committed corpora and invariant-only assertions. | VERIFIED | Both targets and 12 + 8 seeds passed fresh; scheduled `deep-fuzz` completed both 10-minute targets. |
| 28 | Deletion replication is proven at codec, simulator, two-process and dump levels, including node-down recovery. | VERIFIED | All four levels passed fresh, including tombstone-in-dump and exactly-one-record assertions. |
| 29 | Watch cut/backpressure and Send-error branches are covered. | VERIFIED | Fresh grpcapi suite passed fake-stream branch tests and real-transport isolation/liveness proof. |
| 30 | Metrics and configuration are tested by observed effect. | VERIFIED | Fresh stand suite passed exact conflict/discard values, retransmit lower bound and five parameter-effect subtests. |
| 31 | Every decision 14.1–14.11 is name-referenced by tests, with a meta-test that names omissions. | VERIFIED | Fresh repl suite passed; independent scan confirms all 11 tokens. ADR 0005 now records implemented status. |
| 32 | Property tests draw half their versions from a small `(l,c,node)` space and execute the printed replay command. | VERIFIED | Fresh storage suite passed both the property and package-scoped replay executor. |
| 33 | A scheduled workflow exists with the D-09 job set, nightly cron, dispatch, timeouts, pinned actions and least privilege. | VERIFIED | `scheduled.yml` parses to seven jobs and is registered/active on master. Run `46259552727` completed all seven successfully. |
| 34 | TEST-16's acceptance tokens are on schedule. | VERIFIED | Chaos uses `-shuffle=on -count=3` with default 1000; `make bench-smoke` supplies `-bench . -benchtime=1x`; cron is `30 2 * * *`. |
| 35 | The nightly real-socket run executes the review's section-15 set at documented scale. | VERIFIED | Scheduled `nightly-stand` and `red-r01-x20` succeeded; `red-run` succeeded at documented scale. |
| 36 | Benchmarks report p50/p99 without self-pacing on real paths, and the smoke is CI-runnable. | VERIFIED | Fresh `make bench-smoke` passed 12 benchmarks with p50/p99; scheduled `bench-smoke` also succeeded. |
| 37 | TEST-11's command is defined as `make race-soak` with `COUNT ?= 20` and includes `internal/stand`. | VERIFIED | Makefile target covers all affected packages; scheduled `race-flake` invokes it without an override. |
| 38 | TEST-11's acceptance is green, with the scheduled soak owning repetition. | VERIFIED | Scheduled `race-flake` (`-race -count=20`) completed successfully in run `46259552727`. Fresh single-run race coverage also passed. No new local ×20 pass is claimed. |

**Score:** 38/38 truths verified; 0 behavior-unverified.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|---------|--------|---------|
| `internal/stand/stand.go` | Linux real-socket harness | VERIFIED | Build-once binary, fatal probe, lifecycle, waits, dump/log seams, shared allocator. |
| `internal/stand/stand_test.go` | Scenarios + F2c + nightly scale | VERIFIED | Fresh suite passed; nightly selection remains wired. |
| `internal/stand/stand_red_test.go` | R-01/R-02/R-03/P-01 tests | VERIFIED | Five env-gated tests; committed and scheduled evidence green. |
| `internal/stand/stand_delete_test.go` | Two-process deletion levels | VERIFIED | Fresh pass, including dump and node-down cases. |
| `internal/stand/stand_metrics_test.go` | Metrics/config by effect | VERIFIED | Fresh pass with exact-value and parameter-effect assertions. |
| `internal/stand/stand_nondarwin_test.go` | Darwin loud report | VERIFIED | Named report and build-tag guard; darwin compile passed. |
| `scripts/red-runner` + TSV | Red gate + mutants | VERIFIED | Seven green rows, JSON parser, evidence and overlay mutation stage. |
| `red-evidence/*` | Red/green history | VERIFIED | Original all-red, committed all-green, final local 7/7 and disclosed host-speed miss are present. |
| `internal/app/internal/simnet/simnet.go` | Additive simulator API | VERIFIED | Delete, state restart, budget, size gate, announce delay and counters. |
| `simnet_ext_test.go` | Extension tests | VERIFIED | Fresh suite passed, including WR-02 regression pins. |
| `sim_chaos_test.go` + corpus | Stable replayable chaos | VERIFIED | 16 seeds, drift gate, fresh seeds, deletions, model equality and determinism. |
| `sim_scenario_test.go` | TEST-09 scenarios | VERIFIED | Fresh combined/long-partition tests passed. |
| `fsops.go` + tests | Five-op durability seam | VERIFIED | Production Save path, order, failure matrix and empty round trip. |
| `engine_blocking_test.go` | Blocking-Save proof | VERIFIED | Fresh pass. |
| `open_seed_test.go` | TEST-07 composition proof | VERIFIED | Five rows on real FileStore + codec + Open. |
| `decode_negative_test.go` + fuzz corpora | Decoder/fuzz proof | VERIFIED | Current table, deletion codec and 20 committed seeds passed fresh. |
| `watch_senderr_test.go` | Watch Send-error proof | VERIFIED | Fresh pass. |
| `decision_coverage_test.go` | TEST-13 meta-test | VERIFIED | 11/11 decisions; self-excluded, word-bounded scan. |
| `prop_small_space_test.go` + `rng.go` | TEST-15 proof | VERIFIED | Small-space draws and executable replay passed fresh. |
| `internal/testutil/bench.go` + call sites | p50/p99 reporter | VERIFIED | Shared nearest-rank implementation wired into all benchmark packages. |
| `scheduled.yml` + `ci.yml` | Scheduled and PR gates | VERIFIED | Active seven-job schedule, successful acceptance run, explicit stand step. |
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
| `simnet_ext_test.go` | real encoder | generated `replproto` body/envelope marshaling through `Policy.SizeOf` | WIRED |
| `fsops.go` | dump/snapshot save path | `saveAtomically` calls five seam methods in order | WIRED |
| `open_seed_test.go` | `persist.Open` | real FileStore, codec, watermark and returned engine | WIRED |
| `decode_negative_test.go` | adapter/core | real decoder and `Adapter.Discards()` deltas | WIRED |
| `stand_metrics_test.go` | metrics exporter | live HTTP `/metrics` rendered samples | WIRED |
| `decision_coverage_test.go` | ADRs/tests | 11-row index, ADR existence and bounded citations | WIRED |
| `prop_small_space_test.go` | `testutil.ReplayCommand` | exact printed command executed through `sh -c` | WIRED |
| `scheduled.yml` | runner/Makefile/stand/corpora | plain job commands; active workflow and successful manual run | WIRED |
| `ci.yml` | `internal/stand` | explicit mandatory race step before full suite | WIRED |

### Phase Evidence: Red → Green

| Expectation row | Committed 2026-11-21 red evidence | Current evidence | Flip commit |
|-----------------|-------------------------------|------------------|-------------|
| `TestRed_R03_gateClosedUntilFullList` | red / `fail,run` | local 7/7 + scheduled red-run green | `a44e661` |
| `TestRed_R01_pacedSync20k` | red / `fail,run` | local 7/7 + scheduled ×20 green | `4a83919` |
| `TestRed_R02_unackedDrain` | red / `fail,run` | local 7/7 + scheduled red-run green | `276c0b3` |
| `TestRed_R02_burst` | red / `fail,run` | local 7/7 + scheduled red-run green | `4a83919` |
| `TestRed_R03_f14ReplacedNode` | red / `fail,run` | local 7/7 + scheduled red-run green | `a44e661` |
| `TestRed_P01_valueLimit` | red / `fail,run` | local 7/7 + scheduled red-run green | `7851cfc` |
| `TestRed_P01_valueLimitEngine` | red / `fail,run` | local 7/7 + scheduled red-run green | `7851cfc` |

The TSV contains exactly these seven rows, all `green`. The checked-in `20261129T112220Z` summary records the known local powersave R-01 miss; it is not authoritative. The milestone audit explicitly records that the direct scheduled `red-r01-x20` job and workflow exit status are authoritative and green, while the optional evidence-summary step may print an older checked-in summary.

### Plan-Level Must-Have Coverage

| Plan | Requirement(s) | Outcome | Status |
|------|----------------|---------|--------|
| 02-01 | TEST-04 | Env-gated R-03 gate test, JSON-event runner, TSV and evidence | VERIFIED |
| 02-02 | TEST-05, TEST-03 | Stand harness, migrated scenarios, F2c, fatal Linux probe | VERIFIED |
| 02-03 | TEST-06, TEST-02 | Simulator Delete/restart/budget/size/delay API | VERIFIED |
| 02-04 | TEST-03 | Five-op fsops seam, failure matrix and blocking Save | VERIFIED |
| 02-05 | TEST-04 | Four stand Critical tests with derived bounds/nightly scale | VERIFIED |
| 02-06 | TEST-01 | Corpus, fresh seeds, deletions and model polling | VERIFIED |
| 02-07 | TEST-02, TEST-08 | Decoder table, deletion codec and process levels | VERIFIED |
| 02-08 | TEST-14, TEST-12 | Watch Send errors, metrics and parameter effects | VERIFIED |
| 02-09 | TEST-13, TEST-15 | Decision meta-test, small-space properties and replay | VERIFIED |
| 02-10 | TEST-10, TEST-11 | Percentiles, smoke, soak target and flake audit | VERIFIED |
| 02-11 | TEST-16, TEST-06, TEST-08, TEST-11 | Nightly scale, active schedule, fuzz and CI wiring | VERIFIED |
| 02-12 | TEST-04 | P-01 tests and seven-row red run | VERIFIED |
| 02-13 | TEST-01, TEST-09 | Combined/long-partition bounds and mutants | VERIFIED |
| 02-14 | TEST-05 | Loud non-Linux report and build-tag guard | VERIFIED |
| 02-15 | TEST-06, TEST-02 | Simulator extension tests and determinism | VERIFIED |
| 02-16 | TEST-07 | Real-composition clock-seeding proof | VERIFIED |
| 02-17 | TEST-08 | Two fuzz targets and 12 + 8 seeds | VERIFIED |

### Requirements Coverage

| Requirement | Status | Evidence |
|-------------|--------|----------|
| TEST-01 | SATISFIED | Scheduled 1 000-seed ×3 chaos, fixed corpus/fresh mechanism and both mutants. |
| TEST-02 | SATISFIED | Codec, simulator, live process, dump and node-down deletion proofs. |
| TEST-03 | SATISFIED | fsops order/failures, blocking Save and SIGKILL restart. |
| TEST-04 | SATISFIED | All four Criticals recorded red on v1.0 and green after committed flips. |
| TEST-05 | SATISFIED | Fatal Linux stand probe, named darwin report and race CI step. |
| TEST-06 | SATISFIED | Simulator extensions plus successful scheduled 10 000 × 1 KiB stand run. |
| TEST-07 | SATISFIED | Real FileStore + codec + Open clock-seeding proof. |
| TEST-08 | SATISFIED | Negative table, fuzz targets/corpora and successful scheduled deep fuzz. |
| TEST-09 | SATISFIED | Combined/long-partition bounds with no-fresh-loss teeth. |
| TEST-10 | SATISFIED | Real-path p50/p99 benchmarks and fresh/scheduled smoke. |
| TEST-11 | SATISFIED | Successful scheduled `race-flake` at `-race -count=20`; fresh single-run race coverage. |
| TEST-12 | SATISFIED | Exact metrics-by-effect and five parameter-effect tests. |
| TEST-13 | SATISFIED | 11/11 decisions and meta-test green. |
| TEST-14 | SATISFIED | Snapshot/live cut, slow-subscriber shed and Send-error isolation. |
| TEST-15 | SATISFIED | Half-small-space draws and executable replay. |
| TEST-16 | SATISFIED | Active seven-job workflow; all jobs green in run `46259552727`. |

**Requirement accounting:** exactly TEST-01…TEST-16, 16/16, zero orphaned or extra IDs.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Strict lint/config | `make lint` | exit 0 | PASS |
| Full race/coverage | `make test` | exit 0; 15 tested packages | PASS |
| Go vet | `go vet ./...` | exit 0 | PASS |
| Fresh uncached Phase 2 packages | `go test -race -count=1` over cmd, stand, grpcapi, persistfile, simnet, repl, storage, persist and udprepl | all exit 0 | PASS |
| Benchmark smoke | `make bench-smoke` | exit 0; 12 benchmarks with p50/p99 | PASS |
| Darwin stand compile | `GOOS=darwin go vet` + `go test -c` | both exit 0 | PASS |
| Artifact declarations | `query verify.artifacts` over 17 plans | 31/31 passed | PASS |
| Scheduled acceptance | GitHub run `46259552727` | completed; all seven jobs success | PASS |
| R-01 documented acceptance | scheduled `red-r01-x20` | 20 000 keys × 20, 1 727 s, success | PASS |
| Release | GitHub release `v1.1.2` | five expected assets, non-draft, published | PASS |

### Test Quality Audit

- All seven red tests are active under `SUPKV_RED_TESTS=1`; normal gates stay green with the gate closed.
- No requirement is proven only by a skipped test. The later root-permission skip is not a socket test and names its cause.
- Assertions are behavioral or exact-value checks: real sockets/dumps, model equality, counter deltas, operation order, rendered metrics and executed replay.
- No circular assertion pattern was found. Timing bounds derive from configured timers; the retransmit metric uses a documented lower bound.
- Substantive coverage remains: 16 chaos seeds, 12 + 8 fuzz seeds, seven expectation rows, 11 decision citations, five clock-seeding rows and six simulator extension tests.

### Anti-Patterns and Non-Blocking Review Residuals

No `TBD`, `FIXME`, `XXX`, `TODO`, placeholder, coming-soon or not-implemented marker was found in the covered implementation files. No source file was modified by this verification.

The Phase-2 review disposition still lists non-critical warnings/info. None blocks a must-have. Visible residuals include the red-runner's package-level-fail blind spot, the decision meta-test's cache-directory walk, line-oriented dispatch-input validation, and the simulator size test's mirrored adapter mapping. The milestone audit classifies the R-01 optional evidence-summary mismatch as tech debt; the direct scheduled job is authoritative and green.

### Final Milestone, Release and Disclosure Check

- `.planning/v1.1-MILESTONE-AUDIT.md` records 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 flows, with no critical blockers.
- Scheduled workflow `46259552727` completed chaos, bench, red-run, race-flake, nightly-stand, red-r01-x20 and deep-fuzz successfully.
- `v1.1.2` is published with exactly five expected assets; the milestone audit records archive/content/checksum and binary-version verification.
- Pre-close deferred-item acknowledgments and `09-UAT.md` were read. They record accepted/manual boundaries and do not reopen a Phase-2 gap.
- The current working tree's pre-existing planning-only changes were left untouched. This refresh modified only `02-VERIFICATION.md`.

### Human Verification Required

None for Phase 2. The milestone's remaining manual boundaries are explicitly assigned to Phase 9 or accepted tech debt and do not affect this phase's passed status.

### Gaps Summary

No gaps found. The final tree retains every Phase 2 artifact and wire, and the scheduled acceptance run now supplies successful hosted evidence for the heavy paths. The phase remains `passed` 38/38.

---

_Verified: 2026-11-29T12:57:18Z_

_Re-verified: 2026-11-29 — final pre-archive refresh after milestone audit, v1.1.2, scheduled acceptance and close-out disclosure; no gaps exist_

_Verifier: ZCode verification subagent_
