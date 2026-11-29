---
phase: 06-api-and-semantics
verified: 2026-11-29T13:06:02Z
status: passed
score: 79/79 must-haves verified
covered_files:
  - .github/workflows/ci.yml
  - .github/workflows/scheduled.yml
  - .gitignore
  - .golangci.yml
  - .goreleaser.yaml
  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
  - .planning/STATE.md
  - .planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T102835Z/summary.txt
  - .planning/phases/06-api-and-semantics/06-01-PLAN.md
  - .planning/phases/06-api-and-semantics/06-01-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-02-PLAN.md
  - .planning/phases/06-api-and-semantics/06-02-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-03-PLAN.md
  - .planning/phases/06-api-and-semantics/06-03-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-04-PLAN.md
  - .planning/phases/06-api-and-semantics/06-04-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-05-PLAN.md
  - .planning/phases/06-api-and-semantics/06-05-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-06-PLAN.md
  - .planning/phases/06-api-and-semantics/06-06-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-07-PLAN.md
  - .planning/phases/06-api-and-semantics/06-07-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-08-PLAN.md
  - .planning/phases/06-api-and-semantics/06-08-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-09-PLAN.md
  - .planning/phases/06-api-and-semantics/06-09-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-10-PLAN.md
  - .planning/phases/06-api-and-semantics/06-10-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-11-PLAN.md
  - .planning/phases/06-api-and-semantics/06-11-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-12-PLAN.md
  - .planning/phases/06-api-and-semantics/06-12-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-13-PLAN.md
  - .planning/phases/06-api-and-semantics/06-13-SUMMARY.md
  - .planning/phases/06-api-and-semantics/06-CONTEXT.md
  - .planning/phases/06-api-and-semantics/06-PATTERNS.md
  - .planning/phases/06-api-and-semantics/06-RESEARCH.md
  - .planning/phases/06-api-and-semantics/06-REVIEW-DISPOSITION.md
  - .planning/phases/06-api-and-semantics/06-REVIEW-FIX.md
  - .planning/phases/06-api-and-semantics/deferred-items.md
  - .planning/phases/09-documentation-and-release/09-UAT.md
  - .planning/v1.1-MILESTONE-AUDIT.md
  - AGENTS.md
  - CHANGELOG.md
  - Makefile
  - api/supkvapi/v1/doc.go
  - api/supkvapi/v1/schema_test.go
  - api/supkvapi/v1/supkvapi.pb.go
  - api/supkvapi/v1/supkvapi.proto
  - api/supkvapi/v1/supkvapi_grpc.pb.go
  - buf.gen.api.yaml
  - buf.yaml
  - cmd/sup-kv/api_docs_test.go
  - cmd/sup-kv/archive_test.go
  - cmd/sup-kv/deviations_test.go
  - cmd/sup-kv/examples_test.go
  - cmd/sup-kv/main.go
  - cmd/sup-kv/main_test.go
  - cmd/sup-kv/multi_node_docs_test.go
  - cmd/sup-kv/stack_audit_test.go
  - docs/04-MULTI-NODE.md
  - docs/API.md
  - docs/ARCHITECTURE.md
  - docs/EXAMPLES.md
  - docs/OPERATIONS.md
  - docs/SPEC-DEVIATIONS.md
  - docs/adr/0005-interface-closed-until-full-key-list.md
  - docs/setup/release-procedure.md
  - examples/client/README.md
  - examples/client/go.mod
  - examples/client/go.sum
  - examples/client/main.go
  - go.mod
  - internal/app/internal/simnet/simnet.go
  - internal/app/persist/codec.go
  - internal/app/persist/doc.go
  - internal/app/persist/engine.go
  - internal/app/persist/engine_replay_internal_test.go
  - internal/app/persist/engine_test.go
  - internal/app/persist/errors.go
  - internal/app/persist/facade.go
  - internal/app/persist/loader.go
  - internal/app/persist/loader_internal_test.go
  - internal/app/persist/scheduler.go
  - internal/app/persist/snapshot.go
  - internal/app/repl/bench_test.go
  - internal/app/repl/core.go
  - internal/app/repl/peertable_test.go
  - internal/app/repl/restart_test.go
  - internal/app/repl/retransmit_test.go
  - internal/app/repl/wait_internal_test.go
  - internal/app/storage/errors.go
  - internal/app/storage/store.go
  - internal/app/storage/store_test.go
  - internal/app/storage/view_test.go
  - internal/grpcapi/apiproto/supkvapi/v1/alias.go
  - internal/grpcapi/apiproto/supkvapi/v1/doc.go
  - internal/grpcapi/bench_test.go
  - internal/grpcapi/errors_internal_test.go
  - internal/grpcapi/errors_test.go
  - internal/grpcapi/gate.go
  - internal/grpcapi/gate_test.go
  - internal/grpcapi/limits.go
  - internal/grpcapi/limits_internal_test.go
  - internal/grpcapi/limits_test.go
  - internal/grpcapi/list.go
  - internal/grpcapi/list_internal_test.go
  - internal/grpcapi/red_gate_test.go
  - internal/grpcapi/rollback_test.go
  - internal/grpcapi/server.go
  - internal/grpcapi/server_test.go
  - internal/grpcapi/wait.go
  - internal/grpcapi/wait_integration_test.go
  - internal/grpcapi/wait_test.go
  - internal/grpcapi/watch.go
  - internal/grpcapi/watch_senderr_test.go
  - internal/grpcapi/watch_test.go
  - internal/persistfile/saveerror.go
  - internal/persistfile/snapshot.go
  - internal/persistfile/snapshot_class_internal_test.go
  - internal/port/dump.go
  - internal/stand/persist_test.go
  - internal/stand/stand.go
  - internal/stand/stand_buffers_test.go
  - internal/stand/stand_delete_test.go
  - internal/stand/stand_metrics_test.go
  - internal/stand/stand_red_test.go
  - internal/stand/stand_test.go
  - internal/udprepl/adapter.go
  - internal/udprepl/loop.go
  - internal/udprepl/mirror.go
  - internal/udprepl/repl_internal_test.go
  - internal/udprepl/repl_test.go
  - internal/udprepl/replproto/supkv/v1/supkv.proto
  - internal/udprepl/scenario_test.go
  - internal/udprepl/smoke_test.go
  - internal/udprepl/three_node_test.go
  - scripts/red-expectations.tsv
  - scripts/red-runner
covered_digest: "v4:sha256:82d565a4e66707fe5a5656f8b056ce1658e9895836a89591770db8445f694681"
behavior_unverified: 0
overrides_applied: 0
decision_coverage:
  honored: 7
  total: 7
  not_honored: []
re_verification:
  previous_status: passed
  previous_score: 79/79
  gaps_closed: []
  gaps_remaining: []
  regressions: []
coincidental_reliance_items:
  - truth: "make lint and make test (go tool golangci-lint run ./... and go test -race -cover ./...) are green at the final tree"
    reason: undeclared-precondition
    harden: "The green full-suite run depends on the simulator's random seed not drawing a scenario that trips the Phase-2-owned TestScenario_loss invariant (internal/app/repl/sim_scenario_test.go, unchanged since 49befcf). Fix or quarantine that simulator scenario under its Phase-2 owner so the suite gate is deterministic; phase-06 code does not control it."
---

# Phase 6: API and Semantics Verification Report

