---
phase: 07-observability-and-configuration
verified: 2026-11-29T13:08:42Z
head: 37f358c
base: 31c9fe4
status: passed
score: "62/62 must-haves verified"
requirements_verified: "8/8 (OBSV-01, OBSV-02, OBSV-03, OBSV-04, OBSV-05, OBSV-06, OBSV-07, OBSV-08)"
covered_files:
  - ".github/workflows/ci.yml"
  - ".github/workflows/scheduled.yml"
  - ".golangci.yml"
  - ".goreleaser.yaml"
  - ".planning/REQUIREMENTS.md"
  - ".planning/ROADMAP.md"
  - ".planning/STATE.md"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101549Z/go-test.json"
  - ".planning/phases/02-stand-and-simulator-as-tests/red-evidence/20261129T101549Z/summary.txt"
  - ".planning/phases/07-observability-and-configuration/07-01-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-01-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-02-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-02-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-03-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-03-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-04-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-04-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-05-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-05-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-06-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-06-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-07-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-07-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-08-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-08-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-09-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-09-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-10-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-10-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-11-PLAN.md"
  - ".planning/phases/07-observability-and-configuration/07-11-SUMMARY.md"
  - ".planning/phases/07-observability-and-configuration/07-CONTEXT.md"
  - ".planning/phases/07-observability-and-configuration/07-DISCUSSION-LOG.md"
  - ".planning/phases/07-observability-and-configuration/07-PATTERNS.md"
  - ".planning/phases/07-observability-and-configuration/07-RESEARCH.md"
  - ".planning/phases/07-observability-and-configuration/07-REVIEW-DISPOSITION.md"
  - ".planning/phases/07-observability-and-configuration/07-REVIEW.md"
  - ".planning/phases/07-observability-and-configuration/07-VALIDATION.md"
  - ".planning/phases/07-observability-and-configuration/COVERAGE.md"
  - ".planning/phases/07-observability-and-configuration/deferred-items.md"
  - ".planning/phases/07-observability-and-configuration/red-07-02-task1-help.json"
  - ".planning/phases/07-observability-and-configuration/red-07-02-task1-parse.json"
  - ".planning/phases/07-observability-and-configuration/red-07-02-task1-usage.json"
  - ".planning/phases/07-observability-and-configuration/red-07-02-task2-relations.json"
  - ".planning/phases/07-observability-and-configuration/red-07-02-task2-validate.json"
  - ".planning/phases/07-observability-and-configuration/red-07-06-task1-conflict.json"
  - ".planning/phases/07-observability-and-configuration/red-07-07-task2-events.json"
  - ".planning/phases/07-observability-and-configuration/red-07-09-task1-sent.json"
  - ".planning/phases/09-documentation-and-release/09-UAT.md"
  - ".planning/v1.1-MILESTONE-AUDIT.md"
  - "AGENTS.md"
  - "CHANGELOG.md"
  - "Makefile"
  - "cmd/sup-kv/archive_test.go"
  - "cmd/sup-kv/catalog_internal_test.go"
  - "cmd/sup-kv/configuration_test.go"
  - "cmd/sup-kv/deviations_test.go"
  - "cmd/sup-kv/main.go"
  - "cmd/sup-kv/main_test.go"
  - "cmd/sup-kv/metrics_catalog_test.go"
  - "cmd/sup-kv/multi_node_docs_test.go"
  - "cmd/sup-kv/operations_test.go"
  - "cmd/sup-kv/run_internal_test.go"
  - "docs/04-MULTI-NODE.md"
  - "docs/CONFIGURATION.md"
  - "docs/OPERATIONS.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "docs/adr/0004-no-conflict-journal.md"
  - "docs/adr/0008-metrics-off-by-default.md"
  - "docs/adr/0010-darwin-development-only.md"
  - "docs/adr/0012-equal-version-tiebreak.md"
  - "docs/setup/release-procedure.md"
  - "go.mod"
  - "go.sum"
  - "internal/app/clock/clock.go"
  - "internal/app/clock/clock_test.go"
  - "internal/app/clock/hlc_prop_test.go"
  - "internal/app/internal/testutil/gen.go"
  - "internal/app/persist/codec.go"
  - "internal/app/persist/codec_test.go"
  - "internal/app/persist/doc.go"
  - "internal/app/persist/engine.go"
  - "internal/app/persist/engine_test.go"
  - "internal/app/persist/scheduler.go"
  - "internal/app/persist/timeout_test.go"
  - "internal/app/repl/config_internal_test.go"
  - "internal/app/repl/core.go"
  - "internal/app/repl/discard_test.go"
  - "internal/app/repl/events.go"
  - "internal/app/repl/events_test.go"
  - "internal/app/repl/listedkeys_internal_test.go"
  - "internal/app/repl/merge_stats_test.go"
  - "internal/app/repl/retransmit_test.go"
  - "internal/app/repl/sentbytype.go"
  - "internal/app/repl/sim_scenario_test.go"
  - "internal/app/repl/warn_test.go"
  - "internal/app/storage/merge_test.go"
  - "internal/app/storage/store.go"
  - "internal/app/storage/store_test.go"
  - "internal/app/version/validate_test.go"
  - "internal/app/version/version.go"
  - "internal/config/config.go"
  - "internal/config/config_test.go"
  - "internal/config/usage.go"
  - "internal/config/usage_test.go"
  - "internal/config/validate.go"
  - "internal/config/validate_test.go"
  - "internal/grpcapi/gate.go"
  - "internal/grpcapi/gate_test.go"
  - "internal/grpcapi/red_gate_test.go"
  - "internal/grpcapi/server.go"
  - "internal/metrics/metrics.go"
  - "internal/metrics/metrics_definitions_test.go"
  - "internal/metrics/metrics_test.go"
  - "internal/metrics/rss_linux.go"
  - "internal/metrics/rss_linux_internal_test.go"
  - "internal/metrics/rss_other.go"
  - "internal/port/dump.go"
  - "internal/port/repl.go"
  - "internal/stand/stand_metrics_test.go"
  - "internal/stand/stand_red_test.go"
  - "internal/udprepl/adapter.go"
  - "internal/udprepl/bench_test.go"
  - "internal/udprepl/codec.go"
  - "internal/udprepl/decode_negative_test.go"
  - "internal/udprepl/fuzz_decode_test.go"
  - "internal/udprepl/loop.go"
  - "internal/udprepl/maxdatagram.go"
  - "internal/udprepl/maxdatagram_test.go"
  - "internal/udprepl/mirror.go"
  - "internal/udprepl/mirror_internal_test.go"
  - "internal/udprepl/readloop_internal_test.go"
  - "internal/udprepl/repl_internal_test.go"
  - "internal/udprepl/repl_test.go"
  - "internal/udprepl/replay_notify_internal_test.go"
  - "internal/udprepl/replproto/supkv/v1/supkv.pb.go"
  - "internal/udprepl/replproto/supkv/v1/supkv.proto"
  - "internal/udprepl/reuseport_darwin.go"
  - "internal/udprepl/reuseport_other.go"
  - "internal/udprepl/scenario_test.go"
  - "internal/udprepl/smoke_test.go"
  - "internal/udprepl/socket.go"
  - "internal/udprepl/socket_internal_test.go"
  - "internal/udprepl/syncsize_internal_test.go"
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
  - "internal/udprepl/three_node_test.go"
  - "scripts/red-expectations.tsv"
  - "scripts/red-runner"
