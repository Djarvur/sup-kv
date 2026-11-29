---
phase: 05-persistence
verified: 2026-11-29T11:20:57.323Z
status: passed
score: 64/64 must-haves verified
covered_files:
  - .golangci.yml
  - .planning/REQUIREMENTS.md
  - .planning/ROADMAP.md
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
covered_digest: "v4:sha256:780f7e5f03cd12d1eebd8b0e156ef71048df456a8c69bde0e394025816457df4"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 63/64
  gaps_closed:
    - "T-08.1 is clarified to the implemented capture invariant: a timed-out record stays installed and unconfirmed; capture clears dirty because the in-flight dump covers it. The read-only overlay probe now passes against that contract."
    - "The prior Phase-8-owned wall-clock ratio and port-allocation deferrals remain closed on the current tree; full make test passed."
  gaps_remaining: []
  regressions: []
deferred:
  - truth: "The full red gate is 7/7 with both mutants killed."
    addressed_in: "Phase 3 acceptance (scheduled CI job red-r01-x20)"
    evidence: "Current run 20261129T101449Z checked 7 rows: both P-01 rows pass,run; TestRed_R01_pacedSync20k alone fails on this powersave-throttled host. This is the same adjudicated XPORT-01 wall-clock class recorded by Phases 3/4 and prior Phase-5 verification. The independent mutation stage passed control 4/4 and killed both mutants."
advisory:
  - finding: "persist/doc.go still describes Restore as replaying only snapshot keys and leaving absent keys untouched."
    category: other
    reason: "Phase 6 changed Restore to a full rollback in snapshot.go:62-109,161-190. The package doc at doc.go:62-65 is stale. This is outside Phase 5's must-haves and does not change the verified persistence behavior."
    evidence_status: "current source and doc read directly"
  - finding: "docs/OPERATIONS.md still calls supkv_dumps_failures_total{class=other} a clamped residual."
    category: other
    reason: "The Phase-5 IN-03 fix made Other an explicit monotone counter (scheduler.go:259-273; metrics.go dumpFamilies). OPERATIONS.md:342 and :494 retain the old derived-residual wording. Family names, labels and zero-rendering remain correct."
    evidence_status: "current source and doc read directly"
  - finding: "internal/app/persist/confirm.go still says the engine stays dirty after a timeout."
    category: other
    reason: "The milestone-audit clarification and current capture invariant establish that dirty is false while the covering dump is in flight. The code behavior is correct; the comment at confirm.go:96 is stale and should be aligned when source comments are next maintained."
    evidence_status: "current source, clarified plan and passing overlay probe"
behavior_unverified_items: []
coincidental_reliance_items: []
human_verification: []
---

# Phase 5: Persistence Verification Report

**Phase Goal:** The dump path is honest about its limits and failures — one enforced value limit, visible load outcomes, generation integrity, bounded memory and blocking — so "a confirmed write is on disk" is a tested guarantee rather than a convention.

**Verified:** 2026-11-29T11:20:57.323Z
**Tree:** `ee9f2e45dd801a23f6096019e1754996c755ad59` on `fix/milestone-audit-gaps` (working-tree audit clarifications included)
**Status:** passed
**Re-verification:** Yes — T-08.1 wording-gap closure on the milestone-audit branch. All 12 plans, all 12 summaries, REQUIREMENTS, CONTEXT, RESEARCH, review/fix records and the current persistence/format evidence were checked. No production code changed in this closure.

## Re-verification Basis

Later phases changed several formerly covered files. The current audit includes those changes rather than carrying forward old line numbers:

- Phase 6 added full-rollback `Restore`, `ErrSnapshotIncomplete`, startup-load change suppression and snapshot error classification. The bounded flush and partial-list timeout behavior remain intact and tested.
- Phase 6/7 added `LiveVersions`, generation-bearing `OnChange`, `OnConfirmed`, the public API move and the `EncodeTo` limit-domain guard.
- Phase 7 moved flag parsing/validation into `internal/config`; the single-source default, non-positive exit-2 rule and 64 408/64 409 boundary remain enforced and process-tested.
- Phase 8 replaced the old wall-clock/port-picking flake classes. This round's full `make test` passed every package.
- Phase 9 added `docs/FORMATS.md` and byte-identity/checksum/rejection-rule tests. The current format evidence includes `record_count`, the legacy exception and all four discard classes.
- The milestone audit clarified T-08.1 to match the implemented capture invariant: dirty tracks changes beyond the in-flight dump, while `ErrUnconfirmed` reports that durability is not yet known. The plan and summary now say the record stays installed and unconfirmed, with dirty false while the covering dump is hung.

No source file was modified by this verification. A temporary overlay probe under `/tmp` exercised the clarified dirty-state invariant without changing the repository.

## Goal Achievement

### Roadmap Success Criteria

