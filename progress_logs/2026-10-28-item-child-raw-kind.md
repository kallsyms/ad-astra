# Item child compact kind

Root review 208 accepts the received `RuntimeItemState.RawKind` control only for
native tooltip presentation. The same carried Khvostov key receives
8e0e → 8e17 → 8e0e while reference Kind remains 8e0e. Magazine changes
25 → 22 → 25, stat-bar lengths change and restore, and the Equip cue disappears
and returns. The Khvostov name, flavor text and Attack 5 remain held. No Equip,
Use, Details or Dismantle action was activated.

The two kinds name compatible installed starter Auto Rifles with the same grid
279, progression -1 and intrinsic node. B deliberately disagrees with the held
reference Kind. This does not establish interchangeability, malformedness,
firing capacity, generic stat units, equip success or a name selector. Only the
item child scalar was changed; no DB kind, item, talent, history or progression
cell was prepared.

The first A request was rejected before publication. Its reference hash used
the raw SQL row's `selected_count` zero, while the exact frozen
`Store.SelectedItemReference` getter projects `character_inventory_state`'s
counter 62 into that JSON member. Correcting the read-only hash calculation and
using a unique corrected-A case ID succeeded in the same client. The original
request, rejection and snapshot remain preserved. The private guard, serving
binary and DB were unchanged. The initial JSON-spelling compile error and the
bounded cursor detector's avatar-head false positive are also retained as setup
diagnostics, without a semantic claim.

Complete original item frames 46/194/365/412 decode with the pristine native
schemas. Only `/3` changes and A2 exactly restores A. World frame 64 stays held;
all five selected publications precede corrected A. Native slot 93 independently
contains the held kind, key, quantity 1, order 57 and flags zero under header 62.
Seven DB tables hold across all four measured snapshots; only session and
resource-sequence records vary.

Both owned containers stopped and all five baseline global hashes were restored
before the GPU handback. The immutable archive is
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-028/item-raw-kind001`.
Its manifest SHA256 is
`529aaaa04092deb8ea7ab250057f2713a14de53afd1d1f652c6143460ed7a8fc`.
All 127 files and 40,695,958 bytes were verified on NAS without discrepancies.
Three focused private tests and independent complete native-output decoding
passed before the single Go 1.26.3 build. Production behavior is unchanged.

See the [owner result](2026-10-26-visual-semantics/equipment/eq-item-raw-kind-001-result.json),
[independent review](2026-10-26-visual-semantics/equipment/item-raw-kind-root-independent-review001.json),
and [compact receipt](2026-10-26-visual-semantics/equipment/re-item-raw-kind-001/compact-review-receipt001.json).