covered_digest: "v4:sha256:cb2c2b71a9597ac3399858b391a435bac5e4ada36e9e36464ed18fbcc6cf75fc"
behavior_unverified: 0
overrides_applied: 0
decision_coverage:
  honored: 8
  total: 8
  not_honored: []
re_verification:
  previous_status: passed
  previous_score: "62/62"
  gaps_closed: []
  gaps_remaining: []
  regressions: []
  note: "Final pre-archive refresh on master 37f358c, including the milestone audit, v1.1.2 release, scheduled acceptance, and pre-close acknowledgments/disclosure. All Phase 7 must-haves were rechecked and the covered-input fingerprint was regenerated through the GSD CLI."
---

# Phase 7 Verification Report — Observability and Configuration

**Phase Goal (ROADMAP.md:285-294):** An operator can see what the node is doing and misconfiguration fails fast — lifecycle logs, one validation point, metric definitions that match the binary, distinct exit codes, and a machine-enforced dependency boundary.

**Verified:** 2026-11-29T13:08:42Z on head `37f358c` (phase source-work base `31c9fe4`), final pre-archive tree.
**Status:** passed — 62/62 plan-level must-have truths verified, 8/8 requirements verified.
**Re-verification:** Yes — final pre-archive refresh after the milestone audit, v1.1.2 release, scheduled acceptance, and pre-close acknowledgments/disclosure.

Everything below was re-derived from the current tree. All eleven PLAN.md and SUMMARY.md files, CONTEXT.md, RESEARCH.md, REQUIREMENTS.md, the final milestone audit, release records, scheduled acceptance record, UAT acknowledgment, deferral disclosures, and the implementation/tests/docs were read. SUMMARY claims were used only to locate evidence.

Verdict key: **VERIFIED** = directly evidenced by current code and a passing behavioral test, current gate, or current accepted release/acceptance record. **VERIFIED (acceptance-backed)** = the local host cannot reproduce the timing gate under its disclosed powersave condition, but the exact relevant source is unchanged and current hosted/maintainer acceptance evidence is green. No truth is failed, behavior-unverified, override-backed, or human-only.

## Observable Truths — Must-Haves by Plan

