---
phase: 04-protocol
verified: 2026-11-29T13:00:30Z
status: passed
score: 66/70 must-haves verified
covered_files:
  - .github/workflows/scheduled.yml
  - .goreleaser.yaml
  - .planning/STATE.md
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
  - .planning/phases/04-protocol/deferred-items.md
  - .planning/phases/09-documentation-and-release/09-UAT.md
  - .planning/v1.1-MILESTONE-AUDIT.md
  - CHANGELOG.md
  - Makefile
  - SECURITY.md
  - cmd/sup-kv/archive_test.go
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
  - docs/setup/release-procedure.md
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
covered_digest: "v4:sha256:29e079ab2ac1dcc457a1c809e2d603fe176b6ec149836df7551dbec7a2a13f0c"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 66/70
  gaps_closed:
    - "G-01 remains closed: the multi-node document's published-counter and listing-drift statements are pinned by TestMultiNodeDocAsBuilt."
  gaps_remaining: []
  regressions: []
  note: "Final pre-archive refresh on master at 37f358c, two commits after v1.1.2. The runtime tree is byte-identical to release f13f95f; only milestone-audit planning files differ. The active Scheduled workflow and manual run 46259552727 passed all seven jobs, including red-r01-x20. Release workflow 46262169684 succeeded and v1.1.2 exposes the expected five assets. Current uncommitted changes include pre-close acknowledgments/disclosure and concurrent phase-report refreshes; this run touched only 04-VERIFICATION.md."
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
    evidence: "Phase 7 counts one positive received-lead warning per DataSync part maximum. core.go:1830-1833 increments DriftWarnings and TestMergeStats_listingAndStaleExcluded expects 1. docs/04-MULTI-NODE.md states the shipped behavior and TestMultiNodeDocAsBuilt rejects the stale phrase."
  - truth: "04-13 T1: the two P-01 expectation rows stay red."
    addressed_in: "Phase 5 (PERSIST-01)"
    evidence: "Both P-01 rows are green after the Phase-5 value-limit fix. The Phase-4 commit flipped only the two R-03 rows; the later P-01 flips are accepted evolution, not a Phase-4 regression."
---

# Phase 4: Protocol Verification Report

**Phase Goal:** The replication protocol implements the Spec's reconciliation semantics — a joining or restarting node's interface stays closed until it has the complete picture, and every peer interaction has defined, tested behavior.

**Verified:** 2026-11-29T13:00:30Z
**Tree:** HEAD `37f358ceca66b15b23977972d9adbcb0cf46385a` on `master`; release tag `v1.1.2` points at `f13f95f`; `git describe` reports `v1.1.2-2-g37f358c-dirty` because pre-close planning acknowledgments are uncommitted.
**Status:** `passed`
**Score:** 66/70 plan truths verified; 4 superseded by accepted later-phase decisions; 0 present-but-behavior-unverified.
**Prohibitions:** 28/29 verified; 1 superseded; 0 failed.
**Requirements:** PROTO-01 through PROTO-09 satisfied. No Phase-4 gap remains.

## Final Tree and Acceptance Context

This is the final pre-archive refresh. All 13 current PLAN/SUMMARY pairs, REQUIREMENTS.md, CONTEXT.md, RESEARCH.md, review/disposition records, deferred items and the actual protocol/simulator/stand tree were rechecked. The phase plans and summaries are unchanged since the gap-closure verification; the final changes are milestone/release evidence and pre-close acknowledgments.

