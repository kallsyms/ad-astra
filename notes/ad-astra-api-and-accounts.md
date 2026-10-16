# Ad Astra accounts and Destiny API

Current import coverage and boundaries: `notes/bungie-import-fidelity.md`.
Website inventory management and navigation: `notes/account-inventory.md`.
Account vault/currency and native character XP/reputation import were added
September 14, including package-derived inventory slots. Older character-only
imports can add missing account/progression components without rewinding gameplay.
Director access and reported completion are preserved as exported facts; raw
Director flags and the full native completion history cannot yet be reconstructed.

The previous STUN/RPCN/PostgreSQL work is committed in `03d1098`.

`v2/cmd/ad-astra-auth` is an independent account/OAuth service. It owns its own
SQLite or PostgreSQL database; it does not open a game database. The v2 game
server consumes its tokens. Live and sandbox use separate game databases and
OAuth client IDs, while sharing the account service and linked identities.

For Prometheus endpoints, service metrics, and deployment examples, see
`notes/metrics.md`.

## Identity and authorization

- Local account registration/login uses bcrypt and SCS persistent sessions.
  Browser flows create CSRF sessions; OAuth token/revocation, internal service
  authentication, discovery, docs and assets do not persist browser sessions.
  Account-service shutdown drains active requests before closing its store,
  with a ten-second grace period and forced connection close on expiry.
  Passwords are 12–72 bytes. There is no email dependency or password-recovery
  service yet. Session cookies are HttpOnly, SameSite=Lax and Secure for HTTPS
  origins. Form actions require a session CSRF token; login rotates the session.
- OAuth uses `go-oauth2/oauth2/v4`: authorization code + mandatory S256 PKCE,
  exact registered redirect URIs, 5-minute codes, 15-minute access tokens,
  rotating refresh tokens with a 24-hour absolute lifetime, and revocation.
  Only preconfigured confidential environment clients can exchange tokens.
  Password, implicit and client-credentials grants are disabled.
- SQL transactions cover the library's entire code/refresh exchange. PostgreSQL
  uses serializable transactions and bounded whole-exchange retries across replicas.
  Only committed-attempt responses are published. Refresh redemption
  explicitly checks the requesting client ID; the library manager alone does
  not enforce that binding. Failed exchanges roll back consumption.
  When upgrading from the former global-lock implementation, drain old writer
  replicas before allowing the new transaction policy to serve writes; mixed
  isolation policies do not provide the same serializable guarantee.
- The account UI can issue an OAuth access token for the selected environment,
  and revoke all the user's tokens. Alternatively, visit the game's
  `/AdAstra/Authorize/` for the normal login/consent/callback flow. Tokens are
  shown in the response body, never placed in redirect URLs or localStorage.
- Game APIs introspect with authenticated server-to-server requests. Tokens
  must have the requesting environment's client ID, `destiny` scope, and a
  valid expiry. Live tokens cannot mutate sandbox, or vice versa.
- RPCN links require a fresh base64 NP ticket validated by the same pinned-key
  verifier as SignOn: signature, envelope, time, service and numeric user ID.
  Linking additionally requires a signed `ad-astra:link:<challenge>` cookie
  bound to the current browser session. The account page supplies the helper
  command; successful linking rotates the challenge. Ordinary game tickets
  and another session's linking proof cannot claim an unlinked account.
  The issuer/key fingerprint and signed user ID identify ownership; names do
  not. A provider identity cannot be linked to two Ad Astra accounts. Multiple
  RPCN links and one Bungie account per Ad Astra account are supported.
- `tools/rpcn_link_ticket.py` obtains a ticket from your local RPCS3 RPCN config
  while the emulator is stopped. Credentials remain local and travel only to
  RPCN over verified/pinned TLS; paste only the resulting short-lived base64
  ticket into the link form. See `tools/README.md`.
- The account page includes ticket instructions and an anonymous download at
  `/downloads/rpcn_link_ticket.py`. The standalone implementation lives in
  `v2/internal/accountservice/downloads/` and is embedded in the auth binary;
  the `tools/` entry point runs that same implementation. GitHub access is not
  required. Public RPCN uses a self-signed TLS certificate. The helper pins
  SHA-256 `7028ad2117139eea9e1fe14713d0cb4fcd8815b2f39ab4e10ff6725a38afd155`
  for `np.rpcs3.net:31313`. This is an operator-observed pin, matching the Mac
  and deployment VM's independent network paths on September 16, 2026, not an
  upstream-published trust anchor. Rotation fails closed before sending
  credentials; review any replacement certificate before updating the pin.
  Other hosts retain normal CA verification unless an explicit CA/pin is
  supplied. Live public RPCN ticket issuance and backend signature/link
  verification passed on September 16.
