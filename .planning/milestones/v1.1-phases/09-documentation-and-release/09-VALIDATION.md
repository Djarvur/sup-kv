---
phase: "9"
slug: "documentation-and-release"
status: validated
nyquist_compliant: false
wave_0_complete: true
created: "2026-11-27"
---

# Phase 9 — Validation Strategy

> Validated against the executed phase (11/11 plans, v1.1.0 released and verified).
> Every planned task carries at least one automated verify command (33/33). Six
> requirements are fully covered at the planned verification level; four retain
> explicit manual-only scope (three task-level boundaries plus metric meaning/alert
> prose) recorded in their plan summaries or the ratified macOS option-b decision.
> The reverse log-catalog gap found by the post-phase audit was fixed in `6e78743`.
> This is a PARTIAL Nyquist result, not a claim of full automated coverage.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go 1.27.4 `testing` + `go tool golangci-lint` v2.15.0; doc-anchor tests in `cmd/sup-kv`; FORMATS encode test in `internal/app/persist` |
| **Config file** | `go.mod`, `.golangci.yml`, `Makefile`, `.github/workflows/{ci,release}.yml`, `.goreleaser.yaml` |
| **Quick run command** | `go test -race -count=1 ./cmd/sup-kv/ ./internal/app/persist/` |
| **Full suite command** | `make lint && make test && make buf-lint && make buf-breaking && make client-example` |
| **Release checks** | goreleaser snapshot + archive inspection; `systemd-analyze verify`; live `gh release view` asset/body/binary checks |
| **Estimated runtime** | quick ~30 s; full `make test` ~54 s on the release host; snapshot ~30 s |

---

## Sampling Rate

- **After every task commit:** the task's own `<automated>` command (map below).
- **After every plan wave:** `go build ./... && make test`.
- **Before `/gsd:verify-work`:** full suite green; registry gate (zero table-cell
  `fixed-in-v1.1(` rows) green; 52/52 M-completeness grep green.
- **Max feedback latency:** ~360 s (full suite); doc-anchor commands are seconds-scale.

---

## Per-Plan Verification Map

| Plan | Wave | Requirements | Primary automated verification | Status |
|------|------|--------------|--------------------------------|--------|
| 09-01 | 1 | DOCS-01, DOCS-02 | `TestConfigurationDoc`, `TestConfigurationDocRelations`; registry/M grep | ✅ green |
| 09-02 | 1 | DOCS-01, DOCS-06 | `TestFormatsDocEncodeMatchesExample`, `TestFormatsDocChecksumRecipe`, `TestFormatsDocRejectionRules` | ✅ green (prose boundaries manual-only) |
| 09-03 | 2 | DOCS-01, DOCS-08, DOCS-10 | `TestAgentsStackAudit`, `TestClaudeStackAudit`, package inventory; executed ruleset command | ✅ green |
| 09-04 | 3 | DOCS-01, DOCS-08 | `TestSpecDeviationsNoUnclosedRows`, `TestSpecDeviationsLinksResolve`; 52/52 M grep | ✅ green |
| 09-05 | 4 | DOCS-01, DOCS-04, DOCS-07, DOCS-09 | `TestOperationsFailureTable`, `TestMetricsReferenceCatalog`, `TestOperationsLogCatalog` (AST bidirectional), `TestOperationsDoc` | ✅ green (meaning/alert prose manual-only) |
| 09-06 | 5 | DOCS-01, DOCS-05 | `TestAPIDoc`, `TestAPIDocPerRPCSections` | ✅ green (mapper-table row truth manual-only) |
| 09-07 | 6 | DOCS-01, DOCS-03, DOCS-10 | `TestDeploymentDocBlocks`, `TestDeploymentUnitConsistency`; `systemd-analyze verify`; CI smoke | ✅ green |
| 09-08 | 7 | DOCS-01, DOCS-09, DOCS-10 | `TestProvenClaims`, `TestReadmeQuickstart`, `TestExamplesDoc` | ✅ green (macOS pair ratified option-b skip) |
| 09-09 | 8 | DOCS-01, DOCS-08, DOCS-10 | `TestArchitectureDocPackages`, `TestADRIndex`, `TestArchitectureDocDivisionOfLabor` | ✅ green |
| 09-10 | 8 | DOCS-01, DOCS-05, DOCS-10 | CHANGELOG/proto/goreleaser/snapshot checks; Q-09 zero-survivor probes | ✅ green |
| 09-11 | 9 | DOCS-01, DOCS-08, DOCS-10 | full gate set; release asset/body/binary verification; 52/52 M grep | ✅ green |

*Status: ✅ green · ⬜ pending · ❌ red · ⚠️ flaky*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Per-RPC error-table rows match `mapError` semantics | DOCS-05 | Plan 09-06 locked literal section/table anchors; row-by-row semantic equivalence was explicitly recorded manual in 09-06-SUMMARY.md | Compare each `#### Errors` row in docs/API.md with internal/grpcapi mapper branches |
| Envelope/CRC/version-layout/manual-decoding prose is complete | DOCS-06 | Plan 09-02 locked byte-identical examples + checksum/rejection tests; broader prose assertions recorded manual in 09-02-SUMMARY.md | Read docs/FORMATS.md against codec.go, maxdatagram.go and version layout |
| Metric meanings/recommended alerts | DOCS-07 | Planned automated scope is families/labels + bidirectional static log literals; meaning/alert prose remains manual | Review each metric meaning/alert against HELP/exporter |
| macOS quickstart pair executes on macOS | DOCS-09 | Ratified option-b: Linux CI-verified + marked darwin variant with loud skip; native macos-15 cell runs the suite but this pair skips there | On a macOS host with usable broadcast, run both README quickstart blocks verbatim; record the result |

*All other phase behaviors have automated verification.*

---

## Validation Audit

| Gaps found | Resolved | Escalated / manual-only |
|-----------|----------|-------------------------|
| 4 | 1 | 3 |

Audit result: **PARTIAL**. All 10 DOCS requirements have automated verification; 6/10
are fully covered at the planned level. No planned task lacks an automated command.
The reverse log-catalog gap was fixed in `6e78743` (Go-AST bidirectional equality).
Three task-level manual boundaries remain (API mapper-row truth, FORMATS prose
completeness, ratified macOS option-b skip), plus metric meaning/alert prose as a
declared manual scope. These must not be represented as fully automated coverage.

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies (33/33)
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references (existing infrastructure + new test files)
- [x] No watch-mode flags
- [x] Feedback latency < 360 s
- [ ] `nyquist_compliant: true` — **not set**: four manual-only boundaries remain

**Approval:** validated — partial (manual-only boundaries recorded, not auto-approved)
