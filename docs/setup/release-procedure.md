# Release procedure: v1.1.1

The tag → snapshot → verify → tag-push → release-verify path for a sup-kv release.
This document is the executed audit trail: every command below is re-runnable verbatim,
and each step records its expected output beside it. The v1.1.1 run reuses the procedure
proven on v1.1.0; the snapshot-shaped outputs recorded on 2026-11-28 were from the
pre-release snapshot at commit `fbda859`.

- Pipeline: the `go.mod`-pinned goreleaser tool directive (`go tool goreleaser`,
  v2.20.2) driven by [`.goreleaser.yaml`](../../.goreleaser.yaml); the tag-triggered
  [`.github/workflows/release.yml`](../../.github/workflows/release.yml) is what
  publishes on GitHub. Nothing here invents new machinery — it drives the existing
  Makefile targets and workflow.
- One machine, serial steps: snapshot → inspection → tag, in this document's order.
  The inspection gates the tag; never tag an uninspected snapshot.
- The snapshot is re-runnable: `make release-snapshot` (`--snapshot --clean`) rebuilds
  `dist/` from scratch and the inspection below re-runs on any re-snapshot. A failed
  snapshot is left in `dist/` for diagnosis — nothing cleans up after itself; read the
  log, fix, and re-snapshot.
- The tag is the one-way act: pushing a `v*` tag fires the release workflow and
  publishes the release with the assets the config defined. Everything before it is
  reversible; it is not. The tag step is reserved for the final plan after every gate
  is green on merged `master`.

## 1. Prerequisites

The phase branch is merged to `master` (PR-only — direct pushes are rejected by the
[branch-protection ruleset](./branch-protection.md)), the tree is clean, and `master`
is current:

```bash
git status --porcelain   # must print nothing
git fetch origin && git pull --ff-only
# expected: "Already up to date." (or the fast-forward to the release commit)
```

The snapshot's `sboms` pipe shells out to `syft` — the same version-pinned
provisioning the release workflow gets from
`anchore/sbom-action/download-syft@v0.24.3` (which resolves syft v1.54.0). Assert it
on PATH before snapshotting:

```bash
syft version | grep -E '^Version:'
# expected: Version:       1.54.0
```

If it is missing or unpinned, provision it as a checksum-verified GitHub-release
download — never a package-manager install, and `--skip=sbom` is NEVER the workaround
(`checksums.txt` hashes the SBOM files and the archive contract counts them as
assets):

```bash
DL=$(mktemp -d /tmp/syft-dl.XXXXXX) && EX=$(mktemp -d /tmp/syft-ex.XXXXXX)
curl -fsSL -o "$DL/syft_1.54.0_linux_amd64.tar.gz" \
  https://github.com/anchore/syft/releases/download/v1.54.0/syft_1.54.0_linux_amd64.tar.gz
curl -fsSL -o "$DL/syft_1.54.0_checksums.txt" \
  https://github.com/anchore/syft/releases/download/v1.54.0/syft_1.54.0_checksums.txt
grep 'syft_1.54.0_linux_amd64.tar.gz' "$DL/syft_1.54.0_checksums.txt" | shasum -a 256 -c -
# expected: syft_1.54.0_linux_amd64.tar.gz: OK
tar -xzf "$DL/syft_1.54.0_linux_amd64.tar.gz" -C "$EX" syft
install -m 0755 "$EX/syft" "$HOME/.local/bin/syft"   # or /usr/local/bin with sudo
rm -rf "$DL" "$EX"
```

Executed 2026-11-28: the checksum line printed `OK` and `syft version` reported
`Version:       1.54.0`.

## 2. Gates on master

```bash
make lint
# expected: exit 0 — config verify passes, then the strict golangci-lint run
#           reports no issues (~1–2 min)

make test
# expected: exit 0 — the race+coverage suite over all packages is green
#           (~10 min; the verbatim ok-line transcript is recorded at the v1.1.0 run)
```

Both must pass on the exact commit the tag will name. A red gate stops here — nothing
publishes until `master` is green.

## 3. The release snapshot

