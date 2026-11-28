---
phase: 09-documentation-and-release
asvs_level: 1
block_on: high
register_authored_at_plan_time: true
threats_found: 46
threats_closed: 46
threats_open: 0
status: secured
---

# Phase 9 — Security Threat Verification

ASVS L1 verification of the plan-time threat registers: 35 numbered threats plus 11
`T-09-SC` supply-chain rows. The live v1.1.0 release body was corrected during this
audit; T-09-34 remains open until the goreleaser config and full-body verification
fix land.

## Threat Register

| ID | Category | Severity | Status | Evidence |
|----|----------|----------|--------|----------|
| T-09-01 | Tampering | high | CLOSED | `configuration_test.go` clean-env `--help`, bidirectional flag/default/order checks |
| T-09-02 | Information disclosure | medium | CLOSED | ≥22 vacuity floor + row for every parsed flag |
| T-09-03 | Repudiation | low | CLOSED | Defaults checked against the same live capture; honest-scope header |
| T-09-04 | Tampering | high | CLOSED | `formats_doc_test.go` byte-identical examples |
| T-09-05 | Falsification | medium | CLOSED | `DecodeStats` reflected; rejection classes checked both directions |
| T-09-06 | Integrity | medium | CLOSED | Example checksums recomputed with `storage.RecordChecksum` |
| T-09-07 | Tampering | medium | CLOSED | `stack_audit_test.go` module/tool/package inventories both directions |
| T-09-08 | Repudiation | high | CLOSED | By-id ruleset command executed; exact output recorded |
| T-09-09 | Tampering | high | CLOSED | `.golangci.yml` unchanged; AGENTS deviations byte-identical |
| T-09-10 | Falsification | high | CLOSED | 167 registry rows; zero unclosed cells; citations resolve |
| T-09-11 | Tampering | high | CLOSED | Row-prefix/status/vacuity guards + committed RED evidence |
| T-09-12 | Repudiation | low | CLOSED | Registry ID set/order unchanged across the sweep |
| T-09-13 | Falsification | high | CLOSED | 18 ordered failure rows; metric/label/log cells resolve |
| T-09-14 | Tampering | high | CLOSED | Two-directional metrics catalog comparison |
| T-09-15 | Repudiation | medium | CLOSED | Runbooks, conditional bounds and forbidden unconditional wording pinned |
| T-09-16 | Falsification | medium | CLOSED | Mapper constants + per-RPC Errors markers; row truth is declared manual scope |
| T-09-17 | Tampering | medium | CLOSED | Pending-section phrases forbidden |
| T-09-18 | Information disclosure | low | CLOSED | API latency section has zero digits and links PERFORMANCE.md |
| T-09-19 | DoS | high | CLOSED | `RestartPreventExitStatus=2`; systemd-analyze passes |
| T-09-20 | Tampering | medium | CLOSED | ExecStart flags/env knobs checked against CONFIGURATION.md |
| T-09-21 | Tampering | high | CLOSED | CI matrix/contexts unchanged; Linux-only steps |
| T-09-22 | Falsification | high | CLOSED | Word-boundary paragraph-scoped proven-claim checks |
| T-09-23 | DoS | medium | CLOSED | Quoted `"SERVING"` cannot match `NOT_SERVING` |
| T-09-24 | Information disclosure | medium | CLOSED | darwin development-only + untested replication stated |
| T-09-25 | Information disclosure | high | CLOSED | SECURITY.md trust model matches OPERATIONS.md |
| T-09-26 | Tampering | medium | CLOSED | Architecture doc names every package + six depguard rules |
| T-09-27 | Repudiation | low | CLOSED | ADR file↔index correspondence, links, numeric order |
| T-09-28 | Tampering | high | CLOSED | Two Linux archives; deployment artifacts inside; no darwin asset |
| T-09-29 | Falsification | high | CLOSED | CHANGELOG protected by TestProvenClaims; leading slice matches |
| T-09-30 | Integrity | medium | CLOSED | Checksums + per-archive SBOMs; live digests verified |
| T-09-31 | Tampering | medium | CLOSED | Proto regeneration diff comment-only |
| T-09-32 | Tampering | high | CLOSED | Tag resolves to 5db2106, ancestor of origin/master |
| T-09-33 | Integrity | high | CLOSED | Five live assets; digests/checksums match; binary identity v1.1.0 |
| T-09-34 | Falsification | high | CLOSED | Live body corrected to the exact 5,314-byte slice; `f5149a0` adds `changelog.disable: true` and complete-body `cmp` verification |
| T-09-35 | Repudiation | low | CLOSED | Release procedure + executed SUMMARY record |
| T-09-SC / 09-01 | Tampering | high | CLOSED | Repository-built smoke binary; no package-manager install |
| T-09-SC / 09-02 | Tampering | high | CLOSED | Standard library + repository modules only |
| T-09-SC / 09-03 | Tampering | high | CLOSED | `gh api` only; no package install |
| T-09-SC / 09-04 | Tampering | high | CLOSED | Standard-library imports only |
| T-09-SC / 09-05 | Tampering | high | CLOSED | Standard library + repository packages only |
| T-09-SC / 09-06 | Tampering | high | CLOSED | Standard-library imports only |
| T-09-SC / 09-07 | Tampering | high | CLOSED | Runner-provided systemd + repository-built binary |
| T-09-SC / 09-08 | Tampering | high | CLOSED | Standard-library imports only |
| T-09-SC / 09-09 | Tampering | high | CLOSED | Standard-library imports only |
| T-09-SC / 09-10 | Tampering | high | CLOSED | Pinned action + `go tool goreleaser`; syft checksum-verified binary download |
| T-09-SC / 09-11 | Tampering | high | CLOSED | syft 1.54.0 re-asserted; git/gh/shasum verification |

## Accepted Risks and Limitations

- Trusted-LAN deployment; no replication/gRPC client or peer authentication or
  authorization; plaintext replication/gRPC; CRC32 is integrity-only, not tamper
  protection; reflection always on; optional metrics mTLS authenticates scraping
  clients against the configured CA (`SECURITY.md`, `docs/OPERATIONS.md`).
- S-HLC-07 zero-filler version layout — accepted deviation in
  `docs/SPEC-DEVIATIONS.md`.
- S-IMP-08 metrics endpoint / ADR 0008 — accepted deviation.
- S-IMP-04 snapshot-proto mapping — deferred to v2, not a current accepted risk.

## Security Audit

| Threats found | Closed | Open |
|--------------|--------|------|
| 46 | 45 | 1 |

Initial audit: T-09-34 open (generated changelog in the live body). The live body was
corrected to the exact 5,314-byte CHANGELOG slice (GitHub's one trailing newline).

| Threats found | Closed | Open |
|--------------|--------|------|
| 46 | 46 | 0 |

Remediation (`f5149a0`): goreleaser `changelog.disable: true` suppresses the generated
section; the release procedure compares the complete body to the intended slice.
Live full-body `cmp` passes. **threats_open: 0 — no blocking threats remain.**
