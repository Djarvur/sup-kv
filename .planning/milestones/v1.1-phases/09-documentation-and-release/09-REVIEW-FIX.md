---
phase: 09-documentation-and-release
status: fixed
reviewer: gsd-code-fixer
branch: fix/phase9-review
head: 7911a9d
findings_fixed: 11
security_findings_fixed: 1
---

# Phase 9 Review Fix Report

All 11 code-review findings and the parallel security audit's T-09-34 were fixed on
`fix/phase9-review` in 13 atomic commits. No production behavior, published tag, or
release asset was changed by this remediation.

| ID | Resolution | Commit |
|----|------------|--------|
| CR-01 | All docs referenced by README/DEPLOYMENT are packaged via verified goreleaser globs; Markdown-link/glob coverage test added; snapshot inspection expanded to the exact 32-entry set | `decc9ca` |
| CR-02 | Drift runbook now separates accepted leads (`drift_warn`…`max_clock_lead`) from rejected leads; 25-hour test override disclosed; S-FAIL-12/14 corrected | `e93d3b2` |
| WR-01 | No-auth/no-encryption claims scoped to replication/gRPC; optional metrics mTLS client authentication documented separately | `81fa319` |
| WR-02 | Configuration default/env cells use normalized exact equality with required/no-default forms and wrong-value/prefix/superstring controls | `594b93b` |
| WR-03 | Log catalog uses Go-AST static `(level, literal)` enumeration and exact bidirectional set equality with a non-vacuous floor | `6e78743` |
| WR-04 | Registry status grammar is full-matched; malformed suffixes/empty payloads rejected; S-HLC-07 changed to `accepted-deviation(ADR 0012)` | `e557939` |
| WR-05 | Simulator guide correctly distinguishes event-scheduling seeded-policy mutations from pure `SetClockOffset` | `27e781e` |
| WR-06 | Remote metrics instructions require a reachable `--metrics-addr` plus network restrictions; loopback remains the safe default | `6583819` |
| WR-07 | CI docs say PRs + pushes to master and describe the native macos-15 vet/race gate separately from darwin-amd64-cross | `6211f73` |
| IN-01 | Non-wildcard convergence warning scoped to segment-broadcast destinations; unicast alternative retained | `0426659` |
| IN-02 | Replacement rationale says loaded versions remain unchanged and only future writes use the configured ID | `bd3eb02` |
| T-09-34 | Supported `changelog.disable: true` added; release procedure compares the complete body to the intended CHANGELOG slice; live corrected body verified | `f5149a0` |
| Lint | New guards aligned with strict lint without weakening assertions | `7911a9d` |

## Verification

All passed on `7911a9d`:

- `make lint`
- `make test` (`go test -race -cover ./...`)
- `make buf-lint`, `make buf-breaking`, `make client-example`
- `go tool goreleaser check`
- `make release-snapshot` — 2 Linux archives, exact 32-entry set, all 26 docs pages,
  root AGENTS.md/README/CHANGELOG/LICENSE, systemd unit, binary; 4 checksum lines OK;
  2 SPDX-2.3 SBOMs from syft 1.54.0
- Live release complete-body comparison — intended 5,313 bytes / gh capture 5,314
  bytes (one CLI newline), no generated `## Changelog`, full `cmp` PASS

Mutation proofs failed at the intended guards before restoration: wrong ack-timeout
default, env superstring, deleted log-catalog row, `implemented-garbage`, empty
`accepted-deviation()`, omitted ADR archive glob, removed `changelog.disable`.

## Third-Party Verification

Goreleaser behavior was checked against the official archive/changelog docs and the
pinned v2.20.2 source (`archivefiles`, `archive`, `config`, `changelog`, `release/body`).

## Remaining Decision

The published v1.1.0 tag and assets were intentionally untouched. The live release
body is corrected; replacing the old v1.1.0 archives (which predate the full-doc
packaging fix) is a separate maintainer publication decision.
