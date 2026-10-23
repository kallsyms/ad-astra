# sol: spire complete-video reconstruction

12/12 chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.

No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.

[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)
## Causal hypotheses

Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.

### Chunk 00: effects e05

The opening flight presentation schedules the displayed mission briefing during the aerial cinematic.

Support: observation_only; confidence: medium. Cause event candidates: e04.

Features: none. Controller/resource candidates: none.

Alternatives: An independently armed mission-start sequence schedules the subtitle while the cinematic happens to be playing.; Playback readiness or another unseen launch prerequisite determines its start.

Evidence needed: A supplied binding from this displayed subtitle to its native start event and cinematic lifecycle.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e08, e09

Completion of the arrival transition and gameplay initialization releases the mission banner and arrival subtitle.

Support: unresolved; confidence: medium. Cause event candidates: e06, e07.

Features: none. Controller/resource candidates: none.

Alternatives: The mission presentation was armed before the fade ended.; The banner and subtitle use separate readiness conditions or timers.

Evidence needed: Native initialization, sequence-arm, and presentation timestamps; the black interval alone cannot establish execution order.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e12, e14

An initial mission objective remains active across the starting and transit regions, directing travel toward the warbase.

Support: static_supported; confidence: medium. Cause event candidates: e08.

Features: S024. Controller/resource candidates: 33ccb0f0:32:0, 33ccb0f0:5:1, 33ccb0f0:5:2, 33ccb0f0:29:44.

Alternatives: The displayed objective belongs to another presentation layer with similar travel intent.; Its activation occurred during an unseen launch prerequisite rather than at the visible mission banner.

Evidence needed: A HUD-text-to-controller binding and runtime activation/completion reports. The static candidate is phase_1_rubicon_goto: player_objective family 32 index 0, config 80d0bb69, phase 2ce0643f, placement map -1 unresolved, with multiple map scopes including 18 and 1. Incoming/completion sequences are family 5 indices 1/2, configs 80d0bb6a/80d0bb6b, map -1, null resource sentinels and zero authored duration; they do not establish subtitle playback. S024 is a destination activity point in map 20, key 33ccb0f0:44:83, source_tag 80d0bb84. The family 29 index 44 trigger is scoped to map 20, config 80d0069e. None of these establishes that the destination was reached in this interval.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e12, e13

A vehicle-summon selection following the Ghost overlay creates or makes available the Sparrow, which the character mounts before accelerating.

Support: observation_only; confidence: high. Cause event candidates: e11.

Features: none. Controller/resource candidates: none.

Alternatives: The exact summon and mount operations may be separate actions within the unsampled interval.

Evidence needed: Input history or higher-frequency frames between 46 and 48 seconds; the menu prompt itself is not the interaction.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e19

Travel out of the rock corridor into the basin causes, or precedes a delayed report of, entry into the Scablands presentation region.

Support: observation_only; confidence: medium. Cause event candidates: e18.

Features: none. Controller/resource candidates: none.

Alternatives: The native bubble changed earlier inside the corridor.; The HUD location banner is delayed or uses a different boundary from streaming and encounter sensors.

Evidence needed: Registered player poses and native map/region sensor reports around 76–82 seconds.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e22, e27, e32, e34

Approach to an enabled Scablands encounter occupancy volume may activate or maintain nearby squads; S062 is one concrete command-area candidate.

Support: static_supported; confidence: low. Cause event candidates: e19, e20, e21.

Features: S062, S049, S050, S059, S061. Controller/resource candidates: 61f2c2cd:28:71, 61f2c2cd:1:32, 61f2c2cd:3:33.

Alternatives: Enemies were already present and become visible when the player crests the ledge or passes cover.; A different nearby command, gate, trench, or shared encounter owns these actors.; Encounter execution was armed before visual entry, or a respawn/repopulation policy operated independently of the immediate approach.

Evidence needed: Registered route samples, enable-state and occupancy reports, and actor-to-squad ownership. S062 is pf_simple_cmd_b._trigger_volume, map 1, key 61f2c2cd:58:182, source_tag 80d1238f. Its source resource is explicitly referenced by occupancy_monitor family 28 index 71, config 80d123ab, placed_tag 80d122f1, phase 811c9dc5, scope state 295069d0/map 1/index 0. Same-named squad family 1 index 32 uses config 80d12454, placed_tag 80d122cb and squad_definition 80d1a481; objective family 3 index 33 uses config 80d12396. This is a candidate controller group, not proof of activation or actor ownership. Alternative volumes S049/S050/S059/S061 are map 1 keys 61f2c2cd:58:87/:58:97/:58:150/:58:170, also source_tag 80d1238f; several footprints overlap.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e25, e28

Rifle hits cause target damage and likely individual defeats, followed by reward or particle feedback.

Support: observation_only; confidence: medium. Cause event candidates: e24, e28.

Features: none. Controller/resource candidates: none.

Alternatives: Other simultaneous damage contributes to a target's defeat.; Some bright effects represent damage or abilities rather than the complete death transition.

Evidence needed: Continuous target health/death frames or actor death reports. Individual defeat evidence cannot establish whole-squad death or objective completion.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 00: effects e30

Moving through the recently contested area acquires an item and produces the Encrypted Engram notification.

Support: observation_only; confidence: medium. Cause event candidates: e28, e29.

Features: none. Controller/resource candidates: none.

Alternatives: The notification is delayed from an earlier acquisition.; The item originated from another defeated actor or preexisting drop.

Evidence needed: A visible ground item and pickup transition, or a supplied item-acquisition record identifying its source.

[Unmodified source](../../candidates/sol-spire-00-full-combined/answer.json)

### Chunk 01: effects e03, e09, e11, e19

Player attacks cause the individual apparent defeats and falls observed during the Scablands fighting.

Support: observation_only; confidence: high. Cause event candidates: e03, e09, e11, e18, e19.

Features: none. Controller/resource candidates: none.

Alternatives: Other actors or effects may contribute damage during obscured moments.

Evidence needed: Continuous higher-rate imagery or actor damage/death records would resolve attribution and exact defeat timing.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e03, e07, e10, e12, e17

Scablands encounter actors may be controlled by the authored command or gate encounter groups, with occupancy monitors responding to player presence in overlapping volumes.

Support: static_supported; confidence: low. Cause event candidates: unresolved.

Features: S062, S059, S061. Controller/resource candidates: 61f2c2cd:28:71, 61f2c2cd:28:72, 61f2c2cd:28:73, 61f2c2cd:1:32, 61f2c2cd:1:28, 61f2c2cd:1:30.

Alternatives: Actors may belong to neighboring trench or dropship encounters.; They may have been activated before the assigned interval and moved into view.; Monitor reports may affect behavior rather than create actors.

Evidence needed: Register the route to geometry and obtain actor-to-squad identities plus monitor reports. Static links are S062=61f2c2cd:58:182 to occupancy_monitor family 28 index 71; S059=61f2c2cd:58:150 to index 72; S061=61f2c2cd:58:170 to index 73. All use map 1, scope state_hash 295069d0/state_index 0, phase 811c9dc5; volume source_tag is 80d1238f. Corresponding squad family 1 indices are 32, 28, and 30. Their presence does not prove activation.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e20, e21

The player leaves after the visible Centurion defeat, but the recording does not demonstrate that killing this actor or clearing all local squads unlocks travel.

Support: unresolved; confidence: low. Cause event candidates: e19.

Features: none. Controller/resource candidates: none.

Alternatives: The canyon route and mission travel objective were already available.; An earlier unseen prerequisite had already permitted progression.; The player simply chose to depart after local combat.

Evidence needed: A supplied progression predicate or barrier-state record linking a specific kill condition to departure would establish a kill gate.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e22

The player selects the displayed vehicle action after opening navigation mode.

Support: observation_only; confidence: high. Cause event candidates: e21.

Features: none. Controller/resource candidates: none.

Alternatives: A vehicle shortcut could produce the same transition without selecting the visible menu item directly.

Evidence needed: An input record or frames between 170 and 171 seconds would identify the exact command.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e24

A spatial report associated with tv_seq_d_o1_s03 may enable or start the Ghost sequence while the player rides toward Firebase Rubicon.

Support: static_supported; confidence: medium. Cause event candidates: e23.

