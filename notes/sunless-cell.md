# Sunless Cell reconstruction

The ordinary Asylum now admits one optional Hive Wizard at each Rune battery,
after the earned Founts clear and Asylum entry. The September 21, 2015
[walkthrough](https://primagames.com/news/destiny-taken-king-sunless-cell-strike-beat-darkblade)
places these guards before battery hacks. Independently reparsed controllers
`36befb56:1:37/38` use normal Wizard template `81284a55`; their authored
`obj_pandora_tower` routes are left selector3/row3 and right selector5/row5.
One member of the first category per side (`[1,0]`) is finite reconstruction
policy. Their deaths are optional and do not gate either Rune or defense wave.
Qualified clears survive ordinary reentry; an incomplete-Asylum checkpoint
retry starts a fresh guard attempt. Completion withdraws both demands. Focused
source, cold snapshot and lifecycle regressions pass; native allocation of these
two newly enabled controllers remains unverified. The full population audit and
source limits are in
`progress_logs/2026-10-17-population-rollout/outer-strikes/`.

The ordinary Taken King strike and its separate sword-quest variant are
implemented and statically checked. Ordinary Director node288 now has an assisted native end-to-end pass through completion, rewards/results and settled Orbit; the separate variants remain statically validated.
Direct Director node 288 selects `strike_pandora` (scenario `81270086`).
The implementation starts in Mausoleum, proceeds through the Founts and Asylum,
then reaches the Hanging Crypts. Those names and map memberships come from the
scoped Dreadnaught destination export in
`captures/ps3/analysis/20261008-strike-inventory/map-8128e008-spawns.json`.

The separate installed sword-quest node 289 is level 42 with Epic. Its native
Crypts catalog has `sq_blademaster0/1/2` at squad slots 47/48/49, using candidate
resources `8127650b/0c/0d` and distinct combat identities. Quest credit requires
the selected Warden followed by Alak-Hul within 30 seconds, as recorded in the
[original quest text](https://www.ishtar-collective.net/items/sealing-the-blade-3).
Those quest conditions are separate from ordinary strike completion. Node289
now admits the authored Wardens and checks their matching terminal evidence
and the 30-second boss interval before giving each sword-specific credit.
It is registered and statically checked, without a separate native quest run;
compact static joins are retained in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/quest-variant-bindings.json`.
The named Warden identity join is retained separately in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/warden-identity-join.json`.

Exact ordinary-scenario aliases are Nightfall73/level42, playlist281/level36
and320/level41, ordinary288/level36 and290/level40. Static launch, completion
and checkpoint tests preserve their individual installed identities. The
ordinary Director entry is the gameplay validation target.

## Intended behavior and current policy

The ordinary route first clears the Founts Wizards, then has two rune interactions in the Asylum, Taken defense,
travel past Shriekers and Thrall, and the drop into Alak-Hul's dark arena. The
Shrieker corridor can be traversed without killing every enemy. The boss uses
disappearance/reappearance, melee attacks, support enemies and a late helmet
break. These expectations come from the
[Prima walkthrough](https://primagames.com/news/destiny-taken-king-sunless-cell-strike-beat-darkblade),
[Twinfinite walkthrough](https://twinfinite.net/guides/destiny-the-taken-king-how-to-unlock-and-beat-the-sunless-cell-strike/),
and [Destinypedia encounter description](https://www.destinypedia.com/Alak-Hul%2C_the_Darkblade).

The server accepts either rune order and requires a separate native interaction
acknowledgement from each object. Duplicate observations do not count twice.
Four reconstructed Taken cohorts then gate the exit. Their categories and
routes are authored; exact requested counts and wave grouping remain server
reconstruction policy. The corridor and bridge populations are optional. Boss
support appears at approximately quarter-health intervals, and the helmet
phase is requested near the guide's final 15%. Neither threshold introduces an
artificial damage immunity. Completion requires Alak-Hul's actual terminal
combat report; retirement or unloading alone cannot complete the strike.

The Founts door now starts closed. The selected normal `sq_wizard1`,
`sq_wizard2` and `sq_anchor_wizard` cohorts must each exhaust positive admitted
quota in the current authority generation before it opens. Unrelated trash
does not substitute. These controllers, their candidate definitions and native
AI rows are authored; selecting all three for the gate, tier0 candidates and
the desired counts remain explicit finite reconstruction policy. The original
retail server gate predicate was not recovered. Exact joins and limits are in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-gate.json`.
An incomplete Founts re-entry/retry resets the opening, while an earned opening
is restored without resetting later travel. The current Darkness implementation
registers Founts recovery for `founts` and `approach` and publishes restriction
against owned Current0/map0. This supersedes the earlier ordinary-respawn policy;
the historical Founts respawn below does not validate the new wipe behavior.

The earlier native zero-kill Founts crossing used the old unconditional door
opening. It remains assisted traversal research, not earned ordinary acceptance.
Fresh ordinary trial6 earned all required Wizard clears and physically crossed the opened tower gate; its compact native evidence is linked below.

Checkpoint retry reconstructs the current private encounter. Re-entry to an
unfinished Asylum resets both runes and its defense; a completed Asylum stays
complete. Re-entering the unfinished Crypts rearms the boss encounter. A single
death in a surviving fireteam does not interrupt everyone.

## Native resource joins

Typed selected evidence is retained in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/sunless-bindings.json`.
Mission registry `458998cb` spans the route. Private registries are Founts
`62f33e56`, Asylum `36befb56`, and Crypts `c6b5b997`; shared player/lifetime
registry is `f29221f5`.

The rune objects are mission family 4 indices 6 and 7, using template
`8127fe94`. Their interaction component `80aad784` is class `8080298a`, mode 0.
Native `00c82594` calls `00c82424`, setting runtime active only after an actual
interaction. Getter `00c8273c` reports `80802021` with that active flag and the
accepted authority revision. The server requests inactive state and accepts a
matching generation/revision transition; it never forces active and counts the
echo. Family 33 filters 31 and 32 authorize players. The component's label hash
is not assumed to be an incident token. Authored activity points 149 and 150
provide the two rune markers, which disappear independently as progress reaches
two.

Alak-Hul is fixed actor `c6b5b997:2:7`, squad 6, member category `5cfe4c22`,
combat identity `ca071555` from resolved initializer+10. The former `eaace7c8`
is the distinct initializer+14 role. Its dynamic category quota is zero to avoid creating
a duplicate boss. Entity `8127653e` binds event component `8127655c` to expression
`81276546`, channel 29, named `boss_phase` (`ed8750e2`). The exact range `[2,2]`
emits the response associated with the helmet section. This establishes the
meaning of phase 2, independently of the reconstructed health threshold.
The body damage profile has base vitality 15000 and terminal response at zero.

## Remaining validation and research

- Alak-Hul's writable `teleport` expression channel 44 and event `8127655d`
  are identified, but their full dispatch and timing policy are not recovered.
  The current script does not synthesize guessed teleport timers.
- The descent trigger currently admits the primary player's arrival. A retail
  all-participant admission rule needs an occupancy/participant join; it must
  not assume three players or wait forever for absent participants.
- Family 22 door devices move through channel 0; independent native device
  consumers join it to the same `+3f0` motion state as family-4 channel 2.
  Typed revisions increase only when the requested target changes. The
  Founts tower open polarity is natively confirmed by earned Wizard clearing and actual doorway crossing. Other devices still require their own geometry observations.
- Ordinary trial6 on the exact tested server SHA256 `10c4a31136cc819707c13cac4a87a6668184a9be3c36cbfeb982203524d12354` (LLVM both) earned all three Founts Wizard cohort clears, crossed the opened tower gate, accepted both real Rune interactions, and completed all four Asylum defense waves. Each required defense quota cleared in authority generation2. The server entered travel with `asylumComplete=true`; reported stats were28/0. Compact coherent evidence, source manifest, assists and limits are in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-gates-runes-defense-earned.json`.
- The exact west/east stationary Rune pedestal candidates passed unchanged Current136 ownership/physics guards and independent settling. Actual held Square produced generation1/revision1 interaction ACKs. Their reusable travel routes remain separate from earned objective evidence. The rotating outer ring still cannot be treated as a stationary landing; its earlier failed settling receipt remains in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-rotating-support-native.json`.
- Assisted combat used bounded player health100x/refresh, Striker super refills, weapon reserves, guarded supported travel/aim, and strictly positive body0.01 preconditioning on selected current enemies followed by actual attacks. Exact four/five-pool layouts were independently package-verified; no other pools, sensors, quotas or completion state were written. Counts and wave grouping remain finite reconstructed policy.
- Earlier same-instance Asylum solo wipe/recovery and ordinary Founts Misadventure respawn are historical native evidence; the corrected Crypts checkpoint still needs its own native wipe test. Assisted Hanging Crypts admission is now proven by `sunless-trial6-crypts-admission-native.json`; Trial6 observed assisted Darkblade approach, live damage and actual terminal death, but its frozen retired-zero rule rejected the ordinary terminal producer. The narrow typed correction passed exact production tests; fresh ordinary trial7 on server24cf076d then accepted the real terminal, published Results and two loot icons, and returned to settled Orbit with both deferred items delivered. The coherent native receipt is `captures/rpcs3/analysis/20261009-dreadnaught-trials/sunless-trial7-native-completion-rewards-orbit.json`. Its final stats23kills/0deaths/1precision, positive boss-body.1 then.01 assistance, actual Striker/rifle attacks and pre-terminal generation1 intermediate witness are retained. Bridge traversal was assisted/skipped, and fixed checkpoint wipes remain separately untested.
- Trial6 later recorded two deaths while completed Asylum still owned Current136/travel. Held Square restored a real owned player; the black view was recoverable ordinary respawn, not a proved deadlock. The checkpoint policy omitted this travel interval, and its retry handler omitted earned restoration. The source now retains the earned runes/wave4, restores the travel objective, disables completed Rune interactions, reopens the exit and restores optional after-door demand after scene reconstruction. Incomplete Asylum still restarts its rune encounter, and actual Crypts admission takes checkpoint ownership. Exact native gap and static/full-package validation are in `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-asylum-travel-recovery-native.json` and `sunless-asylum-checkpoint-validation.json`. The earned-Asylum correction is included in the exact fresh trial7 build; native checkpoint verification is pending.
- A bounded native input trace corrected an apparent camera constraint: a long right-stick hold rotates rapidly through multiple full turns, then its yaw remains fixed after neutral release. No autonomous recentering or server camera bug was observed. Short measured turn pulses are appropriate; `captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-camera-turn-feedback-native.json` preserves actual pad and angle samples.

Behavior tests cover invalid/echoed interaction acknowledgements, duplicate
runes, re-entry, future-wave observations, optional corridor kills, rapid boss
health crossings, fireteam deaths and completion once. Package-binding checks
resolve every requested controller and serialize the generated state. These
checks do not substitute for the native milestones above.

The third ordinary trial verified the then-current normal owned Founts respawn after actual
Misadventure: the native Square prompt restored the player, retained sceneEpoch2,
advanced observationEpoch0→1 and cleared interrupted. The entry's Respawning
Restricted ribbon alone did not establish hard-wipe semantics. That trial predates
the current Founts checkpoint/restriction policy and is not its native acceptance.
The actual tower device is now joined independently to
map0 placement8128e018 row160/template81296770 at(281.379456,232.328247,9.878325)
through its exact 128-bit target ID; a different closed corridor near(279,146)
is not the tower origin. A later actual close-range Striker attack killed the
remaining left Wizard, leaving its native roster empty and producing fresh
consumed quota[1,1]. The gate remained closed: five ordinary respawns had cleared
the script's native generation observation, while later sparse reports omitted
it. The initial generation2 was received0.435seconds after Core Current0, not
before Current admission. Exact C06 bodies and the persisted state are retained in
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-sparse-generation-native.json`.
The shared correction retains only a genuinely observed generation under
unchanged authority and projects it into fresh admitted reports; it does not
replay consumption. Fresh trial6 earned the all-three Wizard gate under the corrected producer.

Checkpoint scene keys must match live adapter IDs: Sunless `crypts` and Shield
`hold`/`narthex`; objective aliases `cell`, `tank`, `brothers` cannot resolve a
scene reload. Focused factory/adapter/generation/lifecycle regressions cover the
corrected identities. These source fixes are newer than the third native trial's
frozen binary and have not received native wipe acceptance yet.

The Sword variant seals only already-admitted, timing-eligible Warden kills at
proven Darkblade completion. A matching-generation quota witness may reconcile
those sealed facts after completion/results; new late kills and stale scene,
observation or authority generations are rejected. Pending eligible Warden
controllers retain their existing demand without restart until corroboration,
then retire. Other Wardens retire immediately. This prevents finishing projection
from discarding late native quota feedback; static adapter/projection tests cover
the path, without claiming a native Sword quest run.

Fixed actor and Warden C12 identities use resolved AI initializer+10; the former
initializer+14 bindings represented a different role. Independent all-tier raw
fixtures now verify Darkbladeca071555, the Shield tank6d125842, melee61668c75 and
mortar61668c74, plus Sword Wardens8f65f880/10a02858/66425c1f. Fixed terminal
incidents also require the exact stable member-name identity. Matching-generation
body0 may corroborate a real terminal incident when nonretired. Retired body0
additionally needs the exact special native terminal producer's typed
coalesced-death proof and an earlier bound intermediate live vitality witness
from the same observation epoch. An ordinary terminal, or retirement alone,
never grants that special proof.

The known west upper passage at(194.144257,255.105087,10.094440) passed two
independent native settling checks after an actual staircase ascent. The reusable
`tools/input_examples/routes/sunless_founts_upper_passage.json` requires loaded
Current0 and preserves owner/physics guards. This is travel evidence only.


The exact map17-declared north terrain candidate at `430.5/712.583333/19.045679`
was written once from Current136. Native frame16828 admitted Current24 and the
production script entered `crypts/cell_intro`, retaining both Runes and wave4.
The original route expected136 and stopped; its failed receipt remains preserved
and the write was not retried. Independent owned physics and four ordinary
movement samples reached the Crypts entrance floor. This proves assisted travel,
not boss completion. The corrected later reusable route is
`tools/input_examples/routes/sunless_asylum_north_terrain_crypts_transition.json`;
compact native proof is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-crypts-admission-native.json`.


Trial6's guarded intermediate Crypts terrain settled with owned physics, then a
declared same-map pit-approach spawn was reached. A later declared lower-pit
spawn write applied but failed its postwrite stationary guard as the player
fell to the native floor; the failure was preserved and the write was not
retried. Native `descended` admitted `darkblade`. This is assisted descent;
the optional bridge trigger/population was not observed. A strictly-positive
10% body precondition changed only the two validated body-fraction fields,
followed by actual heavy fire, melee and Striker casts. Native body reports
fell through2 and1 with a matching-generation bound witness; ordinary terminal
death then coalesced with retired zero. The frozen trial6 server retained
`killReported=true/bodyVitality=0/retired=true` but refused completion because
`allowsRetiredDeathWitness=false`. This exposed the typed terminal-admission
gap; it did not establish a full ordinary pass. Exact assistance/combat proof is
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-darkblade-positive-assist-combat.json`;
raw terminal and getter provenance are in `sunless-darkblade-terminal-native-window.json`
and `sunless-darkblade-all-getters-native-supplement.json` in that directory.
Independent canonical decoding now isolates seven exact frames: generation1,
live body14→2→1, last live sequence299, the ordinary terminal, and final
sequence300 with retired body0. All300 actor records decode without errors;
no nonretired zero appears. The terminal precedes final zero by16.252ms.
`sunless-darkblade-terminal-getters.json` retains these raw bodies and the
decoder's independent provenance. The ordinary publisher audit now admits
coalesced retired zero only after an exact owned fixed-member terminal with a
current-generation, current-epoch intermediate live vitality witness already
retained at terminal time. A later cleanup zero or later witness cannot create
that proof. The unchanged seven-frame sequence completes and awards once in the
production Sunless/SQLite regression, including duplicate-delivery checks.
Full BAP/game and pinned staticcheck passed for exact source563fe0cf; validation
is retained in
`captures/rpcs3/analysis/20261009-fixed-actor-terminal-admission/validation.json`.
Fresh ordinary trial7 uses server24cf076d with both LLVM recompilers and saved
guarded routes. Results, rewards and settled Orbit remain native acceptance
targets; no frozen trial6 terminal was replayed or repaired.
