# Project Retrospective

*A living document updated after each milestone. Lessons feed forward into future planning.*

## Milestone: v1.0 — sup-kv v1.0

**Shipped:** 2026-11-18
**Phases:** 7 | **Plans:** 38 | **Timeline:** 2026-10-30 → 2026-11-18 (19 days)

### What Was Built
- Leaderless replicated in-memory KV store: HLC/UUIDv7 versioning + LWW-Element-Map CRDT core (Phase 2, property-proven)
- Human-readable JSON persistence with the write-confirmed-after-dump contract (Phase 3)
- UDP broadcast replication proven under chaos by an in-repo deterministic simulator (Phase 4)
- gRPC API with Watch, startup gate, `wait_for_replication` — one static binary (Phase 5)
- Failure-scenario suite (simulator + real sockets + 4 two-process exec scenarios), opt-in mTLS metrics, slog (Phase 6)
- Machine-verified documentation (CI executes the README/EXAMPLES/OPERATIONS blocks verbatim), goreleaser pipeline, **v1.0.0 released** (Phase 7: 4 archives + SBOMs + checksums on GitHub)

### What Worked
- Dependency-forced phase order (engine ← persistence ← replication ← API) meant zero rework across 38 plans — no plan ever invalidated a predecessor
- Doc-is-test-input: documentation correctness enforced like code correctness — the quickstart cannot drift from reality; the WR-01 finding (bare `sup-kv` not on PATH) proved the review layer catches what the harness initially masked
- Ratified-override discipline: CI-02/CI-03 external-plan limitations were recorded, dated, re-verified at close, and never silently dropped — milestone audit passed with them as documented partials
- Checkpoint design in plans: the two human decisions (macOS option-b, merge-before-tag) arrived with evidence tables and were resolved in minutes

### What Was Inefficient
- Verification fingerprints went stale after every later phase touched covered files — five phases needed re-verification at close (predicted as D-16, but the regeneration pass is ~1h of agent time that a per-phase refresh cadence could have avoided)
- Two interruptions (API 429 rate limit, host restart) hit the re-verification run; resume-from-transcript worked but cost a cycle
- macOS loopback-broadcast limitation was discovered empirically at execution time (phase-6 D-12) rather than probed at planning time — a one-run macos-15 probe during research would have moved the option-b decision a week earlier

### Patterns Established
- Machine-anchored docs: `<!-- quickstart-verify -->` marker blocks + PATH-shimmed doc tests riding the build-once harness
- Release tooling as go.mod tool directives (`go tool goreleaser`), tag-triggered workflow, ci.yml as an untouchable ruleset contract
- Loud-skip on platform-impossible tests (darwin broadcast) with verbatim verdict evidence in the skip message
- Executive evidence in SUMMARYs: verbatim CI verdicts, run IDs, asset counts — verifiers re-checked claims first-hand instead of trusting prose

### Key Lessons
1. A linear milestone converges verification debt — schedule fingerprint regeneration per phase, not at close
2. Empirical platform facts (broadcast behavior) belong in research probes on the real CI runner, not in plan assumptions
3. When a premise in CONTEXT.md is falsified by code (reflection not registered), fix the plan sequence immediately — the one-line tracer task made every later grpcurl example work

### Cost Observations
- ~328 commits, 19 days, 7 phases; heavy subagent delegation throughout (executor, verifier, reviewer, checker, integration, mapper roles)
- Two 429 interruptions; one Orca host restart mid-run — resume mechanics (SendMessage + transcript) recovered both without work loss

## Milestone: v1.1 — Spec Compliance and Resilience

**Shipped:** 2026-11-29 (latest patch v1.1.2)
**Phases:** 9 | **Plans:** 105 | **Tasks:** 255 | **Timeline:** 2026-11-17 → 2026-11-29 (12 days)

### What Was Built
- Statement-level spec-deviation registry (167 rows, 13 sections) and ADR 0001–0012 recording owner decisions 14.1–14.11
- Red-first stand and simulator acceptance for recovery, burst, closed-interface and persistence Critical findings
- Transport, protocol, persistence, API, observability/configuration and performance fixes that turn the red tests green
- Machine-anchored as-built documentation: configuration, formats, deployment, API, operations, architecture, simulator, ADR index, contribution/security/release guides
- Linux-only release archives with complete documentation, SBOMs and checksums; v1.1.0, v1.1.1 and v1.1.2 published
- Scheduled heavy acceptance workflow registered and proven: chaos, race soak, fuzz, nightly stand and R-01 ×20 all green

### What Worked
- Red-test gating made the four Critical findings reproducible before fixes and kept CI honest through the transition
- The registry became a machine-checked contract: structure, status grammar, non-empty Links and 736 resolving citations are all enforced
- Integration audit caught real release and documentation defects that phase-local verification missed; the patch policy closed them without moving existing tags
- Full-body release comparison and archive-content coverage tied the shipped artifacts to the repository rather than to prose
- Pre-close artifact acknowledgment separated historical deferrals from live blockers and kept the archive honest

### What Was Inefficient
- Verification fingerprints again went stale after shared planning/release changes; all nine phases needed a final regeneration pass before archival
- The first scheduled workflow was not registered until the file was touched on master; the acceptance evidence existed locally but had no hosted owner
- Two patch releases were needed after release verification found archive and documentation defects; earlier live-artifact comparison would have collapsed them into one
- The R-01 evidence-summary step still prints an older checked-in summary even when the direct hosted job passes

### Patterns Established
- Registry structure + citation guards, exact configuration cells, AST-bidirectional log catalogs and archive-content coverage as release gates
- Complete release-body comparison with trailing-newline normalization; generated changelogs disabled for curated release notes
- Scheduled acceptance workflow as the standing owner of long-running evidence, with manual dispatch on master for closeout
- Table-shaped deferred items are marked `done` directly at milestone close because the CLI writer supports bullet/heading shapes only

### Key Lessons
1. Regenerate verification after any shared planning or release-artifact change, not only after source changes
2. A workflow file on master must be touched and confirmed in the Actions API before its schedule counts as operational
3. Compare downloaded release archives with the current tree before declaring documentation shipped
4. Keep patch releases for post-release corrections; do not silently move an existing version's bytes

### Cost Observations
- 711 commits, 924 files changed, 12 days; heavy executor/verifier/reviewer/checker/integration delegation
- Three v1.1 patch tags; the final v1.1.2 artifact set matches the current tree byte-for-byte

## Cross-Milestone Trends

| Milestone | Phases | Plans | Days | Notes |
|-----------|--------|-------|------|-------|
| v1.0 | 7 | 38 | 19 | First release; all phases verified; 2 ratified overrides |
| v1.1 | 9 | 105 | 12 | Spec compliance and resilience; 3 patch releases; scheduled acceptance green |
