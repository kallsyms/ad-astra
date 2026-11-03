# Earth strike reconstruction

The installed PS3 scenario and activity identities are listed in
[strike reconstruction](strike-reconstruction.md). New strike implementations
share a typed controller adapter, retain the existing publication/checkpoint
services, and keep progression rules in separate mission scripts. Package
candidate lists identify member types and placements; their lengths are not
enemy population counts.

Accepted current-generation cohort clears also emit the common durable
`strike.retire-cleared` effect. This zeros retained member demand without
restarting the cohort or erasing its AI route. Native consumed quota alone does
not change server demand; leaving it positive can respawn defeated enemies on
scene replacement. The adapter checks the witness against the exact bound
scene/controller and current authority generation before clearing it.

## The Will of Crota

Ordinary node300 is independently accepted through the reviewed earned chain:
actual Jovian Ghost interaction, final Omnigul terminal, Results at 78 kills and
0 deaths, once-only rewards and settled Orbit. The final continuation used a
distinct 111 RPCN profile with normal account mapping; it preserved the earned
72-kill state without copying the active 110 identity. Player assistance and
positive enemy vitality preparation were disclosed. This is assisted core
completion across earned trials, not an uninterrupted retail replay. See
[the final receipt](../captures/rpcs3/analysis/20261010-will-completion/native-completion-rewards-orbit.json)
and [independent acceptance](../captures/rpcs3/analysis/20261010-will-completion/review.json).
Earlier failed or partial trials below remain evidence of their own boundaries.

The [second offline pass](../progress_logs/2026-10-22-strike-second-pass/will-of-crota/README.md)
adds the source `63a7c9c8:F5:9` / `md_010_60` Fallen warning at the earned outdoor
objective and initial wave. Two retained recordings support this context; a
nearby outdoor-entry callback remains an alternative. Mode1 and its map9 F55
prerequisite stay native. The new trigger is once per activity and does not
repeat on retained observation or committed checkpoint retry. This is an offline
presentation improvement, not a new audible or full-gameplay acceptance.

`cosmo_portal_2` (`80cb8120`, direct node300) uses common registry `4786c0e0`,
scenario registry `7edbc161`, Terrestrial Complex registry `5485bb38` in map9,
and Jovian Complex registry `74d68dd5` in map10. Its eight authored phases are
`phase00` through `phase07`, in that order. Checksums are `4c435710` for the
primary and `e354f1ea` for the destination. The typed catalog and candidate
metadata are embedded under `v2/internal/bap/content/will-of-crota_*`.

The intended route follows the
[contemporary Dark Below walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/strike-01-the-will-of-crota/):
Forgotten Shore, indoor Fallen/Hive defense, outdoor Fallen/Baron defense,
Skywatch, Jovian Ghost door, Omnigul pursuit, and the final bridge encounter.
The Terrestrial package contains a Ghost object, but the guide does not place
a Ghost interaction at that defense. The initial implementation starts it on
owned scene arrival. Current wiki descriptions of SIVA difficulty and Skeleton
Keys describe a later reprisal and are not this PS3 version.

The required Jovian Ghost object is `pf_strike_ghost02._object`, family4 index134,
with family33 filter143 and interaction token `af65bc8d`. Both the object filter
and the player's object-token list are required; enabling an object alone does
not authorize interaction. Its placement is approximately
`[-798.761, -395.320, 61.321]`. The unused Terrestrial Ghost token is `af65bc8e`.
Coordinates identify map features, not validated teleport landing points.

`pt_hill01` and `pt_boss_fight` are separate Jovian family29 trigger controllers
(indices138 and141). Their definitions bind family58 volumes214 and213. The
final-chamber trigger after the Ghost door starts the final actor; clearing
every pursuit add is not required. Five selected doors instantiate template
`80ccb1dc`; opening them currently uses the shared object device channel2.
Subsequent target changes use retained monotonic revisions, including a
checkpoint reversal and reopening; initial controller creation is separate.
The final trial traversed the Ghost door and pursuit route; separate native
motion measurements for every selected door remain unverified.

Omnigul has **two distinct fixed-actor lifetimes**:

| Incarnation | Squad | Actor | Member name hash |
| --- | --- | --- | --- |
| Introduction | `sq_bossbattle_boss01`, index50 | `sq_bossbattle_boss01__wizard01`, index51 | `eff40391` |
| Final | `sq_finalboss`, index107 | `sq_finalboss__boss`, index108 | `5cfe4c22` |

Both resolve to entity `80cc0797` and combat identity `f0d8471a`. Each parent
squad has zero dynamic demand for the fixed member; the family2 controller
owns allocation. The introduction is retired before the final actor starts.
A combat identity hash alone cannot distinguish a delayed introduction kill
from final death.

The [native terminal-vitality proof](../captures/ps3/analysis/20261008-strike-inventory/actor-terminal-vitality.json)
establishes a stronger witness. Function `00257e88` uses real vitality getters
when controller+174 holds a bound actor. An enabled, unbound, nonretired actor
instead reports full body/shield; an unbound retired actor reports zero.
Sensed getter `002581e0` refreshes these values before exposing them. Thus
zero alone cannot establish death. The current adapter retains an earlier
bound intermediate-vitality witness for the exact generation and observation
lifetime. Its ordinary terminal path also requires the latest retained nonzero
intermediate BODY or shield, an owned compatible C12, and fresh retired zero.
The final native trial supplies that ordering; retired zero alone cannot
complete the strike. Exact captured destruction classes have separate guarded
admission and must not be generalized from a combat identity alone.

Current implementation policy is explicit: six defense subwaves, finite
population counts, and three optional final reinforcement rounds near quarter
health. These reconstruct the guide rather than recovered server script values.
The selected AI rows and member identities are authored; exact counts, timing,
intro movement and dropship delivery are not established. Initial insertion
uses Forgotten Shore map11 and the default spawn hash from the route contract,
not a decoded authoritative insertion-name mapping. Ordinary curated strike
gear is used; no unsupported XP value or named exclusive reward is invented.