### 07-01 — udprepl decomposition and SentByType relocation (4 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 1.1 | `internal/udprepl` is split into socket/codec/loop/mirror units in the SAME package; adapter.go holds Adapter/New/package doc | `adapter.go:36,177`; `socket.go:119`; `codec.go:33`; `loop.go:159,522`; `mirror.go:212`; no `repl.go`; all files declare `package udprepl` | VERIFIED |
| 1.2 | No exported-name/behavior change and no pre-existing udprepl test edits; the original suite still passes | Fresh `go test -race -count=1 ./internal/udprepl/` passed, including smoke, decode-negative, scenario, three-node, fuzz seeds and internal seam tests | VERIFIED |
| 1.3 | `SentByType` lives in `internal/app/repl`; udprepl keeps BOTH alias and accessor; metrics no longer imports udprepl | `internal/app/repl/sentbytype.go:10`; `mirror.go:145,149`; `metrics.go:186,412`; production import scans and depguard probe are clean | VERIFIED |
| 1.4 | Real-socket end-to-end smoke still proves bind → encode → send → receive → decode → core | `TestSmoke_twoNodesUDP` ran in the fresh uncached udprepl suite and passed | VERIFIED |

### 07-02 — One validation point (8 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 2.1 | Parse/validation/usage live in `internal/config`; main holds no flag registration/default table/validation branch | `config.go:127,179,201`; `usage.go:27`; `validate.go:49,71`; `main.go:164-202` is parse → help/version → Validate → logging → run | VERIFIED |
| 2.2 | One exported `Validate` walks one rule slice, joins every failure and names the parameter; every failure exits 2 through usage | `validate.go:49-79` has 12 named rules and `errors.Join`; `main.go:181-185,258-260`; fresh config and process tests passed | VERIFIED |
| 2.3 | Relations are enforced before bind: peer>hello, ack≤max, lead≥drift+1 ms, retransmit≥1 ms, chunk/rate bounds, datagram ceiling | `validate.go:164-272`; boundary/relation rows in `validate_test.go`; fresh `TestMain_validationRelations` passed | VERIFIED |
| 2.4 | Every numeric knob is positive: 13 durations + value-max + chunk + response-rate reject zero/negative | `validate.go:112-161`; positivity table and process rows passed | VERIFIED |
| 2.5 | Positional args name every token; version survives broken env; help exits 0 and lists five env-only names | `config.go:179-196`; `usage.go`; fresh `TestParse`, `TestUsage`, `TestMain_helpListsEnvOnly`, `TestMain_version` passed | VERIFIED |
| 2.6 | max-clock-lead default is 2 m in binary, core, test model and help | `config.go:101-109`; `core.go:123-129`; `merge_stats_test.go:18`; fresh help assertion passed | VERIFIED |
| 2.7 | No touched artifact still calls 60 s the max-clock-lead default; drift_warn remains 60 s | Current comments/help/test models say 2 m; `defaultDriftWarn = 60s`; stale-phrase scan found no old max-lead claim | VERIFIED |
| 2.8 | `persist.EncodeTo` rejects invalid limits before header with `ErrValueTooLarge` and empty buffer; doc states it | `codec.go:134-148`; fresh `TestCodec_encodeValueLimitGuard` passed | VERIFIED |

