# Website inventory manager

> Historical PS3 research. For the PS4 build and current service configuration, see the [PS4 port notes](ps4-port.md).

The shared account service has two signed-in pages: `/inventory` and `/account`.
Registration opens account linking; subsequent password logins and the signed-in
root URL open Inventory. An in-progress OAuth consent flow retains its return
destination. Both pages share Inventory, Account and Sign out navigation.

## Data and authorization

- The browser uses its HttpOnly login session and CSRF token. The auth service
  obtains one environment-scoped OAuth credential automatically through the
  existing code/PKCE flow and reuses it. Expired access tokens use the existing
  rotating refresh grant under the OAuth store transaction lock. Credentials
  stay in encrypted server storage. Users do not generate or paste API tokens
  to use the inventory page; API-access tokens remain available for external tools.
- `/inventory/api` is a same-origin credential-holding proxy with an explicit
  allowlist of public API paths and registered environments. It preserves API
  request/response shapes and adds the OAuth bearer header. It has no item-move
  or inventory-projection logic and never forwards arbitrary URLs.
- JavaScript discovers owned memberships using authenticated
  `/D1/Platform/User/GetMembershipsForCurrentUser/`, reads characters from
  `Destiny/2/Account/{membershipId}/`, and reads each character's
  `Inventory/Summary/` plus `Destiny/2/MyAccount/Vault/Summary/`. Membership
  lookup uses linked RPCN identity, never display names, and does not provision
  accounts. Empty/unlinked identities receive an empty membership list.
- `definitions=true` on inventory reads includes available item and bucket
  definitions in `Response.definitions.items` and `.buckets`. Other API clients
  get the same PS3-compatible metadata, icons and package-derived capacities.
- Moving, equipping and locking use existing `TransferItem`, `EquipItem` and
  `SetLockState` endpoints. The inventory client selects a carried replacement
  for equipped sources, transfers through the vault, and optionally equips at
  the destination. Ownership/eligibility/capacity remain enforced by the game API.
- Each mutation is atomic individually. The whole multi-call move is **not**
  atomic: if a vault pull fails, the item can remain in the vault; a replacement
  equip can have succeeded already. Errors stop the sequence and refresh the
  authoritative state. Ambiguous network failures are never retried automatically.
- The earlier `/AdAstra/Inventory/` and `/AdAstra/Inventory/Move/` endpoints and
  specialized SQL move operation were removed. The website has no privileged
  inventory behavior unavailable to ordinary public-API consumers.
- Postmaster items are visible but cannot be pulled with this interface yet;
  UI stack moves move the whole stack. The website has no dismantle operation.
  Native in-game weapon dismantling is described below.

## Native quest combat decisions

Quest combat receipts retain the original decision for both an event ID and
its native occurrence (activity instance, admission lifetime, reporting
character, and producer serial). Attached and ambient reports of the same
kill cannot allocate quest loot twice, or turn an earlier EMPTY decision into
a drop after the player acquires a quest.

The `quest-combat-occurrence-receipts` migration backfills occurrence receipts
from saved event requests and decisions, without evaluating current quest
eligibility. It preserves existing occurrence receipts. Older requests without
native source evidence retain only their per-event identity; the migration
does not invent an occurrence for them.

## Native weapon dismantling

Square on an unequipped weapon emits generated0192 with a presence-tagged
runtime key, raw item kind and count1. This shares the bounty-use wire shape;
the exact installed weapon definition distinguishes the operation. The request
fixture is `v2/testdata/research/ps3/analysis/20261015-sleeper/native-dismantle-input.json`.
Token0194 remains unobserved and has no assigned dismantle behavior.

The DB rechecks account/character ownership, kind/hash/bucket, carried location,
lock state and individual stack before retiring the identity. Salvage, any
Sleeper Heavy Power Coupling37368/history5095, and request/source receipts commit
together. Equipped, locked, vault, foreign and unsupported items reject. The
original decision survives both native retries and new request aliases, so a
later-acquired core cannot earn credit from an old dismantle.