Static checks cover every declared effect's named controllers and serializer,
both checkpoint snapshots, single fixed-boss ownership, Ghost authorization,
defense/door ordering, ordinary re-entry, observation replacement, old-epoch
rejection, one-shot final death, and exactly-once completion/results. These are
static checks; the final native receipt separately establishes core completion.
Third reinforcement-round squad67 was empty at the sampled instant, so full
allocation of that round remains unproved.

Ordinary node300 now has native Director admission and Forgotten Shore travel
evidence and a native indoor defense clear. An unpaused vehicle-bay stall was traced
to a public ambient squad attached to a nonexistent AI policy row, rather than
an established RPCS3 reservation deadlock. The isolated fix passed the same
ordinary crossing with the emulator unchanged: both client streams advanced
Current88→72, movement/traffic continued, and the indoor defense activated.
See [public-world AI routing](public-world-ai-routing.md). Actual close-range
attacks cleared the first eighteen Fallen and twenty Hive, with bounded player
health/super assistance and separately journaled, strictly positive body
preconditioning for seven enemies. The final indoor cohort consumed twelve
native quotas while only five additional owned kills were reported; its
[independent allocation audit](../captures/rpcs3/analysis/20261008-strike-trials/will-final-indoor-allocation-audit.json)
reconciles seven NPC terminal combat reports with five owned Hive kills and
shows that server retirement follows the native clears. The run reached
outdoor defense with 56 owned kills. Twelve ground Fallen and the lower sniper
cleared through actual controller attacks; the elevated sniper and subsequent
outdoor waves were pending at that run boundary. An upper collision candidate applied but failed
the unchanged settle guard. A subsequent native owned death brought deaths to
one; its empty attacker and applied-hit tags do not establish the cause.
Checkpoint reload then closed the primary because native C20 used Current72's
slot9 while the independent C19 used slot0. The source-separated passthrough
fix passes the checkpoint behavior suite. Owned C20 can now complete the
captured direct-purge policy without optional same-source C19, while retaining
the same-operation readiness and delivery guards. New release bits arriving
before source reacquisition receive a separately frozen purge; duplicates and
old-operation fragments after reacquisition cannot purge new allocations.
Blocked preparation preserves unsent bits, and failed prepared writes retry
the same batch and epoch. Full BAP, game and wire checks pass on the accepted
integration source plus these reviewed changes. That build had no native recovery pass.
The compact witness is
`captures/ps3/analysis/20261008-strike-trials/epyc2-will-wipe-release.json`.
Exact build and fixture-reset provenance is in
`captures/rpcs3/analysis/20261009-earth-checkpoint-build/validation.json`.
The final encounter, results and rewards were pending at this historical run
boundary; the final accepted continuation above closes them separately.
See the [partial combat witness](../captures/ps3/analysis/20261008-strike-trials/epyc2-will-terrestrial-combat.json).

The next two ordinary Will trials on binaries40358 and9a1ef3 crossed Current88
to72 with the unchanged custom emulator. Real NPC attacks caused owned deaths
on the previously validated lower floor. The first run failed when unconditional
C0e core retirement rejected the auxiliary's empty source9 C20; its subsequent
generic purges were not checkpoint completion. The second delivered the primary
checkpoint S18 and source acquisition, then rejected C15 Requested72 on the
same auxiliary socket because the departure model expected fresh C03 admission.
That socket's closure canceled the checkpoint. Neither run proves wipe recovery.
The independent sequences are `will-auxiliary-leave-drain.json` and
`will-auxiliary-reload-control.json` under
`captures/ps3/analysis/20261009-checkpoint-release/`.

Native C0e and C15 share selected-account transport+0xdf0. C0e updates its send
timestamp after success without destroying transport or account authentication;
C15 does not exclude leave-pending activity slot state7. Exact producer bodies
and raw PPC joins are in
`captures/ps3/analysis/20261009-checkpoint-release/peer-leave-control-lifetime.json`.
The current server model therefore separates peer state from authenticated
service admission. During an owned checkpoint leave, scene membership, source,
senses and controller authority are withdrawn while the exact lease survives.
The admitted manager identity, profile, reservation and replication-recipient
masks survive that scene withdrawal. Native `0091ffa4` destroys an enabled
replication view when its recipient mask becomes false; that mask is distinct
from scene simulation authority. The failed1512 wipe changed masks1/1/1 to1/1/0,
accepted C24, then observed client EOF without a server handling error. This
establishes the field defect, while a direct causal link to TCP closure remains
unproved. The independent preleave/reset stream is
`captures/ps3/analysis/20261009-checkpoint-release/will-auxiliary-recipient-reset.json`.
A fresh peer-state core invalidates old queued receipts by pointer identity.
Requested-only C15 can preload after the primary's delivered purge/acquisition;
committed owned Current plus successful source-generation publication restores
gameplay. Foreign identities, stale operations, C06/incidents before resumption,
and actual transport loss still retire their service lease. The earlier
departure-close and fresh-C03 exceptions are removed. Focused and full relevant
static checks pass, but the a14e924e native trial still ended at auxiliary EOF
after accepted C24 with the recipient masks retained. It is not a wipe pass.