Features: S040. Controller/resource candidates: 3d68033c:5:6.

Alternatives: The sequence was armed earlier and playback waited for another condition or dialogue availability.; A mission-state transition or timer started playback while travel happened concurrently.; The sensor reported entry before the first subtitle sample.

Evidence needed: Register the canyon traversal and inspect native arming, sensor-report, and playback times. S040 is resource 3d68033c:58:43, source_tag 80d0bbad, map -1 unresolved. Sequence family 5 index 6, seq_d_o1_s03, config 80d0bb8c, phase 811c9dc5, references that resource as a sensor candidate. Its shared placement object 80d0065f includes scopes map 1/state_hash 295069d0 and map 20/state_hash 06c81f49, both state_index 0; additional placements exist in other scopes. The binding targets 80d00a69; metadata component 80d00a8e, one_shots index 0, contains the matching subtitle and an authored duration near 3.903 seconds. None of these proves a measured crossing or runtime start.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e25, e27

Arrival at the Rubicon bubble may satisfy the initial travel-stage trigger and precede the Locate the Spire objective display.

Support: static_supported; confidence: medium. Cause event candidates: e23, e25.

Features: S024. Controller/resource candidates: 33ccb0f0:32:0, 33ccb0f0:29:44, 33ccb0f0:55:87.

Alternatives: The region banner and mission objective use different spatial boundaries.; A prior trigger completed the stage, with delayed HUD presentation.; A separate mission-state condition enabled the new objective.

Evidence needed: Observe the objective state transition and the report from player_trigger family 29 index 44. It references bubble_reference family 55 index 87, phase_1_rubicon_goto.rubicon, in map 20/scope state_hash 06c81f49/state_index 0, phase 2ce0643f; configs are 80d0069e and 80d0069f. Player_objective family 32 index 0 uses config 80d0bb69, placement map -1, with a map-20 scoped copy. S024 is activity_point 33ccb0f0:44:83, source_tag 80d0bb84. The incoming and completion sequences 33ccb0f0:5:1 and :5:2 have null resource bindings, so they do not identify a dialogue producer.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e28, e30, e31, e33, e34

Rubicon regional or Psion trigger reports may participate in enabling the actors encountered along the approach.

Support: static_supported; confidence: low. Cause event candidates: e25, e29.

Features: S301, S303. Controller/resource candidates: 21709520:29:45, 21709520:29:47, 21709520:28:48.

Alternatives: The actors were already active beyond the canyon's occlusion.; Shared ambient squads were active independently of the current mission objective.; A mission phase or earlier report enabled them before visible entry.

Evidence needed: Actor creation and membership records plus registered occupancy are required. S301 tv_bubble/resource 21709520:58:55 links to player_trigger family 29 index 45, config 80d1a7ea; S303 tv_psions/resource 21709520:58:57 links to index 47, config 80d1a7ec. Both volumes have source_tag 80d1a7e6, map 20, phase 811c9dc5, scope state_hash 06c81f49/state_index 0. rubicon_monitor is occupancy_monitor family 28 index 48, config 80d1a7ed, referencing 21709520:55:114. No supplied relationship proves that these reports spawn the visible actors.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 01: effects e32, e37

Movement through nearby drops may cause item acquisition notifications after combat.

Support: observation_only; confidence: medium. Cause event candidates: e31, e36.

Features: none. Controller/resource candidates: none.

Alternatives: The items originated from earlier defeats.; Notification presentation lagged behind acquisition.; A nearby drop outside the camera view supplied an item.

Evidence needed: Ground-item identities, pickup events, and originating actor records would connect each notification to a specific drop.

[Unmodified source](../../candidates/sol-spire-01-full-combined/answer.json)

### Chunk 02: effects e04, e09, e14, e19, e23, e30, e38

Movement around cover exposes existing regional actors, possibly belonging to Rubicon's authored bunker, defensive-wall, courtyard, or elevated squads. The supplied squad family is 1, key 21709520, scope map 20/state 06c81f49/index 0/phase 811c9dc5. Candidate inventory includes sq_bunker_a index 3/config 80d1a804, sq_bunker_b index 4/config 80d1a805, sq_defensive_wall_mid index 5/config 80d1a806, sq_defensive_wall_under index 7/config 80d1a808, sq_courtyard_front index 8/config 80d1a809, sq_courtyard_rear index 9/config 80d1a80a, and elevated squads at indices 10–13.

Support: unresolved; confidence: low. Cause event candidates: e11, e12, e18, e20, e26, e33, e36.

Features: none. Controller/resource candidates: 21709520:1:3, 21709520:1:4, 21709520:1:5, 21709520:1:7, 21709520:1:8, 21709520:1:9, 21709520:1:10, 21709520:1:11, 21709520:1:12, 21709520:1:13.

Alternatives: Some actors entered view through ordinary movement or jumping.; Some may have been newly enabled by an unseen condition.; Visible actors may belong to other regional squads in the supplied inventory.

Evidence needed: Actor identifiers, squad assignments, authored actor placements or registered environmental landmarks, and activation histories. Native squad names alone cannot assign the visible shelters or platforms.

[Unmodified source](../../candidates/sol-spire-02-full-combined/answer.json)

### Chunk 02: effects e01, e02, e05, e06, e09, e15, e22, e24, e29, e31, e35, e37

Player weapon hits reduce target health and lead to local actor defeats. The strongest sequences show firing, damage feedback, falling or blue breakup effects, and subsequent HUD increments.

Support: observation_only; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Overlapping actors or effects can contribute to some damage and credit.; Occluded targets may survive when only their disappearance is visible.

Evidence needed: Actor health/death records or denser visual coverage for obscured cases; complete squad membership and survivor records for any encounter-clear claim.

[Unmodified source](../../candidates/sol-spire-02-full-combined/answer.json)

### Chunk 02: effects e03, e07, e28

Passing nearby drops plausibly causes item acquisition notifications.

Support: observation_only; confidence: medium. Cause event candidates: e02, e06, e27.

Features: none. Controller/resource candidates: none.

Alternatives: A notification may be delayed from an earlier pickup.; The nearby visible body may not be the drop's originating actor.; Different adjacent pickups may explain different notifications.

Evidence needed: Drop ownership and acquisition timestamps, or continuous footage resolving individual pickup disappearance.

[Unmodified source](../../candidates/sol-spire-02-full-combined/answer.json)

### Chunk 02: effects e08

Accumulated player charge reaches availability during the approach to the shelter, potentially through combat gains, elapsed recharge, or pickups.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02, e05, e06, e07.

Features: none. Controller/resource candidates: none.

Alternatives: Earlier unseen charge gains contributed to the threshold.; The final visible kill is merely temporally adjacent to charge availability.

Evidence needed: Charge values and their contributing events immediately before the notice. A proximity trigger at the shelter is not established.

[Unmodified source](../../candidates/sol-spire-02-full-combined/answer.json)

### Chunk 02: effects e10, e27

The visible forward arm actions plausibly initiate player combat abilities producing the nearby blue-white effects.

Support: observation_only; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: An enemy attack or environmental impact contributes to the flash.; The two actions are different abilities despite similar colors.

Evidence needed: Continuous release/impact imagery and player ability-state changes. No supplied evidence associates either effect with a machinery interaction controller.

[Unmodified source](../../candidates/sol-spire-02-full-combined/answer.json)

### Chunk 02: effects e16, e28, e32

Accumulated equipment, character, or kill progression crosses notification thresholds during combat. The upgrade follows the doorway engagement; the Grimoire notices concern location kills and pulse-rifle kills.

Support: observation_only; confidence: medium. Cause event candidates: e15, e24, e27, e29, e31.

Features: none. Controller/resource candidates: none.

Alternatives: Earlier kills or experience supplied most of each accumulated threshold.; Notification presentation may lag its underlying progression event.

Evidence needed: Progression counters, upgrade ownership, threshold definitions, and notification timing. None of these notices independently proves a mission objective or encounter completed.

[Unmodified source](../../candidates/sol-spire-02-full-combined/answer.json)

### Chunk 03: effects e08, e10, e12, e13, e18, e23

Player attacks cause the observed target health reductions and apparent defeats.

Support: observation_only; confidence: high. Cause event candidates: e08, e10, e12, e13, e18, e22, e23.

