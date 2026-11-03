# Cryptarch exchanges

Native generated request `0385` is a vendor purchase, not a Rahool-specific
message. The PS3 1.24 path `007e1304 -> 00472f50 -> 00c4f3e8` carries a
sign-biased vendor `i8`, sale `i16`, and optional `u64` timestamp. The June16
hardware request (frame78638 in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`)
`0385918071800000003518f33e80` means vendor17, sale113,
timestamp `6a31e67d`. A timestamp is not a proven unique purchase identifier.

An ordinary current Rahool observation independently joins Sale 113 to a
readable Leg Armor Engram cost of 1/1, the actual `0385` request, committed
consumption/grant and a unique new Agema Type 1 tooltip. The input is a disclosed
test engram prepared through `Store.GrantItem`. Separate reviews of the same
originals associate native Vendor 17 with the visibly approached Master
Rahool/Cryptarch and typed `CostKind = 0x87af` with this displayed and consumed
Leg Armor Engram. `CostKind` is a local policy member, not another `0385`
operand. These observations do not isolate selectors or prove other addresses,
NPC GUID/table mapping, quantity/eligibility policies or retail probabilities. See the
[Sale review](../progress_logs/2026-10-26-visual-semantics/equipment/cryptarch-sale-root-independent-review001.json),
[Vendor review](../progress_logs/2026-10-26-visual-semantics/equipment/cryptarch-vendor-root-independent-review001.json),
and [CostKind review](../progress_logs/2026-10-26-visual-semantics/equipment/cryptarch-cost-kind-root-independent-review001.json).

Character progression slot 13 carries the `faction_cryptarch` three-value tuple
with definition index 126. An isolated current-value `0 → 1500 → 0` publication
left Rahool's Reputation Details as the same descriptive popup, including an
ordinary close/reopen. No numeric reputation widget or field irrelevance was
established. The native progression supplier resolves this tuple layout and
derives rank/progress outputs, but the exact Rahool widget binding remains open;
see the [scoped review](../progress_logs/2026-10-26-visual-semantics/equipment/character-progression-values-root-independent-review001.json)
and [source boundary](../progress_logs/2026-10-26-visual-semantics/equipment/re-character-progression-values-001/widget-caller-input-source-followup005.json).
The common screen's special data-object accessors delegate through an already
installed object at `+0x88`; its constructor clears that pointer. The
[bounded constructor/accessor/update trace](../progress_logs/2026-10-26-visual-semantics/equipment/re-character-progression-values-001/rahool-screen-data-object-source013.json)
does not identify the initializer or the active rank-model receiver.

The active vendor table maps Rahool17 to `80a633c4` (public4269570979) and the
Reef cryptarch37 to `80a633d8` (public1303406887). Each has148 engram sales.
Vendor rows contain the `808016df` sale array (stride84); each supported sale
has one `808019f7` cost (quantity1) and one reward proxy (quantity1). Rahool sale113 (Reef sale105)
consumes `87af` and resolves proxy `86ca`. The proxy's `80801908` component
names uncommon/rare categories; their zero-valued declarations do not recover
actual roll weights or quantities. The historic `8149` grant is one outcome,
not a general decryption rule.

`tools/extract_cryptarch_policy.py` reproduces the normalized sales from the
validated active PS3 package rows. `cryptarch_policy.json` retains row hashes
and explicit item identities. The manifest annotates source attribution; its
source lists are not an engram drop table.

## Preservation policy

The retail server roll table remains unavailable. The implemented policy
preserves the engram's rarity and equipment bucket and grants the character's
class (or class-neutral weapons). Uncommon/rare equipment comes from reviewed
classic ordinary weapon and armor families. Legendary/exotic equipment comes
from active definitions attributed to ordinary class, Gunsmith, Vanguard,
Crucible-quartermaster or Xur vendors. This deliberately reconstructed pool is
not a claim about retail probabilities, upgrades, special engram seasons, or
exclusive drops. Unsupported bucket/class combinations fail without consuming
anything. Reward item level is the current character level; retail attack
rolls and randomized perks are not reconstructed.

An exchange atomically consumes one owned, unlocked, unequipped engram,
allocates a new runtime item, initializes normal talent/reference state and
persists a receipt. Capacity or grant failure rolls back the consumption.
Retries of a session/RPC-context pair return the original receipt; distinct
RPC contexts can purchase again even with the same timestamp. Reconnecting
creates a new session and therefore does not imply cross-session deduplication.
Both successful requests and retries publish current owned state and the
consumed identity's tombstone, without replaying historical progression.