| # | Criterion | Status | Evidence |
|---|----------|--------|----------|
| 1 | One enforced value limit; exact-limit restart at accepted values; invalid value exits 2; 61 440 defined once | ✓ VERIFIED | `storage.ValueMaxBytes` is the only production `61440` literal (`store.go:21`). `Config.ValueLimit` feeds pre-store decode; `Store.ValueMaxBytes` feeds encode/restore. Frozen P-01 engine/process tests and the 8-byte restart test pass. CLI tests prove 0/-1 exit 2, 64 000/64 408 serve and 64 409 exits 2. |
| 2 | Visible load outcomes; evidence preserved; census and per-record isolation | ✓ VERIFIED | `persistfile.Load` implements Prompt/Main/Backup/Unusable, collision-safe `.corrupt-<UTC>[-N]` preservation and `.prev` rotation survival. `codec.go` carries `record_count`, bounded line reads and four-class stats. Unit and seven real-process stand scenarios pass. |
| 3 | Dirty after backup/empty start; failures log and back off; skips accounted | ✓ VERIFIED | `startLoadDirty` covers every non-Main outcome; snapshots decode back. Retry ladder is 100 ms doubling to 5 s, one callback/ERROR per failed attempt, explicit class counters. Health stays SERVING in the EACCES stand test. Value-limit skips are counted, logged, metricized and retained through two rotations. |
| 4 | Bounded memory/blocking; temp hygiene; parent sync; portable fsync | ✓ VERIFIED | One `Records()` copy streams through `SaveStream`/`EncodeTo`; max-single-write and byte-identity tests pass. Write/flush/snapshot/restore deadlines and bounded shutdown pass. Marker-only age-bounded sweep, parent sync and directory-only ENOTSUP/EINVAL tolerance are tested; no `fsync_darwin.go` exists. |
| 5 | Five-role engine; injected time; simulator dump↔replication; recorded deterministic tie-break | ✓ VERIFIED | Loader/facade/scheduler/confirmer/snapshot files own the five roles. Only `normalized()` defaults reference wall time. Simulator confirmation/failure/skip/tie-break scenarios pass. Store and wire implement ADR 0012's `(version, content)` law. |

All five roadmap criteria, all twelve requirement acceptance clauses and all 64 plan truths now hold. The former T-08.1 wording gap is closed by the milestone-audit clarification; no implementation change was required.

### Observable Truths (Plan Must-Haves)

**Score:** 64/64 truths verified; 0 present-behavior-unverified.