- Account-relative API reads use the existing RPCN binding only. Vault and
  Sandbox requests with an unbound linked identity return an explicit error;
  they do not create accounts, rename profiles or touch timestamps. Verified
  game login and authenticated import remain explicit creation/update boundaries.
- Game SignOn continues to use RPCN tickets directly. The API resolves linked
  issuer/user pairs through the same `rpcn_identities` mapping, preserving old
  game accounts. Linking does not copy/merge another user's data. Ad Astra is
  not an extra dependency for an already configured game's RPCN SignOn path.
- OAuth credentials, provider access tokens and web sessions are encrypted at
  rest with AES-GCM using a separately configured 32-byte key. Token indexes
  contain hashes. Back up this key with the account database, outside Git.
- Credential-bearing network calls require HTTPS, except explicit loopback
  development URLs. Put the HTTP account listener behind an HTTPS reverse proxy
  in production. The configured origin, rather than forwarded request headers,
  determines redirects and cookie security. Password throttling uses a SQL
  fixed-window limit by IP and username. Behind a proxy, configure
  `-trusted-proxies` with its CIDRs and have the proxy overwrite `X-Real-IP`.
  Forwarded IPs from other peers are ignored; the default trusts no proxy.

## Bungie linking and import

Register this **exact** redirect URI for public Bungie app **54896**:

```
https://ad-astra.ghost.enterprises/oauth/bungie/callback
```

The callback is `<-origin>/oauth/bungie/callback`. `golang.org/x/oauth2` sends
`client_id` without a secret or scope parameter, per Bungie's public-client
flow. The user must reauthorize after its access token expires; public clients
receive no refresh token. Supply the app's API key through `BUNGIE_API_KEY`.
No supplied API key or provider credential is committed.

The UI determines Bungie linking from the saved provider identity, independently
of token expiry or provider availability. Connected accounts do not see the
Connect button. Expired credentials can be renewed with **Authorize character
import** in the import card; renewal uses the existing CSRF-protected OAuth flow.

## Public API documentation

The account service serves `/docs/`, linked from the API token card, and
`/docs/openapi.json` anonymously. HTML is generated directly from the embedded
OpenAPI 3.0.3 document in `v2/internal/accountservice/apidocs/openapi.json`.
It documents implemented Destiny reads/inventory actions and common sandbox
controls, with request schemas, examples, ID conventions and authentication.
It is a basic reference, not an inventory of every low-level sandbox probe.
Only consumer names and API base URLs enter the document; client secrets and
OAuth callbacks do not. The page requires no JavaScript or external CDN.

## Import ownership and persistence

Bungie state is random, expires in ten minutes, binds to both the Ad Astra user
and browser session, and is consumed atomically. The authenticated
`/Platform/User/GetMembershipsForCurrentUser/` response establishes ownership.
Public character/profile responses alone are never proof of ownership.

The account UI selects a character and target environment/RPCN link. The game
server calls `/internal/import` using its service credential and the user's
OAuth token. The account service rechecks membership ownership and retrieves
D1 account, private vault, character inventory and progression from Bungie,
plus optional activity/advisor/complete-character metadata. A caller cannot
POST their own inventory snapshot to obtain live items.

The import form queries authenticated `GET /AdAstra/Import/` for the selected
environment, using its existing session-managed OAuth proxy. It hides previously
imported source characters across the user's linked RPCN accounts in that
environment, including receipts whose local character has been deleted. RPCN
selection controls the current roster count; full accounts disable import and
show the three-character limit. Environment changes refresh both checks, and
failed availability reads leave import disabled. This read does not provision
missing game accounts. Imports into different environments remain independent.

In-game creation and import now share a three-character limit inside the common
creation transaction. PostgreSQL serializable transactions with whole-operation retries and
SQLite immediate transactions prevent concurrent create/import requests taking the
same final slot. A stale form receives a readable rejection if its target fills.
Character deletion has no implemented game handler yet; the limit change does
not add that protocol flow. Existing characters are never automatically removed.

