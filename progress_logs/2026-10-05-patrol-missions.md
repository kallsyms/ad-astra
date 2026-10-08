# 2026-10-05 Patrol mission investigation

Baseline: `c4bff44`. This concerns beacon missions, separately from free-roam
admission and ambient populations.

## Hardware reference located

`captures/ps3/traffic/20260730-222358/LOG` explicitly records a Cosmodrome
"vandal target killed" patrol from 23:15:18 to approximately 23:19:30.
Connection10 in its `decrypted/decrypted_bap.jsonl` contains the complete
primary objective lifecycle:

- Initial primary objective registry `0ec11855`; meta-objective32/12;
  `patrol_kill_vip_vandal0._player_objective`32/61.
- Steppes terminal registry `639c0b08`, family4 slots0–2. Frame14518 enables
  all three with dynamic arguments80802140,80802ba1,8080279a.
- Frame14719 meta-objective phase3 shows six destination beacon markers.
- World-stream client connection11 frame19776 event2805 carries token`b3bcbb79` and the terminal position;
  these independently match package config`80cc2fbd` descriptor+0x34 and
  its authored placement(-33.283695,-759.113708,4.883970), with a native interaction origin0.2 units above it.
- Frame19862 blocks terminals1/2 and clears the meta-objective;19924 blocks
  terminal0;20011 disables terminal0 and activates VIP objective61, required1, waypoint
  source alias`0ec11855:61:427`, position(400.908051,-710.779297,9.823293).
- Breach admission26047 carries registry`5f241e51` VIP squad5 demand[1],
  supporting squad6 demand[1,2], objective7 first policy row1. These are
  authored `sq_patrol_vip_vandal0` controllers, distinct from ambient squads.
- Client26206 is the terminal kill; server26210 sets completed1,26214 clears
  waypoints,26240 selects phase4,26284 returns phase0 and zero progress/goal.
  Frame26340 restores the offer meta-objective.

An offline inventory of all standard/merged tracked BAP exports plus the
existing locally decrypted September11 captures found this mission transition.
September11 also changes the meta-objective but did not change an individual
Patrol objective in the inspected exports. It is not a second completion proof.

## Static reconstruction

`tools/package_patrol_terminals.py` exports15 authored Cosmodrome terminals
from the registered package view. It retains registry/index/name/map ordinal,
interaction token, position and source config tag. The ambient
`patrol_beacons[]` object controllers are distinct from the primary
`patrol_terminal*._terminal` interaction controllers.

Native descriptor80802ba1 supplies the missing terminal dynamic argument:
boolean, sensor reference, biased5-bit enum, hash, signed32 and two floats.
Names remain conservative where consumer meaning is unresolved. One disposable
Go comparison reproduced the entire759-bit frame14518 terminal authority byte
for byte; the full-packet assertion was removed after running it.

The local Ghidra read-only project was inspected with the existing PS3 1.24
program (SHA256`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`).
Provenance: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The first reference search did not identify the terminal argument consumer;
no semantic naming claim is based on adjacent descriptor metadata words.
ELF-driven schema decoding and independent package/capture token joins supply
the layout evidence.

## Current implementation trial

The first candidate enables a bounded local kill-enemies mission, using ten
kills as an explicit reconstructed policy. This is not a claim to recover the
retail mission lottery, thresholds, VIP spawning, scan/survey/collection/race
mission rules, or all destinations. Authored terminals, shared typed objective
publication, owned combat decoding and durable Vanguard reputation awards are
used. Dynamic acceptance is pending below.

Remote trial uses a3950x's owned generated server/client1 containers, disposable
`patrol-missions-20261005.sqlite`, custom LLVM PPU/SPU RPCS3, and
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Runtime evidence remains ignored under the matching `.d1/runlogs/` directory.
A stale private Xvfb lock from the stopped container was removed after verifying
there was no X server process; no other containers were stopped or controlled.

## Guide cross-checks

The D1 guides describe kill, enemy-drop collection, VIP assassination, survey
and scan tasks. Objective destinations are not necessarily beacon locations.
Ordinary patrols award10 Vanguard reputation, VIP25 according to the historical
guide; the captured mission is consistent with its "Fight the Good Fight"
Vandal target in the Breach, but that display-name mapping is not yet proven
from localized package strings.

