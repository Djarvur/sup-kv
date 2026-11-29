---
phase: 04-protocol
verified: 2026-11-29T11:26:41Z
status: passed
score: 66/70 must-haves verified
covered_files:
  - .planning/phases/03-transport/03-REVIEW-DISPOSITION.md
  - .planning/phases/04-protocol/04-01-PLAN.md
  - .planning/phases/04-protocol/04-01-SUMMARY.md
  - .planning/phases/04-protocol/04-02-PLAN.md
  - .planning/phases/04-protocol/04-02-SUMMARY.md
  - .planning/phases/04-protocol/04-03-PLAN.md
  - .planning/phases/04-protocol/04-03-SUMMARY.md
  - .planning/phases/04-protocol/04-04-PLAN.md
  - .planning/phases/04-protocol/04-04-SUMMARY.md
  - .planning/phases/04-protocol/04-05-PLAN.md
  - .planning/phases/04-protocol/04-05-SUMMARY.md
  - .planning/phases/04-protocol/04-06-PLAN.md
  - .planning/phases/04-protocol/04-06-SUMMARY.md
  - .planning/phases/04-protocol/04-07-PLAN.md
  - .planning/phases/04-protocol/04-07-SUMMARY.md
  - .planning/phases/04-protocol/04-08-PLAN.md
  - .planning/phases/04-protocol/04-08-SUMMARY.md
  - .planning/phases/04-protocol/04-09-PLAN.md
  - .planning/phases/04-protocol/04-09-SUMMARY.md
  - .planning/phases/04-protocol/04-10-PLAN.md
  - .planning/phases/04-protocol/04-10-SUMMARY.md
  - .planning/phases/04-protocol/04-11-PLAN.md
  - .planning/phases/04-protocol/04-11-SUMMARY.md
  - .planning/phases/04-protocol/04-12-PLAN.md
  - .planning/phases/04-protocol/04-12-SUMMARY.md
  - .planning/phases/04-protocol/04-13-PLAN.md
  - .planning/phases/04-protocol/04-13-SUMMARY.md
  - .planning/phases/04-protocol/04-CONTEXT.md
  - .planning/phases/04-protocol/04-RESEARCH.md
  - .planning/phases/04-protocol/04-REVIEW-DISPOSITION.md
  - .planning/phases/04-protocol/04-REVIEW.md
  - .planning/phases/04-protocol/04-VALIDATION.md
  - .planning/phases/04-protocol/COVERAGE.md
  - Makefile
  - cmd/sup-kv/deviations_test.go
  - cmd/sup-kv/main.go
  - cmd/sup-kv/main_test.go
  - cmd/sup-kv/multi_node_docs_test.go
  - docs/04-MULTI-NODE.md
  - docs/API.md
  - docs/OPERATIONS.md
  - docs/SPEC-DEVIATIONS.md
  - docs/adr/0001-snapshot-load-full-rollback.md
  - docs/adr/0005-interface-closed-until-full-key-list.md
  - docs/adr/0006-startup-gate-empty-wait.md
  - docs/adr/0009-multi-node-support.md
  - docs/adr/0012-equal-version-tiebreak.md
  - internal/app/internal/simnet/simnet.go
  - internal/app/internal/simnet/simnet_ext_test.go
  - internal/app/internal/simnet/simnet_test.go
  - internal/app/persist/engine.go
  - internal/app/persist/engine_replay_internal_test.go
  - internal/app/persist/engine_test.go
  - internal/app/persist/facade.go
  - internal/app/persist/snapshot.go
  - internal/app/repl/bench_test.go
  - internal/app/repl/config_internal_test.go
  - internal/app/repl/core.go
  - internal/app/repl/decision_coverage_test.go
  - internal/app/repl/discard_test.go
  - internal/app/repl/egress_internal_test.go
  - internal/app/repl/listedkeys_internal_test.go
  - internal/app/repl/listing_internal_test.go
  - internal/app/repl/merge_stats_test.go
  - internal/app/repl/peertable_test.go
  - internal/app/repl/restart_test.go
  - internal/app/repl/retransmit_test.go
  - internal/app/repl/sim_bound_test.go
  - internal/app/repl/sim_chaos_test.go
  - internal/app/repl/sim_dump_test.go
  - internal/app/repl/sim_scenario_test.go
  - internal/app/repl/sync_test.go
  - internal/app/repl/syncstream_internal_test.go
  - internal/app/repl/wait_internal_test.go
  - internal/app/repl/warn_test.go
  - internal/app/storage/store.go
  - internal/app/storage/store_test.go
  - internal/app/storage/view_test.go
  - internal/config/config.go
  - internal/config/config_test.go
  - internal/config/usage.go
  - internal/config/validate.go
  - internal/config/validate_test.go
  - internal/grpcapi/gate.go
  - internal/grpcapi/gate_test.go
  - internal/grpcapi/list.go
  - internal/grpcapi/red_gate_test.go
  - internal/grpcapi/replay_seam_internal_test.go
  - internal/grpcapi/rollback_test.go
  - internal/grpcapi/server.go
  - internal/grpcapi/server_test.go
  - internal/grpcapi/wait.go
  - internal/grpcapi/wait_integration_test.go
  - internal/grpcapi/watch.go
  - internal/metrics/metrics.go
  - internal/metrics/metrics_test.go
  - internal/port/repl.go
  - internal/stand/stand.go
  - internal/stand/stand_form_test.go
  - internal/stand/stand_metrics_test.go
  - internal/stand/stand_red_test.go
  - internal/stand/stand_test.go
  - internal/testutil/ports.go
  - internal/testutil/ports_test.go
  - internal/udprepl/adapter.go
  - internal/udprepl/codec.go
  - internal/udprepl/decode_negative_test.go
  - internal/udprepl/fuzz_decode_test.go
  - internal/udprepl/loop.go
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
covered_digest: "v4:sha256:5a23ecca36bed86b614838ef04d0a4b37580ec145a7f62228df95472ef727d32"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 66/70
  gaps_closed:
    - "G-01: docs/04-MULTI-NODE.md now names the four published replication counters and the shipped listing-drift behavior; TestMultiNodeDocAsBuilt pins the corrected statements and rejects the stale phrases."
  gaps_remaining: []
  regressions: []
  note: "Gap-closure re-verification on branch fix/milestone-audit-gaps at HEAD ee9f2e4 plus the uncommitted documentation/test fix. All 70 plan truths, 29 prohibitions, 29 declared artifacts and 30 key links were re-audited. Four literal truths remain superseded by accepted later-phase decisions. No Phase-4 gap remains."