`d1-weapon-minimum-salvage-v1` is an explicit preservation minimum, not the
complete retail salvage economy: supported uncommon-or-better weapons return
one Weapon Part; exotics also return one Exotic Shard, or two where the installed
matching talent grid/progression proves full earned XP. Glimmer, Legendary Marks,
Motes and legacy/raid material yields remain unrecovered. Common/unknown tiers
reject because no nonzero return has been qualified. Source and generation
details are in `notes/investment-policy.md` and
`tools/generate_weapon_dismantle_catalog.py`.

Sleeper component notifications use the installed disabled FIFO temporary
bucket2422292810, native slot209/capacity1. The common component transaction
retires the previous notice before adding its successor; durable histories
5094..5098 preserve repair eligibility. Native heavy dismantle, node repair,
reconnect persistence and core reactivation have been observed. The remaining
four component histories in that UI check were prepared fixtures, as recorded
in `v2/testdata/research/ps3/analysis/20261015-sleeper/native-core-reactivation.json`.
Temporary notice acknowledgement/expiry remains unrecovered; token0196 has no
qualified lifecycle semantic. No0196 request was emitted in these trials; the retained notice can
reappear on later inventory publications or reconnect. Exact retail notification
lifecycle parity remains open.

## Presentation and metadata

Character columns precede the vault, with aligned inventory-slot rows and
separate equipped drop targets. Search dims nonmatches without removing them.
The item dialog provides keyboard/touch alternatives for moving, equipping and
locking. The page refreshes after every action and polls every 30 seconds while
visible and idle. Environment changes abort stale reads. Failed/ambiguous actions
refresh authoritative state instead of predicting a transfer locally.

The API catalog now retains `icon` and `itemTypeName` from the same D1 SQLite
manifest used by `tools/generate_api_item_catalog.py`; only items joined to the
PS3 kind table are included. No new build-era items or equipment mappings were
introduced. Image paths are `/common/...` assets from `https://www.bungie.net`.
Images have lazy loading and a text fallback. CSP permits that image host but
keeps scripts local. Rarity uses the D1 tier enum, including purple Legendary
and gold Exotic tiles.

Headers show class, race, level, current equipped Light, level XP and Grimoire.
Light is calculated from stored equipped powers using D1 weights: weapons 6,
main armor 5, class item/ghost/artifact 4; the denominator includes equipped
contributing slots only. It is floored and capped at the Taken King maximum.
API equipment mutations also update stored Light/Power so live session delivery
uses the new value. General Intellect/Discipline/Strength/subclass aggregation
remains unimplemented in the server and is not fabricated from stale imported
totals. The UI will display those current attributes when the API supplies them.

Research references:

- [DIM's D1 store projection](https://github.com/DestinyItemManager/DIM/blob/master/src/app/inventory/store/d1-store-factory.ts)
  uses character data plus manifest race/class definitions and Bungie image URLs.
- [DIM's D1 inventory processing](https://github.com/DestinyItemManager/DIM/blob/master/src/app/inventory/d1-stores.ts)
  gets item names/icons from the item definitions.
- [DIM's `getLight` D1 branch](https://github.com/DestinyItemManager/DIM/blob/master/src/app/loadout-drawer/loadout-utils.ts)
  documents the weighted calculation, including characters without artifacts.
- [Requested visual reference](https://destinyitemmanager.com/images/inventory.jpg).

## Tests

`tools/tests/inventory_browser.py` runs headless Chromium against disposable real
auth/game HTTP servers and SQLite stores, through an opt-in Go test fixture.
It checks first/returning login, headers, icons, dimming, drag/drop to vault and
characters, equip/lock, persistence after reload, equipped-source replacement,
mobile overflow and navigation. `--offline-icons` substitutes external image
responses for deterministic CI; normal mode exercises real Bungie icons.

CI runs the browser suite and Node inventory-model tests before publishing
images. Go tests cover OAuth reuse/refresh, CSRF, membership ownership and
non-provisioning, API projections and mutations. Node tests verify the exact
equip/transfer sequence and partial/ambiguous failures. The browser suite asserts
that mutations only use the existing public Destiny endpoints.
See `tools/README.md` for invocation.
