# Bungie character import fidelity

The authenticated import now materializes compatible D1 talent rolls, active
character/equipment appearance, and current numeric quest/bounty objectives.
It does not award completion rewards during import. Provider IDs never become
local item keys, and import retries never rewind subsequent gameplay progress.

## Provider data

The account service fetches the selected character, its private Inventory and
Progression using the linked Bungie OAuth token. The public Inventory response
can omit private/unequipped items: an empty public quest bucket is not evidence
that there are no active quests. A read-only D1 API check on September 14, 2026
confirmed `nodes`, `talentGridHash`, item `progression`, item levels,
`characterBase.customization`, and `characterBase.peerView.equipment[].dyes`.

Node hashes/indices are content-version dependent, as Bungie explicitly notes
in [its talent node documentation](https://bungie-net.github.io/multi/schema_Destiny-DestinyTalentNode.html).
The importer requires the item's PS3 talent grid and a complete matching node
set. It skips incompatible items with a reason rather than assigning captured
perks. Original provider JSON remains provenance; it is not the authoritative
quest counter store after import.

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
Regular inventory references use slots below 256; quest/bounty references use
256..319, with their existing eight positional progress counters.

Tests cover provider/account-service/game-API transport, reordered objectives,
subsequent 9-to-10 pickup progress, restart, idempotent re-import, tracked state,
current API counter output, owner isolation, and native serializers.

## Remaining boundaries

- Import is still a one-time snapshot per environment. Existing receipts are
  not automatically re-run or rewritten by this change; this avoids resetting
  progress on characters imported by an older version.
- Shared vault, shared currencies, and account-wide/Director unlock flags remain
  outside the character import.
- Only the PS3-compatible definitions can be used. Unknown talent layouts are
  skipped; unsupported appearance/dye hashes are reported. A supported item
  can still lack its custom dye override if those hashes are unavailable.
- Roll variables not constrained by exported node choices use the canonical
  zero value. Extra hidden randomized art/stat parameters and the unexported
  material-cost variant are not reconstructed. Talent rolls here means the
  exported node choices/activation, not every internal random parameter.
- This work validates protocol serialization, persistence, and API integration.
  It has not yet visually compared an actual OAuth-imported character against
  the live game. No RPCS3 session or client patch was needed for this pass.