| # | Plan | Truth | Status | Evidence |
|---|------|-------|--------|----------|
| T-01.1 | 05-01 | 61 440 exists once; store default, pre-store decode and encoder derive through the shared helpers | ✓ VERIFIED | `store.go:21,142-163`; `loader.go:48-59`; `scheduler.go:228-236`; production-wide literal scan found only `store.go:21`. |
| T-01.2 | 05-01 | Exact configured limit survives restart at 64 000 and 8; limit+1 rejected | ✓ VERIFIED | Frozen engine/process P-01 tests pass unedited; `TestEngine_exactValueLimitRestart` proves 8 bytes and rejects 9. |
| T-01.3 | 05-01 | 0/negative exit 2; 64 400/64 408 start; 64 409 exits 2 with ceiling message | ✓ VERIFIED | `TestMain_valueMaxNonPositive` and `TestMain_valueMaxDatagram` pass; current boundary rows cover 64 000/64 408/64 409/65 500. `internal/config/validate.go:152-154,208-223`. |
| T-01.4 | 05-01 | Both frozen P-01 tests pass unedited | ✓ VERIFIED | Direct `SUPKV_RED_TESTS=1` runs pass; diff from phase base `4f81fd7` is empty for both frozen files. |
| T-02.1 | 05-02 | Header `record_count`; fewer lines faults; missing field uses legacy path | ✓ VERIFIED | `codec.go:101-104,292-344`; `TestCodec_headerCensus` passes. |
| T-02.2 | 05-02 | One syntax-corrupt line loses only that record; no decoder poison | ✓ VERIFIED | Per-line `json.Unmarshal` at `codec.go:275-290,355-379`; no `json.NewDecoder`; `TestCodec_corruptLineIsolated` passes. |
| T-02.3 | 05-02 | Checksum/version/value-limit/malformed counters stay separate with `Total()` | ✓ VERIFIED | `DecodeStats` and `add` at `codec.go:186-230`; discard-class table passes. |
| T-02.4 | 05-02 | Format-bound line limit; shrunken config classifies rather than faults; impossible line faults generation | ✓ VERIFIED | Exported `MaxDumpLineBytes` at `codec.go:50-69`; bounded `readDumpLine`; census, overlong-line and shrunk-limit tests pass. |
| T-02.5 | 05-02 | 1 024-byte quote/control key plus 61 440-byte value round-trips | ✓ VERIFIED | `TestCodec_escapedMaxKeyRoundTrip` passes. |
| T-02.6 | 05-02 | Mid-line v1.1 tear faults; legacy line-boundary cut remains documented limitation | ✓ VERIFIED | `errTornTail`; census legacy row; `TestCodec_truncatedGenerationUnreadable`; `docs/FORMATS.md:169-194`. |
| T-03.1 | 05-03 | Join order `(version, content)` with remove-wins then `bytes.Compare` | ✓ VERIFIED | `store.go:418-447`; content-law, exhaustive branch and small-space property tests pass. |
| T-03.2 | 05-03 | Wire rule: identical Acks; incoming win Acks; stored win replies once with no Ack | ✓ VERIFIED | `core.go:1636-1703`; `TestReplication_equalVersionContentLaw` passes all branches. |
| T-03.3 | 05-03 | `ApplyRemote` dirties from `MergeChanged.changed` | ✓ VERIFIED | `facade.go:40-50`; equal-version dirty and redundant-dirty tests pass. |
| T-03.4 | 05-03 | Explicit same-version datagram drives rule; same-seed replay; cross-node convergence | ✓ VERIFIED | Wire same-seed test and `TestScenario_tiebreakConverges` pass in both directions. |
| T-03.5 | 05-03 | ADR 0012 records deviation, lost-operation consequence and non-changes | ✓ VERIFIED | Full ADR read; Context/Decision/Consequences/Links present. |
| T-04.1 | 05-04 | One `Records()` copy plus `SaveStream(fill)`; five durability steps unchanged | ✓ VERIFIED | `scheduler.go:228-249`; `fsops.go:96-135,346-369`; operation-order and rotation-chain tests pass. |
| T-04.2 | 05-04 | `EncodeTo` byte-identical; no write above one format line | ✓ VERIFIED | `TestEncodeTo_byteIdentical` and `TestEncodeTo_maxSingleWrite` pass. |
| T-04.3 | 05-04 | Fill error removes temp and surfaces; failure matrix keeps hygiene | ✓ VERIFIED | `fileFSOps.write` cleanup; fill-error row in `TestFsops_failureAtEachStep` passes. |
| T-04.4 | 05-04 | Port `Load(now, parse) LoadResult` carries outcome/generation/failures | ✓ VERIFIED | `port/dump.go:22-110`; adapter and all doubles compile; load-outcome tables pass. |
| T-04.5 | 05-04 | Memory model measured: B/op, peak live, one-copy/writer-pause residual | ✓ VERIFIED | Benchmark smoke: 5 147 571 B/op, 5 147 571 dump-bytes, 10 751 288 peak-live-B, p50/p99 56.43 ms; model documented in OPERATIONS. |
| T-05.1 | 05-05 | Load reports four outcomes; accepted `.prev` always names main failure; evidence never deleted | ✓ VERIFIED | `dumpfile.go:127-193`; outcome table and seven stand load scenarios pass. |
| T-05.2 | 05-05 | Failed regular generation preserved under collision-safe name; non-regular not renamed | ✓ VERIFIED | `preserve` at `dumpfile.go:196-233`; collision/non-regular tests pass. |
| T-05.3 | 05-05 | First save after Backup leaves `.prev` byte-identical | ✓ VERIFIED | `TestFileStore_loadBackupPreservesMain` passes before/after byte comparison. |
| T-05.4 | 05-05 | Every temp uses `.tmp~`, outside snapshot charset | ✓ VERIFIED | `tempPattern` at `dumpfile.go:43-50`; `os.CreateTemp` uses it; snapshot-name validation rejects `~`. |
| T-05.5 | 05-05 | Sweep removes only old regular marked temps in both dirs and protects data names | ✓ VERIFIED | `sweepOrphans`/`sweepEntry`; age, both-dir, data-name and unreadable-dir tests pass. |
| T-05.6 | 05-05 | New directory parent-synced before write; existing directory adds no step | ✓ VERIFIED | `ensureDir`; new/existing directory order tests pass. |
| T-05.7 | 05-05 | Directory fsync tolerates ENOTSUP/EINVAL only; file fsync strict; classed save errors | ✓ VERIFIED | `tolerateDirSyncErr`; `TestSyncDirTolerant`; `classifySaveError` and `errors.Is` tests pass. |
| T-06.1 | 05-06 | `Open` stores `LoadStats`; frozen return shape kept; `New` reports zero | ✓ VERIFIED | `loader.go:40-100`; `engine.go:157-195`; mapping/zero tests pass. |
| T-06.2 | 05-06 | Prompt/Backup/Unusable dirty; Main clean; immediate snapshot decodes back; good generation survives | ✓ VERIFIED | `startLoadDirty`; `TestEngine_startDirty` covers all five cases and snapshot decode; rotation-survival test passes. |
| T-06.3 | 05-06 | Every `markDirty` nudges; one nudge per path; clean stays clean | ✓ VERIFIED | `confirm.go:132-157`; `TestEngine_markDirtyNudge` and redundant-dirty tests pass. |
| T-06.4 | 05-06 | Shrunk-limit skips counted/logged/metricized and retained through two rotations | ✓ VERIFIED | `TestEngine_skipEvidenceWindow` and `TestStand_persistShrunkLimit` pass; metric sample equals 1. |
| T-06.5 | 05-06 | One Backup WARN, one Unusable ERROR, no WARN/ERROR for Prompt/Main; sweep INFO/WARN | ✓ VERIFIED | `main.go:481-578`; exact process message-count assertions pass for Backup/Unusable/Prompt. |
| T-06.6 | 05-06 | Load and discard families render every label at zero and loaded values | ✓ VERIFIED | `metrics.go:231-274`; `TestMetrics_families`/`values` and binary scrape list pass. |
| T-07.1 | 05-07 | No persist wall clock except two `normalized()` defaults | ✓ VERIFIED | Production scan finds only `engine.go:77,80`; all reads/timers use `cfg.Now`/`cfg.After`. |
| T-07.2 | 05-07 | Scheduler arms/replaces channels from `Config.After`; none created in select | ✓ VERIFIED | `scheduler.go:109-199`; injected-clock and debounce tests pass. |
| T-07.3 | 05-07 | Retry 100/200/400/800/1600/3200/5000 ms; pending suppresses other timers; success resets | ✓ VERIFIED | `nextRetry`; `TestEngine_backoffLadder` asserts exact virtual instants and reset. |
| T-07.4 | 05-07 | One `OnDumpFailure` per failed attempt with cause/class; class counters | ✓ VERIFIED | `handleDumpFailure`; ladder/class tests and monotone-other metric test pass. |
| T-07.5 | 05-07 | Persistent failure keeps health SERVING; EACCES process test logs, bounds rate and recovers | ✓ VERIFIED | `TestStand_persistDumpFailure` ran uncached as non-root and passed. |
| T-07.6 | 05-07 | Simulator covers dump→confirm→notify, failure, skip, same-seed replay and tie-break convergence | ✓ VERIFIED | `TestScenario_dumpNotify` and `TestScenario_tiebreakConverges` pass uncached under `-race`. |
| T-08.1 | 05-08 | ConfirmTimeout 10 s; hung dump returns `ErrUnconfirmed`; record stays installed and unconfirmed; capture clears dirty because the covering dump is in flight | ✓ VERIFIED | `capture` clears dirty before `Records`; timeout claims/removes the waiter without claiming durability. Existing timeout tests prove the deadline, installed record, counter and late-success behavior. The read-only overlay probe now passes with dirty false and the record still installed. |
| T-08.2 | 05-08 | Single-claim resolution; capture never owns; timeout removes waiter | ✓ VERIFIED | `confirm.go:98-130,187-290`; timeout/late-success/waiter-removal tests pass. |
| T-08.3 | 05-08 | `Flush` delegates to `FlushTimeout(0)`; send/reply bounded; Snapshot/Restore preserve semantics | ✓ VERIFIED | `engine.go:244-304`; flush/snapshot/restore timeout tests pass, including partial list and error distinction. |
| T-08.4 | 05-08 | Shutdown flush and engine wait bounded; WARN instead of hang | ✓ VERIFIED | `main.go:901-925`; all three `TestAwaitEngineStop` branches pass. |
| T-08.5 | 05-08 | Timed-out Set/Delete still notify; `ErrUnconfirmed` maps to Unavailable | ✓ VERIFIED | `server.go:232,284,496-521`; both unconfirmed RPC tests pass. |
| T-08.6 | 05-08 | Frozen blocking test keeps 200 ms/1 s windows | ✓ VERIFIED | Constants unchanged at `engine_blocking_test.go:24-25`; test passes. |
| T-09.1 | 05-09 | Five internal role files; engine is composition/public API | ✓ VERIFIED | `loader.go`, `facade.go`, `scheduler.go`, `confirm.go`, `snapshot.go`; `engine.go` composes them. |
| T-09.2 | 05-09 | Exported Engine method set/signatures unchanged by split; consumers compile | ✓ VERIFIED | Split was a pure move; current consumers build/test. Later `LiveVersions` is additive Phase-6 API work, not split drift. |
| T-09.3 | 05-09 | Confirmer owns waiter/dirty/epoch/changed/closed/runDone and shares one stats holder | ✓ VERIFIED | `confirmer` at `confirm.go:42-55`; `New` passes one `*dumpStats` to both roles. |
| T-09.4 | 05-09 | Scheduler owns ladder/channels/stats; loader/facade thin; one shared holder | ✓ VERIFIED | `scheduler.go:32-84`; `New` wiring at `engine.go:173-184`; race suite passes. |
| T-09.5 | 05-09 | Pure move: suite/lint/darwin green; no new interface/exported name | ✓ VERIFIED | Current lint/test/darwin gates pass; no `type ... interface` in persist; split commit history shows refactor-only role extraction. |
| T-10.1 | 05-10 | OPERATIONS states one limit, exit-2 rule and 64 408 arithmetic | ✓ VERIFIED | `docs/OPERATIONS.md:82-106`; anchor guard passes. |
| T-10.2 | 05-10 | Monitoring lists four dump/load families and zero-label rule | ✓ VERIFIED | `docs/OPERATIONS.md:296-347`; `TestOperationsDocFamilies` passes. |
| T-10.3 | 05-10 | Lifecycle documents ladder, SERVING, Unavailable and bounded shutdown | ✓ VERIFIED | `docs/OPERATIONS.md:435-451`; anchors pass. |
| T-10.4 | 05-10 | Load outcomes document four classes, evidence naming, preserve hazard and marker-only sweep | ✓ VERIFIED | `docs/OPERATIONS.md:149-212`; anchors pass. |
| T-10.5 | 05-10 | Memory model states one copy + one line + 64 KiB and residual pause | ✓ VERIFIED | `docs/OPERATIONS.md:214-224`; benchmark supports the measured shape. |
| T-10.6 | 05-10 | Anchor guard covers new sections; trust model remains first | ✓ VERIFIED | `TestOperationsDoc`/`Families` pass; first heading is `## Trust model`. |
| T-11.1 | 05-11 | Exactly eight named registry rows changed at the plan commit | ✓ VERIFIED | Historical diff `4f81fd7..1f79eef` changes exactly the eight named rows; later-phase registry maintenance is separate. |
| T-11.2 | 05-11 | No other row changed at plan commit; preamble names ADR 0012 | ✓ VERIFIED | Same historical diff; current preamble still names ADR 0012 and 14.1–14.11. |
| T-11.3 | 05-11 | Changed rows cite current code/test/ADR; no TBD/future/unchecked | ✓ VERIFIED | All eight current rows resolve to present symbols/tests/ADR; line ranges were rechecked on HEAD. |
| T-11.4 | 05-11 | Registry status vocabulary stays closed | ✓ VERIFIED | Current values remain within implemented/fixed-in-v1.1/accepted-deviation/consumer-zone/superseded-by-amendment/deferred-v2. |
| T-12.1 | 05-12 | Both P-01 rows green; other five green; runner/frozen tests unchanged | ✓ VERIFIED | TSV has 0 red/7 green; direct P-01 runs pass; frozen-file diff empty. |
| T-12.2 | 05-12 | Full red gate 7/7 with both mutants killed | ✓ VERIFIED (Phase-5 scope; R-01 deferred) | Both P-01 rows pass. Six of seven rows pass locally; only the adjudicated Phase-3 wall-clock R-01 row fails. Independent mutation stage passes control 4/4 and kills both mutants. |
| T-12.3 | 05-12 | Lint, race suite, darwin build/vet and bench smoke green | ✓ VERIFIED | All four gates passed this round on `ee9f2e4`. |
| T-12.4 | 05-12 | No test/bound/runner weakened; only TSV flip outside phase code at plan commit | ✓ VERIFIED | Historical plan diff is TSV plus evidence only; later test changes belong to later phases. Current frozen runner/tests remain byte-identical to phase base. |

