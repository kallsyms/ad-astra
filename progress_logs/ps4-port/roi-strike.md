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

### 2026-12-01 resumed preflight — category metadata and authored spawn closure

The native source-schema index subsequently resolved the activity descriptor
despite its changed GUID. The complete17-field typed-order join in
[`roi-strike-activity-layout.json`](roi-strike-activity-layout.json) proves
legacy category `+0x5c`, ordinal16, becomes native `+0xa4`. This supersedes the
earlier GUID-join limit above and independently supports the category cohort.

[`roi-strike-route-preflight.json`](roi-strike-route-preflight.json) retains the
complete authored player spawn groups from Forgotten Pass `817da445` (map3,
Current24), Bunker Triglav `817da493` (map4, Current32) and Cyclone `817e272c`
(map16, Current128). There are9/22/10 points, each with its actual group hash,
rotation and placement transform, and11 source-resource hashes. All three
placement transforms are identity. This is source preflight only: no candidate
is qualified live floor or a memory-hop target. Initial landing, ordinary route,
combat and completion still need native validation.

The coordinator authorized a second independent native trial while the campaign
controller remains with assists. The private trial reserves container prefix
`d1ps4-roi-wretched-eye-native`, its own provider network namespace/IP
`172.20.0.3`, no host-port mappings, profile `runs/roi-wretched-eye-native`, and
DB `authenticated-state/roi-wretched-eye-native/game.sqlite`. Access's clone
helper made a read-only SQLite backup of the independently audited provider;
the original provider, existing grants and active campaign namespace remain
unchanged. The copied SDK configuration represents those same local-provider
grants and is not a recovered retail Store license or key.

The level40 Hunter's source-qualified legendary equipment was granted and
equipped once through Store APIs, deriving Light300. All22 protected mission,
quest, progression, activity and offer table digests remained equal to the
frozen baseline. These items and baseline returning-character history are
prepared test state, not earned strike progress. Initial server binary SHA256
is `a16697b2db78c52907a0f1a04de4e809fdac04f9a0fe2e54e74bc2d7f7822f92`.
The observer emulator is the same qualified campaign executable, with a separate
profile/cache and fresh Wayland runtime directory. The first startup had a
trace-directory mount error, then a client-first UDP bind conflict; only this
trial's containers were corrected/restarted before sign-in. The normal server
now starts before this client. These setup attempts earned no gameplay state.

### 2026-12-01 native prerequisite and Quest/Director comparison

The coordinator subsequently authorized an explicitly prepared prerequisite on
this isolated account. A guarded private helper used `APIItemByHash(16529350)`,
`Store.GrantItem`, `ApplyQuestProgress` with every objective set to zero, and
`ReconcileQuestTransitions` to own the Wretched Eye step (`0xa202`). This is an
imported step, not earned Bad Blood acquisition or gameplay. No virtual parent,
campaign completion, activity award, mission history or native scalar baseline
was supplied. The canonical reference is slot280; the selected character still
has no `orbis_native_values` array. The two baseline quest rows remain unchanged.
Private receipts and before-fixture SQLite backups remain in the trial directory.

On the original `a16697b2…` server, native Progress showed Quests0/32 despite
that owned step. Catalog recovered the actual installed bucket hash/layout
join: native Quests start290 rather than canonical278; canonical280 must publish
as native292. The previous projection placed it within the native Artifact
range. Catalog's bounded comparison build
`3f41c75b9532d99c1c3f1b4b5e2b6266b61d265d284f31fcfd596bc4995e0eac`
changed only native reference translation. With the same DB, provider and gear,
the [ordinary Progress screenshot](roi-strike-native-quest-ui.png) now shows
Quests3/32 and **Kovik's Sin / 2 The Wretched Eye**. No parent item was needed.

The [ordinary Earth Director after northeast pan](roi-strike-native-earth-ui.png)
still omits the Plaguelands activities, including Wretched Eye, while the King
of the Mountain Felwinter icon is visible. Thus the bucket correction closes
the Quest UI boundary but does not yet close native Director visibility. The
activity426 access-expression source independently checks only the audited RoI
and Taken King ownership operands; the separate Director visibility predicate
remains catalog's investigation. Missing UI is not evidence for inventing
campaign history or scalars. No Wretched launch, combat or clear is claimed.

