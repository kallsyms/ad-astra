# opus: spire complete-video reconstruction

12/12 chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.

No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.

[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)
## Causal hypotheses

Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.

### Chunk 00: effects e08, e09, e12

When the mission starts after the load, the phase_1_rubicon_goto objective is created ('Breach the Warbase'). The start-of-mission line probably comes from seq_d_o1_s01, which has no trigger volume in the atlas.

Support: static_supported; confidence: medium. Cause event candidates: e07.

Features: S024. Controller/resource candidates: 33ccb0f0:32:0, 33ccb0f0:5:1, 3d68033c:5:4.

Alternatives: The HUD objective only becomes visible after the menu or sparrow, but was active from the spawn; The line belongs to the objective incoming sequence (33ccb0f0:5:1) rather than seq_d_o1_s01

Evidence needed: The sequence-to-dialogue binding for seq_d_o1_s01 vs the phase_1 incoming sequence, and the objective activation time.

[Unmodified source](../../candidates/opus-spire-00-full-combined/answer.json)

### Chunk 00: effects e05

Dialogue that belongs to the launch cinematic, not to any in-world trigger.

Support: observation_only; confidence: medium. Cause event candidates: e04.

Features: none. Controller/resource candidates: none.

Alternatives: Played by a mission-intro sequence controller that wasn't identified

Evidence needed: The cinematic resource's dialogue track.

[Unmodified source](../../candidates/opus-spire-00-full-combined/answer.json)

### Chunk 00: effects e16

The player crosses the Barrens/Scablands region boundary on the way to the rubicon goto nav point.

Support: unresolved; confidence: low. Cause event candidates: e15.

Features: S254, S301. Controller/resource candidates: 75179c09:58:52, 21709520:58:55.

Alternatives: The region name comes from a destination zone definition not in the atlas; The notice fired on S040 tv_seq_d_o1_s03 or a similar volume

Evidence needed: Registered player XYZ around 78–80, and the region-name zone definitions.

[Unmodified source](../../candidates/opus-spire-00-full-combined/answer.json)

### Chunk 00: effects e17, e19, e20

The rubicon outpost combatants were placed or activated when the player approached (bubble load, or the rubicon 21709520:55:114 encounter), not spawned on first sight.

Support: unresolved; confidence: low. Cause event candidates: e16.

Features: S301. Controller/resource candidates: 21709520:55:114, 21709520:58:55.

Alternatives: The enemies were ambient residents present since bubble load; There was a dropship reinforcement that wasn't seen

Evidence needed: Spawn-time records or the rubicon controller's squad/trigger definitions; whether a dropship was seen before 84.

[Unmodified source](../../candidates/opus-spire-00-full-combined/answer.json)

### Chunk 00: effects e15

When the player drives through S039/S040, seq_d_o1_s02 and s03 would be expected to fire. No subtitle was visible, which suggests these volumes weren't entered yet, are gated by a later phase, or play lines without subtitles.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: S039, S040. Controller/resource candidates: 3d68033c:58:42, 3d68033c:58:43, 3d68033c:5:5, 3d68033c:5:6.

Alternatives: The route bypassed both volumes; Lines played without subtitles

Evidence needed: A registered route, the gating predicates on the sequence controllers, and audio.

[Unmodified source](../../candidates/opus-spire-00-full-combined/answer.json)

### Chunk 00: effects e21

An Encrypted Engram dropped from a combatant killed at 91–96 and was picked up by walking over it.

Support: observation_only; confidence: medium. Cause event candidates: e19, e20.

Features: none. Controller/resource candidates: none.

Alternatives: It came from a different kill, or from a chest or world drop

Evidence needed: Loot event log, or frames showing the engram drop.

[Unmodified source](../../candidates/opus-spire-00-full-combined/answer.json)

### Chunk 01: effects e16

The player chose Summon Vehicle in the Ghost menu at 170, which put them on a sparrow at 171.

Support: observation_only; confidence: high. Cause event candidates: e15.

Features: none. Controller/resource candidates: none.

Alternatives: The menu was opened only to inspect, and a separate summon followed within the second

Evidence needed: Sub-second frames or controller input around 170–171.

[Unmodified source](../../candidates/opus-spire-01-full-combined/answer.json)

### Chunk 01: effects e17

