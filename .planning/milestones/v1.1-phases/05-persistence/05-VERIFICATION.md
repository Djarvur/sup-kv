---
phase: 05-persistence
verified: 2026-11-29T12:55:32.015Z
status: passed
score: 64/64 must-haves verified
covered_files:
  - .github/workflows/scheduled.yml
  - .golangci.yml
  - .goreleaser.yaml
  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
  - .planning/STATE.md
  - .planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T112220Z/summary.txt
  - .planning/phases/05-persistence/05-01-PLAN.md
  - .planning/phases/05-persistence/05-01-SUMMARY.md
  - .planning/phases/05-persistence/05-02-PLAN.md
  - .planning/phases/05-persistence/05-02-SUMMARY.md
  - .planning/phases/05-persistence/05-03-PLAN.md
  - .planning/phases/05-persistence/05-03-SUMMARY.md
  - .planning/phases/05-persistence/05-04-PLAN.md
  - .planning/phases/05-persistence/05-04-SUMMARY.md
  - .planning/phases/05-persistence/05-05-PLAN.md
  - .planning/phases/05-persistence/05-05-SUMMARY.md
  - .planning/phases/05-persistence/05-06-PLAN.md
  - .planning/phases/05-persistence/05-06-SUMMARY.md
  - .planning/phases/05-persistence/05-07-PLAN.md
  - .planning/phases/05-persistence/05-07-SUMMARY.md
  - .planning/phases/05-persistence/05-08-PLAN.md
  - .planning/phases/05-persistence/05-08-SUMMARY.md
  - .planning/phases/05-persistence/05-09-PLAN.md
  - .planning/phases/05-persistence/05-09-SUMMARY.md
  - .planning/phases/05-persistence/05-10-PLAN.md
  - .planning/phases/05-persistence/05-10-SUMMARY.md
  - .planning/phases/05-persistence/05-11-PLAN.md
  - .planning/phases/05-persistence/05-11-SUMMARY.md
  - .planning/phases/05-persistence/05-12-PLAN.md
  - .planning/phases/05-persistence/05-12-SUMMARY.md
  - .planning/phases/05-persistence/05-CONTEXT.md
  - .planning/phases/05-persistence/05-RESEARCH.md
  - .planning/phases/05-persistence/05-REVIEW-DISPOSITION.md
  - .planning/phases/05-persistence/05-REVIEW-FIX.md
  - .planning/phases/05-persistence/05-REVIEW.md
  - .planning/phases/05-persistence/05-VALIDATION.md
  - .planning/phases/05-persistence/COVERAGE.md
  - .planning/phases/05-persistence/deferred-items.md
  - .planning/phases/09-documentation-and-release/09-UAT.md
  - .planning/v1.1-MILESTONE-AUDIT.md
  - CHANGELOG.md
  - Makefile
  - cmd/sup-kv/api_docs_test.go
  - cmd/sup-kv/architecture_test.go
  - cmd/sup-kv/archive_test.go
  - cmd/sup-kv/broadcast_probe_test.go
  - cmd/sup-kv/catalog_internal_test.go
  - cmd/sup-kv/ci_docs_test.go
  - cmd/sup-kv/configuration_test.go
  - cmd/sup-kv/deployment_test.go
  - cmd/sup-kv/deviations_test.go
  - cmd/sup-kv/examples_test.go
  - cmd/sup-kv/main.go
  - cmd/sup-kv/main_test.go
  - cmd/sup-kv/metrics_catalog_test.go
  - cmd/sup-kv/multi_node_docs_test.go
  - cmd/sup-kv/operations_test.go
  - cmd/sup-kv/performance_test.go
  - cmd/sup-kv/proven_test.go
  - cmd/sup-kv/readme_test.go
  - cmd/sup-kv/run_internal_test.go
  - cmd/sup-kv/security_docs_test.go
  - cmd/sup-kv/shutdown_internal_test.go
  - cmd/sup-kv/simulator_docs_test.go
  - cmd/sup-kv/stack_audit_test.go
  - docs/FORMATS.md
  - docs/OPERATIONS.md
  - docs/SPEC-DEVIATIONS.md
  - docs/adr/0012-equal-version-tiebreak.md
  - docs/setup/release-procedure.md
  - go.mod
  - go.sum
  - internal/app/internal/simnet/simnet.go
  - internal/app/persist/backoff_test.go
  - internal/app/persist/bench_test.go
  - internal/app/persist/codec.go
  - internal/app/persist/codec_test.go
  - internal/app/persist/confirm.go
  - internal/app/persist/doc.go
  - internal/app/persist/encode_stream_internal_test.go
  - internal/app/persist/engine.go
  - internal/app/persist/engine_blocking_test.go
  - internal/app/persist/engine_replay_internal_test.go
  - internal/app/persist/engine_test.go
  - internal/app/persist/errors.go
  - internal/app/persist/facade.go
  - internal/app/persist/flush.go
  - internal/app/persist/formats_doc_test.go
  - internal/app/persist/fuzz_dump_test.go
  - internal/app/persist/load_stats_internal_test.go
  - internal/app/persist/load_stats_test.go
  - internal/app/persist/loader.go
  - internal/app/persist/loader_internal_test.go
  - internal/app/persist/scheduler.go
  - internal/app/persist/snapshot.go
  - internal/app/persist/timeout_internal_test.go
  - internal/app/persist/timeout_test.go
  - internal/app/repl/bench_test.go
  - internal/app/repl/core.go
  - internal/app/repl/retransmit_test.go
  - internal/app/repl/sim_dump_test.go
  - internal/app/storage/doc.go
  - internal/app/storage/errors.go
  - internal/app/storage/merge_test.go
  - internal/app/storage/prop_small_space_test.go
  - internal/app/storage/store.go
  - internal/app/storage/store_test.go
  - internal/app/storage/view_test.go
  - internal/config/config.go
  - internal/config/config_test.go
  - internal/config/usage.go
  - internal/config/usage_test.go
  - internal/config/validate.go
  - internal/config/validate_test.go
  - internal/grpcapi/limits.go
  - internal/grpcapi/server.go
  - internal/grpcapi/server_test.go
  - internal/metrics/metrics.go
  - internal/metrics/metrics_definitions_test.go
  - internal/metrics/metrics_test.go
  - internal/metrics/rss_linux.go
  - internal/metrics/rss_linux_internal_test.go
  - internal/metrics/rss_other.go
  - internal/persistfile/dumpfile.go
  - internal/persistfile/dumpfile_internal_test.go
  - internal/persistfile/dumpfile_test.go
  - internal/persistfile/fsops.go
  - internal/persistfile/fsops_test.go
  - internal/persistfile/load_outcome_test.go
  - internal/persistfile/open_seed_test.go
  - internal/persistfile/red_value_limit_test.go
  - internal/persistfile/saveerror.go
  - internal/persistfile/saveerror_test.go
  - internal/persistfile/snapshot.go
  - internal/persistfile/snapshot_class_internal_test.go
  - internal/persistfile/snapshot_test.go
  - internal/persistfile/sweep_test.go
  - internal/port/dump.go
  - internal/stand/kill_and_reap_test.go
  - internal/stand/perf_test.go
  - internal/stand/persist_test.go
  - internal/stand/stand.go
  - internal/stand/stand_buffers_test.go
  - internal/stand/stand_delete_test.go
  - internal/stand/stand_form_test.go
  - internal/stand/stand_metrics_test.go
  - internal/stand/stand_nondarwin_test.go
  - internal/stand/stand_red_test.go
  - internal/stand/stand_test.go
  - internal/udprepl/decode_negative_test.go
  - scripts/red-expectations.tsv
  - scripts/red-runner