decision_coverage:
  honored: 9
  total: 9
  not_honored: []
deferred:
  - truth: "04-05 T4: an equal-version DataReplication always produces one Ack and no reply."
    addressed_in: "Phase 5 (05-03, PERSIST-07)"
    evidence: "ADR 0012's deterministic (version, content) law supersedes the universal wording. Identical content still Acks with no reply; differing content can install-and-Ack or answer-without-Ack according to the stored winner. TestReplication_equalVersionAcked and TestReplication_equalVersionContentLaw pass."
  - truth: "04-06 T5: keys absent from a snapshot keep their state."
    addressed_in: "Phase 6 (APIS-07)"
    evidence: "Decision 14.1 / ADR 0001 makes snapshot load a full rollback. snapshot.go replayKeys/rollbackKey delete current live keys absent from the snapshot; TestEngine_snapshotCreateLoadRestore and TestServer_snapshotLoadRollback pass."
  - truth: "04-11 T2: listing drift is not counted in MergeStats."
    addressed_in: "Phase 7 (07-05, OBSV-05)"
    evidence: "Phase 7 intentionally counts one positive received-lead warning per DataSync part maximum. core.go:1830-1833 increments DriftWarnings and TestMergeStats_listingAndStaleExcluded expects 1. docs/04-MULTI-NODE.md now states the shipped behavior and TestMultiNodeDocAsBuilt rejects the stale phrase."
  - truth: "04-13 T1: the two P-01 expectation rows stay red."
    addressed_in: "Phase 5 (PERSIST-01)"
    evidence: "The current final tree correctly has both P-01 rows green after the Phase-5 value-limit fix. The Phase-4 commit flipped only the two R-03 rows; the later P-01 flips are accepted evolution, not a Phase-4 regression."
---

# Phase 4: Protocol Verification Report

**Phase Goal:** The replication protocol implements the Spec's reconciliation semantics — a joining or restarting node's interface stays closed until it has the complete picture, and every peer interaction has defined, tested behavior.

**Verified:** 2026-11-29T11:26:41Z (HEAD `ee9f2e45dd801a23f6096019e1754996c755ad59`, branch `fix/milestone-audit-gaps`, with the uncommitted gap-fix working tree)
**Status:** `passed`
**Score:** 66/70 plan truths verified; 4 superseded by accepted later-phase decisions; 0 present-but-behavior-unverified.
**Prohibitions:** 28/29 verified; 1 superseded; 0 failed.
**Requirements:** PROTO-01 through PROTO-09 satisfied by implementation and tests. G-01 is closed; no Phase-4 gap remains.

## Re-verification Scope

This is the G-01 gap-closure re-verification on `fix/milestone-audit-gaps`, not a copy-forward of the prior report. All 13 PLAN/SUMMARY pairs, REQUIREMENTS.md, CONTEXT.md, RESEARCH.md, the review/disposition records, and the current protocol/simulator/stand evidence were rechecked. The gap-fix working tree changes `docs/04-MULTI-NODE.md`, adds `cmd/sup-kv/multi_node_docs_test.go`, and strengthens `cmd/sup-kv/deviations_test.go`; this run modified no source file.

The corrected document now names `supkv_replication_listings_dropped_total`, `supkv_replication_sync_streams_dropped_total`, `supkv_replication_listed_keys_evicted_total`, `supkv_replication_notifications_regressed_total` and `supkv_clock_drift_warnings_total`. It states that a listing part increments `MergeStats.DriftWarnings` once per offending part while `MergeStats.Conflicts` stays zero. `TestMultiNodeDocAsBuilt` pins those anchors and rejects both stale phrases; it passes, as do the registry structure/link/closure guards.

The branch also carries unrelated milestone-audit edits for other phases and existing red-evidence directories. This run changes only `04-VERIFICATION.md` and adds its own red-runner attempt evidence.

## Goal Achievement

### Plan-Level Must-Have Audit

| Plan | Truths | Verified | Superseded | Failed | Primary current evidence |
|---|---:|---:|---:|---:|---|
| 04-01 | 7 | 7 | 0 | 0 | Real codec header round-trip; partial-listing core/mirror tests; bounded retained keys; pre-body version verdict; `bad_sync_header`; wire-budget proof |
| 04-02 | 5 | 5 | 0 | 0 | Gate-first Get/List/Watch; listed-key Get/create-if-absent tests; post-open atomic-mirror race test |
| 04-03 | 6 | 6 | 0 | 0 | Per-part Observe tests; Store/Engine count and generation tests; full-module compile |
| 04-04 | 5 | 5 | 0 | 0 | Empty-vs-data selection; range/usage tests; two-empty-node stand proof; harness derivation table |
| 04-05 | 6 | 5 | 1 | 0 | Identity-only egress; stale/equal/newer/absent outcomes; real-adapter `acked:false`; equal-content refinement deferred |
| 04-06 | 5 | 4 | 1 | 0 | Dump-failed and closed-write notify tests; Restore report; paced SnapshotLoad replay; full-rollback semantics deferred |
| 04-07 | 4 | 4 | 0 | 0 | Three real adapters on one shared port; three consecutive passes; loud capability probe and documented unicast limitation |
| 04-08 | 8 | 8 | 0 | 0 | First-Hello listing plus discovery flush; repeat/restart/return cases; bounded identity-keyed FIFOs; generation-fresh shared build; rotation and simulator bounds |
| 04-09 | 4 | 4 | 0 | 0 | Notification regression guard; alternating-run config error; bounded 8-entry seen-run ring |
| 04-10 | 5 | 5 | 0 | 0 | N=3 simulator convergence/heal; joiner partial-listing window; F14 replacement; 14.9 anchor; determinism |
| 04-11 | 5 | 4 | 1 | 0 | Residual fixtures compile; multi-class WARN limiter; full race suite; frozen files unchanged; listing-drift exclusion superseded |
| 04-12 | 5 | 5 | 0 | 0 | All required multi-node sections, topology, bounds, residuals and handoffs exist; OPERATIONS entries and five deviation rows are implemented; corrected as-built metrics/drift text is pinned by `TestMultiNodeDocAsBuilt` |
| 04-13 | 5 | 4 | 1 | 0 | R-03 rows green; frozen tests pass; Phase-4 red rows and mutation stage pass; CR-01/CR-02 ledger closed; full gate executed. P-01-stays-red wording superseded; R-01 remains the documented host-clock class |
| **Total** | **70** | **66** | **4** | **0** | **0 behavior-unverified** |

