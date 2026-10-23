# Venus strike reconstruction

These are implementation contracts in progress, not native acceptance claims.
The installed PS3 scope contains Nexus, original Winter's Run, Taken Winter's
Run and Echo Chamber. Later Nexus remakes are outside that scope.

## Intended behavior from guides

Nexus starts through Ishtar Commons and N/GEN Branch. Three required Servitors
gate the first fight; ordinary approach enemies are not all mandatory. Travel
continues through Dig Site 4 to the Nexus. Clearing the arena's Minotaurs admits
Sekrion. His rotating shield is a native actor mechanic; Vex reinforcement
policy must coexist with boss damage and terminal death. The upper approach
ledge has a recurring Minotaur hazard. Completion must follow Sekrion's actual
death, including if other enemies remain.
[Reference walkthrough](https://www.destinypedia.com/The_Nexus/Walkthrough).

Original Winter's Run travels from Headlands through Ember Caves/Winter's Lair.
At the Cinders, the Ghost gate interaction starts three Vex defense waves; their
completion opens the route. Ash Coves has optional Pikes and a later pair of
Hydras. The final area must be cleared before Aksor's cell releases him. His
fight includes reinforcements with later Captains and Stealth Vandals. The Taken
variant changes the later travel enemies and final boss to Nixis, whose
reinforcements involve Blights. Do not reuse Aksor's cell behavior for Nixis.
[Reference walkthrough](https://www.destinypedia.com/Winter%27s_Run/Walkthrough).

## Package identities

| Variant | Authored identifier | Scenario |
| --- | --- | --- |
| Nexus | `venus_portal_1` | `80fe00bf` |
| Winter's Run | `venus_portal_2` | `80fe00e1` |
| Taken Winter's Run | `venus_portal_2_redux` | `80fe61a0` |
| Echo Chamber | `strike_tracker` | `80fe014b` |

The shared Venus world scenario is `80ff42f4`. Director identities and alias
categories come from
`captures/ps3/analysis/20261008-strike-inventory/activity-matrix.json`.
Nexus and original Winter's Run now have scoped controller/candidate joins and
native boss damage-response decoding. Echo Chamber has a core completion and
reward pass; later wall/phase behavior remains incomplete. Guide descriptions establish intended encounter
structure; they do not establish sensor IDs or precise remote-server timers.

## Required behavior checks

- Retried or reordered observations must not double-count a Servitor or wave.
- A temporarily unloaded squad is not a cleared squad; zero populations before
  first admission cannot advance gates.
- Optional approach kills must not substitute for required enemies.
- Gate interaction completion and wave completion remain separate facts.
- Wipes must restore the encounter's blocking doors, controllers and populations
  together, while cleared earlier encounters stay complete.
- Boss terminal death must complete exactly once, even if a health update jumps
  across reinforcement thresholds or arrives after a deferred population report.
- Same-mission transport replacement must retain progress and current authority.
- Rewards/results/orbit require their own verification after the terminal kill.

## Nexus implementation and evidence

The initial implementation is in `nexus.go`, `nexus_population.go` and the
`game` Nexus script. Its compact authored bindings are retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/nexus-bindings.json`.
Mission registry `0a302429` spans separate objects/scenes: N/GEN map7,
Dig Site4 map5 and Nexus map27. This shared registry does not erase scene scope.
Sekrion has fixed actor41, squad40 and native C12 combat identity `04d9ce0e`.
The independent initializer+10 producer join is retained in
`captures/ps3/analysis/20261008-strike-inventory/fixed-actor-identity-initializers.json`;
adjacent initializer+14 is not the terminal identity.
The fixed category has zero dynamic squad quota, avoiding a duplicate boss.

N/GEN has eight possible Servitor squad controllers; the server requests three,
with one first and two after it. This normal-strike pacing follows
[Gamer Guides](https://www.gamerguides.com/destiny/guide/walkthrough/venus/the-nexus/the-nexus)
and [TrueAchievements](https://www.trueachievements.com/game/destiny/walkthrough/13).
The [Prima guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/venus/strike-the-nexus)
describes sequential waves instead, so variant-dependent pacing remains a
research question. Candidate-array lengths never define requested populations.

Authored AI geometry distinguishes the arena center (selector2/policy1),
arena perimeter (selector4/policy2), reinforcement regions (selector3/policy3)
and upper ledge (selector1/policy0). Guards and boss use those separate routes.
The implementation currently has two conservative health-triggered add rounds;
these thresholds are reconstruction, not recovered retail constants. Optional
N/GEN and Dig Site populations now use their authored categories/routes. The
ledge monitor admits one live enforcer and schedules a replacement 30 seconds
after a witnessed clear while occupied. That interval is an explicit
reconstruction; empty-monitor all-matched values do not mean occupancy.

The first native trial used map10 with the native default spawn group and
confirmed playable arrival in **Ishtar Cliffs**, not Commons. The corrected
Commons insertion is map15/scene120, now confirmed by native Nav Mode and
first-person spawn with the default group. The destination map graph now joins all 29 Venus maps to their exact
`808003de` player-spawn tables. The reusable decoder is
`tools/package_destination_map.py`; the complete join is in
`captures/ps3/analysis/20261008-strike-inventory/map-81004002-spawns.json`.
The Commons default agrees with native arrival within two centimeters. Its
N/GEN-side group `531cd6a3` also provided a guarded, physically stable landing.
This membership comes from destination map containers, independently of the
scenario sensor-placement branch. Unknown spawn groups are not guessed from
scenario+1c/+20 (shared across Venus missions).

Static behavior checks cover mandatory cohorts, stale generations, irrelevant
kills, completion once with optional enemies remaining, transport replacement,
checkpoint retry and arena re-entry. Native admission is confirmed, but the first trial exposed a wrong initial
area and hidden objective presentation. Initial objectives now use phase3 and
the exact authored activity points from config80fec456, retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/nexus-activity-points.json`.
Corrected Commons arrival and visible objective/waypoint are confirmed in
`captures/rpcs3/analysis/20261008-strike-trials/nexus/admission.json` and its
adjacent screenshot. Door direction, enemy placement, terminal rewards and
results remain separate acceptance milestones. Cross-bubble relocation directly to an
AI polygon fell through unloaded collision; these points require a loaded-area
approach and cannot be treated as validated landings.

The later paired native N/GEN spawn also settled on collision, and ordinary
movement reached its exterior approach, but Current remained Commons120 with
Requested56. Target resources were ready while the native spatial handoff
stayed at1. This distinguishes a usable landing from an accepted crossing.
The selected transition-record float is not yet a proved gate distance.
The trial ended in a native runtime stall before any required kill; its compact
scope is retained in
`captures/rpcs3/analysis/20261008-strike-trials/nexus/commons-ngen-traversal.json`.

The later ordinary Nexus7 on reviewed24cf independently re-admitted Commons120
with173 initialized sensors and qualified real input-clock feedback. Replaying
the measured exterior point near[-270,-344,20.76] physically settled but showed
TURN BACK and caused native Misadventure death; it is rejected for reusable
travel. Normal respawn and the authored Commons group531cd6a3 were requalified.
A close east surface near[-301,-346] and nearby south foliage blocked a bounded
survey without an interaction prompt. Their exact physical/portal identities
remain under review; the separate logical N/GEN end-door is not an entry toggle.
See `captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-admission-and-entry-door-probe.json`.

A later ordinary controller survey found the southern vegetation corridor through
x≈−313, from y≈−349 to y≈−374. The final source-side floor supported stationary
ownership and guarded lateral movement. The orange double door remained closed, but a later actual eastward survey found
the open pipe corridor beside it and earned Current120→56 twice. The closed door
is a side feature and required no toggle. Turning north from the eastern corridor
entered the Servitor encounter, with103 initialized sensors and one required
Servitor visible. The selected spatial cohort names spawn531cd6a3 and N/GEN map7;
its geometric portal role remains unproved. The source-only measured floor is
recorded in `tools/input_examples/routes/nexus_commons_southern_approach.json`;
`nexus_commons_ngen_boundary.json` composes bounded eastward inputs, merging
two observed forward chunks to meet the four-action observation limit. Both JSON
teleports/composed replays have parser validation only; changed timing is unexecuted. See
`captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-ngen-entry.json`.

The first required Servitor then died from actual primary fire after guarded
positive body preconditioning. Native membership fell1→0 and persisted kills
increased1, but the game gate remained0/3 because its squad observation lacked
a native generation. Independent raw decoding found the actual re-entry
generation2/sequence1 seed; the server rejected it behind the preceding cohort
sequence39 before caching. The final genuine quota record atsequence103 omitted
generation. The general cohort-scoped ingestion fix now passes independent raw
packet regressions and ordinary Nexus8 native re-entry; no stale quota or
synthetic generation was credited. An independent post-kill getter also
read nativegeneration2, separately from the received seed. The compact
[first-kill proof](../captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh7-first-servitor-kill-and-generation-blocker.json)
retains positive body preconditioning, real attacks, membership, packet records
and unchanged gate state.

Ordinary Director306 now has an assisted solo gameplay, completion, results and
reward-delivery pass on server `3a4e5c28`/source `eba29422`. Nexus8 earned all
three actual Servitor deaths, the real56→40 and40→216 boundaries, six required
arena guard deaths, both reconstructed health-triggered add rounds and Sekrion's
typed terminal with a matching retired-zero witness. Final statistics were
14kills/0deaths/3precision. Native reward tiles and Mission Summary rendered;
one immutable completion receipt delivered Cydonia-AR3 and Agema Type0 to the
backpack, with no pending awards, effects or foreign-key errors. Settled Orbit
was reached through the native inactivity dialog after the bounded duration
assist restored its original value. Manual results Continue exit remains
unverified; no unassisted, full-health, fireteam or variant runtime pass is
claimed. Exact assists, failed-hop qualifications and proof hashes are retained
in `captures/rpcs3/analysis/20261009-strike-trials/nexus/fresh8-completion-results-and-rewards.json`.
The loaded40 measured cave approach and physical east crossing passed as
`tools/input_examples/routes/nexus_dig_site_arena_boundary.json`.
The measured N/GEN north-exit chunks are preserved separately in
`tools/input_examples/routes/nexus_ngen_dig_site_boundary.json`; that composed
teleport/input route has parser validation only.


### 2026-10-16 ordinary traversal coverage repair

The ordinary Nexus audit found two omitted private traversal populations: all
five upper N/GEN squads in registry `97438d09` and the four entrance-cave Goblin
squads in `9cf47ad5`. Their sensor registrations were retained, but the serving
mission candidate catalog and positive demand omitted them. The
[source contract](../captures/ps3/analysis/20261016-nexus-traversal/source-contract.json)
was independently regenerated after signed-manifest selection and SHA1 checks
of 34 tags/eight compressed blocks. It records exact controller/candidate
bindings, named shock-rifle/blade choices, available AI routes and firing areas.

The five upper cohorts now activate after the earned third Servitor, with
finite reconstructed demand4/1/1/1/3 (rifle/rifle/Shank/Shank/blade). Four separate
cave Goblin cohorts request one each when map27 arrives. Source routes and
categories are exact; assignments and counts are explicit reconstruction,
supported by the [2014 ordinary walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-03-venus-26/strike-04-the-nexus/).
They do not add mandatory clears or select alternate candidate tiers, larger
arena-wave variants, extra Servitors or warpstorm helpers. Cave geometry is
above the drop and distinct from the boss arena. These AI coordinates are not
qualified player landing floors.

Current-generation optional clears survive unload; unfinished upper/Dig Site/
cave cohorts can reconstruct on re-entry while the Servitor gate remains
earned. Boss completion retires the optional cave demand. Focused source/adapter/
script checks preserve the three-Servitor, six-guard, fixed-boss, enforcer,
retirement, fast-health and retry contracts.

The [native review](../captures/ps3/analysis/20261016-nexus-traversal/native-review.json)
verified all five upper cohorts allocating4/1/1/1/3 members, moving and attacking.
Three actual Striker super kills cleared the melee cohort; one primary Shank kill
cleared a second cohort. Original native incident bodies match the four persisted
kill facts, with earned statistics7→11 kills and zero deaths. Player vitality/
super assistance, a guarded source player-floor relocation and camera-assisted
Shank aiming were disclosed. The [earned continuation](../captures/ps3/analysis/20261016-nexus-traversal/earned-continuation/README.md)
first reproduced the earlier complete4,431-event Snapshot exactly, then resumed
only its real post-third-Servitor prefix. No clear or statistic was invented.

All five reviewed Commons ambient rows also have original positive native C06
allocation feedback in a separate fresh ordinary launch; no owned ambient kill
is claimed. The N/GEN exit could not pass the unchanged posture/physics guard
under incoming fire. Neither failed route began a position write. Cave allocation/
damage and a new native reentry check remain unverified; source/route/catalog and
offline lifecycle checks cover those groups. The previous assisted ordinary Nexus
completion remains separate evidence. See the
[repair log](../progress_logs/2026-10-16-nexus-populations/README.md).


## Original Winter's Run implementation

Resource identities must use the authored scenario-header integers, without
byte reversal: original Winter Primary `3fdd058e`, Taken Winter Primary
`9086f7ae`, and shared Venus World `e24950ec`. The first ordinary Winter trial
returned native error `lime` before any Current scene admission while the
server published swapped checksums. The factories are corrected; an independent
catalog-provenance regression covers all installed Winter aliases. The corrected
ordinary307 now admits native scenes160/24/72/184/48 and the Cinders opening
population. Guarded measured travel, bounded player assists and actual combat
are disclosed in the
[admission evidence](../captures/rpcs3/analysis/20261008-strike-trials/winter/corrected-admission-travel.json).
The corrected ordinary run now has native Ghost acknowledgment, all three
defense waves, the earned door opening and Current48→8 Ash Coves crossing.
Aksor and terminal rewards remain separate acceptance gaps.

`winters_run.go`, its population file, and the game script implement the
ordinary node307 scenario, with exact-node factories for Nightfall86 and
playlist316. Nexus likewise covers ordinary306, Nightfall85 and playlist315.
Alias tests preserve each installed hash, level, completion identity and retry
selection; these aliases do not have separate native trials. The private
registries are Winter's Lair `53061783` (map23), Cinders
`95ea1a17` (map6), Ash Coves `27ae5a6d` (map1), and Aksor's arena
`b51c3dae` (map22). Global mission objectives
belong to `8f025a50`; the shared player/lifetime registry is `4786c0e0`.
The terminal's placed token is `aee9ac74`. Initial enemy clearance enables the
terminal; an actual interaction starts Minotaur/Goblin, Hobgoblin/Goblin, then
Hydra/Harpy waves. The last wave requests two Hydras. Each wave requires its own
acknowledged cohort, and later-wave observations cannot pre-clear it.

The arena has initial enemies and a separate reinforcement gate. Its summon
trigger is latched so entering the release area early cannot soft-lock the
strike. Aksor uses fixed actor2/squad1, category `2deffd64`, native combat identity
`aaa2c1f3`, and zero dynamic demand for that category. Checkpoint retry restarts
the current private encounter and retains a completed Ghost defense. Backtracking
retires old reinforcement cohorts before reconstructing the arena. Actual Aksor
terminal death completes once even when support enemies remain.

Winter's Lair populations are admitted before the Cinders gate; Ash Coves
populations are admitted after it. Neither optional route cohort blocks the
next objective. The scoped AI policy rows distinguish these areas, preventing
a same-destination controller from being activated in the wrong scene.

The normal-mode implementation excludes the guide's Heroic/Epic-only sub-30%
Captain escalation. Its population counts and two health-triggered support
rounds are reconstruction policy. The earned dock door's physical motion
channel2 target1 now has visible opening and actual passage evidence. Aksor's
cell direction, release animation/immunity interval, travel Pikes and remaining
route remain acceptance/research gaps; this is not a full gameplay pass.
Activity-point coordinates are retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/winters-activity-points.json`.

The arena's `soul_coffin_prefab.o_soul_coffin` object is distinct from nearby
circular-door candidates on the lower reinforcement approach. Its config
`80fec51d` embeds physical template `80fe6099` at
(-570.129211,1068.235596,2.699881), with device component 12=`80fe60b3`.
Repeated map22 templates near(-607.957031,1059.784790,1.629869) include
`8100d2ae`, whose device component 4=`808c8f6f` has no named group override
joining it to the coffin. Exact screenshot-to-template matching and that
door's motion polarity remain unresolved. Opening the coffin is therefore
not a supported remedy for the observed circular-door obstruction. Source
spans and package block provenance are retained in
`captures/ps3/analysis/20261009-winter-door/winters-run-arena-coffin-placement.json`.

Aksor entity `80fe60ae` and Sekrion entity `80fe1d77` each have native base vitality
15000 and a body section `6dfe676d` with a decreasing-zero death response
`80802375`. Neither vitality profile contains intermediate body-health gates or
shield sections. This does not remove Sekrion's native rotating shield or prove
Aksor's scripted release semantics. Typed evidence is in
`captures/ps3/analysis/20261008-strike-inventory/venus/boss-damage-profiles.json`.

Ordinary307 fresh5 earned all four Cinders opening cohorts and all three defense
waves with 36 actual primary kills. The filtered terminal displayed Deploy
Ghost, and an ordinary Square hold produced the native acknowledgment. A normal
travel death/respawn preserved the earned gate; subsequent actual cave walking
and one ordinary jump committed Current8 and displayed Ash Coves. All97 loaded
sensors were initialized. Guarded travel, bounded player vitality/ammunition
assistance and audited strictly positive1% enemy body preconditioning are
disclosed in
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh5-cinders-clear-and-ghost.json`
and `fresh5-earned-door-and-ash-boundary.json` beside it. The reusable measured
boundary is `tools/input_examples/routes/winters_run_dock_to_ash_boundary.json`;
its controller chunk is accepted, but the newly prepared guarded replay has
not been repeated. Failed earlier candidate hops and the northern detour fall
are retained separately and do not establish safe routes. Arena arrival, actual
Aksor terminal death, results/rewards and Orbit remain pending.


## Taken Winter's Run

`winters_run_taken.go` and its separate game script use installed scenario
`80fe61a0`, identifier `venus_portal_2_redux`, rather than the original Aksor
mission. The mission registry is `cdf2d9b1`; Cinders, Winter's Lair, Ash Coves
and arena registries are `be11abb8`, `303a4fc4`, `bf405526` and `d2503051`.
Its mixed Fallen/Taken opening, three Taken defense waves, Taken arena
reinforcements and Nixis support rounds use their own authored candidates.
Counts, group admission, support thresholds and AI route assignment remain
explicit reconstruction policy.

Nixis uses fixed actor64/squad63, member `2deffd64`, entity `80fece1c` and placed
combat identity `c4827a4a`. The original Aksor actor39 stays inactive. Native
damage component `80fece47` supplies base vitality15000 and a decreasing-zero
body death response; no intermediate body threshold or immunity section was
found. The giant entrance blight is enabled before summoning and removed when
Nixis is admitted. Authored smaller blight/polyp objects accompany travel and
reconstructed boss support. Native AI still owns Nixis's intrinsic attacks.
The [walkthrough](https://www.destinypedia.com/Winter%27s_Run/Walkthrough)
corroborates the giant blight entrance and smaller reinforcement blights.

Normal arena reentry retains Nixis and earned cohort clears; checkpoint retry
resets the current encounter. Completion requires the distinct boss's actual
terminal evidence and produces the Taken mission's results. Static behavior
and native binding checks pass; this remix has no separate gameplay pass.
Per the current user scope, ordinary Aksor is the native validation target for
the Winter's Run strike name. Exact alias/checkpoint identities are tested for
nodes88/328/337, with public manifest activity levels42/41/36 corroborating
those exact hashes. These levels do not decode native rank requirements.
Evidence is retained in `captures/ps3/analysis/20261008-strike-inventory/venus/taken-winter-contracts.json`,
`taken-winter-points.json` and `taken-winter-variant-descriptions.json` in the
same directory.


## Echo Chamber implementation and current limit

The [second offline pass](../progress_logs/2026-10-22-strike-second-pass/echo-chamber/README.md)
preserves the F11 handle and finite intro history during a classified cancellable
checkpoint proposal, including queued refreshes. The existing checkpoint target
provides the classification. Committed native Reset owns cold zero and retry
retires the intro; historical targetless interruption keeps its stop/restore
policy. Actual typed death/respawn input and selected writes exercise this
distinction, without establishing audible playback.

Three source-backed narration controllers now use earned events:
`de6a20d5:F5:2` after the second southern deposit, F5:6 after the northern deposit,
and F5:7 on earned tracker entrance before the initial Harpies are cleared.
Both retained2015 recordings support the order. Finer barrier/exit/entrance-volume
callbacks and exact recorded version/difficulty remain unverified. Native
alternatives and action delays are unchanged. The complete scoped family census
supplies no new ordinary population activation predicate.

Physical device wire order depends on the sensor family. Nexus and both
Winter adapters move object devices with family-4 channel 2. Sunless Cell,
Shield Brothers and Echo Chamber move named device controllers with family-22
channel 0; controller channel 1 preserves the separate powered state. Both
movement routes reach native device `+0x3f0`. The exact controller mapping is
documented in `captures/ps3/analysis/20261008-strike-inventory/saber-component-contracts.json`.
Initialization and close/open retry tests preserve revisions and independent
channels. This establishes routing, while each device's open polarity still
requires native validation.

`echo_chamber.go`, its population adapter and the game script now bind the
ordinary installed `strike_tracker` scenario `80fe014b`. The player/lifetime
registry is `4786c0e0`; mission objectives are `14d36b1a`. The route is Waking
Ruins map28, Campus9 map21, Endless Steps map13 and Echo Chamber map25.
The three Campus9 gates use private registry `8e24a7e8`, the final travel gate
uses `ebdaafc6` and door registry `2b7394fe`, and the arena uses `9a907e17`.
The first of each gate's permitted charge locations is deterministic policy,
not a recovered retail selection algorithm. Cohort counts likewise remain
explicit reconstruction policy.

Echo's retained2015 footage supports completed-southern travel off, completed-
Steps travel off and arena rearm. The earlier360s plain bar follows the explicit
Reach the Endless Steps objective at350s, so it belongs to already-earned
travel. Serving that objective targets F16 map13 while Campus Current is21;
effective HUD state alone does not establish an original B0 toggle. The former
460s carry-off inference is withdrawn: its icon site is washed out by bright
sky/bloom, while459.5/460.5 show the skull during the same uninterrupted north
carry. No finer carry-phase switch is proved by those frames. Steps F29:115–121
bind lower/upper/entry/gate/ammo/cave volumes, all map13, but original restriction
actions, precise planes and installed-version parity remain unrecovered. No
new region toggle or lifetime correction follows. See the
[contrast and phase correction](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/echo-carry-boundary-followup.json)
and [bounded source review](../progress_logs/2026-10-17-darkness-implementation/strikes/retail-boundary-current-addendum.md).

Campus9's two charge guards gate initial charge admission. The script requires
current-generation, current-revision native deposit acknowledgement for each
barrier, then the Endless Steps deposit and initial arena charge. A forced
active authority echo, stale revision, unrelated deposit or disappeared pickup
cannot advance the route. Restorative Mind uses fixed actor7/squad6, category
`57299360` and combat identity `eee69b93`; its dynamic squad demand is zero.
Terminal completion uses the shared typed fixed-actor proof and matching current
lifetime vitality witness, independently of optional enemies. The ordinary
coalesced-retirement path requires a bound witness before the terminal. That
shared source path now has native Restorative Mind evidence from ordinary Echo12.

Physical
deposits start inactive; common projection arms only the current phase's socket
after a requested, current-generation attachment report identifies its carrier.
Boss admission retains holder `ho_boss_invulnerability` (`80fe7c48`), whose
damage component adds a priority99 section with zero damage scale. Charge
pickup/deposit and recovery now have the source and native evidence described
below. Core boss completion is accepted on the isolated finite-remover trial;
later wall rotation, retreat and add behavior remains incomplete.

Ordinary Echo12 on diagnostic server06b4 earned all three southern deposits,
the northern deposit, eight actual initial Harpy kills, the initial summon and
seven later combat deposits. Finite remover code60 retained command-graph
admission while real rifle fire reduced BODY1→0.9775449 without initial boss
conditioning; the command then retired at446 native ticks. Later closed-window
fire showed Immune with unchanged pools, overlapping holder restoration.
Disclosed positive BODY preconditions followed by real shots crossed2/3 and1/3,
then a final positive precondition and actual fire earned the boss terminal and
matching retired-zero witness. Native Results showed11 kills/0 deaths/6 precision.
One receipt delivered Cydonia-AR3 and Arihant Type1 once; actual Triangle held4s
returned to settled Orbit, with empty reward outbox and a clean foreign-key
check. The [compact completion proof](../captures/rpcs3/analysis/20261010-echo-finite-remover-native/completion-results-rewards-orbit.json)
retains exact assists, source/binary provenance, guard failures and teardown.

All29 controllable arena volumes stayed removed, preserving the independent
fall pit and transition. Both wall45/46 bindings were empty after the observed
health crossings; no retreat or add wave was observed or credited. Those retail
behaviors remain an implementation task. Earlier unowned Harpy cleanup and
fatal floor trials remain historical failures, not part of the accepted fight;
see [hazard reconstruction](echo-tracker-hazards.md). No unassisted, fireteam or
variant runtime pass is claimed.

Initial arena delivery now summons a shielded boss while keeping its first
combat charge reachable. Only an accepted later arena delivery opens the
reconstructed damage window. This selects the sequence described by the
[2015 Prima guide](https://primagames.com/news/destiny-taken-king-echo-chamber-strike-find-relics-beat-restorative-mind);
[Twinfinite's guide](https://twinfinite.net/general/destiny-ttk-how-to-unlock-and-beat-echo-chamber-strike/)
instead describes a brief initial damage opportunity. The selected policy is
reconstruction, and neither guide recovers the native timing. The separate
priority99 holder can conceal a natural intrinsic opening, so holder-blocked
shots cannot resolve that disagreement. The finite typed-remover qualification
and separate production20-second/code80 promotion are described in
`notes/echo-shield-ai-scheduling.md`.

The charge entity `80feae9d` has pickup component `80feaea9`
(`80802580`/`80802719`) and carry component `80feaeaa`
(`80802089`/`8080209b`). Pickup references child entities `80feaec0` and
`80feaec1`; the former contains two attached-effect components `80feaed0` and
`80feaed1`. Their outer definition identifier `3c18fbce` is generic and shared
with unrelated effects. Their actual embedded `8080255d` view is at `0x298`,
with identifier `811c9dc5` at `0x2ec`; it does not establish a charge-specific
`PlayerEffectFilterPredicate`. No filter using either unproven identifier is
enabled. The controller/point/boss joins are retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/echo-native-contracts.json`.

Restorative Mind's verified AI interface `80feab58` selects default graph107
in compiled resource `80ffb427`. Its named `boss_phase` input5 corresponds to
expression output52, writable slot19 on `80feab23`, with scalar component
`80feab43`. The default graph preserves conditions for phases0 through4;
phases0/1/2 have child action records, while phases3/4 have no children in that
branch. Action bytes alone do not establish vulnerability, following or
animation meanings. The compact phase slice is retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/echo-boss-ai-phase-contract.json`.

The default graph's `shield_application` sequence `80feac3b` dispatches
`80fead05` through event component `80feac97`. Its boss-identity conditional
attaches entity `80fead60`. Damage component `80fead96` adds kind1 shield
section `4542380a`, priority0, base vitality10000 and zero default damage
scale, with no damage rules. Effect component `80fead97` has embedded
`8080255d` identifier `1d3e3511`; `shield_remover` sequence `80feac3c` dispatches
an identifier-addressed action for that same value through `80fead06`.
Native80802906 publishes event8080299f. Adapter80aac39d resolves the effect
receiver to8080255d method13 /004a0e74: it requires payload identifier+8 to
equal the component identifier+54 and invokes00141538 to remove the attached
group when flag bit1 is clear. Adapter80aac39b supplies the separate method14
cleanup callback004a1024. The finite command now has admission, actual damage
and expiry evidence; exact modifier reapplication remains separate from the
server's explicit priority99 holder. The phase contract retains the resource
hashes, layouts, selected-package block verification and limits.

Native carry change `004d3d34` emits event `80802864` / GUID `fc154781`, with
charge, old carrier and new carrier EntityRefs. The boss exports a receiver
through weapon component `80feab29`: metadata selects
`80802207.handle_weapon_ownership_changed`, ordinal94. It is not a boss AI
follow callback. The sampled Titan definition `80a6a022` has no static export
for this event. Pickup input instead reaches player control interface
`808026ca` through `005734f8` / `002918e0`; `003787b4` wraps inner control
message `0x26` in `0x49`. Its later successful-pickup report remains unresolved.
The native pending-message lookup uses `01899d28[type]`; a guarded live read
joins message49 to object `01acb8e8` and method table `013e90d0`. Its consumers
reach `00381240` and `00381ec0`, but this does not establish a selected-account
report or a network transport. The local carrier-event iterator walks dynamic
unit-linked entries, so the absent static player export is not a complete
negative result. A real pickup/drop packet and sensor probe is prepared in
`tools/input_examples/routes/echo_chamber_pickup_probe.md`; the companion
`tools/rpcs3_carry_observe.py` records guarded native state for comparison,
without treating memory observations as server authorization.
The requested family4 value80800478 now has a proven generic attachment
meaning: HasParent and the full direct-parent character key. Carry getter
004d4fdc returns that same ENTITY+2c parent when pickup runtime+2b0 is nonzero.
The parent resolver uses the twenty handle slots from native001353d0, whose
root is DAT_01a1d714; the observer guards the unique slot and preserves the
64-bit character key as hex. See
`captures/ps3/analysis/20261008-strike-inventory/object-parent-sense-contract.json`.
Echo requests this value on identified carry objects, while shared strike
projection maps a reported key uniquely to the authoritative family12 roster.
The ordinary294 native pickup/drop/repickup probe now establishes the charge
witness. Six independent C06 reports alternate unattached/attached for the same
sensor `8e24a7e8:4:122`, generation1 and entity `01fb8065`, preserving parent
key `2000000011f35ec8` exactly. Settled native observations independently agree
on pickup runtime state0/1 and parent `ffffffff`/`64fb800b`. An immediate drop
sample preceded the later detach report; that asynchronous sample is retained
without claiming atomic memory/wire state. The two required charge guards were
actual rifle kills, assisted by bounded player vitality and disclosed nonlethal
enemy body preconditioning. Evidence:
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-carry-parent-cycle.json`
and native wire fixtures in `v2/internal/bap/testdata/echo_charge_parent_cycle.json`.

`authored_strike_carry.go` joins only declared pickups to their authored holder
filters and interactions. It checks requested report, enabled current object
generation, initialized scene and unique current full-key fireteam roster, then
publishes one family12 player-reference predicate. Drop, replacement, roster
loss, observation restart and inactive phases withdraw permission and advance
the native interaction revision. Ordinary effects preserve an already issued
revision instead of resetting the socket. Script delivery accepts a matching
issued inactive-authority acknowledgement even if the charge detaches earlier
in the same native C06 batch. Late acknowledgements after withdrawal cannot
pass current enabled generation/revision admission. Echo, SABER and Chalice
share this contract. Ordinary Echo's first socket now has native production
filter and acknowledgment proof: an actual two-second Square hold reported
socket125 generation2/revision5/Active=true, then withdrawal revision6/false.
Persisted southernGate advanced0→1. Managed pickups require explicit lifetime
replacement to consume their attached entity; ordinary disable retains it.
Earned Echo/SABER/Chalice deliveries now request Object Restart. A corrected
ordinary Echo trial independently repeated the actual deposit, advanced pickup
generation1→2, cleared its entity bindings and invalidated the old full entity
handle. First-person control returned without a recovery drop. The measured
socket approach and exact packet, native and DB proof are retained in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-managed-charge-retirement.json`.
The remaining deliveries, boss and complete strike end state are pending.
Evidence and limits are retained in
`captures/ps3/analysis/20261008-strike-inventory/venus/carry-report-path-contract.json`.

Echo's factories also retain node294/89/283/322 levels36/42/36/41 and exact
checkpoint identities under static checks. All four aliases are registered;
independent installed-manifest checks cover admission, completion, checksums
and exclusive Heroic322/Nightfall89 reward eligibility. Ordinary294 remains
the sole gameplay target under the current validation scope. Registration does
not establish native boss shielding, carry destruction replacement or a complete
strike end state; the twenty-second window remains reconstruction policy.

Echo's declared Campus and Steps checkpoint capabilities retain earned travel
before the next scene commits. Modern deaths interrupt only when production
qualifies `checkpointWipe:true`; current explicitly unrestricted travel sends
`checkpointWipe:false` and preserves the live attempt on ordinary respawn. Retry retains
completed southern gates and the northern delivery, reopens their route doors,
and enables only the next pending charge. Partial southern progress also restores
its already-open gates after reset or re-entry. Tracker keeps its existing arena
reset. Scene readiness and retries require the current epochs; a previous source
cannot rewind the next scene. The
[checkpoint regressions](../captures/rpcs3/analysis/20261009-echo-checkpoint-consistency/validation.json)
exercise the older classified-death compatibility path, admitted solo arming,
generated reset state and projected doors. They establish checkpoint capability,
not a modern wipe during an explicitly unrestricted travel interval. These are
production-path checks, not native Echo wipe acceptance
or evidence for the unrecovered intrinsic shield schedule.

The deposit entity `80feae9f` uses generic interaction runtime `808028db` through
component `80feaeba`. Its inherited availability dispatcher `005749e0` checks
the intrinsic predicate list at definition `+0xb8` using `00c0d92c`; that list
has zero predicates and succeeds. The external sensor filter still controls
which player can interact. Concrete activation `00c82594`/`00c82424` records
the activator, changes activation state and emits an event, without looking up
or consuming a charge. SABER deposit `80cc27d4` has the same empty predicate
list. A deposit acknowledgement alone therefore cannot prove carried-charge
ownership. The exact definition fields and native registration are preserved
in `captures/ps3/analysis/20261008-strike-inventory/venus/carry-deposit-interaction-contract.json`.

Echo's family-27 object monitor is runtime `808007cc`, with authority
`80800671` and sense `8080077e`. Native getter `00c12a48` counts entities in
its authored volume, optionally restricted by the authoritative family-33
filter. It transmits that count and an echoed authoritative 32-bit observation
identifier, without individual carrier identities. It therefore cannot alone
authorize a particular player's deposit. The native registration, layout and
consumer join are preserved in
`captures/ps3/analysis/20261008-strike-inventory/venus/echo-object-monitor-contract.json`.

Ordinary Echo native startup is playable in Waking Ruins224 while Ishtar
Cliffs80 preloads. A fresh timed probe kept camera4 and agreeing avatar caches
for53 seconds with spatial stage2 and target assets ready; ordinary look input
worked. The prior black state followed visible enemy damage, avatar loss and
death camera1. It does not justify a scene-commit or spatial-stage workaround.
Respawn recovery with pending preload remains unproved. Compact evidence:
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-loading-ready-block.json`.

A guarded landing at the Waking-side native Campus doorway spawn group
`f46be2ba` (`[245.6,-487,9.223]`) is physically stable in Current224. Actual
NE stick movement from that source pose committed Campus168 and admitted
its guards phase. The first native Campus C06 then exposed a server decoder
panic: family27 sense schema8080077e repeats its single scalar descriptor
twice, while the decoder indexed the flattened spans as separate descriptors.
The decoder now reuses the descriptor for each repeated group and retains
both fields. The independent 166-record native packet, exact counter values
and truncation checks are retained in
`v2/internal/bap/testdata/echo_campus_c06_initial.json` and its adjacent hex
fixture. Spawn and actual crossing evidence are in
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-campus-player-spawns.json`.
The corrected binary repeated the actual224→168 boundary, decoded all166
initial records, and stayed connected with camera4 and visible Find Arc Charge.
The Campus default native spawn is also a guarded stable landing in the already
committed area. Subsequent ordinary trials earned both guard rifle kills and
proved pickup/drop/repickup against native parent reports, as described above.
Production carry projection also reached native filter33:240 with exact
`808005f2` player reference `4786c0e0:12:5`, and socket125 retained revision5
after one real fall, observation withdrawal and repickup. All loaded sensors
were initialized. Native in-instance recovery retained both guard kills.
Compact recovery/projection proof:
`captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-carry-production-projection.json`.
The native inner Campus spawn is stable, but it does not establish a route to
the socket. The outer east cliff route fell and must not be reused as safe travel.

Three actual southern relic deliveries are now accepted in the same ordinary
Echo node294 probe8. Required guard final blows remain actual primary attacks
(kills2, deaths0); travel used guarded native/measured relocations and bounded
player vitality refresh. The upper second/third charge approaches physically
settled, showed prompts and earned native Square pickup/deposit observations.
The compact [southern delivery proof](../captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-southern-deliveries.json)
contains parent keys, C06 acknowledgement/withdrawal bodies and persisted gates.
The northern relic delivery is accepted below; arena mechanics, boss death and
results remain pending.

The draft arena reconstruction keeps one reachable charge route across each
closed twenty-second damage window, replaces only an unavailable current charge
and ends on actual boss death. Game-event tests cover timer/death races, stale
observations, lost-charge recovery and earned travel-gate retries. BAP policy
tests check the enabled charge and recovery command scope. The implementation
changes the named invulnerability holder without writing native boss_phase.
Intrinsic AI immunity may remain; passing these tests does not establish native
shield removal or boss damage acceptance.

The same probe8 accepted assisted Current104 arrival, complete sensor
initialization, native northern pickup and actual socket delivery. The native
Current commit replaced the physics component during one relocation verification;
the unverified receipt was retained and no write retry was made. Fresh read-only
ownership and normal movement established playable arrival. The northern
pickup candidate settled lower than requested; fresh physical pose and actual
Square established its measured floor.
[Compact northern proof](../captures/rpcs3/analysis/20261008-strike-trials/venus-dreadnaught/echo-northern-delivery.json)
retains these guard limitations, exact C15/C06 bodies and persisted progress.
At the user-requested CLI restart boundary, the owned emulator/server/helpers
were stopped cleanly. Saved state was Steps/travel, all three southern gates,
northernGate=true, two primary kills and zero deaths. Tracker/arena, boss damage
windows, actual boss death, rewards and orbit still lack acceptance.
