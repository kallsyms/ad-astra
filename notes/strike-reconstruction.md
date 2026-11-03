# Installed strike reconstruction (PS3 1.24)

See [rollout status](strike-rollout-status.md) for current implementation,
worker ownership and ordinary Director acceptance limits.

The installed Activity-node table contains **14 strike names, 18 authored
scenarios and 70 activity aliases**. The inventory is package bounded: the
public Bungie manifest used for names is newer than the PS3 client and also
contains Rise of Iron activities that are not installed here. Do not register
those newer hashes merely because their names match.

The durable [activity matrix](../captures/ps3/analysis/20261008-strike-inventory/activity-matrix.json)
records every installed alias, its node index/offset, authored identifier,
scenario root, category, completion flag and direct requirement IDs/source
slots. The source Activity-node tag is `80a60d9f`/`80801915`, SHA256
`9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48`.
Use [Director unlock reconstruction](director-unlock-tables.md) for the
separate visibility expressions, account offers and scalar predicates.

## Content and alias matrix

A node index is the runtime Activity index. It is not a scenario phase,
checkpoint selector, insertion index or package-local root ordinal.

| Strike | Direct node(s) | Authored identifier | Scenario tag | Destination |
| --- | --- | --- | --- | --- |
| The Devils' Lair | 299 | `cosmo_portal_1` | `80cb80a8` | Cosmodrome |
| The Will of Crota | 300 | `cosmo_portal_2` | `80cb8120` | Cosmodrome |
| Fallen S.A.B.E.R. | 285–287 | `strike_reliquary` | `80cb8512` | Cosmodrome |
| The Summoning Pits | 304 | `moon_portal_2` | `80d4c07f` | Moon |
| The Shadow Thief | 305 | `strike_vampire` | `80d4c0bc` | Moon |
| Blighted Chalice | 335–336 | `strike_kingpin` | `80d54fdb` | Moon |
| The Nexus | 306 | `venus_portal_1` | `80fe00bf` | Venus |
| Winter's Run | 307 | `venus_portal_2` | `80fe00e1` | Venus |
| Winter's Run (Taken revision) | playlist children only | `venus_portal_2_redux` | `80fe61a0` | Venus |
| Echo Chamber | 294 | `strike_tracker` | `80fe014b` | Venus |
| Dust Palace | 301 | `mars_portal_1` | `80d000cb` | Mars |
| Dust Palace (TTK revision) | playlist children only | `mars_portal_1_com01` | `80d0020a` | Mars |
| Cerberus Vae III | 302 | `mars_portal_2` | `80d000f1` | Mars |
| Cerberus Vae III (TTK revision) | playlist children only | `mars_portal_2_com01` | `80d00228` | Mars |
| The Undying Mind | 303 | `mars_portal_3` | `80d0013b` | Mars |
| The Undying Mind (TTK revision) | 297 | `mars_portal_3_com01` | `80d00248` | Mars |
| The Sunless Cell | 288–290 | `strike_pandora` | `81270086` | Dreadnaught |
| Shield Brothers | 291–293 | `strike_overlord` | `8127009f` | Dreadnaught |

There are 22 direct Strike-category nodes (`f502dd07`), 30 playlist children
(`ac34f818`) and 18 Nightfall nodes (`224e8c03`). Some
special level-42 direct nodes are quest variants, not ordinary higher-level
versions. Preserve their modifiers and quest conditions separately when
implemented. Do not silently alias different authored scenarios or invent a
Director node for a playlist-only revision.

Undying Mind node303 is the ordinary Director launch. Node297 is the separate
Hunger Pangs quest: its exact manifest hash describes claiming the Essence of
the Feast, disables matchmaking and lists Heroic. Contemporary player accounts
identify the extra Morgath kill requirement. Preserve that distinction despite
both nodes sharing the Strike category. The corroborating manifest extracts and
references are in
`captures/ps3/analysis/20261008-strike-inventory/director-variant-descriptions.json`.

The Mars TTK scenarios change registry identities and controller indices and add
substantial Taken encounters. Dust Palace and Undying Mind preserve their
original controller names in the corresponding registries; Cerberus additionally
renames its global phase paths with `_com01`. Shared mission logic can resolve
explicit names against a variant's catalog; it cannot reuse the original
numeric bindings or infer activation from candidate presence. The scoped
registry mappings, source hashes and added gate/boss controllers are in
`captures/ps3/analysis/20261008-strike-inventory/mars-remix-structure.json`.