The player entered the map -1 dialogue volume S040 tv_seq_d_o1_s03, firing sequence seq_d_o1_s03 (the Ghost's 'locate the Spire' line) as they approached Rubicon.

Support: static_supported; confidence: low. Cause event candidates: e16.

Features: S040. Controller/resource candidates: 3d68033c:58:43, 3d68033c:5:6.

Alternatives: The phase_1_rubicon_goto completion sequence (33ccb0f0:5:2) played the line when the player entered the Rubicon bubble; S039 tv_seq_d_o1_s02 (seq 3d68033c:5:5) fired it instead; The line was queued earlier and delayed

Evidence needed: Registered player XYZ at 173–174, the sequence-to-dialogue mapping for seq_d_o1_s02/s03 and phase_1 completion, and server dialogue event timing.

[Unmodified source](../../candidates/opus-spire-01-full-combined/answer.json)

### Chunk 01: effects e19

phase_1_rubicon_goto completed when its player_trigger (33ccb0f0:29:44), which references bubble_reference 'rubicon' (33ccb0f0:55:87), saw the player enter bubble 20. The next objective, 'LOCATE THE SPIRE', was then issued, plausibly phase_3_mesa_goto with its nav point S025 at the mesa vantage (409, −145, 51).

Support: static_supported; confidence: medium. Cause event candidates: e16, e18.

Features: S301, S024, S025. Controller/resource candidates: 33ccb0f0:29:44, 33ccb0f0:55:87, 33ccb0f0:32:0, 33ccb0f0:5:2, 33ccb0f0:32:3, 33ccb0f0:5:4.

Alternatives: The region notice and the objective change are both driven by bubble entry independently, and the objective comes from a different phase; A 'phase_2' objective missing from the graph issues 'Locate the Spire'; The objective was pending since the outpost and only displayed here

Evidence needed: An objective string table mapping 33ccb0f0:32:3 to 'Locate the Spire', and the timing of the bubble 20 entry against objective updates.

[Unmodified source](../../candidates/opus-spire-01-full-combined/answer.json)

### Chunk 01: effects e20, e21

The Psions at Rubicon were spawned or activated by the player entering the tv_psions volume S303 (controller 21709520:29:47).

Support: unresolved; confidence: low. Cause event candidates: e18.

Features: S303. Controller/resource candidates: 21709520:58:57, 21709520:29:47.

Alternatives: The Psions were pre-placed bubble population visible on arrival; S302 tv_countdown or the bubble entry activated them

Evidence needed: Player XYZ relative to S303, plus spawn or AI-activation events with timestamps.

[Unmodified source](../../candidates/opus-spire-01-full-combined/answer.json)

### Chunk 01: effects e03

The Encrypted Engram dropped from a Cabal killed around 91–96.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02.

Features: none. Controller/resource candidates: none.

Alternatives: A world pickup or chest under the walkway

Evidence needed: Frames showing the engram on the ground and its origin.

[Unmodified source](../../candidates/opus-spire-01-full-combined/answer.json)

### Chunk 01: effects e22

The 'Illyrian Type' items were loot from the Psion kills at 190–195.

Support: observation_only; confidence: low. Cause event candidates: e21.

Features: none. Controller/resource candidates: none.

Alternatives: A pickup at the skull-marker location at 195

Evidence needed: Clear frames of the pickup or item.

[Unmodified source](../../candidates/opus-spire-01-full-combined/answer.json)

### Chunk 02: effects e09

The Super energy filled from ongoing combat. The green glow at 192 might have been an Orb of Light.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02, e07.

Features: none. Controller/resource candidates: none.

Alternatives: Passive charge over time alone

Evidence needed: Super bar values before 210 and a clear read of the orb pickup

[Unmodified source](../../candidates/opus-spire-02-full-combined/answer.json)

### Chunk 02: effects e04

Item drops from the Psion and Cabal kills in e01/e03 were picked up, which raised the 'Illyrian Type' notices.

Support: observation_only; confidence: low. Cause event candidates: e01, e03.

Features: none. Controller/resource candidates: none.

Alternatives: An engram or loot reward not tied to a specific kill

Evidence needed: Footage of the item drop and pickup, or inventory logs

[Unmodified source](../../candidates/opus-spire-02-full-combined/answer.json)

### Chunk 02: effects e16, e26, e29

Kill-count and XP progression thresholds (Meridian Bay kills rank II, pulse rifle kills rank I, item upgrade). These come from client and account progression, not mission scripting.

Support: observation_only; confidence: medium. Cause event candidates: e15, e25, e28.

Features: none. Controller/resource candidates: none.

Alternatives: Deferred notification of earlier kills

Evidence needed: The progression counters before and after each kill

[Unmodified source](../../candidates/opus-spire-02-full-combined/answer.json)

### Chunk 02: effects e20, e21, e27, e28

Pre-placed Rubicon Cabal squads were active once the player was inside the Rubicon bubble (pt_bubble on tv_bubble, rubicon_monitor occupancy). The barricade-line group would be among them.

Support: static_supported; confidence: low. Cause event candidates: unresolved.

Features: S301. Controller/resource candidates: 21709520:29:45, 21709520:28:48, 21709520:1:5, 21709520:1:6, 21709520:1:7, 21709520:1:8, 21709520:1:9.

Alternatives: A dropship reinforcement (sq_drop_assault 21709520:1:20 via cps_drop_assault_enter 21709520:56:66). No dropship drop is seen in 200–309; The countdown squads (21709520:1:14–19) triggered by pt_countdown (21709520:29:46, S302)

Evidence needed: Spawn and activation logs, or registered player position against S301/S302

[Unmodified source](../../candidates/opus-spire-02-full-combined/answer.json)

### Chunk 02: effects e25

The white-out at 275 came from the player's own grenade thrown at 274; the ability icon turns white at the same moment.

Support: observation_only; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: An enemy flash or explosion hit the player

Evidence needed: Higher frame rate and a clear read of the ability HUD

[Unmodified source](../../candidates/opus-spire-02-full-combined/answer.json)

### Chunk 03: effects e18

Crossing from bubble 20 into bubble 14 (the Rubicon Wastes alias) on leaving the tunnel updated the region-name banner

Support: static_supported; confidence: medium. Cause event candidates: e17.

Features: S301. Controller/resource candidates: 21709520:28:48, 21709520:55:114.

Alternatives: The banner is driven by a separate region volume that does not match the native bubble edge

Evidence needed: Registered player XYZ at 382–383 compared with the S301 footprint, and the bubble-14 bounds

[Unmodified source](../../candidates/opus-spire-03-full-combined/answer.json)

### Chunk 03: effects e20

The player entering tv_seq_d_o1_s06 (S043, map 14) started seq_d_o1_s06 (3d68033c family 5 index 9, duration about 3.995 s), which showed the Ghost line about the observation tower

Support: static_supported; confidence: low. Cause event candidates: e17, e18.

Features: S043. Controller/resource candidates: 3d68033c:58:46.

Alternatives: phase_3_mesa_goto.pf_objective_goto._incoming_sequence played the line when the objective was set; seq_d_o1_s05 via S042 played it on leaving the tunnel; The line was queued earlier and only displayed now

Evidence needed: Sequence resource content (80d00a6c versus 80d00a6b and the phase_3 incoming sequence), and player XYZ when the subtitle began

[Unmodified source](../../candidates/opus-spire-03-full-combined/answer.json)

### Chunk 03: effects e19

The phase_3_mesa_goto objective (player_objective; nav point S025 at the tower) became active after the Rubicon fight and was shown together with the region banner

Support: static_supported; confidence: low. Cause event candidates: e13, e15, e18.

Features: S025. Controller/resource candidates: none.

Alternatives: The objective was active since before this chunk and the HUD only re-showed it on the region change; Clearing the Colossus or the Psions completed a Rubicon phase whose completion advanced to phase 3

Evidence needed: The objective text before 290 (previous chunk), and the phase_1 completion or phase_3 activation timing from native state logs

[Unmodified source](../../candidates/opus-spire-03-full-combined/answer.json)

### Chunk 03: effects e07, e14, e16

The top-centre bar reflects an activity or encounter progress state in the bubble-20 north area (for example pt_countdown with the countdown squads, or pt_psions). It is shown while the player is inside and drops out on leaving through the tunnel

Support: unresolved; confidence: low. Cause event candidates: e05, e17.

Features: S302, S303. Controller/resource candidates: 21709520:29:46, 21709520:29:47, 21709520:1:14, 21709520:1:17.

Alternatives: A public-event or patrol HUD element unrelated to the mission script; A capture or stream overlay artifact; The health bar of a tougher enemy (possibly the Colossus)

Evidence needed: A clean HUD frame of the bar with legible labels, plus controller state of pt_countdown and pt_psions at 313 and 363

[Unmodified source](../../candidates/opus-spire-03-full-combined/answer.json)

### Chunk 03: effects e11

The player entering tv_psions (S303) through pt_psions released the Psion group near the red-lit tunnel arch

Support: observation_only; confidence: low. Cause event candidates: e10.

Features: S303. Controller/resource candidates: 21709520:58:57, 21709520:29:47.

Alternatives: The Psions were placed earlier and only came into view now; They belong to other squads (sq_courtyard_rear, sq_second_floor_*)

Evidence needed: Spawn records or AI squad state at 330–336, and player XYZ relative to S303

[Unmodified source](../../candidates/opus-spire-03-full-combined/answer.json)

### Chunk 03: effects e13

The Colossus is the squad sq_m01_major, deployed late in the Rubicon fight

Support: unresolved; confidence: low. Cause event candidates: e12.

Features: none. Controller/resource candidates: 21709520:1:22.

Alternatives: It came from a countdown squad (21709520:1:14–19); It was a resident enemy that was simply out of view before

Evidence needed: Squad membership of the Colossus actor and its spawn time

[Unmodified source](../../candidates/opus-spire-03-full-combined/answer.json)

### Chunk 04: effects e17

The player entered the small terminal-room volume tv_seq_d_o1_s07 (S044), which plays seq_d_o1_s07 and shows the subtitle suggesting the terminal.

Support: static_supported; confidence: medium. Cause event candidates: e16.

Features: S044. Controller/resource candidates: 3d68033c:5:10.

Alternatives: The phase_4_mesa incoming sequence (33ccb0f0:5:7) carries the line once the objective activates; A timer or proximity to the console prompt

Evidence needed: The seq_d_o1_s07 config's dialogue reference and the binding from S044 to its player trigger

[Unmodified source](../../candidates/opus-spire-04-full-combined/answer.json)

### Chunk 04: effects e19, e20

Holding Deploy Ghost at the phase_4_mesa button object completes the phase_4 interaction and runs its completion sequence (Ghost scan and the 'beyond another defense line' subtitle).

Support: static_supported; confidence: medium. Cause event candidates: e18.

Features: S017, S474. Controller/resource candidates: 33ccb0f0:61:91, 33ccb0f0:32:6, 33ccb0f0:5:8.

Alternatives: The ch3_button placement S473 at the same XYZ belongs to a different variant; Another guardian's interaction started it (the deploy animation suggests it was this player)

Evidence needed: Interaction server event logs, or the binding of the 'Deploy Ghost' activator to a placement (S473 vs S474)

[Unmodified source](../../candidates/opus-spire-04-full-combined/answer.json)

### Chunk 04: effects e22, e23

phase_4 completion leads to phase_5_gatehouse_goto activation. Its incoming sequence (33ccb0f0:5:10) shows the 'they know we're coming' line and grants 'CROSS THE FIELD'. The co-located ap_alarm_mesa may mark an alarm event.

Support: static_supported; confidence: medium. Cause event candidates: e18, e20.

Features: S035, S026. Controller/resource candidates: 33ccb0f0:32:9, 33ccb0f0:5:10, 33ccb0f0:5:8.

Alternatives: The line belongs to seq_d_o1_s08 or s09 (3d68033c:5:11 / 5:12) on a timer after the terminal

Evidence needed: Sequence configs and the objective string IDs for phase_5

[Unmodified source](../../candidates/opus-spire-04-full-combined/answer.json)

### Chunk 04: effects e10, e11, e14

A tower-area spawn trigger (sp_simple_tower1 S176, or upper sp_simple_tower2 S178) activated the Legionaries and the Colossus as the player approached and climbed the tower.

Support: unresolved; confidence: low. Cause event candidates: e07.

Features: S176, S178. Controller/resource candidates: none.

Alternatives: The enemies were already present from the phase_3 or phase_4 incoming sequence; They were placed earlier and only came into view now

Evidence needed: Spawn records and the bindings of S176/S178 to squad controllers

[Unmodified source](../../candidates/opus-spire-04-full-combined/answer.json)

### Chunk 04: effects e29

An ambient Taken invasion activity (mini_taken_invasion_core features exist in maps 1, 6, 14, 18, 24 and 26) announced the 'Taken forces' notice, independent of the mission step.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Triggered by leaving bubble 14

Evidence needed: Notice source ID and activity state

[Unmodified source](../../candidates/opus-spire-04-full-combined/answer.json)

### Chunk 05: effects e05, e08

Entering the gatehouse bubble completes phase_5_gatehouse_goto through its player trigger 33ccb0f0:29:46, which uses bubble reference 33ccb0f0:55:92 as its sensor. The phase_6 gatehouse then starts, showing the 'Open the Gate' objective (trigger_wall objective 33ccb0f0:32:13), and the bubble's restricted-respawn rule applies.

Support: static_supported; confidence: medium. Cause event candidates: e04.

Features: S003, S020, S026. Controller/resource candidates: 33ccb0f0:29:46, 33ccb0f0:55:92, 33ccb0f0:32:13.

Alternatives: The goto may have completed earlier, with 'Open the Gate' being a delayed incoming sequence; 'Open the Gate' could be the button_door objective 33ccb0f0:32:19 rather than trigger_wall

Evidence needed: Objective string bindings for 32:13, 32:16 and 32:19, plus the sensor timing for the bubble-reference trigger

[Unmodified source](../../candidates/opus-spire-05-full-combined/answer.json)

### Chunk 05: effects e07

A sequence on bubble entry or phase_6 start (one of the incoming sequences 33ccb0f0:5:14 or 3d68033c seq_d_o2_*) plays the Ghost's 'invited us in' line.

Support: unresolved; confidence: low. Cause event candidates: e04.

Features: S045, S046. Controller/resource candidates: 33ccb0f0:5:14.

Alternatives: seq_d_o2_s01, triggered by tunnel volume S045; seq_d_o2_s02, triggered by S046

Evidence needed: Dialogue line references inside the sequences

[Unmodified source](../../candidates/opus-spire-05-full-combined/answer.json)

### Chunk 05: effects e11

A narrative sequence (possibly 3d68033c seq_d_o2_s02 via volume S046) shows the 'feels like a trap' line once the player is inside the southern area.

Support: unresolved; confidence: low. Cause event candidates: e09.

Features: S046. Controller/resource candidates: none.

Alternatives: A timed follow-up in the same sequence as e07

Evidence needed: Sequence dialogue contents and the S046 trigger binding

[Unmodified source](../../candidates/opus-spire-05-full-combined/answer.json)

### Chunk 05: effects e13

The player enters the phase_6 trigger-wall volume S031 (player trigger 33ccb0f0:29:47). This completes the trigger_wall objective and starts pf_gen_obj_ambush ('Survive the Ambush', 33ccb0f0:32:16), with the climax trigger group 33ccb0f0:30:49 / spawn volume S030 releasing enemies.

Support: static_supported; confidence: medium. Cause event candidates: e12.

Features: S031, S030, S029. Controller/resource candidates: 33ccb0f0:29:47, 33ccb0f0:32:16, 33ccb0f0:30:49.

Alternatives: Completion was triggered by the ally's position or a timer; The objective was armed earlier and only shown at 531

Evidence needed: Measured player XYZ at about 530–531 against the S031 footprint, and both players' positions

[Unmodified source](../../candidates/opus-spire-05-full-combined/answer.json)

### Chunk 05: effects e15, e16

Ambush waves begin after the objective change, with Cabal jumping down from ledges; activity points S000–S002 (ap_wave_announce1–3) may mark wave starts.

Support: observation_only; confidence: low. Cause event candidates: e13.

Features: S000, S001, S002, S030. Controller/resource candidates: 33ccb0f0:30:49.

Alternatives: Enemies were already placed and only became visible; The jetpack drops are AI movement, not spawn insertion

Evidence needed: Spawn-point and wave definitions for the trigger group, and enemy entity creation times

[Unmodified source](../../candidates/opus-spire-05-full-combined/answer.json)

### Chunk 05: effects e27

The gate (ambush_door S353 / button placement S359) stays closed until the ambush objective completes; the button_door objective 33ccb0f0:32:19 has not yet been offered.

Support: static_supported; confidence: low. Cause event candidates: e13.

Features: S353, S359, S022. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:4:22, 33ccb0f0:33:48.

Alternatives: The gate opens by other means, with the button used elsewhere

Evidence needed: Footage after 610 showing the ambush completion and the button prompt

[Unmodified source](../../candidates/opus-spire-05-full-combined/answer.json)

### Chunk 06: effects e18, e19

The gatehouse ambush objective (phase_6_gatehouse.pf_gen_obj_ambush, 33ccb0f0:32:16) completing after its enemies were cleared. That would start the pf_objective_button_door objective (33ccb0f0:32:19) and its incoming sequence (33ccb0f0:5:20), which redisplays 'Open the Gate' and plays the Ghost line.

Support: static_supported; confidence: medium. Cause event candidates: e16.

Features: S022. Controller/resource candidates: 33ccb0f0:32:16, 33ccb0f0:5:18, 33ccb0f0:32:19, 33ccb0f0:5:20.

Alternatives: The 'Open the Gate' objective was already active and the panel was only redisplayed; the Ghost line could be proximity-triggered; The last kill may not have been the final ambush enemy; completion could have been timer-based

Evidence needed: Sequence configs 80d0bb74/80d0bb76 contents, plus an enemy-count or completion signal around 670–674

[Unmodified source](../../candidates/opus-spire-06-full-combined/answer.json)

### Chunk 06: effects e23

Holding the 'Deploy Ghost' interaction at the button placement object (S359, 33ccb0f0:4:22, filtered by 33ccb0f0:33:48) spawns or animates the gatehouse Ghost object S358 (33ccb0f0:4:12).

Support: static_supported; confidence: medium. Cause event candidates: e22.

Features: S359, S358, S022. Controller/resource candidates: 33ccb0f0:4:22, 33ccb0f0:33:48, 33ccb0f0:4:12.

Alternatives: The Ghost animation could be a generic interaction animation not tied to S358

Evidence needed: Object filter/placement bindings and the S358 template behaviour

[Unmodified source](../../candidates/opus-spire-06-full-combined/answer.json)

### Chunk 06: effects e24, e25

The scan completing ends the button_door objective (completion sequence 33ccb0f0:5:21). That starts phase_7_warbase_goto's objective (33ccb0f0:32:23, shown as 'Storm the Keep') and its incoming sequence (33ccb0f0:5:24) with the location banner, and drives the door seal state change.

Support: static_supported; confidence: medium. Cause event candidates: e23.

Features: S353, S359. Controller/resource candidates: 33ccb0f0:5:21, 33ccb0f0:32:23, 33ccb0f0:5:24.

Alternatives: The banner could come from a region-entry volume rather than the sequence; The door that opens may be S354/S355 or another, not S353

Evidence needed: Sequence contents for 80d0bb77/80d0bb6d and door object state bindings; a frame of a door opening

[Unmodified source](../../candidates/opus-spire-06-full-combined/answer.json)

### Chunk 06: effects e15

XP from ambush kills crosses the level 17 threshold, and orbs from the super (e13/e14) recharge the super.

Support: observation_only; confidence: low. Cause event candidates: e13, e14.

Features: none. Controller/resource candidates: none.

Alternatives: Super Charged comes from an ally's orbs or passive regeneration

Evidence needed: Continuous video of the super meter and XP bar

[Unmodified source](../../candidates/opus-spire-06-full-combined/answer.json)

### Chunk 06: effects e08, e10

Ambush reinforcements emerging through the rock tunnel or round geared hatch near the device S352.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: S352. Controller/resource candidates: none.

Alternatives: The enemies were placed earlier and only came into view now

Evidence needed: Spawn point records for the ambush squads and frames of actual materialisation

[Unmodified source](../../candidates/opus-spire-06-full-combined/answer.json)

### Chunk 07: effects e02, e03, e04

The Ghost scan completes the phase_6_gatehouse button-door objective. Its completion sequence then brings in phase_7_warbase_goto's player objective ('STORM THE KEEP'), whose incoming sequence shows the banner and objective.

Support: static_supported; confidence: medium. Cause event candidates: e01.

Features: S359, S022, S027. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:5:21, 33ccb0f0:32:23, 33ccb0f0:5:24.

Alternatives: The banner and objective are separate events (e.g. a location-banner volume) that happened to coincide; The objective panel may be a redisplay

Evidence needed: The decoded completion-sequence actions of 33ccb0f0:5:21 and the activation predicate of 33ccb0f0:32:23, or a capture that logs objective-state changes with timestamps

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e05

The scan completion changes the state of the button-door object (S359) or the ambush door (S353), updating the lit pattern on the door.

Support: unresolved; confidence: low. Cause event candidates: e01, e02.

Features: S359, S353. Controller/resource candidates: 33ccb0f0:4:22.

Alternatives: Only an animation or parallax effect with no state change; Door state is driven by mc_door_a/b/left/right (S354–S357) instead

Evidence needed: A frame where the door visibly opens, or the object state machine for the S353/S359 templates

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e06, e09

A post-gate Cabal squad (Phalanxes plus an Imperial Phalanx) was activated when the objective changed at around 697–698. Radar showed it from 698, before it was visible at 712.

Support: unresolved; confidence: low. Cause event candidates: e02, e04.

Features: S000, S001, S002. Controller/resource candidates: none.

Alternatives: A squad placed earlier, only coming within radar range or line of sight as the player moved; Part of the earlier gatehouse ambush that had not been fully cleared

Evidence needed: Spawn-point/encounter controller records for this area and a capture of enemy actor creation times compared with objective change

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e14, e16, e17

Player fire and abilities killed at least two Cabal (XP +29 at about 725, +45 at about 736). After that no live enemies are visible and the player moves on freely.

Support: observation_only; confidence: medium. Cause event candidates: e12, e15.

Features: none. Controller/resource candidates: none.

Alternatives: Some squad members were killed off-screen or survived out of view; The 725 explosion came from an environmental barrel rather than a player action

Evidence needed: Higher frame-rate video or a kill feed for 720–737, plus an encounter completion signal

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e21

Entering dialogue volume S047 (tv_seq_d_o3_s01) fires sequence seq_d_o3_s01, giving the Ghost's 'getting close' line.

Support: static_supported; confidence: low. Cause event candidates: e20.

Features: S047. Controller/resource candidates: 3d68033c:5:23.

Alternatives: A volume-less sequence (e.g. seq_d_o2_s03–s08, 3d68033c:5:16–22) fired by a timer or objective; An o2 volume such as S045/S046 instead

Evidence needed: Decoded dialogue-line identifiers for each seq_d_* sequence, or player XYZ registered at 760

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e25, e26

Reaching the warbase region completes phase_7_warbase_goto through its player trigger (which references 33ccb0f0:55:99 'warbase'). That completion swaps the objective to 'CAPTURE THE SPIRE', with the Legion's Keep / Darkness Zone banner shown on region entry.

Support: static_supported; confidence: low. Cause event candidates: e23.

Features: S027. Controller/resource candidates: 33ccb0f0:29:50, 33ccb0f0:55:99, 33ccb0f0:5:25, 33ccb0f0:32:26.

Alternatives: The banner comes from a separate location volume, and the objective change belongs to a different phase; 'Capture the Spire' corresponds to a later phase than phase_7_5

Evidence needed: The objective string IDs bound to 33ccb0f0:32:23/26, and the geometry of the 55:99 region

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e28

Entering S048 (tv_seq_d_o3_s02) fires seq_d_o3_s02, giving the 'cross that bridge' line as the player reaches the window or ledge facing outside.

Support: static_supported; confidence: low. Cause event candidates: e27.

Features: S048. Controller/resource candidates: 3d68033c:5:24.

Alternatives: seq_d_o3_s03 (S036); A sequence with no volume chained after the objective change

Evidence needed: Dialogue line IDs per sequence and a registered player position at 792

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 07: effects e19

The vault door was opened by an earlier state change (gate objective completion) and stayed open, so the player simply walked through.

Support: unresolved; confidence: low. Cause event candidates: e02.

Features: none. Controller/resource candidates: none.

Alternatives: The door opens automatically on proximity; The door is always open and only the seal is decorative

Evidence needed: Frames showing the door before and after the player approached, or a door object record for this location

[Unmodified source](../../candidates/opus-spire-07-full-combined/answer.json)

### Chunk 08: effects e06

Player entered S036 (tv_seq_d_o3_s03), which is sensed by seq_d_o3_s03, at the top of the stairs

Support: static_supported; confidence: low. Cause event candidates: e05.

Features: S036. Controller/resource candidates: 3d68033c:5:25.

Alternatives: seq_d_o3_s04 via S038; A timed follow-up to s02

Evidence needed: Which dialogue line belongs to s03 vs. s04, and player XYZ against the S036 bounds

[Unmodified source](../../candidates/opus-spire-08-full-combined/answer.json)

### Chunk 08: effects e07, e08

Bridge player triggers (pt_bridge_approach / pt_bridge_spawn) activated Legionary squads sq_bridge_a_a / sq_bridge_a_b (4 Legionaries each), which jump-descend onto the deck

Support: static_supported; confidence: low. Cause event candidates: e05, e06.

Features: S013, S009. Controller/resource candidates: f305afe6:29:52, f305afe6:29:48, f305afe6:1:2, f305afe6:1:7.

Alternatives: Squads were placed beforehand and only came into view; Activated by the objective phase rather than a volume

Evidence needed: Trigger→squad edges (none supplied) and spawn timing vs. first visibility

[Unmodified source](../../candidates/opus-spire-08-full-combined/answer.json)

### Chunk 08: effects e19, e29, e31

pt_phalanx_trench activating Phalanx groups as the player advanced

Support: static_supported; confidence: low. Cause event candidates: e16, e27.

Features: S015. Controller/resource candidates: f305afe6:29:54.

Alternatives: Preboss squads via pt_preboss (f305afe6:29:50); Pre-placed defenders

Evidence needed: Squad membership/linkage and player position

[Unmodified source](../../candidates/opus-spire-08-full-combined/answer.json)

### Chunk 08: effects e22, e25

A Colossus enters along command path cps_colossus_enter onto the gateway structure

Support: unresolved; confidence: low. Cause event candidates: e20.

Features: none. Controller/resource candidates: f305afe6:56:117.

Alternatives: A sq_lastline* squad (f305afe6:1:15–18) placed at the gateway

Evidence needed: Command-path geometry and the squad that owns the Colossus

[Unmodified source](../../candidates/opus-spire-08-full-combined/answer.json)

### Chunk 08: effects e11, e26

Weapon XP threshold reached from kills (a progression notice, not mission logic)

Support: observation_only; confidence: medium. Cause event candidates: e08, e22.

Features: none. Controller/resource candidates: none.

Alternatives: None listed.

Evidence needed: Inventory/progression logs

[Unmodified source](../../candidates/opus-spire-08-full-combined/answer.json)

### Chunk 09: effects e08, e09

Approaching or entering the warbase arena (e.g. phase_7_5_warbase.pf_trigger_ascend player trigger over volume S032, or the warbase phase activating) started phase_7_5. That shows the pf_gen_obj_clear 'Hold off the Cabal' objective (33ccb0f0:32:26) and plays seq_d_o3_s06.

Support: static_supported; confidence: low. Cause event candidates: e06, e07.

Features: S032, S028. Controller/resource candidates: 33ccb0f0:29:51, 33ccb0f0:32:26, 3d68033c:5:28.

Alternatives: The phase was armed earlier by pt_preboss (f305afe6:29:50), and the subtitle followed an internal timer; The subtitle was cued when the first arena enemy came into the encounter

Evidence needed: The sequence's incoming/trigger edges (what activates 3d68033c:5:28) and the controller ordering inside phase 11242320

[Unmodified source](../../candidates/opus-spire-09-full-combined/answer.json)

### Chunk 09: effects e16, e18

Clearing the hold-off enemies completed pf_gen_obj_clear. This then played seq_d_o3_s07 and activated the 'Wake the Eye' objective, with its nav point at the pillar.

Support: static_supported; confidence: medium. Cause event candidates: e13, e14, e15.

Features: S018, S028. Controller/resource candidates: 33ccb0f0:32:26, 33ccb0f0:32:29, 3d68033c:5:29.

Alternatives: The Ghost line is proximity-triggered by the player nearing the platform; The hold-off is timed, not kill-based

Evidence needed: The clear condition of pf_gen_obj_clear (kill count vs. timer), and whether seq_d_o3_s07 depends on objective completion or a volume

[Unmodified source](../../candidates/opus-spire-09-full-combined/answer.json)

### Chunk 09: effects e20, e21, e22, e23, e24

The Deploy Ghost interaction at the vex_pillar socket started the conduit sequence: the s08 line, then the socket lighting, the laser (o_laser S363) to the second pillar, and the garden_key blocks breaking apart.

Support: static_supported; confidence: medium. Cause event candidates: e19.

Features: S364, S363, S365, S366. Controller/resource candidates: 3d68033c:5:30.

Alternatives: The interaction belongs to phase_8 buttons b/c (33ccb0f0:32:33; objects S361/S362 at -33.7,115.0). If so, the player would have been at the minotaur-eye pillar instead, and the beam direction would be reversed.

Evidence needed: Which interactable object holds the 'Deploy Ghost' prompt (placement origin vs. pillar), and the ordering of the specops_warbase_key controllers relative to phase_8

[Unmodified source](../../candidates/opus-spire-09-full-combined/answer.json)

### Chunk 09: effects e12

A Legionary kill during the explosions at 942–943 advanced the Grimoire kill count.

Support: observation_only; confidence: medium. Cause event candidates: e11.

Features: none. Controller/resource candidates: none.

Alternatives: The kill came from an earlier Legionary at 930–931

Evidence needed: Higher-frame-rate footage of the kill

[Unmodified source](../../candidates/opus-spire-09-full-combined/answer.json)

### Chunk 10: effects e02, e03, e04, e05

Completion of the previous chunk's Ghost interaction at the cabled pillar (pf_trigger_ascend) plays the pillar's activation: venting, then the Vex structure breaking up and revealing the key object

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: S018, S364, S365. Controller/resource candidates: 33ccb0f0:44:62, 33ccb0f0:58:63, f305afe6:4:44.

Alternatives: A time-delayed scripted sequence started independently of objective completion

Evidence needed: Runtime log of the pf_trigger_ascend completion sequence and the garden_key state change timing

[Unmodified source](../../candidates/opus-spire-10-full-combined/answer.json)

### Chunk 10: effects e09, e08

phase_8_warbase pf_kill_boss objective activates after the ascend completion. The boss squad is shown or released and 'FACE PRIMUS SHA'AULL' is raised

Support: static_supported; confidence: medium. Cause event candidates: e06.

Features: S021. Controller/resource candidates: 33ccb0f0:44:75.

Alternatives: The boss was spawned earlier and only entered view at 1021; The objective was triggered by the player turning or a volume entry rather than by the key reveal

Evidence needed: Spawn time of the pf_kill_boss squad and objective-start log relative to the key-object burst at 1016

[Unmodified source](../../candidates/opus-spire-10-full-combined/answer.json)

### Chunk 10: effects e27, e26

Primus's death completes pf_kill_boss, which grants loot drops and starts the phase_8 button objective ('CLAIM THE EYE')

Support: static_supported; confidence: medium. Cause event candidates: e24.

Features: S019, S023. Controller/resource candidates: 33ccb0f0:44:75, 33ccb0f0:44:68, 33ccb0f0:44:80.

Alternatives: The objective waited for the remaining boss-squad Legionaries to die, not only Primus

Evidence needed: The kill_boss completion condition (boss only vs whole squad) and the time of the last squad death

[Unmodified source](../../candidates/opus-spire-10-full-combined/answer.json)

### Chunk 10: effects e25

A location banner shown on region re-entry, or a notice tied to the boss kill

Support: unresolved; confidence: low. Cause event candidates: e24.

Features: none. Controller/resource candidates: none.

Alternatives: A grimoire or achievement notice; A mission event notice

Evidence needed: An unoccluded frame of the full text and its HUD style

[Unmodified source](../../candidates/opus-spire-10-full-combined/answer.json)

### Chunk 10: effects e15

A boss or Legionary explosive attack near the player

Support: observation_only; confidence: low. Cause event candidates: e14.

Features: none. Controller/resource candidates: none.

Alternatives: The player's own grenade or super

Evidence needed: Sub-second frames or a combat log around 1047

[Unmodified source](../../candidates/opus-spire-10-full-combined/answer.json)

### Chunk 11: effects e09, e10, e11, e12

Player held the interact button on the 'Deploy Ghost' prompt at the eye socket (button placement object S361/S362). The Ghost then runs a scan/extraction animation on o_minotaur_eye S367

Support: static_supported; confidence: medium. Cause event candidates: e08.

Features: S361, S362, S367, S360. Controller/resource candidates: 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46, 33ccb0f0:4:32.

Alternatives: A scripted sequence started by proximity, not the button hold

Evidence needed: An input trace, or the object_filter (33ccb0f0:33:53/54) and the placement interaction definitions

[Unmodified source](../../candidates/opus-spire-11-full-combined/answer.json)

### Chunk 11: effects e13, e14, e15, e18

Completion of the button objective (Ghost interaction at the eye) runs its completion sequence. That sequence awards mission completion, quest step 'Talk to Ikora', the Ghost subtitle, and a 28-second 'MISSION END' timer

Support: static_supported; confidence: medium. Cause event candidates: e12.

Features: S019, S023. Controller/resource candidates: 33ccb0f0:5:35, 33ccb0f0:5:42.

Alternatives: A separate outro or mission controller watching objective state; A button_b vs button_c split (only one is active)

Evidence needed: Contents of the completion sequences 33ccb0f0:5:35 and 5:42 and the mission-end timer duration. No timer controller was found in the supplied parameters

[Unmodified source](../../candidates/opus-spire-11-full-combined/answer.json)

### Chunk 11: effects e22

The MISSION END countdown reaching 0 (about 1154–1155) forces the mission exit transition

Support: observation_only; confidence: medium. Cause event candidates: e18.

Features: none. Controller/resource candidates: none.

Alternatives: The player entering or dropping into the orange-lit hatch at 1154; A manual orbit request

Evidence needed: Frames between 1154 and 1155 or later, the countdown value at 1154, and the post-fade content (orbit or loading)

[Unmodified source](../../candidates/opus-spire-11-full-combined/answer.json)

### Chunk 11: effects e17

Walking over the green glowing drop gave the Psi Tempus III weapon

Support: observation_only; confidence: medium. Cause event candidates: e16.

Features: none. Controller/resource candidates: none.

Alternatives: A delayed reward from an earlier drop

Evidence needed: Sub-second frames at the pickup

[Unmodified source](../../candidates/opus-spire-11-full-combined/answer.json)