The native leave state has a separate bounded transport lifetime. State 7 in
`0033aba4` uses the configured timeout at `00126bf4()+2c`, observed as 100ms.
Expiry queues event0x1f through `0092c4d4`; its registered decoder and consumer
reach `0033545c`, release the active connection, and call native `socketclose`
through `008c6c14 -> 0011a068 -> 0011ba14 -> 00bfb0d8`. Thus C15 may share the
old transport before expiry without guaranteeing that it remains open for the
entire reload. Exact event invocation in the failed trial was not sampled, so
the native permitted close path and timing match do not prove exclusive EOF
causation. The grounded chain and safe failed packet fixture are in
`captures/ps3/analysis/20261009-checkpoint-release/peer-leave-transport-expiry.json`.
The checkpoint now preserves only its live primary operation on clean
between-frame EOF after delivered auxiliary withdrawal. The old manager core,
lease and callbacks retire normally. Fresh service-select/C03 admission can
recover the exact expired Current role after delivered primary acquisition;
Requested permits preload, while committed exact Current/source publication
gates gameplay. Framing truncation, writer cancellation, changed ownership or
checkpoint serial retains normal cancellation. This is statically checked
server behavior; the later a990 recovery proof below supplies native qualification. The native fresh-slot
construction and its unresolved runtime role/bank attribution are recorded in
`captures/ps3/analysis/20261009-checkpoint-release/peer-leave-slot-recreation.json`.

The objective presentation uses family32 phase3 and the authored family44
navigation points, exported in
`captures/ps3/analysis/20261008-strike-inventory/will-of-crota-activity-points.json`.
The shared `authoredStrikeBaseline` initializes selected mission registries,
including the Initial lifetime before either separate or combined Ready/Started
input. Each strike still explicitly chooses its trigger and encounter policy.

The later ordinary a990 trial passed the targeted owned wipe/recovery,
scene epoch2→3, Extra4→0, neighboring public preload, continued traffic and
actual movement. See the [compact recovery proof](../captures/rpcs3/analysis/20261009-earth-native-recovery/proof.json).
It then cleared the elevated sniper from a visually confirmed standing north
bridge firing lane, all twelve reinforcements and the final Baron through real
controller attacks. Fourteen distinct owned terminal reports reached the earned
`reach_jovian` phase with `terrestrialComplete=true`; the durable
[outdoor proof](../captures/rpcs3/analysis/20261009-earth-native-recovery/outdoor-completion.json)
separates those native terminals from the smaller persisted kill delta, which
is under independent serial-deduplication review. The failed upper roof hop
remains a failed guard result and was not needed for the firing lane.

That partial run subsequently returned to Orbit with the native inactivity
dialog after its bounded inactivity helper had restored the original duration.
The [ended-run chronology](../captures/rpcs3/analysis/20261009-earth-native-recovery/ended-idle-chronology.json)
retains actual recent inputs, the exact restoration times, the immutable DB and
trace hashes, and clean teardown. Omnigul, Results and rewards were pending at
that boundary. The subsequent accepted continuation used the reviewed
ordinary-departure build and retained earned state, without repeating accepted
checkpoint or placement experiments.

The existing Devils' Lair native acceptance remains reusable: October3 AC
validated the generated full strike through actual combat, results, rewards
and Continue to populated Orbit; AD separately validated isolated solo
Refinery recovery. See [the current runtime evidence](devils-lair-runtime.md).
These unchanged paths are distinct from remaining retail Sepiks teleport,
retreat, dropship/sweeper/Shank and anti-cheese activation policies. A named
teleport destination area does not establish an implemented teleport action.

## Fallen S.A.B.E.R.

Ordinary node285 is independently accepted through actual Warsat and Scan,
bunker defense, coolant destruction, charge pickup/deposit, arena admission,
two intro Servitor kills, boss terminal, Results, once-only rewards and settled
Orbit. Final carry-to-Orbit gameplay used normal PPU/SPU LLVM. Earlier contact
observations used a separately released finite interpreter diagnostic. Reviewed
earned continuations, player health/ammo/super assistance, strictly positive
enemy BODY preparation and guarded travel were disclosed. This is assisted core
completion across trials; full ordinary carrying and retail parity are separate
limits. See [the final receipt](../captures/rpcs3/analysis/20261010-saber-completion/native-completion-rewards-orbit.json),
[independent acceptance](../captures/rpcs3/analysis/20261010-saber-completion/review.json)
and [the Earth retrospective](../progress_logs/2026-10-10-earth-lane-retrospective.md).