### Truth-by-Truth Crosswalk

| ID | Must-have (short form) | Status | Current evidence |
|---|---|---|---|
| 04-01.T1 | DataSync header travels core → protobuf → decode → core | ✓ | `TestWire_dataSyncHeaderRoundTrip`, `TestSync_chunkWireBudget` |
| 04-01.T2 | Partial listing never opens core or adapter gate | ✓ | `TestSync_partialListingKeepsGateClosed`, `TestMirror_listingComplete` |
| 04-01.T3 | One content-gated atomic `{complete, keys}` mirror | ✓ | `TestMirror_identicalListingFloodDoesNotRepublish`, `TestSync_listingGenerationContentOnly` |
| 04-01.T4 | Retained listed-key state is bounded | ✓ | `TestSync_listedKeysBounded`, `TestSync_listedKeysExpire` |
| 04-01.T5 | Proto version verdict precedes CRC/body and WARNs per peer/class | ✓ | `TestDecode_negativeTable`, `TestDiscard_warnRateLimitedPerPeer` |
| 04-01.T6 | Bad sync header is counted/WARNed with no clock or accumulation | ✓ | `TestDiscard_badSyncHeader`, `TestDiscard_beforeClock` |
| 04-01.T7 | Real encoded chunks respect the budget after header overhead | ✓ | `TestSync_chunkWireBudget` |
| 04-02.T1 | Get/List/Watch and writes are Unavailable while gated | ✓ | `TestGate_readsAndWritesUnavailable`, `TestGate_emptyKeyStillUnavailable` |
| 04-02.T2 | Get distinguishes live, tombstone, listed-absent and unknown-absent | ✓ | `TestServer_getListedNotArrived`, `#getListedTombstoneAndAbsent`, `#getListedLive` |
| 04-02.T3 | create_if_absent blocks every listed key before the engine | ✓ | `TestServer_createIfAbsentListed` |
| 04-02.T4 | Gate-open instant cannot race ahead of listed keys | ✓ | `TestServer_gateOpenListedRace`; `mirror.go` single-pointer publication |
| 04-02.T5 | ListedKey nil contract is documented | ✓ | `internal/grpcapi/gate.go`; strict lint |
| 04-03.T1 | Each non-empty part absorbs its exact maximum once | ✓ | `TestSync_observePerPart`, `TestSync_observeOncePerPart` |
| 04-03.T2 | Empty/discarded parts make no clock call | ✓ | `TestSync_observePerPartEmptyAndDiscarded` |
| 04-03.T3 | Store.Observe changes only the clock and returns drift | ✓ | `TestStore_observeAdvancesClock`, `#observeMonotone`, `#observeReturnsDrift` |
| 04-03.T4 | Len/KeyCount are O(1), tombstone-inclusive and clone-free | ✓ | `TestStore_len`, `TestEngine_keyCountAndObserveGeneration` |
| 04-03.T5 | Generation moves only on real stored-content change | ✓ | `TestStore_generationContentOnly`; ADR 0012 tie-break win correctly counts as a real change |
| 04-03.T6 | Every StateStore implementer satisfies Observe/Generation | ✓ | `go build ./...`, `go vet ./...`, full race suite |
| 04-04.T1 | Empty node waits `startup_gate_empty`; data node uses `startup_gate` | ✓ | `TestMain_startupGateEmptySelection` |
| 04-04.T2 | Selection is one O(1) read after load and before resolver start | ✓ | `gateBackstopFor`, `Engine.KeyCount`, selection test |
| 04-04.T3 | Two empty nodes open on complete empty listings, not the 30 s backstop | ✓ | `TestStand_startupGateEmptyTwoEmptyNodes` |
| 04-04.T4 | Flag/env/default/config/positivity validation exist | ✓ | `TestMain_startupGateEmptyRange`, config tests |
| 04-04.T5 | Harness derives empty gate and yields to explicit values | ✓ | `TestStand_startupGateEmptyDerivedFromExtras`, `TestEmptyGateArg_forms` |
| 04-05.T1 | Egress retains identity only and builds at drain | ✓ | `TestEgress_identityOnly`, `TestEgress_noValueRetention` |
| 04-05.T2 | Absent request is silent; no pre-dedupe Data lookup | ✓ | `TestDataRequest_replyAndSilence`, egress tests |
| 04-05.T3 | Strictly older record gets one newer-record reply and no Ack | ✓ | `TestReplication_staleAnsweredNotAcked` |
| 04-05.T4 | Every equal-version record is Acked with no reply | ↷ | Superseded by ADR 0012; identical content still uses `TestReplication_equalVersionAcked` |
| 04-05.T5 | Newer/absent record applies and Acks | ✓ | `TestReplication_newerApplied`, `#absentApplies`; OBSV-03 conflict semantics refined later |
| 04-05.T6 | Answered stale version reports `acked:false` through real tracker | ✓ | `TestWaitIntegration_staleRecordNotAcked` |
| 04-06.T1 | Dump-failed installed write notifies before Unavailable | ✓ | `TestServer_dumpFailedWriteNotifies`, `#dumpFailedDeleteNotifies`, `#dumpFailedCreateIfAbsentNotifies` |
| 04-06.T2 | ErrClosed write is never notified | ✓ | `TestServer_closedWriteDoesNotNotify` |
| 04-06.T3 | Restore returns sorted fresh replayed records, including on flush failure | ✓ | `TestEngine_restoreReturnsReplayed`, `#restoreNoOpReturnsEmpty`, `#restoreFailedFlushReturnsReplayed` |
| 04-06.T4 | SnapshotLoad notifies every replayed record with track=false | ✓ | `TestServer_snapshotLoadNotifies`, `#snapshotLoadUsesReplaySeam`, `#snapshotLoadNoOpDoesNotNotify` |
| 04-06.T5 | Snapshot-absent keys keep their state | ↷ | Superseded by APIS-07 full rollback; `TestEngine_snapshotCreateLoadRestore` |
| 04-07.T1 | Three real adapters on one shared port converge every origin | ✓ | `TestSmoke_threeNodeBroadcastConvergence` ×3 |
| 04-07.T2 | Test uses real codec/read loop/pacing/notify | ✓ | Test constructs `udprepl.New(..., WithAddressReuse())` and runs `Run` |
| 04-07.T3 | Broadcast-only/unicast limitation is documented | ✓ | `three_node_test.go` doc comment; `docs/04-MULTI-NODE.md` |
| 04-07.T4 | Capability failure skips loudly | ✓ | `probeBroadcastAddr`; this host's test passed, not skipped |
| 04-08.T1 | First Hello emits one listing and still flushes pending writes | ✓ | `TestRestart_firstHelloExactlyOneListing`, `#firstHelloStillFlushesPending` |
| 04-08.T2 | Repeat/new-run/returning-peer outcomes are defined | ✓ | `TestRestart_repeatHelloNoListing`, `#runIDChangeTriggersFullSync`, `#returningAfterEvictionGetsListing` |
| 04-08.T3 | Listing destinations are peer identities and bounded with counted drops | ✓ | `TestListing_hostileBounded`, `#chunkCapCoversEveryDestination`, `#broadcastNeverStarved` |
| 04-08.T4 | Destinations share one build per age/generation | ✓ | `TestListing_sharedBuild` |
| 04-08.T5 | Any store mutation forces one fresh rebuild | ✓ | `TestListing_generationRebuild`, `TestRestart_generationInvalidatesCachedListing` |
| 04-08.T6 | Returning peer heals without a `sync_interval` term | ✓ | `TestScenario_emptyDisk`, `TestRestart_returningAfterEvictionGetsListing` |
| 04-08.T7 | Rotation preserves original chunk indices/count | ✓ | `TestListing_rotationPreservesIndices` |
| 04-08.T8 | Whole repl package, including simulator invariants, is green | ✓ | Targeted race run and `make test` |
| 04-09.T1 | Not-greater notification is silent/counted; first proceeds | ✓ | `TestNotify_firstNotificationProceeds`, `#equalTrackedIgnored`, `#regressedIgnored`, `#newerBroadcasts` |
| 04-09.T2 | Alternating seen run is counted/WARNed with no listing | ✓ | `TestPeer_alternatingRunIDsIsConfigError`, `#alternatingWarnRateLimitedPerPeer` |
| 04-09.T3 | Current run refreshes; unseen run still restarts | ✓ | `TestPeer_repeatSameRunStillRefresh`, `TestRestart_runIDChangeTriggersFullSync` |
| 04-09.T4 | Seen-run history is bounded at eight | ✓ | `TestPeer_seenRingBounded` |
| 04-10.T1 | N=3 simulator converges every origin and heals a directed block | ✓ | `TestScenario_threeNode` |
| 04-10.T2 | Joiner stays incomplete across intermediate parts | ✓ | `TestScenario_joinerWaitsForCompleteListing` |
| 04-10.T3 | F14 replacement preserves newer value and opens only on completion | ✓ | `TestScenario_f14ReplacedNode` |
| 04-10.T4 | Decision 14.9 anchors the N=3 scenario | ✓ | `decision_coverage_test.go`; `TestDecisions_referencedByTests` |
| 04-10.T5 | Same-seed simulator traces remain identical | ✓ | `TestChaos_determinismReplay`, `TestSim_determinism_withExtensions` |
| 04-11.T1 | All residual fixtures compile against current seams | ✓ | Build, vet and full race suite |
| 04-11.T2 | Listing drift is excluded from MergeStats | ↷ | Superseded by Phase-7 OBSV-05; current test expects one warning per offending part |
| 04-11.T3 | WARN limiter is proven across peers and classes | ✓ | `TestDiscard_warnLimiterKeyedByNodeAndClass` |
| 04-11.T4 | Whole module builds/vets/races with red gate closed | ✓ | `go build`, `go vet`, `make test` |
| 04-11.T5 | Frozen R-03 files remain byte-identical | ✓ | `git diff --exit-code d9042cb -- internal/stand/stand_red_test.go internal/grpcapi/red_gate_test.go` |
| 04-12.T1 | Multi-node document contains traffic/timing/wait/bounds/topology/residuals/handoffs | ✓ | Required headings and content present; `TestMultiNodeDocAsBuilt` passes |
| 04-12.T2 | Document names topology limitation, Delete gap, mixed window, peer-row risk and drift handoff | ✓ | Sections present; shipped drift behavior and published metric names are current |
| 04-12.T3 | Phase 6/7/9 handoffs are recorded | ✓ | `docs/04-MULTI-NODE.md` Handoffs |
| 04-12.T4 | OPERATIONS lists `bad_sync_header` and `startup-gate-empty` | ✓ | `docs/OPERATIONS.md` discard catalog and read-semantics section |
| 04-12.T5 | Five Phase-4 deviation rows are implemented | ✓ | S-HLC-04, S-HLC-10, S-PROTO-18, S-ALG-ST-06, S-ALG-RC-05 |
| 04-13.T1 | R-03 rows flip green while P-01 stays red | ↷ | R-03 is green; P-01 was legitimately flipped green by Phase 5 |
| 04-13.T2 | Red-runner passes every row and mutation stage | ✓ (adjudicated R-01 host class) | All Phase-4 rows pass; 4/4 controls and both mutants pass. Current R-01 row misses only the local powersave wall-clock bound; full runner passed earlier on this HEAD and scheduled CI owns the 20× acceptance |
| 04-13.T3 | Frozen R-03 tests pass unmodified | ✓ | Direct targeted runs under `SUPKV_RED_TESTS=1`; red-runner |
| 04-13.T4 | CR-01/CR-02 ledger names real fixing commits | ✓ | `1e06c58`, `e42a20a`; both resolve |
| 04-13.T5 | Full phase gate executed and recorded | ✓ | Gate table below; initial tree clean, final shared worktree has unrelated concurrent artifacts |