The comparison's trace is frozen privately at
`runs/roi-wretched-eye-native/trace-native-slotfix-3f`. The current isolated server
then advanced to catalog's reward-reserve follow-up build
`875fde73920dfc973fd97f711ce9ba2bda2da6d07429ed0697f0e990d825e3a2`.
Its exact pending-receipt mapping passed the integrated Wretched terminal,
Results, deferred delivery and failed-publication retry regression. The database
fixture was unchanged during both server replacements.

This UI comparison uses the separately built command-buffer-copy emulator
`9a5b1f07f2e96e0749fc095ee83ac96106692b9746b6070b0f0130722edb7b79`, with
`copy_gpu_buffers=true` only in this profile. Its fixed64MiB per-buffer arena and
unchanged AppContent baseline are documented by
[`roi-copy-buffer-capacity.json`](roi-copy-buffer-capacity.json) and
[`0003-command-buffer-copy-capacity.patch`](../../patches/shadps4/0003-command-buffer-copy-capacity.patch).
The default emulator and other trial profiles are untouched. Ordinary native
world/combat acceptance of this emulator change is still pending; successful
menus are not a GPU or gameplay pass.

### Same-day follow-up — explicit local native baseline adoption

Campaign subsequently qualified the installed fresh-profile constructor/default
program in [`roi-native-scalar-defaults.json`](roi-native-scalar-defaults.json):
its1024 signed scalar entries start at zero. The selected Hunter is a locally
created native UI character (`created_by=bap-0x01f5`), with no Bungie-import
markers; its retained donor chain is covered by the fixture provenance above.
"Imported step" describes the explicit Store quest fixture, not an online save.

After stopping only this trial's server/client and taking a SQLite backup, the
explicit `d1-roi-profile-defaults` helper used
`Store.AdoptLocalROICampaignNativeDefaults` with that retained local provenance.
The [redacted adoption receipt](roi-strike-native-baseline-adoption.json) records
helper SHA256`4ecdcb8e5c370d5ce0352cf580527cdc7e63d5b2e2a0d0f3f4f632035a903744`.
The resulting vector has1024 entries and exactly one nonzero value: owned
Wretched slot156/stage200. Main campaign slot159 remains0. Every pre-existing
profile field, the legacy vector, all other selected-character columns and the
unselected character are unchanged. All58 other database tables are identical,
including inventory, ownership, mission history, award and quest-claim tables.
This is prepared source-qualified starting state, not earned campaign progress.

The same serving875fde build already supports the complete persisted vector;
no server-binary, provider, profile, gear or quest-ownership change accompanied
this comparison. Ordinary native Director visibility is the next observation.

### Same-day follow-up — exact visibility prerequisite fixture

Catalog recovered the actual native Earth-book predicate: Wretched group
`f58ad78e`, members426/428, has a hidden state while campaign scalar selector1473
is not-1. This selector is main RoI quest slot159. Its separate owned-Kovik gate
is already removed by selector1448/slot156 at200. The earlier screenshots are
therefore actual visibility negatives, not an offscreen-node ambiguity. The
coordinator explicitly authorized a supplied fully unlocked campaign prerequisite
through ordinary Store policies, independent of the live campaign trial.

The first private helper stopped after its initial quest-item grant because
`GrantItem` alone does not initialize `QuestProgress`. Read-only inspection
confirmed zero claims and zero activity awards. That failed state was retained;
the stopped trial was restored from its preattempt SQLite backup. No earned
gameplay was discarded. Campaign's shared helper fixes this boundary by finding
the owned item before initializing each automatic objective.

The canonical `d1-roi-campaign-fixture` helper SHA256
`aff06cf287eac8f6d26743587e3d0fc5f11cb30b7551e25dfc58ef8729e6f9e9` then supplied
the thirteen declared main-quest objective/dialog claims in order. It used
`GrantItem`, `ApplyQuestProgress(set targets)`, `ClaimQuestReward` and the exact
source `ApplyQuestVendorActionRequest` tuples. These are prepared prerequisite
facts, not earned mission, brazier or NPC gameplay. The final ordinary policy
also supplied its one declared SIVA Cache Key (`3815757277`). No Peace result,
Sword award, completed game instance, activity award or activity history was
created. The owned Wretched objective remains exactly unchanged at zero.