```bash
make release-snapshot
# expected: exit 0; dist/ populated. Executed 2026-11-28 at commit fbda859, the run
#           ended:
#     • calculating checksums
#     • writing artifacts metadata
#     • release succeeded after 25s
#     • thanks for using GoReleaser!
```

`--snapshot` builds every configured target plus checksums into `dist/` with no tag
and no publishing. Re-running it rebuilds `dist/` from scratch (`--clean`); the
inspection in step 4 re-runs unchanged after any re-snapshot.

## 4. Archive inspection

The asset set the config defines becomes the shipped contract at tag time — inspect
it here, before the tag exists.

```bash
ls dist/
# expected: EXACTLY two archives (Linux x86_64 + arm64) with one .sbom.json per
#           archive, checksums.txt, artifacts.json, metadata.json, config.yaml and
#           the two unpacked build directories — and no darwin artifact anywhere.
#           Snapshot run 2026-11-28 (tagged release names swap the
#           1.0.0-SNAPSHOT-<sha> form for 1.1.0):
#     artifacts.json
#     checksums.txt
#     config.yaml
#     metadata.json
#     sup-kv_1.0.0-SNAPSHOT-fbda859_Linux_arm64.tar.gz
#     sup-kv_1.0.0-SNAPSHOT-fbda859_Linux_arm64.tar.gz.sbom.json
#     sup-kv_1.0.0-SNAPSHOT-fbda859_Linux_x86_64.tar.gz
#     sup-kv_1.0.0-SNAPSHOT-fbda859_Linux_x86_64.tar.gz.sbom.json
#     sup-kv_linux_amd64_v1
#     sup-kv_linux_arm64_v8.0
```

Each archive carries the binary, the root references and unit, and all 26
required `docs/` pages (plus the linked root `AGENTS.md`):

```bash
tar tzf dist/sup-kv_*Linux_x86_64.tar.gz
tar tzf dist/sup-kv_*Linux_arm64.tar.gz
# expected, for BOTH archives:
#     AGENTS.md
#     CHANGELOG.md
#     LICENSE
#     README.md
#     deploy/sup-kv.service
#     docs/04-MULTI-NODE.md
#     docs/API.md
#     docs/ARCHITECTURE.md
#     docs/CONFIGURATION.md
#     docs/DEPLOYMENT.md
#     docs/EXAMPLES.md
#     docs/FORMATS.md
#     docs/IDEA.md
#     docs/OPERATIONS.md
#     docs/PERFORMANCE.md
#     docs/SIMULATOR.md
#     docs/SPEC-DEVIATIONS.md
#     docs/adr/0001-snapshot-load-full-rollback.md
#     docs/adr/0002-create-if-absent-blocked-by-tombstone.md
#     docs/adr/0003-dump-policy-unchanged.md
#     docs/adr/0004-no-conflict-journal.md
#     docs/adr/0005-interface-closed-until-full-key-list.md
#     docs/adr/0006-startup-gate-empty-wait.md
#     docs/adr/0007-public-proto-consumer-zone.md
#     docs/adr/0008-metrics-off-by-default.md
#     docs/adr/0009-multi-node-support.md
#     docs/adr/0010-darwin-development-only.md
#     docs/adr/0011-value-limit-60kib-kept.md
#     docs/adr/0012-equal-version-tiebreak.md
#     docs/adr/README.md
#     docs/reviews/2026-11-19-v1.0/REVIEW.md
#     sup-kv
```

Checksum and SBOM integrity, verified from a copy of `dist/` (so the verification
never touches the working tree's own artifacts and a concurrent re-snapshot cannot
race the check):

```bash
rm -rf /tmp/sup-kv-release-check && cp -r dist /tmp/sup-kv-release-check
cd /tmp/sup-kv-release-check && shasum -a 256 -c checksums.txt
# expected: every line prints OK — the two archives and their two SBOMs
cd -
```