Imports create a new character transactionally, retain an existing selected
character, enforce the three-character limit, allocate fresh runtime IDs, and
record a unique receipt for the source membership/character in that environment.
New imports require an explicit character-level XP counter consistent with the
exported level. Incomplete successful provider responses are rejected atomically;
existing legacy imports missing that baseline cannot receive level XP until a
complete import repairs it. No zero baseline is invented for an imported veteran.

Retries retain the original character and can fill missing account/progression
components without resetting gameplay. The source cannot be imported into another
RPCN account in the same environment, and deleting a character does not erase
its receipt. Live and sandbox each permit their own import.

The current materialized fields are class/race/gender, level/light, compatible
item identities, counts, equipment, power and lock state. `api_items.json`
contains 6,489 entries joined from the active PS3 `0x80a5f241` table and the
public D1 manifest; hashes are not guessed or mapped through a small weapon
allowlist. This also provides class/transfer/stack/exotic metadata for the API.
The generated artifact includes source SHA-256 hashes; regenerate with
`tools/generate_api_item_catalog.py`.

Talent choices/activation and item XP now have normalized persistent state and
native item projections. Imported face/palette indices, active equipment dyes,
armor/shader selection, and numeric quest/bounty progress are also materialized.
Unknown PS3 talent layouts and incomplete quest counter exports are reported as
skipped instead of borrowing a captured roll or resetting counters. API reads
use current quest progress after gameplay changes. See
[the import fidelity notes](bungie-import-fidelity.md) for protocol evidence,
generation instructions, and the remaining appearance/random-parameter limits.

Shared vault items and currencies are imported once per account, with source
item receipts surviving local dismantling. Package mappings restore native
character XP and reputation counters. Exported activity access and explicit
advisor completion facts are persisted separately. Full provider payloads
remain provenance. Raw Director flags, complete redeemed-quest history and two
unexported hair/feature color channels are not reconstructed. Starter equipment
remains only where no compatible imported equipment replaces it; the seeded
intro quest is removed.

Bungie's public D1 account/inventory/progression responses were read successfully
with the user-provided account on September 13, 2026. Provider consent and import
were exercised against a controlled HTTP provider and both real local services;
actual Bungie OAuth consent awaits registering the public callback and deploying
that origin. No live Bungie account was modified.

## API surface

The canonical root is `/D1/Platform/Destiny/`; `/Platform/Destiny/` is an alias.
RPCN is membership type `2`. Membership, character and instance IDs are decimal
**strings**, converted from local runtime keys. Do not use JavaScript Numbers
for these IDs. Successful responses use Bungie's `Response`, `ErrorCode: 1`,
`ErrorStatus: "Success"`, `ThrottleSeconds`, `Message` and `MessageData` envelope;
account/inventory/progression data uses `Response.data`.

| Method | Path below Destiny root | Behavior |
|---|---|---|
| GET | `SearchDestinyPlayer/2/{displayName}/` | Anonymous local player lookup |
| GET | `2/Account/{membershipId}/` or `.../Summary/` | Anonymous account/character projection |
| GET | `2/Account/{membershipId}/Items/` | Anonymous account item projection |
| GET | `2/Account/{membershipId}/Character/{characterId}/` | Anonymous character projection |
| GET | `/D1/Platform/User/GetMembershipsForCurrentUser/` | Authenticated linked game memberships; no account provisioning |
| GET | `.../Character/{characterId}/Inventory/` or `.../Inventory/Summary/` | Categorized buckets; Summary returns a flat items/currencies list |
| GET | `.../Character/{characterId}/Inventory/{itemInstanceId}/` | Single owned character item |
| GET | `.../Character/{characterId}/Progression/` | Imported progression with current native XP/reputation counters |
| GET | `.../Character/{characterId}/Activities/` | Preserved exported activity access/completion facts |
| GET | `2/MyAccount/Vault/` or `.../Vault/Summary/` | Token selects “MyAccount”; `membershipId` disambiguates multiple RPCN links |
| POST | `EquipItem/`, `EquipItems/` | Owned character inventory, class/known imported level checks, exotic limits; atomic writes |
| POST | `TransferItem/` | Owned character↔vault, unequipped/transferable items, bounded counts and capacity; partial stacks split transactionally |
| POST | `SetLockState/`, `SetQuestTrackedState/` | Persist owned item/quest state |

Public profile reads are anonymous. `MyAccount` is inherently caller-relative,
so it needs a bearer even though it is read-only. No API keys are issued.
Mutations accept D1 fields (`membershipType`, `characterId`, `itemId`, `itemIds`,
`itemReferenceHash`, `stackSize`, `transferToVault`, `state`) and always validate
ownership. Live transfers/equipment use dedicated transaction methods rather
than the unrestricted research helpers.

