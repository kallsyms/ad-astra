# Ad Astra account service and Destiny API overhaul

Work began September 13 and continued past midnight September 14 (Pacific).

Committed the previous private STUN, signed RPCN SignOn/BAP authentication,
PostgreSQL/sqlx backend and database-copy work as `03d1098` before starting the
API changes. The working tree was clean at that point.

Read the D1 endpoint index and Bungie's official OAuth documentation. Queried
the user-provided public D1 Xbox account/character with the supplied app key:
account, inventory and progression all returned `ErrorCode=1`, with
`Response.data`, category→bucket inventory arrays and string instance IDs.
The app is Public, client ID54896; agreed callback is
`https://ad-astra.ghost.enterprises/oauth/bungie/callback`. The supplied API key
was used only locally and is not included in tracked files.

Implemented the independent `ad-astra-auth` binary with SCS sessions, bcrypt,
`go-oauth2/oauth2/v4`, a persistent encrypted SQL token/session store and
`golang.org/x/oauth2` for Bungie. Same identity service serves distinct live and
sandbox consumers. RPCN links use the existing pinned signature verifier and
signed issuer/numeric user identity; Bungie links use authenticated membership
lookup, session-bound one-time state and a public-client token exchange.

Library review identified a necessary application-side refresh audience check:
`manage.Manager.RefreshAccessToken` loads the client from the refresh token,
not the requesting client's credentials. The token handler checks those client
IDs match before calling the library. Exchanges are wrapped in one SQL
transaction so concurrent requests/replicas cannot redeem the same code or
refresh token twice. Invalid PKCE rolls back rather than burning the code.

Added an account web UI for registration/login, provider links, character
selection/import, environment-scoped OAuth tokens and revocation. Each game
server also has a browser OAuth authorize/callback flow with persistent
one-time state, a separate browser cookie and S256 verifier. Neither tokens nor
client secrets are carried in redirects.

Added D1-shaped public profile/inventory routes and authenticated equipment,
transfer, lock and tracked-quest mutations. Kept scoped research controls under
`/Sandbox/`, gated by `-sandbox`. `/debug/` is disabled even in research game
login mode. Updated active Python callers to read `AD_ASTRA_ACCESS_TOKEN`.
Account dispatch targets authenticated account IDs, not IP addresses or all
sessions. API inventory pushes strip mission/Director initialization from the
existing inventory projection before transmission.

Added an atomic importer with ownership revalidation in the account service,
fresh local IDs, per-environment source-character receipts and preservation of
existing character selection. The active package kind table and D1 manifest
produced6,489 item identity/eligibility entries. Source hashes are in the
catalog; generator is `tools/generate_api_item_catalog.py`. Source character,
item and progression payloads are retained in the game database. Core character
and compatible gear fields are materialized; rolls, appearance index mapping,
Director flags, quest/bounty gameplay conversion and shared vault/currencies
remain explicit import limitations. No claim of an exact in-game clone.

Verification:

- Full `go test ./...` passed during implementation.
- SQLite and PostgreSQL account/game persistence tests passed, including
  refresh/code replay, concurrent code redemption, foreign RPCN ownership,
  expiry/encrypted token storage, mutation rollback and import idempotence.
- PostgreSQL17 race tests passed for account service and game DB, using the
  existing stopped test container on a3950x, temporarily restarted with an SSH
  loopback tunnel. No production/user database was changed.
- Fresh signed secp224k1 tickets exercised the actual HTTP RPCN linking handler:
  legitimate link succeeds, another user cannot claim it, altered signature
  fails. No live credential is stored in test fixtures.
- Controlled Bungie HTTP provider → account service → game API → DB integration
  verified membership ownership, import, repeat-import deduplication, and that
  later RPCN game login resolves to the imported account.
- The browser connector reported no available browser. Used a fresh headless
  Chrome process with temporary Playwright state. Registration, token issuance,
  revocation, logout, and game→account login→consent→game callback all passed.
  Initial browser run found that `Referrer-Policy: no-referrer` caused Chrome
  form POSTs to send `Origin: null`, conflicting with origin validation. Changed
  the account UI policy to `strict-origin`, retaining query privacy and valid
  same-origin POSTs. CSP form-action includes registered OAuth destinations so
  consent/link redirects can complete.
- UI screenshot: `captures/web/20260914-ad-astra/account-ui.png` (synthetic user,
  no credentials). RPCS3 was not started for this work; in-game mutation/import
  rendering remains unverified.

Current architecture, supported routes, exact limitations and launch commands
are in `notes/ad-astra-api-and-accounts.md`. Historical progress logs retain
old `/debug/` command shapes as historical records.

Final checks after the slot-removal and import-selection fixes: full Go suite
and PostgreSQL race tests passed again. Added a local RPCN ticket acquisition
helper so users can obtain the proof without sharing their RPCN password with
Ad Astra. Fragmented framing/login/ticket protocol tests passed; live RPCN TLS
acquisition was not exercised. Active Python callers compiled successfully.
