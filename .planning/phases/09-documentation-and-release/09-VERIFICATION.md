---
phase: 09-documentation-and-release
verified: 2026-11-29
status: passed
score: "10/10 requirements and all Phase 9 must-haves verified"
covered_files:
  - ".claude/CLAUDE.md"
  - ".github/dependabot.yml"
  - ".github/workflows/ci.yml"
  - ".github/workflows/release.yml"
  - ".goreleaser.yaml"
  - ".planning/REQUIREMENTS.md"
  - ".planning/ROADMAP.md"
  - ".planning/phases/07-observability-and-configuration/deferred-items.md"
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
  - "cmd/sup-kv/operations_test.go"
  - "cmd/sup-kv/performance_test.go"
  - "cmd/sup-kv/proven_test.go"
  - "cmd/sup-kv/security_docs_test.go"
  - "cmd/sup-kv/simulator_docs_test.go"
  - "cmd/sup-kv/stack_audit_test.go"
  - "deploy/sup-kv.service"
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
  - "docs/adr/README.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/docs-audit.md"
  - "docs/setup/branch-protection.md"
  - "docs/setup/release-procedure.md"
  - "go.mod"
  - "internal/app/persist/codec.go"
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
covered_digest: "v4:sha256:caf44084f527c23d75c829c8fae326d3e40194989df03eef2c14bee62c74400a"
overrides_applied: 1
overrides:
  - must_have: "09-08 macOS quickstart pair executes on macOS"
    reason: "The ratified option-b contract is a Linux-executed pair plus a marked darwin variant with a loud, named skip; native macOS broadcast was recorded as unable to deliver the topology. This verifier confirms the Linux blocks and the skip/disclosure, not a native macOS execution."
    accepted_by: "phase 9 locked decision / 09-VALIDATION.md"
    accepted_at: "2026-11-28"
---

# Phase 9: Documentation and Release — Verification Report

**Phase goal:** The documentation is the as-built contract and the milestone ships — every documented mismatch closed, every reference anchored to a test that exists, the deviation registry fully closed, and v1.1 released.