Features: none. Controller/resource candidates: none.

Alternatives: Offscreen actors or lingering effects may contribute damage and credit.; The launcher blast may injure several actors without immediately defeating the Colossus.

Evidence needed: Continuous target tracking and damage/kill attribution would distinguish direct final hits, shared damage, and the identities behind credit increments.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 03: effects e11, e12, e19

Progress through the yard may expose or activate authored Rubicon squads. Relevant inventory includes squad family 1, key 21709520, indices 8 and 9 for courtyard front/rear and 10–13 for first-floor and second-floor groups. These records are scoped to map 20, state 06c81f49/index 0, phase 811c9dc5.

Support: static_supported; confidence: low. Cause event candidates: e07, e14.

Features: S303. Controller/resource candidates: 21709520:29:47, 21709520:1:8, 21709520:1:9, 21709520:1:10, 21709520:1:11, 21709520:1:12, 21709520:1:13.

Alternatives: The enemies were already active behind cover.; Existing actors moved into view.; An unseen earlier prerequisite or timer enabled them.

Evidence needed: Registered player positions, accepted sensor reports, squad enable times, and actor-to-squad identity are needed. S303 is tv_psions, resource 21709520:58:57/source_tag 80d1a7e6; its player_trigger is 21709520:29:47, placed_tag 80d1a7da/config_tag 80d1a7ec. Neither its name nor first enemy visibility establishes activation.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 03: effects e20, e21, e22, e23

Incoming fire around the visible Colossus plausibly prompts the retreat, launcher use, and subsequent rifle finish.

Support: observation_only; confidence: medium. Cause event candidates: e19.

Features: none. Controller/resource candidates: none.

Alternatives: Other enemies contribute the damage.; The weapon switch was planned independently of the low HUD bar.

Evidence needed: A continuous view of incoming projectiles and player input would establish damage sources and the immediate reason for the weapon switch.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 03: effects e25

Defeating nearby defenders may permit or encourage departure through the circular passage after the apparent Colossus defeat.

Support: unresolved; confidence: low. Cause event candidates: e23, e24.

Features: none. Controller/resource candidates: none.

Alternatives: The passage was already traversable.; Departure is a player choice independent of encounter clearance.; An unseen earlier condition opened the route.

Evidence needed: Earlier views of the threshold, a door state change, or a documented accepted clearance-to-door relationship are needed. The supplied samples show traversal without an opening animation or clear notice.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 03: effects e28, e29

Travel through the connector into the tower approach may cause regional UI presentation and expose an already armed tower objective. The authored mesa travel trigger is player_trigger family 29, key 33ccb0f0, index 45, placed_tag 80d00694/config_tag 80d00697; it references bubble_reference 33ccb0f0:55:89, placed_tag 80d00695/config_tag 80d00698. Both are map 14, state fada0975/index 0, phase c72442ed.

Support: static_supported; confidence: medium. Cause event candidates: e25, e26, e27.

Features: S025. Controller/resource candidates: 33ccb0f0:29:45, 33ccb0f0:55:89, 33ccb0f0:32:3.

Alternatives: The objective was armed before tunnel traversal and merely becomes displayed here.; HUD banner timing and mission trigger acceptance use different boundaries.; An earlier combat or phase condition is also required.

Evidence needed: Objective activation history and accepted bubble reports would separate arming, region entry, and UI display. S025 is the map-14 activity point phase_3_mesa_goto.pf_objective_goto._nav_point, key 33ccb0f0:44:88/source_tag 80d0bb84, authored XYZ [409.0627746582031, -144.7551727294922, 51.451873779296875]; this is not player XYZ. The player_objective 33ccb0f0:32:3 has placed_tag 80d0bb0a/config_tag 80d0bb63 and retains map -1 with broad placement scopes.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 03: effects e30

A spatial or mission-state condition near the tower approach starts seq_d_o1_s06, whose supplied subtitle matches the visibly displayed Ghost line.

Support: static_supported; confidence: medium. Cause event candidates: e27, e28, e31.

Features: S043. Controller/resource candidates: 3d68033c:5:9.

Alternatives: A previously armed sequence becomes visible after a delay or presentation queue.; Objective progression starts the sequence rather than a direct volume crossing.; The sensor is accepted before the first outdoor sample.

Evidence needed: S043 is tv_seq_d_o1_s06, resource 3d68033c:58:46/source_tag 80d0bbad, map 14, with bounds [347.3612365722656, -254.03274536132812, 22.841991424560547] to [495.73748779296875, -80.11199188232422, 72.84199523925781]. Sequence family 5/key 3d68033c/index 9 has placed_tag 80d0bb36/config_tag 80d0bb8f, phase 811c9dc5, controller map -1, and placement scopes including map 14/state fada0975/index 0. Its binding targets resource 80d00a6c; component 80d00a91 contains one_shot 0 and subtitle hash a243f47e in bank 80d00ac9, with authored duration about 3.995 seconds. Registered crossings and sequence-start records are needed to establish the producer and timing. Subtitle persistence at 1 fps does not directly measure native sequence duration.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 03: effects e32, e34, e37

Approach to the tower may expose or activate map-14 tower defenders. Candidate authored occupancy volumes include S176 and S179, with monitors 77e0c26a:28:64 and 77e0c26a:28:66, respectively.

Support: static_supported; confidence: low. Cause event candidates: e31, e36.

Features: S176, S179. Controller/resource candidates: 77e0c26a:28:64, 77e0c26a:28:66, 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:1:51.

Alternatives: Defenders were already present and occluded by the tower base or rocks.; Previously active actors move toward the player.; Other nearby players influence combat without being visible.

Evidence needed: S176 is sp_simple_tower1._trigger_volume, key 77e0c26a:58:120; S179 is sp_simple_carrot._trigger_volume, key 77e0c26a:58:136; both have source_tag 80d12ced/map 14. Monitor 64 has placed_tag 80d12c70/config_tag 80d12d04; monitor 66 has placed_tag 80d12c72/config_tag 80d12d06. Candidate squads 45, 46, and 51 have definitions 80d0bd87, 80d12d2d, and 80d12d30. These controllers are state fada0975/index 0, phase 811c9dc5. Runtime occupancy, activation records, and actor membership would distinguish these candidates; native names alone cannot assign the visible Phalanxes.

[Unmodified source](../../candidates/sol-spire-03-full-combined/answer.json)

### Chunk 04: effects e03, e05, e08, e11

Tower-area encounter activation may precede the defenders' first visibility. S176, sp_simple_tower1._trigger_volume, resource 77e0c26a:58:120/source_tag 80d12ced/map 14, is a spatial candidate, but the visible actors cannot be assigned to it from its name or footprint.

Support: unresolved; confidence: low. Cause event candidates: e02, e04.

Features: S176. Controller/resource candidates: none.

Alternatives: Defenders were already active before 390.; Different mission or ambient controllers supplied some actors.; Visibility changed because of movement and occlusion without any activation event.

Evidence needed: Actor-to-controller provenance, accepted trigger reports and the encounter's active state before the approach.

[Unmodified source](../../candidates/sol-spire-04-full-combined/answer.json)

### Chunk 04: effects e17, e19

Combat progress may have satisfied a prerequisite for terminal use, but the footage establishes only that apparent defender defeats precede console access and the Deploy Ghost prompt. The phase-4 player objective is 33ccb0f0:32:6, family player_objective, phase a3ff7388, placed_tag 80d0bb21/config_tag 80d0bb7a; its own map is -1 with broad placement scopes.

Support: unresolved; confidence: low. Cause event candidates: e14, e15, e16.

Features: S017. Controller/resource candidates: 33ccb0f0:32:6.

Alternatives: The console was usable before the final visible defeats.; Arrival or an earlier unseen prerequisite enabled interaction.; Other players affected an encounter condition outside the camera view.

Evidence needed: Interaction availability before the defeats, complete squad accounting and native objective prerequisite state.

[Unmodified source](../../candidates/sol-spire-04-full-combined/answer.json)

### Chunk 04: effects e18