Executed 2026-11-28: all four lines (`...Linux_arm64.tar.gz`,
`...Linux_arm64.tar.gz.sbom.json`, `...Linux_x86_64.tar.gz`,
`...Linux_x86_64.tar.gz.sbom.json`) printed `OK`, and the SBOM headers read
`"spdxVersion":"SPDX-2.3"` with `"Tool: syft-1.54.0"`.

## 5. The tag — THE ONE-WAY STEP

Publishing starts here. Everything above is re-runnable; this step is not. Only after
steps 1–4 are green on the commit being tagged:

```bash
git tag -a v1.1.1 -m "sup-kv v1.1.1" && git push origin v1.1.1
# expected: the tag lands; the release workflow fires on the push
#           (.github/workflows/release.yml runs go tool goreleaser release --clean)
```

Watch the run (`gh run watch` or the Actions tab). A failure here is diagnosed from
the workflow log; the snapshot gate of step 3 is the reason this step has no config
surprises left.

## 6. Release verification

```bash
gh release view v1.1.1 --json assets --jq '.assets[].name' | LC_ALL=C sort
# expected — exactly the same five assets inspected in step 4:
#   checksums.txt
#   sup-kv_1.1.1_Linux_arm64.tar.gz
#   sup-kv_1.1.1_Linux_arm64.tar.gz.sbom.json
#   sup-kv_1.1.1_Linux_x86_64.tar.gz
#   sup-kv_1.1.1_Linux_x86_64.tar.gz.sbom.json

# Intended body: the complete 1.1.1 CHANGELOG section. Normalize every
# trailing newline to exactly one — the template stops before the newline
# that precedes the next section, while awk would retain the blank separator.
perl -0ne '
  if (/^(## \[1\.1\.1\].*?)(?=^## \[1\.1\.0\])/ms) {
    $s = $1; $s =~ s/\n+\z/\n/; print $s;
  }
' CHANGELOG.md > /tmp/sup-kv-intended-body.md

# Exact API body: gh's --jq printer adds one newline, so remove exactly that
# one. Then normalize only an absent final newline to one; existing newlines
# are never collapsed or stripped.
gh release view v1.1.1 --json body --jq .body |
  perl -0pe 's/\n\z//' > /tmp/sup-kv-published-body.raw
perl -0pe '$_ .= "\n" unless /\n\z/' \
  /tmp/sup-kv-published-body.raw > /tmp/sup-kv-published-body.md

cmp /tmp/sup-kv-intended-body.md /tmp/sup-kv-published-body.md
# expected: exit 0 and no output — the COMPLETE bodies are identical.
```

The live v1.1.0 body was already corrected to the exact 1.1.0 slice with no
generated `## Changelog`; the recorded release-body capture is 5,314 bytes,
including its final newline. This full-body comparison replaces the old
`[Unreleased]`/`(Phase ` substring checks, which could not detect an appended
generated changelog. The intended slice and the published body must match in
full; only the final-newline presence normalized above is allowed to differ.

## 7. Post-release

The two links a reader hits first must resolve against the new release:

```bash
grep -n 'releases' README.md   # the Install-from-release section's link
curl -fsSI https://github.com/Djarvur/sup-kv/releases/latest | grep -i '^location'
# expected: the location header resolves to .../releases/tag/v1.1.1
grep -n '^\[1\.1\.1\]:' CHANGELOG.md
# expected: [1.1.1]: https://github.com/Djarvur/sup-kv/releases/tag/v1.1.1
curl -fsSI https://github.com/Djarvur/sup-kv/releases/tag/v1.1.1 | head -1
# expected: HTTP/2 200 (or HTTP/1.1 200 OK)
```

The shipped binary identity closes the loop: download an archive from the release,
unpack it, and run `./sup-kv --version` — it must report `sup-kv v1.1.0 <commit>
<goversion>` (the ldflags stamp matches the tag per `.goreleaser.yaml`'s version
identity contract).

## Re-verification after a re-snapshot

Steps 3–4 are the only snapshot-coupled steps, and both re-run verbatim after any
`make release-snapshot`. Step 5 is the only state the procedure cannot redo: a pushed
tag is published history. If step 4 fails, do not tag — fix the config, re-snapshot,
re-inspect.
