---
status: testing
phase: 09-documentation-and-release
source: [09-VERIFICATION.md]
started: "2026-11-28T21:35:00+03:00"
updated: "2026-11-28T21:35:00+03:00"
---

## Current Test

number: 1
name: Decide how to correct the already-published v1.1.0 archives
expected: |
  The maintainer chooses one: publish v1.1.1 with the corrected full-doc archives;
  replace the v1.1.0 assets under the existing tag; or leave v1.1.0 unchanged and
  carry the fix into future releases. The chosen action is recorded and executed.
awaiting: user response

## Tests

### 1. Decide how to correct the already-published v1.1.0 archives
expected: The release artifacts match the corrected documentation-packaging contract, or the maintainer explicitly accepts the old v1.1.0 archives as historical.
result: [pending]

## Summary

total: 1
passed: 0
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps

The v1.1.0 tag and release are live and verified (body, checksums, SBOMs, binary), but
its original archives contain only six entries and omit documentation pages that the
shipped README and deployment guide link to. The remediated master (`9ac8f08`) and its
snapshot produce the correct 32-entry archives (26 docs pages + root docs + unit +
binary). The maintainer has not answered the publication-policy question, so no new
tag or replacement assets were created.