Approach to the terminal plausibly satisfies the sensor associated with seq_d_o1_s07. S044 is tv_seq_d_o1_s07, resource 3d68033c:58:47/source_tag 80d0bbad/map 14, with bounds [404.6929,-151.4316,41.3913] to [414.4073,-138.6184,81.3913]. Sequence controller 3d68033c:5:10 has sensor-reference candidate 3d68033c:58:47, placed_tag 80d0bb37/config_tag 80d0bb90, phase 811c9dc5, map -1 with broad scopes. Its bound resource 80d00a6d contains the matching terminal-suggestion subtitle, hash 8ab38b61.

Support: static_supported; confidence: medium. Cause event candidates: e17.

Features: S044. Controller/resource candidates: 3d68033c:5:10.

Alternatives: A mission-state change starts the sequence after the sensor was accepted earlier.; Playback was queued or delayed relative to apparent entry.

Evidence needed: Registered player pose and sensor acceptance time, plus sequence start and arming records.

[Unmodified source](../../candidates/sol-spire-04-full-combined/answer.json)

### Chunk 04: effects e20, e21

Completing the visible Deploy Ghost hold plausibly initiates Ghost deployment and console activity. S017 is the phase-4 activity point, resource 33ccb0f0:44:61/source_tag 80d0bb84/map 14 at authored [406.5346,-144.9953,51.3436]. S474 is object 77e0c26a:4:54, source_tag 80d12d6b, placed_tag 80d12c67, map 14/state fada0975/index 0/phase 811c9dc5, explicitly bound to dg_m05_mesa_ghost. The phase-4 slot reference is 33ccb0f0:61:91, placed_tag 80d0bb24/config_tag 80d0bb7d, map -1/phase a3ff7388.

Support: static_supported; confidence: medium. Cause event candidates: e19.

Features: S017, S474, S473. Controller/resource candidates: 33ccb0f0:32:6, 33ccb0f0:61:91, 77e0c26a:4:54.

Alternatives: Nearby S473, object 77e0c26a:4:53/source_tag 80d12d6a, participates in the visible console arrangement.; Native interaction acceptance occurs before the deployment animation begins.

Evidence needed: The selected interaction object's runtime identity and decoded binding from the phase-4 slot to that object.

[Unmodified source](../../candidates/sol-spire-04-full-combined/answer.json)

### Chunk 04: effects e22, e24, e25

Accepted terminal use followed by a console-processing sequence plausibly advances the mission to gatehouse travel. Matching displayed lines occur in resources 80d00a6e/hash 67a170df and 80d00a6f/hash 726c594c, bound respectively to sequence controllers 3d68033c:5:11 and 3d68033c:5:12. Both retain map -1/phase 811c9dc5 and reference mesa bubble 3d68033c:55:52, whose own map is 14/state fada0975/index 0. Their placed/config tags are 80d0bb38/80d0bb91 and 80d0bb39/80d0bb92. Candidate next objective 33ccb0f0:32:9 is phase_5_gatehouse_goto, placed_tag 80d0bb0d/config_tag 80d0bb66, map -1/phase d44b7882.

Support: static_supported; confidence: medium. Cause event candidates: e20, e21.

Features: S017, S026. Controller/resource candidates: 33ccb0f0:32:6, 3d68033c:5:11, 3d68033c:5:12, 3d68033c:55:52, 33ccb0f0:32:9.

Alternatives: A completion timer, script signal or another actor's action advances the objective.; Dialogue playback and objective activation are separate consumers of an earlier completion event.; The objective was armed before its panel became visible.

Evidence needed: Mission transition conditions, interaction-completion timing and sequence/objective dispatch records. Subtitle catalog matches alone do not provide those conditions.

[Unmodified source](../../candidates/sol-spire-04-full-combined/answer.json)

### Chunk 05: effects e05, e08

Completion of gatehouse travel may advance the mission toward its wall objective. Phase d44b7882 player trigger 33ccb0f0:29:46, placed_tag 80d005f6/config_tag 80d00641, explicitly references bubble 33ccb0f0:55:92 on map 9. S026 is destination resource 33ccb0f0:44:95/source_tag 80d0bb84. This travel trigger is separate from the later wall-volume trigger.

Support: static_supported; confidence: medium. Cause event candidates: e03.

Features: S026. Controller/resource candidates: 33ccb0f0:29:46, 33ccb0f0:55:92, 33ccb0f0:32:9, 33ccb0f0:32:13.

Alternatives: Travel acceptance occurred earlier, with later HUD presentation.; A prior unseen phase prerequisite controls when the gate objective appears.; Respawn restriction is controlled independently of travel completion.

Evidence needed: Registered bubble acceptance, objective-state changes and restriction activation timestamps, together with the executing phase logic.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e06, e07

An armed proximity or phase sequence may open the blue-lit passage and present the invitation subtitle. Candidate volume S045 is tv_seq_d_o2_s01, resource 3d68033c:58:48/source_tag 80d0bbad, with map -1 unresolved. Sequence controller 3d68033c:5:13, config_tag 80d0bb93, also retains placement map -1 and references resource 80d00a70, whose subtitle metadata matches the displayed meaning. Its map-9 scope is state 3a1e396e/index 0.

Support: static_supported; confidence: medium. Cause event candidates: e05.

Features: S045. Controller/resource candidates: 3d68033c:5:13.

Alternatives: The door and subtitle have separate producers.; The sequence was armed before visible approach and presentation was delayed.; Another actor or an earlier prerequisite enabled access.

Evidence needed: A registered S045 sensor report, the native sequence start and dispatch, and the identity and state changes of the visible passage object.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e10

Approach through the rocky chamber may satisfy the trap-dialogue condition. S046 is map-9 tv_seq_d_o2_s02, resource 3d68033c:58:49/source_tag 80d0bbad. Sequence controller 3d68033c:5:14, config_tag 80d0bb94, references 80d00a71 with matching subtitle metadata. The sequence retains placement map -1; its relevant scope is state 3a1e396e/map 9/index 0.

Support: static_supported; confidence: medium. Cause event candidates: e09.

Features: S046. Controller/resource candidates: 3d68033c:5:14.

Alternatives: The line follows a timer or completion condition from the earlier sequence.; S046 acceptance preceded the visually apparent chamber entry.; An unseen prerequisite determines playback eligibility.

Evidence needed: Player registration against S046 and native reports showing the condition that started 3d68033c:5:14; the subtitle catalog alone cannot establish that producer.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e14

Acceptance of the armed wall trigger is a plausible cause of the ambush-objective transition. S031 is phase_6_gatehouse.pf_trigger_wall._trigger_volume, map 9, resource 33ccb0f0:58:60/source_tag 80d0bb85. Player-trigger family 29/key 33ccb0f0/index 47, placed_tag 80d005f3/config_tag 80d0062f, explicitly references that volume in phase 59f177c7, scope state 3a1e396e/map 9/index 0. Wall objective 33ccb0f0:32:13 and ambush objective 33ccb0f0:32:16 are separate family-32 controllers, with config_tags 80d0bb6f and 80d0bb72 and unresolved placement map -1.

Support: static_supported; confidence: medium. Cause event candidates: e13.

Features: S031, S020. Controller/resource candidates: 33ccb0f0:29:47, 33ccb0f0:32:13, 33ccb0f0:32:16.

Alternatives: S031 was accepted earlier and a delay or other condition produced the update at 531.; A broader gatehouse condition caused the transition.; The rock-gap traversal is only temporally adjacent to the update.

Evidence needed: Registered player trajectory, trigger armed/accepted reports and the native condition linking wall-objective completion to ambush-objective activation. S031 bounds alone cannot supply these.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e15, e16

The ambush phase may enable encounter devices, lighting and enemy groups. In map-9 scope state 3a1e396e/index 0, phase 811c9dc5 contains S352 o_device_invis_ambush, object controller db9e22b4:4:0/source_tag 80d0066d, bound to dg_mars_m5_ambush; S353 ambush_door is db9e22b4:4:1/source_tag 80d0066e, bound to dg_ambush_door. The gatehouse AI objective is db9e22b4:3:6, placed_tag 80d00606/config_tag 80d0064f. These are candidate encounter resources, not proven identities of the visible lights or actors.

Support: static_supported; confidence: low. Cause event candidates: e14.

Features: S352, S353. Controller/resource candidates: db9e22b4:4:0, db9e22b4:4:1, db9e22b4:3:6.

Alternatives: The turn reveals lighting and actors that were already present.; Enemy activation and HUD presentation share an earlier cause.; Device changes and combat activation are separately scheduled.