- `git diff f13f95f..HEAD -- cmd internal api docs Makefile go.mod go.sum scripts .github` is empty: the runtime and operator documentation at HEAD are byte-identical to the v1.1.2 release tree.
- HEAD adds only `.planning/v1.1-MILESTONE-AUDIT.md` and a Phase-8 validation note after the release.
- `.planning/v1.1-MILESTONE-AUDIT.md` records 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 E2E flows satisfied. Its Phase-4 row explicitly cites `04-VERIFICATION.md passed` and the corrected multi-node document guard.
- The `Scheduled` workflow is active on master. Manual run [46259552727](https://github.com/Djarvur/sup-kv/actions/runs/46259552727) completed all seven jobs successfully: chaos-seeds, red-run, race-flake, bench-smoke, red-r01-x20, deep-fuzz and nightly-stand. The hosted R-01 20/20 acceptance is green, so the earlier local powersave wall-clock sensitivity is no longer an open acceptance item.
- Release workflow [46262169684](https://github.com/Djarvur/sup-kv/actions/runs/46262169684) succeeded. The v1.1.2 release is published, non-draft, non-prerelease, with exactly five assets: two Linux archives, two SPDX-2.3 SBOMs and checksums.
- G-01 remains closed: `docs/04-MULTI-NODE.md` names the four published replication counters and `supkv_clock_drift_warnings_total`, states the once-per-offending-part `MergeStats.DriftWarnings` behavior with `Conflicts` staying zero, and `TestMultiNodeDocAsBuilt` rejects both stale phrases.

The current uncommitted changes include pre-close planning acknowledgments/disclosure (`.planning/STATE.md`, phase deferred-item ledgers and `09-UAT.md`) and concurrent phase-verification refreshes. This refresh modified no source file and no planning file other than this report.

## Goal Achievement

### Plan-Level Must-Have Audit

| Plan | Truths | Verified | Superseded | Failed | Current evidence |
|---|---:|---:|---:|---:|---|
| 04-01 | 7 | 7 | 0 | 0 | Real codec header round-trip; partial-listing core/mirror tests; bounded retained keys; pre-body version verdict; `bad_sync_header`; wire-budget proof |
| 04-02 | 5 | 5 | 0 | 0 | Gate-first Get/List/Watch; listed-key Get/create-if-absent tests; post-open atomic-mirror race test |
| 04-03 | 6 | 6 | 0 | 0 | Per-part Observe tests; Store/Engine count and generation tests; full-module compile |
| 04-04 | 5 | 5 | 0 | 0 | Empty-vs-data selection; range/usage tests; two-empty-node stand proof; harness derivation table |
| 04-05 | 6 | 5 | 1 | 0 | Identity-only egress; stale/equal/newer/absent outcomes; real-adapter `acked:false`; equal-content refinement deferred |
| 04-06 | 5 | 4 | 1 | 0 | Dump-failed and closed-write notify tests; Restore report; paced SnapshotLoad replay; full-rollback semantics deferred |
| 04-07 | 4 | 4 | 0 | 0 | Three real adapters on one shared port; repeated passes; loud capability probe and documented unicast limitation |
| 04-08 | 8 | 8 | 0 | 0 | First-Hello listing plus discovery flush; repeat/restart/return cases; bounded identity-keyed FIFOs; generation-fresh shared build; rotation and simulator bounds |
| 04-09 | 4 | 4 | 0 | 0 | Notification regression guard; alternating-run config error; bounded 8-entry seen-run ring |
| 04-10 | 5 | 5 | 0 | 0 | N=3 simulator convergence/heal; joiner partial-listing window; F14 replacement; 14.9 anchor; determinism |
| 04-11 | 5 | 4 | 1 | 0 | Residual fixtures compile; multi-class WARN limiter; full race suite; frozen files unchanged; listing-drift exclusion superseded |
| 04-12 | 5 | 5 | 0 | 0 | Required multi-node sections, topology, bounds, residuals and handoffs; OPERATIONS entries; five deviation rows; corrected as-built text pinned by `TestMultiNodeDocAsBuilt` |
| 04-13 | 5 | 4 | 1 | 0 | R-03 rows green; frozen tests pass; hosted red-run and R-01 acceptance green; CR-01/CR-02 ledger closed; full gate executed. P-01-stays-red wording superseded |
| **Total** | **70** | **66** | **4** | **0** | **0 behavior-unverified** |

### Must-Have Exceptions and Resolutions

| ID | Original literal wording | Current disposition | Evidence |
|---|---|---|---|
| 04-05.T4 | Every equal-version DataReplication is Acked with no reply | Superseded by ADR 0012 | Identical content Acks; differing content follows deterministic `(version, content)` winner and corresponding wire answer |
| 04-06.T5 | Snapshot-absent keys keep their state | Superseded by APIS-07 / ADR 0001 | Snapshot load is full rollback; absent live keys become fresh tombstones and replicate |
| 04-11.T2 | Listing drift is excluded from MergeStats | Superseded by OBSV-05 | One positive received-lead warning per offending DataSync part; corrected document and passing guard |
| 04-13.T1 | P-01 expectation rows stay red | Superseded by PERSIST-01 | Both P-01 rows are green after the Phase-5 fix |

These are accepted later-phase decisions, not overrides and not current gaps.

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
| 04-12 | 2 | 2 verified | ADR elaboration and artifact accuracy; `TestMultiNodeDocAsBuilt` pins corrected as-built statements |
| 04-13 | 2 | 2 verified | Original flip diff and frozen tests; hosted red-run/mutation acceptance green |
| **Total** | **29** | **28 verified, 1 superseded, 0 failed** | |

## G-01 Closure Verification

**Status:** Closed and regression-guarded.

- `docs/04-MULTI-NODE.md:125-134` names `supkv_replication_listings_dropped_total`, `supkv_replication_sync_streams_dropped_total`, `supkv_replication_listed_keys_evicted_total` and `supkv_replication_notifications_regressed_total`, matching the exporter and wiring.
- `docs/04-MULTI-NODE.md:229-236` states that an offending listing part increments `MergeStats.DriftWarnings` once, emits the rate-limited `Clock drift` WARN, keeps `MergeStats.Conflicts` at zero, and publishes `supkv_clock_drift_warnings_total`.
- `cmd/sup-kv/multi_node_docs_test.go#TestMultiNodeDocAsBuilt` passes. It requires every corrected anchor and rejects both stale phrases.
- `TestSpecDeviationsNoUnclosedRows`, `TestSpecDeviationsLinksResolve` and `TestSpecDeviationsStructure` pass; the link walk resolves 736 citations across 167 rows.

## Required Artifacts and Key Links

The automated `verify artifacts` query reports 28/29 declared paths present. The only missing path is `internal/udprepl/repl.go`, retired by the Phase-7 split; its behavior is present in `adapter.go`, `codec.go`, `loop.go`, `mirror.go` and `socket.go`.

| Artifact group | Current location | Status |
|---|---|---|
| DataSync v2 schema/generated code | `internal/udprepl/replproto/supkv/v1/supkv.proto`, `supkv.pb.go` | PASS |
| Port header/version verdict | `internal/port/repl.go` | PASS |
| Completeness/retention/listing/stale/notify core | `internal/app/repl/core.go` | PASS |
| Retained-key/stream-bound tests | `listedkeys_internal_test.go`, `syncstream_internal_test.go` | PASS |
| Adapter mirror/codec/loop/socket | `internal/udprepl/{mirror,codec,loop,socket}.go` | PASS, relocated |
| Gate/RPC listed-key semantics | `internal/grpcapi/{gate,server,watch,list}.go` | PASS |
| Store/engine Observe/count/generation | `internal/app/storage/store.go`, `internal/app/persist/facade.go` | PASS |
| Restore/replay report | `internal/app/persist/snapshot.go` | PASS, relocated |
| Startup parameter/selection | `internal/config/*`, `cmd/sup-kv/main.go` | PASS |
| Stand empty-gate derivation | `internal/stand/stand.go`, `stand_form_test.go` | PASS |
| Real-socket N=3 proof | `internal/udprepl/three_node_test.go` | PASS |
| Simulator N=3/completeness/F14 | `internal/app/repl/sim_scenario_test.go`, `internal/app/internal/simnet/simnet.go` | PASS |
| Multi-node/operator/deviation docs | `docs/04-MULTI-NODE.md`, `docs/OPERATIONS.md`, `docs/SPEC-DEVIATIONS.md`, `docs/API.md` | PASS |
| Red gate/critical ledger | `scripts/red-expectations.tsv`, `scripts/red-runner`, `.planning/phases/03-transport/03-REVIEW-DISPOSITION.md` | PASS |

The literal `verify key-links` query reports 2/30 because plan `via:` strings are prose and core↔adapter links cross depguard boundaries at method level. Manual tracing confirms 30/30 wired: listing accessors→atomic mirror; decode verdict→core discard; header mapping both ways; `SyncArrived`/`ListedKey`→gate/RPC; per-part `Observe`→store clock; engine/simulator delegations; first-Hello→shared listing queue; generation-checked build; stale branch→identity-only egress; real tracker `acked:false`; SnapshotLoad→paced replay; 14.9→N=3 scenario; TSV/ledger→frozen tests/fix commits.

## Data-Flow Trace

| Artifact | Data | Source → consumer | Produces real data | Status |
|---|---|---|---|---|
| Listed-key RPC answers | `ListedKey(key)` | Bound DataSync entries → core union → atomic mirror → gRPC Get/Set | Yes; partial/full and tombstone tests | PASS |
| Gate/health readiness | `SyncArrived()` | Complete `(node,run,sync_id)` round → mirror → `RunGate` → health | Yes; frozen R-03 and simulator joiner tests | PASS |
| Stale-record answer | `egressKey` | `applyRemote` identity enqueue → drain-time `Lookup` → unicast | Yes; stale and identity-only tests | PASS |
| Dump-failed/replay notify | stamped record/version | Engine result → gRPC notify seam → core tracking/paced send | Yes; totality and replay tests | PASS |
| Listing build cache | chunk slice + generation | `Store.Versions` → shared build → FIFO drain | Yes; shared-build and mutation-rebuild tests | PASS |

No static, disconnected or hollow-prop path was found.

## Behavioral Spot-Checks

All commands below were run first-hand on the final tree.

| Behavior | Command | Result | Status |
|---|---|---|---|
| Core, simulator, codec, mirror and N=3 | `go test -race -count=1 ./internal/app/repl/ ./internal/udprepl/ ./internal/app/internal/simnet/ -run '<Phase-4 families>'` | PASS; repl 33.875 s, udprepl 2.818 s, simnet 1.022 s | PASS |
| RPC, stand, persistence, store, config, red rows and doc guards | `SUPKV_RED_TESTS=1 go test -race -count=1 ./internal/grpcapi/ ./internal/stand/ ./internal/persistfile/ ./internal/app/persist/ ./internal/app/storage/ ./cmd/sup-kv/ -run '<Phase-4 families>'` | PASS; all six packages | PASS |
| Listing drift behavior | `TestMergeStats_listingAndStaleExcluded` | PASS; `DriftWarnings=1`, `Conflicts=0` | PASS |
| Corrected multi-node document | `TestMultiNodeDocAsBuilt` | PASS; anchors present, stale phrases absent | PASS |
| Registry guards | `TestSpecDeviationsNoUnclosedRows`, `#LinksResolve`, `#Structure` | PASS; 736 citations/167 rows | PASS |
| Full race suite | `make test` | PASS; 19 packages, repl 55.654 s, 93.2% coverage | PASS |
| Hosted scheduled acceptance | Run `46259552727` | All seven jobs success, including red-run and red-r01-x20 | PASS |
| Release workflow | Run `46262169684` | Release job success | PASS |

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
| Decision coverage | `check.decision-coverage-verify` | 0 | 9/9 honored |
| Frozen files | `git diff --exit-code d9042cb -- internal/stand/stand_red_test.go internal/grpcapi/red_gate_test.go` | 0 | byte-identical |
| Runtime/release identity | `git diff --exit-code f13f95f..HEAD -- cmd internal api docs Makefile go.mod go.sum scripts .github` | 0 | HEAD runtime matches v1.1.2 |

## Scheduled Acceptance and Release Evidence

### Scheduled acceptance

- Workflow: `.github/workflows/scheduled.yml`, state `active` on master.
- Run: [46259552727](https://github.com/Djarvur/sup-kv/actions/runs/46259552727), head `b7f06a2`, completed success.
- Jobs: chaos-seeds, red-run, race-flake, bench-smoke, red-r01-x20, deep-fuzz and nightly-stand all completed success.
- This is the authoritative hosted evidence for the R-01 20/20 acceptance and the full red-run/mutation contract. The earlier local powersave miss is not used as acceptance evidence and is not an open Phase-4 gap.

### v1.1.2 release

- Tag: `v1.1.2` at `f13f95f`; published 2026-11-29T12:27:42Z; non-draft, non-prerelease.
- Release workflow: [46262169684](https://github.com/Djarvur/sup-kv/actions/runs/46262169684), completed success.
- Assets: `checksums.txt`, Linux x86_64 archive + SBOM, Linux arm64 archive + SBOM — exactly five.
- `CHANGELOG.md` 1.1.2 explicitly records the corrected multi-node reference, published counters, listing-drift behavior, active scheduled workflow and refreshed phase verifications.
- HEAD differs from the release only by milestone-audit planning files; no runtime or operator-documentation drift exists.

## Requirements Coverage

All nine requirement IDs are declared in plan frontmatter and mapped to Phase 4 in REQUIREMENTS.md. No orphaned Phase-4 requirement was found.

| Requirement | Source plans | Description | Status | Evidence |
|---|---|---|---|---|
| PROTO-01 | 04-01, 04-02, 04-03, 04-10, 04-13 | Interface closed until complete listing; F14/HLC semantics | SATISFIED | Frozen R-03 gate/F14; simulator joiner/F14; per-part Observe; listed-key RPC tests |
| PROTO-02 | 04-03, 04-04, 04-13 | Empty-disk node waits longer; two empty nodes exchange lists | SATISFIED | Selection/range/stand tests |
| PROTO-03 | 04-05, 04-11, 04-13 | Stale record answered, not Acked | SATISFIED | Stale/no-Ack test; real-adapter `acked:false`; ADR 0012 refinement |
| PROTO-04 | 04-08, 04-11, 04-13 | New/returning peer gets immediate sync | SATISFIED | First-Hello/restart/listing-cache tests; hosted acceptance |
| PROTO-05 | 04-09, 04-13 | Local notifications never regress | SATISFIED | Notify guard tests |
| PROTO-06 | 04-09, 04-13 | Alternating run IDs are a named config error | SATISFIED | Peer alternation/ring tests |
| PROTO-07 | 04-01, 04-11, 04-13 | Proto version checked before body decode | SATISFIED | Negative table and WARN limiter tests |
| PROTO-08 | 04-06, 04-13 | Every local change replicates, including failed dumps and snapshot loads | SATISFIED | Totality and paced replay tests |
| PROTO-09 | 04-07, 04-10, 04-12, 04-13 | N≥3 behavior documented and tested | SATISFIED | Real-socket/simulator N=3; API/multi-node docs; `TestMultiNodeDocAsBuilt` |

## Test Quality and Anti-Patterns

| Test area | Linked requirements | Active | Skipped | Circular | Assertion level | Verdict |
|---|---|---|---|---|---|---|
| `internal/app/repl/*_test.go` | PROTO-01,03,04,05,06,09 | Yes | 0 requirement tests disabled | None | Value + behavioral | PASS |
| `internal/udprepl/*_test.go` | PROTO-01,07,09 | Yes | Capability-probe skips only, loud and not taken here | None | Wire bytes + real-socket convergence | PASS |
| `internal/grpcapi/*_test.go` | PROTO-01,03,08 | Yes | Frozen red test env-gated and exercised | None | Status + value + real-adapter behavior | PASS |
| `internal/stand/*_test.go` | PROTO-01,02 | Yes | Red tests env-gated and exercised; unrelated root-mode skip only | None | Process/socket lifecycle behavior | PASS |
| Store/persist/cmd tests | PROTO-01,02,08,09 | Yes | Platform/root capability skips only | None | Value + behavioral + doc anchors | PASS |

**Disabled tests on requirements:** 0. **Circular patterns detected:** 0. **Insufficient assertions:** 0.

No `TBD`, `FIXME`, `XXX`, `TODO`, `HACK`, `PLACEHOLDER`, "coming soon" or "not yet implemented" marker was found in the covered implementation/evidence files. The retired `internal/udprepl/repl.go` path is informational only; all behavior is verified at its split replacement paths.

## Decision Coverage and Review Fixes

All 9 trackable CONTEXT.md decisions are honored: `{honored: 9, total: 9, not_honored: []}`.

| Finding | Disposition | Current proof |
|---|---|---|
| CR-01 listed-key binding | fixed | `listingBound` requires live `(node_id, run_id)`; unbound/forged tests pass; retained sets expire |
| CR-02 identity-only egress | fixed | `queuedUnicast{id}` only; drain-time `Lookup`; retention and identity tests pass |
| WR-01 listing caps/broadcast/re-arm | fixed | Broadcast reserved/drains first; chunk cap covers every destination; refused first-seen listing re-armed |
| WR-02 restart retained keys | fixed | `TestRestart_retainsListedKeysUntilReplacement` passes |
| WR-03 superseded notification | fixed | Strictly older notification emits `ResultSuperseded` |
| WR-04 replay pacing | fixed | `NotifyReplayedWrite` uses the paced record-send queue |
| WR-05 stream map hint | fixed | Hint clamped to eight; allocation-independence test passes |
| WR-06 sync chunk range/allocation | fixed | `MaxSyncChunkBytes` clamp and startup rejection tests pass |
| IN-01…IN-06 | fixed/deferred as recorded | Current docs/code/tests match disposition; G-01 is closed |

## Pre-Close Acknowledgments and Disclosure

The final working tree carries explicit close acknowledgments rather than hidden open gaps:

- `.planning/phases/04-protocol/deferred-items.md` marks the load-sensitive `TestExamplesDoc` flake, inherited `freeUDPPort` pick-then-bind race and `TestCore_keyCountCostFlat` wall-clock ratio flake as `acknowledged`; the startup-gate transient-answer race remains `resolved`.
- `.planning/STATE.md` records these Phase-4 items as reviewed at milestone close on 2026-11-29.
- `.planning/phases/09-documentation-and-release/09-UAT.md` records `audit_acknowledged` with `gap_snapshot: "passed::scenarios=0"`.
- `SECURITY.md` retains the private vulnerability-reporting and coordinated-disclosure channel.
- The milestone audit labels remaining items as explicit tech debt/manual boundaries, not blockers; Phase 4 has no such boundary.

These acknowledgments are disclosed here for archive completeness. They do not change the `passed` verdict.

## Human Verification Required

N/A — infrastructure/protocol phase with no user-facing visual or external-service UX. All acceptance behaviors have automated core, RPC, simulator, real-socket, stand, documentation-guard or hosted scheduled-acceptance evidence. `behavior_unverified: 0`; no human decision is required.

## Gaps Summary

None. G-01 is closed and regression-guarded. The Phase-4 goal is achieved on the v1.1.2 runtime tree, the active scheduled workflow has green hosted acceptance, the release workflow succeeded, and the pre-close acknowledgments/disclosure are explicit.

---

_Verified: 2026-11-29T13:00:30Z_
_Verifier: ZCode (gsd-verifier)_
