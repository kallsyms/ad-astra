# Bungie character import fidelity

The authenticated import now materializes compatible D1 talent rolls, active
character/equipment appearance, current numeric quest/bounty objectives, shared
vault items, currencies, and character XP/reputation. Exported activity access
and explicit advisor completion facts are retained separately.
It does not award completion rewards during import. Provider IDs never become
local item keys, and import retries never rewind subsequent gameplay progress.

## Provider data

The account service fetches the account, selected character, private Inventory,
Progression and private `MyAccount/Vault/` using the linked Bungie OAuth token.
Vault failure or a missing buckets array aborts import instead of recording an
empty vault. Optional account Advisors/Triumphs and character Complete,
Activities and Advisors/V2 are retained, with fetch failures reported. These
endpoints are listed in the [official D1 API help](https://www.bungie.net/d1/platform/destiny/help/).
The public Inventory response can omit private/unequipped items: an empty public quest bucket is not evidence
that there are no active quests. A read-only D1 API check on September 14, 2026
confirmed `nodes`, `talentGridHash`, item `progression`, item levels,
`characterBase.customization`, and `characterBase.peerView.equipment[].dyes`.

Node hashes/indices are content-version dependent, as Bungie explicitly notes
in [its talent node documentation](https://bungie-net.github.io/multi/schema_Destiny-DestinyTalentNode.html).
The importer requires the item's PS3 talent grid and a complete matching node
set. It skips incompatible items with a reason rather than assigning captured
perks. Original provider JSON remains provenance; it is not the authoritative
quest counter store after import.

## PS3 / Taken King compatibility

New imports cap character Light/power and equipment Attack/Defense at **335**,
the April 2016 Taken King limit. Bungie's [legacy console policy](https://help.bungie.net/hc/en-us/articles/360049497531-Destiny-1-on-Legacy-Consoles)
retains content through Update 2.3.1; the [Light update history](https://destinygamewiki.com/mediawiki/index.php?redirect=no&title=Light)
records the April increase from 320 to 335. The cap applies to all ten Light
slots, including Ghosts and artifacts, across equipped, backpack, postmaster,
account and vault imports. Values below the limit are preserved. Base item
level, quality, talent rolls, XP, stack sizes and currency balances are not
Light values and are not truncated by this rule. The import reports reductions.

`api_items.json` is an allowlist joined to the active PS3 item-kind table, not
the complete final D1 manifest. All 6,489 entries were checked against that
table on September 15, 2026. Unknown hashes are skipped with a compatibility
warning in every inventory container and in shared currency balances. This
excludes Rise of Iron-only weapons, armor/artifacts, quests, materials and
currencies such as Silver Dust. Items are matched by exact hash, never by name
(Year 1 Gjallarhorn is supported; its Year 3 version is a different item).
Compatible Taken King items infused above 335 are retained with capped power.

Raw provider snapshots remain unchanged as provenance. API character and item
views overlay stored capped values. Ghost/artifact Defense uses that same
projection. Existing import receipts remain idempotent: this change does not
reimport or retroactively rewrite characters/items already imported before it.

## Talent wire mapping

`item_talent_state` stores normalized `investment.TalentState`. Its item FK
cascades on deletion and is included in SQLite/PostgreSQL durable copies.

- `80801732.root.2` (`80801711`) carries base, required and quality levels.
- `root.4.0` carries the three item progression counters and progression index.
- `root.4.1` contains five native ability bindings, each a node/step/ability
  triple. These matter for subclasses as well as item passives.
- `root.4.2` is the talent-grid index, distinct from the public grid hash.
- `root.4.3` contains 36 **acquired native step counts**, not bit masks and not
  flattened API step indices. Zero is inactive; acquired native step 0 is 1.
- `root.4.4` contains eight roll variables. They are **not an opaque RNG seed**.
  A package node selects a variable, whose remainder by the native choice count
  resolves the property. Multiple nodes can constrain the same byte, so the
  importer solves the constraints together within the package's allowed range.
- The API flattens native step/property alternatives into its `stepIndex`.
  The generated catalog reverses that flattening. Available inactive perks are
  retained as roll choices, independently of acquired/activated nodes.

Read-only headless RE of the 1.24 client established this:

| Function | Relevant behavior |
| --- | --- |
| `0x00c52848` | Chooses a step property using the node's variable selector and modulo property count. |
| `0x00c52970` | Resolves a node/step/ability triple through the grid and selected property. |
| `0x00c538ec` | Stores acquired native step + 1 at talent-state offset `0x22 + node`. |
| `0x00c539e0` | Resolves the next upgrade, distinguishing acquired steps and unactivated random choices. |
| `0x00c543d8` | Initializes grid/progression selectors and fills the eight variables from per-grid byte limits. |
| `0x00c54880` | Evaluates node eligibility/completion and exclusive node sets. |

`talent_grids.json` joins table `80a5e1ec` (`808018c2`) and its `80801963`
grid definitions to the public D1 manifest. It currently maps 1,117 grids;
18 table entries lacking a matching supported public layout are recorded as
unmapped. Only numeric layout metadata and source hashes are tracked.

The outbound main-session projection appends persisted item levels/talents
following capture-backed item updates. It preserves unrelated fields and does
not project another account's items or public peer resources. The talent-only
serializer matches the root.4 portion of the Striker row in
`captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl`, sequence
258, key `60000019d42416a9`. Reconstructed ability bindings also matched all
22 distinct talent states checked in the June 26 selected inventory.

## Appearance

`appearance_json.schema_8080181a_hex` now contains the imported fixed 234-bit
customization schema, so existing roster/selected/gameplay appearance projection
can consume it. The conversion maps face and palette hashes through the active
PS3 tables, retaining hair/feature/decal indices, personality and helmet choice.
Imported gender uses the same masculine/feminine values as character creation.

Tables `80a5e20d` (`808016fe`), `80a5e20e` (`808017f6`), and `80a5e20f`
(`80801906`) provide face, dye-channel, and palette hash indices respectively.
The palette table includes both character colors and equipment dyes.
`item_visual_state` stores normalized dye overrides, including empty overrides.
The six-entry `808046bc` array contains optional biased channel/palette pairs;
unused entries are explicitly unset to avoid captured colors leaking through.

The roster and gameplay equipment serializers emit those overrides. Selected
and gameplay equipment now use the roster's decoded slot map for armor,
subclass, shader and other supported cosmetics as well as weapons.

D1's observed customization API exposes a single `hairColor` and `featureColor`,
whereas PS3 carries three channels each. The exported channel is restored;
the two additional channels currently use -1. The import reports this limit.
There is no demonstrated reconstruction of those additional channels from the
single API hash yet; this is not a claim of pixel-identical appearance.

The native Exo creator's **Head Feature** and **Head Feature Color** controls
also use `HairIndex` and `HairColor[0]`: a selected spiked attachment and copper
color emitted 6 and 2145 in the original create request. `FeatureIndex` remained 0
and all three `FeatureColor` selectors remained unset. `FeatureIndex` retains its
public customization name and unverified visual role. A separate controlled
Human Face=584/FeatureIndex=0 roster case establishes eyebrow-region color for
`FeatureColor[2]` (2385/2386/2385); channels 0/1 remain visually unqualified.
The broad `FeatureColor` name is retained. See
`progress_logs/2026-10-26-visual-semantics/identity/featurecolor2-roster/receipt.json`.
See `progress_logs/2026-10-26-visual-semantics/identity/native-creator-exo-spikes/receipt.json`.

## Quests and bounties

Current quest steps and bounties are inventory items. The importer joins each
public item hash to the existing generic numeric objective definition, matches
objective hashes irrespective of provider ordering, and writes the existing
`quest_progress` table in the same transaction as item creation and membership.
It persists tracked state and the actual current step item, including completed
but unredeemed items. It does not invent the next step, grant rewards, or turn
in a completed bounty. Existing gameplay reconciliation/redemption applies.

Missing/foreign/duplicate/negative/inconsistent objectives are reported as
skipped. Explicit complete-without-progress can supply the definition's target;
missing incomplete counters cannot silently become zero. Inventory capacity is
bounded, and failure rolls back the character and import receipt together.
Import references use the active package bucket ranges, including bounties
250..265 and quests 278..309 (up to eight positional objective counters each).
The earlier flat gear/256..319 quest allocation was incorrect. Postmaster uses
189..208. Capacity violations roll back the entire transaction. Full imported
membership projections clear unused captured slots. All temporary character-creation starter items are removed before import;
missing or unsupported exports do not receive substitute possessions. API vault
transfers rebuild character references for imported and non-imported characters.

Tests cover provider/account-service/game-API transport, reordered objectives,
subsequent 9-to-10 pickup progress, restart, idempotent re-import, tracked state,
current API counter output, owner isolation, and native serializers.

## Account inventory and progression (September 14)

The importer now has a separate account receipt keyed by source membership and
bound to one destination RPCN account per environment. Vault and currency are
materialized once; another character import cannot reset spent balances or
resurrect a dismantled/transferred source instance. A source-item ledger survives
local item deletion. Older character-only receipts can add the account component
and missing progression/activity/history records without recreating deleted
characters, replacing existing native counters, or rewinding active quests.
These additions and the new character import are transactional on SQLite and
PostgreSQL. All new tables participate in `d1-db-copy`.

Shared items have no character owner. Vault items use the same supported roll,
level, lock and dye import as character items. Currencies are independent
account balances, keyed by public item hash, and are returned by account,
inventory and vault API reads. Unsupported currency identities remain stored;
only compatible item/bucket definitions can be emitted to the PS3.

`80a5f239` (`80801766`) joins bucket indices to `80a5e1fd` (`80801937`). The
numeric catalog and source hashes are in `v2/internal/investment/import_buckets.json`:

| Account inventory range | Contents |
| --- | --- |
| 20..127 | Vault armor (108) |
| 128..199 | Vault general items (72) |
| 200..307 | Vault weapons (108) |
| 308 | Glimmer |
| 309 | Silver |
| 310 | Legendary Marks |

Account `808018c7.root.6` contains 326 references. Currency references have a
zero instance key and balance in metadata field 0. June 8 frame 118 has Glimmer
kind `8365`, slot 308, key 0, balance 50. June 9's vault deposit has the weapon
at slot 200, quantity 1. The outbound account projection emits current DB vault
items and replaces the complete shared reference array; captured balances and
unused vault entries cannot overwrite it. Per-item talent projection follows
this materialization. These serializers are tested; this pass did not perform
a fresh OAuth-to-RPCS3 visual import trial.

`80a60da6` (`808010e1`) contains an account progression array followed by the
37-slot character progression mapping. `v2/internal/investment/import_progressions.json`
retains the latter and joins public rank thresholds:

| Selected progression slot | Public hash | Name |
| --- | --- | --- |
| 3 | 3298204156 | character_display_xp |
| 5 | 1716568313 | character_level |
| 6 | 2030054750 | character_prestige |
| 17 | 3233510749 | Vanguard reputation |

**Correction:** slot 5 is character level progression. Earlier notes called it
Striker XP because both counters advanced together. The runtime subclass item
has its own talent progression; the numeric equality did not identify slot 5.
Imported current/daily/weekly counters initialize `reward_progressions`, and
existing native login/mission/reward overlays use them. The API overlays live
counters onto stored public progression metadata, updating rank thresholds
when counters change. Unknown hashes retain their exported rank/XP metadata
and receive a warning rather than being assigned an arbitrary PS3 slot.
Faction pledge metadata (`factionProgressionHash`) is retained in API progression;
this does not establish a separate native faction-pledge wire mapping.

## Director and completion history boundaries

Character `Activities/` supplies `canLead`, `canJoin`, `isVisible`, `isCompleted`
and difficulty metadata. These facts are stored in `imported_activity_access`
and served by the local Activities endpoint. Explicit advisor quest
`completed=true` records are stored in `imported_quest_history`. This means
**reported completion**, not a locally executed turn-in, reward receipt, or
proof that an entire questline was redeemed. Current completed-but-unredeemed
quest and bounty items remain in inventory. No rewards are issued on import.

The public/authenticated endpoint contract and inspected responses do not supply
the raw PS3 unlock/status arrays. Director eligibility evaluates package
expressions against selected unlock flags and other inputs; quest item presence
alone is insufficient. Activity availability is the result of these expressions,
not enough information to uniquely recover their inputs. The existing 1,628
public flag-hash → runtime-ID/source-slot mapping remains valid, but it does not
supply the missing account's values. Do not turn `canLead=true` or an advisor
completion into blanket raw `7` overrides.

The 2,048-entry selected root.11 array is the same native history/Director
array (September 15 schema correction). The importer now restores positive
facts into this array:

- Supported equipment possession clears the bucket's discovery gate, using
  `80a5f21e / 80803480`. Weapon records alone do not unlock weapon slots.
- Explicit `isCompleted=true` activities map through public `completionFlagHash`
  and the active PS3 activity/source tables (293 activity mappings). Availability
  alone does not mark arbitrary missions complete.
- A narrow compatibility rule handles an omitted intro record: an explicit
  Tower (`2330516073`) `canLead=true` restores the A Guardian Rises access flag
  used by this client: activity `1856964953`, flag `2606717522`, source slot
  `41`, runtime `0x0083`. Slot 40 is insufficient and is left untouched.
  This is an access reconstruction, not a newly executed
  mission, reward receipt, or advisor quest-history entry. The provider facts
  remain unchanged. See the isolated trials in
  `progress_logs/2026-09-16-import-native-history.md`.

New imports and old imports on server startup receive the repair. A version
marker and per-flag receipts prevent restarts/retries from overwriting later
progress; retries can still restore newly supplied optional activity facts.
Unrelated native history and counters remain intact. Shared vault equipment
does not unlock every character's equipment categories. No rewards are issued.
Complete quest history and exact Director restoration beyond supported facts
remain unavailable from the observed export.
See `notes/director-unlock-tables.md` and `notes/quest-completion.md`.

## Other remaining boundaries

- Character inventory is a snapshot, not continuous Bungie synchronization.
  Retries add missing supported components but never replace live inventory or
  earned/spent counters. Optional endpoint omissions are reported.
- Only PS3-compatible item definitions and talent layouts can materialize.
  Unsupported appearance/dye hashes are reported; a supported item can still
  lack an unavailable dye override.
- Unconstrained roll variables use canonical zero. Hidden randomized art/stat
  parameters and the unexported material-cost variant are not reconstructed.
- Two additional hair/feature color channels remain unresolved.
- Account metadata, advisors, complete-character and triumph payloads are retained
  as provenance; this is not a claim that every field has a native game mapping.
- Serialization, persistence, provider-to-game API integration and both SQL
  backends are tested. Actual Bungie OAuth consent and visual in-game comparison
  still require a separate live trial.

## Local changes after import (September 15)

Provider snapshots retain only metadata not mapped locally. API responses overlay
current DB identity, customization, equipped items, level/Light, native dyes,
item talents/XP, current objective counters and lock/location state. Displayed
activity is cleared when no authoritative live activity view is available,
rather than retaining the provider's old activity. See
[server state audit](server-state-audit.md) for wire projection and limitations.