The installed `strike_reliquary` scenario is `80cb8512`: common registry
`f29221f5`, scenario `cb4a0b0c`, Warsat scene `3e36929d` in map15, bunker
`31978f1d` in map16, and boss arena `d420fc29` in map5. The
[contemporary Taken King walkthrough](https://primagames.com/news/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2)
establishes the Warsat defense, destructible coolant vent, electrical corridor
relic delivery, bunker defense and S.A.B.E.R.-2 route. The following are decoded
contracts; registration and native validation are distinguished below.

The game policy, typed population builders and carry-owner authorization
contract are present, and all six installed activities are registered. The
ordinary core has native acceptance; optional variants retain separate limits.
The route's device projection distinguishes
family22 motion channel0 from the object argument's motion channel2. Warsat
completion arms the exact right coastal-hatch Scan. Actual normalized progress
above1 at the acknowledged revision earned that Scan. The normal typed command
now requests the measured retracted endpoint0 only after earned Scan. Its helper
issues revision1 from default0/revision0 and preserves it on identical reentry.
One exact-earned fresh native differential measured the hatch leaf's lower edge
at−6.994m versus−9.447m at endpoint1; ordinary centered walking passed beneath
it onto the interior source120 floor. Later actual Mine128/Ready16 admission is
retained separately from that hatch passage.
The exact body/pose guards, authority and movement are retained in
`captures/rpcs3/analysis/20261010-saber-endpoint0-differential-build/native-endpoint0-proof.json`;
the three-leaf production checks are in
`captures/rpcs3/analysis/20261010-saber-shore-retracted-endpoint-production-build/validation.json`.
Coolant destruction and a validated deposit drive the other authored route
devices. The named coolant blocker's target1 opening and actual deposit are
verified below; no universal device polarity is inferred. No empty effect-ID
filter is enabled.
A
[2015 TTK walkthrough](https://game.lhg100.com/Article/tvgame/allvideogametwo/201512/27447.html)
gives a 3:25 Warsat download and requires clearing the arena Servitors before
the boss appears. The policy pauses download without confirmed ring occupancy
or after observer replacement. Boss mode boundaries currently use approximate
thirds of the four-bit native vitality report; these are reconstruction policy,
not recovered server thresholds. The authored AI selector names independently
resolve to `boss_stage1`, `boss_stage2` and `boss_stage3`. Retained phase changes
preserve the same fixed actor allocation rather than spawning another boss.

The bunker carry object is family4 index110
`specops_carry_seraph.carry_object`, template `80cc27a0`. The deposit is
family4 index111 `specops_carry_seraph.interact_object`, template `80cc27a2`.
The native carry definition/runtime are `80802580`/`80802719`; the deposit uses
`8080298a`/`808028db`. Echo Chamber and Blighted Chalice use these same classes.
The carry-holder filter is family33 index142. Normal current-parent projection
and actual pickup/deposit are validated; the underlying predicate's full native
semantics remain unrecovered. No empty effect-ID or admit-every-player filter
replaces the required relic check.

Deposit definition+1cc is activation mode0. Native `00c82330` accepts mode0/2
only while inactive; mode1 toggles. An actual interaction (`00c82594`) updates
the active flag through `00c82424`. When authority argument `80802140` is
present, `00c8273c` reports dynamic sensed value `80802021`: active from
runtime+1c6 and the accepted authority revision from+1c8. A newer authority
revision can also set the active flag, so a server must arm it inactive and
require an acknowledgement of that exact revision and object generation.
`ObjectSenseState.Interaction()` preserves absent and inactive as distinct
states. The shared adapter exposes these fields without interpreting a sparse
omission as a player action. `AuthoredStrikeCommon.observeObject` accepts a
deposit only for an inactive authority revision whose exact acknowledged
revision reports active. Rearming, retry and connection replacement clear
prior witnesses; an authority-forced active echo never counts as interaction.

The coolant object is family4 index105
`destructible_placement_mind_a._object`, template `80cc279a`, at approximately
`[139.8945,-97.5256,-34.6664]`. Its damage component has base vitality20 and a
damaging section whose terminal response requests death and attaches
`80cc27f4`. That child supplies presentation effects, not a decoded mission
completion message. `HasLiveEntity=false` also represents a missing native
entity; it is not an independent destruction notification. For reporting
definitions, native getter `0021546c` first clears dynamic values, checks for a valid nonremoved entity,
and only then appends requested `80800478`. An empty authority argument
`8080063a` enables that response, including for a bound dead entity. Thus
`HasLiveEntity=false` plus the present, validated response distinguishes bound
death from unloading or removal without requiring an intermediate health
sample. Its bool and uint64 payload meanings remain unknown. The shared
`observeObject` helper exposes this as `boundDead`, scoped to authority
generation, sequence, scene and observation epochs. This coolant definition
disables that getter, so its actual native destruction uses the separate typed
ObjectToken terminal path described below, without inventing an F4 sample.

The [2015 Prima route](https://primagames.com/news/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2)
places the exposed coolant hole beyond the central pillar and calls for a
grenade down the tube. A [solo D1 view at 827–833 seconds](https://www.youtube.com/watch?v=_F27VQM0X9s&t=827s)
shows a yellow-edged rectangular floor opening, red shaft and diamond endwall
frame. The device coordinate above is below the standing floor; it does not
establish a player landing height or require a directly visible device. This
retail reference and its limits are retained in
`captures/rpcs3/analysis/20261010-saber-mine-defense/coolant-retail-route-reference.json`.

One source-supported guarded relocation settled at
`[140.49379,-89.20871,-33.025665]` in actual Mine128, with normal headroom,
then ordinary walking reached the matching floor opening. A grenade and close
aimed weapon fire did not advance the coolant phase. Native sensed generation
remained0 with no positive bound-dead report. The exact outgoing activation
was independently decoded as generation1/Enabledtrue; received and applied
authority were subsequently verified against the native registry and receiver. The support subset, native observations and limits are preserved
in `captures/rpcs3/analysis/20261010-saber-mine-defense/native-coolant-upper-deck-opening.json`.
This establishes a supported approach, not coolant destruction or completion.

The active `80cc2799` definition at payload0x334 has byte+0x68=0.
Canonical getter `0021546c` checks that byte and returns at `002154f0` before
updating sensed/live/dynamic data. All1,210 retained C06 batches decoded without
a F4:105 report. Outgoing, received and applied authority independently agree
on generation1/Enabledtrue; raw sensed0/false is not an activation or death
verdict for this definition. Staging generations alone cannot enable the
disabled getter. The actual successful destruction and accepted terminal
adapter below resolve progression without changing activation or the asset.

The exact damage component has two kind0 pools, damageable `6a1f7ded` and immune
`2d89f837`, with no ordinary BODY section. Native world-shape projection places
the immune hull before the damageable hull from the first measured view. A
recorded normal Flashbang throw with the rear blocker still closed shows a
throw and flash but leaves both authority and local fractions at1, without
destruction or mission advance. That historical negative does not test the
later open-blocker/Flashbang combination. See
`captures/rpcs3/analysis/20261010-saber-mine-defense/native-coolant-recorded-flashbang-negative.json`.

The nearby rear-diamond device is authored `31978f1d:22:100`, placed entity
`80ceb1d3` and physical component `80ceb49a`. A reviewed, isolated earned-state
diagnostic issued its normal motion target1, revision1, non-immediate command.
Fresh actual Current128 and Ready16/Started preceded the measurement. Nine
evaluated poses, eight body descriptors and the first actual body matrix confirm
that target1 folds the mesh away from the dark diamond, qualitatively matching
the retail opening. The accepted production policy now requests that exact
named blocker's target1 at the earned coolant phase. Endpoint measurement alone
is separate from the later successful projectile contact. See
`captures/ps3/analysis/20261010-saber-coolant-cover-review/target1-native-articulation-review.json`.

Subsecond inspection corrects the earlier floor-shaft aiming inference: retail
release occurs at829.9–830.0 seconds while the reticle faces the red vertical
backing inside the open rear diamond; the downward floor view follows the
release. Two gated recorded Pulse throws on measured target1 leave all four
coolant fractions at1. The second, near-level throw shows the orb and Pulse
field inside the rear opening, but does not qualify a world contact point or
damageable section hit. These are historical Pulse negatives; the subsequent
original Flashbang/open-blocker combination supplied actual damage and terminal.
The exact recordings, pool observations and packet windows are retained in
`captures/rpcs3/analysis/20261010-saber-mine-defense/native-blocker-target1-coolant-contact-negatives.json`.

The finite seven-point observation of the original Flashbang with the blocker
open entered the coolant damage path once, supplied `6a1f7ded`, selected
section0/pool0/default scale1 and processed one result row. Guarded fractions
changed to `[0,1,0,1]`; the native C12 carried owned subject/attacker, exact
captured tags `[606,1465]`, serial148613735 and victim ObjectToken `c20dd425`.
The following C06 contained player readiness only, not an F4 death sample. See
[the independently decoded feedback](../captures/rpcs3/analysis/20261010-saber-coolant-contact-observation/flashbang-open-native-feedback-independent.json).

The shared adapter admits that captured owned-object class only for an explicit
Family4 opt-in, unique nonempty catalog token, enabled positive-generation
authority and the existing settled-current, owner and lifetime fences. It emits
`strike.object.destroyed` with a separate terminal serial; C12 supplies no F4
sequence or native allocation generation. Numeric1465 is not assigned a
universal meaning. The exact native token producer loads immutable definition
`+0x34`. Production, recorded-handler failure/retry and lifecycle tests are in
[the terminal and blocker review](../captures/rpcs3/analysis/20261010-saber-coolant-terminal-production-build/review.json).

The boss fixed actor is `test_squad_anchor__ultra`, family2 index56; the word
`test` is an authored package name. Its template `80cc20be` supplies combat
identity `c88d08d7`. The entity wiring connects event input `boss_phase`
(`ed8750e2`) to expression `80cc20c8` channel26 and scalar component `80cc20e5`
(`808005a8` definition / `808006f7` runtime). This expression channel has
mutable slot-1 and is absent from the writable-name index. It cannot be driven
through `ActorArgumentCommand`. The retained `ActorRouteState.Arguments` path
is different: native `0025697c` applies each name/vector to the expression setter
`001fe454` and then scalar setter `001fe500`. The latter enumerates `808003ce`,
resolves the scalar name, and reaches `808006f7`'s indexed setter `00c6d628`.
The ordinary `00257aac` callback compares authority `+0x2c` with controller
`+0xa00` before calling `0025697c`; generation reset clears the cached marker
to zero. The shared actor normalizer initializes configured routes to a nonzero
`ActorRouteState.Unknown00`, advances it when flags/list/named arguments change,
and retains it for duplicate refreshes and frozen retries. It also republishes
a retained configured legacy-zero route on restart. The legacy JSON name stays
unchanged. `storySensorCommand.ActorArguments` preserves allocation, independent
route references/indexes, command execution and passengers.

A synthetic single-boss Current40 trial observed incoming/consumed markers
`1 → 2 → 3` and the same owned scalar `0 → 1 → 0`, with changed/restored values
read 0.143/0.186 seconds after their complete S05 writes. Player-only assistance
was disclosed and restored. The approximately 250 ms treatment validates scalar
application, not a visible phase response or mission progression. Full wire,
pristine native decode, read brackets and closure are in
[the scalar proof](../progress_logs/2026-10-26-visual-semantics/actors/saber-retained-scalar002/scalar-live096.json).
The older compact component contract's unguarded-update description is
superseded by
[the ordinary-callback source proof](../progress_logs/2026-10-26-visual-semantics/actors/saber-retained-scalar002/route-marker-source084.json).
Installed AI input5 receives the phase scalar. In fallback graph9, equality
with1 admits a branch whose sustained action20 requests the named `phase_2`
controller profile, subject to ancestor and graph-admission conditions.
The profile request and selected kind2 profile are distinct observations;
profile parameter units and exact attack/section labels remain unqualified.
The E0 phase-range children are audio resources. These source relationships
do not establish the retail phase schedule or a visible phase change.

The later same-boss comparison used a separately qualified, full-generation
CE controller child and its exact owned parent-root chain. The single
`boss_phase` route argument changed its first float `0 → 1 → 0`, with actual
F2 markers `1 → 2 → 3`; the selected kind2 profile changed
`f3dd5ba2 → phase_2/60bc3e2d → f3dd5ba2`. The three 12-second windows held
boss body1 and player ammunition72. Matched originals show orange upper
firing at0 versus purple eye/side glow and a blue/purple projectile at1.
Native profile restoration is established; the restored view is close-cropped,
so no matching whole-boss visual A/B/A2 or isolated renderer cause is claimed.
This is one synthetic S.A.B.E.R. context and one scalar component, not a retail
phase schedule, health threshold, other actor/name or remaining float4 role.
The exact wire/native/video joins and restored closure are in
[the scoped argument comparison](../progress_logs/2026-10-26-visual-semantics/actors/saber-retained-scalar002/argument-profile-visual349.json).

The earlier prepared comparison stopped before any field request because its
reader used `current_target().unit`, a content-resource root, as an engine
cUnit pointer. That NPC-to-cUnit bridge remains unresolved; resolving the
physical entity owner also returns a different object. The exact refusal,
bounded role reads and restored closure are retained in
[the input-role correction](../progress_logs/2026-10-26-visual-semantics/actors/saber-retained-scalar002/phase-live-refusal195.json).
The earlier scalar/marker proof is unaffected. The conditional profile consumer
is documented in
[the controller source proof](../progress_logs/2026-10-26-visual-semantics/actors/saber-retained-scalar002/phase-controller-source114.json).

Compact native and package evidence is recorded in
`captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json`.
The native analysis uses the CA-only patch provenance in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

Family22 binds existing map devices rather than allocating a family4 object.
S.A.B.E.R. uses it for the coolant blocker, tube doors, electrical hazard and
arena pillars. Its `80803217` authority is three target(float32), revision(int16),
immediate(bool) triples. Native `00c8ad34` requires each revision to be positive
and newer than the corresponding device counter. Setters `005bca7c`, `005bc92c`
and `005bc9d4` clamp targets to `[0,1]`; immediate copies the target to current
instead of interpolating. Sensed `80803167` reports current values and applied
int32 revisions through `00c8aa24`. `DeviceControllerState` and the shared
`DeviceTargets` command preserve other channels and use increasing revisions
when reopening a device. Physical channel meanings and polarity still require
each template's expression/device binding; no channel universally means open.

The Warsat player monitor is `3e36929d:28:151`,
`pf_private_countdown_hive_shore.pm_event_countdown_sudden_death`. Its authored
source is the Warsat spawner object `3e36929d:4:121`, not a missing family58
volume. Native `00c13308` resolves family4 source entities, enumerates their
touching entities through `00157dbc`, combines participant masks through
`0015839c`, and then intersects the result with the selected authority filter.
A null filter selects the native participant mask while retaining this source
occupancy constraint. Ordinary285 now reports both positive and zero native ring occupancy; actual
clock progress completed205000ms after Ghost activation. The decoded source
contract is in `saber-component-contracts.json`.

The same Warsat entity `80cc25d6` exports generic interaction component
`80aa856c` (`8080298a`/`808028db`). Its definition's intrinsic predicate list
has zero entries. That does not bypass an external filter: native `005755e0`
makes `80802140` Field0=1 require its referenced filter. The first ordinary285
trial published a null reference and independently read required byte `+1b8=1`
with logical eligibility `+191=0`, before physical checks, despite the object
being present and a genuine nearby Square hold. The corrected factory
initializes authored global `3e36929d:33:152` with the existing include-player
predicate and references it from object121. The independent receiver/read
contract is in `captures/ps3/analysis/20261009-saber-ghost-eligibility/`;
the reviewed build and old-factory negative control are in
`captures/rpcs3/analysis/20261009-saber-ghost-filter-build/`.
Arrival arms an inactive, attempt-scoped interaction;
the native `80802021` activation acknowledgement starts the first wave and
download. Ring occupancy before that acknowledgement cannot start progress.
A wipe advances the interaction revision. Corrected binary5d21e17b now presents
the native Deploy Ghost prompt; an actual Square2.5s hold earns matching gen1,
revision1 activation and starts wave1. Real ring occupancy and native clocks
complete the205000ms defense with waves2/3 activated. An actual subsequent
TurnBack death/retry retains the completed Warsat and restores reach_bunker at
sceneEpoch3. The compact proof is
`captures/rpcs3/analysis/20261009-saber-ghost-filter-build/native-proof.json`.
The live trial used actual out/in movement because its frozen script ignored a
valid positive ring report received before Ghost ACK. The staged correction
retains the latest valid same-epoch report while awaiting deployment and starts
timing at the real ACK, with no pre-ACK accrual. Death, retry and observation/scene
restart discard that retained fact. The captured-order regression and old-script
negative control are in
`captures/rpcs3/analysis/20261009-saber-occupancy-order-build/`; independent review
accepted the exact staged source and binary. That early trial retained its
original build; later earned trials used the accepted corrected policy.

Normal travel from the upper Warsat platform, followed by a cliff-side drop,
reached the dry apron in front of the shore hatch. A close actual Square hold
showed no Scan prompt or activation, and the complete hatch remained visibly
closed despite its last reported motion value1/revision2. That value therefore
does not establish an open passage. The earlier script automatically published
the motion target at Warsat completion and omitted the separate entrance Scan
shown in the2015 retail video. Authored `cb4a0b0c:63:9` is the right entrance
Ghost link; its UUID matches this hatch. Link10 names another door and is not
interchangeable. The exact family63 receiver is now recovered: authority
`808030cc` carries a signed restart revision followed by Enabled, and sense
`8080315e` carries Scanning, normalized progress and the acknowledged revision.
A newer revision resets progress and arms the native interaction. Completion
can overshoot one and clears Scanning; finite progress at least one at the
current revision establishes scan completion. The guarded live logical read
found revision0/Enabledfalse and zero sensed progress, independently confirming
the missing arming. The exact receiver, header, UUID and field-order proof is
`captures/ps3/analysis/20261009-saber-shore-scan/ghost-link-native-contract.json`.
A separate controlled SABER trial held scan revision 0, zero progress, the
player view and the closed hatch fixed. Enabled false → true → false changed
the native interaction flag and the upper-right Ghost glyph. The text Scan
prompt was not observed, and the exact HUD glyph consumer remains unresolved;
this result does not establish scan execution or restart behavior. See the
[scoped Enabled result](../progress_logs/2026-10-26-visual-semantics/actors/f63-ghost-glyph-result.md).
A separate [completed-scan trial](../progress_logs/2026-10-26-visual-semantics/actors/ghost-link-restart-result003.json)
held this right scanner Enabled after a real scan. Equal revision 1 retained
completed progress and no Scan prompt; changing only RestartRevision to 2 reset
progress and restored Scan, and a second ordinary scan completed. Root reviews
[201](../progress_logs/2026-10-26-visual-semantics/actors/ghost-link-restart-root-independent-review003.json)
and [202](../progress_logs/2026-10-26-visual-semantics/actors/ghost-link-feedback-root-independent-review003.json)
separate that controlled effect from observed Scanning, normalized progress and
accepted-revision feedback. Both scans ended at physical progress 3.0333318710
over the configured 3.0 seconds, matching fraction 1.0111106634. This disclosed
fixture armed the scanner while retaining `warsat_await_ghost`; it earned no
mission progress. The result covers positive revisions 1 and 2 on this binding,
not lower/wrapping revisions, mid-scan cancellation, a percentage HUD, hatch
motion or a writable sensed-state setter. Cleanup disabled at monotonic revision
2 without rewinding completed progress.
The correction adds the authored shore_scan phase after the earned
Warsat, arms only the right link and removes the unsupported automatic motion
target at Warsat completion. Actual corrected Scan is now verified. The later
earned-Scan endpoint comparison proves that target1 obstructs the center while
target0 retracts the leaf enough for ordinary passage. This is specific to the
exact shore hatch; unrelated bunker devices retain their existing targets.
The six native completion callbacks alone still do not establish motion polarity.
Fresh reconstruction requires the normal earned command and actual readiness;
retaining logical Scan credit alone is not physical passage proof.
The native front view, input, received-state limits and preserved earned-state
backup hashes are in
`captures/rpcs3/analysis/20261009-saber-shore-door-blocker/native-proof.json`.
Those later milestones were pending at this early hatch trial boundary; their
subsequent native acceptance is recorded below and in the final receipt.

Carry source component `8080279b` links its source entity to up to four
components implementing interface `80801a9f` through `00644fbc`; `00645120`
changes the source and clears old links first. This establishes linkage, not
a carrier selector. SABER attachment entity `80cc2801` contains effect
components `80cc2866` and `80cc2867`, whose embedded `8080255d` identifiers
are the empty hash `811c9dc5`. They are not proven specific to this carried
relic, so no `PlayerEffectFilterPredicate` using that hash is enabled.

The installed same-scenario Will nodes `79/42`, `279/36`, `309/20` and `318/41`
are registered alongside ordinary `300/16`; each factory captures its exact
Director selection for checkpoints. Devils' Lair nodes `78/42` and `308/20`
reuse the accepted ordinary `299/8` adapter while retaining their own installed
identity and level. Shared category admission and native variable overlays
still distinguish these launches. Levels are corroborated in
`captures/ps3/analysis/20261008-strike-inventory/earth-variant-descriptions.json`.
Behavior checks cover exact admission, completion metadata and checkpoint
identity. The main ordinary activity has the accepted native chain above;
these aliases do not each have a separate full native replay.

The installed SABER same-scenario factories preserve exact selections for
72/42, 280/36, 285/36, 287/40 and 319/41; these five and the separate Quest286/42
factory are registered. Independent installed-manifest checks cover their exact
admission and completion identities, checkpoints, Heroic319/Nightfall72 reward
eligibility and Quest286's exclusive Sleeper capability. Main ordinary285 has
the accepted assisted native chain. Quest286 is separate:
raw39032/objective1921936865 describes a return to Banshee and is
not strike-completion credit. Director286's unique incomplete-objective flag
0e14 joins objective680/2094613315 to owned raw39031. Its internal identifier
names `reliquary.activity_complete`, and the parent explicitly orders39031 then
39032. The final manifest names39031 The First Firewall; a contemporary guide
also describes the SABER quest as investigating Vault RAS-2. The bounded
`saber.sleeper` credit requires exact286, that owned step, earned final death and
a persisted completion command. It marks the objective only, without inventing
a Weapon Frame grant, automatic step replacement or Banshee turn-in. The
independent join and the removed provisional39032 mapping are preserved in
`captures/ps3/analysis/20261008-strike-inventory/saber-sleeper-quest-binding.json`.
Discovery raw39069 remains a separate, independently joined quest.

The strict auxiliary expiry build reached ordinary Will300 Current72 and an
actual owned death on the lower authored floor. The primary operation survived
the old auxiliary's clean EOF, then rejected Extra3 while Goal3 remained
pending. This is a separate planner ordering defect, explained by the two
independent native state machines; it is not a recovered wipe. The staged-axis
repair and exact native fixture are described in
`notes/combat-checkpoint-protocol.md`. This failed recovery trial predates the
accepted Will and ordinary SABER completion chains; it is not their final state.

### Carry, arena and completion evidence

The reviewed carry preparation replayed the actual native coolant C12 through
the production adapter against the unchanged earned history. Its four terminal
commands stayed pending without fake delivery. Cold C03/C11 retained Initial;
only real delivered Current128 plus Ready16/Started/loadGoal0 released them.
The private gate latches admission per core, then delegates ordinary projection
at later Current40; replacement cores must qualify anew. These isolated
restoration seams did not enter normal production paths. See
[the admission-latch review](../captures/rpcs3/analysis/20261010-saber-carry-terminal-continuation-build/admission-latch/review.json).

Ordinary southwest travel reached the pickup; actual Square established the
charge parent and camera0. One source-supported, guarded relocation retained
that same charge during electrical-corridor travel. Real Square deposit produced
generation1/revision2/sequence2 acknowledgement, camera4 and `reach_arena`.
Full uninterrupted ordinary carrying remains unexercised. See
[the pickup/deposit review](../captures/rpcs3/analysis/20261010-saber-carry-native/independent-pickup-and-deposit-review.json).

The north devices named exit_1/exit_2 were genuinely applied target1, but were
not the arena connection. The exact resident Mine world relation128→40 instead
names hash `1a528d50` with southern source vectors near XY107/-185. A guarded
resident Mine spawn diagnostic followed by ordinary local movement produced
actual Current40 with that hash and Ready5/Started. Next-map HUD coordinates
and device names alone did not establish this route. See
[the source relation](../captures/ps3/analysis/20261010-saber-mine-route-device-locators/mine-arena-source-connection.json)
and [actual admission](../captures/rpcs3/analysis/20261010-saber-carry-native/independent-arena-current-and-ready.json).

Two real Servitor terminals and current quota clears advanced 26 to 28 kills
after positive BODY preparation, first .01 and later .10. The boss's .10
preparation crossed both reconstructed phase thresholds together: ordered
phase1.0/phase2.0 publication and live reinforcements were observed, but separate
phase-one duration and weapon behavior were not. The optional raw scalar-zero
read lacked an observed callback-base join and proves no applied phase value.

Earlier real attacks reduced the boss BODY; later strictly positive .001
preparation still reported quantized BODY1. The actual owned C12 terminal
followed the latest live BODY1/retiredfalse and preceded fresh retiredzero in
the same generation. It predates the later recorded Fist by 15.1 seconds; that
Fist's lethal attribution is withdrawn and the exact causal attack remains
unqualified. See [the terminal review](../captures/rpcs3/analysis/20261010-saber-carry-native/independent-final-boss-admission-review.json).

Final Results show 29 kills/0 deaths/3 precision. Shingen-E and Arihant Type1
each entered the backpack once, alongside one distinct `saber.complete`
quest-credit award. Both reward queues and mission outbox are empty. A normal
four-second Triangle hold produced leave/Director0068 and settled Orbit;
shorter holds had produced no departure request. The owned emulator/server and
helpers stopped, inactivity returned to 900000 ms, and the stopped 49-table DB
passes integrity and foreign-key checks. The final receipt and independent
acceptance above retain all of these boundaries.

## October 17 population scheduling review

Independent full scenario accounting is recorded under
`progress_logs/2026-10-17-population-rollout/earth-moon-strikes/`.
Will has122 resource0/2 squads/43 fixed actors; ordinary builder capability
covers41 parent squads after fixed joins and eight enabled fixed actors. SABER
has166 resource0/2 squads/eight fixed actors, with21 ordinary parent-squad
activations and one enabled fixed actor. These are source-controller counts,
including unknown and alternative rows, not retail completeness percentages.
Additional group1 rows are separated by the authored scene's public flag in
the lane's `scene-ownership.json`. Private-scene group1 may be primary-owned;
its admission/activation remains unresolved and receives no coverage credit
merely from a shared-world catalog.
Will now admits six authored fixed Cursed Thralls after the accepted Jovian
Ghost, first hill and owned `pt_final_hillside` trigger (`74d68dd5:29:139`).
The authored volume lies between the first hill and final-room triggers, matching
the original guide's Cursed Thralls after Ogre/Knights. Each fixed actor has its
own zero-demand parent and named exploder1..6 AI route; the existing dynamic
Ogre remains unchanged. The cohort is optional and once per attempt, with no new
kill gate. Same-scene reconnect and true scene reentry retain the started flag
and authority without issuing another activation. Final-room entry and Jovian
retry disable all six; retry requires the Ghost and hill again. Native
self-explosion and actor reconstruction after scene unload remain unvalidated;
no durable per-member clear or personal kill is inferred from retirement.
Five-alias cold snapshots, exact source joins and lifecycle regressions pass.
The changed native boundary remains pending. See
`v2/internal/bap/testdata/will_of_crota_hillside_thralls_source.json`.

The October17 finite native trial cold-admitted ordinary300 into the exact
earned Ghost pursuit prefix at72kills/0deaths. All six source parent squads
were empty before the required hills and remained empty. Bounded180s visual
navigation, followed by one guarded previously measured near-side floor hop
and a same-conversation90s leg, did not earn first-hill138. The route stopped
near(-783.899,-433.362,62.848), outside the trigger. No hill prerequisite was
injected, final139/141 was not entered, and no new Thrall allocation or behavior
pass is claimed. Player vitality assistance was restored and owned processes
stopped. The exact remaining navigation gap and negative-prefix evidence are in
[`native-will-hillside.json`](../progress_logs/2026-10-17-population-rollout/earth-moon-strikes/native-will-hillside.json).

SABER's existing arc-hall controllers `31978f1d:1:71` and`:74` both select
entity `80cc2a27`, the same independently authored candidate as the boss's
Exploder cohort. Their80801333 identity triples also match each other.
The separate unused hallway48 instead selects `80cc2a28`, matching the boss's
Sniper category; its route and activation remain unresolved. Source/AI joins
are retained in `v2/internal/bap/testdata/fallen_saber_arc_hall_source.json`.

The two finite4-member Exploder cohorts now start on the first fresh current
live charge-parent report resolving to an admitted fireteam player during
Bunker/carry. This follows the original TTK walkthrough's pickup ordering.
Coolant destruction exposes the carry stage; loose, foreign, stale or absent
charges cannot start these enemies. Duplicate reports, drop/repick and observer
replacement do not replenish them. Ordinary reentry restores only uncleared
started cohorts; a bunker retry resets the pickup prerequisite. Accepted deposit
cancels future demand without replacing surviving actor lifetimes. These are
explicit finite reconstruction choices, not recovered retail recurrence.
Six-alias cold construction and source checks, actual mission pickup negatives
and lifecycle regressions pass. The October17 finite native trial also passed:
fresh Mine128 admission and genuine Square pickup changed the two independently
owned native squads from0/0 to4/4 members. The admitted selected-character parent
was retained, all eight actor/entity generations survived a second census and
held-Square negative, and their native routing moved them85.7–108.8m. This
establishes allocation and movement, not kills, self-explosion, attack-on-player
or a full clear. One guarded previously measured pickup-floor relocation was
used; no vitality/super assist or enemy writes. The trial stopped in carry26/0,
with original journal/receipts and both awards preserved. See
[`native-saber-pickup.json`](../progress_logs/2026-10-17-population-rollout/earth-moon-strikes/native-saber-pickup.json).
Earlier assisted core completion/reward/Orbit evidence is retained.
