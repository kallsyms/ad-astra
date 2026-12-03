# 2026-12-02 — Siege Engine Titan loadout preflight

Published retail runs give two classes to investigate. The normal full-run
author credits ToxicAirr's Titan part technique. Crotas Cake's first-person
tutorial description identifies Sunbreaker with Suncharge or Scorched Earth.
It describes overlapping a real part pickup and a final Hammer of Sol throw
near the end of the Super, transporting the holstered part, and switching back
to the carried part at the rig. Exact video frames and timing remain unseen.
[Normal solo recording](https://www.youtube.com/watch?v=R4GHzfjkc5w) ·
[Titan part tutorial](https://www.youtube.com/watch?v=10qY1Nn8HRk)

The solo Siege retrospective independently credits Kylo Brent's Heroic Hunter
5-Blink clear. Bladedancer Blink is installed at node13 and has a scoped
switch policy at 310000 XP with acquired Double Jump. That policy requires an
already active member of the Blink/Higher Jump/Better Control set. Fresh
acquisition of that set, the route inputs, required passives and normal-mode
clock margin remain unqualified. The retail encounter has three genuine parts
and sockets, the initial hull breach and wall ride, the drop-side Captain and
Meksis's ramp gate. [Solo Siege retrospective](https://www.youtube.com/watch?v=EkxxbkKNxsA)

## Installed equipment and talents

The manifest-selected `ps4_investment_globals_0132_6.pkg` hash
`6f978a6c98d57af7cbeab4d7a84fc2a0bbc7c98a6fab4832051fb1cffc2b1eea`
supplies the War Numen Crown, Fist, Chest, Boots and Mark, Sunscorched Lens and
the primary Sunbreaker subclass item. The independent public item definitions
provide the base50 level40 recipes and displayed primary-stat endpoints.
The installed primary-stat consumer yields 400 from base50 and quality100
for these six items, Hung Jury SR4, 1000-Yard Stare, Ruin Wake and Vanguard
Shell. Some ordinary drop recipes end below quality100. The 400 setup is a
prepared test loadout. The five armor rows have independent native/public
arrangement matches. The artifact's qualified contribution is its Defense.
[Titan gear source](roi-titan-gear-fixture-source.json) ·
[Native stat consumer](roi-native-weapon-stats.md)

Sunbreaker public item `21395672` is installed at index4324. Its public grid
`875143769` selects native `80a66027`, index889 and progression110. The
manifest-selected `ps4_investment_globals_0133_6.pkg` hash is
`d976e040f955173c112ff007438da3de5f166df34f2668c8fb16aa1344fcb2f9`.
The active PS3 comparison grid is `80a6336a`. Both builds carry raw header
`f45d8278` and resolve public progression `1514588224` through selector110.
The 30 ordered nodes, activation/property rows and all 28 progression thresholds
match across the parsed sources. The qualification now checks the raw header
and the actual progression row independently. The PS3 reproducible fixture
uses the extracted `80a6336a` bytes and the `80a60da5` progression table.
Selector110 starts at `0x0de0` in that table with 28 eight-byte XP records
starting at `0x4740`. Feed this comparison in the existing `gridHex` and
`progression.rowHex` / `stepRecordsHex` format used by `talent_index.py`.

| Talent | Node | Earned item XP | Pattern or modifier |
| --- | ---: | ---: | --- |
| Lift | 0 | 0 | Slot3 pattern9 |
| Fusion Grenade | 1 | 0 | Slot0 pattern27 |
| Hammer of Sol | 9 | 0 | Slot1 pattern14 |
| Suncharge | 11 | 174000 | Hammer pattern14 modifier `a4bf3841` |
| Scorched Earth | 12 | 339000 | Hammer pattern14 modifier `d18a18c0` |

The zero cumulative XP follows the initial zero-length ranks in this subclass
progression. The ordinary node requests still acquire the selected steps. Both
variant rows require Hammer of Sol's acquired node set and an expression that
reads flag5021. The existing independently authenticated native Taken King
offer supplies slot249. The variant pair shares its exclusive set with
Forgemaster. These two selections use the existing switch transaction and
publish one selected modifier in the Hammer slot. The installed signed
pattern byte for each modifier is −1, and the native ability-triple resolver
branches past that value. The variant purchase therefore preserves existing
ability triples. General gear and subclass passive-perk publication remains
unqualified. [Talent and native request proof](roi-raid-sunbreaker-talents.json) ·
[Offer source](roi-native-offer-projection.json)

## Offline validation and native boundary

The scoped test prepared a disposable Titan using ordinary inventory grant,
equip and activity XP transactions. It exercised the actual selected main
connection's native `0321`/`0322` handler and inspected delivered world
resources. The controls rejected an absent Taken King offer, insufficient
equipped subclass XP, missing acquired Hammer and duplicate active same-set
selection. Switching changed the one Hammer modifier while preserving the
base patterns, and replay returned current state. Ten native creation inputs
produced Level 40 / Light 400 through ordinary equip. The native world
resource contained Light 400 and the installed Titan visual selectors.
Focused BAP, database and investment tests passed on epyc2, along with pinned
staticcheck v0.8.1 for those packages and three race-enabled passes of the two
native ability tests. Regeneration qualified Sunbreaker and the six existing
base grids. In-memory changes to the native grid header, an ability slot, a
modifier hash, its target pattern and an XP threshold each failed the
corresponding source check.

The offline fixture used an isolated simulated trusted offer and activity XP
receipts. A native trial needs its own authorized identity and independently
verified offer, ordinary Hammer activation and native observation of the
variant effect. A successful Siege trial must witness the actual owned part
lifetime, holster/reselect behavior, current timer and all matching socket
acceptances. Carry rules and the existing Hunter gameplay session were outside
this offline preflight. [Solo audit](roi-raid-solo-audit.md)

## 2026-12-02 15:24 UTC Sunbreaker movement choices

The Bungie English manifest names the same three Lift alternatives recovered
from Orbis grid 889 and the installed PS3 comparison grid. All require owned
base Lift node 0. The shared movement choice set is `01180874`.

| Choice | Node | Owned item XP | Lift modifier | Additional requirement |
| --- | ---: | ---: | --- | --- |
| Increased Height | 6 | 24000 | `7f96b2d9` | None |
| Increased Control | 5 | 150000 | `e28c7188` | Verified Taken King offer |
| Catapult | 10 | 294000 | `54993ffe` | Verified Taken King offer |

The ordinary `0321` handler acquires the first eligible movement choice.
The `0322` handler replaces the one active same-set choice. The native
`808018e8` operands specify target pattern 9 and use the empty direct
pattern value, so the World projection writes one qualified modifier in
Lift slot 3 while preserving the base ability triple. The handler and
resource-writer test covers missing XP, missing base, the required offer,
first acquisition, switches between all three movement choices, independent
Hammer selection, and current-state replay.

The existing private trial retained its current build and character state
during this offline qualification. A later native trial still needs to
observe movement under the selected modifier. [Lift source receipt](roi-raid-sunbreaker-lift.json)

The full BAP, database and investment package suites passed on the
isolated epyc2 source with its matching historical test fixtures. Pinned
staticcheck v0.8.1 passed for those packages. The ordinary Sunbreaker
handler and resource-writer test passed three race-enabled runs.
