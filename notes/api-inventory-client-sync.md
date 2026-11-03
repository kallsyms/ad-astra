# Website inventory changes in the game

API inventory mutations persist through `APIMutate`, then dispatch
`api_inventory_sync` to the account's active main connection. The push includes
runtime items, complete character membership (including empty slots), equipment,
and shared inventory. Activity/Director
initialization fields must remain absent from these deltas.

## Lock flags

Item locking belongs to the inventory **reference**, not the runtime item's
metadata state. Both `80801714.root.3` (character) and `808018c7.root.6`
(account/vault) carry the 32-byte native reference. Its flags at offset `0x18`
are `Meta2` in the server representation; bit zero is locked. Project this bit
from `items.locked`, retaining other flags.

Static evidence from the unmodified 1.24 ELF:

- `007c1e90`, the investment item lock event handler, calls `008208b8` to
  resolve a reference and tests bit zero of its flags (`007c1ed0`).
- `007c1f50` selects operation 8/9 for lock/unlock.
- `007e12fc` handles operations 8/9 by setting/clearing bit zero; operations
  11/12 independently alter bit one.
- `008208b8` copies the reference's `+0x18` flags into its output. It resolves
  both selected-character and account inventory tables.

Before this projection, website locking persisted successfully but the game
still offered Dismantle. Updating only runtime item metadata cannot fix it.

## Acquisition notifications

In the September 16 deployed-sandbox trial, withdrawing Cydonia-AR2 through the
website immediately displayed the game's right-side item acquisition popup.
This worked with selected-character acquisition-ring field 4 omitted. Do not
reintroduce capture-specific notification fields to produce this popup.

## Equipment discovery

Acquisition and initial ownership have different discovery policy. Retail
character creation owns Default Shader while source 609 remains false; the
first weapon pickup completes Primary source 615 without publishing 609. The
shared grant/delivery and Vault Take paths now complete only the qualified
carried item's installed bucket discovery in the mutation transaction. Initial
starter/import materialization, pending Results rewards, Vault-only ownership
and Postmaster entries do not count as a new carried acquisition.

`BuildAPIInventoryUpdate` publishes represented buckets' stored true history
through the existing sparse-history codec, retaining absent false entries and
omitting activity/Director initialization. A fresh ordinary Guardian pickup
verified source 615=true, Shader 609 still false, and an unlocked Khvostov tooltip
showing Requires Level 1, Attack 5 and Magazine 25. Its native item is 1/1/0 while
stored PowerLevel remains 5; this observation does not establish a general
stored-power formula. See
`progress_logs/2026-10-26-visual-semantics/equipment/inventory-discovery010/result010.json`.

## Unresolved display and eligibility

The imported-character trial still showed Light 69 after the API recomputed
it as 66. Adding selected-character root field 17 and then the independent
roster card did not fix the live display; those experiments were removed.
The remaining cache/notification path is not established.

The initial trial's locked weapon slots and blocked Tower were traced to
missing imported native history. Equipment discovery flags restore the weapon
slots; the intro access flag restores Tower admission. Both were verified on
September 16 with the imported character, including Tower arrival. See
`notes/bungie-import-fidelity.md` and
`progress_logs/2026-09-16-import-native-history.md`. This does not resolve the
separate live Light-display cache issue described above.