covered_digest: "v4:sha256:b855cfa10f69280f38d54f0f42ce6ee5544eca9377f65addb79c0d930ee24c25"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 64/64
  gaps_closed:
    - "The v1.1.2 audit patch corrected the two prior documentation advisories: persist/doc.go now describes full-rollback Restore, and OPERATIONS.md now describes explicit monotone failure-class counters."
    - "Hosted scheduled acceptance run 46259552727 completed all seven jobs successfully, including red-run 7/7 with both mutants killed and red-r01-x20 20/20; the former local R-01 environmental deferral is closed."
    - "All six Phase-5 deferred-items rows are marked done at milestone close, and the milestone audit records no Phase-5 blocker."
  gaps_remaining: []
  regressions: []
deferred: []
advisory:
  - finding: "internal/app/persist/confirm.go still says the engine stays dirty after a timeout."
    category: other
    reason: "The clarified capture invariant leaves dirty false while the covering dump is in flight. Code, plan and summary agree; only this source comment remains stale. It does not affect behavior or any must-have."
    evidence_status: "current source, clarified plan and passing overlay probe"
behavior_unverified_items: []
coincidental_reliance_items: []
human_verification: []
---

# Phase 5: Persistence Verification Report

**Phase Goal:** The dump path is honest about its limits and failures — one enforced value limit, visible load outcomes, generation integrity, bounded memory and blocking — so "a confirmed write is on disk" is a tested guarantee rather than a convention.

**Verified:** 2026-11-29T12:55:32.015Z
**Tree:** `37f358ceca66b15b23977972d9adbcb0cf46385a` (`master`, v1.1.2 milestone-audit close), with the current pre-close acknowledgment/disclosure edits included.
**Status:** passed
**Re-verification:** Yes — final pre-archive refresh after the milestone audit, v1.1.2 release, hosted scheduled acceptance and pre-close acknowledgments. Only this report was modified.

## Re-verification Basis

The current phase plans, summaries, CONTEXT and RESEARCH are byte-identical to the versions fully read during the milestone-audit verification, except for the already-reviewed T-08.1 clarification and the current `deferred-items.md` close-out column. The actual tree and acceptance records were rechecked:

