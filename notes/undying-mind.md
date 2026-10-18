# The Undying Mind reconstruction

The ordinary PS3 Director activity303 uses scenario `80d0013b`
(`mars_portal_3`); the Taken scenario is `80d00248`
(`mars_portal_3_com01`). Hunger Pangs297 uses the latter and additionally
requires Morgath before completion. The two embedded catalogs and population
policies remain distinct. The ordinary native trial is303; variants receive
static and behavior checks, without separate emulator runs.

The original route follows the
[Dark Below walkthrough](https://www.gamerguides.com/destiny/guide/dlc-the-dark-below/strikes/the-undying-mind):
lower garden defense, the stairs and upper garden, Cyclops, and the Undying
Mind. The Taken policy replaces lower defense waves with initial Vex/Taken,
four destroyable blights and two Taken majors; upper progression uses two
blights and a fixed Necromancer before the Cyclops. Morgath's approximate
half-health appearance follows the
[Hunger Pangs guide](https://destinygamewiki.com/wiki/Hunger_Pangs).
Counts, wave boundaries and vitality thresholds are explicit reconstruction;
they are not recovered retail server script values.

The current implementation lives in `undying_mind.go`,
`undying_mind_population.go`, and `scripts/undying_mind.js`. Authored native AI
selector slots and attachment rows supply routes. Fixed Cyclops, Necromancer
and boss members have zero dynamic demand alongside their enabled actor
controller. A matching same-generation zero-vitality report and an actual
owned terminal combat incident are both required to complete a fixed actor.
The accepted typed-terminal build permits ordinary native AI coalesced retired
zero only when an intermediate nonretired vitality witness was already retained
before the exact owned terminal arrived in the current generation and observation
epoch. The special native producer has its separately scoped prior-witness rule;
see [fixed-actor terminal admission](fixed-actor-terminal-admission.md). Generic
script kills, later witnesses and retirement alone do not satisfy either rule.
Frozen server10c4 rejected the real Mind terminal recorded below; fresh native
completion on the accepted build remains pending.
Taken blights require requested bound-death responses; disappearance alone
does not advance them. Hunger Pangs cannot bypass Morgath by killing the boss
in one hit.

Original registries are common `f29221f5`, mission `2762ddea`, lower garden
`4cdabefe`/map13, upper garden `66dc83e1`/map25, and boss `8ea7860a`/map11.
Taken uses mission `0423ef61`, lower `0a9e846d`, upper `f61961aa`, and boss
`d50aa1c1`. The paired activity-point tables use different indices between
scenarios; the adapter preserves the corresponding registry, index, bubble
and transform for its objective markers.

Device template `80d12644` joins `80bb61bc` (`808025e3` definition,
`808028ef` runtime). Placement `808028fa` supplies the relative string names
`dg_door_lowergarden` and `dg_door_hypogeum`. Native `005ba0a8` binds a named
device group through `004a139c`, initially `[1,0,0]`. The physical sequence
receives object channel2 through `005ba408` and `005bb07c`; object channel0
does not drive that motion. Family22 controller channel0 maps to that same
motion through `00c8ad34`/`005bca7c`. The adapter retains allocations and
advances motion revisions when opening gates. Static motion-channel proof
does not establish every placed device's visible target polarity.

The lower/upper/boss checkpoints use scene indices104/200/88. Ordinary
departures preserve the current stage, earned clears, and an earned boss
death while the quest enemy remains. A solo checkpoint retry resets only the
current room and rejects old attempt observations. Observation replacement
requires fresh scoped telemetry rather than reusing sparse sequence values.

The current Darkness policy keeps earned lower travel restricted with lifetime
map13 while retaining the upper waypoint25 and all spawn fields. It clears
restriction after the corroborated Oculator terminal, then rearms on earned
final-room entry. Modern death interruption requires qualified
`checkpointWipe:true`; an ordinary respawn does not reset the live encounter.
The scoped candidate6 native check confirmed lower104 restriction, ordinary
104→200 travel, one actual upper enemy death, explicit native restriction clear,
fresh rearm and restored first-person movement after the upper retry. It retained
53 prior kills and added exactly one death, without attacking or writing enemy
health. The historical assisted lower prefix and guarded floor relocations are
disclosed in the [native receipt](../progress_logs/2026-10-17-darkness-implementation/strikes/native-undying-run2/receipt.json).
Actual lower-scene death recovery and Oculator OFF/final-entry ON were not tested
by that bounded check; variants remain static coverage only.

[The compact contract](../captures/ps3/analysis/20261008-strike-inventory/undying-mind-contracts.json)
preserves both door/controller sets, activity points and native device joins.
Focused BAP/game tests cover both catalogs, every declared effect, fixed
allocation, checkpoint generation, original/Taken progression, exact terminal
witnesses, ordinary re-entry, blight disappearance rejection, quest completion
and old-attempt rejection. Ordinary Director303 admission at insertion104 and spawn `fb76ecc4` is now
verified. The opening and all three lower-garden defense waves advanced from
actual combat, ending at54 kills/0 deaths and the earned travel phase. See
`captures/ps3/analysis/20261008-strike-inventory/undying-lower-defense-proof.json`
for the exact build and disclosed assists, including positive nonlethal
preconditioning of the final Axis Hydra followed by its actual killing shot.
The measured courtyard route has also passed guarded teleport replay. Native
lower-to-upper passage and upper enemy initialization now pass on the corrected
Current handler; upper clearance, final boss and results/rewards remain unverified.

The repeated ordinary303 trial earned57 kills/0 deaths and crossed104 to200
through ordinary movement. All226 loaded sensors had zero pending initial
authority and zero queued updates, including155 upper66dc83e1 sensors and the
21 timers that previously blocked initialization. The authored upper approach
passed landing guards; visible native Goblins/Hobgoblins then died to a real
Striker super, raising the credited total to61. See
[the Current recovery proof](../captures/rpcs3/analysis/20261008-strike-trials/undying-upper-current-recovery.json)
for the exact binary, lower Hydra's single positive5% body preconditioning,
preserved shields, player assists and brief decision pauses. This establishes
loaded-sensor recovery and actual upper combat, not a full strike pass.

The final user-requested shutdown preserved67 kills/0 deaths and earned upper
sq_stair_a/b/c/d clears in upper-residents. Cyclops and the remaining upper
groups were not complete. The recovery proof includes this later state witness.
The new measured upper-stairs route remains unverified: its first replay settled
the position but failed camera orientation under incoming attacks, without retry.
That native trial is stopped. After the CLI restart, the same a3950x owner
started a fresh ordinary303 run on the same Current-fix binary. It earned57/0
in the lower garden and reproduced native104 to200 passage, all226 loaded
sensors with zero pending flags, and the guarded upper approach. A real
Striker attack plus rifle kill raised this fresh trial to65/0; its separate
[recovery witness](../captures/rpcs3/analysis/20261008-strike-trials/undying-trial4-current-upper.json)
preserves the exact run and assistance. The preserved67/0 witness belongs to the stopped trial and is not a saved Director
checkpoint. Upper clearance, Cyclops and boss/results acceptance remain open.

Hunger Pangs node297 credits only an owned quest raw38955/public951387322,
objective2970726348, on exact installed activity hash `f9988d64`. The
[independent binding contract](../captures/ps3/analysis/20261008-strike-inventory/undying-morgath-quest-binding.json)
joins the catalog objective to `sq_named_knight` controller
`d50aa1c1:1:45` and all three placed AI tiers' resolved initializer +0x10 combatant identity `915f60d2`.
The separate +0x14 value `3699bd3d` does not feed C12 actor +0x04.
The adapter admits the selected player's trusted terminal incident while the
controller still has positive native demand. Script credit requires that
incident and completed quota from the same authority generation; quota alone
never credits the quest or retires the knight. The persisted outbox credits
the owned objective once, independently of the Undying Mind's eventual death.
Ordinary Taken variants expose no Morgath quest terminal binding. No guessed
Essence item or XP reward is granted. Independent placement, observation order,
stale/foreign witness, retry, exact activity and persisted objective tests pass;
Observation-epoch restart retains admitted terminal/quota evidence for the same
authority generation; replacement generation cannot correlate it. Ordinary
scene departure retains terminal proof and requires a fresh scoped quota on
re-entry. Independent lifecycle regressions cover these limits. This new
credit policy has no native variant acceptance and is not installed
in the preserved ordinary trial's older server binary.

The fresh run later lost one life during an attempted descent, triggering a
native solo upper checkpoint reset at66 kills/1death and sceneEpoch3. Lower
clear remained earned. A supported entrance-ramp climb then reached the bottom
cohort; a real Striker earned sq_bottom and71 total kills. The measured
`tools/input_examples/routes/undying_mind_upper_bottom_floor.json` subsequently
passed guarded replay from the known upper approach. The compact fresh-run
witness distinguishes these later states from its earlier65/0 sensor milestone.

The checkpoint recovery then rebuilt bottom, bottom_1 and stair_a/b/c/d
through real close Minotaur attacks and rifle kills, reaching 82 kills and
one death. The successful native wall detour uses south/east backtracking
near [-453,-879,-198], then north/east serpentine steps to the higher floor
near [-414.536,-833.973,-187.759]. Three upper majors remain; Cyclops, final
boss, results and rewards are still open. The earlier failed upper-stairs
memory replay was not retried or weakened.

The later authored top approach passed in Current200, but native movement
entered Current88 before the upper clear. Attempting to return to a previously
measured map25 floor while its collision was unloaded failed after one write;
the journal and independent falling-player read are retained in the compact
trial4 witness. No write was repeated and native Return-to-Orbit recovered
the client. This run remains partial acceptance. Known-floor routes now declare
`required_loaded_bubble`, checked before position or view writes; past floor
measurements alone do not establish support in another admitted scene.

Fresh ordinary attempt 5 re-earned the lower clear at 57 kills and zero deaths,
then crossed native Current104→200 with 226 loaded sensors and zero pending
initial or update flags. Actual Striker attacks and rifle fire cleared both
bottom groups, every stair group and all three upper majors. The final stair
Hob was exposed by a short native southeast detour, reduced to 72% by real
shots, then received one guarded positive 5% body precondition before an actual
rifle attack earned kill 76. Native phase advanced to `cyclops`.

The decoded map25 terrain candidate passed one guarded relocation in loaded
Current200 and supported ordinary movement. The reusable route
`tools/input_examples/routes/undying_mind_upper_major_floor.json` retains the
source-residency guard. Its earlier posture rejection made no memory write.
The [attempt 5 witness](../captures/rpcs3/analysis/20261008-strike-trials/undying-trial5-native-progress.json)
separates floor qualification from subsequent actual kills.

The earlier attempt5 Cyclops failure is resolved in integrated server10c4.
The fixed combatant identity is the placed initializer's +10 value, with native
sentinel fallback to the base AI interface +04: Cyclops4a7bc317, Taken
Necromancer177e24da and Mind98628da9. Native C12 victim +10 separately joins
the exact placed member bffbe674 for the Cyclops. The scoped special terminal
policy requires the selected attacker, exact actor/member, native unit-kind
fields, active authority and a prior live bound vitality witness before a
coalesced retiredzero getter can complete this fixed actor. Ordinary cleanup
retirement remains insufficient, and universal statistics classification is
unchanged.

Fresh ordinary attempt6 on server10c4/source7822 earned the lower clear and
all seven upper resident squads with actual rifle and close Striker attacks,
validated loaded-scene hops, bounded player assists and single strictly positive
enemy body preconditions. A real Cyclops rifle burst produced same-generation
body14/boundWitness before one positive1%body-only operation and actual lethal
fire. The accepted actor then reported killReported, a contextual retired-death
witness and body0/retiredtrue; upperCleared is true and phase advanced to travel
at69kills/0deaths. The [dated trial6 witness](../captures/rpcs3/analysis/20261008-strike-trials/undying-trial6-native-progress.json)
separates this acceptance from earlier first-upper milestones. The
[exact terminal/getter slice](../captures/rpcs3/analysis/20261008-strike-trials/undying-trial6-cyclops-terminal-order.json)
retains native generation1 seed, prior seq6, typed owned terminal and final seq8.
Independent decoding proves tags606/2279/180 and C12 preceding final C06 by
0.129783392seconds. The special terminal does not add a universal statistics
kill.

Actual native movement subsequently crossed Current200→88; boss-entry and
bossTrigger are earned with132loaded sensors and zero pending flags. A distinct
authored entrance-spawn hop passed strict guards. The interior authored spawn
candidate made one write but failed exact vertical settling; native movement
later found supported lower floor there, which remains an enclosed alcove and
is not a validated combat shortcut. The same run subsequently returned to Orbit
with the native inactivity message at69kills/0deaths. Sixteen measured corridor
legs of5.25–6.56m and the following visual movement/turns did not prevent that
return. Both player helpers stopped on unchanged camera/lifetime guards. The
[inactivity witness](../captures/rpcs3/analysis/20261008-strike-trials/undying-trial6-inactivity.json)
retains native departure, actual inputs and partial state. Final entry defenders,
Mind, results and rewards remain open; this run is stopped and supplies no saved
Director checkpoint.

The native inactivity rule requires both digital-change and stick-category
feedback. Genuine Square reload held for1.5seconds plus ordinary stick movement
advanced both categories and the combined clock in a fresh guarded sample; the
[safe-spawn feedback witness](../captures/rpcs3/analysis/20261009-undying-replay/safe-spawn-input-feedback.json)
retains that qualification and the preceding readiness-race rejection. Combat
intervals now include those useful inputs and renewed read-only feedback checks.
This does not establish a long-duration prevention guarantee or write watchdog
clocks.

Fresh ordinary attempt7 on the unchanged10c4/source7822 earned all lower waves
and one actual Hydra death after a single positive5% body precondition. Ordinary
movement crossed104→200, where226sensors loaded with zero initial or update
pending flags. The [lower and Current200 witness](../captures/rpcs3/analysis/20261009-undying-replay/lower-and-current200.json)
marks upper combat as open at that boundary. The later
[upper and Cyclops witness](../captures/rpcs3/analysis/20261009-undying-replay/upper-and-cyclops.json)
retains all seven earned resident cohorts at74kills/0deaths, a raw generation1
seed, actual rifle body14 witness, one positive1% Cyclops body operation and
actual lethal fire. Typed owned terminal precedes final retiredzero getter by
0.344452seconds; native upperCleared/travel is accepted and the universal kill
statistic remains74.

Ordinary movement then crossed200→88 with132loaded sensors and no pending
flags. A single approved collision-face hop passed strict guards, but subsequent
live scene motion displaced the player onto lower floor. Fresh owned physics,
playable camera and useful digital/stick input remain valid; the
[bounded candidate witness](../captures/rpcs3/analysis/20261009-undying-replay/current88-collision-candidate.json)
preserves the compressed-mesh standing-clearance limit and does not claim a
stable open platform. Actual entry combat is underway from the recovered native
floor. Entry clear, Mind, results and rewards remain open.

Attempt5's native inactivity return remains a separate partial run. Its tiny
stick pulses and short reload commands did not establish both-category feedback.
Both old player helpers stopped on unchanged camera/lifetime guards at that
return. No saved Director checkpoint or synthetic mission-state write was created.

Fresh ordinary attempt7 earned all three Hypogeum entry cohorts at84kills and
zero deaths, then an actual boss-start trigger. A single collision-backed
inclined-face relocation in loadedCurrent88 passed strict route guards;
independent supported movement and actual close rifle damage established the
boss-facing firing position. Standing-clearance limits remain preserved in
[the ramp receipt](../captures/rpcs3/analysis/20261009-undying-replay/boss-ramp-collision-candidate.json).

The Mind then received three separate guarded positive body-only stages
(.74, .41, .01), with every other pool preserved at each write. Actual rifle
damage crossed native vitality11→10 and6→5. Read-only squad discovery verified
16 resolved reinforcements at the first gate and18 at the second, before the
final positive1% stage and actual close lethal rifle attack. Native body stores
became zero, the owned ordinary terminal was reported, and getter277 retired
with zero body. The counter reached89kills/0deaths.

Frozen10c4 nevertheless leaves bossDefeated/completed false because its
ordinary terminal path excludes coalesced retired zero. The
[raw health-gate and terminal fixture](../captures/rpcs3/analysis/20261009-undying-replay/mind-health-gates-terminal-getters.json)
retains generation1 seed, prior live body14 and1, both health-gate getters,
the selected player's actual C12 and final C06 .514050seconds later, full
persisted state, native reinforcement rosters and all three positive journals.
Independent native schema decoding confirms ordinary AI flags, exact combatant
98628da9 and placed membera1c3e84c. The proposed shared fix requires that
intermediate current-generation live witness already exist when the exact
owned typed terminal arrives. That fix passed focused production completion/reward checks, full BAP/game
and staticcheck on accepted server24cf/source563fe. The
[accepted terminal rule](fixed-actor-terminal-admission.md) retains the exact
preterminal-witness and one-shot limits. Fresh native replay on that exact
build remains open. This is an actual boss-death witness with completion blocked, not a
strike E2E pass; durable rewards, results and return to Orbit remain open.

## Native ordinary acceptance

Ordinary Director303 is accepted through assisted real gameplay, actual Mind death, populated Results and settled Orbit. Fresh trial8 on server `24cf076d8401e17bbf911c43c987227b7be2d3a9056199eca14aa3c89bd5ef95` completed all lower and upper cohorts, the scoped Cyclops terminal, eleven entry defenders and the boss. Final Results showed84 kills,0 assists,3 precision kills and two populated reward tiles. One completion award persisted; ordinary held Triangle4s returned to Orbit, cleared both deferred rewards and delivered each awarded item exactly once, with no pending mission effects or foreign-key errors.

The real intermediate body14 and body1 getters preceded the owned exact ordinary Mind terminal; retired body0 then completed the mission. Mind received one positive1% body-only operation followed by real primary fire in this final check. Earlier trial7 actual health gates and native reinforcement allocation remain accepted; they were not rehearsed again for this completion repair. Player vitality/ammo/Striker, known supporting-floor travel and positive enemy-body assistance are disclosed in the compact [native completion receipt](../captures/rpcs3/analysis/20261009-undying-replay/trial8-native-completion-rewards-orbit.json). No mission, quota, sensor or completion state was written. Taken/quest/mode variants retain static coverage only.