The [complete redacted fixture manifest](roi-strike-native-selection-fixture.json)
lists each supplied step/target/dialog tuple, all changed tables and the retained
failed-attempt boundary. Native nonzero scalars are now exactly156=200 and159=-1;
all existing non-scalar profile fields remain equal. All activity tables,
`game_instances`, offers and imported quest history are unchanged. The same875fde
server, provider, emulator/profile and Light300 gear are retained for the normal
Director check. This fixture does not count as a campaign or strike clear.

The subsequent [normal Director hover](roi-strike-native-visible.png) now shows
**The Wretched Eye / Level38 Strike / Easy**, closing actual native visibility
for the ordinary member rather than the level42 variant. The remaining card
padlock reads "Requirements Not Met". A single ordinary Select identifies the
separate [PlayStation Plus multiplayer prompt](roi-strike-native-plus-requirement.png).
Circle canceled it; no Purchase action was taken. Access independently confirmed
both locally recorded public expansion offer keys, `e010000c` and `e010002e`.
Thus this observation must not be called a strike launch or expansion-license
failure.

At the coordinator's request, this trial's profile and current emulator source
were inspected read-only. `Network.shad_net_enabled` is true; no supported Plus
or subscription profile switch was found. In the exact copybuf64 source,
`sceNpCheckPlus` grants the multiplayer feature to a signed-in private shadNet
user, while `sceNpIsPlusMember` unconditionally returns false. Access owns joining
the actual guest call path to this inconsistency. No public PSN state, provider
grant, source return value or profile permission was changed by this inspection.
Native world admission, combat, clear and reward delivery remain pending.

Access's subsequent exact56578 import audit rules out the unconditional
`sceNpIsPlusMember` result as this gate: this game does not import that function.
It imports `sceNpCheckPlus` through GOT`0x1a20850`/PLT`0x12ab620`; the single
call`0x2479b8` is in wrapper`0x247950`. Its zeroed56-byte parameter has size`0x38`,
features1, the selected user ID and request ID, matching the declared SDK ABI.
The read-only source discrepancy above is therefore not a causal diagnosis.
Actual asynchronous CheckPlus result/state propagation is the next qualified
boundary; changing the unused membership getter would not establish acceptance.

The existing supported `Log.filter=Lib.NpManager:debug` setting was then enabled
only in this copied profile. The same server, emulator, provider and DB were
restarted after preserving the previous trace/console. The
[redacted observation](roi-strike-native-plus-observation.json) records user1000
SignedIn, `sceNpCheckPlus` request`0x20000002`/features1 reaching its authorized
success branch, and `sceNpPollAsync` returning0 for that request. A fresh normal
Director Select in that same process still raises the Plus upgrade dialog;
Circle cancels it. This rules out an unset supported profile switch and the
initial completed-request reuse hypothesis for this observation. It does not
yet explain how the guest consumes or propagates the authorization result.
No SDK return, guest memory, subscription, license, provider grant or gameplay
state was edited. The temporary debug filter remains scoped to this trial.

Access then performed the coordinator-authorized bounded read-only live probe
with exact code fingerprints. The guest image load base is`0x400000`; the older
player helper's hardcoded instruction addresses already include this base.
The CheckPlus task is complete3, error0, processed, and authorized. Platform-user
row0 has both feature bits14/15 and online state set. The game's current primary
platform type is3 and its ID equals that same row; only equality was emitted,
never the ID. No attach, writes or controller action accompanied the probe.
This closes both SDK-result propagation and current-primary identity matching.
The still-reproduced Plus upsell therefore requires the later menu/account
predicate to be traced; neither a new grant nor an SDK permission edit is
supported by the observed state.