- https://www.destinygamewiki.com/wiki/Patrol_Missions
- https://www.destinygamewiki.com/wiki/Patrol_Cosmodrome_Missions
- https://www.destinygamewiki.com/wiki/Patrol_The_Moon_Missions
- https://www.destinygamewiki.com/wiki/Patrol_Venus_Missions
- https://www.destinygamewiki.com/wiki/Patrol_the_Buried_City_Missions

## First native trial and routing correction

The generated markers and actual terminal became visible. Normal controller
navigation reached a measured pose beside Steppes terminal1; the pose is saved
in `tools/input_examples/routes/cosmodrome_steppes_patrol_terminal.json`.
World-stream event2805 carried the same authored token/interaction position as
the retail capture, with this trial's own character and producer serial. The
first implementation incorrectly required the primary stream and therefore
ignored acceptance. Rechecking the hardware export established the same split:
client19776 is connection11, while objective authority is connection10.
The handler now validates the admitted reporter and loaded map, then resolves
its character's offer in primary authority. A regression test exercises this
cross-stream ownership path and rejects a foreign reporter.

One initial approach died before acceptance. Subsequent navigation used the
existing bounded100x vitality/refresh helper and harness pauses during model
decisions. No enemies or mission counters were edited. The driver also initially
used R2 as fire; on this PS3 layout R1 fires and R2 melees. The checked-in route
now explicitly states the layout and existing `aim_fire`/`super` aliases.

## Corrected native trial (in progress)

Candidate executable SHA256:
`e27d4f262d0b88b5965d4462df7379c80b7d0f7981525928015ebcf0c865024d`.
The measured terminal route passed its identity/physics/map guards. Normal
Square produced world acceptance frame629 and primary objective update630.
The client displayed **Cosmodrome Cordon**, then **Enemies Killed:0%**.
This establishes the display name of primary objective32/13.

The visual driver struggled to align gunfire. The existing
`tools/rpcs3_mission_aim.py` helper was then used on visually identified units,
with the required read-only owner/definition lookup. It writes only player
camera angles and uses real PS3 aimed-fire input. A Shank kill and a second
nearby enemy kill produced server counts1/2 and native HUD10%/20%. The helper's
first firing invocation stopped on the killed target's lifecycle change; its
guard was not bypassed. These were assisted camera/health trials, not unassisted
controller-combat demonstrations. No enemy vitality or objective counters were
written.

The existing guarded Mothyards route crossed the actual map boundary from56
to48. The active objective remained visible at20% in Mothyards. Further combat
and the reward/reset checks follow below.

The full Go suite and pinned staticcheckv0.8.1 passed after the cross-stream
correction. The behavior fixtures preserve actual capture connection numbers;
acceptance uses11 while combat reports in the selected interval span10/11.


## Completed combat trial and cancellation finding

Trial B reached ten real kills: two in Steppes, then eight in Mothyards.
Primary S05 objective updates reported each counter value from 1 through 10.
Frame 8449 selected completion phase 4; the screenshot showed **Mission Complete —
Cosmodrome Cordon** and **+10** beside the Vanguard icon. Frame 8462 reset the
combat objective and restored the offer meta-objective. The disposable database
contained one `patrol/5c4273bb/complete` receipt, with progression slot 17 amount
10; its total/daily/weekly values were each 10, from an empty reward baseline.
Normal Square at Mothyards terminal 2 then accepted a fresh mission (frame 8665,
serial `5c4273c8`, token `a0bc9d6d`), displayed at 0%. This also checks that a
terminal first initialized during an active mission becomes available on reset.

Navigation initially cost time because several nearby enemy groups were behind
solid aircraft wreckage. The successful mound and second-wreck approaches are
recorded in `tools/input_examples/routes/cosmodrome_mothyards_patrol_combat.json`.
Guarded known-position hops, ordinary movement around obstructions, bounded
vitality refresh/scaling and player-camera aim assistance were used. Gunfire was
normal L1/R1 input. No enemy health, mission state, kill counters or rewards were
edited. Missed shots against wreckage left progress unchanged.