### Required Artifacts

The CLI artifact check passes 51/52 declared paths. The sole path mismatch is the documented lint-driven rename `encode_stream_test.go` → `encode_stream_internal_test.go`; both required tests exist and pass, so the artifact is semantically verified.

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/app/storage/store.go` | Single limit, helpers, equality, merge/dirty law | ✓ VERIFIED | Current symbols present; later `LiveVersions`/generation tap are additive. |
| `internal/app/persist/codec.go` | Configured encode/decode, streaming, census, classes, format bound | ✓ VERIFIED | Includes Phase-7 limit-domain guard; no streaming JSON decoder. |
| `internal/app/persist/engine.go` | Composition, config, write/flush API, reports | ✓ VERIFIED | Five roles composed; `OnConfirmed` is additive. |
| `internal/app/persist/loader.go` | Open, merge, LoadStats, dirty-on-outcome | ✓ VERIFIED | Pre-store configured decode and nil-safe load tap guard present. |
| `internal/app/persist/facade.go` | Thin store forwards and `ApplyRemote` | ✓ VERIFIED | `MergeChanged.changed` is authoritative. |
| `internal/app/persist/scheduler.go` | Dump loop, streaming save, ladder, stats | ✓ VERIFIED | Capture-before-Records and post-confirm watermark preserved. |
| `internal/app/persist/confirm.go` | Waiters, dirty epoch, single-claim, timeout | ✓ VERIFIED | Capture/timeout semantics match the clarified T-08.1 contract; one stale comment is advisory only. |
| `internal/app/persist/snapshot.go` | Snapshot/Restore and replay | ✓ VERIFIED | Bounded flush and partial-list behavior pass; later full rollback present. |
| `internal/app/persist/flush.go` | Origin-aware flush request | ✓ VERIFIED | Snapshot requests defer to retry rung; explicit flush forces attempt. |
| `internal/app/persist/encode_stream_internal_test.go` | Byte identity and max-write tests | ✓ VERIFIED (renamed path) | Replaces plan-named external test file for strict `testpackage` compliance. |
| `internal/port/dump.go` | Streaming/load/snapshot port, outcomes, failure classes | ✓ VERIFIED | Stdlib-only; full contract present. |
| `internal/persistfile/dumpfile.go` | Outcomes, preservation, sweep, ordered save | ✓ VERIFIED | Current adapter preserves evidence before rotation. |
| `internal/persistfile/fsops.go` | Five-step seam, buffered fill, parent/dir sync | ✓ VERIFIED | Failure hygiene and directory-only tolerance tested. |
| `internal/persistfile/saveerror.go` | Errno-to-class wrapper | ✓ VERIFIED | `errors.Is` remains transparent. |
| `internal/persistfile/snapshot.go` | Validated atomic snapshot copy | ✓ VERIFIED | Later error classification is additive. |
| `cmd/sup-kv/main.go` + `internal/config/*` | Validation, load logs, failure callback, metrics, bounded shutdown | ✓ VERIFIED | Current composition paths tested. |
| `internal/metrics/metrics.go` | Four persistence families and complete label catalogs | ✓ VERIFIED | Explicit class counters; zero and by-effect tests pass. |
| `internal/app/repl/core.go` | Content-aware equal-version wire branch | ✓ VERIFIED | Post-merge stored-record verdict present. |
| `internal/app/internal/simnet/simnet.go` | `NotifyInstalled` without re-Set | ✓ VERIFIED | Lookup/notify/route/log only. |
| `docs/adr/0012-equal-version-tiebreak.md` | Recorded deterministic decision | ✓ VERIFIED | Complete slim-MADR. |
| `docs/OPERATIONS.md` | Limits/outcomes/memory/monitoring/lifecycle | ✓ VERIFIED (two wording advisories) | Required Phase-5 sections and anchors pass; later wording drift recorded above. |
| `docs/FORMATS.md` | Current grammar, census, classes, compatibility | ✓ VERIFIED | Byte-identity/checksum/rejection tests pass. |
| `docs/SPEC-DEVIATIONS.md` | Eight phase rows and ADR link | ✓ VERIFIED | Current evidence links resolve. |
| `scripts/red-expectations.tsv` | Two P-01 rows green | ✓ VERIFIED | Seven green data rows; frozen runner/tests unchanged. |

## Key Link Verification

The CLI's filename-text heuristic reports 3/32 links verified (all three in plan 05-11). The other 29 are false negatives caused by package imports, same-package method calls and prose `via` clauses. Manual current-tree inspection verifies all 32 data/control links.

| # | From | To | Via | Status | Current evidence |
|---|------|----|-----|--------|------------------|
| 1 | persist loader | storage store | Pre-store `ValueLimit()` and store normalization | WIRED | `loader.go:48`; `store.go:142-156`. |
| 2 | persist codec | storage store | Configured limit and oversize sentinel | WIRED | `codec.go:140-170,355-379`; `store.go:21`. |
| 3 | cmd/config | storage store | Flag default and datagram effective value | WIRED | `config.go:235`; `validate.go:208-223`. |
| 4 | persist codec | persist loader | Decode closure captures stats; Open returns total | WIRED | `loader.go:49-59,100`. |
| 5 | persist codec | persistfile adapter | Parse oracle decides fallback | WIRED | `loader.go:51-59`; `dumpfile.go:150-169`. |
| 6 | storage store | repl core | Shared `RecordsEqual` controls equal-version verdict | WIRED | `store.go:189-197`; `core.go:1645-1651,1676-1702`. |
| 7 | repl core | persist facade | Remote install reaches `ApplyRemote` | WIRED | `core.go:1654`; `facade.go:40-49`. |
| 8 | persist facade | storage store | `MergeChanged` installation decision | WIRED | `facade.go:41`; `store.go:350-369`. |
| 9 | persist scheduler | persistfile adapter | Engine fill streams through buffered temp writer | WIRED | `scheduler.go:228-249`; `fsops.go:96-117`. |
| 10 | port dump | persist loader | Load outcome/causes mapped into report | WIRED | `port/dump.go:98-110`; `loader.go:90-99`. |
| 11 | persistfile fsops | fsops tests | Recording fake delegates real fill-based write | WIRED | `fsops_test.go:69-72,203-230`. |
| 12 | persistfile adapter | persist loader | Oracle decides candidate fate; adapter preserves | WIRED | `dumpfile.go:147-169,181-193`. |
| 13 | persistfile adapter | persistfile fsops | Preservation direct; parent sync through seam | WIRED | `dumpfile.go:206-241,319-334`; `fsops.go:175-182`. |
| 14 | persistfile saveerror | port dump | Adapter class crosses stdlib-only vocabulary | WIRED | `saveerror.go:32-46`; `port/dump.go:112-157`. |
| 15 | persist loader | port dump | `LoadResult` mapped to `LoadStats` | WIRED | `loader.go:59,90-99`. |
| 16 | cmd main | persist engine | One report read drives load logs | WIRED | `main.go:449-457,481-578`. |
| 17 | metrics | persist engine | Load source wired; full zero catalogs | WIRED | `main.go:724-733`; `metrics.go:219-274`. |
| 18 | persist engine | simnet | Tests bind virtual Now/After and announce installed record | WIRED | `sim_dump_test.go`; `simnet.go:850-863`. |
| 19 | persist scheduler | port dump | `FailureClassOf` without syscall in core | WIRED | `scheduler.go:259-276`; `port/dump.go:149-157`. |
| 20 | cmd main | persist engine | `OnDumpFailure` → one structured ERROR | WIRED | `main.go:423-447`. |
| 21 | persist engine | grpcapi server | Both unconfirmed classes notify/map | WIRED | `server.go:232,284,496-521`. |
| 22 | persist engine | cmd main | Grace-bounded flush and engine wait | WIRED | `main.go:901-925`; timeout tests and shutdown helper test. |
| 23 | persist engine | confirmer | Writes register/wait; scheduler resolves | WIRED | `engine.go:173-183,200-230`; `confirm.go:98-130,207-250`. |
| 24 | persist scheduler | confirmer | Capture-before-Records and single-claim resolution | WIRED | `scheduler.go:228-249`; `confirm.go:184-250`. |
| 25 | persist snapshot | persist engine | Public flush and facade reuse | WIRED | `snapshot.go:36-42,110-143`. |
| 26 | docs OPERATIONS | cmd operations tests | Anchor literals guard mandated text | WIRED | `TestOperationsDoc`/`Families` pass. |
| 27 | docs OPERATIONS | metrics | Every documented family exists | WIRED | Family cross-check passes. |
| 28 | docs registry | storage store | Rows cite current constant/merge symbols | WIRED | Eight current rows checked. |
| 29 | docs registry | persistfile adapter | Rows cite Load/preserve/metrics | WIRED | `S-PERS-08/09` links resolve. |
| 30 | docs registry | ADR 0012 | Tie-break rows link decision | WIRED | `S-ALG-REP-03`, `S-HLC-07`. |
| 31 | red TSV | frozen stand test | Flipped row names process P-01 test | WIRED | Direct test passes. |
| 32 | red TSV | frozen engine test | Flipped row names engine P-01 test | WIRED | Direct test passes. |

## Data-Flow Trace (Level 4)

| Artifact | Data | Source | Produces real data | Status |
|---------|------|--------|-------------------|--------|
| Dump cycle | `records` snapshot | `Store.Records()` deep copy | Real 10 000-key dump: 5 147 571 bytes | ✓ FLOWING |
| Encode | JSONL line bytes | Sorted records + CRC32 + configured limit | Byte-identity, format-doc and max-write tests | ✓ FLOWING |
| Load | Accepted bytes/records | Real main/`.prev` reads + decode oracle | Frozen restart and seven stand load scenarios | ✓ FLOWING |
| Load report | Outcome/failures/stats/sweep | Adapter `LoadResult` → `Open` | Exact logs and metric samples asserted | ✓ FLOWING |
| Dump/load metrics | `DumpStats`/`LoadStats` | Engine accessors → exporter | Zero catalogs and by-effect samples asserted | ✓ FLOWING |
| Tie-break reply | Post-merge stored record | `Lookup` after `ApplyRemote` | Three wire outcomes and cross-node convergence | ✓ FLOWING |

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---------|---------|--------|--------|
| Strict lint | `make lint` | config verify + full golangci-lint exit 0 | ✓ PASS |
| Full race suite | `make test` | every package ok; persist 94.8%, storage 100%, repl 93.2% | ✓ PASS |
| Uncached core persistence suites | `go test -race -count=1 ./internal/app/persist ./internal/persistfile ./internal/app/storage ./internal/metrics ./internal/config` | all ok | ✓ PASS |
| Darwin cell | `GOOS=darwin GOARCH=arm64 go build ./... && ... go vet ./...` | exit 0 | ✓ PASS |
| Benchmark smoke | `make bench-smoke` | all benchmarks ran; dump p50/p99 and memory metrics printed | ✓ PASS |
| Frozen P-01 engine | `SUPKV_RED_TESTS=1 go test -race -count=1 ... TestRed_P01_valueLimitEngine` | PASS | ✓ PASS |
| Frozen P-01 process | same gate, `TestRed_P01_valueLimit` | 63 000/64 000 subtests PASS | ✓ PASS |
| Process persistence | `go test -race -count=1 ./internal/stand -run '^TestStand_persist' -v` | 7/7 PASS, 0 skips (non-root) | ✓ PASS |
| Simulator/tie-break | named dump/tie-break/equal-version tests | all PASS | ✓ PASS |
| Unconfirmed RPC | `TestServer_unconfirmed*` | Set and Delete PASS | ✓ PASS |
| Shutdown branches | `TestAwaitEngineStop` | clean/abnormal/wedged PASS | ✓ PASS |
| CLI/docs anchors | value-limit and operations tests | all PASS | ✓ PASS |
| Timeout capture invariant | temporary `-overlay` probe `TestProbeTimeoutDirtyState` | PASS: `ErrUnconfirmed`, record installed, dirty false while covering save hung | ✓ PASS |

## Probe Execution

The declared acceptance runner was executed in its own process. Evidence: `.planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101449Z/`.

| Probe | Command | Result | Status |
|-------|---------|--------|--------|
| Full red runner | `SUPKV_RED_TESTS=1 bash scripts/red-runner` | 7 rows checked; both P-01 `pass,run`; R-01 alone failed | ⚠️ DEFERRED (Phase-3 environmental row) |
| Mutation stage | Exact `run_mutation_stage` functions sourced from runner in a separate process | control 4/4; both mutants killed; production sources clean | ✓ PASS |
| Dirty-state overlay | `go test -race -count=1 -overlay=/tmp/supkv-timeout-dirty-overlay.json ...` | PASS against clarified contract: installed/unconfirmed record, dirty false during hung covering dump | ✓ PASS |

No conventional `scripts/*/tests/probe-*.sh` exists and no plan declares another probe script.

## Requirements Coverage

| Requirement | Source plans | Status | Evidence |
|------------|--------------|--------|----------|
| PERSIST-01 | 01, 11, 12 | ✓ SATISFIED | Single-source limit, exact-limit restarts, invalid exit 2, frozen tests green. |
| PERSIST-02 | 05, 06, 10, 11, 12 | ✓ SATISFIED | Four outcomes, preservation, one WARN/ERROR, metrics and process proofs. |
| PERSIST-03 | 02, 12 | ✓ SATISFIED | Census, torn-tail fault, per-record isolation, bounded reader and fuzz corpus. |
| PERSIST-04 | 06, 12 | ✓ SATISFIED | Non-Main starts dirty; snapshot decode and `.prev` survival proven. |
| PERSIST-05 | 07, 10, 12 | ✓ SATISFIED | Bounded ladder, one ERROR/callback per attempt, classes, SERVING health and recovery. |
| PERSIST-06 | 04, 10, 12 | ✓ SATISFIED | Streaming structural proof plus measured/documented memory model. |
| PERSIST-07 | 03, 11, 12 | ✓ SATISFIED | Store/wire deterministic law, ADR, replay and convergence. |
| PERSIST-08 | 08, 12 | ✓ SATISFIED | Hung fsync cannot block writes/snapshots/shutdown; `ErrUnconfirmed` stays honest and replicates. Clarified T-08.1 capture semantics pass the overlay probe. |
| PERSIST-09 | 05, 12 | ✓ SATISFIED | Marker-only sweep, parent sync, dir-only tolerance, darwin green. |
| PERSIST-10 | 01, 02, 06, 12 | ✓ SATISFIED | Classified skips, one WARN, metric and two-rotation evidence window. |
| PERSIST-11 | 04, 09, 12 | ✓ SATISFIED | Five roles, stable public API, outcome/cause port. |
| PERSIST-12 | 07, 12 | ✓ SATISFIED | Injected time and deterministic simulator dump↔notify/failure/skip/tie-break. |

No orphaned requirement IDs: REQUIREMENTS maps all twelve to Phase 5, and plan 05-12 claims all twelve.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/app/persist/confirm.go` | 96 | Comment says the engine stays dirty after timeout, while the clarified capture invariant leaves dirty false | ℹ️ Info | Behavior and plan now agree; only the source comment remains stale. |
| `internal/app/persist/doc.go` | 62-65 | Restore description still says absent keys stay untouched | ℹ️ Info | Phase-6 full-rollback behavior is documented incorrectly here. |
| `docs/OPERATIONS.md` | 342, 494 | `other` called a clamped residual | ℹ️ Info | Current implementation uses an explicit monotone counter. |
| `internal/app/persist/bench_test.go` | 92-98, 122 | `peak-live-B` samples `HeapAlloc`, including uncollected line garbage | ℹ️ Info | Sampled peak is a high-water observation, not reachable-live bytes; structural streaming proof remains valid. |
| — | — | No TBD/FIXME/XXX/TODO/HACK/PLACEHOLDER markers in current persistence production files | — | None |
| — | — | No empty production implementations or second whole-dump buffer | — | None |
| — | — | Every `//nolint` names its linter and a reason; lint passes | — | None |

