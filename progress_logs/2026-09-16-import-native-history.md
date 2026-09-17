# September 16, 2026 — imported equipment discovery and Director access

The imported level-15 Warlock had inventory references and equipment, but no
native history. This caused all weapon categories to appear undiscovered.

## Static evidence

- Active `ps3_investment_globals_012f_4`, tag `80a5f21e`, class `80803480`,
  SHA256 `590d60d54322d9f72c85c2b01f7a11ef074a745401549bd52fc16ad35b928985`.
- 31 `80803472` records at `0x20`, stride `0x34`: bucket hash +0,
  runtime discovery flag +0x24 (u16), localized locked message +0x2c,
  equipment slot +0x30 (u8). Sentinel `ffff` means no discovery gate.
- Primary/Special/Heavy flags `09c9/09ca/09c8` map to selected history
  `615/616/614`; their messages explicitly say the weapon has not been found.
  Ship/vehicle/shader map to `610/613/609`. Artifact has its own gate.
- Exported `isCompleted` joins public activity `completionFlagHash` to native
  history. The generator intersects the manifest with the active PS3 activity
  table and selected source registry: 293 supported activity mappings.
- Headless, read-only Ghidra confirms `c5be34`/`c5be6c` accept only decoded
  status enum 2 as true. No game ELF changes were made.

## Isolated sandbox probes

Used the account's existing imported character; full progression JSON was backed
up privately before probing. Changes were restricted to native history. No
inventory, quest rewards, currencies, or character appearance were changed.

1. Only history 614/615/616 = 3: all weapon slots visible, equipped gun shown,
   inventory character preview renders. Tower still Requirements Not Met.
2. Add owned ship/vehicle/shader discovery: Tower still blocked.
3. Add only explicit exported activity-completion flags: Moon, Venus and Reef
   reveal; Tower still blocked. No intro completion record was exported.
4. Replace remaining unknown entries with known false: Tower still blocked.
   Discarded this experiment; unknown values restored.
5. Add intro completion slots 40 and 41: Tower selectable, normal Launch button,
   successful Tower arrival with the imported Warlock. These are the two public
   A Guardian Rises activity completion variants. Further isolation below.

RPCS3 ran headless on a7950x in the existing client-2 container, controlled by
`tools/rpcs3ctl.py`. Public sandbox server build was `a2b3d36`; the targeted
DB probes used its existing stored-history serializer. Emulator was the custom
public RPCN32 build. Game binary provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No client history or permission patches were used.

## Implementation

A transaction repairs supported equipment discovery and explicit activity
completions on new import, legacy startup and import retry. The version marker
makes legacy repair one-shot. Later gameplay/operator changes are preserved.
Shared vault equipment does not grant discovery to every character. Unrelated
history, progression metadata and counters are retained. Import grants no
completion rewards or turn-in receipts.

## Final isolation and verification

- Slot 40 alone: Tower remains Requirements Not Met.
- Slot 41 alone: Tower selectable. Public intro activity `1856964953`,
  completion hash `2606717522`, runtime flag `0083`. Slot 40 remains unknown.
- The importer applies this single compatibility prerequisite only when the
  provider explicitly exports Tower `2330516073` with `canLead=true`. This is
  inferred access reconstruction, distinct from direct `isCompleted` mapping.
  It does not alter original activity/advisor JSON or create reward receipts.
- Legacy repair records its version and the individual applied flags. A retry
  can add newly available optional activity facts without reasserting earlier
  flags over later gameplay/operator state.
- Full Go suite and staticcheck passed. Full DB suite passed with a disposable
  PostgreSQL 17 instance; final repair/retry tests passed on both backends.

The Tower visual-state expression using runtime `0f46` was a side investigation,
not the discovered access gate. It is not a selected-character source flag.
No general account-entitlement or all-history override was added.

The final slot-41-only trial reached the Tower normally. Durable evidence:

- `captures/rpcs3/import-native-history-20260916/weapons-unlocked.png`
- `captures/rpcs3/import-native-history-20260916/tower-arrival.png`

The experimental slot 40 and blanket-false history changes were removed. The
account retains only verified discovery, exported completion, and Tower-access
repairs. The original private snapshot remains in ignored run state.

## Resumed website → in-world inventory test

With the slot-41-only repaired character standing in the Tower, Playwright on
a3950x used the normal inventory website and its authenticated Bungie-compatible
API. Moving Cydonia-AR2 from the vault immediately produced the right-hand
**Cydonia-AR2 item-received popup**. Equipping it and then locking it on the
website updated the already connected game's inventory: equipped primary
Cydonia-AR2, 52 Attack, padlock and `R3 Unlock` action visible. No reconnect or
client memory patch was used. Evidence:

- `captures/rpcs3/import-native-history-20260916/vault-pickup.png`
- `captures/rpcs3/import-native-history-20260916/website-equip-and-lock.png`

This closes the previous in-world transfer/equip/lock verification gap. The
known live Light-display cache discrepancy remains separate.

After the browser trial, Psi Tempus III was re-equipped and Cydonia-AR2 returned
unlocked to the vault. A DB check confirmed both original item states. The
headless browser was closed, our emulator stopped, and its original network /
RPCN configuration restored. The disposable PostgreSQL test instance was removed.
