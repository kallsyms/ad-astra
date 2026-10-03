# RPCN authentication, private STUN, and PostgreSQL

The v2 server requires authenticated RPCN SignOn by default. Historical replay
and physical-PS3 research must explicitly pass `-insecure-local-auth`; those
workflows are not identity verification. The older v1 replay server has been removed.

## RPCN identity

Destiny 1.24 sends the NP ticket in SignOn protobuf field 2. RPCN signs the
complete `0x3000` user section, including its TLV header, with ECDSA/secp224k1
and SHA224. Its `0x3002` signature section contains `RPCN` and an ASN.1 DER
signature. This is **not** NIST P224. See the upstream implementation:

- [ticket.rs, reviewed revision 6ada8fe0](https://github.com/RipleyTom/rpcn/blob/6ada8fe0b5cc5f70c8b7d6a120f8304a0b86c256/src/server/client/ticket.rs)
- [RPCN signing configuration](https://github.com/RipleyTom/rpcn/blob/6ada8fe0b5cc5f70c8b7d6a120f8304a0b86c256/rpcn.cfg)
- [Official RPCN public key](https://github.com/RipleyTom/rpcn/blob/6ada8fe0b5cc5f70c8b7d6a120f8304a0b86c256/ticket_public.pem)

`v2/internal/rpcnauth` validates the pinned key, signature, full envelope,
field types/lengths, service ID, user ID, issue time and expiry. RPCN tickets
last 15 minutes and are backdated one minute. Unsigned tickets, PSN tickets,
wrong-service tickets and altered/expired tickets are rejected. Self-hosted
RPCN must use `SignTickets=true`, a private secp224k1 key, and
`SignTicketsDigest=SHA224`. D1 receives **only the public key**. The key shipped
by upstream RPCN is appropriate only when trusting that RPCN deployment;
self-hosted RPCN needs its own public key.

Launch with the usual endpoint/certificate/content flags plus:

```sh
.d1/bin/d1-v2-server serve \
  -rpcn-public-key /path/to/trusted-rpcn-public.pem \
  -rpcn-service-id UP0002-BLUS31181_00 \
  -seed none
```

The service default is the value observed from the current US 1.24 client,
including its digital installation. Configure the exact expected service ID
for another edition; never accept an arbitrary client-supplied service.

Identity is `(SHA256(public-key DER), signed numeric RPCN user ID)`, not an
online name or source IP. New identities receive an empty database account;
normal character creation or an explicit Bungie import fills it. CLI, application
and database defaults use `-seed none`; demo seeds require an explicit name,
and unknown seed names are rejected. Both live and sandbox VM services explicitly
select `none`. Even in a research database containing demo characters, new RPCN
identities never inherit or claim them, including when display names match.
These defaults do not delete existing created or imported characters.
To associate an existing preserved account,
an operator can insert an explicit `rpcn_identities(issuer,user_id,account_id)`
row while the client is offline. A display-name match never claims an existing
account. Trust-key rotation similarly needs an explicit identity migration.

Account parent keys (public membership IDs) are unique. On opening an older
database, duplicate keys are repaired deterministically before adding the unique
index. The captured demo key remains reserved for `local-account`; existing
unique non-demo keys are preserved. Repaired accounts retain their account IDs,
characters, inventory and authentication mappings, but receive new public
membership IDs. Membership lookup uses the parent-key index.

A successful HTTPS SignOn issues a random 32-byte opaque session blob. Only
its SHA256 hash, account ID and expiry are stored in `login_sessions`.
The session lifetime follows SignOn's four-hour refresh period; the short NP
ticket is validated at issuance. Client C19 protobuf field 1 echoes this blob.
Both main and activity BAP listeners validate it before registering a session
or loading account data, and issue fresh random transport key/nonce material.
A later server process can verify the same credential through the shared DB.
Authenticated Tower streams bind by account, allowing distinct users behind
one NAT. Online-name lookup uses the verified identity.

`/debug/` is now disabled in all modes. Authenticated research APIs use
`/Sandbox/` with `-sandbox`; see `notes/ad-astra-api-and-accounts.md`.
Secure game mode refuses cleartext SignOn, rejects IP account
bindings/cleartext-HTTPS compatibility mode, and omits credential bodies from
HTTP/BAP traces. The bdAuth HTTP entry point also verifies its supplied NP
ticket before responding; its existing synthetic Demonware response remains
research scaffolding and is not a new production lobby implementation.
An NP ticket or issued credential remains a bearer credential: possessing a
valid one permits its use until expiry. These changes do not redesign the
retail transport's encryption or replace gameplay authorization with anticheat.

## Private STUN

The implementation was retained and is actively used: RFC STUN, Demonware
NAT/IP discovery and Destiny's four-byte SignOn probes are handled locally.
V2 defaults now match the split-loopback setup:
`-stun 127.0.0.2:3478,127.0.0.2:3074`. SignOn's alternate-source probe requires
the same port on a second reachable IP. Loopback derives `127.0.0.3`; a LAN or
public deployment must configure `-stun-alternate-ip SECOND_IP` and actually
assign/route that address to the server. Keep UDP 3658 available to RPCS3.

Install complete RPCS3 hostname redirection with:

```sh
python3 tools/rpcs3ctl.py network \
  --d1-server-ip 127.0.0.1 --d1-stun-ip 127.0.0.2
```

Restart RPCS3 afterward. The preset places the specific Demonware and SignOn
STUN patterns before the game-domain catchalls, including `ps3stun.signon.*`.
For remote clients substitute reachable server/STUN IPs. It replaces the swap
list and cannot be combined with manual swap changes. A physical console
needs equivalent DNS redirection. Retail traffic-capture instructions that
leave STUN upstream are a separate workflow, not private-server configuration.

## PostgreSQL and SQLite

`db.Open` accepts SQLite paths and `postgres://` / `postgresql://` URLs. The
server's `-db` default reads `D1_DATABASE_URL`, falling back to the existing
local SQLite path when unset. Production can set the environment variable
without putting its password into a launch command. Use PostgreSQL TLS
verification appropriate to the deployment, e.g. `sslmode=verify-full`.

`app.DefaultConfig` is the CLI default source; CLI environment overrides remain
explicit. Direct zero-Config callers retain their historical required-field
defaults. Optional empty metrics/changelog/world-UDP/trace settings and zero
population budget are not overwritten. The `external` activity-listener value
still advertises the normal handoff without binding that listener.

Embedded demo inventory/account-history/native-value/offer catalogs and reverse
customization lookup are parsed once. Demo functions return independent mutable
copies (including inventory maps, item/talent value arrays and history slices),
so callers cannot change later account initialization. These remain explicit
seed data, never a runtime fallback that restores possessions.

The implementation retains handwritten SQL, `database/sql` scanning and
transactions, with pgx's stdlib driver and sqlx's placeholder rebinder only.
There is no ORM. PostgreSQL uses 64-bit integer columns to preserve SQLite's
integer range and unsigned game hashes, identity columns for generated IDs,
`RETURNING`, and PostgreSQL equivalents of the quest/pending-reward triggers.

Connection setup, placeholder binding, advisory-locked transactions and the
migration engine are shared in `v2/internal/persistence`. Game and account
services retain separate models, schemas and credentials. SQLite accepts normal
paths, local `file:` URIs and in-memory forms; required WAL/foreign-key/busy
settings apply to replacement connections as well as the first connection.
SQLite identity columns retain `INTEGER PRIMARY KEY AUTOINCREMENT`; ordinary
integer columns use `BIGINT`, compatible with both dialects. Identity/default
expressions and triggers are explicit dialect choices, not DDL text rewrites.

### Versioned startup and legacy adoption

Game startup records named, contiguous versions in `schema_migrations`:

1. Create missing tables and adopt known legacy shape differences:
   `accounts.parent_key_hex` and nullable `debug_events.owner_account_id`.
   Install dialect triggers and the PostgreSQL UTC timestamp default.
2. Recover runtime-key watermarks from surviving rows and durable receipts.
3. Repair duplicate legacy membership identities and install uniqueness.
4. Repair legacy alternate-subclass/starter equipment buckets.
5. Repair legacy imported character history.
6. Materialize explicitly marked legacy demo inventories.
7. Initialize missing history for legacy game-created characters.

One domain write transaction covers pending steps and their records. Failure
rolls back DDL, repairs and version changes together; concurrent startup executes
each step once. The previous unused, empty version table is adopted. Nonempty
unnamed history, unknown future versions, gaps or unexpected migration names fail
clearly instead of guessing compatibility. This supports the documented old
shapes; arbitrary externally modified schemas are not automatically reconciled.

The account service independently records its initial schema adoption in
`aa_schema_migrations`; it does not migrate game data. Completed legacy repairs
are no longer repeated as startup scans. Explicit demo seeds run after schema
migration, and current seed, character creation and import transactions continue
to initialize their own inventory/history and observe allocated/imported IDs.
Raw offline SQL that adds identities after migration must maintain the watermark;
reopening is no longer an implicit rescan. Use the Store/import/copy paths.

Historical timestamp text is retained verbatim, including old PostgreSQL
offset/space forms. New Go timestamps remain UTC RFC3339Nano; PostgreSQL's
`game_instances.updated_at` default now emits UTC RFC3339 with its native
microsecond precision, matching SQLite's RFC3339 millisecond default. Neither
historical instants nor Go nanoseconds are truncated. These strings are audit
data, not chronological text-sort keys; expiry comparisons use existing integer
Unix units (game login milliseconds, account/OAuth seconds).

Read/modify/write transactions take a PostgreSQL transaction advisory lock,
coordinating key allocation, quest increments, reward redemption and sequence
allocation across independent server pools. This is deliberately coarse;
writes serialize across accounts until narrower locking is implemented.
The game lock is `1144083249`; account-service atomic exchanges and migrations
use the separate domain lock `1144083250`. Schema startup uses the same respective
lock so migrations and normal multi-step writes cannot interleave.
SQLite mutation transactions use `BEGIN IMMEDIATE` with the existing five-second
busy timeout so independent stores reserve the writer before dependent reads;
they do not attempt to upgrade a stale read snapshot.
Standalone atomic updates and reads remain concurrent. Activity session IDs
are UUID-based instead of restarting at `main-1` in each process.
Database sharing does **not** distribute the in-memory Tower/mission registry;
instance routing remains a separate deployment concern.

Automatic character and item IDs use durable per-resource high-water marks,
committed in the same transaction as the character/inventory mutation. Deleting
items or characters, restarting, and offline DB copies do not rewind allocation.
Explicit imported/upsert IDs keep their existing semantics and advance the
boundary when higher. Allocation rejects exhaustion of the type-2/type-6
namespaces rather than wrapping. Item ID previews are read-only and do not
reserve IDs; prepared Sandbox grants/replacements recheck and reserve the preview
inside their mutation transaction, rejecting stale plans without consuming the
old item. Failed transactions do not consume IDs.

Opening legacy databases recovers the boundary from surviving character/item
rows, bounty/quest claim keys, Bungie import receipts, typed quest/activity reward
receipts and the character's mission-item grant map. IDs already deleted
before this migration with no retained row/receipt cannot be reconstructed.
The guarantee applies to new committed allocations and recovered evidence;
explicit operator reuse remains distinct from automatic allocation. See
`progress_logs/2026-09-26-runtime-identity-allocation.md` for the regression and
cross-backend validation.

An offline migration tool copies durable state between either backend:

```sh
# Stop all source writers. Destination must be empty; it is never overwritten.
D1_DATABASE_URL='postgres://user@host/destiny?sslmode=verify-full' \
  go run ./v2/cmd/d1-db-copy -source .d1/v2/server.sqlite
```

It creates/upgrades schemas and copies account, character, inventory,
quest/bounty, mission/reward, runtime identity high-water marks and RPCN identity
records transactionally. Live
activity connections, login credentials, pending API authorization codes and debug commands are omitted;
clients log in again. PostgreSQL generated item-plug IDs are advanced past
copied IDs. Keep the source as the rollback copy.
Migration records remain destination-owned and are not copied. A freshly migrated
empty destination is valid; its watermark table has no rows. A destination with
retired runtime identities is deliberately nonempty even if its inventory has
been deleted, so copying cannot silently rewind those identities.

The September 27 versioned-migration checks and exact source provenance are in
`progress_logs/2026-09-27-versioned-persistence.md`.

Verification:

```sh
go test ./...
D1_TEST_POSTGRES='postgres://postgres@127.0.0.1:55432/d1test?sslmode=disable' \
  go test ./v2/internal/db
```

The second command runs the same persistence tests in isolated PostgreSQL
schemas, including reopen, concurrent increments, claims, deferred rewards,
identity isolation, independent connection pools, and SQLite/PostgreSQL copy
round trips. The test DB user must be allowed to create/drop those schemas.
The integration run used PostgreSQL 17 and a signed local RPCN, and reached
the Tower with authenticated main/activity BAP streams and private NAT replies.
See `captures/rpcs3/20260913-auth-postgres/verification.json` and
`progress_logs/2026-09-13-auth-postgres-stun.md`.