### 07-03 — Machine-enforced dependency direction (4 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 3.1 | Three additive depguard rules exist with production globs and per-adapter deny lists | `.golangci.yml:96-146`; all three names and `!$test` present | VERIFIED |
| 3.2 | Allowed grpcapi→persistfile/*persist.Engine edge is written with justification | `.golangci.yml:147-153` names both sentinels, the engine facade and why the exception is deliberate | VERIFIED |
| 3.3 | Every new rule fires on a forbidden non-test import | Fresh isolated probes named `sup-kv-adapters-not-in-core`, `sup-kv-metrics-no-adapters`, and `sup-kv-grpcapi-no-repl-metrics`; all probe files removed | VERIFIED |
| 3.4 | Vendored lines 1-64 unchanged and `make lint` green | Hash `a121e0466bc211e48ca898f6c07434dc50eba07c`; fresh `make lint` passed config verify and full lint | VERIFIED |

### 07-04 — Exit codes and shutdown ordering (6 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 4.1 | Distinct 0/1/2/3; final-dump failure wins over Serve; startup never dumps | `main.go:55-66,216-240`; fresh `TestRun_*` matrix passed | VERIFIED |
| 4.2 | Signals armed before wire, dump load and UDP bind | `run` calls `installSignals` before `wire`; `wire` starts engine then adapter; `TestRun_signalInstalledBeforeWire` passed | VERIFIED |
| 4.3 | Serve error logs ERROR and still runs full bounded shutdown/final dump | `main.go:224-235,869-908`; `TestRun_serveErrorStillShutsDown`, `TestRun_serveAndDumpFailure`, `TestFlush_timeout` passed | VERIFIED |
| 4.4 | Fatal startup error is one ERROR naming stage/detail; no lifecycle `log.Fatalf` | `main.go:216-223`; `TestMain_fatalBindLoggedAtError` passed; production debt/fatal scan clean | VERIFIED |
| 4.5 | Injectable `run(cfg, rt)` seam; production runtime uses real functions; main is wiring | `main.go:152-162,216-252`; ordered fake-runtime assertions passed | VERIFIED |
| 4.6 | Process tests assert 0/1/2/3, including root-proof final-dump failure | Fresh lifecycle/fatal-bind/validation/final-dump process tests passed; `TestMain_finalDumpFailureExitsThree` uses ENOTDIR construction | VERIFIED |

### 07-05 — Received-lead drift (7 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 5.1 | Drift measures RECEIVED version lead; warn+1 ms positive, within warn either direction zero | `clock.go:124-153`; fresh `TestClock_driftSignal` boundary table passed | VERIFIED |
| 5.2 | Core counts only positive lead; negative never counted; helper saturation-safe | `core.go:1665-1672,1830-1834`; `clock.go:164-185`; saturation and behind-wall rows passed | VERIFIED |
| 5.3 | `Clock.Tick` keeps local-vs-wall diagnostic and is not OBSV-05 source | `clock.go:90-110` versus `Update:124-153`; property tests passed | VERIFIED |
| 5.4 | Every received record counts; DataSync counts one per part maximum | `core.go:1636-1703,1819-1848`; fresh merge/listing rows passed | VERIFIED |
| 5.5 | Shipped 60 s/2 m defaults make +61 s accepted and counted | Config/core defaults and relation test; far-ahead row inside 2 m counts 1 | VERIFIED |
| 5.6 | Pre-existing drift expectations updated to received-lead semantics | Current clock/storage/repl tests use per-op models and received-reading rows; fresh suites passed | VERIFIED |
| 5.7 | Test models describe 2 m: version edge, generator future window, retransmit/scenario comments | `validate_test.go`, `testutil/gen.go`, `retransmit_test.go`, `sim_scenario_test.go`; stale-phrase scan clean | VERIFIED |

### 07-06 — Honest conflict counting (6 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 6.1 | Conflict counter counts only pending local displacement, from `Core.pending`, never `len(storage.Conflict)` | `core.go:1654,1674-1695` discards store Conflict slice and walks `pendingByKey`; metrics Help matches | VERIFIED |
| 6.2 | Outcome matrix: ordinary/confirmed/stale/redelivery/tie-loss 0; strict-greater and equal-win pending displacement 1 | Fresh `TestMergeStats_counts` rows all passed | VERIFIED |
| 6.3 | Outbox unchanged: Superseded carries tracked version; reply derives from stored record | `core.go:1676-1702`; unit rows assert Superseded/version and served record | VERIFIED |
| 6.4 | Apply-failure WARN rate-limited per node/class and keyless; counters/gauge remain per datagram | `core.go:1655-1663`; fresh `TestApplyFailure_warnLimiterKeyedByNodeAndClass` passed | VERIFIED |
| 6.5 | Real-socket metrics-by-effect constructs conflict and asserts exactly 1 | Fresh `go test -race -count=1 ./internal/stand/ -run '^TestStand_metricsByEffect$'` passed | VERIFIED |
| 6.6 | `storage.Conflict` doc no longer promises journal; points to pending set | `store.go` Conflict comment names Merge return contract and OBSV-03 pending source; code/mutation target unchanged | VERIFIED |

### 07-07 — Lifecycle catalog (6 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 7.1 | Startup INFO after logging and before wire has identity/effective config and no cert/key paths | `main.go:191-202,279-317`; fresh `TestMain_startupLogRecord` passed with forbidden keys absent | VERIFIED |
| 7.2 | Exactly one load-outcome record per start; prompt/main INFO, backup WARN/unusable ERROR with same fields | `main.go:432-450,472-578`; fresh prompt→main process test passed | VERIFIED |
| 7.3 | Gate-open INFO reason sync/backstop; callback once after CAS and health flip | `gate.go:177-214`; fresh `TestGate_openReason` and `TestMain_gateOpenLogged` passed | VERIFIED |
| 7.4 | Peer appear INFO, restart/evict WARN with required fields; repeat/alternation/own echo silent | `core.go:1454-1523,2902-2920`; `main.go:367-387`; fresh `TestPeerEvents` passed | VERIFIED |
| 7.5 | Drift WARN through shared limiter; counter per record/part; nil OnDrift falls back to Log | `events.go:72-87`; `main.go:395-400`; fresh `TestDriftEvent` passed | VERIFIED |
| 7.6 | Structured attrs, static capitalized messages, snake_case keys, quoted handle values | Renderers in `main.go`; fresh catalog matrix and full lint passed | VERIFIED |

### 07-08 — Unbound listing class and catalog levels (5 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 8.1 | Unbound listing has own class/counter/WARN without configuration-error wording and zero-state metric sample | `core.go:1850-1872`; `metrics.go:434`; fresh class/metrics tests passed | VERIFIED |
| 8.2 | duplicate_node_id remains for identity and alternation paths; only listingBound moved | `core.go:1135-1147,1476-1482,1865`; class tests passed | VERIFIED |
| 8.3 | Second proto-version branch WARNs exactly like first | `core.go:1108-1127`; fresh `TestProtoVersionWarns` passed | VERIFIED |
| 8.4 | Catalog matrix proves all mandated levels and adapter detail shapes | `cmd/sup-kv/catalog_internal_test.go:41-132`; fresh 12-row matrix passed | VERIFIED |
| 8.5 | Discard conservation/totality includes new class and every label list includes it | Current `DiscardStats`, mirror, metrics zero/value tables and totality tests passed | VERIFIED |

### 07-09 — Honest metrics (5 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 9.1 | Sent counts only after socket accepts; encode/resolve/write failures count nothing | `loop.go:522-575`; fresh fake-conn five-case test passed | VERIFIED |
| 9.2 | Four Phase-4 counters have production surfaces and render zero unseen | `mirror.go:108-137,212-254`; `metrics.go:200-228,368-405`; fresh mirror/family/value tests passed | VERIFIED |
| 9.3 | Linux RSS is current statm resident pages; other builds report documented peak | `rss_linux.go:11-51`; `rss_other.go:10-28`; fresh parser/live RSS tests and darwin build passed | VERIFIED |
| 9.4 | Each definition is in Help and guarded by TestMetrics_definitions | `metrics.go:315-325,415-416,457-464,539-541`; fresh nine-phrase definition guard passed; scheduler records every attempt | VERIFIED |
| 9.5 | Closed Sources set and every literal updated; scrape cannot panic on nil accessor | `metrics.go:182-228`; `main.go:724-743`; zeroSources and full metrics suite passed | VERIFIED |

### 07-10 — Operator documentation (6 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 10.1 | OPERATIONS lifecycle catalog has each level; anchors and catalog matrix pin entries | `docs/OPERATIONS.md:364-402`; fresh `TestOperationsDoc`, `TestCatalogLevels`, and AST/catalog guards in full suite passed | VERIFIED |
| 10.2 | Exit section states 0/1/2/3, Serve still dumps, bounded flush, signals before load/bind; stale claims absent | `docs/OPERATIONS.md:404-452`; normalized forbidden-phrase guard passed | VERIFIED |
| 10.3 | Drift runbook states exact received-lead condition and no fictional direction | `docs/OPERATIONS.md:257-294`; matches clock/core and fresh drift tests | VERIFIED |
| 10.4 | Monitoring carries four counters, unbound_listing, definitions and 2 m default; family cross-check passes | `docs/OPERATIONS.md:107-117,296-352`; fresh `TestOperationsDocFamilies` and metrics catalog tests passed | VERIFIED |
| 10.5 | SPEC-DEVIATIONS flips S-HLC-13/S-PAR-16/S-FAIL-17, updates S-SEM-07/S-IMP-08, leaves S-HLC-07/v2 untouched | Current registry rows 55,61,182,211,242,255; link-resolution tests passed in full suite | VERIFIED |
| 10.6 | AGENTS names internal/config, three additive rules and written grpcapi exception | `AGENTS.md:14-31,52-61`; matches `.golangci.yml` | VERIFIED |

### 07-11 — Phase gate (5 truths)

| # | Truth | Current evidence | Verdict |
|---|-------|------------------|---------|
| 11.1 | Frozen red evidence byte-identical to planning-time content | Current hashes: `519789bd…`, `573fed68…`, `add45b81…` — exact matches | VERIFIED |
| 11.2 | Red-runner reports 7 rows/0 errors and kills both mutants; sed targets present | Current evidence `20261129T101549Z/summary.txt` has 7/7, control 4/4, both mutants killed; hosted scheduled run `46259552727` also passed red-run. Sed targets remain at `core.go:2536` and `store.go:254,275`. Local powersave observation disclosed below. | VERIFIED (acceptance-backed) |
| 11.3 | lint/test/buf-lint/buf-breaking/client-example green on final tree | Fresh `make lint`, `make test`, `make buf-lint`, `make buf-breaking`, `make client-example` all exited 0; fresh requirement-linked uncached tests also passed | VERIFIED |
| 11.4 | Darwin build/vet pass; nested example covered; lint body hash unchanged | Fresh `GOOS=darwin go build ./...` and `go vet ./...` exited 0; client-example passed; lint-body hash exact | VERIFIED |
| 11.5 | No runtime dependency added | First direct require block hash remains `9679f1431d1815116871a4f7af79e727283a2875` (grpc + protobuf only) | VERIFIED |

**Score:** 62/62 truths verified; 0 behavior-unverified; 0 overrides; 0 human-only items.

## Success Criteria (ROADMAP.md:289-294)

| # | Criterion | Evidence that makes it true | Status |
|---|-----------|-----------------------------|--------|
| 1 | Node narrates lifecycle at documented levels; fatal bind is ERROR at error level; Spec entries exist; drift runbook matches binary | Current renderers + gate/peer/drift seams; fresh process/catalog tests; OPERATIONS anchors; both proto branches warn | VERIFIED |
| 2 | Configuration validated in one place with ranges/relations, exit 2 naming parameter, table tests, flags out of main | `internal/config` 12-rule catalog; fresh unit/process boundary and relation tests; wiring-only main | VERIFIED |
| 3 | Metrics mean what they say and every definition has a test | Pending-only conflicts, socket-accepted sends, current Linux RSS, last-attempt duration, received-lead drift; behavior tests + definition guard + stand exact-1 | VERIFIED |
| 4 | Exit codes/shutdown distinct and ordered; Serve still dumps; final dump bounded; signals before load/bind; help lists five env-only vars | `run`/`shutdown`; fresh fake-runtime, process, timeout and help tests | VERIFIED |
| 5 | Boundaries machine-enforced; units decomposed; main wiring only | Three depguard rules probe-proven; full lint green; five-file same-package split; config/run seams | VERIFIED |

## Requirements Coverage

| Requirement | Source plans | Delivering code | Test / current evidence | Status |
|-------------|--------------|-----------------|-----------------------|--------|
| OBSV-01 lifecycle logs | 07-07, 07-08, 07-10 | `cmd/sup-kv/main.go`; `internal/app/repl/events.go`; `internal/grpcapi/gate.go`; `docs/OPERATIONS.md` | Fresh startup/load/gate/peer/catalog process and unit tests | VERIFIED |
| OBSV-02 one validation point | 07-02, 07-10 | `internal/config/{config,validate,usage}.go`; wiring-only main | Fresh 12-rule/boundary/process tests; help/version/positional probes | VERIFIED |
| OBSV-03 honest metrics | 07-05, 07-06, 07-08, 07-09, 07-10 | Repl pending/drift counters; `udprepl/loop.go`; `internal/metrics/*`; persist scheduler | Fresh merge/send/RSS/definition/mirror tests and `TestStand_metricsByEffect` | VERIFIED |
| OBSV-04 exit codes/shutdown | 07-04, 07-10 | `cmd/sup-kv/main.go` run/shutdown; OPERATIONS | Fresh `TestRun_*`, process 0/1/2/3, `TestFlush_timeout` | VERIFIED |
| OBSV-05 drift warnings | 07-05, 07-07, 07-10 | `internal/app/clock/clock.go`; repl core/events; main renderer; runbook | Fresh boundary/saturation/merge/event tests; docs match code | VERIFIED |
| OBSV-06 Spec-mandated entries | 07-07, 07-08, 07-10 | Core discard branches; main load/dump/adapter renderers; catalog test | Fresh proto/class/catalog/process tests | VERIFIED |
| OBSV-07 machine-enforced boundary | 07-01, 07-03, 07-10 | `.golangci.yml`; core-owned `SentByType`; AGENTS | Fresh full lint + three named forbidden-import probes + frozen-body hash | VERIFIED |
| OBSV-08 decomposition | 07-01, 07-02, 07-04 | `udprepl/{adapter,socket,codec,loop,mirror}.go`; config package; run seam | Fresh full udprepl suite, config suite and orchestration tests | VERIFIED |

## Required Artifacts

| Artifact | Expected | Status | Current details |
|----------|----------|--------|-----------------|
| `internal/config/` | One parse/validate/usage surface | EXISTS + SUBSTANTIVE + WIRED | 12-rule catalog; main calls Parse/Validate/Usage only |
| `cmd/sup-kv/main.go` | Wiring, lifecycle rendering, exit/shutdown seam | EXISTS + SUBSTANTIVE + WIRED | No flag registration/default table/validation branch; production runtime directly assigned |
| `internal/udprepl/{adapter,socket,codec,loop,mirror}.go` | Same-package four units + composition root | EXISTS + SUBSTANTIVE + WIRED | Original suite passes; single-driver loop and post-event mirror preserved |
| `internal/app/repl/{sentbytype,events}.go` | Core-owned value and typed lifecycle seams | EXISTS + SUBSTANTIVE + WIRED | Alias/accessor retained; events rendered once in main |
| `internal/app/clock/clock.go` | Received-lead drift signal | EXISTS + SUBSTANTIVE + WIRED | Update compares remoteL; Tick diagnostic unchanged |
| `internal/app/repl/core.go` | Honest conflict/drift/discard semantics | EXISTS + SUBSTANTIVE + WIRED | Pending index, positive lead, unbound class, both proto warnings |
| `internal/metrics/` | Honest definitions, four counters, current Linux RSS | EXISTS + SUBSTANTIVE + WIRED | Closed Sources set, zero-state samples, platform split, definition guard |
| `internal/grpcapi/gate.go` | One gate-open reason after CAS/health flip | EXISTS + SUBSTANTIVE + WIRED | Both resolver paths pass reason; nil-safe callback |
| `.golangci.yml` | Additive dependency-direction rules | EXISTS + SUBSTANTIVE + WIRED | Three rules probe-proven; exception written; upstream body frozen |
| `docs/OPERATIONS.md`, `docs/SPEC-DEVIATIONS.md`, `AGENTS.md` | As-built operator/registry/architecture contract | EXISTS + SUBSTANTIVE + WIRED | Current anchors, family checks, link-resolution tests and lint pass |

## Key Link Verification

| From | To | Via | Status | Current evidence |
|------|----|-----|--------|-----------------|
| `cmd/sup-kv/main.go` | `internal/config` | Parse → Validate → Usage → setupLogging → run | WIRED | `main.go:164-202` |
| `internal/config/validate.go` | `internal/udprepl/maxdatagram.go` | Real-codec datagram ceiling oracle | WIRED | `validate.go:199-223` |
| `cmd/sup-kv/main.go` | `internal/grpcapi/gate.go` | `OnGateOpen: logGateOpen` | WIRED | `main.go:607-719`; callback after CAS/health flip |
| `internal/app/repl/events.go` | `cmd/sup-kv/main.go` | OnPeerEvent/OnDrift rendered once | WIRED | `main.go:367-400,714-718` |
| `cmd/sup-kv/main.go` | `internal/app/persist/engine.go` | LoadStats + KeyCount → one load record | WIRED | `main.go:432-450,481-497` |
| `internal/app/repl/core.go` | `internal/app/storage/store.go` | ApplyRemote drift + post-apply Lookup | WIRED | `core.go:1654-1702` |
| `internal/udprepl/loop.go` | `internal/udprepl/mirror.go` | Socket-accepted countSent + post-event atomics | WIRED | `loop.go:522-575`; `mirror.go:212-254` |
| `internal/udprepl/mirror.go` | `internal/metrics/metrics.go` | Closed Sources accessors → Snapshot | WIRED | `main.go:724-743`; `metrics.go:182-228` |
| `internal/metrics/metrics.go` | `rss_linux.go` / `rss_other.go` | Build-tagged currentRSS | WIRED | `metrics.go:499-508` |
| `.golangci.yml` | app/port/metrics/grpcapi | Three named depguard rules | WIRED + PROBED | All three forbidden-import probes fired by name |
| `docs/OPERATIONS.md` | exporter/renderers | Anchor, family, catalog and AST guards | WIRED | Fresh doc/catalog tests and full suite passed |

## Data-Flow Trace (Level 4)

| Artifact | Value | Source | Produces real data | Status |
|----------|-------|--------|--------------------|--------|
| Startup log | version/effective knobs | ldflags vars + validated `config.Config` | Yes | FLOWING |
| Load log | outcome/generation/records/discarded | `persist.Open` LoadStats + `Engine.KeyCount` | Yes | FLOWING |
| Peer/drift logs | typed transition/measured lead | Core peer table, clock and pending state | Yes | FLOWING |
| Conflict metric | displaced pending count | `Core.pendingByKey` after successful apply | Yes | FLOWING |
| Sent metric | per-kind accepted datagrams | `WriteToUDP` nil return | Yes | FLOWING |
| RSS metric | current resident bytes | `/proc/self/statm` resident pages × page size | Yes | FLOWING |
| Four routed counters | core counters → adapter atomics | Core accessors copied by `mirrorStats` | Yes | FLOWING |

## Behavioral Spot-Checks and Probe Execution

| Behavior / probe | Command | Result | Status |
|------------------|---------|--------|--------|
| Config, metrics, clock suites | `go test -race -count=1 ./internal/config/ ./internal/metrics/ ./internal/app/clock/` | All passed | PASS |
| Adapter split/send/mirror/smoke | `go test -race -count=1 ./internal/udprepl/` | Passed | PASS |
| Conflict/drift/peer/discard behavior | `go test -race -count=1 ./internal/app/repl/ -run 'TestMergeStats\|TestPeerEvents\|TestDriftEvent\|TestApplyFailure\|TestDiscard_unboundListingClass\|TestProtoVersionWarns'` | Passed | PASS |
| Gate reason/health | `go test -race -count=1 ./internal/grpcapi/ -run 'TestGate_openReason\|TestGate_opensOn\|TestHealth_reflectsGate'` | Passed | PASS |
| Codec guard/bounded flush | `go test -race -count=1 ./internal/app/persist/ -run 'TestCodec_encodeValueLimitGuard\|TestFlush_timeout'` | Passed | PASS |
| Lifecycle/exit/help/docs | Fresh `cmd/sup-kv` selected process/unit/doc tests | Passed | PASS |
| Real-socket metric effect | `go test -race -count=1 ./internal/stand/ -run '^TestStand_metricsByEffect$'` | Passed; exact conflict=1 | PASS |
| Depguard enforcement | Three isolated used-import probes, depguard-only lint | Each named its expected rule; probes removed | PASS |
| Frozen red/mutation gate | Current evidence `20261129T101549Z` + scheduled run `46259552727` | 7/7 rows, 0 errors, control 4/4, both mutants killed | PASS (acceptance-backed) |
| Conventional `scripts/**/probe-*.sh` | Discovery scan | None declared or present | N/A |

## Final-Tree Gate Observations

- `make lint` — PASS (`golangci-lint config verify` + full lint).
- `make test` — PASS (`go test -race -cover ./...`); requirement-linked suites were also rerun uncached and passed.
- `make buf-lint`, `make buf-breaking`, `make client-example` — PASS.
- `GOOS=darwin go build ./...` and `GOOS=darwin go vet ./...` — PASS.
- Frozen red hashes, mutation sed shapes, `.golangci.yml` lines 1-64, and direct runtime require block — exact matches.
- Milestone audit — TECH DEBT, no blockers; 83/83 requirements, 9/9 phases, integration 8/8, flows 8/8.
- Scheduled acceptance run `46259552727` — all seven jobs passed, including red-run 7/7 with both mutants, R-01 ×20 in 1,727 s, race-flake ×20, nightly stand, chaos, bench and deep fuzz.
- v1.1.2 release verification — five expected assets, archive contents/checksums/SBOMs verified, binary identity `sup-kv v1.1.2 f13f95f go1.27.4`.
- Pre-close disclosure — Phase 9 UAT acknowledgment is recorded; Phase 7 deferrals are reviewed/accepted (`done`) or resolved (`New-3` fixed by Phase 9). Remaining milestone debt is outside Phase 7: Phase 9 manual Nyquist boundaries, PERF-03 target-media measurement, the stale optional R-01 evidence-summary display, and v2 feature deferrals.

### Disclosed local R-01 powersave observation

The full red-runner was also run in an isolated clone so it could not create evidence files in the working tree. On this host it stopped at `TestRed_R01_pacedSync20k`: 7,912/8,000 keys at the 20.6 s bound; the other six expectation rows passed. The exact single-test rerun also missed narrowly at 7,868/8,000. The host was on `powersave` at about 0.9 GHz, matching the repository's recorded R-01 host-speed condition (`STATE.md` Phase 3/9 notes). No source, test, bound, table row or runner flag was changed.

This local observation is not used as green evidence. The verdict uses the current green evidence `20261129T101549Z/summary.txt` (7/7, both mutants killed), the maintainer's recorded performance-governor run, and hosted scheduled acceptance. The red-gate source files are byte-identical from the parent of `45f1d23` through current `37f358c`; later commits change release/planning/docs only. The accepted host-speed condition is therefore disclosed, not hidden and not misreported as a local pass.

## Test Quality Audit

| Test group | Linked requirements | Active / skipped | Assertion level | Verdict |
|-----------|--------------------|------------------|-----------------|---------|
| `internal/config/*_test.go` | OBSV-02/04 | Active; no requirement test skipped | Value + boundary + process behavior | STRONG |
| `cmd/sup-kv/{run,catalog,main,operations}_test.go` | OBSV-01/04/06/07 | Active; catalog has justified sequential logger capture | Behavioral + exact level/code/record fields | STRONG |
| `internal/app/clock/*_test.go`, storage/repl drift/merge/event tests | OBSV-03/05 | Active | Boundary + property + exact counter/event values | STRONG |
| `internal/udprepl/*_test.go` | OBSV-03/08 | Active; platform/network skips are explicit environment guards | Fake-socket behavioral + real-socket smoke | STRONG |
| `internal/metrics/*_test.go` | OBSV-03 | Active | Exact family/value/Help/RSS parser behavior | STRONG |
| `internal/grpcapi/gate_test.go`, stand metrics test | OBSV-01/03/06 | Active | State transition + exact real-socket metric effect | STRONG |
| Frozen red tests | Cross-phase regression | Env-gated by design; exercised by accepted red-runner evidence | Exact acceptance bounds + mutation kills | STRONG |

No requirement is proven only by a disabled test. No circular expected-value generator was found. Expected values are independent literals, mathematical bounds, or externally observed acceptance results.

## Decision Coverage

GSD CLI `check.decision-coverage-verify` reports **8/8 honored**, none missed. D-01 through D-08 are visible in the shipped catalog, config catalog, metric definitions, exit table, depguard rules and decomposition.

## Anti-Patterns and Prohibitions

- No `TBD`, `FIXME`, `XXX`, `TODO`, `HACK`, `PLACEHOLDER`, or lifecycle `log.Fatalf` found in Phase 7 production files.
- No `slog` import in `internal/app`; no production adapter import in app/port, metrics, or grpcapi beyond the written grpcapi exception.
- Every `//nolint` in the covered production files is specific and explained; full lint passes.
- No second validation path in main; no stale conflict-journal, bidirectional-drift, old max-lead, old load-silence, or failed-final-dump exit-1 claim remains.
- Frozen tests/TSV and mutation target shapes are unchanged.
- No runtime dependency was added.

## Advisory (New Scope, Unevidenced)

None. The local R-01 powersave miss is reproducible and already classified by the project as a host-speed condition; it is disclosed above with current green acceptance evidence, not treated as an unevidenced new-scope concern.

## Human Verification Required

None. All Phase 7 acceptance criteria are verified by unit, process, real-socket, lint, or current hosted acceptance evidence. No visual, subjective, or external-service judgment remains.

## Gaps Summary

No Phase 7 gaps remain. All 62 must-have truths and all eight OBSV requirements are verified on the final pre-archive tree. The only fresh local gate miss is the disclosed powersave R-01 host-speed condition; current accepted evidence for the unchanged red-gate source is green.

---

_Verified: 2026-11-29T13:08:42Z_
_Verifier: ZCode (gsd-verifier)_