- v1.1.2 corrected the two previous documentation advisories: `persist/doc.go` now describes full-rollback `Restore`, and `docs/OPERATIONS.md` now describes each dump-failure class as an explicit monotone counter.
- Scheduled acceptance run [`46259552727`](https://github.com/Djarvur/sup-kv/actions/runs/46259552727) on `b7f06a2` completed all seven jobs successfully: chaos-seeds, red-run, race-flake, bench-smoke, red-r01-x20, deep-fuzz and nightly-stand. The milestone audit records red-run 7/7 with both mutants killed and R-01 ×20 passing in 1 727 s.
- Release workflow [`46262169684`](https://github.com/Djarvur/sup-kv/actions/runs/46262169684) on `f13f95f` succeeded. The milestone audit records the five v1.1.2 assets, verified checksums, exact archive contents and binary identity.
- `.planning/v1.1-MILESTONE-AUDIT.md` reports 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 flows passing, with no critical blocker. All six Phase-5 deferred-items rows are now marked `done`.
- The latest local red-runner evidence (`20261129T112220Z`) still shows only the host-sensitive R-01 row failing; both P-01 rows pass. Hosted scheduled acceptance is authoritative and green, so no Phase-5 deferral remains.

No source file was modified by this verification. The temporary `/tmp` overlay probe remained read-only with respect to the repository.

## Goal Achievement

### Roadmap Success Criteria

| # | Criterion | Status | Evidence |
|---|----------|--------|----------|
| 1 | One enforced value limit; exact-limit restart at accepted values; invalid value exits 2; 61 440 defined once | ✓ VERIFIED | `storage.ValueMaxBytes` is the only production `61440` literal (`store.go:21`). `Config.ValueLimit` feeds pre-store decode; `Store.ValueMaxBytes` feeds encode/restore. Frozen P-01 engine/process tests and the 8-byte restart test pass. CLI tests prove 0/-1 exit 2, 64 000/64 408 serve and 64 409 exits 2. |
| 2 | Visible load outcomes; evidence preserved; census and per-record isolation | ✓ VERIFIED | `persistfile.Load` implements Prompt/Main/Backup/Unusable, collision-safe `.corrupt-<UTC>[-N]` preservation and `.prev` rotation survival. `codec.go` carries `record_count`, bounded line reads and four-class stats. Unit and seven real-process stand scenarios pass. |
| 3 | Dirty after backup/empty start; failures log and back off; skips accounted | ✓ VERIFIED | `startLoadDirty` covers every non-Main outcome; snapshots decode back. Retry ladder is 100 ms doubling to 5 s, one callback/ERROR per failed attempt, explicit class counters. Health stays SERVING in the EACCES stand test. Value-limit skips are counted, logged, metricized and retained through two rotations. |
| 4 | Bounded memory/blocking; temp hygiene; parent sync; portable fsync | ✓ VERIFIED | One `Records()` copy streams through `SaveStream`/`EncodeTo`; max-single-write and byte-identity tests pass. Write/flush/snapshot/restore deadlines and bounded shutdown pass. Marker-only age-bounded sweep, parent sync and directory-only ENOTSUP/EINVAL tolerance are tested; no `fsync_darwin.go` exists. |
| 5 | Five-role engine; injected time; simulator dump↔replication; recorded deterministic tie-break | ✓ VERIFIED | Loader/facade/scheduler/confirmer/snapshot files own the five roles. Only `normalized()` defaults reference wall time. Simulator confirmation/failure/skip/tie-break scenarios pass. Store and wire implement ADR 0012's `(version, content)` law. |

All five roadmap criteria, all twelve requirement acceptance clauses and all 64 plan truths hold.

### Observable Truths (Plan Must-Haves)

**Score:** 64/64 truths verified; 0 present-behavior-unverified.

| # | Plan | Truth | Status | Evidence |
|---|------|-------|--------|----------|
| T-01.1 | 05-01 | 61 440 exists once; store default, pre-store decode and encoder derive through shared helpers | ✓ VERIFIED | `store.go:21,142-163`; `loader.go:48-59`; `scheduler.go:228-236`; production literal scan found only `store.go:21`. |
| T-01.2 | 05-01 | Exact configured limit survives restart at 64 000 and 8; limit+1 rejected | ✓ VERIFIED | Frozen P-01 tests pass unedited; `TestEngine_exactValueLimitRestart` proves 8 bytes and rejects 9. |
| T-01.3 | 05-01 | 0/negative exit 2; 64 400/64 408 start; 64 409 exits 2 | ✓ VERIFIED | CLI tests pass for 0/-1, 64 000, 64 408, 64 409 and 65 500; validation remains in `internal/config/validate.go`. |
| T-01.4 | 05-01 | Both frozen P-01 tests pass unedited | ✓ VERIFIED | Direct gated runs pass; diff from phase base `4f81fd7` is empty for both frozen files. |
| T-02.1 | 05-02 | Header `record_count`; fewer lines faults; missing field uses legacy path | ✓ VERIFIED | `codec.go:101-104,292-344`; `TestCodec_headerCensus` passes. |
| T-02.2 | 05-02 | One syntax-corrupt line loses only that record; no decoder poison | ✓ VERIFIED | Per-line `json.Unmarshal`; no `json.NewDecoder`; `TestCodec_corruptLineIsolated` passes. |
| T-02.3 | 05-02 | Four discard counters stay separate with `Total()` | ✓ VERIFIED | `DecodeStats`/`add`; exact-class table passes. |
| T-02.4 | 05-02 | Format-bound line limit; shrunken config classifies; impossible line faults generation | ✓ VERIFIED | `MaxDumpLineBytes`, bounded reader, overlong/shrunk-limit tests pass. |
| T-02.5 | 05-02 | 1 024-byte quote/control key plus 61 440-byte value round-trips | ✓ VERIFIED | `TestCodec_escapedMaxKeyRoundTrip` passes. |
| T-02.6 | 05-02 | Mid-line v1.1 tear faults; legacy line-boundary limitation documented | ✓ VERIFIED | Torn-tail/census tests and `docs/FORMATS.md` legacy policy pass. |
| T-03.1 | 05-03 | Join order `(version, content)` with remove-wins then `bytes.Compare` | ✓ VERIFIED | `store.go:418-447`; branch/property tests pass. |
| T-03.2 | 05-03 | Wire rule: identical Acks; incoming win Acks; stored win replies once with no Ack | ✓ VERIFIED | `core.go:1636-1703`; three wire outcomes pass. |
| T-03.3 | 05-03 | `ApplyRemote` dirties from `MergeChanged.changed` | ✓ VERIFIED | `facade.go:40-50`; dirty/no-op tests pass. |
| T-03.4 | 05-03 | Explicit same-version datagram, same-seed replay and cross-node convergence | ✓ VERIFIED | Wire same-seed and `TestScenario_tiebreakConverges` pass. |
| T-03.5 | 05-03 | ADR 0012 records deviation, consequence and non-changes | ✓ VERIFIED | Complete ADR read. |
| T-04.1 | 05-04 | One `Records()` copy plus `SaveStream(fill)`; five durability steps unchanged | ✓ VERIFIED | Scheduler/fsops order and rotation-chain tests pass. |
| T-04.2 | 05-04 | `EncodeTo` byte-identical; no write above one format line | ✓ VERIFIED | Both streaming structural tests pass. |
| T-04.3 | 05-04 | Fill error removes temp; failure matrix keeps hygiene | ✓ VERIFIED | Fill-error and five-step failure rows pass. |
| T-04.4 | 05-04 | Port carries `Load(now, parse) LoadResult` with outcome/generation/failures | ✓ VERIFIED | Port, adapter and doubles compile; load tables pass. |
| T-04.5 | 05-04 | Memory model measured: B/op, peak live, one-copy/writer-pause residual | ✓ VERIFIED | Final smoke: 5 147 571 B/op/dump-bytes, 10 501 928 peak-live-B, p50/p99 55.79 ms; OPERATIONS documents residual. |
| T-05.1 | 05-05 | Four outcomes; accepted `.prev` names main failure; evidence never deleted | ✓ VERIFIED | Adapter outcome table and seven stand load scenarios pass. |
| T-05.2 | 05-05 | Failed regular generation preserved collision-safely; non-regular not renamed | ✓ VERIFIED | Preservation/collision/non-regular tests pass. |
| T-05.3 | 05-05 | First save after Backup leaves `.prev` byte-identical | ✓ VERIFIED | Before/after byte comparison passes. |
| T-05.4 | 05-05 | Every temp uses `.tmp~`, outside snapshot charset | ✓ VERIFIED | Temp pattern and snapshot-name validation agree. |
| T-05.5 | 05-05 | Sweep removes only old regular marked temps and protects data names | ✓ VERIFIED | Age/both-dir/protection/error tests pass. |
| T-05.6 | 05-05 | New directory parent-synced; existing directory adds no step | ✓ VERIFIED | New/existing order tests pass. |
| T-05.7 | 05-05 | Directory fsync tolerance only; file fsync strict; classed save errors | ✓ VERIFIED | Tolerance/classification/`errors.Is` tests pass. |
| T-06.1 | 05-06 | `Open` stores `LoadStats`; return shape kept; `New` reports zero | ✓ VERIFIED | Loader/accessor mapping and zero tests pass. |
| T-06.2 | 05-06 | Prompt/Backup/Unusable dirty; Main clean; immediate snapshot decodes back | ✓ VERIFIED | Five-case dirty/snapshot test and rotation-survival proof pass. |
| T-06.3 | 05-06 | Every `markDirty` nudges; one nudge per path | ✓ VERIFIED | Nudge and redundant-dirty tests pass. |
| T-06.4 | 05-06 | Shrunk-limit skips counted/logged/metricized and retained through two rotations | ✓ VERIFIED | Engine evidence-window and process shrunk-limit tests pass. |
| T-06.5 | 05-06 | One Backup WARN, one Unusable ERROR, no WARN/ERROR for Prompt/Main; sweep logs | ✓ VERIFIED | Exact process message-count assertions pass. |
| T-06.6 | 05-06 | Load/discard families render every label at zero and loaded values | ✓ VERIFIED | Metrics zero/by-effect and binary scrape guards pass. |
| T-07.1 | 05-07 | No persist wall clock except two `normalized()` defaults | ✓ VERIFIED | Production scan finds only `engine.go:77,80`. |
| T-07.2 | 05-07 | Scheduler arms/replaces channels from `Config.After` | ✓ VERIFIED | Channel-held loop and injected-clock tests pass. |
| T-07.3 | 05-07 | Retry ladder 100 ms→5 s; pending suppresses other timers; success resets | ✓ VERIFIED | Exact virtual-instant ladder/reset test passes. |
| T-07.4 | 05-07 | One failure callback per attempt with cause/class; class counters | ✓ VERIFIED | Callback/class/monotone-other tests pass. |
| T-07.5 | 05-07 | Persistent failure keeps SERVING; EACCES test logs, bounds rate and recovers | ✓ VERIFIED | Uncached non-root process test passes. |
| T-07.6 | 05-07 | Simulator covers dump→confirm→notify, failure, skip, replay and tie-break | ✓ VERIFIED | Both simulator scenarios pass uncached under race. |
| T-08.1 | 05-08 | Timeout returns `ErrUnconfirmed`; record stays installed/unconfirmed; capture clears dirty because dump is in flight | ✓ VERIFIED | Capture/timeout code, existing deadline tests and read-only overlay probe agree. |
| T-08.2 | 05-08 | Single-claim resolution; capture never owns; timeout removes waiter | ✓ VERIFIED | Timeout/late-success/waiter-removal tests pass. |
| T-08.3 | 05-08 | `Flush` delegates to `FlushTimeout(0)`; send/reply bounded; Snapshot/Restore semantics preserved | ✓ VERIFIED | Flush/snapshot/restore timeout tests pass. |
| T-08.4 | 05-08 | Shutdown flush and engine wait bounded; WARN instead of hang | ✓ VERIFIED | All three `TestAwaitEngineStop` branches pass. |
| T-08.5 | 05-08 | Timed-out Set/Delete still notify; `ErrUnconfirmed` maps to Unavailable | ✓ VERIFIED | Both RPC tests pass. |
| T-08.6 | 05-08 | Frozen blocking test keeps 200 ms/1 s windows | ✓ VERIFIED | Constants unchanged; test passes. |
| T-09.1 | 05-09 | Five internal role files; engine is composition/public API | ✓ VERIFIED | All five role files present. |
| T-09.2 | 05-09 | Exported Engine method set/signatures unchanged by split | ✓ VERIFIED | Pure-move history and current consumers build/test. |
| T-09.3 | 05-09 | Confirmer owns state and shares one stats holder | ✓ VERIFIED | `confirmer` and `New` wiring verified. |
| T-09.4 | 05-09 | Scheduler owns ladder/channels/stats; loader/facade thin | ✓ VERIFIED | Role ownership and race suite verified. |
| T-09.5 | 05-09 | Pure move: suite/lint/darwin green; no new interface/export | ✓ VERIFIED | Current gates pass; no persist interface. |
| T-10.1 | 05-10 | OPERATIONS states one limit, exit-2 rule and 64 408 arithmetic | ✓ VERIFIED | Limits section and anchors pass. |
| T-10.2 | 05-10 | Monitoring lists four families and zero-label rule | ✓ VERIFIED | Family cross-check passes. |
| T-10.3 | 05-10 | Lifecycle documents ladder, SERVING, Unavailable and bounded shutdown | ✓ VERIFIED | Anchors pass. |
| T-10.4 | 05-10 | Load outcomes document evidence, preserve hazard and marker-only sweep | ✓ VERIFIED | Anchors pass. |
| T-10.5 | 05-10 | Memory model states one copy + one line + 64 KiB and residual pause | ✓ VERIFIED | Section and benchmark agree. |
| T-10.6 | 05-10 | Anchor guard covers sections; trust model remains first | ✓ VERIFIED | Both operations guards pass. |
| T-11.1 | 05-11 | Exactly eight named registry rows changed at plan commit | ✓ VERIFIED | Historical diff scoped to eight; later audit edits separate. |
| T-11.2 | 05-11 | No other row changed at plan commit; preamble names ADR 0012 | ✓ VERIFIED | Historical diff/current preamble verified. |
| T-11.3 | 05-11 | Changed rows cite current code/test/ADR | ✓ VERIFIED | All eight links resolve; registry guard passes. |
| T-11.4 | 05-11 | Registry status vocabulary stays closed | ✓ VERIFIED | Structural/no-unclosed/link guards pass. |
| T-12.1 | 05-12 | Both P-01 rows green; other five green; frozen files unchanged | ✓ VERIFIED | 0 red/7 green; direct P-01 runs pass; frozen diff empty. |
| T-12.2 | 05-12 | Full red gate 7/7 with both mutants killed | ✓ VERIFIED | Hosted scheduled red-run job succeeded; milestone audit records 7/7 and both mutants killed. R-01 ×20 also passed. |
| T-12.3 | 05-12 | Lint, race suite, darwin build/vet and bench smoke green | ✓ VERIFIED | All four final gates passed. |
| T-12.4 | 05-12 | No test/bound/runner weakened; only TSV flip at plan commit | ✓ VERIFIED | Historical diff and current frozen-file checks pass. |

### Required Artifacts

The CLI artifact check passes 51/52 declared paths. The sole path mismatch remains the documented lint-driven rename `encode_stream_test.go` → `encode_stream_internal_test.go`; both required tests exist and pass.

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/app/storage/store.go` | Single limit, helpers, equality, merge law | ✓ VERIFIED | Current symbols present. |
| `internal/app/persist/codec.go` | Configured codec, streaming, census, classes, format bound | ✓ VERIFIED | Includes Phase-7 limit guard. |
| `internal/app/persist/engine.go` | Composition/config/write/flush/report API | ✓ VERIFIED | Five roles composed. |
| `internal/app/persist/loader.go` | Open/merge/LoadStats/dirty-on-outcome | ✓ VERIFIED | Pre-store decode and nil-safe tap guard present. |
| `internal/app/persist/facade.go` | Thin forwards and `ApplyRemote` | ✓ VERIFIED | `changed` is authoritative. |
| `internal/app/persist/scheduler.go` | Dump loop/stream/ladder/stats | ✓ VERIFIED | Capture-before-Records preserved. |
| `internal/app/persist/confirm.go` | Waiters/dirty/single-claim/timeout | ✓ VERIFIED | Behavior matches clarified contract; one stale comment advisory. |
| `internal/app/persist/snapshot.go` | Snapshot/Restore/replay | ✓ VERIFIED | Full rollback and bounded partial-list behavior tested. |
| `internal/app/persist/flush.go` | Origin-aware flush request | ✓ VERIFIED | Snapshot/explicit flush policy tested. |
| `internal/app/persist/encode_stream_internal_test.go` | Byte identity/max-write tests | ✓ VERIFIED (renamed path) | Documented `testpackage` placement. |
| `internal/port/dump.go` | Streaming/load/snapshot/outcome/failure port | ✓ VERIFIED | Stdlib-only. |
| `internal/persistfile/dumpfile.go` | Outcomes/preservation/sweep/save | ✓ VERIFIED | Evidence preserved before rotation. |
| `internal/persistfile/fsops.go` | Five-step buffered save and sync policy | ✓ VERIFIED | Hygiene/tolerance tested. |
| `internal/persistfile/saveerror.go` | Errno-to-class wrapper | ✓ VERIFIED | `errors.Is` transparent. |
| `internal/persistfile/snapshot.go` | Validated atomic snapshot copy | ✓ VERIFIED | Error classification tested. |
| `cmd/sup-kv/main.go` + `internal/config/*` | Validation/logs/callbacks/metrics/shutdown | ✓ VERIFIED | Current composition tested. |
| `internal/metrics/metrics.go` | Four persistence families/full label catalogs | ✓ VERIFIED | Explicit monotone class counters. |
| `internal/app/repl/core.go` | Content-aware equal-version branch | ✓ VERIFIED | Post-merge verdict present. |
| `internal/app/internal/simnet/simnet.go` | `NotifyInstalled` without re-Set | ✓ VERIFIED | Lookup/notify/route/log only. |
| `docs/adr/0012-equal-version-tiebreak.md` | Recorded deterministic decision | ✓ VERIFIED | Complete ADR. |
| `docs/OPERATIONS.md` | Limits/outcomes/memory/monitoring/lifecycle | ✓ VERIFIED | Prior wording advisories fixed. |
| `docs/FORMATS.md` | Grammar/census/classes/compatibility | ✓ VERIFIED | Byte/checksum/rejection guards pass. |
| `docs/SPEC-DEVIATIONS.md` | Phase rows/ADR/evidence links | ✓ VERIFIED | 167-row structural/link guards pass. |
| `scripts/red-expectations.tsv` | Two P-01 rows green | ✓ VERIFIED | Seven green rows; hosted red-run green. |

## Key Link Verification

The CLI filename-text heuristic reports 3/32 links verified (the three plan-05-11 documentation links). The other 29 are false negatives caused by imports, same-package calls and prose `via` clauses. Manual current-tree inspection verifies all 32 links.

| # | From | To | Via | Status | Current evidence |
|---|------|----|-----|--------|------------------|
| 1 | persist loader | storage store | Pre-store `ValueLimit()` and normalization | WIRED | `loader.go:48`; `store.go:142-156`. |
| 2 | persist codec | storage store | Configured limit and oversize sentinel | WIRED | `codec.go:140-170,355-379`. |
| 3 | cmd/config | storage store | Flag default and datagram effective value | WIRED | `config.go:235`; `validate.go:208-223`. |
| 4 | persist codec | persist loader | Decode closure captures stats | WIRED | `loader.go:49-59,100`. |
| 5 | persist codec | persistfile | Oracle decides fallback | WIRED | `loader.go:51-59`; `dumpfile.go:150-169`. |
| 6 | storage store | repl core | Shared `RecordsEqual` | WIRED | `store.go:189-197`; `core.go:1645-1702`. |
| 7 | repl core | persist facade | Remote install reaches `ApplyRemote` | WIRED | `core.go:1654`; `facade.go:40-49`. |
| 8 | persist facade | storage store | `MergeChanged` decision | WIRED | `facade.go:41`; `store.go:350-369`. |
| 9 | persist scheduler | persistfile | Buffered streamed save | WIRED | `scheduler.go:228-249`; `fsops.go:96-117`. |
| 10 | port dump | persist loader | Outcome/causes mapped | WIRED | `port/dump.go:98-110`; `loader.go:90-99`. |
| 11 | persistfile fsops | fsops tests | Recording fake delegates real write | WIRED | `fsops_test.go:69-72,203-230`. |
| 12 | persistfile | persist loader | Oracle/preservation chain | WIRED | `dumpfile.go:147-193`. |
| 13 | persistfile adapter | fsops | Preservation direct; parent sync through seam | WIRED | `dumpfile.go:206-241,319-334`. |
| 14 | persistfile saveerror | port dump | Class vocabulary | WIRED | `saveerror.go:32-46`; `port/dump.go:112-157`. |
| 15 | persist loader | port dump | `LoadResult` → `LoadStats` | WIRED | `loader.go:59,90-99`. |
| 16 | cmd main | persist engine | One report drives logs | WIRED | `main.go:449-457,481-578`. |
| 17 | metrics | persist engine | Load source/full zero catalogs | WIRED | `main.go:724-733`; `metrics.go:219-274`. |
| 18 | persist engine | simnet | Virtual time + installed notification | WIRED | `sim_dump_test.go`; `simnet.go:850-863`. |
| 19 | persist scheduler | port dump | Failure class without syscall in core | WIRED | `scheduler.go:259-276`. |
| 20 | cmd main | persist engine | Failure callback → ERROR | WIRED | `main.go:423-447`. |
| 21 | persist engine | grpcapi | Unconfirmed notify/map | WIRED | `server.go:232,284,496-521`. |
| 22 | persist engine | cmd main | Bounded final flush/stop | WIRED | `main.go:901-925`. |
| 23 | persist engine | confirmer | Writes register; scheduler resolves | WIRED | `engine.go:173-183,200-230`; `confirm.go`. |
| 24 | persist scheduler | confirmer | Capture-before-Records/single claim | WIRED | `scheduler.go:228-249`; `confirm.go:184-250`. |
| 25 | persist snapshot | persist engine | Public flush/facade reuse | WIRED | `snapshot.go:36-42,110-143`. |
| 26 | docs OPERATIONS | cmd tests | Anchor guard | WIRED | Operations guards pass. |
| 27 | docs OPERATIONS | metrics | Family cross-check | WIRED | Family guard passes. |
| 28 | docs registry | storage store | Current constant/merge links | WIRED | Registry link guard passes. |
| 29 | docs registry | persistfile | Load/preserve/metric links | WIRED | `S-PERS-08/09` resolve. |
| 30 | docs registry | ADR 0012 | Tie-break decision links | WIRED | `S-ALG-REP-03`, `S-HLC-07`. |
| 31 | red TSV | frozen stand test | Process P-01 row | WIRED | Direct test passes. |
| 32 | red TSV | frozen engine test | Engine P-01 row | WIRED | Direct test passes. |

## Data-Flow Trace (Level 4)

| Artifact | Data | Source | Produces real data | Status |
|---------|------|--------|-------------------|--------|
| Dump cycle | Records snapshot | `Store.Records()` | 5 147 571-byte benchmark dump | ✓ FLOWING |
| Encode | JSONL bytes | Sorted records + CRC32 + limit | Byte/format/max-write tests | ✓ FLOWING |
| Load | Accepted bytes/records | Main/`.prev` + oracle | Frozen restart and stand scenarios | ✓ FLOWING |
| Load report | Outcome/failures/stats/sweep | Adapter → `Open` | Exact logs/metrics | ✓ FLOWING |
| Metrics | Dump/load stats | Engine accessors → exporter | Zero/by-effect tests | ✓ FLOWING |
| Tie-break reply | Stored record | Post-merge `Lookup` | Wire/convergence tests | ✓ FLOWING |

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---------|---------|--------|--------|
| Strict lint | `make lint` | exit 0 | ✓ PASS |
| Full race suite | `make test` | every package ok | ✓ PASS |
| Uncached persistence suites | persist/persistfile/storage/metrics/config | all ok | ✓ PASS |
| Darwin cell | darwin arm64 build + vet | exit 0 | ✓ PASS |
| Benchmark smoke | `make bench-smoke` | all benchmarks ran | ✓ PASS |
| Frozen P-01 tests | direct gated engine + process runs | both PASS | ✓ PASS |
| Process persistence | `TestStand_persist` | 7/7 PASS | ✓ PASS |
| Simulator/tie-break | named dump/tie-break tests | PASS | ✓ PASS |
| Unconfirmed RPC | `TestServer_unconfirmed*` | PASS | ✓ PASS |
| Shutdown branches | `TestAwaitEngineStop` | 3/3 PASS | ✓ PASS |
| Registry/docs/CLI guards | deviations/operations/value-limit tests | PASS | ✓ PASS |
| Timeout capture probe | temporary overlay | PASS: installed/unconfirmed, dirty false while dump hung | ✓ PASS |
| Hosted scheduled acceptance | `gh run view 46259552727` | all seven jobs success | ✓ PASS |
| v1.1.2 release | `gh run view 46262169684` | release job success | ✓ PASS |

## Probe Execution

No new red-runner evidence directory was created during this pre-archive refresh, because the task permits modifying only `05-VERIFICATION.md`.

| Probe | Command | Result | Status |
|-------|---------|--------|--------|
| Latest local red runner | checked-in `20261129T112220Z` event summary | both P-01 `pass,run`; only host-sensitive R-01 failed | ✓ PHASE-5 ROWS PASS |
| Hosted red-run | scheduled run `46259552727` | job success; milestone audit records 7/7 and both mutants killed | ✓ PASS |
| Hosted R-01 ×20 | scheduled run `46259552727` | job success; audit records 20/20 in 1 727 s | ✓ PASS |
| Timeout capture invariant | read-only `/tmp` overlay | PASS against clarified contract | ✓ PASS |

## Release and Scheduled Acceptance

The current master includes tag `v1.1.2` at `f13f95f`. Direct GitHub CLI checks confirm:

- scheduled acceptance run `46259552727` completed successfully on `b7f06a2`, with all seven jobs green;
- release workflow `46262169684` completed successfully on `f13f95f`;
- `.planning/v1.1-MILESTONE-AUDIT.md` records 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 flows passing;
- Phase 5's six historical deferred items are marked `done`, and the audit lists no Phase-5 blocker.

## Requirements Coverage

| Requirement | Source plans | Status | Evidence |
|------------|--------------|--------|----------|
| PERSIST-01 | 01, 11, 12 | ✓ SATISFIED | Single-source limit, exact-limit restarts, invalid exit 2, frozen tests. |
| PERSIST-02 | 05, 06, 10, 11, 12 | ✓ SATISFIED | Four outcomes, preservation, one WARN/ERROR, metrics/process proofs. |
| PERSIST-03 | 02, 12 | ✓ SATISFIED | Census, torn-tail fault, isolation, bounded reader/fuzz corpus. |
| PERSIST-04 | 06, 12 | ✓ SATISFIED | Non-Main dirty start, snapshot decode, `.prev` survival. |
| PERSIST-05 | 07, 10, 12 | ✓ SATISFIED | Bounded ladder, one ERROR/callback, classes, SERVING/recovery. |
| PERSIST-06 | 04, 10, 12 | ✓ SATISFIED | Streaming structural proof and measured/documented model. |
| PERSIST-07 | 03, 11, 12 | ✓ SATISFIED | Store/wire law, ADR, replay/convergence. |
| PERSIST-08 | 08, 12 | ✓ SATISFIED | Deadline/honesty/replication plus clarified capture semantics. |
| PERSIST-09 | 05, 12 | ✓ SATISFIED | Sweep/parent sync/dir tolerance/darwin. |
| PERSIST-10 | 01, 02, 06, 12 | ✓ SATISFIED | Classified skips, WARN/metric, evidence window. |
| PERSIST-11 | 04, 09, 12 | ✓ SATISFIED | Five roles, stable API, outcome/cause port. |
| PERSIST-12 | 07, 12 | ✓ SATISFIED | Injected time and deterministic simulator interaction. |

No orphaned requirement IDs: all twelve map to Phase 5 and are claimed by plan 05-12.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/app/persist/confirm.go` | 96 | Comment says the engine stays dirty after timeout | ℹ️ Info | Code/plan/summary agree that dirty is false while the covering dump is in flight; only the comment is stale. |
| `internal/app/persist/bench_test.go` | 92-98, 122 | `peak-live-B` samples `HeapAlloc`, including uncollected line garbage | ℹ️ Info | High-water observation, not reachable-live bytes; structural streaming proof remains valid. |
| — | — | No TBD/FIXME/XXX/TODO/HACK/PLACEHOLDER markers in current persistence production files | — | None |
| — | — | No empty production implementations or second whole-dump buffer | — | None |
| — | — | Every `//nolint` names its linter and reason; lint passes | — | None |

The two prior documentation advisories are fixed in v1.1.2 and are no longer findings.

## Decision Coverage

`check decision-coverage-verify` reports **12 total, 12 honored, 0 not honored** for D-01…D-12.

## Human Verification Required

None. Every Phase-5 must-have is verified programmatically or by the authoritative hosted acceptance run. Remaining milestone manual boundaries belong to Phase 9, not Phase 5.

## Gaps Summary

No gaps. All 64 plan truths and all twelve PERSIST requirements verify on the final pre-archive tree. Full lint/race/darwin/bench gates pass; focused persistence, process, simulator, RPC, registry and documentation guards pass; both frozen P-01 tests pass. Hosted scheduled acceptance is green, including red-run 7/7 with both mutants killed and R-01 ×20 20/20. All Phase-5 deferred items are reviewed and marked done. One non-blocking stale source comment remains advisory.

---

_Verified: 2026-11-29T12:55:32.015Z_
_Verifier: ZCode (gsd-verifier)_
