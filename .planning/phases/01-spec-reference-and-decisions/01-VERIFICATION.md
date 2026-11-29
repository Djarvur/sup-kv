---
phase: 01-spec-reference-and-decisions
verified: 2026-11-29T11:19:51.642Z
status: passed
score: "8/8 must-haves verified"
covered_files:
  - ".gitignore"
  - ".planning/PROJECT.md"
  - ".planning/REQUIREMENTS.md"
  - ".planning/ROADMAP.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-01-PLAN.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-01-SUMMARY.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-02-PLAN.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-02-SUMMARY.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-03-PLAN.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-03-SUMMARY.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-04-PLAN.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-04-SUMMARY.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-CONTEXT.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-RESEARCH.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-REVIEW-DISPOSITION.md"
  - ".planning/phases/01-spec-reference-and-decisions/01-VALIDATION.md"
  - "Makefile"
  - "cmd/sup-kv/architecture_test.go"
  - "cmd/sup-kv/deviations_test.go"
  - "docs/IDEA.md"
  - "docs/SPEC-DEVIATIONS.md"
  - "docs/adr/0001-snapshot-load-full-rollback.md"
  - "docs/adr/0002-create-if-absent-blocked-by-tombstone.md"
  - "docs/adr/0003-dump-policy-unchanged.md"
  - "docs/adr/0004-no-conflict-journal.md"
  - "docs/adr/0005-interface-closed-until-full-key-list.md"
  - "docs/adr/0006-startup-gate-empty-wait.md"
  - "docs/adr/0007-public-proto-consumer-zone.md"
  - "docs/adr/0008-metrics-off-by-default.md"
  - "docs/adr/0009-multi-node-support.md"
  - "docs/adr/0010-darwin-development-only.md"
  - "docs/adr/0011-value-limit-60kib-kept.md"
  - "docs/adr/0012-equal-version-tiebreak.md"
  - "docs/adr/README.md"
  - "docs/reviews/2026-11-19-v1.0/REVIEW.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/docs-audit.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/README.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/clock/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/persist/review_envelope_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/persist/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/repl/review_bench_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/repl/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/storage/review_bench_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/app/storage/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/metrics/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/engine/internal/persistfile/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/app/repl/review_repro_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/reviewprobe/persist_probe_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/reviewprobe/probe_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/reviewprobe/socket_probe_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/reviewprobe/synctail2_probe_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/reviewprobe/synctail3_probe_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/repl/internal/reviewprobe/synctail_probe_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/out/bench_darwin.txt"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/out/bench_linux.txt"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/out/mutations.jsonl"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/out/seed_sweep_1_600.txt"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/probe/sup-kv/internal/app/persist/zz_fuzz_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/probe/sup-kv/internal/app/persist/zz_probe_contain_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/probe/sup-kv/internal/app/repl/zz_probe3_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/probe/sup-kv/internal/app/repl/zz_probe4_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/probe/sup-kv/internal/udprepl/zz_fuzz_internal_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/probe/sup-kv/internal/udprepl/zz_probe_big_test.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/scripts/flaketally.py"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/scripts/mutate.py"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/scripts/mutate_b.py"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/scripts/mutlist.py"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/scripts/mutlist2.py"
  - "docs/reviews/2026-11-19-v1.0/evidence/repro/tests/scripts/muttable.py"
  - "docs/reviews/2026-11-19-v1.0/evidence/review-engine.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/review-repl-api.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/RESULTS.md"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/cpu-a-storm.pprof"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/docker-compose.yml"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/g.sh"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/probe.sh"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/seed.sh"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/src-cmd/durcheck/main.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/src-cmd/loadgen/main.go"
  - "docs/reviews/2026-11-19-v1.0/evidence/stand/storm-monitor.log"
  - "docs/reviews/2026-11-19-v1.0/evidence/test-audit.md"
  - "docs/reviews/2026-11-19-v1.0/go.mod"
  - "go.mod"
  - "internal/app/persist/confirm.go"
  - "internal/app/persist/engine.go"
  - "internal/app/repl/decision_coverage_test.go"
  - "internal/app/storage/store.go"