This implements the applicable inventory/account subset, not all 60 endpoints
or full response-field fidelity. Missing telemetry remains unavailable/default,
not imported from unrelated captures. Activity history, vendor and Grimoire APIs,
manifest downloads, full progression-slot-to-public-hash projection, and every
item eligibility rule are not implemented. `EquipItems` currently applies the
batch atomically. Failure envelopes use HTTP-derived error codes rather than
claiming a complete mapping of Bungie's proprietary error enum. Unsupported
routes fail explicitly. `PullFromPostmaster` remains unimplemented and is
rejected without mutation; inventory projection does not imply pull support.
In-game rendering of newly imported rolls/armor and
all API mutation types has not been dynamically verified in RPCS3.

Inventory pushes target only the authenticated account's connections. API
updates strip activity/Director initialization from the old inventory carrier;
they do not replay mission initialization on a live API mutation. If transport
delivery fails after a committed mutation, the API reports success with
`X-Ad-Astra-Delivery: deferred`, logs the delivery failure, and login reloads the
persisted state. This is not a cross-process delivery bus: with multiple game
server processes, a client on another process observes the DB change on reload.

## Sandbox migration

`/debug/` is disabled in **every** mode, including `-insecure-local-auth`.
That flag now bypasses game authentication only; it never bypasses API auth.
`-sandbox` requires identity configuration and enables authenticated,
account-scoped `/Sandbox/` routes:

- `characters`, `items`, `bounties`, `quests`, `quests/progress`;
- `unlock_flags`, `character_unlock_flags`;
- `item_received`, `quest_progression`, `last_destination`;
- `events` for `grant_item`, `equip_item`, `move_item`, and the existing bounded
  `quest_objective_probe` diagnostic.

These retain the old request objects and database IDs; use
`GET /Sandbox/characters` to discover character IDs. Append
`?membershipId=<decimal-id>` when more than one RPCN account is linked.
Explicit foreign owners, characters, runtime items and arbitrary session
selection are rejected. Raw packet injection is not an account-facing API.
Omitting `runtime_key_hex` for `grant_item` allocates a new ID inside the SQL
transaction. Account, character/item references, quest progress and durable
receipt retries are checked at the scoped Store boundary, independently of the
Sandbox typed request checks. A grant's nested selected reference must identify
that exact item and character; mismatches roll back allocation and mutation.

Committed event mutations return their persisted item and event identity even if
live delivery fails, with `persisted_dispatch_failed` and delivery error details.
Such a response is not a rejected grant and must not be retried as a new grant.
Independent unlock-slot edits merge inside a retried transaction; unrelated
profile fields retain their original JSON number precision.

Debug event ownership comes from the scoped Store, not request JSON or a mutable
session owner. Legacy events with no recorded account remain operator-only.
The nullable owner column is now adopted by the recorded game-schema migration;
account-service tables use a separate `aa_schema_migrations` history. Shared
connection/migration mechanics preserve encrypted sessions and existing Unix
expiry semantics; see `notes/server-auth-and-storage.md` for upgrade boundaries.

Sandbox is the only debug API surface. The former unscoped `/debug/` handler
(health, sessions, accounts, Rahool decrypt and unscoped equip/move) was removed;
`debugapi.Server.ServeOperation` requires account scope and enforces the Sandbox
allowlist.
Each POST handler validates the actual decoded request, including dry runs.
Known JSON field names retain case-insensitive decoding, and trailing JSON is
rejected. Allowed event payloads are validated and re-encoded from their consumed
types before persistence/dispatch, so duplicate nested fields cannot acquire a
different downstream interpretation. Character/item ownership and explicit
session rejection cover those actual fields, including nested grant references
and the shared BAP quest-probe request. Unknown ignored metadata is no longer
recursively interpreted as authority merely because a key resembles an ID.
Grant identities that do not exist yet remain allowed; foreign existing items
are rejected without exposing their data. The Store remains the mutation and
receipt-ownership boundary, and delivery targets the authenticated account.

URL transport validation is independent from real client-credential validation;
API origins and OAuth consumers retain their credential requirements. HTTPS is
required except for loopback HTTP, with userinfo/query/fragment restrictions
unchanged. Accountservice and game API OAuth tokens share the same 32-byte
cryptographic, unpadded URL-safe base64 generator; entropy failure has no weak
fallback. The internal cutscene diagnostic still explicitly reports unsupported;
it is not a Sandbox route or a newly supported feature.

