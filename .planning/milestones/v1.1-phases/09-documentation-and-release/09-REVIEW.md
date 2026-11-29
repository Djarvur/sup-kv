---
phase: 09-documentation-and-release
status: issues_found
reviewer: gsd-code-reviewer
depth: deep
files_reviewed: 40
diff_base: 02f6232283adc4d11853c68b203509b4d5e9d6ec
findings:
  critical: 2
  warning: 7
  info: 2
  total: 11
---

# Phase 9 Code Review

Deep review of the 40-file phase-9 scope against `02f6232`, including the published
v1.1.0 release and the live ruleset. All findings below were confirmed against source.

## Critical Issues

### CR-01: v1.1.0 archives omit documentation that the shipped README promises

- **Evidence:** `README.md:183-195` says the docs ship inside release archives and that
  documentation links work from an archive. `.goreleaser.yaml:48-53` includes only
  `docs/DEPLOYMENT.md`. `docs/setup/release-procedure.md:129-135` confirms that shape.
- **Problem:** The published v1.1.0 x86_64 archive contains exactly `CHANGELOG.md`,
  `LICENSE`, `README.md`, `deploy/sup-kv.service`, `docs/DEPLOYMENT.md`, and `sup-kv`.
  README links to `docs/OPERATIONS.md`, `docs/EXAMPLES.md`, and `docs/IDEA.md` are dead in
  the archive; the deployment guide links to absent configuration, operations, formats,
  performance, and ADR pages.
- **Required property:** Every documentation page referenced by the shipped README and
  deployment guide is present in the release archive, and an archive-content test fails
  when a referenced page is not packaged.
- **Fix route:** Package all referenced docs (including the ADR set) and add a static
  archive-content coverage test plus a snapshot `tar tzf` check in the release procedure.

### CR-02: The clock-drift runbook describes behavior the default future-version bound rejects

- **Evidence:** `docs/OPERATIONS.md:104-111` correctly says versions beyond
  `max_clock_lead` are discarded as `bad_version`; `:268-276` says a far-ahead node's
  writes dominate until peers catch up; `:468` says no bound applies to a clock jump;
  `:470` says a 24-hour skew is absorbed and warned about. The cited test at
  `internal/app/repl/sim_scenario_test.go:213-218` widens the bound to 25 hours.
- **Problem:** The production default is two minutes. `internal/app/repl/core.go:1213-1215`
  rejects an excessive version before `ApplyRemote`; drift is counted only after a
  successful apply at `:1665-1671`. With a 24-hour skew and default settings, peers
  increment `bad_version`, do not absorb the write, and do not emit the documented drift
  warning. The proven-claim guard checks that the paragraph names a test, not that the
  test uses production settings.
- **Required property:** The runbook distinguishes the two regimes: leads between
  `drift_warn` and `max_clock_lead` are accepted, absorbed, and warned; leads beyond
  `max_clock_lead` are rejected before store or clock mutation. The 25-hour test override
  is disclosed, and S-FAIL-12/S-FAIL-14 match.
- **Fix route:** Correct the runbook and registry rows; retain the test as an explicit
  widened-bound scenario.

## Warnings

### WR-01: The security policy says no identity is authenticated anywhere, but metrics mTLS authenticates clients

- **Evidence:** `SECURITY.md:27-34` and `docs/OPERATIONS.md:31-37` state that no client or
  peer identity is verified anywhere. `internal/metrics/metrics.go:591-614` configures
  `tls.RequireAndVerifyClientCert` with a client CA; `cmd/sup-kv/main_test.go:2457-2505`
  proves a TLS client without a certificate is rejected.
- **Required property:** The absence is scoped to replication and gRPC data paths; the
  optional metrics mTLS client authentication is stated separately and consistently.

### WR-02: The configuration drift guard accepts incorrect defaults and environment twins

- **Evidence:** `docs/CONFIGURATION.md:3-9` promises a byte-for-byte match with `--help`.
  `cmd/sup-kv/configuration_test.go:344-364` uses `strings.Contains` for both env-twin and
  default cells. A temporary mutation changing `--ack-timeout` from `200ms` to `1200ms`
  still passed; a prefixed env name containing the real twin also passes.
  `cmd/sup-kv/deployment_test.go:393-395` trusts the documented default.
- **Required property:** Normalized env/default cells compare for exact equality, with
  explicit allowed forms for required/no-default rows; mutation cases cover superstrings
  and wrong values.

### WR-03: The log catalog check is not bidirectional

- **Evidence:** `cmd/sup-kv/metrics_catalog_test.go:3-10` claims nothing emitted is
  undocumented; `TestOperationsLogCatalog` at `:338-377` checks documented rows against
  `main.go` only. Deleting the `Orphan temp sweep removed files` row from
  `docs/OPERATIONS.md` still passed. The floor is 15 literals.
