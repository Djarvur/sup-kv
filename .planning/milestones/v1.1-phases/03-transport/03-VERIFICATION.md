---
phase: 03-transport
verified: 2026-11-29T12:54:14Z
status: passed
score: 17/17 must-haves verified
covered_files:
  - .github/workflows/scheduled.yml
  - .golangci.yml
  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
  - .planning/phases/03-transport/03-01-PLAN.md
  - .planning/phases/03-transport/03-01-SUMMARY.md
  - .planning/phases/03-transport/03-02-PLAN.md
  - .planning/phases/03-transport/03-02-SUMMARY.md
  - .planning/phases/03-transport/03-03-PLAN.md
  - .planning/phases/03-transport/03-03-SUMMARY.md
  - .planning/phases/03-transport/03-04-PLAN.md
  - .planning/phases/03-transport/03-04-SUMMARY.md
  - .planning/phases/03-transport/03-05-PLAN.md
  - .planning/phases/03-transport/03-05-SUMMARY.md
  - .planning/phases/03-transport/03-06-PLAN.md
  - .planning/phases/03-transport/03-06-SUMMARY.md
  - .planning/phases/03-transport/03-07-PLAN.md
  - .planning/phases/03-transport/03-07-SUMMARY.md
  - .planning/phases/03-transport/03-08-PLAN.md
  - .planning/phases/03-transport/03-08-SUMMARY.md
  - .planning/phases/03-transport/03-09-PLAN.md
  - .planning/phases/03-transport/03-09-SUMMARY.md
  - .planning/phases/03-transport/03-10-PLAN.md
  - .planning/phases/03-transport/03-10-SUMMARY.md
  - .planning/phases/03-transport/03-11-PLAN.md
  - .planning/phases/03-transport/03-11-SUMMARY.md
  - .planning/phases/03-transport/03-12-PLAN.md
  - .planning/phases/03-transport/03-12-SUMMARY.md
  - .planning/phases/03-transport/03-13-PLAN.md
  - .planning/phases/03-transport/03-13-SUMMARY.md
  - .planning/phases/03-transport/03-CONTEXT.md
  - .planning/phases/03-transport/03-RESEARCH.md
  - .planning/phases/03-transport/03-REVIEW-DISPOSITION.md
  - .planning/phases/03-transport/03-VALIDATION.md
  - .planning/phases/03-transport/deferred-items.md
  - .planning/v1.1-MILESTONE-AUDIT.md
  - Makefile
  - cmd/sup-kv/configuration_test.go
  - cmd/sup-kv/deviations_test.go
  - cmd/sup-kv/main.go
  - cmd/sup-kv/main_test.go
  - cmd/sup-kv/operations_test.go
  - docs/OPERATIONS.md
  - docs/SPEC-DEVIATIONS.md
  - docs/adr/0010-darwin-development-only.md
  - go.mod
  - go.sum
  - internal/app/internal/simnet/simnet.go
  - internal/app/internal/simnet/simnet_ext_test.go
  - internal/app/internal/testutil/gen.go
  - internal/app/persist/codec.go
  - internal/app/persist/codec_test.go
  - internal/app/persist/confirm.go
  - internal/app/persist/engine.go
  - internal/app/persist/engine_test.go
  - internal/app/persist/facade.go
  - internal/app/persist/scheduler.go
  - internal/app/repl/bench_test.go
  - internal/app/repl/config_internal_test.go
  - internal/app/repl/core.go
  - internal/app/repl/discard_test.go
  - internal/app/repl/egress_internal_test.go
  - internal/app/repl/merge_stats_test.go
  - internal/app/repl/peertable_test.go
  - internal/app/repl/restart_test.go
  - internal/app/repl/retransmit_test.go
  - internal/app/repl/sim_bound_test.go
  - internal/app/repl/sim_chaos_test.go
  - internal/app/repl/sim_scenario_test.go
  - internal/app/repl/sync_test.go
  - internal/app/repl/warn_test.go
  - internal/app/storage/doc.go
  - internal/app/storage/store.go
  - internal/app/storage/view_test.go
  - internal/app/version/validate_test.go
  - internal/app/version/version.go
  - internal/config/config.go
  - internal/config/validate.go
  - internal/config/validate_test.go
  - internal/grpcapi/bench_test.go
  - internal/grpcapi/gate.go
  - internal/grpcapi/server.go
  - internal/grpcapi/server_test.go
  - internal/grpcapi/wait.go
  - internal/grpcapi/wait_integration_test.go
  - internal/grpcapi/wait_test.go
  - internal/metrics/metrics.go
  - internal/metrics/metrics_test.go
  - internal/persistfile/fsops.go
  - internal/port/repl.go
  - internal/stand/stand.go
  - internal/stand/stand_buffers_test.go
  - internal/stand/stand_red_test.go
  - internal/stand/stand_test.go
  - internal/testutil/ports.go
  - internal/testutil/ports_test.go
  - internal/udprepl/adapter.go
  - internal/udprepl/codec.go
  - internal/udprepl/decode_negative_test.go
  - internal/udprepl/fuzz_decode_test.go
  - internal/udprepl/loop.go
  - internal/udprepl/maxdatagram.go
  - internal/udprepl/maxdatagram_test.go
  - internal/udprepl/mirror.go
  - internal/udprepl/mirror_internal_test.go
  - internal/udprepl/readloop_internal_test.go
  - internal/udprepl/repl_internal_test.go
  - internal/udprepl/repl_test.go
  - internal/udprepl/replay_notify_internal_test.go
  - internal/udprepl/replproto/supkv/v1/supkv.pb.go
  - internal/udprepl/replproto/supkv/v1/supkv.proto
  - internal/udprepl/reuseport_darwin.go
  - internal/udprepl/reuseport_other.go
  - internal/udprepl/scenario_test.go
  - internal/udprepl/smoke_test.go
  - internal/udprepl/socket.go
  - internal/udprepl/socket_internal_test.go
  - internal/udprepl/syncsize_internal_test.go
  - internal/udprepl/three_node_test.go
  - scripts/red-expectations.tsv
  - scripts/red-runner