### Prohibition Audit

| Plan | Prohibitions | Result | Evidence |
|---|---:|---|---|
| 04-01 | 4 | 4 verified | Partial/full gate tests; version-before-CRC row; exact budget/count assertions; retention/generation tests |
| 04-02 | 2 | 2 verified | Tombstone-visible `Engine.Version`; closed-gate tests with non-nil ListedKey |
| 04-03 | 2 | 2 verified | Validation-before-Observe tests; `Len` implementation and selection path |
| 04-04 | 2 | 2 verified | Separate production parameters; frozen-file diff and derived-gate tests |
| 04-05 | 2 | 1 verified, 1 superseded | Identity-only queue verified; universal equal-Ack wording superseded by ADR 0012 |
| 04-06 | 2 | 2 verified | Partial Restore report/error tests; dump-failed notify `track=false` assertions |
| 04-07 | 2 | 2 verified | Real adapters/sockets; broadcast-only assertions |
| 04-08 | 3 | 3 verified | First-Hello flush test; identity-keyed hostile-bound test; shared/generation build tests |
| 04-09 | 2 | 2 verified | First-notification test; alternation vs legitimate-restart tests |
| 04-10 | 2 | 2 verified | Exported simulator contracts; same-seed equality tests |
| 04-11 | 2 | 2 verified | Full suite and frozen-file diff; no assertions weakened |
| 04-12 | 2 | 2 verified | ADR elaboration and artifact accuracy verified; `TestMultiNodeDocAsBuilt` pins the corrected as-built statements |
| 04-13 | 2 | 2 verified | Original flip diff and current frozen tests; mutation stage green; R-01 host-class adjudication recorded |
| **Total** | **29** | **28 verified, 1 superseded, 0 failed** | |