The repeatable observed [native menu prefix](roi-strike-native-menu-prefix.json)
retains phase/viewport guards and bounded keyboard-mapped controller actions
from title through the ordinary Wretched tooltip. It deliberately stops before
Purchase or activity Launch. There is still no qualified in-world traversal
route; authored spawn candidates remain the separate static preflight above.

### Same-day follow-up — separate reason table and actual platform labels

The bounded complementary error-table pass recovered all21 StringID stores from
initializer`0057b3a0` and pointer table`0193f4c0`. Catalog corrected the original
scope: dispatcher`0057b160` describes joining another fireteam, not the actual
Wretched Director Select. Its special bit15/global`026bc338`/StringID`c2b94b72`
is the tutorial-before-joining message in two independent installed English
banks. The [reason artifact](roi-strike-fireteam-reasons.json) preserves that
negative, ten resolved labels, eleven still-numeric IDs, complete bounded
disassembly and source hashes. No live probe or patch was based on the wrong
path.

Catalog next identified actual strike activity-type conditional requirements in
`80a5ff95`, type4 row`0x310`, conditional rows`0x3288/0x32a0`. The separate scoped
[localization proof](roi-strike-platform-requirement-labels.json) resolves their
content references `{1,226685d7}` and `{1,9dd8eaa7}` through native investment
container`80a58408`/English`80a5e25b`: **PlayStation Plus Required** and **Xbox Live
Gold Required**. These are localized string references rather than guessed
requirement-object tags. Catalog owns the actual consumer and noncommercial
platform-flag projection; this lookup supplies no flags, grants or progress.

### Same-day follow-up — cooperative account requirement isolated

Catalog closed the actual ordinary426 requirement `99ca0b68` in `80a5ffb0`:
paid-tier flag834, or PS platform833 while new-platform830 is absent. Flag834
is public definition `af32cee7`, native account slot12, corresponding to the
same public legacy slot15. This trial's current authenticated account has the
two approved expansion offers but no paid-tier projection. The legacy paid-tier
row belongs to the separate seed account; it was not copied or aliased.

The independent local static read agrees with catalog's native producer:
function `0059f520` obtains the controller/platform identity through `00244ee0`
at `0059f943`, calls the already-proven bit15 permission consumer `002457f0` at
`0059f94b`, tests the result at `0059f95a`, and appends key `e0000002` at
`0059f96c`. This is the downstream paid-tier ownership signal from the SDK
permission already observed true. It is separate from the expansion keys.

The coordinator authorized a scoped private-provider feature attestation and
session projection fix. Access owns the bearer/title/service-verified provider
response; catalog owns expiry/revocation and native account publication. The
Wretched trial remains unchanged pending their checked build. Its next boundary
is a same-DB natural Director selection comparison, without copying another
account's offers or adding quest/history state. The separate prepared Skeleton
Key helper has not run. Native world admission, combat and completion remain
unverified.

### Same-day follow-up — actual ordinary selection and prepared hoard key

The strict `875fde` plus private-feature server `a34b01ae` and provider
`052670dd` passed the [unchanged-DB native comparison](roi-strike-native-private-feature-ab.json).
Catalog independently decoded native account slot12 raw3/value2 at frame15.
The same Hunter40/Light300 now sees ordinary Wretched38/Easy without the red
requirement bar; normal Select opens its destination and the green
[Launch button](roi-strike-native-launch-ready.png), without the Plus dialog.
Commercial DB keys remain exactly `e010000c` and `e010002e`. No SDK edit, copied
account offers or new quest/inventory fixture accompanied that comparison.

The first provider restart left the running localcatalog in its old network
namespace, producing a manifest/Nightingale failure before signin. Restarting
this trial's localcatalog after its provider resolved that startup issue. The
qualified order is provider, localcatalog, server, client; all four network
namespace identities were then checked equal. The original server/container,
provider/config and DB backups remain private for rollback.

After this selection boundary, the coordinator-authorized fully unlocked trial
received [one prepared Skeleton Key](roi-strike-native-hoard-key-fixture.json)
through `Store.GrantItem`, with the client/server stopped and a prior backup.
Only the five inventory/runtime tables listed in that receipt changed; all
quest, activity and offer tables remained identical. This is supplied test
inventory, not earned key acquisition. During that already-planned restart,
catalog's `5a76066b` successor was adopted: its sole delta preserves the current
verified slot12 feature in full normal account publications. The positive
`a34b01ae` comparison remains separately frozen. Native launch, combat, clear,
key spending, hoard reward and Results remain the next acceptance boundaries.