covered_digest: "v4:sha256:c840e03ac8f7f3d6367a9b86cd1b93a0b8b0341ae04fe60ddeeb2214d033963f"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: "6/8"
  gaps_closed:
    - "Restored the distinct Exchange scenarios heading; the registry again has the exact 13 trace-matching headings."
    - "Added resolving Links evidence to S-PERS-06 and S-SEM-03; every registry row now has non-empty Links."
    - "Added TestSpecDeviationsStructure to pin exact headings and non-empty Links for every row."
  gaps_remaining: []
  regressions: []
---

# Phase 1: Spec Reference and Decisions — Verification Report

**Phase Goal:** Every deviation between sup-kv and its Spec is visible and every settled owner decision is recorded — a reader can always answer "does sup-kv implement Spec statement X, and if not, who decided that and where is the code?"

**Verified tree:** branch `fix/milestone-audit-gaps` at `ee9f2e45dd801a23f6096019e1754996c755ad59`, including the uncommitted Phase 1 fixes in `docs/SPEC-DEVIATIONS.md` and `cmd/sup-kv/deviations_test.go`.
**Verified:** 2026-11-29T11:19:51.642Z
**Status:** **passed**

Re-verification confirms both previous gaps are closed. The registry again has the exact 13 trace-matching sections, every one of its 167 rows has non-empty Links evidence, and the new structure test prevents either regression. All Phase 1 must-haves now hold on this working tree.

## Goal Achievement

Must-haves are the four ROADMAP success criteria (T1–T4) plus the non-duplicating PLAN frontmatter truths (T5–T8).

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | A deviation registry maps every Spec statement ID to a decision and a code/ADR link, findable in one lookup (SC-1) | VERIFIED | `docs/SPEC-DEVIATIONS.md` has exactly 167 unique IDs, matching the local-only trace 1:1. All 167 Links cells are non-empty. `S-PERS-06` (line 163) now cites `internal/app/persist/engine.go:200-224`, `internal/app/persist/confirm.go:98-130,184-221` and ADR 0003; `S-SEM-03` (line 178) cites `internal/app/storage/store.go:284-365` and the multi-key-transaction Out-of-Scope decision. The cited code was read and matches the row semantics. |
| 2 | Every review §7 deviation (S-01, S-02, S-06, S-07, S-08, S-12) is closed by code or an accepted-deviation entry, with no empty/TBD row (SC-2) | VERIFIED | S-01 (`S-PERS-12`) is `implemented` with rollback code/tests and ADR 0001; S-02 (`S-PROTO-14`, `S-ALG-CU-09`, `S-PERS-13`, `S-SEM-08`) is `implemented`; S-06 (`S-HLC-13`, `S-FAIL-14`) is `implemented`; S-07 (`S-ALG-CU-08`, `S-PERS-09`, `S-PROTO-04`, `S-FAIL-17`) is `implemented`; S-08 families are `implemented`; S-11 remains four `consumer-zone` rows plus `deferred-v2(SNAP-01)`; S-12 closes in the preamble at lines 22–24. Zero empty statuses and zero `TBD`/`FIXME`/`XXX` markers. |
| 3 | Eleven ADRs record decisions 14.1–14.11, including the 14.5(6) `Unavailable` and 14.7 consumer-side last-read-value confirmations (SC-3) | VERIFIED | ADRs 0001–0011 exist and are tracked. Their `review-decision` values cover 14.1–14.11 exactly once. The exact reopenable line appears only in ADR 0005 and ADR 0007. ADR 0012 is a later P-07 addition and does not displace the 14.x set. |
| 4 | `docs/IDEA.md` is marked historical so readers do not mistake it for current behavior (SC-4) | VERIFIED | The six-line loud banner is above the H1 and links README, OPERATIONS and EXAMPLES. Banner commit `3b9569d` is 6 additions / 0 deletions. The post-banner body hash equals the pre-banner body hash (`af429d22…dd`), and there is no later diff to `docs/IDEA.md`; the five D-13 journal promises remain historical under the banner. `.planning/PROJECT.md:67` agrees. |
| 5 | Review artifacts are committed at the flattened path, the non-public `internal/` directory is guarded, and stale pre-move references are swept (plan 01) | VERIFIED | `REVIEW.md` plus 46 evidence files are tracked; the nested review `go.mod` makes 48 tracked files under the review root. `.gitignore:42` matches the protected path. Zero tracked paths exist under the protected prefix and none of the four protected filenames is tracked anywhere. The old nested directory and zip are absent. The stale-path sweep outside phase/milestone archives returns zero files. |
| 6 | Registry structure follows D-06/D-07/D-08: 167 rows, 13 trace-matching sections, six-value enum, no empty cells, own-words summaries (plan 02) | VERIFIED | Row count 167; 17 prefixes contiguous; exact ID set; exactly 13 headings in the required order, with `### Exchange scenarios` at line 145 before `S-SCN-01`; zero empty statuses; zero empty Links; zero off-enum statuses; zero exact-copy summaries. Status census: 148 `implemented`, 12 `superseded-by-amendment`, 4 `consumer-zone`, 1 `deferred-v2(SNAP-01)`, 1 `accepted-deviation(ADR 0008)`, 1 `accepted-deviation(ADR 0012)` = 167. `TestSpecDeviationsStructure` passes. |
| 7 | Each Phase 1 ADR carries the 14.x ↔ ADR ↔ informed-REQ mapping in lowercase frontmatter and slim-MADR shape (plan 03) | VERIFIED | All 11 Phase 1 ADRs have exactly `adr`, `review-decision`, `informs`, `date`, `status`. ADR 0002 intentionally has `informs: []`; ADR 0011 records the honest loss-share measurement gap; zero options-analysis headings. ADR 0005 and ADR 0007 place the loud line directly under the H1. |
| 8 | Cross-artifact consistency, publication sweeps, lint and tests are green on the working tree (plan 04) | VERIFIED | Every registry-cited ADR (`0001`, `0004`, `0007`, `0008`, `0012`) resolves. The spec-identifying-string sweep over committed review material returns zero. `make lint` exits 0. `make test` exits 0 with 19 package results, 15 `ok`, zero `FAIL`. Fresh targeted tests pass, including 736 resolved registry citations and all 11 decision-reference checks. |