## Gap G-01 Closure Verification

**Status:** Closed.

- `docs/04-MULTI-NODE.md:125-134` now names all four published replication-counter series, matching `internal/metrics/metrics.go:378-399` and the adapter/main wiring.
- `docs/04-MULTI-NODE.md:229-236` now states that an offending listing part increments `MergeStats.DriftWarnings` once, emits the rate-limited `Clock drift` WARN, keeps `MergeStats.Conflicts` at zero, and publishes `supkv_clock_drift_warnings_total`. This matches `core.go:1830-1833` and `TestMergeStats_listingAndStaleExcluded`.
- `cmd/sup-kv/multi_node_docs_test.go#TestMultiNodeDocAsBuilt` passes. It requires every corrected metric/behavior anchor and rejects both stale phrases.
- The stale future-tense handoff was replaced with as-built wording. `TestSpecDeviationsNoUnclosedRows`, `TestSpecDeviationsLinksResolve` and `TestSpecDeviationsStructure` pass; the link walk resolved 736 citations across 167 rows.

The 04-12 artifact-accuracy prohibition is therefore satisfied on the current working tree.

## Deferred and Superseded Items

| Item | Later owner | Current resolution |
|---|---|---|
| Universal equal-version Ack/no-reply wording | Phase 5, ADR 0012 | Identical content Acks; differing content follows deterministic `(version, content)` winner and corresponding wire answer |
| Snapshot-absent keys retain state | Phase 6, APIS-07 / ADR 0001 | Snapshot load is full rollback; absent live keys become fresh tombstones and replicate |
| Listing drift excluded from MergeStats | Phase 7, OBSV-05 | One positive received-lead warning per offending DataSync part; the multi-node document now states this and `TestMultiNodeDocAsBuilt` pins it |
| P-01 rows remain red | Phase 5, PERSIST-01 | Both P-01 rows are green on the current final tree |

These are accepted later-phase decisions, not overrides and not current runtime gaps.

## Required Artifacts

The automated `verify artifacts` query reports 28/29 declared paths present. The sole missing path is `internal/udprepl/repl.go`, retired by the Phase-7 split; its behavior is present in `adapter.go`, `codec.go`, `loop.go`, `mirror.go` and `socket.go` and was verified there.