NavMode **Abandon Objective** exposed a missing handler: the client removed its
HUD, but the server retained the mission. World connection 3 frame 8751 carries
event 121: the shared incident header followed by primary service token
`0b14e0d25713c2a9` (163 meaningful bits, zero padding). Static descriptor review
found two matching layouts, 80800587 at 0118f484 and 80800735 at 011bd858.
Ghidra reference inspection did not resolve their event binding. The new typed
decoder therefore names the observed operation without claiming a unique schema.
Cancellation requires the admitted character, current primary service token and
a producer serial newer than acceptance. It restores offers through the shared
reset commands, preserves publication retry state, and grants no award. A native
fixture checks foreign ownership, stale cancellation and truncation rejection.

Trial C executable, adding cancellation:
`4e5eafe5f3ed95d717ac35db6d04e25b39126d6d8322981eca338beb9f8a3a83`.
The same disposable DB is reused to verify cancellation does not alter the one
existing completion receipt or its ten-point reward.

Durable combat proof: `captures/rpcs3/analysis/20261005-patrol/combat-completion.json`.
It contains native objective frame summaries, interaction fixtures, candidate
provenance, assistance disclosure and the persisted reward receipt. Bulk trial
media remains ignored.


## Cancellation pass and used-controller rearming

Trial C accepted serial 1239111916 at Steppes token `b3bcbb79`, then logged
owned abandonment at 01:30:56 UTC on October 6. The native HUD returned to
**Patrols Available**, with nearby beacon markers. However, the same used beacon
could not be accepted again, even after leaving and re-entering interaction
range. The previous successful post-completion acceptance was a different,
unused Mothyards terminal; it did not prove used-controller rearming.

Rechecking the retail authority sequence explains the distinction. All three
Steppes controllers become disabled after their arguments are blocked:
frames 19965 (slot 2), 20011 (slot 0), and 20128 (slot 1). Merely changing
Available while leaving Enabled true preserves the native controller generation.
The offer policy now disables controllers when unavailable and re-enables them
through the existing shared object lifecycle, which advances generation. This
also applies to terminals initialized while a mission is active. No counter
constant, live-trial identity or timing special case was added.


Trial D executable, adding controller withdrawal/re-enable:
`ccb3e6a0143797a9536f6f828bad27b7fcb111b4287546998e8b90138a00c0f0`.
Full `go test ./...` and pinned `staticcheck@v0.8.1 ./...` passed for this source.
The local offline Python suite passed all 292 tests. Formatting and diff checks
also passed; no push was requested.


## Final native cancellation/reacceptance pass

Trial D completed two accept/abandon cycles at the **same** Steppes terminal 1,
without moving away between them. Native frame 583 accepted serial `363fe023`;
584 disabled the controller at generation 1 and activated Cordon at 0/10.
Frame 672 reported abandonment, and 673 cleared the objective, restored offers
and enabled generation 2. Normal Square then produced a new acceptance in frame
750 (`363fe025`), with fresh 0/10 objective authority in 751. A second normal
abandonment in 836 restored generation 3 in frame 837. The HUD displayed
**Patrols Available** after each cancellation. No mission/incident injection or
objective memory edits were used.

The final DB reward state was compared directly with trial B's completed state:
exactly one Patrol receipt and ten Vanguard reputation remained; neither
cancellation awarded anything. The shared reset command path serves both
completion and abandonment. Combat completion was exercised in trial B; trial D
specifically exercised the corrected controller generation and cancellation
behavior. It did not repeat ten kills.

Durable final proof:
`captures/rpcs3/analysis/20261005-patrol/abandon-and-reaccept.json`.
It preserves both native cancellation reports and the controller-generation
transitions, plus the unchanged reward receipt and assist disclosure.


## Cleanup

RPCS3 reported no running process after standard `rpcs3ctl.py stop`; the bounded
vitality helper exited. The owned generated client1 and server containers were
stopped. The original server binary, server start script, client configuration
and client launch script were restored and all four SHA256 comparisons passed.
Other trial containers were left untouched. Trace mirrors were stopped, and
bulk evidence remains ignored. Changes are left uncommitted as requested work;
this turn did not include a commit or push instruction.