**Score:** 8/8 truths verified (0 present-but-behavior-unverified).

No truth depends on a runtime state transition, cancellation, cleanup or ordering invariant, so `behavior_unverified` is zero.

## Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `docs/SPEC-DEVIATIONS.md` | Preamble + 13 trace-matching sections + 167 complete D-06 rows | VERIFIED | 167 unique IDs, exact 13-heading order, valid statuses, non-empty Links on every row. |
| `docs/adr/0001..0011-*.md` | 11 slim-MADR ADRs for decisions 14.1–14.11 | VERIFIED | All 11 tracked with complete mapping. ADR 0012 and the ADR index are legitimate later additions. |
| `docs/reviews/2026-11-19-v1.0/REVIEW.md` | Committed §7/§13/§14 source | VERIFIED | Tracked; used for closure and decision cross-checks. |
| `docs/reviews/2026-11-19-v1.0/evidence/` | 46-file committed evidence archive | VERIFIED | Exactly 46 tracked evidence files; all included in the fingerprint. |
| `.gitignore` | Durable guard for the non-public review material | VERIFIED | Line 42 matches; `git check-ignore -v` succeeds. |
| `docs/IDEA.md` | Loud historical banner; Phase 1 body byte-untouched | VERIFIED | Banner present; body hash matches the pre-banner body. |
| `.planning/PROJECT.md` | Historical-intent parenthetical and post-move review path | VERIFIED | Line 67 names the historical document and as-built trio; the Out-of-Scope table records the per-key atomicity boundary. |

**Artifacts:** 7/7 verified.

## Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `.gitignore` | Protected `internal/spec-trace.md` | `git check-ignore -v` | WIRED | Match at `.gitignore:42`; zero tracked protected paths. |
| `docs/IDEA.md` | README / OPERATIONS / EXAMPLES | Banner relative links | WIRED | All three as-built links are in the banner. |
| `.planning/PROJECT.md` | `docs/IDEA.md` | Historical parenthetical | WIRED | Line 67 points to the banner and as-built trio. |
| `docs/SPEC-DEVIATIONS.md` | Local-only trace | ID join and own-words audit | WIRED | 167 IDs match exactly; 17 prefixes contiguous; zero exact-copy summaries. The intentionally untracked trace is evidence for this audit but is not fingerprint-covered. |
| `docs/SPEC-DEVIATIONS.md` | ADR files | `ADR NNNN` references | WIRED | Cited set `{0001, 0004, 0007, 0008, 0012}` resolves with zero unmatched files. |
| `docs/SPEC-DEVIATIONS.md` | Committed review | Preamble and Links references | WIRED | Preamble cites the review; 56 `REVIEW` mentions occur in the registry. |
| `docs/adr/0001` | REVIEW §14 row 1 | Frontmatter and Links | WIRED | `review-decision` cites 14.1 and Links names the affected registry rows. |
| `docs/adr/0005` | `.planning/REQUIREMENTS.md` | `informs: [PROTO-01]` and D-11 wording | WIRED | The acceptance wording is mirrored verbatim. Its separate stale reverse-link sentence is a non-blocking warning below. |
| Every registry row | Code, ADR or decision evidence | Non-empty Links cell | WIRED | 167/167 rows have evidence; `TestSpecDeviationsStructure` enforces this. |

**Wiring:** 9/9 consolidated connections verified.

## Requirements Coverage

| Requirement | Source plans | Description | Status | Evidence |
|------------|-------------|-------------|--------|----------|
| SPEC-01 | 01-01, 01-02, 01-04 | Complete statement registry, §7 closure, historical IDEA | SATISFIED | Exact 167-ID registry, 13 sections, non-empty Links on every row, closed §7 families, historical banner and publication safety. |
| SPEC-02 | 01-03, 01-04 | ADRs 14.1–14.11 including both accepted-by-default confirmations | SATISFIED | Truths 3 and 7; ADR mapping and D-11 placement pass. |

**Coverage:** 2/2 requirements satisfied. No orphaned requirement IDs exist.

## Decision Coverage

| Decisions | Current-tree result | Evidence |
|-----------|-------------------|----------|
| D-01 / D-04: publish review evidence, never the protected Spec directory | HONORED | Guard matches; zero protected files tracked; string sweep clean. |
| D-02 / D-03: flattened review layout, stale refs swept, zip removed | HONORED | Post-move refs present; old path/zip absent; stale sweep zero. |
| D-05: rows grouped under trace-matching section headings | HONORED | Exact 13 headings restored, including Exchange scenarios before S-SCN-01. |
| D-06 / D-07: own-words D-06 rows, all IDs seeded, complete links | HONORED | Exact 167-ID join, zero substring copies, 167/167 non-empty Links cells. |
| D-08: fixed six-value enum and §7 closure mapping | HONORED | Zero off-enum/empty statuses; all §7 families closed; zero unclosed rows. |
| D-09 / D-10: slim English ADRs with explicit mapping | HONORED | 11 Phase 1 ADRs, five frontmatter keys each, 14.1–14.11 exactly once. |
| D-11: loud accepted-by-default lines | HONORED | Exact line only in ADR 0005 and ADR 0007. |
| D-12 / D-13: historical banner, no Phase 1 body edit | HONORED | Six-line banner; pre/post body hashes match. |

## Automated Evidence