**Phase Goal:** The gRPC API tells the truth — `wait_for_replication` reports what actually happened, errors are total and path-free, Watch and health behave as documented, and the proto is public so consumers can build against it.
**Verified:** 2026-11-29T13:06:02Z (current tree `37f358c`, branch `master`, with the pre-close acknowledgment/disclosure working-tree changes)
**Status:** passed
**Re-verification:** Final pre-archive refresh. The previous report (2026-11-29T10:41:52Z, tree `ee9f2e4`) was `passed` with no `gaps:`. The current HEAD is `37f358c`; the working tree also carries the milestone-close acknowledgments/disclosure in `STATE.md`, the phase deferred-item ledgers, and `09-UAT.md`. Since `ee9f2e4`, three formerly covered inputs changed (`.planning/REQUIREMENTS.md` formatting, `docs/04-MULTI-NODE.md` as-built metrics/drift wording, and `docs/SPEC-DEVIATIONS.md` registry structure/links). New final evidence includes the v1.1 milestone audit, v1.1.2 release, active scheduled acceptance workflow, corrected persistence package documentation, and new registry/multi-node doc guards. The Phase 6 plans, summaries, context, research, API schema, API adapter, replication core, storage implementation, and client module are byte-unchanged. Every roadmap criterion and all 79 plan truths were re-checked against the current tree and final acceptance evidence.

## Final Pre-Archive Evidence

