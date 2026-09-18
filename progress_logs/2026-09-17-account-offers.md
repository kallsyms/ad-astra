# Stored account offer projection, 2026-09-17

After account-history evidence, root matched the separate account-offer source
table in package80a5f249 (253entries at49d0). This agent decoded the complete
June08 account bootstrap118 and guardian bootstrap374 using the repository's
strict schema metadata. Both account14.1 arrays contain256 values:3 at
14/15/16/221 and2 everywhere else. Seed assets retain source/frame and payload
SHA256. Tests compare all256 values to the complete native fixture.

Read-only manifest verification confirms14=PlayStation®,15=Online Enabled
Account,16=Full Purchase.221 has no displayName. Root mapped221/runtime0a6e
to Director group80a5f256 child80a5e24b. Current projection stripped this
entire field and the live client showed Trial Mode. Causality is still under
the root/Restoration-owned A/B trial; this implementation is not a claimed
live Director fix.

Added account_offers state, scoped trusted getter/update, transactional
partial changes, fresh-demo seed only, copy preservation and owned projection.
No client or HTTP self-grant path. Existing accounts are not automatically
given captured offers. Missing state remainsunknown0, with no inferred base
game/DLC policy. The optional timestamp is omitted rather than replayed or
guessed. No emulator use or live server/DB writes by this agent.

Validation: full `go test ./v2/internal/db ./v2/internal/bap
./v2/internal/investment` passed. Coverage includes both native seeds, raw2
preservation, clears surviving reopen, account isolation, invalid ranges and
values, database copy, no automatic legacy repair, sparse captured updates
being replaced by stored state, timestamp omission, and idempotent projection.

## Unset-state correction

Static schema review confirms packed0 decodes to signed enum-1, not an
established unknown status. Absent account_offers rows now return nil and
omit field14 in full/sparse projections. First trusted initialization requires
a complete256-entry baseline; failed partial initialization creates no row.
Existing rows retain partial updates. Tests cover absence versus explicit
values, failed initialization rollback, and full/sparse omission idempotence.