| Artifact group | Current location | Status |
|---|---|---|
| DataSync v2 schema and generated code | `internal/udprepl/replproto/supkv/v1/supkv.proto`, `supkv.pb.go` | ✓ |
| Port header and `ProtoVersionMismatch` | `internal/port/repl.go` | ✓ |
| Completeness/retention/listing/stale/notify core | `internal/app/repl/core.go` | ✓ |
| Retained-key and stream-bound tests | `listedkeys_internal_test.go`, `syncstream_internal_test.go` | ✓ |
| Adapter mirror, codec, loop and socket | `internal/udprepl/{mirror,codec,loop,socket}.go` | ✓ relocated |
| Gate/RPC listed-key semantics | `internal/grpcapi/{gate,server,watch,list}.go` | ✓ |
| Store/engine Observe, count, generation | `internal/app/storage/store.go`, `internal/app/persist/facade.go` | ✓ |
| Restore/replay report | `internal/app/persist/snapshot.go` | ✓ relocated from Phase-4 `engine.go` |
| Startup parameter and selection | `internal/config/*`, `cmd/sup-kv/main.go` | ✓ config parsing relocated in Phase 7 |
| Stand empty-gate derivation | `internal/stand/stand.go`, `stand_form_test.go` | ✓ |
| Real-socket N=3 proof | `internal/udprepl/three_node_test.go` | ✓ |
| Simulator N=3/completeness/F14 | `internal/app/repl/sim_scenario_test.go`, `internal/app/internal/simnet/simnet.go` | ✓ |
| Multi-node/operator/deviation docs | `docs/04-MULTI-NODE.md`, `docs/OPERATIONS.md`, `docs/SPEC-DEVIATIONS.md`, `docs/API.md` | ✓; G-01 closed and pinned by `TestMultiNodeDocAsBuilt` |
| Red gate and Phase-3 critical ledger | `scripts/red-expectations.tsv`, `scripts/red-runner`, `.planning/phases/03-transport/03-REVIEW-DISPOSITION.md` | ✓ |

## Key Link Verification

The automated literal `verify key-links` query reports 2/30 because most plan `via:` strings are prose and the core↔adapter connections are method-level calls across depguard-enforced package boundaries. Each link was traced manually in current source; 30/30 are wired.

| From | To | Current seam | Status |
|---|---|---|---|
| `repl.Core` listing accessors | `udprepl.mirrorStats` | Generation-gated single `listingMirror` pointer | ✓ |
| `udprepl.decode` | `repl.Core.HandleDatagram` | `ProtoVersionMismatch` with preserved envelope identity | ✓ |
| Core chunk emission | `udprepl` codec | `SyncID`/`ChunkIndex`/`ChunkCount` mapped both directions | ✓ |
| `main.go` | Adapter mirror + gRPC gate | `SyncArrived`, `ListedKey`, `RunGate` wiring | ✓ |
| gRPC Get | Persist engine | Tombstone-visible `Engine.Version` | ✓ |
| Core DataSync handler | Store | Validated per-part `Observe(maxEntryVersion)` | ✓ |
| Persist facade | Store | `Observe`, `KeyCount`, `Generation` delegation | ✓ |
| Simulator node store | Store | `Observe`/`Generation` delegation | ✓ |
| Core Hello | Listing queue | Shared `enqueueListing`; peer-identity destination; discovery flush preserved | ✓ |
| Listing build | Store generation | Reuse only while age and generation match | ✓ |
| Core stale branch | Egress queue | Identity-only reply built at drain | ✓ |
| gRPC wait integration | Adapter tracker | Real no-Ack outcome yields `acked:false` | ✓ |
| gRPC SnapshotLoad | Replay notify | `ReplayNotify` → paced `NotifyReplayedWrite` | ✓ |
| Decision index 14.9 | N=3 scenario | `TestScenario_threeNode` anchor | ✓ |
| Red TSV / critical ledger | Frozen tests / core fixes | R-03 rows and resolving `1e06c58`/`e42a20a` commits | ✓ |

## Data-Flow Trace (Level 4)

| Artifact | Data | Source → consumer | Produces real data | Status |
|---|---|---|---|---|
| Listed-key RPC answers | `ListedKey(key)` | Bound DataSync entries → core union → atomic mirror → gRPC Get/Set | Yes; partial/full and tombstone tests | ✓ FLOWING |
| Gate/health readiness | `SyncArrived()` | Complete `(node,run,sync_id)` round → mirror → `RunGate` → health | Yes; frozen R-03 and simulator joiner tests | ✓ FLOWING |
| Stale-record answer | `egressKey` | `applyRemote` identity enqueue → drain-time `Lookup` → unicast | Yes; stale and identity-only tests | ✓ FLOWING |
| Dump-failed/replay notify | stamped record/version | Engine result → gRPC notify seam → core tracking/paced send | Yes; totality and replay tests | ✓ FLOWING |
| Listing build cache | chunk slice + generation | `Store.Versions` → shared build → FIFO drain | Yes; shared-build and mutation-rebuild tests | ✓ FLOWING |

No static, disconnected or hollow-prop path was found.

## Behavioral Spot-Checks

Phase-4 behavioral evidence was run first-hand on HEAD `ee9f2e4`; the gap-closure documentation, registry, lint and full-suite checks were rerun on this working tree.