| Evidence | Current result | Verification |
| -------- | --------------- | ------------ |
| Milestone audit | `TECH DEBT`, no blockers; 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 flows | `.planning/v1.1-MILESTONE-AUDIT.md` read on the current tree; Phase 6 row records APIS-01…07 satisfied |
| Scheduled acceptance | run [`46259552727`](https://github.com/Djarvur/sup-kv/actions/runs/46259552727) completed successfully on `b7f06a2`; all seven jobs green | `gh run view` confirms chaos-seeds, bench-smoke, red-run, race-flake, nightly-stand, red-r01-x20 and deep-fuzz `success` |
| Hosted R-01 acceptance | 20,000 keys × 20 passed in 1,727 s | Recorded by the milestone audit and confirmed by the successful `red-r01-x20` job; the optional summary-step staleness is recorded tech debt, not a failed acceptance run |
| v1.1.2 release | release workflow [`46262169684`](https://github.com/Djarvur/sup-kv/actions/runs/46262169684) succeeded on `f13f95f`; exactly five assets | `gh release view v1.1.2` confirms non-draft/non-prerelease, two Linux archives, two SBOMs and checksums |
| Pre-close acknowledgments | every Phase 6 deferred-item row is `done`; `09-UAT.md` carries `audit_acknowledged` with `passed::scenarios=0` | Current uncommitted acknowledgment/disclosure files read without modification |
| Local final gates | lint, full race/coverage, build/vet, buf lint/format/breaking, client example and red-runner all green | Re-run first-hand on the final tree; local red-runner 7/7 with both mutants killed |

These milestone-level results corroborate the Phase 6 verdict; they do not replace the requirement-level evidence below.

## Goal Achievement

### Roadmap Success Criteria

| # | Criterion | Status | Evidence |
| - | --------- | ------ | -------- |
| 1 | `wait_for_replication` reports honestly: zero known peers returns `(false, 0, 0)`; an `Ack` from a node unknown at write time does not yield `true`; a displaced version answers within 20 ms instead of idling 500 ms | ✓ VERIFIED | `server.go:215,276` captures once immediately before the engine write; `wait.go:72-88` returns the honest zero/nil-seam answer and preserves the `total=0` release. `loop.go:99-124,313-447` scopes the tracker to `wants`; `core.go:2395-2444` seeds the captured intersection and emits `WaitSetEmpty`; `core.go:1527-1544` broadcasts without growing the promise. `TestNotify_supersededResult` proves same-call `ResultSuperseded` structurally; `TestWaitReplicated_supersededFast` keeps the CI-safe <250 ms real-socket bound. Fresh tests PASS. |
| 2 | Errors and lifecycle are total: missing snapshot → `NotFound`, no dump → `FailedPrecondition`, no server paths in any message; shutdown ends Watch streams with `Unavailable` and health never returns to `SERVING`; local changes are announced only after dump confirmation — all stated in the API docs | ✓ VERIFIED | `server.go:496-545` is the ordered total mapper, including `DataLoss` for incomplete snapshots and the constant `internal error` fallback; `persistfile/snapshot.go:48-75` classifies create failures. `watch.go:44-46,506-512` writes fresh `Unavailable` statuses; `gate.go:151-153` calls the standard one-way health shutdown; `scheduler.go:228-248` publishes only successful-dump watermarks after `confirmWaiters`. `docs/API.md` §§ Errors, Watch, Snapshots, Transport and health, Watch contract state the contract. Fresh mapper/path/Watch/health tests PASS. |
| 3 | Snapshot load is a full rollback: keys absent from the snapshot are deleted, the result broadcasts to peers, and the rewritten `TestEngine_snapshotCreateLoadRestore` proves the new behavior | ✓ VERIFIED | `snapshot.go:110-143` refuses partially readable snapshots before mutation; `:161-275` walks the sorted replay/rollback union, stamps fresh tombstones, skips already-tombstoned absent keys, and returns partial installed results on error. `server.go:359-378` notifies the returned list even when the final dump fails. Engine and RPC rollback tests PASS fresh. |
| 4 | `List` does not copy the world: pagination or streaming over the key→version view, with cost independent of value sizes | ✓ VERIFIED | `store.go:267-278` copies live key→version pairs only; `list.go:122-256` implements legacy keys-only and bounded records pages, with lookups only for page entries and no `Records()` call. `limits.go:95-126` derives the send ceiling from the serialized page budget. Legacy/paged cost, byte-budget, token, tombstone-race and worst-case-page tests PASS fresh. |
| 5 | The proto is public: proto and generated Go code live outside `internal/`; a Go client example builds in CI as a separate module; the last-read-value file pattern is documented as consumer-library territory | ✓ VERIFIED | `api/supkvapi/v1/{supkvapi.proto,supkvapi.pb.go,supkvapi_grpc.pb.go,doc.go,schema_test.go}` exist; the old tree holds only `alias.go`/`doc.go`. `examples/client` is the out-of-prefix module `example.com/sup-kv-client`, imports only the public package plus gRPC, and `make client-example` PASSes. CI runs the same target. `docs/API.md` and the example README name ADR 0007 / 14.7. |

### Observable Truths (plan must-haves)

**Basis:** all 13 PLAN frontmatters and all 13 SUMMARYs were re-read; their content is byte-unchanged since the prior pass. The 79 truths below were checked against current production code, public schema, docs, client module, final audit/release/scheduled evidence and tests. Fresh final `-race` runs passed for `api/supkvapi/v1` (1.018 s), `storage` (1.860 s), `persist` (2.499 s), `grpcapi` (8.475 s), `udprepl` (2.946 s), and `cmd/sup-kv` (23.867 s); the deterministic repl wait/discovery tests passed in 1.013 s. The full `make test` run passed with `app/repl` fresh at 24.556 s.

**Score:** 79/79 truths verified; 0 present-behavior-unverified.

| # | Plan | Truth | Status | Evidence |
| - | ---- | ----- | ------ | -------- |
| T-01.1 | 06-01 | Public proto/generated Go live at `api/supkvapi/v1`; `go build ./...` is green | ✓ VERIFIED | Public tree listed first-hand; old proto/generated files absent; build PASS. |
| T-01.2 | 06-01 | Legacy generated-package path compiles as a thin deprecated alias; frozen red tests need no byte change | ✓ VERIFIED | `alias.go` re-exports all generated identifiers; frozen hashes match; grpcapi/stand compile and run. |
| T-01.3 | 06-01 | Descriptor pins `supkvapi.v1`, seven RPCs, Watch server-streaming, existing Record fields | ✓ VERIFIED | `TestSchema_serviceDescriptor`, `TestSchema_recordFields`, `TestSchema_otherMessages` PASS fresh. |
| T-01.4 | 06-01 | List request/response page fields carry the pinned numbers | ✓ VERIFIED | `TestSchema_listPageFields` PASS; proto `page_size=2`, `page_token=3`, `next_page_token=2`, `records=3`. |
| T-01.5 | 06-01 | Buf lint/format/breaking pass with the one-file `FILE_SAME_GO_PACKAGE` waiver | ✓ VERIFIED | All three commands exit 0; `buf.yaml:38-45` scopes the waiver to the public proto only. |
| T-02.1 | 06-02 | Zero peers and nil wait seam report `(false,0,0)` immediately | ✓ VERIFIED | `wait.go:72-85`; `TestWait_zeroPeers`, `TestWait_trackerNilIsSingleNode` PASS. |
| T-02.2 | 06-02 | Total is captured immediately before the write; the same slice feeds notify and wait | ✓ VERIFIED | `server.go:209-241,273-294`; `TestWait_writeTimeSetPinned` asserts one capture and unchanged 2/2 report after the seam changes. |
| T-02.3 | 06-02 | Zero-peer path still calls the seam with total 0 | ✓ VERIFIED | `wait.go:77-84`; handler and adapter release tests PASS. |
| T-02.4 | 06-02 | Simulator Write/Delete/NotifyInstalled pass captured peers; replay notify passes nil | ✓ VERIFIED | `simnet.go:789,828,858`; `server.go:406-425`; build/vet compile every call site. |
| T-02.5 | 06-02 | One atomic peer-id mirror feeds `WritePeers`; `KnownPeers` remains metrics-only | ✓ VERIFIED | `core.go:3380-3388`; `mirror.go:34-56,212-238`; `main.go:633-637,727`. |
| T-03.1 | 06-03 | Example is a separate module requiring the root via `replace ../..` and builds only against the public package | ✓ VERIFIED (reviewed supersession) | Current module is `example.com/sup-kv-client`, deliberately outside the root prefix; this is WR-03's stronger compile-time internal-import proof than the plan's original in-prefix path. |
| T-03.2 | 06-03 | Example demonstrates Set-with-wait, Get, page-token loop and one bounded Watch event | ✓ VERIFIED | `examples/client/main.go:76-168`; generated client build PASS. |
| T-03.3 | 06-03 | `make client-example` builds, vets, tidies and proves no module diff | ✓ VERIFIED | Target exit 0 on current tree. |
| T-03.4 | 06-03 | CI has a dedicated client-example job running the same target | ✓ VERIFIED | `.github/workflows/ci.yml:138-151`. |
| T-03.5 | 06-03 | Root test/list graph excludes the nested module | ✓ VERIFIED | `go list ./...` contains zero `examples/client` packages. |
| T-03.6 | 06-03 | No last-read-value cache; README states consumer-library territory | ✓ VERIFIED | README lines 52-72; no cache/fallback implementation in `main.go`. |
| T-04.1 | 06-04 | Every sentinel/class maps to a pinned code; unknown errors become exact `Internal` / `internal error` | ✓ VERIFIED | `server.go:496-545`; 17-row `TestMapError_totalTable` PASS. |
| T-04.2 | 06-04 | Missing snapshot → `NotFound` / `snapshot not found`; no dump → `FailedPrecondition` | ✓ VERIFIED | Mapper rows and real-adapter tests PASS. `--dump-path` is mandatory, so “no dump configured” is realized as `ErrNoDump`. |
| T-04.3 | 06-04 | No RPC status message carries an absolute/configured path or backslash; detail is logged | ✓ VERIFIED | Constants/sentinels only; six-RPC path matrix and fallback log test PASS. Watch statuses are fixed constants. |
| T-04.4 | 06-04 | Pre-built status passes through; cancellation/deadline map correctly | ✓ VERIFIED | `server.go:530-539`; total-table rows PASS, including wrapped-sentinel handling. |
| T-04.5 | 06-04 | CreateSnapshot classifies ensure/read/save failures; ErrNoDump passes through | ✓ VERIFIED | `persistfile/snapshot.go:48-75`; ENOSPC/EACCES/no-dump class test PASS. |
| T-04.6 | 06-04 | Fallback logs one static message with snake_case detail, never detail in response | ✓ VERIFIED | `server.go:540-544`; log-capture test asserts exact response and logged path. |
| T-05.1 | 06-05 | `page_size` unset/0 keeps legacy all-live-keys, ascending, keys-only, no token | ✓ VERIFIED | `list.go:150-152`; 512-key single-call test PASS. |
| T-05.2 | 06-05 | Positive page size returns bounded aligned records and a token unless exhausted | ✓ VERIFIED | `list.go:188-223`; first-page and continuation tests PASS. |
| T-05.3 | 06-05 | Token requires positive size; bad size/token → constant `InvalidArgument` | ✓ VERIFIED (reviewed WR-01 supersession) | Current token domain is `persist.MaxDumpLineBytes`, not `storage.MaxKeyBytes`, so pre-upgrade longer keys remain walkable; `TestServer_listTokenAboveWriteCeiling` and `TestListPage_tokenAboveWriteCeiling` PASS. |
| T-05.4 | 06-05 | Empty token starts first; token is an opaque position; empty next token ends; not a snapshot | ✓ VERIFIED | Proto comments, `docs/API.md:120-132`, token round-trip and continuation tests. |
| T-05.5 | 06-05 | Page size clamps to 256; first entry guarantees progress; budget may stop early | ✓ VERIFIED | `list.go:161-173,198-223`; boundary and byte-budget tests PASS. |
| T-05.6 | 06-05 | Serialized budget counts key twice, version, value and record overhead | ✓ VERIFIED | `list.go:226-232`; maximum-key serialized-bound test PASS. |
| T-05.7 | 06-05 | `list.go` owns the four page/token constants; 06-07 consumes them | ✓ VERIFIED | `list.go:20-87`; `limits.go:37-45,95-105` aliases/consumes rather than redefines. |
| T-05.8 | 06-05 | `LiveVersions` is live-only, value-free and uses `Deleted`, not empty data | ✓ VERIFIED | `store.go:259-278`; property test PASS, including empty live value. |
| T-05.9 | 06-05 | No List path takes a whole-store record snapshot; legacy copies no values | ✓ VERIFIED | `list.go` has zero `.Records()` calls; legacy/paged cost tests PASS. |
| T-05.10 | 06-05 | Public proto comments document both modes, ordering, token, live view, budget and end signal | ✓ VERIFIED | `supkvapi.proto:99-126`; buf lint/format PASS. |
| T-06.1 | 06-06 | `OnChange` receives the just-incremented generation once per real install, never for no-op/rejection | ✓ VERIFIED | `store.go:449-468`; generation/tap tests PASS. |
| T-06.2 | 06-06 | `OnConfirmed` fires once per successful dump after `confirmWaiters`; watermark precedes `Records()` | ✓ VERIFIED | `scheduler.go:228-248`; failed-then-confirmed test PASS. |
| T-06.3 | 06-06 | Watch releases only after a covering dump; `Confirm(gen)` releases once | ✓ VERIFIED | `watch.go:281-312,392-415`; hub gate and held-dump tests PASS. |
| T-06.4 | 06-06 | Repeated/lower confirmation delivers nothing and never regresses the watermark | ✓ VERIFIED | Atomic-max `Confirm`; prefix drain removes released entries; hub gate test PASS. |
| T-06.5 | 06-06 | Production wires `OnChange→Ingest` and `OnConfirmed→Confirm`; held-dump test sees one event after release | ✓ VERIFIED | `main.go:432-448`; `TestWatch_unconfirmedNotAnnounced` PASS. |
| T-07.1 | 06-07 | Production gRPC server uses explicit keepalive and max recv/send sizes | ✓ VERIFIED | `limits.go:114-127`; `main.go:794-803`. |
| T-07.2 | 06-07 | MaxRecv follows effective value limit; MaxSend consumes page budget + envelope | ✓ VERIFIED | Current derived defaults: recv 187,472 (190,440 at 64,408), send 6 MiB + 125,008; `TestLimitsFor` PASS. |
| T-07.3 | 06-07 | Serialized-entry budget proves any page fits; legacy listing is key-count sized | ✓ VERIFIED | Worst-case page test PASS; `docs/API.md:101-109,134-140,295-296` states the legacy caveat. |
| T-07.4 | 06-07 | Over-ceiling request is transport `ResourceExhausted`, distinct from handler `InvalidArgument` | ✓ VERIFIED | `TestGRPC_maxRecv` and `TestGRPC_maxValueRoundTrip` PASS; stand F2c proves both layers. |
| T-07.5 | 06-07 | Worst-case max-key/max-value List page marshals within MaxSendBytes | ✓ VERIFIED | `TestGRPC_worstCasePageFitsSendLimit` PASS. |
| T-07.6 | 06-07 | `Server.Shutdown` uses standard one-way health shutdown; late backstop cannot restore SERVING | ✓ VERIFIED | `gate.go:143-153`; one-way and control tests PASS. |
| T-07.7 | 06-07 | Binary calls API shutdown before API cancel; no direct status set or Resume | ✓ VERIFIED | `main.go:849-879`; repository grep finds no `health.Resume`. |
| T-08.1 | 06-08 | Full rollback deletes absent live keys with fresh tombstones in the returned list | ✓ VERIFIED | `snapshot.go:161-246`; rewritten engine test PASS. |
| T-08.2 | 06-08 | Rollback broadcasts through SnapshotLoad, including failed final dump | ✓ VERIFIED | `server.go:359-378`; RPC normal/failed-dump subtests PASS. |
| T-08.3 | 06-08 | Already-tombstoned absent key is untouched: no version burn or redundant record | ✓ VERIFIED | `replayKeys` excludes tombstones; `rollbackKey`/engine `gone` assertion PASS. |
| T-08.4 | 06-08 | Extra live key makes restore non-no-op; equal state remains empty/no-dump | ✓ VERIFIED | `restoreChanges:259-275`; extra-live and no-op controls PASS. |
| T-08.5 | 06-08 | Replay/rollback is one sorted union; mid-pass error returns partial installed list | ✓ VERIFIED | `replayKeys:198-209`, `replaySnapshot:161-191`; replay tests PASS. |
| T-08.6 | 06-08 | Restore/replay docs state full rollback, not additive merge | ✓ VERIFIED | `snapshot.go:44-109,146-160,248-258`; `internal/app/persist/doc.go:59-76` now states whole-store replacement; `docs/API.md:250-281`. |
| T-09.1 | 06-09 | `docs/API.md` carries all phase-owned contract sections | ✓ VERIFIED | Current 607-line document includes Public proto, wait, List, Errors, Watch, Snapshots, Transport/health and consumer territory; Phase 9 later completed the surrounding reference. |
| T-09.2 | 06-09 | Wait docs state write-time set, zero-peer false, Superseded, caller bound and unknown-Ack exclusion | ✓ VERIFIED | `docs/API.md:52-92`; anchor test PASS. |
| T-09.3 | 06-09 | List docs state both modes, ordering, position token, 256 max, 6 MiB budget, live view and empty-token end | ✓ VERIFIED | `docs/API.md:94-140`; current WR-01 token-domain wording matches code. |
| T-09.4 | 06-09 | Error table names every mapper code/List message, logged detail and no server path | ✓ VERIFIED | `docs/API.md:142-196`, including `DataLoss`; total-table and doc tests PASS. |
| T-09.5 | 06-09 | Watch docs state after-dump, exactly once, deletions, order, asymmetry, Unavailable and resubscribe | ✓ VERIFIED | `docs/API.md:198-238,504-531`; equal-version content rule included. |
| T-09.6 | 06-09 | Snapshot docs state full rollback, fresh versions, no burn, broadcast and non-linearizability | ✓ VERIFIED | `docs/API.md:240-281`; partial-snapshot refusal is also documented. |
| T-09.7 | 06-09 | Transport docs state keepalive/ceilings/one-way health; consumer zone states ADR 0007 / 14.7 | ✓ VERIFIED | `docs/API.md:283-318`; numeric anchors match current limits. |
| T-09.8 | 06-09 | Doc-anchor test pins sections against deletion/heading drift | ✓ VERIFIED | `TestAPIDoc` and Phase-9 `TestAPIDocPerRPCSections` PASS fresh. |
| T-10.1 | 06-10 | No non-historical doc presents the legacy path as the generated API location; review history untouched | ✓ VERIFIED (later-phase supersession) | Phase 9's DOCS-08 inventory now intentionally names the alias package in `AGENTS.md` and `docs/ARCHITECTURE.md`; Architecture correctly calls it a legacy alias and directs new code to `api/supkvapi/v1`. No old proto/generated files or real importers remain. The AGENTS adjective “generated mirror” is a wording warning, not a second schema. |
| T-10.2 | 06-10 | Examples show paged List, legacy unset/0 mode and zero-peer false; executable doc test passes | ✓ VERIFIED | `docs/EXAMPLES.md:259-316`; `TestExamplesDoc` PASS fresh. |
| T-10.3 | 06-10 | Examples state SnapshotLoad full rollback and replicated deletions | ✓ VERIFIED | `docs/EXAMPLES.md:407-410`. |
| T-10.4 | 06-10 | Multi-node guide describes WritePeers and closes IN-05 | ✓ VERIFIED | `docs/04-MULTI-NODE.md:96-118`. |
| T-10.5 | 06-10 | S-PERS-12 is implemented with rollback links; API-proto links are public | ✓ VERIFIED (later-phase supersession) | Current registry has S-PERS-12 `implemented` with current code/test links. Phase 9 subsequently audited and flipped S-PERS-13 too, so the old “leave S-PERS-13 for Phase 9” state is intentionally historical. |
| T-10.6 | 06-10 | AGENTS lists public API/example and the third depguard rule; provenance/nolint rules remain | ✓ VERIFIED (later-phase supersession) | Current Layout names every `go list` package, including the alias, and `example.com/sup-kv-client`; deviation 1 names `sup-kv-public-api-no-internal`. Deviations 2-3 and the Go 1.27.4 policy remain substantively intact after Phase 9's as-built refresh. |
| T-11.1 | 06-11 | Tracker counts only captured peers; post-write Ack cannot increment/flip | ✓ VERIFIED | `loop.go:99-124,356-375,409-447`; tracker/stranger-Ack tests PASS. |
| T-11.2 | 06-11 | Captured-but-gone peer emits WaitSetEmpty; adapter reports false immediately | ✓ VERIFIED | `core.go:2416-2432`; real-socket `waitSetEmptyImmediate` PASS under 250 ms against a 2 s timeout. |
| T-11.3 | 06-11 | Discovery flush broadcasts/re-arms but never grows wait-set or ledger | ✓ VERIFIED | `core.go:1527-1544`; white-box and restart tests PASS. |
| T-11.4 | 06-11 | Displaced version resolves via same-call ResultSuperseded; real socket under 250 ms | ✓ VERIFIED | Deterministic Outbox test and real-adapter test PASS fresh. |
| T-11.5 | 06-11 | Zero-peer path releases tracker: one total=0 call and empty map | ✓ VERIFIED | Handler and adapter internal release tests PASS. |
| T-11.6 | 06-11 | Two-node real-adapter wait with post-write discovery returns true from captured peer alone | ✓ VERIFIED | `TestWait_integrationCapturedPeerOnly` PASS fresh (real UDP pair, not skipped). |
| T-12.1 | 06-12 | Startup load fires no Watch event; nil-tap wrapper is safe | ✓ VERIFIED | `loader.go:65-89`; startup-silence and nil-tap tests PASS. |
| T-12.2 | 06-12 | Dump-failed write is announced exactly once after a later successful dump | ✓ VERIFIED | `TestWatch_dumpFailedThenConfirmed`, `TestWatch_confirmedExactlyOnce` PASS. |
| T-12.3 | 06-12 | Deletions are events; live events follow version order; snapshot stays current memory | ✓ VERIFIED | Deletion/order and equal-version tie-break tests PASS; snapshot docs match. |
| T-12.4 | 06-12 | Shutdown ends every Watch stream with `Unavailable` / `watch hub is shutting down` | ✓ VERIFIED | `watch.go:44-46,502-512`; shutdown test PASS. |
| T-12.5 | 06-12 | Pending is bounded by watchIngress; overflow sheds/clears and resubscribe heals | ✓ VERIFIED | `watch.go:381-427`; pending-bound test PASS and resubscription snapshot is complete. |
| T-13.1 | 06-13 | Frozen red evidence hashes equal planning-time literals | ✓ VERIFIED | `519789bd…`, `573fed68…`, `add45b810…` reproduced exactly; runner/TSV unchanged since prior report. |
| T-13.2 | 06-13 | Full red-runner exits 0 with seven rows and mutation stage green | ✓ VERIFIED | Final local `bash scripts/red-runner` exited 0: 7/7 rows, 0 errors, four control seeds passed and both mutants killed. Checked-in same-tree evidence `20261129T102835Z/summary.txt` is also green; scheduled run `46259552727` confirms the hosted red-run job. The transient local evidence directory was removed after reading so this refresh modifies no other planning file. |
| T-13.3 | 06-13 | `make lint` and `make test` are green at final tree | ✓ VERIFIED (coincidental-reliance) | Both exit 0 on `37f358c` plus the acknowledgment working tree; full suite every package `ok`, `app/repl` fresh 24.556 s. See inherited simulator-seed advisory. |
| T-13.4 | 06-13 | `make buf-breaking` is green at final tree | ✓ VERIFIED | Exit 0 against `refs/remotes/origin/master`; buf lint/format also exit 0. |

**Final red-gate note.** The final local run is clean and the hosted scheduled acceptance is green. The earlier R-01 wall-clock miss is superseded by the final local 7/7 result and the authoritative hosted `red-r01-x20` job; no gate or expectation row was weakened.

### Deferred Items

No Phase-6 must-have gap is deferred. Current-tree observations outside the Phase 6 contract:

| Item | Owner | Evidence / note |
| ---- | ----- | --------------- |
| Phase 6 deferred-item ledger | Milestone close | All seven historical rows are now `done`, meaning reviewed and closed or accepted in `.planning/v1.1-MILESTONE-AUDIT.md`; `STATE.md` records each as “Reviewed at close”. No Phase 6 item remains open. |
| `TestScenario_loss` seed-dependent invariant (`internal/app/repl/sim_scenario_test.go`, unchanged since `49befcf`) | Phase 2 / Phase 8 | One ordinary full-suite green still depends on the drawn seed avoiding the invariant; carried as the T-13.3 coincidental-reliance advisory. Scheduled chaos acceptance (1,000 seeds, shuffled ×3) is green, but it does not change the ordinary suite's seed selection. |
| AGENTS calls the compatibility alias a “generated mirror” (`AGENTS.md:76-77`) | Phase 9 documentation | The directory contains only `alias.go`/`doc.go`; `docs/ARCHITECTURE.md:148-152` describes it correctly. Wording cleanup only; no generated schema or code remains there. |
| Bench-only `TestCore_keyCountCostFlat` ratio under full-suite load | Phase 8 | Not exercised by this verification; no Phase-6 gate depends on it. |

### Advisory (New Scope, Unevidenced)

None. No new-scope finding lacked deterministic evidence.

### Required Artifacts

| Artifact | Expected | Status | Details |
| -------- | -------- | ------ | ------- |
| `api/supkvapi/v1/supkvapi.proto` | Public seven-RPC schema with page fields | ✓ VERIFIED | Public `go_package`; descriptor and buf gates green. |
| `api/supkvapi/v1/{supkvapi.pb.go,supkvapi_grpc.pb.go}` | Generated public Go code | ✓ VERIFIED | Generated headers and public source path; no internal imports. |
| `api/supkvapi/v1/{doc.go,schema_test.go}` | Public contract and descriptor pin | ✓ VERIFIED | Four schema tests PASS fresh. |
| `internal/grpcapi/apiproto/supkvapi/v1/{alias.go,doc.go}` | Thin deprecated compatibility alias | ✓ VERIFIED | Only two files; all generated identifiers re-exported. |
| `internal/grpcapi/{wait.go,server.go}` | Write-time capture and honest report | ✓ VERIFIED | Capture/notify/wait path re-read; tests PASS. |
| `internal/grpcapi/{list.go,limits.go}` | Two-mode List and transport envelope | ✓ VERIFIED | No whole-store snapshot; current WR-01 bounds tested. |
| `internal/grpcapi/server.go` | Total path-free mapper | ✓ VERIFIED | Ordered table, constant fallback, logged detail. |
| `internal/grpcapi/{watch.go,gate.go}` | Durable Watch gate and one-way health | ✓ VERIFIED | Confirmation/overflow/shutdown tests PASS. |
| `internal/app/storage/store.go` | Generation tap and `LiveVersions` | ✓ VERIFIED | Single install convergence point; value-free live view. |
| `internal/app/persist/{scheduler.go,loader.go}` | Watermark publication and startup suppression | ✓ VERIFIED | Capture-before-Records, publish-after-waiters, nil-safe loading guard. |
| `internal/app/persist/snapshot.go` | Full rollback and partial-snapshot refusal | ✓ VERIFIED | Sorted union, fresh tombstones, clean-decode precondition. |
| `internal/app/repl/core.go` | Captured promise/no-growth flush | ✓ VERIFIED | Current logic and deterministic tests re-read. |
| `internal/udprepl/{loop.go,mirror.go}` | Captured tracker and atomic peer mirror | ✓ VERIFIED | Current split files replace the plan's old monolithic `repl.go` path. |
| `internal/persistfile/snapshot.go` | Classified snapshot create | ✓ VERIFIED | Ensure/read/save errors classified; ErrNoDump preserved. |
| `cmd/sup-kv/main.go` | Production taps, peers, limits and shutdown order | ✓ VERIFIED | All seams wired; API shutdown precedes API cancel. |
| `docs/API.md`, `cmd/sup-kv/api_docs_test.go` | API contract and drift guard | ✓ VERIFIED | Current 607-line reference; anchor and per-RPC order tests PASS. |
| `docs/{EXAMPLES.md,04-MULTI-NODE.md,SPEC-DEVIATIONS.md}`, `AGENTS.md` | Documentation ripple/as-built inventory | ✓ VERIFIED | Current semantics and public links present; later Phase-9 supersessions recorded. |
| `examples/client/{go.mod,go.sum,main.go,README.md}` | Out-of-prefix consumer module | ✓ VERIFIED | Build/vet/tidy PASS; no cache; consumer-zone docs. |
| `Makefile`, `.github/workflows/ci.yml` | Client example target/job | ✓ VERIFIED | Same target locally and in CI. |
| `buf.yaml`, `buf.gen.api.yaml`, `.golangci.yml` | Public module/codegen/boundary | ✓ VERIFIED | Narrow waiver and `sup-kv-public-api-no-internal`; gates green. |
| `scripts/red-runner`, `scripts/red-expectations.tsv` | Frozen acceptance gate | ✓ VERIFIED | Hashes exact; same-tree full runs green with mutants killed. |

`gsd_run query verify.artifacts` reports `total: 0` for these plans because their `must_haves.artifacts` entries are plain path strings rather than the object shape the heuristic expects. The artifact list was therefore checked directly above.

### Key Link Verification

The CLI's filename-oriented heuristic automatically verifies 9/44 links. The remaining links are same-package calls, generated-code relationships, build/config edges or semantic doc-to-code claims that name no target filename in source; all were checked manually. The plan's old `internal/udprepl/repl.go` source path has since been split into `loop.go`/`mirror.go`, which accounts for the one heuristic “pending” result.

| # | From | To | Via | Status | Details |
| - | ---- | -- | --- | ------ | ------- |
| L-01.1 | public proto | `buf.yaml` | second module rooted at `api` | ✓ WIRED | Buf lint/breaking PASS. |
| L-01.2 | public proto | generated `.pb.go` | pinned buf template, source-relative output | ✓ WIRED | Generated source headers match. |
| L-01.3 | alias package | public generated package | type/var aliases | ✓ WIRED | `alias.go` imports public package. |
| L-01.4 | `main.go` | public generated service | `RegisterSupKVServiceServer` | ✓ WIRED | Build PASS. |
| L-02.1 | `server.go` | `wait.go` | Set/Delete capture and wait | ✓ WIRED | Re-read first-hand. |
| L-02.2 | `server.go` | `udprepl/loop.go` | peer-carrying LocalNotify/tracker | ✓ WIRED | Method value wired in `main.go`. |
| L-02.3 | `server.go` / `simnet.go` | replay/live notification | nil replay peers; sorted simulator PeerIDs | ✓ WIRED | Call sites re-grepped. |
| L-02.4 | `core.go` | `mirror.go` | PeerIDs/PeerGeneration atomic publication | ✓ WIRED | Generation-gated pointer store. |
| L-03.1 | example `go.mod` | root `go.mod` | require + replace | ✓ WIRED | Read first-hand. |
| L-03.2 | example `main.go` | public generated client | `NewSupKVServiceClient` | ✓ WIRED | Client build PASS. |
| L-03.3 | Makefile | CI workflow | `run: make client-example` | ✓ WIRED | Dedicated job. |
| L-04.1 | `server.go` | `port/dump.go` | `FailureClassOf` mapper rows | ✓ WIRED | CLI heuristic verified. |
| L-04.2 | `server.go` | `persistfile/snapshot.go` | snapshot sentinels/fs rows | ✓ WIRED | CLI heuristic verified. |
| L-04.3 | `persistfile/snapshot.go` | `saveerror.go` | `classifySaveError` | ✓ WIRED | Ensure/read/save wrapped. |
| L-05.1 | `server.go` | `list.go` | List delegates after gate | ✓ WIRED | Current `List` body. |
| L-05.2 | `list.go` | persist facade | `Engine.LiveVersions` | ✓ WIRED | Cheap view. |
| L-05.3 | persist facade | storage store | `Store.LiveVersions` | ✓ WIRED | RLock, Deleted filter. |
| L-05.4 | `list.go` | `server.go` | `recordToProto` for page entries | ✓ WIRED | Values only for page. |
| L-05.5 | `list.go` | `limits.go` | budget + envelope → MaxSend | ✓ WIRED | Constants consumed. |
| L-05.6 | stand recovery test | `list.go` | follows NextPageToken | ✓ WIRED | Current stand poll. |
| L-06.1 | store tap | Watch hub | `OnChange→Ingest` | ✓ WIRED | `main.go:436`. |
| L-06.2 | scheduler | Watch hub | `OnConfirmed→Confirm` after waiters | ✓ WIRED | `scheduler.go:244-247`, `main.go:443`. |
| L-06.3 | Watch hub | Watch hub | pending prefix release | ✓ WIRED | `release()` current implementation. |
| L-07.1 | `limits.go` | storage constants | key ceiling/effective value limit | ✓ WIRED | Formula/test. |
| L-07.2 | `limits.go` | `list.go` | page budget/envelope | ✓ WIRED | No redefinition. |
| L-07.3 | `main.go` | `limits.go` | `grpc.NewServer(limits.ServerOptions()...)` | ✓ WIRED | Current listener. |
| L-07.4 | `main.go` | `gate.go` | API shutdown before API cancel | ✓ WIRED | Current shutdown order. |
| L-08.1 | snapshot engine | engine test | rewritten rollback test | ✓ WIRED | PASS fresh. |
| L-08.2 | snapshot engine | grpcapi rollback test | tombstones cross notify seam | ✓ WIRED | PASS fresh. |
| L-08.3 | snapshot engine | storage store | Delete absent live key | ✓ WIRED | ErrNotFound skip. |
| L-09.1 | API docs | public proto | import path/seven RPCs | ✓ WIRED | CLI heuristic verified. |
| L-09.2 | API docs | mapper | error rows/constants | ✓ WIRED | Manual row-by-row read. |
| L-09.3 | doc test | API docs | reads repo file | ✓ WIRED | CLI heuristic verified; PASS. |
| L-10.1 | deviation registry | public proto | API evidence links | ✓ WIRED | CLI heuristic verified. |
| L-10.2 | deviation registry | snapshot engine | S-PERS-12 implemented row | ✓ WIRED | CLI heuristic verified. |
| L-10.3 | multi-node guide | gate seam | WritePeers description | ✓ WIRED | CLI heuristic verified. |
| L-10.4 | AGENTS | example module | Layout entry | ✓ WIRED | CLI heuristic verified; stack audit PASS. |
| L-11.1 | adapter loop | adapter loop | tracker total/wants/member filter | ✓ WIRED | Current `loop.go`. |
| L-11.2 | repl core | repl core | captured wait-set/no-growth flush | ✓ WIRED | Deterministic tests. |
| L-11.3 | repl core | adapter loop | Superseded/WaitSetEmpty results | ✓ WIRED | `applyResults`. |
| L-12.1 | loader | store | nil-safe startup guard | ✓ WIRED | Current `Open`. |
| L-12.2 | Watch hub | Watch hub | Unavailable shutdown/bounded overflow | ✓ WIRED | Tests PASS. |
| L-13.1 | red-runner | expectation TSV | parses fixed seven rows | ✓ WIRED | CLI heuristic verified. |
| L-13.2 | pinned hashes | frozen tests | `git hash-object` literals | ✓ WIRED | Exact matches reproduced. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| -------- | ------------- | ------ | ------------------ | ------ |
| Get response | `rec` | engine/store under RLock | Yes | ✓ FLOWING |
| Set/Delete version/report | `ver`, `peers`, tracker | clock Tick, captured KnownPeerIDs, adapter tracker | Yes — real UDP tests | ✓ FLOWING |
| Legacy List | `keys` | `Engine.LiveVersions` | Yes — 512-key test | ✓ FLOWING |
| Paged List | `records` | `Engine.Lookup` for page entries only | Yes — values asserted | ✓ FLOWING |
| Watch snapshot | `snapshot` | `Engine.Records` on hub goroutine | Yes | ✓ FLOWING |
| Watch live events | `pending→events` | store generation → dump watermark | Yes — held-dump test | ✓ FLOWING |
| SnapshotLoad notify | `records` | Restore replay/rollback report | Yes — engine/RPC tests | ✓ FLOWING |
| Health | status | gate + standard health server | Yes — bufconn checks | ✓ FLOWING |
| Transport limits | `TransportLimits` | effective config + page/format constants | Yes — limits table | ✓ FLOWING |
| Client example | RPC responses | public generated client over gRPC | Yes — type-checked consumer build | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| -------- | ------- | ------ | ------ |
| Strict lint | `make lint` | config verify + full `golangci-lint run ./...` exit 0 | ✓ PASS |
| Full race/coverage suite | `make test` | exit 0; every package `ok`; app/repl fresh 24.556 s | ✓ PASS |
| Fresh schema/storage/persist | final `go test -race -count=1 -cover` run | all PASS (1.018 / 1.860 / 2.499 s) | ✓ PASS |
| Fresh API/UDP adapters | final `go test -race -count=1 -cover` run | all PASS (8.475 / 2.946 s) | ✓ PASS |
| Fresh binary/docs | final `go test -race -count=1 -cover ./cmd/sup-kv` | PASS 23.867 s | ✓ PASS |
| Deterministic wait invariants | named repl tests (`TestNotify_supersededResult`, discovery flush, suspend/flush, restart flush) | 4/4 PASS 1.013 s | ✓ PASS |
| Build/vet | `go build ./... && go vet ./...` | exit 0 | ✓ PASS |
| Proto gates | buf lint; buf format diff; make buf-breaking | all exit 0 | ✓ PASS |
| Client example | `make client-example` | build + vet + tidy no-diff exit 0 | ✓ PASS |
| Root graph exclusion | `go list ./...` | zero `examples/client` packages | ✓ PASS |
| Frozen content pin | three `git hash-object` values | exact planning-time literals | ✓ PASS |
| Final local red gate | `bash scripts/red-runner` | exit 0; 7/7 rows, 0 errors; four controls pass; both mutants killed | ✓ PASS |
| Scheduled acceptance | `gh run view 46259552727` | all seven jobs `success`, including red-run and red-r01-x20 | ✓ PASS |
| v1.1.2 release | `gh run view 46262169684`; `gh release view v1.1.2` | release workflow success; exactly five assets | ✓ PASS |
| Wait matrices | handler/adapter/core wait tests | all PASS fresh, including real UDP integration | ✓ PASS |
| Watch matrix | gate, failed-dump, shutdown, overflow, deletion/order, tie-break | all PASS fresh | ✓ PASS |
| Mapper/path matrix | total table + six-RPC path test + real adapter | all PASS fresh | ✓ PASS |
| List/transport matrix | boundaries, token, budget, cost, max recv/send, page fit | all PASS fresh | ✓ PASS |
| Rollback matrix | engine restore + RPC rollback/partial refusal | all PASS fresh | ✓ PASS |
| Doc/schema matrices | `TestAPIDoc`, `TestAPIDocPerRPCSections`, `TestExamplesDoc`, `TestSchema_*`, `TestSpecDeviationsStructure`, `TestMultiNodeDocAsBuilt` | all PASS fresh | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exists and no Phase-6 plan declares a probe script. The phase's executable acceptance runner is `scripts/red-runner`; the final local run passed 7/7 with the mutation stage green, and scheduled run `46259552727` independently passed the hosted red-run job. The transient local evidence directory was removed after inspection so this refresh leaves every other planning file untouched.

### Requirements Coverage

| Requirement | Source Plan(s) | Description | Status | Evidence |
| ----------- | -------------- | ----------- | ------ | -------- |
| APIS-01 | 02, 11, 09, 10, 13 | Honest `wait_for_replication` | ✓ SATISFIED | Capture-before-write, false/0/0, captured-set tracker, no-growth flush, same-call Superseded, zero-peer release and real-UDP integration all PASS. |
| APIS-02 | 01, 05, 09, 10, 13 | Paginated/streaming List with value-size-independent cost | ✓ SATISFIED | Dual mode over LiveVersions, page fields, token/budget/cost tests and public comments. |
| APIS-03 | 04, 09, 13 | Total path-free error mapping | ✓ SATISFIED | Ordered mapper, NotFound/FailedPrecondition, constant fallback, classified snapshot create and path matrix. |
| APIS-04 | 06, 12, 09, 13 | Honest Watch contract | ✓ SATISFIED | Generation/watermark gate, startup silence, exactly-once, deletion/order, bounded pending, Unavailable shutdown and docs. |
| APIS-05 | 07, 09, 13 | Deliberate gRPC settings and one-way health | ✓ SATISFIED | Effective-limit ceilings, keepalive, ResourceExhausted, worst-case page fit and shutdown ordering. |
| APIS-06 | 01, 03, 09, 10, 13 | Public proto/generated code and consumer example | ✓ SATISFIED | Public schema/code, alias-only legacy path, out-of-prefix client module built in CI, consumer-zone docs and depguard. |
| APIS-07 | 08, 09, 10, 13 | Snapshot load full rollback | ✓ SATISFIED | Sorted-union replay/rollback, fresh tombstones, no-burn skip, broadcast on failed dump, partial refusal and rewritten test. |

No ORPHANED requirements: `.planning/REQUIREMENTS.md` maps exactly APIS-01…07 to Phase 6, all marked complete, and every ID is declared by the plans.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
| --------- | ---------- | ------ | ------- | -------- | --------------- | ------- |
| `internal/grpcapi/red_gate_test.go` | APIS-01…07 regression | via runner | env gate by design | No | Behavioral | PASS |
| `internal/stand/stand_red_test.go` | APIS-01…07 regression | via runner | env gate by design | No | Real process/sockets | PASS (R-01 note) |
| `internal/grpcapi/wait_test.go`, `wait_integration_test.go` | APIS-01 | all | named platform-capability only | No | Value + real UDP behavior | PASS |
| `internal/udprepl/repl*_test.go` | APIS-01 | all | 0 | No | Tracker + real socket behavior | PASS |
| `internal/app/repl/{wait_internal_test.go,retransmit_test.go,peertable_test.go,restart_test.go}` | APIS-01 | all | 0 | No | Deterministic state-machine behavior | PASS |
| `internal/grpcapi/{server_test.go,list_internal_test.go,limits_test.go}` | APIS-02/05 | all | 0 | No | Exact values, sizes, codes | PASS |
| `internal/grpcapi/{errors_test.go,errors_internal_test.go}` | APIS-03 | all | 0 | No | Exact code/message + RPC matrix | PASS |
| `internal/grpcapi/watch*_test.go` | APIS-04 | all | 0 | No | Gate/order/shutdown behavior | PASS |
| `internal/grpcapi/rollback_test.go` | APIS-07 | all | 0 | No | Notify + store outcome | PASS |
| `internal/app/persist/{engine_test.go,loader_internal_test.go}` | APIS-04/07 | all | 0 | No | Behavioral | PASS |
| `api/supkvapi/v1/schema_test.go` | APIS-02/06 | 4 | 0 | No | Descriptor values | PASS |
| `cmd/sup-kv/{api_docs_test.go,examples_test.go,stack_audit_test.go,deviations_test.go,multi_node_docs_test.go,archive_test.go}` | APIS-01…07 / final docs-release guards | all | 0 on Linux | No | Anchors, executable docs, registry/citation and release-body checks | PASS |

**Disabled tests on requirements:** 0. The env-gated frozen tests are the designed mechanism and ran through the full runner. **Circular patterns:** 0 — expected values are literals, mathematical bounds or fixed committed corpus seeds, not output generated by the system under test. **Insufficient assertions:** 0 — critical tests assert exact codes/messages/counts or multi-step behavior.

### Prohibitions Adjudication

All 72 prohibition statements across the 13 plans were adjudicated. No source, wire, gate or frozen-evidence prohibition is violated. The old zero-legacy-path/Phase-9-pending forms in 06-09/06-10 are intentionally superseded by Phase 9's completed API reference and mandatory as-built package inventory; the current references identify the compatibility alias only and no old generated tree exists.

| Plan | Count | Resolution evidence |
| ---- | ----- | ------------------- |
| 06-01 | 6 | Frozen hashes exact; review history untouched; generated files absent from old tree; descriptor/buf/lint gates green. |
| 06-02 | 6 | No polling/timer in wait; one pre-write capture; sole tracker creation in NotifyLocalWrite; ServerOptions.KnownPeers absent; sorted mirror/simulator slices; build/vet green. |
| 06-03 | 5 | Nested module excluded; dependency boundary holds; no cache; public import only; CI invokes only the make target. |
| 06-04 | 5 | Mapper constants/sentinels only; adapter owns errno classes; path matrix green; context rows correct; lint green. |
| 06-05 | 7 | Legacy keys-only/no-token; zero Records calls; Deleted flag used; schema fields additive; token is a position; race test proves progress. |
| 06-06 | 6 | Watch releases only through Confirm; generation captured before Records; snapshot asymmetry documented; no health.Resume; bounded queue tested. |
| 06-07 | 5 | Limits use effective config; no Resume/second health machine; production/test transport options explicit; largest valid write round-trips; CI names/order preserved. |
| 06-08 | 5 | Already-tombstoned keys skipped; wire/dump formats unchanged; no extra handler wiring; frozen P-01 tests untouched; non-linearizability documented. |
| 06-09 | 5 | Current document is stronger after Phase 9: pending-section language is forbidden, consumer zone and caller bound remain, no internal import instructions, review history untouched. |
| 06-10 | 5 | Review history untouched; current registry reflects Phase 9's completed audit; no stale generated-code location claim; provenance/nolint rules intact; alias-only references are explicit. |
| 06-11 | 6 | No polling/timer; write-time total only; sole tracker site; flush adds no wait-set/ledger; no 20 ms race bound; signature call sites compile. |
| 06-12 | 6 | Nil tap becomes no-op; shutdown status non-nil Unavailable; pending bounded; snapshot asymmetry retained; no Resume; single Ingest/Confirm wiring. |
| 06-13 | 5 | Frozen files/TSV/literals exact; full runner and mutation stage evidenced; lint/test green; evidence directories preserved. |

### Decision Coverage

All seven trackable CONTEXT decisions (D-01…D-07) are honored. `check.decision-coverage-verify` reports `total: 7`, `honored: 7`, `not_honored: []`.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| ---- | ---- | ------- | -------- | ------ |
| — | — | No TBD/FIXME/XXX/TODO/HACK/PLACEHOLDER debt markers in Phase-6 production/docs/client files | — | None |
| — | — | No placeholder implementations or hardcoded empty API responses; every response/store/report is data-derived | — | None |
| — | — | Every `//nolint` names its linter and carries a written reason; `make lint` PASS | — | None |
| `AGENTS.md` | 76-77 | Calls `internal/grpcapi/apiproto/supkvapi/v1` a “generated mirror”; it is an alias-only compatibility package | ⚠️ Warning | Documentation wording only; Architecture describes it correctly and no old generated files exist. |
| `internal/grpcapi/red_gate_test.go`, `internal/stand/stand_red_test.go` | import blocks | Legacy alias import | ℹ️ Info | Intentional: frozen files are byte-pinned and compile through the alias. |

### Human Verification Required

N/A — infrastructure/backend phase with no user-facing elements. Every acceptance criterion, including wait resolution, durability-gated Watch, one-way health, startup suppression, rollback broadcast and partial-snapshot refusal, is exercised programmatically. There are 0 behavior-unverified truths and no harvested human-check/backstop items.

### Gaps Summary

No Phase-6 gaps. All seven APIS requirements are satisfied, all five roadmap success criteria hold, and all 79 plan must-have truths verify on `37f358c` plus the milestone-close acknowledgment/disclosure working tree.

- **Honest wait:** one pre-write capture, honest zero-peer/nil-seam answer, captured-set tracker, no-growth discovery flush, same-call Superseded and real-UDP integration.
- **Total errors/lifecycle:** ordered path-free mapper, classified snapshot failures, durable Watch gate, Unavailable stream shutdown and one-way health.
- **Full rollback:** sorted-union replay plus rollback tombstones, no-burn skips, failed-dump broadcast and clean-decode refusal.
- **List cost:** live key→version view, dual modes, serialized page budget and no whole-store record snapshot.
- **Public proto:** public schema/generated code, alias-only legacy path, out-of-prefix client module built in CI and consumer-zone documentation.

This final pre-archive regeneration's delta over the previous report is the v1.1 milestone audit, v1.1.2 release, active scheduled acceptance, corrected persistence package documentation, registry/multi-node/operator reference repairs, new documentation/release guards, and the milestone-close acknowledgments/disclosure. The Phase 6 implementation and phase artifacts are unchanged; the three formerly covered inputs that moved are requirements formatting and the multi-node/registry documentation. All standing gates, fresh Phase-6 package tests, the local red-runner and mutation stage, scheduled acceptance, and the v1.1.2 release workflow pass. Every Phase-6 deferred item is acknowledged `done`; no Phase-6 gap remains. The only live advisories are the inherited simulator-seed reliance and the AGENTS alias wording; neither changes the Phase-6 verdict.

---

_Verified: 2026-11-29T13:06:02Z_
_Verifier: gsd-verifier_