Evidence needed: Runtime device-group changes, enemy activation records and an unobstructed view of the same structures before and after the objective transition.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e16, e18, e24, e30, e31, e33

The static gatehouse encounter supports multiple candidate groups, but the observed combat cannot resolve their activation order. Map-9 squad-family controllers include db9e22b4:1:7 and :1:12 for wave-1 groups, :1:13 and :1:14 for wave-2 groups, :1:15 and :1:16 for wave-3 groups, and :1:17 for sq_miniboss. Their placed_tags are respectively 80d00607, 80d0060e, 80d00610, 80d00611, 80d00612, 80d00613 and 80d00614, all in phase 811c9dc5, scope state 3a1e396e/index 0.

Support: static_supported; confidence: low. Cause event candidates: e14, e17, e20, e22, e26.

Features: none. Controller/resource candidates: db9e22b4:1:7, db9e22b4:1:12, db9e22b4:1:13, db9e22b4:1:14, db9e22b4:1:15, db9e22b4:1:16, db9e22b4:1:17.

Alternatives: Later visible enemies belong to groups already active outside the camera view.; Groups overlap in time or activate on timers.; Individual or partial-group deaths advance the encounter.; The visible Centurion is not the authored miniboss.

Evidence needed: Actor-to-squad identities, activation/death reports, remaining-member counts and the encounter's actual progression predicates. Visible kills and first appearances cannot determine wave boundaries.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e29, e30

The later door-button objective may be a distinct stage that is not yet accepted during the player's close approach. S022, S029 and S359 cluster near the authored wall destination on map 9. S359 is object resource 33ccb0f0:4:22/source_tag 80d0066c in phase 59f177c7. Family-32 door objective 33ccb0f0:32:19/config_tag 80d0bb75 and slot reference 33ccb0f0:61:96/config_tag 80d0bb79 retain placement map -1, including a map-9 scope record. This makes the wall cluster a candidate destination, without proving interaction or the visible panel's identity.

Support: unresolved; confidence: low. Cause event candidates: e28.

Features: S022, S029, S353, S359. Controller/resource candidates: 33ccb0f0:4:22, 33ccb0f0:32:19, 33ccb0f0:61:96, db9e22b4:4:1.

Alternatives: The player inspected a different panel.; The button requires a later encounter condition.; An interaction occurred between samples without visible confirmation.; No interaction was attempted.

Evidence needed: Visual registration of the panel to the placed object, objective enablement and slot-binding records, and interaction input/acceptance or a visible prompt and resulting state change.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 05: effects e05, e09

Gatehouse phase or trigger-group activation may control restriction presentation. S030 is map-9 phase_6_gatehouse.sv_mars_m5_gatehouse_climax_so, resource 33ccb0f0:58:56/source_tag 80d0bb85. Trigger-group controller 33ccb0f0:30:49, placed_tag 80d005f4/config_tag 80d00630, shares phase 59f177c7 and scope state 3a1e396e/map 9/index 0, but the inspected records do not establish its operative restriction predicate.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: S030. Controller/resource candidates: 33ccb0f0:30:49.

Alternatives: Restriction is enabled by phase state independently of player entry into S030.; An earlier accepted condition produces delayed presentation.; The later Darkness Zone caption simply restates the existing restriction.

Evidence needed: The restriction-setting condition and runtime state changes, plus registered volume membership. The authored volume name and overlap are insufficient.

[Unmodified source](../../candidates/sol-spire-05-full-combined/answer.json)

### Chunk 06: effects e01, e02, e12, e14, e15, e20, e21, e22

The ongoing gatehouse encounter uses some of the authored wave, miniboss, backup or exit squads, but no visible actor has a proven squad assignment.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: S000, S001, S002. Controller/resource candidates: db9e22b4:1:7, db9e22b4:1:12, db9e22b4:1:13, db9e22b4:1:14, db9e22b4:1:15, db9e22b4:1:16, db9e22b4:1:17, db9e22b4:1:18, db9e22b4:1:19, db9e22b4:1:20, db9e22b4:1:21.

Alternatives: Actors already present move into view.; Different authored groups overlap in the same physical combat space.

Evidence needed: Actor-to-squad identities and activation/death reports. The map-9 controllers belong to object 80d00062, scope state 3a1e396e, phase 811c9dc5; their names and announce points do not identify observed wave boundaries.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 06: effects e18

The player's airborne electrical ability causes the broad discharge and the associated two-Orb generation notice.

Support: observation_only; confidence: high. Cause event candidates: e17.

Features: none. Controller/resource candidates: none.

Alternatives: Some simultaneous damage or deaths are caused by another attack rather than the player ability.

Evidence needed: Continuous activation and impact footage, plus actor-level damage outcomes, to determine ability subtype and complete casualties.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 06: effects e20

Accumulated combat rewards cross the level threshold, producing level 17 and the supercharged display.

Support: observation_only; confidence: medium. Cause event candidates: e18, e19.

Features: none. Controller/resource candidates: none.

Alternatives: A reward from an obscured shot or delayed earlier defeat crosses the threshold.; Another reward source contributes.

Evidence needed: The experience bar and reward source immediately before the notice; e19 itself contains no clearly attributable reward-producing action.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 06: effects e24, e25

Completion of an encounter prerequisite makes the gate interaction the next task and permits the Ghost warning presentation.

Support: unresolved; confidence: medium. Cause event candidates: e22, e23.

Features: S022, S030, S031. Controller/resource candidates: 33ccb0f0:32:16, 33ccb0f0:32:19, 33ccb0f0:29:47, 33ccb0f0:30:49.

Alternatives: The objective was active earlier and only becomes clearly visible here.; A delayed presentation follows an earlier completion report.; Movement toward or through an unregistered condition advances presentation independently of the last visible defeat.

Evidence needed: The phase-state transition, objective activation and squad-clear predicates. The last visible defeated target does not prove all members died. S031 is source 33ccb0f0:58:60 in 80d0bb85, referenced by player-trigger family 29 index 47, config 80d0062f; no current crossing or acceptance is demonstrated.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 06: effects e27, e28, e29

Interaction at the marked gate fitting accepts a Ghost deployment and starts its visible scanning presentation.

Support: static_supported; confidence: medium. Cause event candidates: e26, e27.

Features: S022, S358, S359. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:33:48, 33ccb0f0:61:96, 33ccb0f0:4:12, 33ccb0f0:4:22.

Alternatives: The accepted input starts a presentation whose underlying native operation was armed earlier.; An additional unseen prerequisite controls acceptance.

Evidence needed: Input and native interaction reports. S358/source 80d0066b and S359/source 80d0066c are map-9 object placements sharing dg_m05_door_ghost, in object 80d005f0, phase 59f177c7, scope state 3a1e396e. Objective config 80d0bb75, filter 80d0bb78 and slot reference 80d0bb79 retain placement map -1; the supplied definitions do not expose the acceptance policy.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 06: effects e30, e31, e32, e34

Completion of gate processing after Ghost deployment advances the objective and releases the red gate mechanism, with opening visible later.

Support: static_supported; confidence: medium. Cause event candidates: e28, e29.

Features: S353, S358, S359. Controller/resource candidates: db9e22b4:4:1, 33ccb0f0:4:12, 33ccb0f0:4:22, 33ccb0f0:32:19, 33ccb0f0:5:20, 33ccb0f0:5:21.

Alternatives: A timer, device-state report or another prior condition controls completion.; The objective update and gate animation are separate consumers of a common phase change.; Native execution begins before the visible Ghost animation.

Evidence needed: Device-group state and phase reports separating interaction acceptance, processing completion, objective presentation, mechanism animation and passage collision. S353/source 80d0066e binds dg_ambush_door in object 80d00062; it is spatially close to the phase-6 Ghost/button cluster. The supplied incoming/completion sequence bindings 33ccb0f0:5:20 and :5:21 use null resource ffffffff and duration 0, so they do not establish a visible playback duration or a fixed scan timer.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 06: effects e30, e31

A delayed location/objective presentation occurs while the player remains at the gate, rather than proving a new physical-region entry.

Support: observation_only; confidence: medium. Cause event candidates: e29.

Features: none. Controller/resource candidates: none.