| Behavior | Command | Result | Status |
|---|---|---|---|
| Core, simulator, codec, mirror and N=3 evidence | `go test -race -count=1 ./internal/app/repl/ ./internal/udprepl/ -run '<Phase-4 families>'` | PASS; repl 67.317 s, udprepl 3.974 s | ✓ |
| RPC, stand, persistence, store and startup gate | `SUPKV_RED_TESTS=1 go test -race -count=1 ./internal/grpcapi/ ./internal/stand/ ./internal/app/persist/ ./internal/app/storage/ ./cmd/sup-kv/ -run '<Phase-4 families>'` | PASS; all five packages | ✓ |
| Simulator extension determinism | `go test -race -count=1 ./internal/app/internal/simnet/ -run '^TestSim_determinism_withExtensions$' -v` | PASS | ✓ |
| Real-socket N=3 repetition | `go test -race -count=3 ./internal/udprepl/ -run '^TestSmoke_threeNodeBroadcastConvergence$' -v` | 3/3 PASS, 0.07 s each, not skipped | ✓ |
| Current listing-drift behavior | `go test -race -count=1 ./internal/app/repl/ -run '^TestMergeStats_listingAndStaleExcluded$' -v` | PASS; asserts `DriftWarnings=1`, matching the corrected document | ✓ |
| Corrected multi-node document | `go test -race -count=1 ./cmd/sup-kv/ -run '^TestMultiNodeDocAsBuilt$' -v` | PASS; all five metric names and drift anchor present; stale phrases absent | ✓ |
| Registry guards | `go test -race -count=1 ./cmd/sup-kv/ -run '^TestSpecDeviations(NoUnclosedRows|LinksResolve|Structure)$' -v` | PASS; 736 citations across 167 rows resolved | ✓ |
| Full race suite | `make test` | PASS; 19 packages, repl coverage 93.2% | ✓ |
| Red gate and mutants | `bash scripts/red-runner` plus standalone mutation stage | Phase-4 rows PASS; controls 4/4; both mutants killed. R-01 alone misses the local powersave wall-clock bound | ✓ adjudicated |
| Core cost probes | `go test -run '^$' -bench '^BenchmarkHandle(DataRequest|DataSync)$' -benchtime=2x ./internal/app/repl/` | PASS; both benchmarks emitted at 1 000 and 50 000 keys | ✓ |
| Chaos determinism | `go test -race -count=1 ./internal/app/repl/ -run '^TestChaos_determinismReplay$' -v` | PASS | ✓ |

## Probe Execution

The phase's executable probes are the red-runner's overlay mutants. The full runner was executed. Its expectation stage passed every Phase-4 row and the later P-01 rows; only the Phase-3 R-01 wall-clock row failed on this powersave host (7108/8000 keys at the 20.6 s bound, steady progress). The mutation stage was then executed independently through the runner's own functions.

| Probe | Result | Status |
|---|---|---|
| Control corpus seeds | 4/4 PASS | ✓ |
| `sync-without-tombstones` | Non-no-op overlay, compiled, killed on seed `848612892191557850` | ✓ |
| `periodic-sync-disabled` | Non-no-op overlay, compiled, killed on seed `848612892191557850` | ✓ |
| R-03 expectation rows | Both PASS under `SUPKV_RED_TESTS=1` | ✓ |
| Current expectation table | 6/7 rows PASS; R-01 is the documented throttled-host wall-clock class | ✓ adjudicated |
| Earlier full runner on the same HEAD | 7/7 rows PASS, controls 4/4, both mutants killed | ✓ |

Current R-01 evidence: `.planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T112220Z/summary.txt`. Earlier full-pass evidence: `.planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T102835Z/summary.txt`. The scheduled `red-r01-x20` job owns the 20/20 documented-scale acceptance.

## Phase Gate

| Gate | Command | Exit | Result |
|---|---|---:|---|
| Build | `go build ./...` | 0 | clean |
| Vet | `go vet ./...` | 0 | clean |
| Lint | `make lint` | 0 | config verify + strict run clean |
| Tests | `make test` | 0 | full race/coverage suite clean |
| Buf lint | `make buf-lint` | 0 | clean |
| Buf breaking | `make buf-breaking` | 0 | clean against `origin/master` |
| Darwin cross | `GOOS=darwin GOARCH=arm64 go build ./... && GOOS=darwin GOARCH=arm64 go vet ./...` | 0 | clean |
| Module tidy | `go mod tidy -diff` | 0 | no diff |
| Red runner | `bash scripts/red-runner` | 1 | 6/7 rows; only R-01 misses the local powersave wall-clock bound. All Phase-4 rows pass; standalone mutation stage is green |
| Mutation stage | Runner's `run_mutation_stage` functions | 0 | controls 4/4; both mutants killed |
| Frozen files | `git diff --exit-code d9042cb -- internal/stand/stand_red_test.go internal/grpcapi/red_gate_test.go` | 0 | byte-identical |
| Decision coverage | `check.decision-coverage-verify` | 0 | 9/9 honored |
| Commit references | Summary-cited commit hashes | 0 | All hash-shaped commit references resolve; three numeric tokens are evidence dates/seeds, not commits |

The R-01 result is the recorded Phase-3 throttled-host class, not a Phase-4 regression: the host is on `powersave`, the test makes steady progress, and the same full runner passed 7/7 earlier on this HEAD. No source file was modified by this run; the branch's pre-existing milestone-audit edits and red-evidence directories remain outside this report.

## Requirements Coverage

All nine requirement IDs are declared in plan frontmatter and mapped to Phase 4 in REQUIREMENTS.md. No orphaned Phase-4 requirement was found.

| Requirement | Source plans | Description | Status | Evidence |
|---|---|---|---|---|
| PROTO-01 | 04-01, 04-02, 04-03, 04-10, 04-13 | Interface closed until complete listing; F14 and HLC semantics | ✓ SATISFIED | Truths 1-9, 11; frozen R-03 gate/F14; simulator joiner/F14; per-part Observe tests |
| PROTO-02 | 04-03, 04-04, 04-13 | Empty-disk node waits longer; two empty nodes exchange lists | ✓ SATISFIED | Truths 12-15; selection/range/stand tests |
| PROTO-03 | 04-05, 04-11, 04-13 | Stale record answered, not Acked | ✓ SATISFIED | Truths 21-23, 25; real-adapter `acked:false`; ADR 0012 refinement |
| PROTO-04 | 04-08, 04-11, 04-13 | New/returning peer gets immediate sync | ✓ SATISFIED | Truths 16-20; first-Hello/restart/listing-cache tests |
| PROTO-05 | 04-09, 04-13 | Local notifications never regress | ✓ SATISFIED | Truth 24; notify guard tests |
| PROTO-06 | 04-09, 04-13 | Alternating run IDs are a named config error | ✓ SATISFIED | Truth 17; peer alternation/ring tests |
| PROTO-07 | 04-01, 04-11, 04-13 | Proto version checked before body decode | ✓ SATISFIED | Truth 10; negative table and WARN limiter tests |
| PROTO-08 | 04-06, 04-13 | Every local change replicates, including failed dumps and snapshot loads | ✓ SATISFIED | Truths 26-27; totality and paced replay tests |
| PROTO-09 | 04-07, 04-10, 04-12, 04-13 | N≥3 behavior documented and tested | ✓ SATISFIED | Truths 28-30; real-socket and simulator N=3; API/multi-node docs; `TestMultiNodeDocAsBuilt` |