covered_digest: "v4:sha256:faf121b8296f36174e2ea14aaf610c487f790bdc9c078c9cfa304dfa1718456d"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 17/17
  gaps_closed: []
  gaps_remaining: []
  regressions: []
  note: "Final pre-archive refresh on master 37f358c. The milestone audit, v1.1.2 release, pre-close acknowledgments and hosted scheduled acceptance are now present. Scheduled run 46259552727 completed red-r01-x20 successfully at b7f06a2 in 1727 seconds; the transport source and tests are byte-identical between b7f06a2 and 37f358c. Every Phase-3 must-have was rechecked and the covered-input fingerprint regenerated through the CLI."
---

# Phase 3: Transport Verification Report

**Phase Goal:** The UDP transport meets the review's stated bounds on real sockets — sending is paced and bounded, buffers are configured and reported, input is validated before it can touch the clock — so the recovery and burst scenarios converge within their documented limits.

**Verified:** 2026-11-29T12:54:14Z at tree `37f358c`
**Status:** passed (17/17 must-haves verified against the current pre-archive tree)
**Re-verification:** Yes — final pre-archive refresh after the milestone audit, v1.1.2 release, and successful hosted R-01 ×20 acceptance.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | DataSync listings are enqueued and drained at one datagram per `floor(1s/sync_response_rate)`, with one in-flight round per destination and rotating start chunks | ✓ VERIFIED | `syncResponseInterval` is derived once in `core.go:1037`; `syncListing:2535` advances `nextSync` even when busy; `admitListing:2585` rotates by `rotation % len(chunks)`; `drainListings:2727` emits at most one due datagram and advances from actual emission time. `TestSync_pacing`, `TestSync_rotation`, `TestSync_listingBusy`, `TestSync_triggers` and restart tests pass under `-race`. |
| 2 | Two real Linux nodes converge from 20 000 keys × 1 KiB within the documented R-01 bound, 20 runs out of 20 in CI | ✓ VERIFIED | Scheduled workflow run [46259552727](https://github.com/Djarvur/sup-kv/actions/runs/46259552727) completed `red-r01-x20` successfully at `b7f06a2`: the exact `-count=20` test passed in 1,727 s. The transport source/tests are byte-identical from `b7f06a2` through current `37f358c`. The bound remains `2*syncInterval + paced + margin` in `stand_red_test.go:319-321`; the workflow keeps both env gates, `-timeout 110m`, and `timeout-minutes:120`. |
| 3 | Socket buffers are configured, read back and logged; the core consumes a cheap key→version view rather than a store copy | ✓ VERIFIED | `configureSocketBuffers` sets then `getsockopt`-reads both values (`socket.go:148-183`); `checkSendBuffer:224` enforces the inclusive 65 507-byte floor; `main.go:681` logs the returned values. `StateStore` (`core.go:403-437`) exposes view reads plus `Observe`/`Generation`, not `Records`. Buffer read-back, startup-log and store-view tests pass. |
| 4 | Event-loop cost does not grow with the unacked set | ✓ VERIFIED | Phase 8 strengthened the old timing-ratio gate: `TestCore_unackedCostFlat` (`bench_test.go:398`) requires zero pending-entry inspections at both 10 and 10 000 unacked records. `retryHeap` is indexed, `UnackedStats`/`PeerCount` are O(1), and `pendingByKey` is maintained only at `trackLocalWrite:2442` and equality-guarded `removePending:3462`. Fresh package race tests pass. |
| 5 | A returning peer drains 10 000 unacked 1 KiB records within `N/sync_response_rate + 10 s`, with at most 3N retransmits | ✓ VERIFIED | `TestRed_R02_unackedDrain` passed first-hand in 42.86 s with precondition `10000/10000 unacked`; the test polls the documented bound and caps retransmits at `3*redDrainKeys` (`stand_red_test.go:426-443`). Record sends are paced and the ladder is armed at emission (`core.go:3033-3082`). |
| 6 | Open-loop 1000 writes/s × 15 s over 10 000 distinct keys achieves ≥990 writes/s and drains within 5 s after the send window | ✓ VERIFIED | `TestRed_R02_burst` passed first-hand in 15.88 s. The rate denominator is the open-loop send window; the drain assertion is separately anchored to send-window end + 5 s + poll margin (`stand_red_test.go:549-582`). |
| 7 | Key and value ceilings prevent accepted-but-unsendable records | ✓ VERIFIED | `storage.MaxKeyBytes=1024`; Set/Delete reject longer keys before engine calls (`grpcapi/server.go:203,270`); `config.checkDatagramCeiling` measures through the real codec and startup exits 2 (`config/validate.go:208-223`); `MaxRecordDatagramBytes` models worst-case varints and the legal tombstone shape (`udprepl/maxdatagram.go:51-72`). Boundary/domain tests and real-binary F2c pass. |
| 8 | Received versions, including DataSync entries, are validated before any store or clock call, counted, and rate-limit WARNed | ✓ VERIFIED | `HandleDatagram` calls `validate` between identity classification and `handleMessage` (`core.go:1152-1156`); record order is key → tombstone → checksum → version (`:1202-1216`), and DataSync validates every entry (`:1226-1247`). `TestDiscard_beforeClock` proves zero Tick/Update for every invalid class. The current configurable default is 2 minutes, deliberately changed in Phase 7 so `max_clock_lead > drift_warn`; flag/env/config validation and tests are green. |
| 9 | Invalid datagram combinations have independent counters and source-only details; CRC scope is documented | ✓ VERIFIED | `DiscardStats` carries `EmptyKey`, `KeyTooLong`, `TombstoneWithData`, `BadChecksum`, and `BadVersion`; details are the source handle only. `TestDiscard_validationClasses`, `TestDiscard_warnRateLimited`, and the real-socket negative table pass. `docs/SPEC-DEVIATIONS.md:69` states the envelope CRC covers body bytes only. |
| 10 | The read loop exits only on `net.ErrClosed`; other errors are counted, logged, backed off, and survived | ✓ VERIFIED | `loop.go:475-495` uses `errors.Is(err, net.ErrClosed)` as the only error exit; other errors increment `readErrors`, rate-limit log, sleep 100 ms, and continue. Fake-conn continuation and persistent-error tests pass under `-race`. |
| 11 | Startup reports effective buffers, fails below the maximal-datagram send floor, and 1/20/60 KiB values deliver on Linux | ✓ VERIFIED | `TestSocketBuffers`, floor/width boundary tests, `TestMain_socketBuffersLogged`, and `TestStand_bufferSizesDeliver` pass first-hand; the stand test verifies byte-exact 1 024/20 480/61 440-byte delivery and positive startup buffer lines. ADR 0010 still documents darwin's ~9 KiB limit as not fixed. |
| 12 | Bind misuse is loud, duplicate instances fail, and the intended timers jitter | ✓ VERIFIED | Production binds use zero options; only `WithAddressReuse` enables reuse (`socket.go:67-135`), with darwin's test-only `SO_REUSEPORT` split in `reuseport_*.go`. `TestMain_bindAddrWarn`, `TestMain_duplicateBind`, `TestListen_noAddressReuse`, and `TestCore_noPeerWarn` pass. Hello/sync jitter is positive-only and pacer spacing ±10%; retransmit ladder deadlines remain unjittered. |
| 13 | The store view is tombstone-visible and DataRequest/DataSync handling is independent of unrelated stored keys | ✓ VERIFIED | `Store.Version/Lookup/Versions` (`store.go:219-256`) and Engine forwarding (`facade.go:62-77`) are copy-safe and tombstone-visible. `TestCore_keyCountCostFlat` requires identical exact seam-call counts at 1 000 and 50 000 keys; DataRequest uses one version probe plus drain-time lookup, DataSync one version probe per entry, with zero whole-store reads. |
| 14 | Ack-by-peer travels as an Outbox result to adapter trackers and waiters, without snapshot diffing or polling | ✓ VERIFIED | `port.Outbox` has independent message/result streams and four result kinds (`port/repl.go:137-243`); core emits at resolution sites; adapter creates trackers before enqueue and deletes them on every return path (`loop.go:234-247,342-447`). `wait.go` contains no poll/appearance loop and reports only observed tracker results. Later APIS-01 semantics (zero peers reports honest false) remain intact. |
| 15 | The sync-answer queue is bounded and deduplicated | ✓ VERIFIED | `maxEgressEntries=32768`; identity is `(handle, kind, key)`; `enqueueResponse:2234` dedupes and `dropOldestEgress:2254` removes the evicted identity in lockstep. `TestEgress_boundedDeduped` proves two 1 000-key listings leave 1 000 answers; cap/identity/drain tests pass. |
| 16 | Q-09 dead code is removed and darwin still builds | ✓ VERIFIED | No live `lastLocal`, `ownHandle`, exported `persist.Parse`, `syncDurable`, or platform fsync shim remains. The capture proof now lives in `persist/confirm.go:184-221` and `persist/scheduler.go:201-248`; `fsops.go` calls `File.Sync()` directly. Native and darwin/arm64 build+vet pass. |
| 17 | The red expectation table and mutation stage remain effective | ✓ VERIFIED | Scheduled run `46259552727` completed `red-run` successfully at `b7f06a2`: 7/7 expectation rows and both mutant kills. Local evidence `20261129T105452Z` independently records all 7 rows `pass,run`, 0 errors, control 4/4, and both mutants killed by seed `848612892191557850`. All seven rows are green because Phases 4/5 also completed; the three transport rows remain green. |

**Score:** 17/17 truths verified (0 present, behavior-unverified).

### Required Artifacts

The 13 plans declare 36 artifact paths. `gsd-tools verify artifacts` reports 34/36 declarations passing; both failures are the same known relocation, `internal/udprepl/repl.go`. Across 28 unique declared paths, 27 exist and are substantive; the relocated adapter entry point is present as five named files.

| Artifact | Expected | Status | Details |
|----------|----------|--------|----------|
| `internal/udprepl/repl.go` | Buffer seam, read loop, tracker, policy | ✓ RELOCATED | Split into `adapter.go`, `loop.go`, `socket.go`, `codec.go`, and `mirror.go`; all declared behavior is present and wired. |
| `internal/udprepl/socket.go`, `reuseport_*.go` | Buffer read-back, floor, bind/reuse policy | ✓ EXISTS + SUBSTANTIVE | Real getsockopt read-back, 65 506/65 507 boundary, production no-reuse default, darwin test-only reuseport. |
| `internal/udprepl/loop.go` | Read loop, tracker, send path | ✓ EXISTS + SUBSTANTIVE | ErrClosed-only exit; tracker-before-enqueue; result application; send counted after socket acceptance. |
| `internal/stand/stand_red_test.go` | R-01/R-02 real-socket bounds | ✓ EXISTS + SUBSTANTIVE | Documented-scale R-01 single run, R-02 drain and burst all pass first-hand. |
| `internal/stand/stand_buffers_test.go` | 1/20/60 KiB delivery | ✓ EXISTS + SUBSTANTIVE | Two real binaries, byte-exact values, both startup buffer lines; PASS. |
| `internal/app/repl/core.go` | Pacers, ledger, heap, results, validation | ✓ EXISTS + SUBSTANTIVE | All Phase-3 mechanisms remain; later protocol safeguards are additive. |
| `internal/app/repl/bench_test.go` | Cost-flat gates | ✓ EXISTS + SUBSTANTIVE | Deterministic zero-inspection and exact-call-count gates; stronger than the original wall-clock ratios. |
| `internal/app/storage/store.go`, `view_test.go` | Tombstone-visible view and copy contracts | ✓ EXISTS + SUBSTANTIVE | Version/Lookup/Versions plus clone, snapshot and concurrency proofs. |
| `internal/app/persist/facade.go`, `confirm.go`, `scheduler.go` | View forwarding and waiter confirmation | ✓ EXISTS + SUBSTANTIVE | Current post-Phase-5 decomposition preserves the Phase-3 seam and removal proof. |
| `internal/app/version/version.go`, `validate_test.go` | Pure version validation | ✓ EXISTS + SUBSTANTIVE | Layout, inclusive future boundary, filler-bit acceptance and totality property. |
| `internal/port/repl.go`, `internal/grpcapi/wait.go` | Result stream and thin wait | ✓ EXISTS + SUBSTANTIVE + WIRED | Independent streams; no polling or snapshot diffing. |
| `internal/udprepl/maxdatagram.go`, `maxdatagram_test.go` | Real-codec size oracle | ✓ EXISTS + SUBSTANTIVE + WIRED | Consumed by centralized config validation; accepted-domain property passes. |
| `internal/metrics/metrics.go`, `internal/udprepl/mirror.go` | Transport metrics | ✓ EXISTS + SUBSTANTIVE + WIRED | Pacing, queue, drop, read-error and discard values trace to live core/adapter state. |
| `scripts/red-runner`, `red-expectations.tsv` | Expectation and mutation gates | ✓ EXISTS + SUBSTANTIVE | Fresh 7/7 row pass and both mutant kills. |
| `.github/workflows/scheduled.yml`, `Makefile` | 20× CI owner and stand soak | ✓ EXISTS + SUBSTANTIVE + OBSERVED GREEN | Exact 20× command and bounded timeouts; scheduled run `46259552727` passed `red-r01-x20` in 1,727 s; `race-soak` includes `./internal/stand/`. |

**Artifacts:** 27/28 unique declared paths exist and are substantive; 1 adapter entry file relocated intact.

### Key Link Verification

The CLI's literal-path heuristic reports 3/39 links verified. The remaining results are false negatives for Go package-qualified calls, same-file links, or the known `repl.go` relocation. Manual call-site inspection verifies the declared wiring groups below.

| From | To | Via | Status | Current evidence |
|------|----|-----|--------|------------------|
| `cmd/sup-kv/main.go` | `internal/udprepl/adapter.go` | `adapter.SocketBuffers()` startup log | ✓ WIRED | `main.go:681` |
| `cmd/sup-kv/main.go` | `internal/grpcapi/wait.go` | `WaitReplicated: adapter.WaitReplicated` | ✓ WIRED | `main.go:637` |
| `cmd/sup-kv/main.go` | `internal/metrics/metrics.go` | `metricsSources(adapter, engine)` | ✓ WIRED | `main.go:656,724+` |
| `internal/config/validate.go` | `internal/udprepl/maxdatagram.go` | `checkDatagramCeiling` through real codec | ✓ WIRED | `validate.go:208-223`; startup maps failure to exit 2 |
| `internal/udprepl/adapter.go` | `internal/udprepl/socket.go` | `New` configures buffers and enforces send floor | ✓ WIRED | `adapter.go:200-208` |
| `internal/udprepl/socket.go` | `reuseport_darwin.go` / `reuseport_other.go` | Test-only platform reuse option | ✓ WIRED | `socket.go:108-117`; both cross-builds pass |
| `internal/app/repl/core.go` | `internal/app/storage/store.go` | View reads and emission-time `Lookup` | ✓ WIRED | `StateStore:403-437`; handlers `:1774-1847`; record emit `:3066` |
| `internal/app/persist/facade.go` | `internal/app/storage/store.go` | Engine forwards `Lookup`/`Version`/`Versions` | ✓ WIRED | `facade.go:62-77` |
| `internal/app/repl/core.go` | `internal/app/version/version.go` | Validation before handler/store/clock | ✓ WIRED | `core.go:1152-1156,1202-1247` |
| `internal/app/repl/core.go` | `internal/port/repl.go` | Ack/drain/supersede/wait-set-empty results | ✓ WIRED | Resolution sites append results; adapter drains after every event |
| `internal/udprepl/loop.go` | `internal/grpcapi/wait.go` | Tracker-backed `WaitReplicated` seam | ✓ WIRED | Tracker created before enqueue; thin wait calls injected seam |
| `internal/grpcapi/server.go` | `internal/udprepl/loop.go` | Set/Delete pass wait flag and write-time peers | ✓ WIRED | `server.go:233-241,285-293,393+` |
| `internal/app/internal/simnet/simnet.go` | `internal/app/repl/core.go` | Same production core and view adapter | ✓ WIRED | Simulator implements current `StateStore`; chaos/scenario suites pass |
| `internal/udprepl/mirror.go` | `internal/metrics/metrics.go` | Live atomics/accessors feed exporter | ✓ WIRED | Discard, unacked, retransmit, pacing, queue, drop and read-error sources |
| `internal/stand/stand_red_test.go` | `.github/workflows/scheduled.yml` | Exact R-01 test at 20 000 keys, count 20 | ✓ WIRED + GREEN | `scheduled.yml:149-183`; run `46259552727`, job `141335849599`, passed in 1,727 s on byte-identical transport code |
| `scripts/red-runner` | `store.go` / `core.go` | Per-mutant overlay source and clean-tree checks | ✓ WIRED | Fresh control pass and both mutant kills |
| `Makefile` | `internal/stand` | `race-soak` package list | ✓ WIRED | `Makefile:103-104` |

**Wiring:** all declared connection intents verified manually; no broken production link found.

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| Startup buffer log | effective recv/send sizes | `getsockopt` read-back in `configureSocketBuffers` | Yes | ✓ FLOWING |
| `supkv_replication_unacked_records` / peers / oldest age | pending count, peer count, oldest creation time | Core O(1) gauges mirrored post-event | Yes | ✓ FLOWING |
| Retransmit and discard counters | actual retry emissions; per-class validation decisions | Core counters mirrored by adapter | Yes | ✓ FLOWING |
| Pacing/queue/drop/read-error families | emissions, total queued sends, evictions, survived read errors | Core/adapter live counters and atomics | Yes | ✓ FLOWING |
| Sent-by-type counters | successful socket writes only | `Adapter.flush` increments after `write` returns nil | Yes | ✓ FLOWING |
| Wait report | observed Ack coverage and resolution | Outbox results → tracker → `WaitReplicated` | Yes | ✓ FLOWING |
| Datagram ceiling | worst-case encoded record size | Real protobuf marshal in `MaxRecordDatagramBytes` | Yes | ✓ FLOWING |
| Red-gate verdict | test JSON actions and overlay mutant results | Exact spawned `go test` processes | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

Current lint/tests were re-run at tree `37f358c` on 2026-11-29. Real-socket acceptance is established by the fresh scheduled run at `b7f06a2` plus prior first-hand local runs; the transport source and tests are byte-identical between those trees.

| Behavior | Command | Result | Status |
| -------- | ------- | ------ | ------ |
| Full lint gate | `make lint` at `37f358c` | config verify + strict lint clean | ✓ PASS |
| Full race/coverage suite | `make test` at `37f358c` | every package ok; repl 93.2%, stand 82.8%, udprepl 89.6% | ✓ PASS |
| Uncached Phase-3 package tests | `go test -race -count=1` over version/storage/persist/repl/udprepl/grpcapi/config/metrics | all ok (repl 45.027 s) | ✓ PASS |
| Binary boundaries + real-socket delivery | targeted `cmd/sup-kv` and `internal/stand` tests | ok (cmd 2.281 s, stand 5.901 s) | ✓ PASS |
| R-02 drain and burst | `SUPKV_RED_TESTS=1 go test -race -count=1 ... -run '^TestRed_R02_(unackedDrain\|burst)$'` | drain PASS 42.86 s; burst PASS 15.88 s | ✓ PASS |
| Local-scale R-01 | `SUPKV_RED_TESTS=1 go test -race -count=1 ... -run '^TestRed_R01_pacedSync20k$'` | PASS 37.70 s, 8 000/8 000 | ✓ PASS |
| Documented-scale R-01 single run | same with `SUPKV_STAND_NIGHTLY=1` | PASS 113.13 s, 20 000/20 000 | ✓ PASS |
| Full expectation + mutation gate | `bash scripts/red-runner` | 7/7 rows, 0 errors; control 4/4; both mutants killed; evidence `20261129T105452Z` | ✓ PASS |
| Native/Darwin build and vet | `go build ./...`, `go vet ./...`, darwin/arm64 equivalents | clean | ✓ PASS |
| Dependency cleanliness | `go mod tidy && git diff --exit-code go.mod go.sum` | no diff | ✓ PASS |
| Benchmark smoke | `make bench-smoke` | all benchmarks rendered p50/p99 | ✓ PASS |
| Scheduled 20× R-01 | workflow run `46259552727`, job `red-r01-x20` at `b7f06a2` | exact `-count=20` test PASS in 1,727 s; all seven scheduled jobs succeeded | ✓ PASS (hosted 20/20 acceptance) |
| Scheduled red/mutation gate | workflow run `46259552727`, job `red-run` at `b7f06a2` | 7/7 expectation rows; both mutants killed | ✓ PASS |

The hosted R-01 ×20 result closes the previously open XPORT-01 acceptance evidence. No redundant local 20× soak was run for this pre-archive refresh.

### Probe Execution

No conventional `scripts/*/tests/probe-*.sh` probes are declared. The plans' “Probe XPORT-xx” labels are implemented as the named Go unit, property, binary, simulator, and real-socket tests exercised above.

### Requirements Coverage

All 13 requirement IDs are declared across the plan frontmatter and mapped to Phase 3 in REQUIREMENTS.md; no orphan remains.

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| XPORT-01 | 03-07, 03-12, 03-13 | Paced rotating sync and R-01 convergence | ✓ SATISFIED | Truths 1-3; hosted scheduled R-01 ×20 passed in 1,727 s on byte-identical transport code |
| XPORT-02 | 03-05, 03-07, 03-12, 03-13 | Flat unacked cost, paced retransmits, drain and burst | ✓ SATISFIED | Truths 4-6; deterministic cost gates; R-02 both pass |
| XPORT-03 | 03-08, 03-09, 03-12 | Key/value/datagram ceilings | ✓ SATISFIED | Truth 7; API, receive, startup and property proofs |
| XPORT-04 | 03-03, 03-08, 03-12 | Versions validated before clock | ✓ SATISFIED | Truth 8; counting-clock proof and configurable bound |
| XPORT-05 | 03-01, 03-13 | Buffers configured/reported and Linux delivery | ✓ SATISFIED | Truths 3, 11; read-back, floor and 1/20/60 KiB tests |
| XPORT-06 | 03-02, 03-04, 03-12 | DataRequest/sync independent of foreign records | ✓ SATISFIED | Truth 13; exact-call-count gate at 1 000/50 000 |
| XPORT-07 | 03-07, 03-12 | Bounded deduplicated sync-answer queue | ✓ SATISFIED | Truth 15; 1 000-not-2 000 and eviction identity tests |
| XPORT-08 | 03-10, 03-13 | Read loop cannot silently die | ✓ SATISFIED | Truth 10; fake-conn continuation/persistence tests |
| XPORT-09 | 03-07, 03-10, 03-13 | Loud bind misuse, duplicate failure, timer jitter | ✓ SATISFIED | Truth 12; bind/WARN/jitter tests |
| XPORT-10 | 03-08, 03-12 | Invalid combinations rejected and counted | ✓ SATISFIED | Truth 9; class, counter, metadata and CRC docs |
| XPORT-11 | 03-02, 03-04, 03-12 | Tombstone-visible key→version view | ✓ SATISFIED | Truth 13; view/copy/concurrency tests |
| XPORT-12 | 03-06, 03-12 | Ack result to adapter and waiters | ✓ SATISFIED | Truth 14; result stream, tracker and no-poll tests |
| XPORT-13 | 03-11, 03-12 | Dead code removed | ✓ SATISFIED | Truth 16; grep, native/Darwin build and vet |

**Coverage:** 13/13 requirements satisfied; 0 blocked; 0 orphaned.

### Decision Coverage

Manual review of CONTEXT decisions D-01 through D-08 finds each honored in the current tree: pacing/rotation, effective-buffer reporting and fail-fast, record-free per-peer tracking, result-fed waiters, emission-time retransmit arming, pre-clock validation, ErrClosed-only reads/loud bind policy, and the view/bounded queue/dead-code cleanup. Later phases strengthened these mechanisms without removing them.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/stand/stand_red_test.go` | XPORT-01/02 | 3 transport rows | 0 with `SUPKV_RED_TESTS=1` | No | Real-binary bounds, metrics and lifecycle | ✓ |
| `internal/stand/stand_buffers_test.go` | XPORT-05 | 1 | 0 on Linux | No | Byte-exact real-socket delivery | ✓ |
| `internal/app/repl/bench_test.go` | XPORT-02/06 | 4 deterministic gates | 0 | No | Exact operation counts, independent of host timing | ✓ |
| `internal/app/repl/discard_test.go` | XPORT-03/04/10 | validation/property/WARN tests | 0 | No | Zero clock calls, counters, metadata and totality | ✓ |
| `internal/app/repl/egress_internal_test.go` | XPORT-07 | 6 | 0 | No | Queue depth, identity and eviction behavior | ✓ |
| `internal/udprepl/socket_internal_test.go` | XPORT-05 | 5 | 0 | No | getsockopt equality and exact floor | ✓ |
| `internal/udprepl/readloop_internal_test.go` | XPORT-08 | 2 | 0 | No | Continuation, backoff and close branches | ✓ |
| `internal/udprepl/maxdatagram_test.go` | XPORT-03 | 3 | 0 | No | Real-codec boundary and accepted-domain walk | ✓ |
| `internal/app/version/validate_test.go` | XPORT-04 | 2 | 0 | No | Exact boundary and totality property | ✓ |
| Wait/tracker tests across udprepl/grpcapi | XPORT-12 | semantic and integration set | 0 | No | Full coverage, honest false, cleanup and real adapter | ✓ |
| `cmd/sup-kv/main_test.go` | XPORT-03/05/09 | phase-linked exec tests | 0 | No | Exit codes, parsed logs and duplicate bind | ✓ |

**Disabled tests on requirements:** 0 effective. The `SUPKV_RED_TESTS` gate is intentionally opened by the runner; all seven rows report `pass,run`.
**Circular patterns detected:** 0. Counting seams measure production calls; mutant overlays alter source copies, not expected values.
**Insufficient assertions:** 0 requirement-linked test merely checks existence.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| — | — | `TBD`/`FIXME`/`XXX` in covered production/test files | none | Zero matches |
| — | — | Stub returns, static metric values, polling mirror remnants | none | Live data-flow traces and grep checks are clean |
| — | — | Unresolved Phase-3 must-have or broken key link | none | No blocker or warning |

**Anti-patterns:** 0 found (0 blockers, 0 warnings, 0 advisories).

### Human Verification Required

None. Every Phase-3 acceptance criterion is programmatic: real-socket bounds, process exit codes, metrics, buffer read-backs, codec sizes, property tests, mutation kills, and cross-builds. `behavior_unverified: 0`.

## Gaps Summary

**No gaps found.** All 17 must-haves are verified against the current pre-archive tree `37f358c`, and all 13 XPORT requirements are satisfied.

- Paced and bounded sending is real: listing, record and egress streams share normalized pacing; listings rotate; retransmit ladders arm at emission; the answer queue is bounded and deduplicated.
- Buffers are configured and reported honestly: kernel read-backs are logged, the 65 507-byte send floor is enforced, and 1/20/60 KiB values deliver byte-exact.
- Input is validated before the clock: the validation pipeline precedes every handler/store/clock path, proven by zero Tick/Update for invalid classes.
- Recovery and burst scenarios pass: R-02 drain and burst are green, and hosted scheduled run `46259552727` completed R-01 ×20 successfully in 1,727 s on transport code byte-identical to the current tree.
- Later-phase and pre-archive changes did not regress the phase: the darwin reuse option is test-only, current wait semantics are stronger, persistence confirmation moved with its proof intact, the milestone audit records XPORT-01…13 satisfied, and the full scheduled red/mutation gate is green.

Evidence-scope notes:
1. **Hosted 20× acceptance closed:** scheduled workflow run [46259552727](https://github.com/Djarvur/sup-kv/actions/runs/46259552727) passed `red-r01-x20` at `b7f06a2` in 1,727 s. `git diff b7f06a2..37f358c` shows no change to the transport/core/socket/stand/config/gRPC/metrics source or tests, so the hosted result applies directly to this tree. The milestone audit records this as closing the previously open XPORT-01 evidence.
2. **Later default change:** `max_clock_lead` is now 2 minutes, not Phase 3's original 60 seconds. Phase 7 changed it deliberately to keep the drift-warning window reachable; configurability and pre-clock rejection remain satisfied.
3. **Known relocations:** `internal/udprepl/repl.go` is now five named adapter files; persistence confirmation is now `confirm.go`/`scheduler.go`. Artifact-verb failures are these known path false negatives, not missing behavior.
4. **Key-link heuristic:** the CLI reports 3/39 because it searches literal target paths; Go package-qualified and same-file links were verified manually.
5. **Pre-close acknowledgments/disclosure:** `.planning/v1.1-MILESTONE-AUDIT.md` records 83/83 requirements, 9/9 phases, no critical blockers, and explicit remaining tech debt/manual boundaries outside Phase 3. Phase 3 deferred items are acknowledged as closed/accepted. Existing unrelated planning-file modifications were left untouched; this refresh changes only `03-VERIFICATION.md`.

## Verification Metadata

**Verification approach:** Goal-backward from ROADMAP success criteria and all 13 PLAN must_have sets.
**Must-haves source:** `.planning/ROADMAP.md` Phase 3 plus `03-01-PLAN.md` through `03-13-PLAN.md`.
**Automated checks:** 13 check groups passed, 0 failed, including current lint/tests and hosted scheduled R-01 ×20 plus red/mutation acceptance.
**Human checks required:** 0.
**Total verification time:** approximately 32 minutes for this pre-archive refresh, including current gates and scheduled-run inspection.
**Fingerprint:** computed through `gsd-tools verification.fingerprint`; 121 covered inputs (26 PLAN/SUMMARY artifacts plus 95 declared evidence/config/doc inputs). The report itself is excluded.

---

_Verified: 2026-11-29T12:54:14Z_
_Verifier: ZCode (gsd-verifier)_