Alternatives: An unseen native boundary or phase change is reported while the visible camera remains nearly stationary.

Evidence needed: Registered player poses and native bubble or phase transitions. The Iron Line banner supports the regional label but does not locate a boundary.

[Unmodified source](../../candidates/sol-spire-06-full-combined/answer.json)

### Chunk 07: effects e02, e04, e05, e07

Completion of the previously initiated gate interaction may advance the objective and command the red gate animation. The map-9 Ghost/button origins share device-group text dg_m05_door_ghost; candidate ambush_door uses dg_ambush_door. This supports related authored components, but does not expose their runtime wiring.

Support: static_supported; confidence: medium. Cause event candidates: e01.

Features: S353, S358, S359. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:4:12, 33ccb0f0:4:22, db9e22b4:4:1.

Alternatives: An earlier native completion may arm several presentations that occur later.; Objective progression and opening may have separate predicates or delays.; An unseen prerequisite may already have been satisfied before this interval.

Evidence needed: Interaction acceptance/completion reports, objective-state changes, and door commands with timestamps. The objective controller is family 32/index 19, config 80d0bb75, phase 59f177c7, placement map -1, including map-9 scope state 3a1e396e.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 07: effects e09

The newly available gate route or the same mission transition may release an exit encounter. Map-9 squad controllers sq_exit_a and sq_exit_b are plausible candidates.

Support: unresolved; confidence: low. Cause event candidates: e04, e07.

Features: none. Controller/resource candidates: db9e22b4:1:20, db9e22b4:1:21.

Alternatives: The enemies were already present but occluded.; They belong to an earlier surviving group.; Their activation was armed before the gate visibly opened.

Evidence needed: Actor-to-squad identities and activation records for configs 80d0067c/80d0067d, family 1/indices 20/21, phase 811c9dc5, scope map 9/state 3a1e396e.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 07: effects e16, e18

Repeated rifle hits plausibly defeat the close Imperial Phalanx and make the immediate route easier to traverse.

Support: observation_only; confidence: medium. Cause event candidates: e12, e14, e16.

Features: none. Controller/resource candidates: none.

Alternatives: Earlier ability effects may contribute damage.; The player may simply choose to advance while enemies remain elsewhere.

Evidence needed: Individual damage/death records and squad survivor counts; visible points and bodies do not establish complete encounter clearance.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 07: effects e21

Approaching the circular rock-set door may cause it to open once the current mission state permits passage.

Support: observation_only; confidence: medium. Cause event candidates: e20.

Features: none. Controller/resource candidates: none.

Alternatives: Combat clearance may unlock or schedule opening independently of distance.; An earlier mission transition may have armed an automatic proximity response.; The door may already be opening before its movement is distinguishable.

Evidence needed: Identification of this distinct door, its proximity sensor, permission state, and animation/collision commands.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 07: effects e23

Progress through the connecting corridor may request sequence seq_d_o3_s01. Binding 3d68033c:5:23, config 80d0bb9d, phase 811c9dc5, placement map -1, references resource 80d00a7a containing the matching displayed subtitle. S047 has the corresponding volume name but unresolved map -1.

Support: static_supported; confidence: medium. Cause event candidates: e22.

Features: S047. Controller/resource candidates: 3d68033c:5:23.

Alternatives: Playback may be delayed after an earlier trigger report.; A mission-state change may request the sequence without current volume entry.

Evidence needed: Registered player trajectory and producer/report wiring for S047, source 80d0bbad, volume key 3d68033c:58:50. Its map -1 cannot be treated as this corridor.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 07: effects e26, e28

Reaching the Keep travel destination may complete the Storm the Keep objective and advance to Capture the Spire. S027 provides a map-28 authored destination for phase_7_warbase_goto.

Support: static_supported; confidence: medium. Cause event candidates: e25, e27.

Features: S027. Controller/resource candidates: 33ccb0f0:32:23.

Alternatives: The location banner and objective may use different sensors.; A prior completion report may be presented after the player enters the interior.; The destination point may guide navigation without itself defining completion.

Evidence needed: Completion predicate and acceptance timing for family 32/index 23, config 80d0bb6c, phase 9ceb3562, placement map -1; correlate its map-28 scope with S027 source 80d0bb84.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 07: effects e31

Movement toward the exposed bridge route may request seq_d_o3_s03. Controller 3d68033c:5:25 references 80d00a7c, whose subtitle matches the displayed bridge instruction. Map-28 volume S036 has the corresponding sequence name.

Support: static_supported; confidence: medium. Cause event candidates: e30, e32.

Features: S036. Controller/resource candidates: 3d68033c:5:25.

Alternatives: The sequence was armed or requested earlier and awaited playback.; Another mission predicate requests it; the matching volume name alone does not prove a producer edge.

Evidence needed: A registered crossing of S036, source 80d0bbad/key 3d68033c:58:38, plus native request/playback timestamps. Sequence config 80d0bb9f has placement map -1, phase 811c9dc5, including map-28 scope state 162aa800.

[Unmodified source](../../candidates/sol-spire-07-full-combined/answer.json)

### Chunk 08: effects e07

The Spire-direction subtitle matches resource 80d00a7d, subtitle hash 8c334d27, bound by sequence family 5/key 3d68033c/index 26, config 80d0bba0. Its map-28 scope record lists a sensor-reference candidate to S038, 3d68033c:58:40/source 80d0bbad, rather than S037.

Support: static_supported; confidence: medium. Cause event candidates: e06.

Features: S038. Controller/resource candidates: 3d68033c:5:26.

Alternatives: Earlier native arming or delayed playback could precede the visible ramp crest.; The listed sensor-reference candidate may not be the operative mission producer.; S037 may have another role, but its similar name does not establish this binding.

Evidence needed: Resolve the sensor candidate and producer wiring, then compare accepted reports and playback requests with a registered route. The controller's placement map is -1; its relevant scope is map 28/state 162aa800, phase 811c9dc5.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 08: effects e08, e09

Approaching the bridge combat area may activate player-trigger family 29/key f305afe6/indices 48 or 49, linked to S009 and S010. Bridge squad candidates include family 1/indices 2 and 7, sq_bridge_a_a and sq_bridge_a_b, configs 80d007c8 and 80d007c9, squad-definition sources 80d00748 and 80d0074a. All have map-28 scope state 162aa800 and phase 811c9dc5.

Support: static_supported; confidence: low. Cause event candidates: e05, e06.

Features: S009, S010. Controller/resource candidates: f305afe6:29:48, f305afe6:29:49, f305afe6:1:2, f305afe6:1:7.

Alternatives: The enemies may already exist and jump or move into view.; The broad spawn volume may have been accepted earlier than the visible approach.; A phase transition, timer or unseen prerequisite may activate the encounter.; The visible figures may belong to other bridge squads.

Evidence needed: Actor creation and squad membership evidence, accepted trigger timestamps, registered player position and actual trigger-to-squad producer links. The supplied definitions do not establish those links.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 08: effects e15, e21, e22, e23

Progress through the combat deck may engage the distinct legionary and Phalanx/trench triggers: S011/f305afe6:58:107 to family 29/index 53/config 80d00736, and S015/f305afe6:58:111 to family 29/index 54/config 80d0073b. Both volumes come from source 80d0070c, map 28, phase 811c9dc5, scope state 162aa800.

Support: static_supported; confidence: low. Cause event candidates: e13, e18, e20.

Features: S011, S015. Controller/resource candidates: f305afe6:29:53, f305afe6:29:54.

Alternatives: All opponents may belong to an encounter activated before this interval.; Existing actors may simply move between the deck's occluding cover.; Both overlapping sensors may report during one continuous encounter without causing separate waves.

Evidence needed: Registered volume crossings, native sensor acceptance, squad births and encounter activation records. Enemy type and first visibility alone cannot select a trigger.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 08: effects e09, e14, e17, e19, e23, e34

Repeated weapon hits plausibly cause the observed health reductions, impact effects, falling or disappearing target silhouettes and associated HUD awards.

Support: observation_only; confidence: high. Cause event candidates: e09, e14, e17, e19, e23, e34.

Features: none. Controller/resource candidates: none.

Alternatives: An obscured actor may contribute damage or receive part of a displayed award.; Some silhouettes disappear through occlusion rather than death.