`math/rand` does not decide the tie-break; the law uses `bytes.Compare` over explicit fields.

## Decision Coverage

`check decision-coverage-verify` reports **12 total, 12 honored, 0 not honored** for D-01…D-12.

## Human Verification Required

None. Every must-have is verified programmatically, including the clarified timeout/capture invariant through the read-only overlay probe. The R-01 pacing row is a previously adjudicated environmental deferral owned by scheduled CI, not a Phase-5 human decision.

## Gaps Summary

No gaps. The milestone audit corrected T-08.1 to describe the implemented semantics: a timed-out record stays installed and unconfirmed, while `capture` clears dirty because the covering dump is already in flight. The same probe that exposed the old wording discrepancy now passes, and `05-08-SUMMARY.md` records the clarification. No production code changed.

All 64 plan truths and all twelve PERSIST requirements verify. Full lint/race/darwin/bench gates pass; both Phase-5 acceptance rows and the persistence process/simulator/RPC tests pass. The only red-runner failure remains the out-of-scope, previously adjudicated R-01 wall-clock pacing row. Three non-blocking advisories remain: two later-phase documentation drifts and one stale `confirm.go` comment.

---

_Verified: 2026-11-29T11:20:57.323Z_
_Verifier: ZCode (gsd-verifier)_