Quests/bounties can still be granted via the existing typed grant
and quest endpoints, and their counters set through `quests/progress`.

Export `AD_ASTRA_ACCESS_TOKEN` before using `tools/ad_astra_api.py`,
`tools/quest_progress.py`, `tools/quest_objective_probe.py`, or RPCS3's
`set_destination` flow action. These use `/Sandbox/` and never log the bearer.
Old progress-log commands describe historical insecure runs; do not re-enable
an unauthenticated debug listener to make those commands work.

## Running the services

Generate private config once (the helper refuses to overwrite keys):

```sh
python3 tools/ad_astra_config.py \
  --live-url https://live.example.invalid \
  --sandbox-url https://sandbox.example.invalid

go build -o .d1/bin/ad-astra-auth ./v2/cmd/ad-astra-auth
go build -o .d1/bin/d1-v2-server ./v2/cmd/d1-v2-server
```

Replace example environment origins with real origins before generation.
For entirely local testing, set `--origin http://127.0.0.1:8090` and loopback
URLs for each game server. The environment callback is
`<environment-origin>/AdAstra/Callback/`, separate from Bungie's callback.

Account-service shell:

```sh
source .d1/ad-astra/auth.env
# Supply BUNGIE_API_KEY through your secret configuration.
.d1/bin/ad-astra-auth \
  -db .d1/ad-astra/accounts.sqlite \
  -consumers .d1/ad-astra/consumers.json \
  -rpcn-public-key /path/to/trusted-rpcn-public.pem \
  -origin https://ad-astra.ghost.enterprises \
  -listen 127.0.0.1:8090
```

A PostgreSQL URL can replace the SQLite path, or use `AD_ASTRA_DATABASE_URL`.
All replicas need the same encryption key, client registrations and RPCN trust
configuration. No game data should be stored in this account-service database.

Game-service shell, in addition to its existing network/certificate flags:

```sh
source .d1/ad-astra/live.env
.d1/bin/d1-v2-server serve \
  -db .d1/ad-astra/live.sqlite -seed none \
  -rpcn-public-key /path/to/trusted-rpcn-public.pem
```

For the other environment, source `sandbox.env`, choose its own database and
listen addresses, and add `-sandbox`. PostgreSQL game databases remain supported.
`AD_ASTRA_CLIENT_SECRET` is read from the environment rather than a CLI flag.
The generation helper exports the other identity/API-origin flags as well.

Example with an OAuth access token obtained from the account UI:

```sh
python3 tools/ad_astra_api.py \
  https://live.example.invalid/D1/Platform/Destiny/SearchDestinyPlayer/2/Player/

python3 tools/ad_astra_api.py \
  https://sandbox.example.invalid/Sandbox/events --body grant.json
```

Example `grant.json` (use your own sandbox character DB ID):

```json
{"type":"grant_item","payload":{"character_id":"character-...","public_hash":481987224,"raw_bap_kind":36366,"name":"Khvostov 7G-02","bucket":"primary","container":"backpack","stack_count":1}}
```

## Sources

- [D1 endpoint reference](https://destinydevs.github.io/BungieNetPlatform/docs/Endpoints)
- [Bungie OAuth documentation](https://github.com/Bungie-net/api/wiki/OAuth-Documentation)
- [go-oauth2](https://github.com/go-oauth2/oauth2)
- [SCS](https://github.com/alexedwards/scs)
- [Go OAuth client](https://pkg.go.dev/golang.org/x/oauth2)
- Package mapping: `notes/private-server.md`, active kind table section.
- Visual evidence: `captures/web/20260914-ad-astra/account-ui.png`.

The website inventory client consumes the same Destiny reads and inventory
mutations as other consumers. Its same-origin proxy adds session-managed OAuth
credentials without changing the request/response contracts. Inventory reads
accept `definitions=true` for available item/bucket metadata. See
`notes/account-inventory.md` for client-side transfer sequencing and limits.

The September 27 [correctness/account-scope audit](../progress_logs/2026-09-27-correctness-account-scope.md)
records the complete Sandbox Store-entry survey, cross-account/rollback tests,
and legacy SQLite/PostgreSQL debug-event ownership upgrade. The root unscoped
Store remains a trusted operator/internal API; this is not a universal security
boundary for raw DB access or unrelated session-management methods.