Evidence needed: Continuous target tracking and actor death records would resolve individual kill attribution and squad clearance. The visible evidence supports individual combat outcomes, not an all-members-dead predicate.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 08: effects e12, e29

Combat or equipment experience may cross upgrade thresholds shortly before the two upgrade banners.

Support: unresolved; confidence: medium. Cause event candidates: e09, e10, e11, e28.

Features: none. Controller/resource candidates: none.

Alternatives: Accumulated experience from earlier actions may cause a delayed notification.; The second banner may concern different equipment from the first.; Notification scheduling may delay display beyond the causal award.

Evidence needed: Equipment identity, experience counters and upgrade-award timestamps. No supplied mission trigger is linked to these notices.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 08: effects e27

Passing near the green glowing object during the retreat may cause the later Highlander Type 1 acquisition notice.

Support: unresolved; confidence: low. Cause event candidates: e26.

Features: none. Controller/resource candidates: none.

Alternatives: The green object may be ammunition or another pickup.; The equipment may have been acquired earlier with deferred notification.; A combat award rather than proximity collection may produce the notice.

Evidence needed: A resolved pickup identity and collection event, or an inventory acquisition record with its source.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 08: effects e28, e31

The launcher hit may weaken the Colossus subsequently engaged with the sidearm, and its apparent defeat may influence the player's decision to advance through the illuminated structure.

Support: unresolved; confidence: low. Cause event candidates: e25, e28.

Features: none. Controller/resource candidates: none.

Alternatives: The later Colossus may be a different actor.; The aperture may have been traversable throughout combat.; The player may advance independently of any encounter-clearance condition.

Evidence needed: Continuous actor identity and health tracking, plus aperture collision/state history and mission gate conditions. No visible door transition establishes kill-gated access.

[Unmodified source](../../candidates/sol-spire-08-full-combined/answer.json)

### Chunk 09: effects e09, e12

Progress into the upper arena may report an approach or ascent trigger and advance the encounter to the Cabal hold-off objective.

Support: static_supported; confidence: low. Cause event candidates: e08.

Features: S014, S032. Controller/resource candidates: f305afe6:29:50, 33ccb0f0:29:51, 33ccb0f0:32:29, 33ccb0f0:32:26.

Alternatives: The encounter was armed before this visible approach.; An earlier combat prerequisite or delayed phase transition caused the change.; The visible figures were already active and merely entered view.

Evidence needed: Registered player poses, accepted sensor reports, phase-state changes, and decoded producer links to the objective and squads.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e09, e10, e18, e20

One or more authored preboss squads could supply the opponents encountered around the pillar and side lane.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: S014. Controller/resource candidates: f305afe6:1:19, f305afe6:1:20, f305afe6:1:21, f305afe6:1:22, f305afe6:1:23, f305afe6:1:24.

Alternatives: Opponents belong to another authored squad family or earlier active squad.; Different visible groups belong to different controllers.

Evidence needed: Actor-to-squad identity, decoded squad composition and placement, and activation records; names alone cannot assign these actors.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e11

The displayed Ghost line matches sequence resource 80d00a7f bound to seq_d_o3_s06, family 5, key 3d68033c, index 28.

Support: static_supported; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 3d68033c:5:28.

Alternatives: A different producer requests the same resource.; The sequence was armed earlier and displayed only after a delay.

Evidence needed: The mission request producer and runtime playback state; the subtitle match identifies content without proving request timing.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e22, e24

Encounter progress after the upper-lane fighting may enable the conduit instruction and eye-console objective.

Support: static_supported; confidence: medium. Cause event candidates: e15, e18, e19, e20.

Features: S019, S023, S360, S361, S362. Controller/resource candidates: 33ccb0f0:32:26, 33ccb0f0:32:29, 33ccb0f0:32:33, 33ccb0f0:32:40, 3d68033c:5:29.

Alternatives: Proximity during the return toward the pillar causes the transition.; A timer or earlier satisfied prerequisite schedules the instruction.; A required subset dies while unrelated enemies survive.

Evidence needed: Objective predicates, required squad membership and survivor state, accepted trigger reports, and the request for resource 80d00a80.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e24

Approach to an enabled eye-console device makes the Deploy Ghost prompt available.

Support: static_supported; confidence: medium. Cause event candidates: e23.

Features: S012, S019, S023, S361, S362. Controller/resource candidates: f305afe6:29:51, 33ccb0f0:4:36, 33ccb0f0:4:43, 33ccb0f0:33:53, 33ccb0f0:33:54.

Alternatives: The objective becomes enabled by encounter completion at approximately the same time.; A separate device interaction radius supplies the prompt without requiring pt_boss.; Either nearly coincident console placement could be active.

Evidence needed: Device interaction bounds, enabled-object identity, object-filter state, and accepted pt_boss reports.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e25, e26, e28

An interaction with the prompted console initiates Ghost deployment and subsequent console operation.

Support: static_supported; confidence: medium. Cause event candidates: e24.

Features: S360, S361, S362, S367. Controller/resource candidates: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46, 33ccb0f0:32:33, 33ccb0f0:32:40.

Alternatives: Accepted interaction starts a timed sequence whose later stages need no further proximity.; A separate completion report after deployment starts the opening.; The native operation was armed before the visible hand animation.

Evidence needed: Input acceptance, active device-group member, interaction completion report, and sequence request or object-state timestamps.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e27

Console progress or a related scheduled phase requests resource 80d00a81, bound to seq_d_o3_s08, family 5, key 3d68033c, index 30.

Support: static_supported; confidence: medium. Cause event candidates: e25, e26.

Features: S361, S362. Controller/resource candidates: 3d68033c:5:30.

Alternatives: The subtitle was independently scheduled on interaction acceptance.; Another objective or device report requests the same sequence.

Evidence needed: Decoded producer wiring and runtime request timing; the matching subtitle resource establishes content only.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 09: effects e29, e30, e31, e32, e33, e34

Console operation progresses into a coordinated beam, cable-release, and pillar-disassembly sequence.

Support: static_supported; confidence: medium. Cause event candidates: e25, e26, e28.

Features: S363, S364, S365, S366, S367. Controller/resource candidates: f305afe6:4:42, f305afe6:4:43, f305afe6:4:44, f305afe6:4:45, f305afe6:4:46.

Alternatives: One authored animation controls the entire progression.; Separate object-state commands coordinate the beam, cables, and blocks.; A phase timer begins earlier than the visible mechanism opening.

Evidence needed: Animation ownership, object command links, phase timing, and native sequence execution records. Temporal order alone does not prove each visible stage triggers the next.

[Unmodified source](../../candidates/sol-spire-09-full-combined/answer.json)

### Chunk 10: effects e01, e02, e03, e04, e06, e07

A console operation initiated before this interval may drive the beam, cable release, pillar disassembly, and luminous-form disappearance as one staged environmental sequence. Current frames show these changes without another visible interaction. Map-28 objects S363–S367 provide corresponding authored candidates.

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: S363, S364, S365, S366, S367. Controller/resource candidates: f305afe6:4:42, f305afe6:4:43, f305afe6:4:44, f305afe6:4:45, f305afe6:4:46.

Alternatives: Separate mission-state commands may operate the objects at different stages.; The environmental operation may have been armed by an earlier prerequisite rather than directly by the prior console interaction.

Evidence needed: Object state-transition definitions and producer wiring connecting the accepted console operation to these object controllers; continuous evidence of the preceding interaction.

[Unmodified source](../../candidates/sol-spire-10-full-combined/answer.json)

### Chunk 10: effects e09, e10

Completion of the preceding console/environmental stage may enable the boss encounter and its objective. The authored candidates are boss objective 33ccb0f0:32:37, boss squad f305afe6:1:25, actor f305afe6:2:26, and intro squad f305afe6:1:27. The small pt_boss volume S012 near the console is another possible prerequisite, but its acceptance is not observed.

Support: static_supported; confidence: medium. Cause event candidates: e07.

Features: S012, S021. Controller/resource candidates: f305afe6:29:51, 33ccb0f0:32:37, f305afe6:1:25, f305afe6:2:26, f305afe6:1:27.

Alternatives: An earlier accepted trigger may have armed a delayed encounter before the visible environmental sequence ended.; The boss may already have existed outside the upward-facing camera view.; A mission-state condition or elapsed timer may control the objective independently of the visible disappearance.