### Same-day follow-up — ordinary matchmaking lookup repaired

Actual Launch reached native `setup:matchmaking` and searched at1/3 indefinitely.
The [public-only negative trace](roi-strike-native-matchmaking-negative.json)
preserves the exact ordinary descriptor, activity branch field4=0 and public
activity hash in field5. PeerSetup carries the empty-name selection in field11;
reservation requests carry the real Wretched selection. All47 reservation
responses contain zero peers/status400, and the selection response advertises
the generic30-second policy. Circle canceled normally back to orbit; no world
loaded, no key was used and no strike progress was credited.

The coordinator assigned the shared fix: matchmaking now qualifies against the
client build and the installed ordinary426 registration, with the legacy wrapper
retaining its PS3 behavior. Native harder/quest/Nightfall/unknown rows do not
inherit this admission. The actual Session Director response uses the same
build-aware policy. Only the searching owner's genuinely published peer is
returned; unpublished, public-bubble and wrong-activity polls do not fabricate
teammates or reuse that reservation.

[Firsthand retail D1 reports](https://www.reddit.com/r/destinylegacy/comments/1tyhjlx/solo_strikes/)
describe an unfilled ordinary strike search eventually starting alone, commonly
after about one or two minutes. The existing shared60-second strike policy is
retained as a reconstruction, not a newly recovered56578 server timeout. The
[historical matchmaking UI specification](https://gamescrye.com/wp-content/uploads/2023/02/Destiny-GDD.pdf)
also describes activity-dependent timeout outcomes; it does not establish the
installed build's numeric response fields.

The [bounded build manifest](roi-strike-native-matchmaking-build.json) records
server`6c58db86`, copied from exact`5a76066b` plus eight expected source/fixture
files. The two Session changes are confined to strike admission lookup and the
selection-response builder; unrelated current character-creation changes were
excluded. Two existing owned Siege error prefixes were lowercased for the pinned
checker. Focused BAP/game tests pass1.479s/0.287s, matchmaking/Director race tests
pass five runs in11.853s, and pinned staticcheck`v0.8.1 ./...` passes. The isolated
server/client have restarted with the same DB, key, equipment, provider and
emulator for the normal launch rerun. World entry remains unverified here.

The rerun published the actual60-second policy but still returned no candidate.
Its [native producer shape](roi-strike-native-director-envelope.json) exposed the
next distinct boundary: PeerSetup field`8.2.2.1` contains78 bytes, while the
shared parser required60. The original outer fixture used the old payload size;
it has now been corrected to the actual native length, including a distinct
synthetic test tail. The server retains the typed60-byte peer for existing
ownership validation and the exact18 opaque client bytes for native reservation
publication. It does not construct those bytes or another player. The default
PS3 parser and reservation remain60 bytes.

The [second bounded cohort](roi-strike-native-envelope-build.json), server
`5c51838c`, adds seven expected source/test changes to exact`6c58db86`; its sole
additional Session change selects the build-aware request parser. Focused wire,
BAP and game tests pass0.010s/1.458s/0.294s, five race runs pass1.067s/11.242s,
and pinned staticcheck`v0.8.1 ./...` passes. Native missing/mismatched descriptors
fail closed, the complete test tail round-trips, and PS3 bytes exclude it.
The client/server restarted against the same DB/key/provider/emulator. The
producer length is observed; native receiver acceptance remains for the next
rerun, rather than being inferred from this codec test.

### 2026-12-01 native reservation accepted; assignment acknowledgment

The `5c51838c` rerun accepted nine native reservations/status300. Each contains
the exact78-byte descriptor and name from the owner's earlier PeerSetup110;
the [comparison](roi-strike-native-envelope-accepted.json) retains only lengths,
equality booleans and chronological frame references. After the ordinary search
window the client naturally reached host setup, world transition, physics join
and `activity:in_world`. This was not playable admission: the screen stayed
black, no owned body was found, and the mission remained `loading`. The normal
inactivity watchdog later returned it to orbit. No objectives, kills, awards,
Results or key consumption occurred.

Catalog's [actual startup guard](roi-wretched-native-startup-guard.json) confirms
Current24 on210, nativeReady on216 and a successfully written F16Ready plus
F12Ready on217. The latter still forced native word−1, while the actual C06
reports0. The [stock consumer](roi-wretched-native-assignment-consumer.json)
now independently joins the native authority/sense schema handles to409710 and
4098e0. The getter sign-extends player+738 into sensed runtime+2c8, compares it
with authority+250, then requires77b920 before writing Started. Player
initialization sets−1, and a later native configuration writes source+90 to the
same slot. No spawn hash change is supported by this evidence.

The bounded fix preserves the decoded native word behind exact token/body and
original-record binding. Only an owned, fresh, current-map Ready observation
under the committed load epoch can replace the admission-local value. A new
admission clears it. Replies freeze a character-keyed snapshot, so future
observations cannot change an earlier queued publication or failed-write retry.
Before any observation the previous−1 baseline remains. This does not set
Started; the script still waits for a separate genuine native report.

The candidate `roi-strike/player-assignment-src` is an exact `5c51838c` copy
with14 bounded source/test/fixture changes. The sanitized realReady fixture
omits its original envelope/token and confirms zero sensed character key and
empty object tokens. ActualReady/outer startup/frozen failed-write retry tests
pass0.689s; native and legacy destination/player/Director/matchmaking regression
passes3.441s; five race runs pass11.238s; pinned staticcheck`v0.8.1 ./...` passes.
The first broader run lacked two existing capture fixtures; read-only links to
their exact shared copies resolved that setup failure before the passing run.
Own client/server are stopped with the trace and SQLite backup preserved.
Native body acceptance of this fix remains pending the combined build/rerun.

The [combined28a21 build](roi-wretched-assignment-weapons-build.json) adds the
independently qualified native weapon-stat projection. Focused, race, lock-order
and pinned static checks passed before its binary-only rollout. The same
fixture then produced [actual native opening play](roi-strike-native-opening-play.json):
Ready199 word0, S09200 authority0, Started229 word0 and S09230 Playing3. The
world rendered, a guarded live player body stood at the authored opening floor,
and ordinary controller movement reached the bridge. No spawn/cache/fixture
change or memory hop was used.

Bridge enemies physically appeared and returned fire. The normal primary
produced [1042 damage](roi-strike-native-primary-damage.png) and a
[3126 precision hit](roi-strike-native-primary-critical.png); reload consumed
real reserve ammunition. Genuine enemy fire killed the player, and the offered
Square Respawn produced a fresh body at60.3368/461.5256/0.7237 without leaving
the strike. Two bounded, separately guarded player-maximum vitality trials
(50x for120s and300s) each restored the original65/65/85/85 values. The second
derived the new respawn identity. This is disclosed assistance, not a proven
invincibility flag; no current-health, enemy, mission or completion writes were
made. A naturally available Golden Gun was cast, with no refill or super kill
claimed.

Two actual native bridge cohorts cleared, but player kill statistics stayed0.
Catalog's read-only comparison recovered why: real C12 frames1202/1712/1972
contain known combat kills together with native-only companions2920/1864/3336/970.
This older frozen translator rejects the entire compound. The already qualified
reversible native union maps all companions and decodes the unchanged payload
as a kill. No old report was replayed. Own client/server are stopped; complete
trace and SQLite backups preserve this partial attempt, while provider/catalog
retain their namespace. Awards remain0 and the prepared key remains1. The next
normal Director selection will create a fresh mission instance on the same DB
after the bounded union overlay, allowing its complete statistics to be observed
from the beginning. Bunker travel, node destruction, later fights, terminal,
Hoard, Results and return rewards remain unverified in native play.


## 2026-12-02 UTC — native Bunker node and earned outside gate

The exact earned Bunker continuation reached normal native gameplay. Ordinary primary shots showed918 damage; node A exploded and its source-bound F4 changed from live sequence1 to absent sequence2 in generation1. A mission-local observer initially lost its live witness because it decoded already-normalized F12 as native a second time. The actual outer regression failed before the fix and passed afterward. Binary ed77c2b9 then showed native HUD1/3 and retained one node retirement while generic boundDead remainedfalse. See [normalization evidence](roi-wretched-node-normalization.json).

Five actual outside guards were subsequently killed with ordinary equipped weapons, taking retained kills3→8; the two required F1 populations consumed2/2 and3/3. The outer door opened and the player crossed it normally. Nodes B/C were enabled and returned live generation1 receipts. No enemy health, sensor, completion counter, quest or reward was written by assistance. Bounded owned-player maximum-vitality scaling was disclosed and restored; a naturally charged Golden Gun was cast but no Golden kill was credited.

The interior live view was largely black despite ongoing physics and attacks. The death camera showed gray environment detail. Normal respawn retained node A and outside combat, but unchanged B/C F4 values did not produce new-life positive reports. The source-qualified player.respawned policy now rearms only active uncredited nodes through the existing managed-object Restart, requiring a new generation and fresh live/removal observations. Static actual-writer tests cover stale/first-zero rejection, earned/untouched nodes, failed whole-write retry and duplicates. The next private continuation pins the actually earned revision859,8kills/4deaths, nodeA and outside clears. See [respawn source/build boundary](roi-wretched-node-respawn.json); native successor acceptance remains pending.

### 2026-12-02 UTC: ordinary respawn node reallocation

The 8dd3516c native successor retained the actual earned A node and all outside squad clears. A real Vandal Wire Rifle death and ordinary held-Square respawn produced new live B/C reports at generation2/sequence3. Subsequent genuine deaths/respawns produced generations3,4,5, without crediting either node from retirement during restart. The final preserved living cutoff is revision1223, kills8/deaths8, Atrue, outerOpen, four earned squad clears, pending0 and no completion. The compact wire rows and hashes are in `roi-wretched-node-respawn.json`; the private exact SQLite backup passed quick_check.

Interior traversal remained limited by nearly black geometry and enemies. Ordinary brightness4→7 did not recover it; an ordinary emote was also dark, while the death camera showed more gray detail. The separate renderer audit measured predominantly exact-black pixels, so no first-person-only cause is claimed. An actual pad witness confirmed full rightward left-stick input and neutral right stick; no keyboard remapping change was justified. Maximum-vitality helpers stopped when native stats changed and verified restoration; none remained active at teardown. Only the owned Wretched client/server stopped, both exit0. The exact earned source is retained for an isolated renderer comparison, with the original renderer independently bootable.

### 2026-12-02 UTC: renderer comparison and player maximum inputs

The isolated volume-copy bounds renderer did not establish recovery of the dark bunker. The exact cold pose matched, but the interior pair differed in position/view and remained dark. Original renderer, server, profile and earned source remain independently preserved. See `roi-wretched-renderer-ab.json`; this is not a general renderer deployment.

The exact revision1335 continuation retained8kills/10deaths, nodeA and four outside clears under server366ad75e. A five-field player-only maximum comparison passed five offline guards and independent native readings65/85/85/1→6500/8500/8500/100. At15.35seconds native code reset four stat-backed inputs; the helper stopped and verified same-life restoration of the fifth too. The experiment wrote no current/secondary fractions, flags, targets or mission state. Separate12- and20-second combat scaling journals also verified restoration. These results qualify maxima, not invulnerability or survival. See `roi-wretched-player-maximums.json`.

Normal respawn continued to rearm B/C without credit. One actual interior Dreg was killed with ordinary Golden Gun inputs, increasing retained kills8→9; later genuine deaths brought the total to13. A bounded read-only source/pose observer guided ordinary look inputs. The positive attack combined a+4° visual reticle bracket with longer cast/trigger timing, so the camera-forward/reticle relation remains unqualified. One earlier refill request skipped because native recharge was already ready; two later qualified one-charge refills were journaled. The actual earned9/13 state was backed up without restoring the DB. B/C remain uncredited, and no strike clear or reward is claimed.