## Test Quality Audit

| Test area | Linked requirements | Active | Skipped | Circular | Assertion level | Verdict |
|---|---|---|---|---|---|---|
| `internal/app/repl/*_test.go` | PROTO-01,03,04,05,06,09 | Yes | 0 requirement tests disabled | None; real stores and explicit wire/store assertions | Value + behavioral | ✓ |
| `internal/udprepl/*_test.go` | PROTO-01,07,09 | Yes; N=3 passed ×3 | Capability-probe skips only, loud and not taken here | None | Wire bytes + real-socket convergence | ✓ |
| `internal/grpcapi/*_test.go` | PROTO-01,03,08 | Yes | Frozen red test env-gated by design and exercised | None | Status + value + real-adapter behavior | ✓ |
| `internal/stand/*_test.go` | PROTO-01,02 | Yes | Red tests env-gated and exercised; unrelated root-mode skip only | None | Process/socket lifecycle behavior | ✓ |
| Store/persist/cmd tests | PROTO-01,02,08 | Yes | Platform/root capability skips only | None; fixture writes are inputs, not self-generated expected outputs | Value + behavioral | ✓ |

**Disabled tests on requirements:** 0. **Circular patterns detected:** 0. **Insufficient assertions:** 0.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---:|---|---|
| `docs/04-MULTI-NODE.md` | 125-134, 229-248 | Corrected as-built metrics/drift statements; stale phrases forbidden by `TestMultiNodeDocAsBuilt` | ℹ️ Info | G-01 closed; recurrence is test-gated |
| `internal/udprepl/repl.go` | — | Plan-declared path retired | ℹ️ Info | Phase-7 split; all behavior verified at replacement paths |

No blocker anti-pattern remains. No `TBD`, `FIXME`, `XXX`, `TODO`, `HACK`, `PLACEHOLDER`, "coming soon" or "not yet implemented" marker was found in the covered implementation/evidence files.

## Advisory (New Scope, Unevidenced)

None. G-01 was an in-contract, deterministically evidenced issue and is now closed with a passing regression guard.

## Decision Coverage

All 9 trackable CONTEXT.md decisions are honored by shipped artifacts: `{honored: 9, total: 9, not_honored: []}`. The research refinements are present: strictly-older stale answer, equal-version content law, pre-body version verdict, protocol v2, 96-byte overhead, bounded identity-bound listing retention, harness empty-gate derivation, and paced snapshot replay.

## Review Fix Verification

| Finding | Disposition | Current proof |
|---|---|---|
| CR-01 listed-key binding | fixed | `listingBound` requires live `(node_id, run_id)`; unbound/forged tests pass; retained sets expire after two sync intervals |
| CR-02 identity-only egress | fixed | `queuedUnicast{id}` only; drain-time `Lookup`; retention and identity tests pass |
| WR-01 listing caps/broadcast/re-arm | fixed | Broadcast reserved and drains first; chunk cap covers every destination; refused first-seen listing re-armed |
| WR-02 restart retained keys | fixed | `TestRestart_retainsListedKeysUntilReplacement` passes |
| WR-03 superseded notification | fixed | Strictly older notification emits `ResultSuperseded`; test passes |
| WR-04 replay pacing | fixed | `NotifyReplayedWrite` uses record-send queue; paced-not-immediate test passes |
| WR-05 stream map hint | fixed | Hint clamped to eight; `TestSync_streamMapHintIndependentOfClaim` passes |
| WR-06 sync chunk range/allocation | fixed | `MaxSyncChunkBytes` clamp and startup rejection tests pass |
| IN-01…IN-06 | fixed/deferred as recorded | Current docs/code/tests match disposition; IN-03 metrics publication is shipped and now documented, with G-01 closed |

## Post-Phase Evolution

| Change | Phase | Effect on Phase 4 verification |
|---|---|---|
| Equal-version deterministic content tie-break | 5 | Supersedes universal equal-Ack wording; identical-content Ack remains |
| Snapshot load full rollback | 6 | Supersedes absent-key retention wording; replay/totality contract remains |
| Received-lead drift counting and metrics publication | 7 | Supersedes listing-drift exclusion; the multi-node document is now aligned and test-pinned |
| `unbound_listing` class and typed drift events | 7 | Strengthens listing trust and observability; tests pass |
| Shared claim-while-held port allocator | 8 | Removes prior test-harness pick-to-bind race; stand/RPC/smoke tests pass through it |
| Final docs and Darwin shared-port socket support | 9 | Current docs/tests and Darwin cross-build pass; `repl.go` remains retired |

## Human Verification Required

N/A — infrastructure/protocol phase with no user-facing visual or external-service UX. All acceptance behaviors have automated core, RPC, simulator, real-socket, stand or documentation-guard evidence. `behavior_unverified: 0`; no human decision is required.

## Gaps Summary

None. G-01 is closed on `fix/milestone-audit-gaps`: the multi-node document now matches the shipped metrics and listing-drift behavior, and `TestMultiNodeDocAsBuilt` prevents the stale phrases from returning.

The Phase-4 goal is achieved: complete-listing gating, empty-disk handling, stale-record honesty, immediate peer reconciliation, notification regression protection, duplicate-identity classification, pre-body version mismatch handling, replication totality and N=3 behavior are implemented and tested. The only local red-runner miss is the previously adjudicated Phase-3 R-01 powersave wall-clock class; every Phase-4 row and both mutation probes pass.

---

_Verified: 2026-11-29T11:26:41Z_
_Verifier: ZCode (gsd-verifier)_
