---
phase: 09-documentation-and-release
plan: 11
subsystem: documentation
tags: [release, goreleaser, snapshot, archive-inspection, checksums, sbom, syft, git-tag, red-runner]

requires:
  - phase: 09-documentation-and-release (09-10)
    provides: docs/setup/release-procedure.md, the demoted .goreleaser.yaml, the sliced CHANGELOG 1.1.0 header and the checksum-verified syft v1.54.0 provisioning this plan re-asserts
  - phase: 09-documentation-and-release (09-04)
    provides: the M-01…M-52 master assignment the completeness grep consumes
  - phase: 09-documentation-and-release (09-01…09-09)
    provides: every machine check the cmd/sup-kv doc-anchor suite runs together on the final tree
provides:
  - the executed full-gate record on the final tree (lint, race+cover suite, doc-anchor suite, FORMATS guard, buf gates, client-example, red-runner verdict) with the 52/52 M-completeness proof
  - the merge record (PR #37 → master, merge commit 9f7a318, CI green on all six checks) and the ON-MASTER/clean-tree precondition proof
  - the release snapshot built on merged master and inspected against the archive contract (2 Linux archives, no darwin, DEPLOYMENT.md + systemd unit inside, checksums OK, SPDX-2.3 SBOMs from syft-1.54.0)
  - the published v1.1.0 GitHub Release with the verified five-asset set, clean 1.1.0 body, and published Linux x86_64 binary reporting sup-kv v1.1.0 5db2106 go1.27.4
affects: [Phase 9 close-out, v1.1 milestone exit, STATE.md, ROADMAP.md, REQUIREMENTS.md]

actuals:
  tokens: 4200
  tasks: 3
  commits: 2

tech-stack:
  added: []
  patterns:
    - "checkpoint-shaped release execution: everything automatable runs to green, the summary records each command with its exit code and observed output, and the single irreversible act (the tag push) requires the maintainer's explicit confirmation"
    - "post-publication identity verification downloads the live release asset, checks its SHA-256 against the published digest, and executes the unpacked binary"

key-files:
  created:
    - .planning/phases/09-documentation-and-release/09-11-SUMMARY.md
  modified:
    - .planning/phases/09-documentation-and-release/09-11-SUMMARY.md
    - .planning/STATE.md
    - .planning/ROADMAP.md
    - .planning/REQUIREMENTS.md
    - .planning/state.json

key-decisions:
  - "red-runner disposition (maintainer): the R-01 row's powersave miss is a host-speed condition (CPU powersave ~1.8 GHz, recorded per 03-12); under the performance governor (maintainer-authorized temporary switch, restored after) scripts/red-runner ran 7/7 green with both mutants killed on 2026-11-28 (~06:00Z). The red-evidence run directories are DELETED by maintainer decision, not committed — the verdict lives in this summary's prose, no evidence directory is fabricated."
  - "publication was explicitly approved by the maintainer ('публикуй') and continuation after the quota interruption was explicitly approved ('продолжай'); the irreversible tag/publication was NOT repeated during this continuation."
  - "the checkpoint summary commit ad5da4e landed through record PR #38; the annotated v1.1.0 tag names that merge commit 5db2106, and this final planning-only close-out follows the same PR-only record flow without moving the tag."

requirements-completed: [DOCS-01, DOCS-08, DOCS-10]

coverage:
  - id: D1
    description: "The full gate is green on the committed final tree: make lint, make test (-race, 19 pkgs), the cmd/sup-kv doc-anchor suite (registry gate with zero unclosed rows), the FORMATS byte-identity guard, buf lint+breaking, client-example"
    requirement: DOCS-01
    verification:
      - kind: other
        ref: "make lint && make test && go test -race -count=1 ./cmd/sup-kv/ && go test -race -count=1 ./internal/app/persist/ -run TestFormatsDoc && make buf-lint && make buf-breaking && make client-example — all exit 0 (Task 1 segment, 2026-11-28)"
        status: pass
    human_judgment: false
  - id: D2
    description: "M-completeness: every M-01…M-52 row's disposition appears in exactly one of the ten 09-xx plan summaries"
    requirement: DOCS-01
    verification:
      - kind: other
        ref: "grep gate over .planning/phases/09-documentation-and-release/09-0[1-9]-SUMMARY.md + 09-10-SUMMARY.md — observed marker COMPLETE-52-52"
        status: pass
    human_judgment: false
  - id: D3
    description: "Red-runner verdict matches the frozen expectation table (7/7 rows green, both mutants killed)"
    requirement: DOCS-01
    verification:
      - kind: other
        ref: "scripts/red-runner run of 2026-11-28 ~06:00Z under the performance governor (recorded from the Task 1 segment; evidence directories deleted per maintainer disposition, verdict recorded in this summary's prose)"
        status: pass
    human_judgment: false
  - id: D4
    description: "The release procedure executed through step 4: merged-master precondition (clean tree, HEAD ancestor of origin/master), syft v1.54.0 asserted, make release-snapshot green, archive inspection passed (2 Linux archives, no darwin, DEPLOYMENT.md + sup-kv.service in each, checksums verified, SPDX-2.3 SBOMs)"
    requirement: DOCS-08
    verification:
      - kind: other
        ref: "git merge-base --is-ancestor HEAD origin/master (exit 0) && syft version (1.54.0) && make release-snapshot (exit 0, 29s) && ls dist/*.tar.gz | wc -l (2) && tar tzf inspection && (cd dist && shasum -a 256 -c checksums.txt) — all green, outputs recorded below"
        status: pass
    human_judgment: false
  - id: D5
    description: "The v1.1.0 tag is pushed on merged master and the GitHub Release verified (assets match the inspection, clean 1.1.0 body, published binary version identity, post-release links resolve)"
    requirement: DOCS-10
    verification:
      - kind: other
        ref: "git rev-parse v1.1.0^{commit} = 5db21066f17b5d4de1d5344be75ed74bdaa26cb9; merge-base ancestor check passes; release workflow 46152551979 completed success"
        status: pass
      - kind: other
        ref: "gh release view v1.1.0 — exactly 2 .tar.gz + 2 .sbom.json + checksums.txt, no darwin; body heading count 1, Unreleased count 0, phase-suffix count 0"
        status: pass
      - kind: other
        ref: "downloaded sup-kv_1.1.0_Linux_x86_64.tar.gz SHA-256 a1e377ca8d0efb41243051364d08aa8270136984cfd72a66e4a2f2e27ea657d2 matches the published asset digest; unpacked ./sup-kv --version prints 'sup-kv v1.1.0 5db2106 go1.27.4'"
        status: pass
      - kind: other
        ref: "releases/latest redirects to /releases/tag/v1.1.0; release URL HTTP 200; README releases link and CHANGELOG [1.1.0] footer present"
        status: pass
    human_judgment: false

duration: ~25 min (Tasks 1–2 segment) + resumed Task 3 verification and record close-out
completed: 2026-11-28T17:37Z
status: complete
---

# Phase 9: Documentation and Release — Plan 11 Summary

**v1.1.0 shipped: the full gate is green, the registry is closed with COMPLETE-52-52, the inspected Linux-only release is published, and the live x86_64 binary reports `sup-kv v1.1.0 5db2106 go1.27.4`.**

## Performance

- **Duration:** ~25 min for Tasks 1–2, followed by the maintainer-approved publication and a resumed Task 3 verification/close-out segment after the provider quota interruption
- **Completed:** 2026-11-28T17:37Z
- **Tasks:** 3 (full gate; merge check + snapshot inspection; tag, publication, live verification, record close-out)
- **Files modified:** 4 authored planning records (this summary, STATE.md, ROADMAP.md, REQUIREMENTS.md) plus the handler-generated `.planning/state.json`

## Accomplishments

- The full gate set is green on the final tree (recorded with the Task 1 segment): `make lint`; `make test` (-race, 19 packages); `go test -race -count=1 ./cmd/sup-kv/` (the doc-anchor suite including the registry gate — zero unclosed rows); the FORMATS byte-identity guard (`go test -race -count=1 ./internal/app/persist/ -run TestFormatsDoc`); `make buf-lint && make buf-breaking`; `make client-example`. The M-completeness grep reported **COMPLETE-52-52** over the ten 09-xx summaries.
- The red-runner disposition is RESOLVED by maintainer decision: the R-01 row's miss under powersave is a host-speed condition (CPU powersave ~1.8 GHz, recorded per 03-12). Under the performance governor (maintainer-authorized temporary switch, restored after) `scripts/red-runner` ran **7/7 green with both mutants killed** on 2026-11-28 (~06:00Z). The red-evidence run directories are DELETED (maintainer decision), not committed; the verdict lives in this prose and no evidence directory is fabricated.
- The merge precondition holds: PR #37 (`gsd/v1.1-milestone` → `master`) MERGED with CI green on all six checks (lint, gate ubuntu-latest, gate ubuntu-24.04-arm, gate macos-15, gate darwin-amd64-cross, client-example); the follow-up darwin fix `f6bb477` (udprepl SO_REUSEPORT) is included; origin/master was at merge commit `9f7a318` for the snapshot.
- Task 2 executed green end-to-end on merged master: clean tree, ON-MASTER ancestor test passed, syft v1.54.0 asserted, `make release-snapshot` exit 0 in 29s, and the archive inspection passed every contract item with outputs recorded verbatim below.
- The maintainer explicitly approved publication and continuation. Annotated tag `v1.1.0` object `ebd2a25171a4a856f8df90ea972696f3f60eef53` names commit `5db21066f17b5d4de1d5344be75ed74bdaa26cb9`; release workflow **46152551979** completed successfully and published https://github.com/Djarvur/sup-kv/releases/tag/v1.1.0.
- The live release re-verification passed: exactly five expected assets, no darwin, clean 1.1.0 body, working release links, and the downloaded Linux x86_64 archive's SHA-256 matched the published digest. Its unpacked executable printed `sup-kv v1.1.0 5db2106 go1.27.4`.

## Task Commits

- `ad5da4e` — `docs(09-11): record the gate run and stage the release snapshot inspection` (checkpoint summary; landed through record PR #38 as merge commit `5db2106`).
- The final planning-only close-out commit (this summary plus STATE.md, ROADMAP.md and REQUIREMENTS.md) is made after the state handlers run and follows the same PR-only record flow. The release tag remains on `5db2106`; it is not moved or recreated.

## The executed record

### Task 1 — full gate on the committed tree (Task 1 segment, 2026-11-28)

| Command | Result |
|---|---|
| `make lint` | exit 0 — config verify + strict golangci-lint run, no issues |
| `make test` | exit 0 — race+coverage suite green over 19 packages |
| `go test -race -count=1 ./cmd/sup-kv/` | exit 0 — doc-anchor suite incl. the registry gate, zero unclosed rows |
| `go test -race -count=1 ./internal/app/persist/ -run TestFormatsDoc` | exit 0 — FORMATS byte-identity guard |
| `make buf-lint && make buf-breaking` | exit 0 |
| `make client-example` | exit 0 |
| M-completeness grep (M-01…M-52 over the ten summaries) | `COMPLETE-52-52` |
| `scripts/red-runner` | 7/7 green, both mutants killed — under the performance governor (maintainer-authorized, restored after; ~06:00Z). The powersave R-01 miss is a host-speed condition per 03-12. Evidence directories deleted per maintainer disposition. |

### Task 2 — merge check and the release snapshot (initial segment)

Merge state — the local checkout moved to merged master:

```
$ git switch master
Switched to branch 'master'
Your branch is behind 'origin/master' by 670 commits, and can be fast-forwarded.
$ git pull --ff-only
Updating d6b2a75..9f7a318
Fast-forward
...
$ git status --porcelain | wc -l | grep -q '^0$' && echo TREE-CLEAN
TREE-CLEAN
$ git log --oneline -3
9f7a318 Merge pull request #37 from Djarvur/gsd/v1.1-milestone
f6bb477 fix(udprepl): WithAddressReuse sets SO_REUSEPORT on darwin
f7c03ea docs(09-10): update state, roadmap and requirements for the release mechanics plan
$ git merge-base --is-ancestor HEAD origin/master && echo ON-MASTER
ON-MASTER
```

Syft precondition re-asserted:

```
$ command -v syft
/home/nil/.local/bin/syft
$ syft version | grep -E '^Version:'
Version:       1.54.0
```

The release snapshot (log at `/tmp/sup-kv-09-11-snapshot.log`, 32 lines):

```
$ make release-snapshot          # exit 0
  • building snapshot...                           version=1.0.0-SNAPSHOT-9f7a318
    • building                                       paths=cmd/sup-kv binaries=sup-kv target=linux_amd64_v1
    • building                                       paths=cmd/sup-kv binaries=sup-kv target=linux_arm64_v8.0
  • archives
    • archiving                                      name=dist/sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_arm64.tar.gz
    • archiving                                      name=dist/sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz
  • software bill of materials
    • cataloging                                     cmd=syft sbom=sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_arm64.tar.gz.sbom.json
    • cataloging                                     cmd=syft sbom=sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz.sbom.json
      • took: 25s
  • calculating checksums
  • writing artifacts metadata
  • release succeeded after 29s
  • thanks for using GoReleaser!
```

The archive inspection — `ls dist/`:

```
$ ls dist/
artifacts.json
checksums.txt
config.yaml
metadata.json
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_arm64.tar.gz
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_arm64.tar.gz.sbom.json
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz.sbom.json
sup-kv_linux_amd64_v1
sup-kv_linux_arm64_v8.0
$ ls dist/*.tar.gz | wc -l
2
$ ls dist/ | grep -i darwin        # no output — grep exit 1
```

Archive contents — identical six entries in BOTH archives:

```
$ tar tzf dist/sup-kv_*Linux_x86_64.tar.gz
CHANGELOG.md
LICENSE
README.md
deploy/sup-kv.service
docs/DEPLOYMENT.md
sup-kv
$ tar tzf dist/sup-kv_*Linux_arm64.tar.gz
CHANGELOG.md
LICENSE
README.md
deploy/sup-kv.service
docs/DEPLOYMENT.md
sup-kv
```

Checksum and SBOM integrity — the plan's in-dist form and the procedure's copy-based form both verified:

```
$ (cd dist && shasum -a 256 -c checksums.txt)
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_arm64.tar.gz: OK
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_arm64.tar.gz.sbom.json: OK
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz: OK
sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz.sbom.json: OK
$ rm -rf /tmp/sup-kv-release-check && cp -r dist /tmp/sup-kv-release-check
$ cd /tmp/sup-kv-release-check && shasum -a 256 -c checksums.txt   # all four lines: OK
$ grep -o '"spdxVersion":"[^"]*"' sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz.sbom.json
"spdxVersion":"SPDX-2.3"
$ grep -o 'Tool: syft-[0-9.]*' sup-kv_1.0.0-SNAPSHOT-9f7a318_Linux_x86_64.tar.gz.sbom.json
Tool: syft-1.54.0
```

The full Task 2 verify chain ran atomically once more and printed `ON-MASTER` then `TASK2-VERIFY-CHAIN: ALL GREEN`.

### Task 3 — tag, publication, live verification and close-out

The maintainer explicitly confirmed publication (`публикуй`) and continuation after the quota interruption (`продолжай`). The tag and release were already live when this continuation began; **neither the tag nor the release was recreated, re-tagged or re-pushed**.

Tag and workflow evidence:

```
$ git fetch --tags origin && git rev-parse 'v1.1.0^{commit}'
5db21066f17b5d4de1d5344be75ed74bdaa26cb9
$ git merge-base --is-ancestor 'v1.1.0^{commit}' origin/master && echo TAG-ON-MASTER
TAG-ON-MASTER
$ git cat-file -p v1.1.0
object 5db21066f17b5d4de1d5344be75ed74bdaa26cb9
type commit
tag v1.1.0
tagger Daniel Podolsky <onokonem@users.noreply.github.com> 1795874513 +0300

sup-kv v1.1.0
$ git ls-remote --tags origin refs/tags/v1.1.0 'refs/tags/v1.1.0^{}'
ebd2a25171a4a856f8df90ea972696f3f60eef53  refs/tags/v1.1.0
5db21066f17b5d4de1d5344be75ed74bdaa26cb9  refs/tags/v1.1.0^{}
$ gh run view 46152551979 --json databaseId,status,conclusion,headSha,event,url
{"conclusion":"success","databaseId":46152551979,"event":"push","headSha":"5db21066f17b5d4de1d5344be75ed74bdaa26cb9","status":"completed","url":"https://github.com/Djarvur/sup-kv/actions/runs/46152551979"}
```

Published release: https://github.com/Djarvur/sup-kv/releases/tag/v1.1.0

Final live asset list (`gh release view v1.1.0 --json assets --jq '.assets[].name' | sort`):

```
checksums.txt
sup-kv_1.1.0_Linux_arm64.tar.gz
sup-kv_1.1.0_Linux_arm64.tar.gz.sbom.json
sup-kv_1.1.0_Linux_x86_64.tar.gz
sup-kv_1.1.0_Linux_x86_64.tar.gz.sbom.json
ARCHIVES=2 SBOMS=2 CHECKSUMS=1
NO_DARWIN=yes
```

Published asset sizes and digests (`gh release view v1.1.0 --json assets --jq '.assets[] | [.name,.size,.digest] | @tsv'`):

```
checksums.txt	414	sha256:ecf7980934b476de2f366404c1e947f0f75f3143cddd21f9fc076ab80c08442c
sup-kv_1.1.0_Linux_arm64.tar.gz	10246689	sha256:9f66cc80d26a1556163b4ec3524ed37778d0670ffdff5deccfd2f466765097fc
sup-kv_1.1.0_Linux_arm64.tar.gz.sbom.json	12972	sha256:39ac85463ca80f0ad1c184cf243064babb5c24fe0cba5c1b1d1559cf3fa292c1
sup-kv_1.1.0_Linux_x86_64.tar.gz	11168365	sha256:a1e377ca8d0efb41243051364d08aa8270136984cfd72a66e4a2f2e27ea657d2
sup-kv_1.1.0_Linux_x86_64.tar.gz.sbom.json	12985	sha256:c432ab21139a857630f4b17b99a0c0260ea30c8e85d98974fcfe4b7b2564a3b6
```

Release-body verification (`gh release view v1.1.0 --json body --jq '.body'` followed by the plan's greps):

```
BODY_HEADING_COUNT:
1
UNRELEASED_COUNT:
0
PHASE_SUFFIX_COUNT:
0
BODY_FIRST_LINES:
## [1.1.0] - 2026-11-28

The spec-compliance and resilience milestone: every documented mismatch from the
2026-11-19 v1.0 review is closed by a code fix or by an honest reference, the
spec-deviation registry ends the milestone with zero unclosed rows, and the
documentation set is machine-anchored — a documented claim that stops matching the
binary fails the build.
```

The complete tag + asset + body verify chain was re-run atomically and printed:

```
TAG_COMMIT=5db21066f17b5d4de1d5344be75ed74bdaa26cb9
checksums.txt
sup-kv_1.1.0_Linux_arm64.tar.gz
sup-kv_1.1.0_Linux_arm64.tar.gz.sbom.json
sup-kv_1.1.0_Linux_x86_64.tar.gz
sup-kv_1.1.0_Linux_x86_64.tar.gz.sbom.json
workflow_status=completed workflow_conclusion=success workflow_head=5db21066f17b5d4de1d5344be75ed74bdaa26cb9
TASK3-TAG-ASSET-BODY-VERIFY: ALL GREEN
```

Published binary identity — the live archive URL selected by `gh release view`, downloaded with `curl -fsSL`, unpacked into a fresh temporary directory, hashed, and executed:

```
$ URL=$(gh release view v1.1.0 --json assets --jq '.assets[] | select(.name | endswith("Linux_x86_64.tar.gz")) | .url')
$ printf '%s\n' "$URL"
https://github.com/Djarvur/sup-kv/releases/download/v1.1.0/sup-kv_1.1.0_Linux_x86_64.tar.gz
$ curl -fsSL -o "$DL/sup-kv_1.1.0_Linux_x86_64.tar.gz" "$URL"
$ sha256sum "$DL/sup-kv_1.1.0_Linux_x86_64.tar.gz"
a1e377ca8d0efb41243051364d08aa8270136984cfd72a66e4a2f2e27ea657d2  .../sup-kv_1.1.0_Linux_x86_64.tar.gz
$ tar xzf "$DL/sup-kv_1.1.0_Linux_x86_64.tar.gz" -C "$EX"
$ tar tzf "$DL/sup-kv_1.1.0_Linux_x86_64.tar.gz"
CHANGELOG.md
LICENSE
README.md
deploy/sup-kv.service
docs/DEPLOYMENT.md
sup-kv
$ "$EX/sup-kv" --version
sup-kv v1.1.0 5db2106 go1.27.4
$ printf '%s\n' "$VERSION" | grep -qE '^sup-kv v1\.1\.0 ' && echo BINARY_IDENTITY=PASS
BINARY_IDENTITY=PASS
```

The downloaded archive's SHA-256 is identical to the release asset digest recorded above.

Post-release link verification:

```
$ grep -n 'releases' README.md
44:[GitHub releases page](https://github.com/Djarvur/sup-kv/releases) and unpack
$ grep -n '^\[1\.1\.0\]:' CHANGELOG.md
133:[1.1.0]: https://github.com/Djarvur/sup-kv/releases/tag/v1.1.0
$ curl -fsSI https://github.com/Djarvur/sup-kv/releases/latest | grep -i '^location'
location: https://github.com/Djarvur/sup-kv/releases/tag/v1.1.0
$ curl -fsS -o /dev/null -w 'release_status=%{http_code}\n' https://github.com/Djarvur/sup-kv/releases/tag/v1.1.0
release_status=200
```

## Decisions Made

- Red-runner disposition per maintainer decision: the performance-governor verdict is accepted as the gate record; evidence directories were deleted, not committed; the verdict lives in this prose.
- Publication and continuation were explicitly approved by the maintainer. The already-published tag and release were verified in place, never recreated.
- The initial checkpoint record landed through PR #38, and the annotated tag names its merge commit `5db2106`. This planning-only final close-out uses the same PR-only record flow; the release tag remains untouched.

## Deviations from Plan

None — the plan's irreversible publication happened once, after explicit maintainer approval. The continuation re-ran only the read-only verification steps and completed the record/state close-out; it did not repeat the tag push or release publication. The red-runner governor re-run remains the maintainer's recorded disposition of the host-speed condition.

## Issues Encountered

The initial execution paused at the publication checkpoint, then the provider quota interrupted the continuation after publication had succeeded. No release defect was found: fresh tag, workflow, asset, body, checksum, binary-identity and link verification all passed.

## User Setup Required

None — no external service configuration required.

## Milestone closure

- **Registry:** zero unclosed rows on the final tree (`TestSpecDeviationsNoUnclosedRows` green).
- **M-completeness:** `COMPLETE-52-52`.
- **Release:** v1.1.0 published with the inspected two-Linux-archive asset set, checksums and SBOMs; the live binary identity is `sup-kv v1.1.0 5db2106 go1.27.4`.
- **Phase 9 / v1.1 milestone:** documentation is as-built and machine-anchored, all 52 documented mismatches are closed, and the release ships.

## Self-Check: PASSED

- The summary exists and records the real Task 1, Task 2 and Task 3 outputs.
- The tag object `ebd2a25171a4a856f8df90ea972696f3f60eef53` resolves to the merged-master commit `5db21066f17b5d4de1d5344be75ed74bdaa26cb9`.
- Workflow `46152551979` is completed/success; the live release has the five expected assets and a clean body.
- The published x86_64 archive digest matches the downloaded bytes and its executable reports v1.1.0.

---
*Phase: 09-documentation-and-release*
*Completed: 2026-11-28 — Plan 09-11 complete; v1.1.0 shipped*