- **Required property:** Static log literals and levels are enumerated from source
  (preferably Go AST) and compared to the catalog in both directions with a non-vacuous
  floor.

### WR-04: The deviation status "enum" accepts malformed values, and one row violates its domain

- **Evidence:** `docs/SPEC-DEVIATIONS.md:10-20` defines
  `accepted-deviation(<ADR|14.x>)`; S-HLC-07 at `:55` uses
  `accepted-deviation(02-RESEARCH A2)`. `cmd/sup-kv/deviations_test.go:112-119` uses
  `strings.HasPrefix`. `implemented-garbage` and arbitrary/empty payloads pass.
- **Required property:** The complete status grammar is full-matched, including the
  ADR/decision or requirement identifier; S-HLC-07 cites `ADR 0012`, which its Links cell
  already names.

### WR-05: The simulator guide incorrectly says scenario mutations schedule no events and consume no RNG

- **Evidence:** `docs/SIMULATOR.md:91-97` says `Write`, `Delete`, `ReplaceNode`,
  `ReplaceNodeWithState`, and `AddNode` consume no RNG and schedule no events.
  `internal/app/internal/simnet/simnet.go:622`, `:665`, `:688` schedule drive events;
  Write/Delete route outbound datagrams and timers at `:777-794`, `:816-833`; routed
  faults use the seeded network RNG.
- **Required property:** The guide states these methods add no independent randomness
  source but schedule virtual-time work and route through the seeded network policy;
  only `SetClockOffset` is described as pure-state/no-events/no-RNG.

### WR-06: Remote metrics instructions omit the required bind-address change

- **Evidence:** `deploy/sup-kv.service:26` keeps metrics on `127.0.0.1:7902` while
  `:34-38` presents the certificate triple as how another-host scraper reaches it.
  `docs/DEPLOYMENT.md:291-301`, `:429-431` likewise omit the bind change.
  `cmd/sup-kv/main.go:754-766` binds `cfg.MetricsAddr` before wrapping it in TLS.
- **Required property:** The docs state that mTLS secures but does not expose the
  listener; remote scraping requires an explicitly reachable `--metrics-addr` plus
  network restrictions; loopback remains the safe unit default.

### WR-07: CI documentation describes different triggers and macOS coverage than the workflow

- **Evidence:** `CONTRIBUTING.md:21-26`, `:38`, and `.claude/CLAUDE.md:17` say CI runs on
  every push and PR; `.github/workflows/ci.yml:12-15` triggers pushes only on `master`.
  `README.md:173-178` calls the macOS cells cross-compile-only, while `ci.yml:69-71`,
  `:87-94` runs a native full gate with vet and race tests on macos-15.
- **Required property:** Documentation says PRs and pushes to master, and describes the
  native macOS test cell accurately.

## Info

### IN-01: The deployment guide rejects a unicast shape that it later recommends

- **Evidence:** `docs/DEPLOYMENT.md:118-123` says a non-wildcard bind means replicas will
  not converge; `:129-136` recommends per-node unicast cross-addressing. The binary's
  warning at `cmd/sup-kv/main.go:319-339` assumes unicast-only deployment remains usable.
- **Required property:** The convergence warning is scoped to segment-broadcast
  destinations; wildcard remains recommended for the canonical broadcast topology.

### IN-02: The node-replacement rationale incorrectly says a new node ID rewrites old write identity

- **Evidence:** `docs/DEPLOYMENT.md:370-374` says copying a dump under a new `--node-id`
  would present old writes as new. `internal/app/persist/loader.go:63-86` loads stored
  versions unchanged; `internal/app/storage/store.go:300-303` uses the configured ID only
  for future local writes.
- **Required property:** The stable-ID recommendation stays, but the rationale says
  loaded versions remain unchanged and only subsequent writes use the replacement ID.

## Additional blocking security finding (from the parallel threat audit)

### T-09-34: The published release body included an unfiltered generated changelog

- **Evidence:** `.goreleaser.yaml:55-69` sliced the intended 5,298-character header, but
  the live v1.1.0 body was 75,485 characters: the slice plus a generated `## Changelog`
  of 675 commit bullets (~70,173 characters), including planning artifacts and decision
  IDs. The release-procedure checks only `[Unreleased]` and `(Phase `, so it passed.
- **Required property:** The generated changelog is suppressed for this release line;
  verification compares the complete body to the intended CHANGELOG slice, not two
  forbidden substrings. The live body has already been corrected to the exact slice
  (one trailing newline added by GitHub); the config/procedure fix remains.

## Verification

Passed on the reviewed tree: `make lint`, `go test -race -cover -count=1 ./...`,
`go vet ./...`, buf lint/format/breaking, `goreleaser check`, and the live release/ruleset
inspection. The published v1.1.0 body omitted `[Unreleased]` and prior release sections
but, as T-09-34 records, included the generated changelog before correction.
