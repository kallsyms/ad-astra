# The Summoning Pits

The initial normal-strike implementation uses installed PS3 activity node304,
hash `0ca436da`, scenario `80d4c07f`, and the shared `moon_world` ambient service.
Ordinary node304 has native end-to-end acceptance. Same-scenario node83 (Nightfall level42)
and node313 (playlist level20) are registered with their exact Director
selections, authored initializers and checkpoint selection closures. They have
static startup and behavior coverage; separate native variant runs are outside
the requested acceptance scope.

The [Prima Signature guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/moon/strike-the-summoning-pits)
establishes the Hellmouth entrance, Ghost-operated gate, three main defense
waves with a late Wizard, lower-hall Ogre, and Phogoth arena. Its anti-camping
description includes entryway Thrall and a Shrieker. The
[Destinypedia walkthrough](https://www.destinypedia.com/The_Summoning_Pits/Walkthrough)
also describes the chained boss releasing after damage and finite reinforcements.
Exact counts, overlap and cadence are reconstructed server policy; the old
guide's level12 differs from installed node304's rank/manifest level10.

## Authored identities

The normalized runtime sensor catalog and compact candidate categories are
embedded under `v2/internal/bap/content/summoning-pits_*`. Their package export
retains all13 scene states, private/public ownership and independent squad
member categories. Native evidence is in
`captures/ps3/analysis/20261008-summoning-pits/encounter-contract.json`.

| Controller | Identity | Meaning |
| --- | --- | --- |
| Common lifetime | `4786c0e0:16:3` | Six authored phases, phase00 through phase05 |
| Gatehouse | slice96, state `351c788f` | Upper Citadel gate and defense squads |
| Gate Ghost | `c592553b:4:34` | Authored token `80296306`, separate filter33:38 |
| Gate locks | `c592553b:4:0..2` | Three separately placed rune devices |
| Boss arena | slice112, state `1f9487db` | Phogoth, balconies and reinforcements |
| Phogoth actor | `7ae7a451:2:5` | Fixed member `ogre`, hash `ce573cc0`, squad1:4 |
| Chains object | `7ae7a451:4:1` | Entity `80d4d5b0` |
| Chains passenger | `7ae7a451:37:62` | Source object4:1, attached actor2:5 |
| Anti-camp monitors | `7ae7a451:28:63..64` | Entry room volume58:174 and upper walkway58:175 |
| Anti-camp squads | `7ae7a451:1:36,37,40` | Separate entry pair, Shrieker and upper Hive categories |
| Lower-hall squads | `c592553b:1:12..13` | Optional postgate bouncer/Ogre and Hive groups |

Phogoth's candidate row in `80d5684b` supplies combatant name hash `faccfdb1`.
The independent member name is not the combat identity. Its damage component
`80d4d60b` has base vitality15000 and a zero-crossing death request; the parsed
body sections contain no additional immunity rule. The actor's placement and
native AI remain responsible for its attacks and chest weak point.

The boss uses one fixed actor with zero dynamic squad quota. A matching terminal
combat incident completes the encounter; allocation retirement, zero quota and
an unbound zero-vitality observation do not. Cleanup retires remaining arena
cohorts. Rewards and results use the shared durable activity completion path.

## Lifecycle and outstanding acceptance

The explicit script keeps gate progress across observer replacement and
ordinary scene return. A verified solo wipe reconstructs the encounter and
requires a fresh Ghost deployment or chained boss. One fireteam member's death
does not interrupt the shared state. Checkpoints reuse the ordinary owned
unload/rejoin service. No new diagnostic or replay flag is involved.

Native trials establish ordinary admission, Hellmouth insertion, Ghost
interaction and real Gatehouse combat through all three wave transitions.
The earned gate state alone did not establish physical passage: the old
channel0 target left the visible gate shut. Placement `808028fa` binds the
named map device `dg_uppercitadel_door`; its family4 argument channel2 drives
physical motion through native `005ba408`/`005e4840`. Trial6 proves the corrected
command opens the gate: ordinary forward input crossed its plane from the
measured Ghost floor to(-5.49,-130.16,-25.30). Family22 has a different wire
order, with channel0 selecting physical motion.

Trial5 wave3 `sq_wave_left03` consumed its quota without visible allocation or
a player-kill delta. Trial6 independently proves all six actors allocated;
native unowned combat lifecycle incidents606/1165 and606/1167 preceded quota
consumption and the server's zero-demand retirement. The server did not reset
their generation, demand or routing before native consumption. Their exact
Thrall subtype and cause of death remain under investigation; those incidents
are not claimed as player kills. The earlier compact partial proof is in
`captures/rpcs3/analysis/20261008-strike-trials/pits-trial5-earned-gate.json`.
Trial6 used bounded player health/super/reserve assists and strictly positive
body-only enemy vitality preconditioning, followed by actual attacks. Exact
native component guards, writes and real rifle-kill evidence are preserved in
`captures/rpcs3/analysis/20261008-strike-trials/pits-enemy-body-native-proof.json`.
Trial 6 preserved 20 real kills, 16 primary kills and one native Misadventure
death. The failed adjacent-map landing was not retried; actual respawn retained
the earned gate state. Route recovery later ended at the native inactivity
watchdog, and the owned client, server and assists were stopped. The compact
gate, re-entry and termination record is
`captures/rpcs3/analysis/20261008-strike-trials/pits-trial6-earned-gate.json`.
Trial7 on accepted typed-terminal server24cf independently earned the gate at17 actual kills/0deaths. A same-loadedCurrent96 authored lower spawn passed guarded relocation and ordinary movement, but did not establish the neighboringCurrent40 route. Its compact evidence is `captures/rpcs3/analysis/20261009-pits-replay/trial7-earned-gate-and-lower-exit.json`. Known postgate floor relocation and actual15.92m movement farther through the open gate are still route exploration, not boss acceptance.
Trial7 earned native Current96→40 through the western lower passage, with gate
progress retained and all135 loaded sensors settled without pending demand.
Actual short south/east movement around the Lower Citadel pillar then crossed
Current40→112. The named spatial joins constrain navigation; their points are
not floor or portal-plane evidence. The physical role of
`dg_portal2_door_rune` remains unproved and was not needed for this crossing.

Actual L1/R1 rifle damage produced generation1/body14, released Phogoth's
chains and activated the first reinforcement round. One authorized positive
body-only operation reduced its vitality to8%, preserving the other pool.
Further real rifle attacks produced body1, an owned exact terminal, then
retired body0 sequence43. The accepted preterminal witness rule is documented
in `notes/fixed-actor-terminal-admission.md`. Results displayed19 kills,
0 deaths and both reward tiles; actual held Triangle returned to settled Orbit,
and the two deferred rewards arrived once with no foreign-key errors. The
compact raw getter/terminal, completion, reward and teardown receipt is
`captures/rpcs3/analysis/20261009-pits-replay/trial7-native-completion-rewards-orbit.json`.
Bounded player health/reserve assists and a temporary diagnostic inactivity
duration were disclosed; the latter restored its original value before teardown.
Precise first-hit timing and reinforcement retail cadence remain open.
Ordinary completion does not establish retail parity for optional populations;
the later ordinary reconstruction and its narrower native limits follow below.

October16 ordinary population reconstruction adds the two guide-supported
lower-hall groups after the earned gate opens, and the three named anti-camp
groups during an admitted arena attempt. The own source registry, source hashes,
monitor volumes, independent candidate categories and AI routes are retained in
`captures/ps3/analysis/20261016-pits-populations/source-contract.json`.
Lower-hall selectors6/7 independently resolve the authored
`default_lowerhall_bouncer01` and `default_lowerhall_hive01` names. Anti-camp
selector20/row16 uses entry firing area41:157; selector21/row17 uses upper
areas41:165/159/166. Their assignment to the camping groups is reconstruction
from geometry; the original selector names and retail server script remain
unrecovered. Counts are explicit policy using candidate set0, not inferred
from category alternatives or unused bounty/variant squads.

Native family28 reports the popcount of participants intersecting its authored
volume. An empty filter may report AllMatched without any participant, so only
a positive count activates a camping group. Each group permits one live cohort;
its matching-generation quota clear starts an explicit30-second recurrence
while occupied. Repeated occupancy and duplicate clears preserve the deadline.
Leaving cancels future recurrence and permits existing enemies to pursue.
Observer replacement and respawn require fresh occupancy; arena unload, retry
and completion retire the old demand. Optional cohorts own no boss/travel gate.
Cold construction, source routing, lifecycle and shared deadline checks pass.
October16 native ordinary admission established all four new Moon map2 ambient
actors with independent movement. A disclosed optional-only continuation of
trial7's real17-kill preboss state established fresh entry monitor occupancy,
two entry attackers plus one Shrieker, and a real rifle kill with matching
generation2 consumed quota. The Knight pursued after the monitor became empty.
Standing below the upper volume correctly left its group inactive; positive
upper occupancy, full entry recurrence and lower-hall native combat remain
unverified. Actual solo death cleared camping observations and interrupted the
attempt; a subsequent retry was not tested. These changes preserve the earlier
accepted mandatory gate/boss/reward flow. Compact evidence and disclosed assists
are in `captures/rpcs3/analysis/20261016-pits-populations/`.

Fresh Director admission starts the strike again. The installed strike nodes
have no saved Director checkpoint reference. Within-run scene/wipe checkpoints
are separate: transport replacement retains in-memory authority, while a full
server restart currently cannot restore an admitted strike instance.

The authored family44 activity points now supply exact target positions and
map ordinals for phase3 objective presentation, including the intermediate
wormway route. See `captures/ps3/analysis/20261008-summoning-pits/activity-points.json`.
A white icon beside the health bar is not a navigation marker; verify actual
Ghost objectives in addition to server state.