| Check | Result |
|--------|--------|
| Registry row count / uniqueness | PASS — 167 rows, 167 unique IDs |
| Registry ↔ trace ID sets | PASS — exact equality; no missing or extra IDs |
| Prefix contiguity | PASS — 17 prefixes, each count equals max suffix |
| Trace-matching section layout | PASS — exact 13 headings in order |
| Status emptiness / grammar | PASS — zero empty; zero off-enum |
| Current status census | PASS — 148 implemented + 12 superseded + 4 consumer-zone + 2 accepted-deviation + 1 deferred = 167 |
| Unclosed `fixed-in-v1.1(...)` table cells | PASS — zero |
| Own-words exact-substring audit | PASS — zero copied summaries |
| Non-empty Links cells | PASS — 167/167 |
| `TestSpecDeviationsStructure` | PASS — exact headings and non-empty Links enforced |
| §7 closure families | PASS — S-01/S-02/S-06/S-07/S-08 implemented; S-11 consumer/deferred; S-12 preamble |
| ADR corpus | PASS — 12 total; Phase 1 subset exactly 0001–0011 |
| ADR frontmatter and 14.x mapping | PASS — five keys each; 14.1–14.11 exactly once |
| D-11 placement | PASS — exactly ADR 0005 and ADR 0007 |
| Registry → ADR resolution | PASS — zero unresolved |
| `TestSpecDeviationsLinksResolve` | PASS — 736 path/symbol/test citations across 167 rows |
| `TestSpecDeviationsNoUnclosedRows` / grammar matrix | PASS |
| `TestADRIndex` | PASS — bidirectional file/index correspondence |
| `TestDecisions_referencedByTests` | PASS — all 11 decisions named in tests |
| Publication guard / tracked protected files | PASS — check-ignore match; zero tracked |
| Spec-identifying-string sweep | PASS — zero hits in committed REVIEW/evidence |
| Stale pre-move path sweep | PASS — zero tracked files outside archives |
| `make lint` | PASS — config verify and strict lint run exit 0 |
| `make test` | PASS — `go test -race -cover ./...` exit 0; zero FAIL |
| Debt-marker sweep | PASS — zero `TBD`/`FIXME`/`XXX`/`TODO` in registry, ADRs, IDEA and guard |

The fingerprint was computed with `gsd_run query verification.fingerprint` over the covered set. Its `covered_files` and `covered_digest` are copied verbatim in frontmatter. The covered set now also includes the three implementation files cited by the repaired rows. The protected local-only trace was read for the ID and substring audits but deliberately excluded from the fingerprint because it must remain untracked and clone-independent.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `docs/adr/0005-interface-closed-until-full-key-list.md` | 56–58 | Claims four registry rows cite ADR 0005 and still close as `fixed-in-v1.1(PROTO-01)` | WARNING | Zero registry rows cite ADR 0005; all four are now `implemented`. The ADR decision itself and the registry's code/test links remain resolvable. This is the still-open WR-01 finding and does not affect a Phase 1 must-have. |
| `.planning/phases/01-spec-reference-and-decisions/01-REVIEW-DISPOSITION.md` | 5–43 | Historical ledger records nine findings open | INFO | The ledger was not re-triaged in this regeneration. WR-01 remains reproducible; IN-01's original enum problem is addressed by ADR 0012 and the stricter grammar, but the ledger still says open. |

No blockers, debt markers or placeholder implementations were found in the authored Phase 1 artifacts.

## Human Verification Required

None. All Phase 1 must-haves are verified programmatically on the working tree. No runtime behavior is asserted by this phase, and the editorial-judgment items were already reviewed during execution. This pass does not re-open owner decisions 14.1–14.11.

## Gaps Summary

**No gaps found.** Both prior gaps are closed and protected by `TestSpecDeviationsStructure`. The phase goal is achieved: every one of the 167 statement IDs has a status and evidence link, every §7 deviation family is closed, all eleven owner decisions have ADRs with the two required accepted-by-default lines, and the historical/publication controls remain intact.

No Phase 1 item remains deferred.

## Verification Metadata

**Verification approach:** Goal-backward, from the Phase 1 goal and ROADMAP success criteria.
**Must-haves source:** `.planning/ROADMAP.md` Phase 1 SC-1–SC-4 plus non-duplicating PLAN frontmatter truths.
**Automated checks:** 25 passed, 0 failed.
**Human checks required:** 0.
**Source modifications by this verification pass:** None; only this verification report was written. The registry and test fixes were already present on `fix/milestone-audit-gaps`.

---

_Verified: 2026-11-29T11:19:51.642Z_
_Verifier: ZCode_
