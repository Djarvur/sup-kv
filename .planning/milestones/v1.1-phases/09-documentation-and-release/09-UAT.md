---
status: passed
phase: 09-documentation-and-release
source: [09-VERIFICATION.md]
started: "2026-11-28T21:35:00+03:00"
updated: "2026-11-29T00:10:00+03:00"
audit_acknowledged:
  milestone: v1.1
  at: 2026-11-29
  gap_snapshot: "passed::scenarios=0"
---

## Current Test

number: 1
name: Decide how to correct the already-published v1.1.0 archives
expected: |
  The maintainer chooses one: publish v1.1.1 with the corrected full-doc archives;
  replace the v1.1.0 assets under the existing tag; or leave v1.1.0 unchanged and
  carry the fix into future releases. The chosen action is recorded and executed.
awaiting: none — completed

## Tests

### 1. Decide how to correct the already-published v1.1.0 archives
expected: The release artifacts match the corrected documentation-packaging contract, or the maintainer explicitly accepts the old v1.1.0 archives as historical.
result: passed — maintainer chose the patch path; v1.1.1 published and verified on 2026-11-29

## Summary

total: 1
passed: 1
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

None. Resolution:

- v1.1.1 tag `142547f` published via release workflow `46247455079` (success).
- Release: https://github.com/Djarvur/sup-kv/releases/tag/v1.1.1
- Exactly five assets: checksums.txt, two Linux archives, two SPDX-2.3 SBOMs
  (syft 1.54.0). All four checksum lines verified OK.
- Both archives contain the exact 32-entry set (26 docs pages + root docs +
  systemd unit + binary); x86_64 binary reports `sup-kv v1.1.1 142547f go1.27.4`.
- Published body matches the complete 1.1.1 CHANGELOG slice after trailing-newline
  normalization; no generated changelog.
- v1.1.0 release notes now carry a prominent patch notice linking to v1.1.1.
- The release procedure's full-body comparison was corrected to normalize trailing
  newlines on both sides (PR #44, master `995c65a`).