**Verified tree:** `master` at `995c65a64194db2ae6f30b0abf6bf2f673d1a8a6` (PR #44 merged), plus the completed `09-UAT.md` status edit. No source or release asset changed in this refresh.
**Published patch:** annotated `v1.1.1` resolves to `142547fba604436c68b7d3807d55cd1af3c37394`, an ancestor of `origin/master`; release workflow `46247455079` completed successfully.
**Verdict:** **passed.** All source/config gates and Phase 9 must-haves verify. The maintainer chose the patch path: live v1.1.1 ships the exact 32-entry archive set, valid checksums/SBOMs, the complete 1.1.1 CHANGELOG body, and the expected binary identity. The former human-needed item is discharged by the passed UAT.

## Goal Achievement

| Goal clause | Source/config verdict | Live artifact verdict | Evidence |
|---|---|---|---|
| Every documented mismatch M-01…M-52 closed | VERIFIED | VERIFIED via v1.1.1 patch | 52 unique master assignments; all 52 tokens present in the ten plan summaries; current README/DEPLOYMENT link closure passes; live v1.1.1 archives carry all 26 docs pages and close M-04 |
| Every reference anchored to a test that exists | VERIFIED | VERIFIED in v1.1.1 | Registry gate resolved 722 path/symbol/file-and-test citations across 167 rows; independent scan found every backticked `Test…` reference in README, OPERATIONS, CHANGELOG, FORMATS, ARCHITECTURE and SIMULATOR |
| Deviation registry fully closed | VERIFIED | N/A | 167 `| S-` rows; zero table-cell `fixed-in-v1.1(` rows; full status grammar and malformed-payload negative controls pass |
| Documentation is the as-built contract | VERIFIED | Live archive copy is incomplete | Fresh doc-anchor, executable-block, format-byte, catalog, stack, architecture, archive-glob and release-body guards pass |
| v1.1 released | VERIFIED | VERIFIED | Live non-draft v1.1.1 patch; five assets; two Linux archives; no darwin; exact 1,491-byte normalized body; x86_64 binary prints `sup-kv v1.1.1 142547f go1.27.4`; v1.1.0 notes link to the patch |
| Full-doc release packaging (post-phase CR-01) | VERIFIED | VERIFIED in v1.1.1 | Fresh snapshot and both live archives have identical 32-entry sets, 26 docs pages, valid checksums and SPDX-2.3 syft-1.54.0 SBOMs |

No source/config or shipped-artifact requirement gap remains.

## Requirements Traceability

Every DOCS ID in `.planning/REQUIREMENTS.md` is declared by at least one Phase 9 plan. There are no undeclared plan IDs and no unaccounted requirement IDs.

| Requirement | Declaring plans | Verdict | Evidence / remaining scope |
|---|---|---|---|
| DOCS-01 | 09-01…09-11 | VERIFIED | 52/52 M assignments, 167-row registry, zero unclosed rows, 722 resolving citations. Live M-04 is closed by the v1.1.1 full-documentation archives. |
| DOCS-02 | 09-01 | VERIFIED | `TestConfigurationDoc`, `TestConfigurationDocRelations`, `TestConfigurationCellExactness`; 23 registered flags in help order, exact defaults/env twins, five env-only knobs, validation catalog and must-match list. |
| DOCS-03 | 09-07 | VERIFIED | `.planning/REQUIREMENTS.md` now marks DOCS-03 `[x]`. Deployment guide, systemd unit, executable blocks, unit consistency, Linux CI verify/smoke, and unit/guide in both live and snapshot archives are verified; the full-doc archive caveat remains under DOCS-01/CR-01. |
| DOCS-04 | 09-05 | VERIFIED | 18 ordered S-FAIL rows; seven new runbooks plus clock drift; every metric/label/log cell checked; corrected accepted-vs-rejected drift regimes. |
| DOCS-05 | 09-06 | VERIFIED | Seven proto-declared RPC sections in schema order, per-RPC error tables, Watch contract, latency link, prefix/cache/consistency/client guidance. Manual row read against `server.go`, `watch.go`, `list.go` and snapshot classification found the tables consistent. |
| DOCS-06 | 09-02 | VERIFIED | Byte-identical three-record and zero-record examples, checksum recipe, bidirectional DecodeStats class coverage; envelope/CRC/version/manual-decoding prose manually compared with codec/version contracts. |
| DOCS-07 | 09-05 | VERIFIED | Complete typed metrics table cross-checked both ways against `metrics.Snapshot`; exact Go-AST log-literal/level set equality; meanings manually compared with exporter HELP text. |
| DOCS-08 | 09-03, 09-04, 09-09, 09-11 | VERIFIED | Closed registry; AGENTS/CLAUDE stack audits against `go.mod` and 19 packages; architecture package graph, six depguard IDs, ADR index and division-of-labor guards. |
| DOCS-09 | 09-05, 09-08 | VERIFIED under ratified option-b | Proven-claim checker, executable README/EXAMPLES/DEPLOYMENT blocks, quoted SERVING waits, exact metric/default drift guards. Linux blocks pass; darwin variant is loudly skipped and accurately disclosed. |
| DOCS-10 | 09-03, 09-07, 09-08, 09-09, 09-10, 09-11 | VERIFIED | Contributor/security/architecture/ADR/simulator/release docs, five hardware blocks with commands, darwin demotion, scrub, working ruleset command, release procedure, v1.1.1 tag/release/body/assets and full-doc archive packaging. |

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
| Every flag/env documented from binary help; changes break CI | VERIFIED | Clean-env help capture; exact two-directional row comparison and order check |
| Metrics no-default/listener-off semantics | VERIFIED | Configuration anchors and exact no-value form |
| Validation relations and must-match list | VERIFIED | Dynamic `validate.go` rule catalog plus relation anchors |
| M-07 closure | VERIFIED | 23 flag rows; OPERATIONS cross-link present |

### 09-02 — Formats reference

| Must-have | Verdict | Evidence |
|---|---|---|
| Encoder-byte-identical examples, including zero records | VERIFIED | `TestFormatsDocEncodeMatchesExample` |
| Executable checksum recipe | VERIFIED | `TestFormatsDocChecksumRecipe` |
| Every rejection class and generation rule documented | VERIFIED | Reflection-enumerated `DecodeStats` comparison; `record_count` anchors |
| Format-version policy | VERIFIED | v1-only/legacy/unknown-version prose matched to codec |
| Envelope, CRC, version layout, manual decoding | VERIFIED | Manual source read; byte/layout examples pass |
| Mandatory sort and tombstone/live-empty edge shapes | VERIFIED | Fixed set is deliberately out of insertion order; both fences pass |

### 09-03 — Stack and hygiene

| Must-have | Verdict | Evidence |
|---|---|---|
| AGENTS/CLAUDE machine-audited against module and package graph | VERIFIED | Three stack-audit tests; 19 packages; seven tools |
| As-built stack and adapter/layout claims | VERIFIED | Current `go.mod`, `go list ./...`, CI and source comments |
| Ruleset command executed as written | VERIFIED | Exact by-id command returned active `protect master` with four recorded rules |
| Comment scrubs and M-40 verify-then-keep | VERIFIED | False port claim absent; socket buffer setup remains accurate |
| Make help, buf-breaking and dependabot hygiene | VERIFIED | `make help` lists targets; buf gate passes; public-repo comment current |

### 09-04 — Registry closure

| Must-have | Verdict | Evidence |
|---|---|---|
| Zero unclosed table cells | VERIFIED | 167 rows; zero `fixed-in-v1.1(` status cells |
| Legitimate permanent statuses accepted | VERIFIED | Full grammar; deferred/accepted/consumer/superseded forms and malformed negatives |
| Every citation resolves | VERIFIED | 722 path/symbol/file-and-test checks |
| Full citation resweep and New-3 resolution | VERIFIED | Current symbols resolve; deferred item records resolution |
| Row count/ID set unchanged | VERIFIED | 167 rows; master assignment retains M-01…M-52 |
| Master M assignment complete | VERIFIED | 52 unique rows, no missing IDs, all present across summaries |

### 09-05 — Operator reference

| Must-have | Verdict | Evidence |
|---|---|---|
| 18-row failure table in registry order | VERIFIED | Exact count/order; metric, label and log cells resolve |
| Seven new runbooks | VERIFIED | All headings and evidence anchors present; drift correction verified |
| Complete typed metrics reference, both directions | VERIFIED | 23 `supkv_` + five runtime families; label vocabulary exact |
| Complete level-aware log catalog | VERIFIED | Go-AST static literal set equality; deleted-row mutation control |
| Metric/default rename breaks CI | VERIFIED | Exact configuration comparator and metrics two-directional check |
| Trust model first; M-05/M-06/M-07/M-15 fixes | VERIFIED | Trust section first; scoped mTLS disclosure; conditional recovery bound; configuration link |

### 09-06 — API reference

| Must-have | Verdict | Evidence |
|---|---|---|
| Pending section replaced | VERIFIED | Forbidden pending literals absent |
| Every real RPC has semantics/error table | VERIFIED | Seven proto RPCs, not the plan's provisional nine; exact schema-order test |
| Watch contract | VERIFIED | Exact cut, dump-confirmed events, bounded overload, Unavailable shutdown, one-way health |
| Latency model links one ledger | VERIFIED | No figures duplicated in API latency section |
| Prefix, caveats, Unavailable, cache, proto/example guidance | VERIFIED | All sections and public import path present |
| M-19/M-30 closure | VERIFIED | Error codes and integrator patterns documented |

### 09-07 — Deployment and systemd

| Must-have | Verdict | Evidence |
|---|---|---|
| Complete two-board/single-node deployment story | VERIFIED | Topology through replacement/systemd in mandated order |
| Dump and metrics setup | VERIFIED | Defaults/cost/census and reachable-bind mTLS guidance |
| Working restart-aware unit | VERIFIED | `Restart=on-failure`, `RestartPreventExitStatus=2`, documented flags/env only |
| Unit and ExecStart smoke in CI | VERIFIED | Fresh `systemd-analyze verify`; merged CI run `46177943077` all six jobs successful |
| Marked blocks execute verbatim | VERIFIED | `TestDeploymentDocBlocks` passed without cache |
| Address relation and replacement identity corrections | VERIFIED | Broadcast-only warning scope and unchanged-loaded-version rationale pinned |

### 09-08 — README, examples and proven claims

| Must-have | Verdict | Evidence |
|---|---|---|
| Every proven claim names a test | VERIFIED | Paragraph-scoped word-boundary guard; independent test-name existence scan clean |
| Health waits cannot match NOT_SERVING | VERIFIED | Quoted `"SERVING"` in blocks and assertions |
| EXAMPLES mismatch cluster and create-if-absent block | VERIFIED | `TestExamplesDoc` executes all blocks; four-service and rollback text corrected |
| README install/cleanup/macOS/demotion fixes | VERIFIED | `TestReadmeQuickstart`; current README matches source archive contract |
| macOS pair | VERIFIED under override | Linux verbatim execution passes; darwin variant loudly skips per ratified option-b |
| Bidirectional assertion-table contract | VERIFIED | Full executable-doc suite passes |

### 09-09 — Maintainer/community docs

| Must-have | Verdict | Evidence |
|---|---|---|
| As-built architecture and six depguard IDs | VERIFIED | Every package named; package-graph guard passes |
| Simulator seed replay and scenario authoring | VERIFIED | Correct event/RNG semantics; replay and Makefile entry points present |
| ADR index 0001…0012 | VERIFIED | Bidirectional file/row correspondence and numeric order |
| CONTRIBUTING reflects real dev loop | VERIFIED | Makefile/CI/tool/module claims current |
| SECURITY matches scoped trust model | VERIFIED | Replication/gRPC absences separated from metrics mTLS client authentication |
| Benchmark results carry hardware and commands | VERIFIED | Five hardware blocks, each with producing command |
| Architecture/AGENTS division of labor | VERIFIED | Cross-links and no duplicated vendored-config provenance |

### 09-10 — Release mechanics

| Must-have | Verdict | Evidence |
|---|---|---|
| Hand-written 1.1.0/1.1.1 changelog and scrub | VERIFIED | Both entries/footers present; no phase/decision suffixes in CHANGELOG or either proto |
| Darwin demoted, CI legs retained | VERIFIED | Linux-only release matrix; native macOS and cross cells remain |
| Archive files and release header slice | VERIFIED | Full-doc globs and exact live-body comparison pass |
| Q-09 zero-survivor verification | VERIFIED | No `lastLocal`, `ownHandle`, persist `Parse`, identifier `cover`, or `fsync_darwin.go`; remaining `cover` matches are prose |
| Release procedure executable and ordered | VERIFIED | Snapshot/inspection/tag/verify steps and re-snapshot policy present |
| Generated changelog suppressed | VERIFIED | `changelog.disable: true`; `TestReleaseBodyPolicy`; live body contains no generated section |

### 09-11 — Ship milestone

| Must-have | Verdict | Evidence |
|---|---|---|
| Full gate green before shipment | VERIFIED | Fresh lint, race/cover, buf, client-example, vet and red-runner all exit 0 |
| Registry and 52/52 M completeness | VERIFIED | Fresh registry tests and independent set check |
| Release procedure executed | VERIFIED | v1.1.1 tag/release/workflow/assets/body/binary re-verified live; final snapshot and live archive entry sets match exactly |
| Publication checkpoint honored | VERIFIED | Maintainer chose and approved the patch path; v1.1.1 tag is on merged master |
| Recorded outputs are real | VERIFIED | Fresh independent outputs corroborate tag, body, checksums, identity and CI |
| Current full-doc archive contract shipped | VERIFIED | Live v1.1.1 carries the exact 32-entry set; the former v1.1.0 gap is closed by the patch |

## Review and Security Disposition

| Finding | Source verdict | Evidence |
|---|---|---|
| CR-01 full-doc archives | FIXED AND SHIPPED | v1.1.1 live archives and final snapshot both contain the exact 32-entry set; 26-page link/glob guard passes |
| CR-02 drift regimes | FIXED | Accepted-window vs rejected-beyond-bound prose; 25-hour override disclosed |
| WR-01 scoped no-auth claim | FIXED | SECURITY/OPERATIONS separate replication/gRPC from metrics mTLS |
| WR-02 exact config cells | FIXED | Wrong-value/prefix/superstring mutation matrix |
| WR-03 bidirectional log catalog | FIXED | AST exact set equality and deleted-row control |
| WR-04 full status grammar | FIXED | Full-match regex and malformed-payload cases; S-HLC-07 cites ADR 0012 |
| WR-05 simulator scheduling | FIXED | Event-scheduling/RNG prose matches simnet |
| WR-06 remote metrics bind | FIXED | Reachable address and firewall requirements explicit |
| WR-07 CI triggers/macOS coverage | FIXED | Contributor/CLAUDE/README match workflow |
| IN-01 unicast warning scope | FIXED | Warning limited to broadcast destinations |
| IN-02 replacement identity | FIXED | Loaded versions unchanged; future writes use configured ID |
| T-09-34 generated release changelog | FIXED | Config suppression and complete-body `cmp` pass |

`09-SECURITY.md` records 46/46 threats closed. The UI review is correctly N/A: this phase has no frontend.

## Fresh Verification Evidence

All commands below were run against final master `995c65a` during this verification. The only working-tree edit outside this report is the completed `09-UAT.md` status record.

| Command | Result |
|---|---|
| `make lint` | PASS — config verify + strict golangci-lint |
| `make test` | PASS — `go test -race -cover ./...` |
| Uncached verbose Phase 9 doc/format guard filter | PASS — registry logged 722 citations; archive guard logged 26 pages; executable README/EXAMPLES/DEPLOYMENT blocks passed |
| `make buf-lint` | PASS |
| `make buf-breaking` | PASS |
| `make client-example` | PASS |
| `go vet ./...` | PASS |
| `go tool goreleaser check` | PASS |
| `systemd-analyze verify deploy/sup-kv.service` | PASS |
| `bash scripts/red-runner` | PASS — 7 expectation rows, zero errors; both mutants killed; control passed |
| `make release-snapshot` | PASS — two Linux archives; exact 32-entry sets; four checksums OK; two SPDX-2.3 syft-1.54.0 SBOMs |
| Live v1.1.1 archive inspection | PASS — both archives contain identical 32-entry sets matching the final snapshot exactly |
| Live v1.1.1 complete-body comparison | PASS — intended/published 1,491 bytes after trailing-newline normalization; no generated changelog |
| Live v1.1.1 asset checksum verification | PASS — both archives and both SBOMs match published SHA-256 values |
| Live v1.1.1 x86_64 binary `--version` | PASS — `sup-kv v1.1.1 142547f go1.27.4` |
| Release workflow `46247455079` | PASS — completed successfully on tag commit `142547f` |
| Final-master CI run `46248283643` | PASS — lint, four gate cells and client-example all successful |
| v1.1.0 patch notice and latest redirect | PASS — v1.1.0 notes link to v1.1.1; `/releases/latest` redirects to v1.1.1 |

The native macOS cell ran the normal race suite; its Linux-only build/vet and systemd steps are intentionally skipped by workflow conditions. The README/EXAMPLES/DEPLOYMENT darwin walkthroughs use the ratified loud-skip option, so this report does not claim a native macOS broadcast execution.

## Source Tree vs Live v1.1.1 Artifacts

| Property | Final source snapshot `995c65a` | Live v1.1.1 |
|---|---|---|
| Archives | 2 Linux, amd64 + arm64 | 2 Linux, amd64 + arm64 |
| Entries per archive | 32 | 32 |
| Documentation pages | 26 | 26 |
| Root files | AGENTS, CHANGELOG, LICENSE, README | AGENTS, CHANGELOG, LICENSE, README |
| Unit/binary | present | present |
| README/DEPLOYMENT local doc links | all packaged | all packaged |
| Checksums/SBOMs | valid; SPDX-2.3; syft 1.54.0 | valid; published digests match downloaded bytes |
| Release body | exact 1.1.1 CHANGELOG slice | exact 1.1.1 CHANGELOG slice |
| Binary identity | snapshot build | `sup-kv v1.1.1 142547f go1.27.4` |

The raw `gh --jq` body capture is 1,494 bytes; after the procedure's trailing-newline normalization, intended and published files are both 1,491 bytes and `cmp` exits 0. The original v1.1.0 release remains historical and now carries a prominent notice linking to the v1.1.1 patch.

## Manual-Only Scope Discharged by This Verification

The phase validation record correctly calls its automated coverage partial. This verifier manually read the four declared prose boundaries rather than treating substring guards as semantic proof:

1. **API error tables:** compared every RPC table with handler gates, `mapError`, List validation, Watch termination and snapshot filesystem classification. No row/code mismatch found.
2. **FORMATS prose:** compared dump grammar, checksum domain, rejection classes, `record_count`, envelope verdict order and UUIDv7 layout with codec/storage/version contracts. No mismatch found.
3. **Metric meanings/alerts:** compared the typed reference with exporter family builders and HELP strings. Names, types, labels and meanings agree; alert recommendations are operator guidance, not binary-enforced policy.
4. **Architecture/simulator/security prose:** compared package roles, simnet event/RNG behavior, trust boundaries and CI shape with source. The post-review corrections are present.

The macOS quickstart remains the single ratified behavioral override; it is not represented as natively executed.

## Human Verification — Discharged

`09-UAT.md` is `status: passed` with its single publication-policy test passed and no gaps. The maintainer chose the patch path; this verifier independently confirmed the v1.1.1 tag, workflow, five assets, exact archive sets, checksums, SBOMs, body, binary identity, v1.1.0 patch notice and latest-release redirect. No human-needed item remains.

## Tracking Notes

- DOCS-03 is `[x]` in `.planning/REQUIREMENTS.md`, and all ten DOCS requirement IDs remain accounted for.
- No source or release asset was modified by this verification. The report and the already-completed UAT status record are the only Phase 9 documentation changes made here.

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
    ".goreleaser.yaml",
    ".planning/REQUIREMENTS.md",
    ".planning/ROADMAP.md",
    ".planning/phases/07-observability-and-configuration/deferred-items.md",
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
    "cmd/sup-kv/operations_test.go",
    "cmd/sup-kv/performance_test.go",
    "cmd/sup-kv/proven_test.go",
    "cmd/sup-kv/security_docs_test.go",
    "cmd/sup-kv/simulator_docs_test.go",
    "cmd/sup-kv/stack_audit_test.go",
    "deploy/sup-kv.service",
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
    "docs/adr/README.md",
    "docs/reviews/2026-11-19-v1.0/evidence/docs-audit.md",
    "docs/setup/branch-protection.md",
    "docs/setup/release-procedure.md",
    "go.mod",
    "internal/app/persist/codec.go",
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
  "covered_digest": "v4:sha256:caf44084f527c23d75c829c8fae326d3e40194989df03eef2c14bee62c74400a"
}
```
