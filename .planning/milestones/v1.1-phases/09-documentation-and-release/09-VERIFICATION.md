---
phase: 09-documentation-and-release
verified: 2026-11-29
status: passed
score: "10/10 requirements, all Phase 9 must-haves, milestone integration, and v1.1.2 artifacts verified"
covered_files:
  - ".claude/CLAUDE.md"
  - ".github/dependabot.yml"
  - ".github/workflows/ci.yml"
  - ".github/workflows/release.yml"
  - ".github/workflows/scheduled.yml"
  - ".goreleaser.yaml"
  - ".planning/PROJECT.md"
  - ".planning/REQUIREMENTS.md"
  - ".planning/ROADMAP.md"
  - ".planning/STATE.md"
  - ".planning/phases/03-transport/deferred-items.md"
  - ".planning/phases/04-protocol/deferred-items.md"
  - ".planning/phases/05-persistence/deferred-items.md"
  - ".planning/phases/06-api-and-semantics/deferred-items.md"
  - ".planning/phases/07-observability-and-configuration/deferred-items.md"
  - ".planning/phases/08-performance/08-VALIDATION.md"
  - ".planning/phases/09-documentation-and-release/09-01-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-01-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-02-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-02-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-03-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-03-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-04-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-04-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-05-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-05-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-06-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-06-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-07-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-07-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-08-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-08-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-09-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-09-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-10-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-10-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-11-PLAN.md"
  - ".planning/phases/09-documentation-and-release/09-11-SUMMARY.md"
  - ".planning/phases/09-documentation-and-release/09-CONTEXT.md"
  - ".planning/phases/09-documentation-and-release/09-REVIEW-DISPOSITION.md"
  - ".planning/phases/09-documentation-and-release/09-REVIEW-FIX.md"
  - ".planning/phases/09-documentation-and-release/09-REVIEW.md"
  - ".planning/phases/09-documentation-and-release/09-SECURITY.md"
  - ".planning/phases/09-documentation-and-release/09-UAT.md"
  - ".planning/phases/09-documentation-and-release/09-UI-REVIEW.md"
  - ".planning/phases/09-documentation-and-release/09-VALIDATION.md"
  - ".planning/v1.1-MILESTONE-AUDIT.md"
  - "AGENTS.md"
  - "CHANGELOG.md"
  - "CONTRIBUTING.md"
  - "Makefile"
  - "README.md"
  - "SECURITY.md"
  - "api/supkvapi/v1/supkvapi.proto"
  - "cmd/sup-kv/api_docs_test.go"
  - "cmd/sup-kv/architecture_test.go"
  - "cmd/sup-kv/archive_test.go"
  - "cmd/sup-kv/ci_docs_test.go"
  - "cmd/sup-kv/configuration_test.go"
  - "cmd/sup-kv/deployment_test.go"
  - "cmd/sup-kv/deviations_test.go"
  - "cmd/sup-kv/examples_test.go"
  - "cmd/sup-kv/metrics_catalog_test.go"
  - "cmd/sup-kv/multi_node_docs_test.go"
  - "cmd/sup-kv/operations_test.go"
  - "cmd/sup-kv/performance_test.go"
  - "cmd/sup-kv/proven_test.go"
  - "cmd/sup-kv/security_docs_test.go"
  - "cmd/sup-kv/simulator_docs_test.go"
  - "cmd/sup-kv/stack_audit_test.go"
  - "deploy/sup-kv.service"
  - "docs/04-MULTI-NODE.md"
  - "docs/API.md"
  - "docs/ARCHITECTURE.md"
  - "docs/CONFIGURATION.md"
  - "docs/DEPLOYMENT.md"
  - "docs/EXAMPLES.md"
  - "docs/FORMATS.md"
  - "docs/IDEA.md"
  - "docs/OPERATIONS.md"
  - "docs/PERFORMANCE.md"
  - "docs/SIMULATOR.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "docs/adr/0005-interface-closed-until-full-key-list.md"
  - "docs/adr/README.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/docs-audit.md"
  - "docs/setup/branch-protection.md"
  - "docs/setup/release-procedure.md"
  - "go.mod"
  - "internal/app/persist/codec.go"
  - "internal/app/persist/doc.go"
  - "internal/app/persist/formats_doc_test.go"
  - "internal/app/persist/loader.go"
  - "internal/app/repl/core.go"
  - "internal/app/repl/sim_scenario_test.go"
  - "internal/app/storage/doc.go"
  - "internal/app/storage/store.go"
  - "internal/app/version/version.go"
  - "internal/config/config.go"
  - "internal/config/usage.go"
  - "internal/config/validate.go"
  - "internal/grpcapi/list.go"
  - "internal/grpcapi/server.go"
  - "internal/grpcapi/watch.go"
  - "internal/metrics/metrics.go"
  - "internal/persistfile/snapshot.go"
  - "internal/udprepl/codec.go"
  - "internal/udprepl/replproto/supkv/v1/supkv.pb.go"
  - "internal/udprepl/replproto/supkv/v1/supkv.proto"
  - "internal/udprepl/reuseport_darwin.go"
  - "internal/udprepl/reuseport_other.go"
  - "internal/udprepl/socket.go"