Shared ambient scenarios already identified by the existing exporters are
Cosmodrome `80cca6a0`, Moon `80d5e13d`, Venus `80ff42f4`, Mars `80d12225`,
and Dreadnaught `8127e282` (`hiveship`). The latter has 19 states, primary
checksum `ea0883e0` and world checksum `3608a83b`, matching both Dreadnaught
strike scenarios. Its normalized catalogs retain all resolved state, placement
and resource-group bindings; candidate squads are not activation policy.
Primary strike catalogs still retain their authored resource-group membership;
public-area ownership must not be inferred from a display name.

Dreadnaught's `invisible_highlight1_ghostlink` introduces family63. Native
sense schema `8080315e` has three mandatory fields: bool, float32, biased int32;
authority `808030cc` has biased int32 and bool. The shared structural codec
includes these descriptors, while startup requests the native constructor.
Their gameplay meanings remain unassigned; no guessed completion or interaction
policy consumes them. Source descriptors and package-integrity evidence are in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/`.

Current implementation details and remaining native validation are documented
in [Earth strikes](earth-strikes.md), [Summoning Pits](summoning-pits.md), and
[Venus strikes](venus-strikes.md).

## Admission metadata

The October 8 rollout validates one ordinary Director launch per strike in
RPCS3. Heroic, Nightfall, quest and playlist aliases still require implemented
admission and appropriate mission differences, but do not require separate
gameplay trials. Check their exact authored scenario, modifier and completion
policies statically and with behavior tests. A passing ordinary launch does not
constitute a native validation of the other modes.

The October 27 field audit independently observed ordinary selectable
**Vanguard Legacy** and **Vanguard Nightfall** cards and their original client
Director selections. The Legacy parent is hash `a80c8b92` / category `ac34f818`;
the Nightfall parent is hash `6841edf8` / category `224e8c03`. Both green Launch
actions reached `Session.handleDirector`, whose concrete mission-profile guard
rejected them before matchmaking or child/world admission; the native client
then showed Weasel, with no matching-context C2B. Registered child aliases do
not establish working native parent selection/resolution. These are scoped
category/card observations, not successful playlist or Nightfall launches,
modifier behavior, completion or reward validation. Original packet/image
hashes and the independent reviews are in
[the Playlist receipt](../progress_logs/2026-10-26-visual-semantics/environment/director-playlist-root-independent-review002.json)
and [the Nightfall receipt](../progress_logs/2026-10-26-visual-semantics/environment/director-nightfall-root-independent-review003.json).

The Activity-node identifier is the relative string at node+`2c`. The word at
node+`5c` is `b9d966e7` in every direct Strike node, matching the previously
Lair-specific player-event field48. The same descriptor location holds the
known story/social/cinematic/patrol category hashes in independent nodes. This
supports supplying the event value from typed activity metadata instead of a
Lair-only branch. It does not establish a human-readable native name for every
category value or prove every category uses the same field44 ordering.

The matrix calls node+`48` the **descriptor rank requirement** and node+`4c`
the **descriptor scalar requirement**. They must not be exposed as literal
character level/Light: special variants can have values such as 52/300 while
the public manifest displays level42. Their native scale needs consumer
verification before converting them to user-facing level checks.

## Checkpoint scope

Every one of the 70 installed strike nodes has a zero relative checkpoint
reference at node+28. Native Director consumers 00c3d614 and 00c3d6fc only traverse
the saved checkpoint array when that reference is nonzero; otherwise they return
no checkpoint and ordinal -1. A fresh Director launch therefore starts a new
strike run. Do not add raid-style character checkpoint persistence to compensate
for a stopped validation trial. In-run wipe recovery, returning to a loaded area,
and reconnecting an existing activity are separate lifecycles and must still work.

The exact node offsets and source hash are preserved in
`captures/ps3/analysis/20261008-strike-inventory/director-checkpoint-absence.json`.
This also agrees with [contemporary player reports](https://www.bungie.net/en/Forums/Post/180498403?page=0&sort=0).

## Retail behavior contracts

These are implementation targets from guides, not recovered server scripts.
Resolve each gate to scoped package resources using
[static encounter reconstruction](static-encounter-reconstruction.md) and
[native semantics](encounter-native-semantics.md). Keep ordinary enemy AI,
shields, damage responses and local event chains native. The server supplies
population, progression, checkpoint/reset, delivery and reward policy.

| Strike | Required progression and terminal condition | Reference |
| --- | --- | --- |
| Lair | Refinery Ghost defense, Walker, Sepiks guards/boss; ordinary boss death. Teleport scheduling remains an explicit implementation gap in the older mission. | [Existing native contracts](encounter-native-semantics.md) |
| Summoning Pits | Ghost opens the locked route after three Hive waves; release/kill Phogoth, with arena adds and anti-doorway Shrieker. The chained and released states must be distinct. | [Contemporary walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-02-the-moon-26/strike-02-the-summoning-pits/) |
| Nexus | Clear the approach encounters and arena Minotaurs before Sekrion; native rotating shield and reinforcement waves; Sekrion death completes. Do not use the later reprised Aegis mechanic. | [Contemporary walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-03-venus-26/strike-04-the-nexus/) |
| Winter's Run | Fight through the lair, clear the prison arena, release the Archon Priest and kill him with reinforcements. The Taken revision has separate authored content. | [Contemporary walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-03-venus-26/strike-03-winter-s-run/) |
| Dust Palace | Ascend through defended hacking gates; all three elemental Psion Flayers must die. One Flayer death cannot finish the strike; ordinary elemental shields remain native. | [Bungie walkthrough](https://blog.playstation.com/2014/09/04/destiny-dust-palace-video-walkthrough/), [boss mechanics](https://www.destinygamewiki.com/wiki/Dust_Palace) |
| Cerberus Vae III | Console/garage approach, bodyguards, Goliath tank, land-tank entrance and Valus Ta'aurc. Boss travel between arena ends must not be confused with death. | [Contemporary walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-04-mars-26/strike-05-cerberus-vae-iii/) |
| Will of Crota | Fallen defense, Skywatch traversal, Ghost door, Omnigul pursuit then final chamber. Early Omnigul appearances/retreats must not complete the strike. | [Contemporary walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/strike-01-the-will-of-crota/) |
| Undying Mind | Black Garden route and gated waves, then ordinary damage to the Hydra through its native shielding; adds at health progression. Original and TTK resource versions remain separate. | [Boss mechanics](https://www.destinygamewiki.com/wiki/The_Undying_Mind) |
| Shadow Thief | Pursue Taniks through repeated appearances, board his Ketch, defeat the Walker, then kill final Taniks. Earlier retreat/removal is not terminal death. Exclude later SIVA-node mechanics. | [May2015 guide](https://www.tentonhammer.com/guides/shadow-thief-strike-guide-and-tips-destiny) |
| S.A.B.E.R. | Defend Warsat, breach bunker, disable defenses/power using the carried charge, then kill S.A.B.E.R.-2 with native changing damage/attack phases. A lost charge needs recovery. | [September2015 guide](https://primagames.com/games/destiny/walkthrough/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2) |
| Sunless Cell | Disable both batteries and associated guards, clear successive waves, pass the Shrieker corridor, descend and kill Alak-Hul. Roster admission must allow solo play and recover a late/dead teammate. | [Walkthrough](https://www.destinypedia.com/The_Sunless_Cell/Walkthrough) |
| Shield Brothers | Goliath, arena adds, individual brother phases/retreats, then both together; finish only after both real deaths. Guide percentages disagree: use native response chains to choose thresholds. | [September2015 guide](https://primagames.com/news/destiny-taken-king-shield-brothers-strike-destroy-goliath-kill-bond-brothers) |
| Echo Chamber | Carry charges through barriers and the rotating boss arena, create damage windows and kill the Restorative Mind. Dropped or lost charges and late players need recovery paths. | [September2015 guide](https://www.millenium.org/guide/208163.html?page=2) |
| Blighted Chalice | Escape the Pits through Taken gates, reach Malok, preserve his changing Arc/Solar/Void attack phases, then accept real death. | [April2016 native playthrough](https://www.youtube.com/watch?v=gRMuv8Ikcfw), [phase account](https://www.bungie.net/be/Forums/Post/207245690?page=0&sort=0) |

Several current wiki pages have been overwritten with Rise of Iron rewards,
Skeleton Key chests or reprised bosses. Those sections are not valid PS3 TTK
policy. A matching title is not sufficient version evidence.

Dust Palace's earlier security-door restriction limit has primary footage:
first-office postclear retains the skull, second-atrium travel visibly clears
it, and Overwatch entry restores it. This supports the current distinct
clear-approach/travel policy. Exact original producer timing and Taken parity
remain unproved; see the [current boundary addendum](../progress_logs/2026-10-17-darkness-implementation/strikes/retail-boundary-current-addendum.md).

Every mandatory gate needs a reachable native observation, ownership/generation
validation, a durable transition, publication and a reset/re-entry route. Test
solo and partial rosters, duplicate reports, kills before delayed callbacks,
fast multiple health crossings, wiping while doors/transport are moving and
late scene arrival. Generic "enable everything" or "all squads empty means
complete" rules cannot satisfy these contracts.

## Sparse native squad identity after respawn

The [Founts native fixture](../captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-sparse-generation-native.json)
retains the exact C06 bodies for `62f33e56:1:22`: generation 2 was received
at sequence 1, while sequence 1222 reported consumed quota `[1,1]` after a
real Wizard attack and omitted generation. Ordinary respawn correctly clears
transient script observations, so the later sparse delta cannot by itself
prove the cohort identity. The first generation report followed Current 0 by
0.435 seconds; initial scene-admission timing remains unproved.

The server now retains only genuinely received native generation evidence for
the exact sensor and unchanged published squad authority. After current scene
admission, it can enrich a newly committed C06 delta with that identity. It
never fills generation from authority alone or replays retained population or
quota fields. Changed authority invalidates the evidence; failed prepared
commands leave the live cache unchanged. Repeated sensor records keep their
native sequence order, including a quota delta followed by an omitted field.
The focused raw-body and behavior regressions pass; native recovery with this
implementation is still pending.

## Scene identity versus insertion references

Selected-account `Current.Index` selects the authored map/state slice
(`map*8+state`). `Current.Hash` is a spawn-group reference; it is not the scenario
state hash. Native Pits travel from16 to96 carries767553f6, the Gatehouse player
spawn group recovered independently from destination placements. Its following
player report has ContentOrdinal12 and Ready/Started set. Initial Nexus120 uses
the default811c9dc5 instead. The shared adapter admits a resolved committed slice
with matching player readiness, completed scene publication/ownership and any
required readmission load completion. It must not compare the spawn hash with a
scene-state hash or allow only captured spawn groups. The independent crossing
fixture is `captures/rpcs3/analysis/20261008-strike-trials/pits-gatehouse-crossing.jsonl`.

## Authored activity variable initializers

Every installed strike node's `+44` reference selects either `80a585aa` or
`80a585cf` (both class `8080182e`). This is an exact node property, not a
category heuristic: Hunger Pangs and many playlist nodes select `80a585cf`.
The generated installed catalog now preserves this selection. At admission,
`activityGlobalDefinition` replaces generic mission defaults with the selected
strike initializer while retaining unrelated mission variables.

`80a585aa` sets `first_play=true`, the two authored objective arrays and
`minimum_seconds_to_respawn_darkness=30`. `80a585cf` sets `first_play=false`
and the same respawn value, with no objective arrays. The first initializer
already matched the independently captured Devils' Lair global state; using
`missionObjectiveVariables()` alone for the newer strikes was incorrect.

The node also contains a `+3c` array of 20-byte `808019a4` records. Its `+8`
field references additional `8080182e` variable lists; all four other words
are zero in the installed strike records. The matrix preserves those words
without assigning an unproven meaning. The normalized declarations and exact
resource hashes are in
`captures/ps3/analysis/20261008-strike-inventory/activity-variable-initializers.json`.
Package blocks were verified against the current manifest before extraction.

The server applies these additional authored overlays. They include
integer/boolean quest switches, `time_trial_gold_seconds=1080`, difficulty
scalars and specialized activity-tier/AI-aggression initializers. Native
converter `002139dc` copies initializer byte+4 into a runtime signed-byte enum:
`808041be` becomes `8080443f`, while `80804726` becomes `80804616`. Both
wire descriptors use two bits with bias1. Integer initializers become signed
32-bit `80800007`, with wire bias `80000000`. The other specialized byte and
halfword are not part of that runtime value. Director reader `00c35ce8` uses
byte+5 separately; its precise user-facing meaning remains unnamed.

Native `00e49ab8` establishes keyed replacement in place and appending new
keys, in resource order. Installed strike overlays have no predicates; the
generator rejects nonzero conditional records. Unknown variable names remain
numeric keys with typed values, and QuickTag FNV1 preimages are corroboration,
not native debug symbols. Conversion and Director-inspection evidence is in
`captures/ps3/analysis/20261008-strike-inventory/initializer-conversion.json`.
This implements fixed authored modifiers, not a rotating Nightfall skull or
weekly reward schedule.

The current manifest's `80b1a06d` startup table is138834 bytes; the older
133-kilobyte local extraction is stale. Its category defaults are not themselves
per-activity overrides and should not be copied wholesale into the capacity-50
wire variable map. The current Nightfall category still declares
`nightfall_enabled=false`; setting it true solely from the category name would
introduce an unsupported behavior change.

The native activity-tier reader `00c16fb8` accepts either the signed-byte enum
`8080443f` or signed integer `80800007` in the range0–2, defaulting to0 for an
absent/unsupported value. Its enum wire descriptor has two bits with bias1.
The exact descriptor and guarded live registration joins are in
`captures/ps3/analysis/20261008-strike-inventory/activity-tier-consumer.json`.
The subsequent initializer-conversion finding above joins this consumer to the
authored package value; the server now preserves that enum schema.

Nightfall policy must use the Taken King era. Bungie's
[August27,2015 update](https://www.bungie.net/7/en/News/article/13430/undefined)
explicitly removed the wipe-to-Orbit penalty, introduced a30-second death wait
and retired the weekly XP/reputation buff. This independently supports retaining
`nightfall_enabled=false` in the installed category defaults; do not restore
the Year1 wipe penalty from older strike guides. The same update distinguishes
the new Heroic playlist and account-wide weekly rewards from the removed Weekly
Heroic activity. Weekly reward scheduling remains separate from mission completion.

## Quest encounter credit

Special quest variants use named `strike.quest.credit` commands, scoped to the
exact installed activity hash. The script must earn its timing/weapon condition
from trusted combat input; quota exhaustion alone cannot award quest progress.
Dynamic named quest enemies have a separate `QuestCombatantHash` binding, so
ordinary squad depletion never becomes a fixed-actor terminal event.

The DB requires the exact persisted outbox command and atomically records both
objective changes and its receipt. An empty decision is durable too. Retries
therefore cannot credit a later-acquired quest or roll back newer counters.
Mutation uses the existing owned quest/objective validation and reward policy;
these strike bindings themselves infer no reward or XP. Multi-objective
partial updates still require a known persisted baseline.

The compact manifest joins are in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/quest-variant-bindings.json`.
The [sword step's wording](https://www.ishtar-collective.net/items/sealing-the-blade-3)
requires the matching Warden followed by Alak-Hul within30seconds. The
[Chaperone guide](https://www.bungie.net/en/Forums/Post/159550286?page=0&path=1)
requires shotgun final blows on both brothers. Native combat serialization now
joins the compact attack-category set to dictionary index80, whose verified
FNV preimage is `shotgun`. The common adapter exposes that classification only
for an owned terminal kill. The producer, dictionary and independent wire
fixtures are recorded in
`captures/ps3/analysis/20261008-strike-inventory/combat-attack-tags.json`.
This static classification proof is separate from a native shotgun kill or
end-to-end quest acceptance; adding persistence hooks is not itself acceptance.

The three Warden identities are joined in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/warden-identity-join.json`.
Authored squad0 selects Blood of Oryx with a cleaver (Thracu/Arc), squad1 Blood
of Oryx with a boomer (Heolstor/Void), and squad2 a Taken Knight (Adleg/Solar).
This is an inference from unique authored faction/weapon choices and guide
descriptions, not recovery of native display names or shield enums. It does
not establish exact spawn thresholds; `arc_rifle` is an internal weapon choice
and must not be interpreted as the Warden's shield element.

## Blighted Chalice implementation boundary

The generated adapter resolves the three Tomb Husk locks, finite opening waves,
Taken approach encounters, shrine entrance blight, fixed Malok actor and native
boss-phase argument. The three central miasma sectors use scoped player-volume
filters and authored status holders; destroying a corresponding blight removes
its floor/fence objects and holder targets. See the compact
[arena bindings](../captures/ps3/analysis/20261008-blighted-chalice/arena-bindings.json)
and [Malok AI value contract](../captures/ps3/analysis/20261008-strike-inventory/malok-ai-value-contract.json).
Population counts and health thresholds are explicit reconstruction policy.
Catalog resolution/serialization and behavior tests pass; the adapter is not
registered and has no native Chalice acceptance yet. Echo's separately recorded
pickup/drop proof grounds the shared carry authorization but does not establish
Tomb Husk deposit acceptance or Malok's full live attack/debuff behavior.

All eight authored miasma volume/filter/holder joins are now recorded in the
arena bindings: three central sectors plus door, reactor, reactor hall, reactor
tunnel and outer tunnel. Each holder definition80800740 binds status
entity80d57713 at definition+0x44; ho_regenerate instead binds80d57714.
The [status and passage policy](blighted-chalice-status-policy.md) implements
four current-generation destruction sources for the five passage holders.
Reactor hall and the authored shared reactor floor/fence wait for both reactor
sources; independent door and outer-tunnel clears do not unblock other sectors.
Shrine entry, retry/re-entry and reconstructed Malok refresh rearm sources;
completion clears every holder's target demand. Filter106 includes players and
excludes attached Shadow Touched using embedded identifier `d1cbdbbd`.
Focused fixture, serialization and behavior tests pass over the accepted carry
snapshot. These are explicit server policies; original authority activation,
reset and exact retail passage timing have not been recovered. The current
script's entrance blight is central `pf_initial_blight` objects26/27; corridor
entrance objects94/95 and outer-tunnel polyp53 are separate authored sources.

The partial [regeneration status contract](../captures/ps3/analysis/20261008-blighted-chalice/regeneration-status-contract.json)
preserves the native status entities and their component bindings. Regeneration
entity80d57714 links modifier80d57783 and event80d57784. Trigger0 uses native
sequential dispatch: sustained0 starts with zero initial delay, runs its authored
3.7-second duration, then completion advances to one_shots0 with zero additional
delay. Native001eeea0 initializes remaining simulation ticks;001f1c68 decrements
them and reports completion through001efd58/001efa50. The one-shot references
restoration impulse80d554ce. The impulse uses80802976
mode0, restoring body1 and shield1 without requiring the other pool to be full.
The [native chain](../captures/ps3/analysis/20261008-blighted-chalice/status-policy-native.txt)
establishes this ordering once the trigger starts and remains active, without
measuring live restoration or proving activation time, recipient policy or
repeat cadence. Filter106's implemented recipient choice is reconstructed;
modifier attribute consumers, eventual holder cleanup and live cadence remain
unresolved. No native Chalice pass is claimed.

The separate [Shadow Touched pattern contract](../captures/ps3/analysis/20261008-blighted-chalice/shadow-touched-pattern-contract.json)
now preserves the status dispatcher and slowed/regeneration-delay chain.
Native00c87d28 invokes definition+34 on activation;00c87ea4 separately invokes
12-byte80802721 rows at their authored intervals converted to native ticks.
Shadow Touched's80d57782 activates and periodically invokes80d577c7 every0.5s;
the pattern attaches slowed80d577fb only while identifierb8e3a61d is absent.
Slowed activation attaches regen-delay80d5563c. Its80d55695 countdown has3.5s
duration and initial rate0 (paused); separate1s polling sends rate5 (multiplier1)
after slowed's identifier disappears, without changing the duration. Countdown
expiry sends an identifier-addressed action for20d02ecc. These clocks remain
distinct from regeneration's3.7s sustained action. The exporter follows both
activation and periodic pattern edges; independent resource fixtures cover
presence conditions, distinct intervals, the paused countdown and a rate-only
start. The filter/holder scheduling and native player effects still need proof.
Identifier action is not uniformly direct removal: slowed's embedded+50 byte0a
suppresses that branch while+60 byte1 enables the guarded004a299c end-state
path. Regen-delay's corresponding bytes08/0 allow direct removal. Slowed's
eventual detachment time remains unproved, and effect-presence filters test
attachment rather than the end-state flag.

The [modifier identity contract](../captures/ps3/analysis/20261008-blighted-chalice/modifier-identity-contract.json)
retains the embedded 8080255d definition at each modifier's most-derived
80802698 definition +0x144. Its +0x54 identifiers are Shadow Touched d1cbdbbd
and regeneration 3f10af51. Native player-effect filtering compares that
interface identifier and tests attachment, rather than enabled/active state.
These fields are distinct from the most-derived +0x238 activation signal
(sentinel in both resources) and +0x5c flags (zero in both). The activation
consumer also enables a subordinate component; the parent-counter helper
does not establish its attribute effects. The implemented filter106 predicate
uses the proven embedded identifier, without claiming the original authority's
recipient program or native Chalice acceptance.