Evidence needed: The actual boss activation predicate, native command/report timing, and registered player poses relative to S012. Appearance at 1021 cannot substitute for spawn timing.

[Unmodified source](../../candidates/sol-spire-10-full-combined/answer.json)

### Chunk 10: effects e15, e16, e17, e20, e26

Additional combatants may come from the authored boss-intro, reinforcement, or wave squads. Static records identify f305afe6:1:27 through :1:30, but do not establish which visible actor belongs to them or what enables each squad.

Support: static_supported; confidence: low. Cause event candidates: e11, e12, e17.

Features: none. Controller/resource candidates: f305afe6:1:27, f305afe6:1:28, f305afe6:1:29, f305afe6:1:30.

Alternatives: Enemies may have been present before the boss and simply moved into view.; Reinforcements may be timed, health-gated, clearance-gated, or concurrently activated.; Some appearances may be repeated sightings of the same actors.

Evidence needed: Squad membership and lifecycle records, decoded activation predicates, and a continuous view of entry routes. The referenced squad definitions are not decoded in the supplied encounter graph.

[Unmodified source](../../candidates/sol-spire-10-full-combined/answer.json)

### Chunk 10: effects e13, e14

Incoming damage during the open ramp exchange plausibly motivates retreat into the low shelter, followed by reloading behind its support.

Support: observation_only; confidence: medium. Cause event candidates: e12.

Features: none. Controller/resource candidates: none.

Alternatives: The player may independently be choosing a preferred fighting position or reload location.

Evidence needed: Player input or intent evidence; no authored mission trigger is needed to explain the visible retreat.

[Unmodified source](../../candidates/sol-spire-10-full-combined/answer.json)

### Chunk 10: effects e28, e29

Accumulated rifle and heavy-weapon damage, followed by the sidearm exchange at 1088–1089, plausibly defeats Primus Sha'aull. The bright breakup and +207 award are visible, and the later objective change corroborates the interpretation.

Support: observation_only; confidence: high. Cause event candidates: e11, e12, e17, e19, e20, e24, e28.

Features: none. Controller/resource candidates: f305afe6:2:26, f305afe6:1:25.

Alternatives: Residual ability damage may contribute during the final sidearm exchange.; The exact lethal hit and death-state report can occur between samples.

Evidence needed: Per-actor damage and death-state timing to identify the precise lethal source and native completion report.

[Unmodified source](../../candidates/sol-spire-10-full-combined/answer.json)

### Chunk 10: effects e32, e33

Boss defeat likely completes the kill-boss stage and advances to the console/eye stage. The authored objective candidates are 33ccb0f0:32:37, config 80d0bb58, and 33ccb0f0:32:40, config 80d0bb5b. Both have placement map -1, phase 5cd3a17b, and a map-28 scope record. Network Keys may be an encounter award; the separate engram notice has a less certain acquisition condition.

Support: static_supported; confidence: medium. Cause event candidates: e28, e29.

Features: S021, S023. Controller/resource candidates: 33ccb0f0:32:37, 33ccb0f0:32:40, f305afe6:2:26, f305afe6:1:25.

Alternatives: Progression may require the boss squad's completion report or another combined predicate.; Item notices may include proximity pickups or delayed awards unrelated to the exact objective-transition instant.; Other enemies visibly remain, so arena-wide clearance is not demonstrated.

Evidence needed: Decoded objective predicates and reward dispatch links. The named incoming/completion sequence bindings 33ccb0f0:5:38, :5:39, :5:41, and :5:42 contain null resource sentinels and do not supply that wiring.

[Unmodified source](../../candidates/sol-spire-10-full-combined/answer.json)

### Chunk 11: effects e09, e10

Approaching the enabled eye console exposes Deploy Ghost; subsequent interaction input initiates the visible deployment. The likely post-boss stage is button_c, whose object 33ccb0f0:4:43 binds dg_m05_eyeconsole.

Support: static_supported; confidence: medium. Cause event candidates: e04, e08, e09.

Features: S019, S023, S361, S362, S367. Controller/resource candidates: 33ccb0f0:32:40, 33ccb0f0:4:43, 33ccb0f0:4:36, 33ccb0f0:33:54, 33ccb0f0:61:108.

Alternatives: The nearly coincident button_b object shares the template and device-group binding.; An earlier prerequisite may have enabled the console before this approach.; Native acceptance may precede the visible deployment animation.

Evidence needed: Input and device-group acceptance timestamps, active placement state, and runtime resolution of the button_c object filter and slot reference. A registered pose would additionally constrain interaction distance.

[Unmodified source](../../candidates/sol-spire-11-full-combined/answer.json)

### Chunk 11: effects e11, e12, e13

The accepted Ghost interaction starts console processing, followed by a delayed visual change in the circular face.

Support: static_supported; confidence: medium. Cause event candidates: e10.

Features: S360, S362, S367. Controller/resource candidates: 33ccb0f0:4:32, 33ccb0f0:4:43, f305afe6:4:46.

Alternatives: The visual change could follow a mission timer or predicate armed before Ghost became visible.; A separate animation controller may own the face transition.; The visible effect need not coincide with logical Eye acquisition.

Evidence needed: Animation ownership and start/completion reports, the accepted device interaction, and the mission predicate that changes the eye/cage state. The samples cannot establish an exact processing duration.

[Unmodified source](../../candidates/sol-spire-11-full-combined/answer.json)

### Chunk 11: effects e14, e15, e16

Completion of the post-boss console/Eye stage satisfies the final mission predicate, producing mission completion, the next quest step, and the displayed Eye-charged subtitle.

Support: static_supported; confidence: medium. Cause event candidates: e10, e12, e13.

Features: S023, S362, S367. Controller/resource candidates: 33ccb0f0:32:40, 33ccb0f0:5:42, 33ccb0f0:4:43.

Alternatives: Mission completion may follow a fixed delay from accepted interaction rather than visual animation completion.; A combined predicate may include earlier unseen prerequisites.; The final objective, quest update, and subtitle may be sibling effects of a common mission state.

Evidence needed: The final objective's producer logic and runtime completion report, quest-update trigger, and visual-animation completion signal. Sequence binding 33ccb0f0:5:42 has a null resource sentinel and zero duration, so its name supplies no playable outro or proven delay.

[Unmodified source](../../candidates/sol-spire-11-full-combined/answer.json)

### Chunk 11: effects e16

A mission-final dialogue sequence displays the matching Eye-charged subtitle after completion. Supplied candidates 3d68033c:5:34 and 3d68033c:5:37 reference resources 80d00a85 and 80d00a88 respectively; both contain the displayed text.

Support: static_supported; confidence: low. Cause event candidates: e14.

Features: none. Controller/resource candidates: 3d68033c:5:34, 3d68033c:5:37.

Alternatives: Either candidate may supply or participate in the subtitle presentation.; A shared producer may trigger both completion UI and dialogue.; Sequence execution may be armed before the first visible subtitle.

Evidence needed: Runtime sequence identity, start/report timestamps, and subtitle dispatch ownership. The catalog alone does not prove either sequence executed, and no audio can distinguish playback.

[Unmodified source](../../candidates/sol-spire-11-full-combined/answer.json)

### Chunk 11: effects e19

Passing over the green glowing ground item collects an item that produces the subsequent Psi Tempus III notice.

Support: observation_only; confidence: medium. Cause event candidates: e18.

Features: none. Controller/resource candidates: none.

Alternatives: The notice could be delayed from another pickup or award.

Evidence needed: Continuous pickup visibility or a timestamped inventory acquisition record connecting the ground item to Psi Tempus III.

[Unmodified source](../../candidates/sol-spire-11-full-combined/answer.json)

### Chunk 11: effects e27

Expiry of the displayed mission-end countdown initiates the dark loading transition.

Support: observation_only; confidence: high. Cause event candidates: e14, e24, e25, e26.

Features: none. Controller/resource candidates: none.

Alternatives: An unobserved manual exit could coincide with countdown expiry.; The nearby opening could theoretically relate to another transition, although no entry is shown.

Evidence needed: A mission-end timer or transition-reason report and input history. Subsequent frames are required to identify the destination.

[Unmodified source](../../candidates/sol-spire-11-full-combined/answer.json)

