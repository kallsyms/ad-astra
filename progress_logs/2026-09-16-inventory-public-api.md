# Inventory website uses the public API — 2026-09-16

The first inventory implementation added a composite read and atomic move
endpoint. On review, these duplicated the existing Destiny API and put inventory
client orchestration in the game server. Removed both `/AdAstra/Inventory/`
endpoints and the specialized `MoveInventoryItem` database operation.

The website now discovers authenticated memberships, reads the normal account,
character inventory and vault API responses, and composes its own display in
JavaScript. Missing standard `User/GetMembershipsForCurrentUser` was implemented
using linked RPCN identities without provisioning accounts. Inventory responses
support `definitions=true` for available item/bucket metadata. No private
projection or privileged mutations remain.

The browser sequences existing EquipItem/TransferItem/SetLockState calls through
a same-origin credential proxy. Moving equipped gear chooses a spare on the
source character first, transfers to vault, transfers out, and optionally equips.
These separate requests are not one transaction. A failed later step can leave
an item in the vault or a replacement equipped; the UI refreshes the actual
state on success/failure. Ambiguous network failures stop without retry/rollback.

Auth uses the login session, caches an environment-scoped OAuth bearer token,
and automatically rotates an expired token with its existing refresh grant.
The refresh exchange runs under the same SQL transaction lock as /oauth/token,
with explicit user/client binding checks. Users need not generate/paste API
credentials into the inventory page. Tokens and client secrets remain server-side.

Verification:

- All Go tests passed locally; focused accountservice/destinyapi/db race tests
  passed; staticcheck passed.
- Nine Node tests cover the display model and real client sequencing, including
  multi-character vault hops, same-character equip, partial failure and ambiguous
  replacement errors.
- Headless Chromium on a3950x passed the existing full inventory interaction
  suite. Added an assertion of the exact public mutation sequence (transfer,
  transfer, equip, lock, replacement equip, transfer, transfer).
- Focused OAuth integration and API transfer tests also passed against a
  disposable PostgreSQL 17 instance on a3950x, which was removed after the run.
- OAuth integration verifies one bearer credential is reused across requests,
  forces its access expiry, then proves automatic refresh invalidates the old
  refresh credential. Membership tests cover foreign identities, empty identities
  and no account creation during lookup.

Current architecture: `notes/account-inventory.md`. Disposable browser evidence
was retained in the ignored working run directory; no production deployment or
RPCS3 session was started for this website/API change.
