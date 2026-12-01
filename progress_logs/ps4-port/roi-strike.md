# 2026-12-01 — Wretched Eye reconstruction for Orbis56578

Work started from private branch `ps4`, revision `76634cb0`, with concurrent
campaign, catalog, access, assists and raid changes. No push or emulator run was
performed. Package extraction and Go builds used the authorized private `epyc2`
lab, in `~/d1-ps4-lab/roi-strike`; bulk extracted tags and executables stay there.
Only ordinary Director node426 is registered. This is an offline, reconstructed
implementation; it is not a native gameplay acceptance claim.

## Retail contract and scope

The intended route is Forgotten Pass → Bunker Triglav → Cyclone → silos/boss.
Sources agree on destroying SIVA nodes, opening the bunker, defeating its
midboss, reaching the chained Ogre, scanning it, and killing Kovik while the
invulnerable Ogre chases players. Ogre death is not a completion prerequisite.
The boss has reinforcement/shank waves and relocates around the arena.

Sources consulted:

- [Wretched Eye walkthrough](https://www.destinypedia.com/The_Wretched_Eye/Walkthrough)
- [Mission transcript](https://www.ishtar-collective.net/transcripts/the-wretched-eye)
- [Strike and node guide](https://destinygamewiki.com/wiki/The_Wretched_Eye)
- [Rise of Iron strike guide](https://www.gamerstemple.com/featured-article/1482/destiny-rise-of-iron-the-strikes)
- [2016 strike-specific rewards](https://www.shacknews.com/article/96957/all-of-the-strike-specific-loot-in-destiny-rise-of-iron)
- [Skeleton Key/Strike Hoard guide](https://www.gosunoob.com/destiny/how-to-get-skeleton-key-rewards-strike-specific-loot/)

Guide descriptions differ on the first node count and encounter alternatives.
The source declares three groups `a/b/c`, each with three locations, then three
groups `d/e/f`, also with three locations. This implementation chooses location0
in every group and the Captain midboss. These choices are reconstruction policy.
Candidate alternatives are not population counts or evidence of allocation.

The separate Kovik's Sin quest is integrated by the access worker through the
ordinary `activity.complete` fact. Owning that quest is not required for ordinary
completion or Results. The quest progresses once from the Wretched Eye step to
the Shiro return step; no separate quest-mode Director registration was added.

## Installed identities and source artifacts

The selected CUSA00219 01.33 package set was checked using the shared native
catalog tools. Scenario `strike_oath` is `8179e026`, private checksum `3c49f5d2`,
public checksum `6f6109d6`, 25 bubbles and26 states. Native map18 additionally has
state1. Normal node426 is public hash3101766066/type4110605575, level38.

| Scope | Object | Registry | Native map / Current |
| --- | --- | --- | --- |
| mission | phase objects`817a4e55`/`817a4ecd`/`817a500d`/`817a575d` | `f58ad78e` | global |
| common | source common object | `4786c0e0` | global |
| bridge | `817a4e56` | `f5babc9e` | 3 /24 |
| bunker | `817a4ece` | `f71dac2a` | 4 /32 |
| silos | `817a500e` | `fa12681a` | 16 /128 |
| Hoard | `817a500f` | `527cbe00` | 16 /128 |

The full shared sensor extraction covers53 objects,5013 declared slots and2479
placed descriptors with no missing/unsupported dependencies. The compact
runtime catalog is
`v2/internal/bap/content/orbis56578_roi_wretched-eye_sensor_catalog.json.gz`.
The independent scoped source contract,
[`roi-strike-source.json.gz`](roi-strike-source.json.gz), retains380 controllers,
45 candidate entity definitions, three firing-area definitions, placement
transforms, fixed-member hashes and source hashes. Its reduced candidate roster
is embedded beside the runtime sensor catalog.

The source exporter is `tools/ps4/roi_strike_contract.py`. Against the complete
shared `scene_catalog.py` output, use registries `f58ad78e`, `f5babc9e`, `f71dac2a`,
`fa12681a`, `527cbe00`. Regeneration with those five registries produced bytewise
identical deterministic gzip source and candidate artifacts after the direct
config/indirect placement reader correction.

Fixed source identities include:

- Captain: parentF1:38, actorF2:39, member`4dc4aacb`, combatant`387b8c7d`.
- Kovik: parentF1:71, actorF2:72, member`e24ce7ff`, combatant`c3cffdaf`.
- Ogre: parentF1:73, actorF2:74, member`7d60afe8`, combatant`e65598e4`.
- Ogre filterF33:138, holderF24:112; chained passengerF37 and scanF4 are
  separate controllers. The Ogre is allocated before the scan and released
  when the accepted current-revision scan starts the boss.

All chosen node locations are actual F4 placements, not player landing poses.
Bunker indices107/110/113 are groupsa/b/c; silos113/116/119 are groupsd/e/f.
Progress requires each group's own allocated generation, earlier live getter,
and later requested bound-entity response with no live entity. Bare squad clear
counts cannot destroy these nodes.

## Implemented flow and recovery

| Stage | Required evidence | Result |
| --- | --- | --- |
| bridge | admitted Started/current bridge | source mixed Hive/Fallen population and bunker objective |
| outer bunker | nodea plus three outside cohorts | outer door and inner nodes enabled |
| inner bunker | each ofa/b/c individually destroyed | Captain and support allocated |
| Captain | exact member terminal plus current-generation actor death | inner door, Cyclone/silos objective |
| silos | each ofd/e/f individually destroyed | final barrier and boss-room objective |
| boss room | native player monitor occupancy plus three guard cohorts | chained Ogre and scan enabled |
| Ogre scan | current generation and exact inactive-authority revision acknowledged active | Kovik and first add/shank wave |
| Kovik | exact source actor/member terminal with current-life death corroboration | ordinary receipt, countdown, Hoard |
| postgame | countdown boundary | native Results; deferred reward transfer on return |

Finite population sizes, three boss waves, quarter-health relocations and the
selected AI rows are explicit tuning. Kovik uses the four authored boss firing
areas; the Ogre/shank rows retain authored boss arena areas. Low Kovik vitality
switches the Ogre selector; a speed increase has not been recovered. Both side
paths are kept open while finding silo nodes; the final barrier stays earned.

Wipes preserve earned node letters and cleared cohorts. Transient live witnesses
are discarded on scene/retry/observation changes. Silo retry resets room presence
and guards, then re-arms the scan/boss path. Source constructor and restore
effects recreate door/object state from durable progress. Stale generations and
old observation epochs do not credit a replacement life. Native checkpoint spawn
and actual door passage remain physical acceptance work.

## Hoard target and rewards

The Hoard's collectible token was recovered using registered executable metadata,
not by copying the old component offset. Legacy class`808034a1`, GUID`ea5e68b4`,
has68 actual typed fields represented by79 descriptor pairs. Every field kind
and referenced child type matches the Orbis descriptor in the same order. The
legacy consumer's target at`+0x194` is field ordinal51, which is`+0x28c` natively.
Component`817a51b6`, root`0x3e8`, supplies target`527cbe00`; the chest is placed at
`(17.622976,419.59323,-60.86405)` in map16. Earlier tempting values at`+0x80` and
`+0x98` were not used as collectible targets.

[`roi-strike-collectible-layout.json`](roi-strike-collectible-layout.json) records
the complete join, source hashes and extracted target. Reproduce with
`tools/ps4/roi_strike_collectible_layout.py` and the private legacy/native images
plus the installed component extract. No executable is tracked. The relevant
legacy consumer is documented in
`captures/ps3/analysis/20261005-collectibles/native-consumers.txt`.
The private legacy input was `EBOOT.1.24.ca.elf`, with patch provenance in
[`EBOOT.1.24.ca.elf.patches.json`](../patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
It was read only for registered metadata, not run in an emulator.

An owned, living primary player in the completed current silos scene must report
the exact chest token, map and position against successfully published enabled
chest authority. The transaction requires the committed ordinary completion
receipt, consumes exactly one carried unlocked Skeleton Key614056762, allocates
one exclusive item, and commits an immutable Hoard receipt. Duplicate/concurrent
claims cannot debit or grant twice. Inventory publication is retried from that
receipt after a failed write, before withdrawing the chest.

The documented exclusive pool is Devil's Dawn1387145760, Anathema Cannon
Mark149060560 and Hood of Malok3872841536. Class filtering and equal deterministic
choice weights are preservation tuning. Native item indices are6465(Key),
6360(Dawn),5947(Mark),3859(Hood). New-only server kinds occupy`a180..a182`,
independently of native and original PS3 compact indices. Gear uses the bounded
native level50/required40/quality0 creation recipe; adaptive retail Light, RNG and
roll parity are not recovered. Full-inventory failure rolls back the key debit.

Ordinary completion uses the existing disclosed two-world-item strike reward
policy, separately from the Hoard. It creates no legacy history slot for this
new public activity. The ordinary Director mode does not mint Skeleton Keys;
retail key acquisition/None Are Perfect is outside this implementation. Hoard
sharing is currently scoped to the activity owner, matching the existing chest
reward helper's scope, not a claim of three-player reward parity.

## Offline checks

Run on the complete shared source snapshot in the private remote check tree:

```sh
go test ./v2/internal/db ./v2/internal/investment ./v2/internal/game ./v2/internal/bap \
  -run 'TestWretched|TestROIStrike' -count=1
python3 -m py_compile tools/ps4/roi_strike_contract.py tools/ps4/roi_strike_collectible_layout.py
```

All nine focused top-level tests passed on the final strike snapshot. The
focused cohort covers cold combined and separate Ready/Started admission
through the real generated handler/native player conversion, all26 constructors,
every source effect, node barriers and observation fences, complete reducer
progression, retry preservation, and genuine serving completion. The terminal
test preserves an independent ordinary C12 class/opaque tail and changes only
its victim combatant/member to Kovik; the disposable account uses its captured
owner key. Earlier encounters are explicitly reducer scaffolding, not earned
native travel. It publishes the actual native character baseline and prepares
the real admission; no baseline map is seeded.

That serving test exercises completeMission, one ordinary receipt, no old-build
history mutation, native Results projection, early delivery rejection, actual
postgame reward transfer and duplicate reference stability. Its Hoard section
uses an independent collectible layout, ownership/map/position/readiness/default
authority negatives, keyless rejection, one owned key fixture, partial inventory
write/retry and duplicate receipt stability. The three silos nodes additionally
pass the actual generated F4 handler and real serving projector one at a time;
first-zero, missing bound response and stale generation cannot credit them. The
return test fails the native inventory write twice after the DB reference
transfer, then verifies recovery on the same session and an inert duplicate.
The store test additionally makes
four concurrent claims and proves one debit/grant. These are offline protocol
and persistence checks, not evidence of a console player's attacks or interaction.

## Remaining physical acceptance and inventory

Native acceptance must establish initial map3 insertion/spawn, actual route and
door channel polarity, visibility/hit/death of each selected SIVA node, intrinsic
scan eligibility, Ogre allocation/chains/invulnerability/chase, Kovik and shank
navigation, low-health Ogre behavior, wipe/re-entry landing, Hoard interaction,
visible rewards/Results and settled exit. Node entity`817c2435` includes its own
device/event/expression components; the requested F4 producer is wired, but its
actual damage-to-deallocation behavior has not been witnessed. No node/marker
coordinate has been treated as safe player floor. Initial insertion24 and the
empty spawn selector are guide/source-supported reconstruction choices; a
native first insertion descriptor/landing is still unqualified. Retail voice,
music timing, random alternatives, Heroic/Nightfall/scoring and network fireteam
Hoard parity are not accepted by these checks.

[`roi-strike-node-inventory.json`](roi-strike-node-inventory.json) independently
joins all installed named variants to native Director descriptors, exact scenario
symbols and initializer tags. Only426 is implemented/registered here:

| Activity | Principal native nodes | Scenario | Distinct work still required |
| --- | --- | --- | --- |
| Wretched Eye | 426/427/428;480/502/517/646 | `strike_oath` | other difficulty/modifier policy |
| Sepiks Perfected | 429/430/431;481/503/518/647 | `strike_starfish` | Splicer replacement and elemental shield/cannon loop |
| Abomination Heist | 432/433/434;482/504/519/648 | `strike_turtle_dlc03` | source replacement enemies/boss and revised rewards |
| updated Shadow Thief | 555/556/557;564/567/649 | `strike_oyster` | Taniks Perfected encounters and Hoard |
| updated Nexus | 558/559/560;565/568/650 | `strike_lobster` | Taken/relic/Aegis final encounter and Hoard |

The installed older Shadow Thief nodes still name`strike_vampire`; older Nexus
nodes name`venus_portal_1`. Matching public activity names do not justify aliasing
their changed counterparts to the 1.24 scripts. Sepiks has25 native states;
Abomination/Shadow Thief updated scenarios have15, Nexus updated has29. The
independent [Sepiks walkthrough](https://www.destinypedia.com/The_Devils%27_Lair_%28strike%29/Walkthrough)
and [2016 full playthrough](https://www.youtube.com/watch?v=YzrCnNvCItA) identify
the elemental captain-cannon shield loop. [Abomination guide](https://destiny.fandom.com/wiki/The_Abomination_Heist)
and [Dawning quest guide](https://twinfinite.net/ps4/destiny-the-dawning-variation-on-a-theme-quest-guide-rewards/)
identify additional revisions. Those sources establish required mechanics, not
their native producer or numeric wire identities.

Retrospective: exercising completeMission found missing shared native completion
policy and reward/status/profile serialization that reducer tests could not
detect; catalog fixed those shared boundaries. The Hoard work found that native
registered metadata preserved typed field order despite changed pointer sizes,
allowing a reproducible target recovery. Neither source metadata nor successful
serialization substitutes for the pending physical producer checks.

### 2026-12-01 addendum — outer entry publication

Catalog review found that the earlier cold fixture manually attached its mission
and therefore did not cover the complete outer entry publisher. `EntryUnknown48`
had intentionally remained zero pending native descriptor evidence. It is now
the actual node426 descriptor`0x260b0+0xa4` word`b9d966e7`. Independent native
cohorts qualify this field alignment:158 story rows`648999f4`,20 social rows
`5ec025c8`,12 cinematic rows`4d78882e`,10 patrol rows`71aec1dc`,45 ordinary strike
rows`b9d966e7`. Nightfall rows have a different value and remain unregistered.
`tools/ps4/roi_strike_inventory.py` reproduces those checks and the53-node
inventory. This is cohort-backed alignment, not a claimed metadata GUID join for
the activity descriptor; that legacy descriptor GUID is absent in the new image.

The new outer regression selects node426 through `handleDirector`, admits its
leased C03 through `handleSelectedAccount`, publishes Current and its actual
membership identity, sends separate native Ready/Started, and observes a
successfully written entry carrying `strike_oath`, the exact category, launch
hash and player. The real opening reducer and bridge allocation then settle.
The first trial fixture still had the new-character introductory flag and was
routed to the Guardian path; explicitly disabling that flag in this disposable
protocol fixture fixed the test. No production routing bypass was added.
The outer regression passed independently; the original cold test remains as a
separate combined Ready/Started and repeated-Started control.
The final ten-test focused cohort passed after the category/outer-path changes,
as did all three strike Python compile checks and `git diff --check`.