covered_digest: "v4:sha256:3bb955f7a38468b0f642062a2e30a5c650225f68e5f49247d0b81981f5e27015"
overrides_applied: 1
overrides:
  - must_have: "09-08 macOS quickstart pair executes on macOS"
    reason: "The ratified option-b contract is a Linux-executed pair plus a marked darwin variant with a loud, named skip; native macOS broadcast was recorded as unable to deliver the topology. This verifier confirms the Linux blocks and the skip/disclosure, not a native macOS execution."
    accepted_by: "phase 9 locked decision / 09-VALIDATION.md"
    accepted_at: "2026-11-28"
---

# Phase 9: Documentation and Release — Verification Report

**Phase goal:** The documentation is the as-built contract and the milestone ships — every documented mismatch closed, every reference anchored to a test that exists, the deviation registry fully closed, and v1.1 released.

**Verified tree:** `master` at `37f358ceca66b15b23977972d9adbcb0cf46385a` (PR #50 merged), plus the current pre-close acknowledgment/disclosure edits in `.planning/STATE.md`, the Phase 3–7 deferred-item ledgers, and `09-UAT.md`. No source or release asset changed in this refresh.
**Published milestone patch:** annotated `v1.1.2` resolves to `f13f95fdf01b0217ba76a263e75dee4d740b6ebd`, an ancestor of `origin/master`; release workflow `46262169684` completed successfully.
**Verdict:** **passed.** All source/config gates, Phase 9 must-haves, registry/traceability checks, scheduled acceptance, and live v1.1.2 artifact checks pass. The milestone audit records 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 E2E flows, with only explicit tech debt and manual boundaries remaining.

## Goal Achievement

| Goal clause | Verdict | Evidence |
|---|---|---|
| Every documented mismatch M-01…M-52 closed | VERIFIED | 52 unique master assignments; all 52 present across summaries; v1.1.2 ships the full documentation set that closes the archived M-04 gap |
| Every reference anchored to a test that exists | VERIFIED | Registry gate resolved 736 path/symbol/file-and-test citations across 167 rows; independent named-test scan clean |
| Deviation registry fully closed | VERIFIED | 167 rows; zero unclosed status cells; 13 trace-matching headings pinned; every Links cell non-empty; full status grammar and malformed-payload controls pass |
| Documentation is the as-built contract | VERIFIED | Fresh doc-anchor, executable-block, byte-format, catalog, stack, architecture, multi-node, archive and release-body guards pass; all 31 archived non-binary files match the current tree |
| v1.1 released | VERIFIED | Live non-draft v1.1.2; five assets; two Linux archives; no darwin; exact 1,500-byte normalized body; binary prints `sup-kv v1.1.2 f13f95f go1.27.4` |
| Scheduled acceptance complete | VERIFIED | Workflow active; manual run `46259552727` completed all seven jobs successfully, including R-01 ×20 and deep fuzz |
| Pre-close acknowledgments/disclosure | VERIFIED | UAT passed and acknowledged; deferred ledgers marked reviewed/done; milestone audit and STATE disclose remaining tech debt without blockers |

No source/config, shipped-artifact, registry, traceability, or acceptance gap remains.

## Requirements Traceability

Every DOCS ID in `.planning/REQUIREMENTS.md` is declared by at least one Phase 9 plan. There are no undeclared plan IDs and no unaccounted requirement IDs. All ten checkboxes and traceability rows are Complete.

| Requirement | Declaring plans | Verdict | Evidence |
|---|---|---|---|
| DOCS-01 | 09-01…09-11 | VERIFIED | 52/52 M assignments; 167-row registry; zero unclosed rows; 736 resolving citations; v1.1.2 full-doc archives close M-04 |
| DOCS-02 | 09-01 | VERIFIED | 23 registered flags in help order; exact defaults/env twins; five env-only knobs; validation catalog and must-match list |
| DOCS-03 | 09-07 | VERIFIED | `[x]` and Complete; `09-07-SUMMARY.md` names DOCS-03; deployment guide/unit/CI/smoke/archive shipping verified |
| DOCS-04 | 09-05 | VERIFIED | 18 ordered S-FAIL rows; seven new runbooks plus clock drift; metric/label/log cells resolve; drift regimes corrected |
| DOCS-05 | 09-06 | VERIFIED | Seven proto RPCs in schema order; per-RPC error tables; Watch/latency/prefix/cache/consistency/client guidance |
| DOCS-06 | 09-02 | VERIFIED | Byte-identical live/empty examples; checksum recipe; DecodeStats coverage; envelope/CRC/version/manual-decoding prose |
| DOCS-07 | 09-05 | VERIFIED | Complete typed metrics reference; exact Go-AST log-literal/level equality; meanings match exporter HELP |
| DOCS-08 | 09-03, 09-04, 09-09, 09-11 | VERIFIED | Closed structured registry; stack audits; architecture package graph; six depguard IDs; ADR index |
| DOCS-09 | 09-05, 09-08 | VERIFIED under ratified option-b | Proven-claim and executable-doc guards; quoted SERVING waits; exact metric/default drift guards; Linux blocks pass |
| DOCS-10 | 09-03, 09-07, 09-08, 09-09, 09-10, 09-11 | VERIFIED | Contributor/security/architecture/ADR/simulator/release docs; hardware blocks; darwin demotion; scrub; ruleset command; v1.1.2 release |

### Plan frontmatter cross-reference

| Plan | Requirement IDs |
|---|---|
| 09-01 | DOCS-01, DOCS-02 |
| 09-02 | DOCS-01, DOCS-06 |
| 09-03 | DOCS-01, DOCS-08, DOCS-10 |
| 09-04 | DOCS-01, DOCS-08 |
| 09-05 | DOCS-01, DOCS-04, DOCS-07, DOCS-09 |
| 09-06 | DOCS-01, DOCS-05 |
| 09-07 | DOCS-01, DOCS-03, DOCS-10 |
| 09-08 | DOCS-01, DOCS-09, DOCS-10 |
| 09-09 | DOCS-01, DOCS-08, DOCS-10 |
| 09-10 | DOCS-01, DOCS-10 |
| 09-11 | DOCS-01, DOCS-08, DOCS-10 |

## Must-Haves Verification

### 09-01 — Configuration reference

| Must-have | Verdict | Evidence |
|---|---|---|
| Every flag/env documented from binary help; changes break CI | VERIFIED | Clean-env help capture; exact two-directional row/order comparison |
| Metrics no-default/listener-off semantics | VERIFIED | Exact no-value form and anchors |
| Validation relations and must-match list | VERIFIED | Dynamic `validate.go` catalog plus relation anchors |
| M-07 closure | VERIFIED | 23 flag rows; OPERATIONS cross-link |

### 09-02 — Formats reference

| Must-have | Verdict | Evidence |
|---|---|---|
| Encoder-byte-identical examples, including zero records | VERIFIED | `TestFormatsDocEncodeMatchesExample` |
| Executable checksum recipe | VERIFIED | `TestFormatsDocChecksumRecipe` |
| Every rejection class and generation rule documented | VERIFIED | Reflection-enumerated `DecodeStats`; `record_count` anchors |
| Format-version policy | VERIFIED | v1-only/legacy/unknown-version behavior matches codec |
| Envelope, CRC, version layout, manual decoding | VERIFIED | Manual source comparison; byte/layout examples pass |
| Mandatory sort and tombstone/live-empty shapes | VERIFIED | Out-of-order fixed set; both fences pass |

### 09-03 — Stack and hygiene

| Must-have | Verdict | Evidence |
|---|---|---|
| AGENTS/CLAUDE machine-audited against module/package graph | VERIFIED | Three stack tests; 19 packages; seven tools |
| As-built stack and adapter/layout claims | VERIFIED | Current `go.mod`, `go list ./...`, CI and comments |
| Ruleset command executed as written | VERIFIED | Active `protect master`; four recorded rules |
| Comment scrubs and M-40 verify-then-keep | VERIFIED | False port claim absent; socket buffer setup accurate |
| Make help, buf-breaking and dependabot hygiene | VERIFIED | Help lists targets; buf gate passes; public-repo comment current |

### 09-04 — Registry closure

| Must-have | Verdict | Evidence |
|---|---|---|
| Zero unclosed table cells | VERIFIED | 167 rows; zero `fixed-in-v1.1(` status cells |
| Legitimate permanent statuses accepted | VERIFIED | Full grammar and malformed negatives |
| Every citation resolves | VERIFIED | 736 path/symbol/file-and-test checks |
| Full citation resweep and New-3 resolution | VERIFIED | Current symbols resolve; deferred item records resolution |
| Row count/ID set unchanged | VERIFIED | 167 rows; M-01…M-52 master assignment intact |
| Master M assignment complete | VERIFIED | 52 unique rows; none missing |
| Audit structure preserved | VERIFIED | 13 exact headings; no empty Links cells; `TestSpecDeviationsStructure` |

### 09-05 — Operator reference

| Must-have | Verdict | Evidence |
|---|---|---|
| 18-row failure table in registry order | VERIFIED | Exact count/order; metric, label and log cells resolve |
| Seven new runbooks | VERIFIED | All headings/evidence anchors; drift correction |
| Complete typed metrics reference, both directions | VERIFIED | 23 `supkv_` + five runtime families; labels exact |
| Complete level-aware log catalog | VERIFIED | Go-AST exact set equality; deleted-row control |
| Metric/default rename breaks CI | VERIFIED | Exact config comparator; metrics two-direction check |
| Trust model and M-05/M-06/M-07/M-15 fixes | VERIFIED | Trust first; scoped mTLS; conditional bound; config link |
| Dump-failure class semantics | VERIFIED | Explicit monotone class counters documented; no derived residual claim |

### 09-06 — API reference

| Must-have | Verdict | Evidence |
|---|---|---|
| Pending section replaced | VERIFIED | Forbidden pending literals absent |
| Every real RPC has semantics/error table | VERIFIED | Seven proto RPCs; exact schema-order test |
| Watch contract | VERIFIED | Exact cut; durable events; bounded overload; Unavailable shutdown |
| Latency model links one ledger | VERIFIED | No duplicated figures |
| Prefix/caveats/Unavailable/cache/proto guidance | VERIFIED | All sections and public import path present |
| M-19/M-30 closure | VERIFIED | Error codes and integrator patterns documented |

### 09-07 — Deployment and systemd

| Must-have | Verdict | Evidence |
|---|---|---|
| Complete two-board/single-node deployment story | VERIFIED | Topology through replacement/systemd in order |
| Dump and metrics setup | VERIFIED | Defaults/cost/census; reachable-bind mTLS guidance |
| Working restart-aware unit | VERIFIED | `Restart=on-failure`; `RestartPreventExitStatus=2`; documented flags/env |
| Unit and ExecStart smoke in CI | VERIFIED | Fresh `systemd-analyze verify`; final CI `46263243483` green |
| Marked blocks execute verbatim | VERIFIED | `TestDeploymentDocBlocks` passed uncached |
| Address relation and replacement identity | VERIFIED | Broadcast-only warning scope; loaded versions unchanged |

### 09-08 — README, examples and proven claims

| Must-have | Verdict | Evidence |
|---|---|---|
| Every proven claim names a test | VERIFIED | Paragraph-scoped guard; independent test-name scan clean |
| Health waits cannot match NOT_SERVING | VERIFIED | Quoted `"SERVING"` in blocks/assertions |
| EXAMPLES mismatch cluster and create-if-absent | VERIFIED | `TestExamplesDoc`; four-service and rollback text corrected |
| README install/cleanup/macOS/demotion | VERIFIED | `TestReadmeQuickstart`; archive contract current |
| macOS pair | VERIFIED under override | Linux verbatim passes; darwin loudly skips per option-b |
| Bidirectional assertion-table contract | VERIFIED | Full executable-doc suite passes |

### 09-09 — Maintainer/community docs

| Must-have | Verdict | Evidence |
|---|---|---|
| As-built architecture and six depguard IDs | VERIFIED | Every package named; graph guard passes |
| Simulator seed replay/scenario authoring | VERIFIED | Event/RNG semantics and entry points current |
| ADR index 0001…0012 | VERIFIED | Bidirectional file/row correspondence; numeric order |
| CONTRIBUTING reflects real dev loop | VERIFIED | Makefile/CI/tool/module claims current |
| SECURITY matches scoped trust model | VERIFIED | Data-path absences separated from metrics mTLS |
| Benchmark results carry hardware/commands | VERIFIED | Five hardware blocks with producing commands |
| Architecture/AGENTS division of labor | VERIFIED | Cross-links; no duplicated provenance |

### 09-10 — Release mechanics

| Must-have | Verdict | Evidence |
|---|---|---|
| Hand-written 1.1.0/1.1.1/1.1.2 changelog and scrub | VERIFIED | All entries/footers; no phase/decision suffixes |
| Darwin demoted, CI legs retained | VERIFIED | Linux-only release matrix; macOS/cross cells remain |
| Archive files and release header slice | VERIFIED | Full-doc globs; exact v1.1.2 body comparison |
| Q-09 zero-survivor verification | VERIFIED | No dead identifiers/file; prose `cover` matches only |
| Release procedure executable and ordered | VERIFIED | Snapshot/inspection/tag/verify; newline normalization current |
| Generated changelog suppressed | VERIFIED | `changelog.disable: true`; no generated section live |

### 09-11 — Ship milestone

| Must-have | Verdict | Evidence |
|---|---|---|
| Full gate green before shipment | VERIFIED | Fresh lint, race/cover, buf, client-example, vet, red-runner |
| Registry and 52/52 M completeness | VERIFIED | Fresh registry/structure tests and independent set check |
| Release procedure executed | VERIFIED | v1.1.2 tag/workflow/assets/body/binary; snapshot/live entry sets match |
| Publication checkpoint honored | VERIFIED | Maintainer-approved patch chain; tag on merged master |
| Recorded outputs are real | VERIFIED | Independent tag/body/checksum/identity/CI evidence |
| Current full-doc archive contract shipped | VERIFIED | Live v1.1.2 exact 32-entry set; all 31 non-binary files match tree |

## Milestone Audit, Scheduled Acceptance and Pre-Close Disclosure

- `.planning/v1.1-MILESTONE-AUDIT.md` records **TECH DEBT, no blockers**: 83/83 requirements, 9/9 phases, 8/8 integration checks and 8/8 E2E flows.
- `.github/workflows/scheduled.yml` is active on master. Manual acceptance run `46259552727` completed all seven jobs successfully: chaos-seeds, bench-smoke, red-run, race-flake, nightly-stand, red-r01-x20 and deep-fuzz.
- The scheduled R-01 ×20 job passed at 20,000 keys × 20 in 1,727 seconds, closing the previously open XPORT-01 hosted acceptance evidence.
- `09-UAT.md` remains `status: passed`, now carries `audit_acknowledged`, and records no gaps.
- `.planning/STATE.md` and the Phase 3–7 deferred-item ledgers acknowledge/review the historical harness flakes and metadata issues at milestone close. These are disclosed tech debt, not hidden requirement failures.
- Remaining disclosed debt: Phase 9 Nyquist PARTIAL manual boundaries; PERF-03 target eMMC/SD measurement gap; the R-01 optional evidence-summary step may print an older checked-in summary while the direct ×20 job is authoritative; v2 deferrals AUTH-01, GARB-01, PFXD-01, PEER-01 and SNAP-01.
- Non-blocking metadata advisory: `09-07-SUMMARY.md` now has the required top-level `requirements-completed: [DOCS-03]`, but also retains a later legacy `requirements-completed: []` line in the same frontmatter. The DOCS-03 entry is present and the milestone audit records it; a future planning-only cleanup should remove the duplicate key for strict YAML consumers.

## Review and Security Disposition

| Finding | Verdict | Evidence |
|---|---|---|
| CR-01 full-doc archives | FIXED AND SHIPPED | v1.1.2 live/snapshot archives: exact 32-entry set; 26-page guard |
| CR-02 drift regimes | FIXED | Accepted-window vs rejected-beyond-bound prose; override disclosed |
| WR-01 scoped no-auth claim | FIXED | Data-path absences separated from metrics mTLS |
| WR-02 exact config cells | FIXED | Wrong-value/prefix/superstring controls |
| WR-03 bidirectional log catalog | FIXED | AST exact equality; deleted-row control |
| WR-04 full status grammar | FIXED | Full-match regex; malformed payload cases |
| WR-05 simulator scheduling | FIXED | Event/RNG prose matches simnet |
| WR-06 remote metrics bind | FIXED | Reachable address/firewall requirements explicit |
| WR-07 CI triggers/macOS coverage | FIXED | Contributor/CLAUDE/README match workflow |
| IN-01 unicast warning scope | FIXED | Warning limited to broadcast destinations |
| IN-02 replacement identity | FIXED | Loaded versions unchanged; future writes use configured ID |
| T-09-34 generated release changelog | FIXED | Config suppression; complete-body `cmp` |

`09-SECURITY.md` records 46/46 threats closed. The UI review remains N/A: no frontend.

## Fresh Verification Evidence

All commands below ran against final master `37f358c`; current uncommitted changes are planning-only acknowledgments/disclosure plus this report.

| Command | Result |
|---|---|
| `make lint` | PASS |
| `make test` | PASS — race/cover suite |
| Uncached verbose Phase 9/audit guard filter | PASS — 736 registry citations; 13-section structure guard; 26 archive docs; new multi-node guard; executable blocks |
| `make buf-lint` | PASS |
| `make buf-breaking` | PASS |
| `make client-example` | PASS |
| `go vet ./...` | PASS |
| `go tool goreleaser check` | PASS |
| `systemd-analyze verify deploy/sup-kv.service` | PASS |
| `bash scripts/red-runner` | PASS — 7/7 rows; both mutants killed; control passed |
| `make release-snapshot` | PASS — two Linux archives; exact 32-entry sets; checksums/SBOMs valid |
| Live v1.1.2 archive inspection | PASS — identical 32-entry sets matching final snapshot |
| Live non-binary archive comparison | PASS — all 31 files match current tree byte-for-byte |
| Live v1.1.2 body comparison | PASS — intended/published 1,500 bytes after newline normalization |
| Live asset checksum/SBOM verification | PASS — four checksum lines; SPDX-2.3; syft 1.54.0 |
| Live v1.1.2 binary identity | PASS — `sup-kv v1.1.2 f13f95f go1.27.4` |
| Release workflow `46262169684` | PASS |
| Final-master CI `46263243483` | PASS — all six checks |
| Scheduled acceptance `46259552727` | PASS — all seven jobs |
| Latest redirect and patch chain | PASS — latest is v1.1.2; v1.1.1 links to v1.1.2; v1.1.0 links to v1.1.1 |

The native macOS cell runs the normal race suite; Linux-only build/vet and systemd steps are conditionally skipped. README/EXAMPLES/DEPLOYMENT darwin walkthroughs retain the ratified loud-skip option and are not represented as native macOS broadcast executions.

## Source Tree vs Live v1.1.2 Artifacts

| Property | Final snapshot `37f358c` | Live v1.1.2 |
|---|---|---|
| Archives | 2 Linux, amd64 + arm64 | 2 Linux, amd64 + arm64 |
| Entries per archive | 32 | 32 |
| Documentation pages | 26 | 26 |
| Root files | AGENTS, CHANGELOG, LICENSE, README | same |
| Unit/binary | present | present |
| Non-binary content | current tree | all 31 files match current tree |
| Checksums/SBOMs | valid; SPDX-2.3; syft 1.54.0 | valid; published digests match downloads |
| Release body | exact 1.1.2 CHANGELOG slice | exact slice |
| Binary identity | snapshot build | `sup-kv v1.1.2 f13f95f go1.27.4` |

Raw `gh --jq` body capture is 1,503 bytes; normalized intended/published files are both 1,500 bytes and `cmp` exits 0.

## Manual Boundaries and Override

The Phase 9 validation record remains honestly PARTIAL. This verifier manually reviewed API error rows, FORMATS prose, metric meanings/alerts, architecture/simulator/security prose, and the new multi-node/persist documentation corrections against source. No semantic mismatch was found. The macOS quickstart remains the single ratified option-b override; it is not claimed as natively executed.

## Covered-Input Fingerprint

Computed through the GSD CLI, not by hand:

```text
node /home/nil/.zcode/gsd-core/bin/gsd-tools.cjs query verification.fingerprint .planning/phases/09-documentation-and-release <covered files>
```

Verbatim CLI output:

```json
{
  "covered_files": [
    ".claude/CLAUDE.md",
    ".github/dependabot.yml",
    ".github/workflows/ci.yml",
    ".github/workflows/release.yml",
    ".github/workflows/scheduled.yml",
    ".goreleaser.yaml",
    ".planning/PROJECT.md",
    ".planning/REQUIREMENTS.md",
    ".planning/ROADMAP.md",
    ".planning/STATE.md",
    ".planning/phases/03-transport/deferred-items.md",
    ".planning/phases/04-protocol/deferred-items.md",
    ".planning/phases/05-persistence/deferred-items.md",
    ".planning/phases/06-api-and-semantics/deferred-items.md",
    ".planning/phases/07-observability-and-configuration/deferred-items.md",
    ".planning/phases/08-performance/08-VALIDATION.md",
    ".planning/phases/09-documentation-and-release/09-01-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-01-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-02-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-02-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-03-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-03-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-04-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-04-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-05-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-05-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-06-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-06-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-07-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-07-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-08-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-08-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-09-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-09-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-10-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-10-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-11-PLAN.md",
    ".planning/phases/09-documentation-and-release/09-11-SUMMARY.md",
    ".planning/phases/09-documentation-and-release/09-CONTEXT.md",
    ".planning/phases/09-documentation-and-release/09-REVIEW-DISPOSITION.md",
    ".planning/phases/09-documentation-and-release/09-REVIEW-FIX.md",
    ".planning/phases/09-documentation-and-release/09-REVIEW.md",
    ".planning/phases/09-documentation-and-release/09-SECURITY.md",
    ".planning/phases/09-documentation-and-release/09-UAT.md",
    ".planning/phases/09-documentation-and-release/09-UI-REVIEW.md",
    ".planning/phases/09-documentation-and-release/09-VALIDATION.md",
    ".planning/v1.1-MILESTONE-AUDIT.md",
    "AGENTS.md",
    "CHANGELOG.md",
    "CONTRIBUTING.md",
    "Makefile",
    "README.md",
    "SECURITY.md",
    "api/supkvapi/v1/supkvapi.proto",
    "cmd/sup-kv/api_docs_test.go",
    "cmd/sup-kv/architecture_test.go",
    "cmd/sup-kv/archive_test.go",
    "cmd/sup-kv/ci_docs_test.go",
    "cmd/sup-kv/configuration_test.go",
    "cmd/sup-kv/deployment_test.go",
    "cmd/sup-kv/deviations_test.go",
    "cmd/sup-kv/examples_test.go",
    "cmd/sup-kv/metrics_catalog_test.go",
    "cmd/sup-kv/multi_node_docs_test.go",
    "cmd/sup-kv/operations_test.go",
    "cmd/sup-kv/performance_test.go",
    "cmd/sup-kv/proven_test.go",
    "cmd/sup-kv/security_docs_test.go",
    "cmd/sup-kv/simulator_docs_test.go",
    "cmd/sup-kv/stack_audit_test.go",
    "deploy/sup-kv.service",
    "docs/04-MULTI-NODE.md",
    "docs/API.md",
    "docs/ARCHITECTURE.md",
    "docs/CONFIGURATION.md",
    "docs/DEPLOYMENT.md",
    "docs/EXAMPLES.md",
    "docs/FORMATS.md",
    "docs/IDEA.md",
    "docs/OPERATIONS.md",
    "docs/PERFORMANCE.md",
    "docs/SIMULATOR.md",
    "docs/SPEC-DEVIATIONS.md",
    "docs/adr/0005-interface-closed-until-full-key-list.md",
    "docs/adr/README.md",
    "docs/reviews/2026-11-19-v1.0/evidence/docs-audit.md",
    "docs/setup/branch-protection.md",
    "docs/setup/release-procedure.md",
    "go.mod",
    "internal/app/persist/codec.go",
    "internal/app/persist/doc.go",
    "internal/app/persist/formats_doc_test.go",
    "internal/app/persist/loader.go",
    "internal/app/repl/core.go",
    "internal/app/repl/sim_scenario_test.go",
    "internal/app/storage/doc.go",
    "internal/app/storage/store.go",
    "internal/app/version/version.go",
    "internal/config/config.go",
    "internal/config/usage.go",
    "internal/config/validate.go",
    "internal/grpcapi/list.go",
    "internal/grpcapi/server.go",
    "internal/grpcapi/watch.go",
    "internal/metrics/metrics.go",
    "internal/persistfile/snapshot.go",
    "internal/udprepl/codec.go",
    "internal/udprepl/replproto/supkv/v1/supkv.pb.go",
    "internal/udprepl/replproto/supkv/v1/supkv.proto",
    "internal/udprepl/reuseport_darwin.go",
    "internal/udprepl/reuseport_other.go",
    "internal/udprepl/socket.go"
  ],
  "covered_digest": "v4:sha256:3bb955f7a38468b0f642062a2e30a5c650225f68e5f49247d0b81981f5e27015"
}
```
