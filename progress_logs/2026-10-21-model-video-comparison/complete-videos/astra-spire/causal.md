# astra: spire complete-video reconstruction

12/12 chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.

No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.

[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)
## Causal hypotheses

Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.

### Chunk 00: effects e08, e09, e13

Mission initialization and arrival presentation make the first objective and introductory subtitle available. The objective may already be active before its compact HUD label is visible.

Support: static_supported; confidence: medium. Cause event candidates: e07.

Features: none. Controller/resource candidates: 33ccb0f0:32:0, 3d68033c:5:4.

Alternatives: Initialization arms the native sequence before arrival, with visible playback deferred until the world or HUD is ready.; A player-ready event or an unobserved arrival sensor starts presentation.; The objective label is temporarily hidden by the mission banner or Ghost overlay.

Evidence needed: A runtime activation trace distinguishing mission-state setup, player readiness, sequence start, and HUD publication. Static objective 33ccb0f0:32:0 is family 32 player_objective, phase 2ce0643f, placed tag 80d0bb10, config 80d0bb69, placement map -1 unresolved; object 80d0065e includes scopes map 18/state ba6a188c and map 1/state 295069d0, both state_index 0. These scopes do not establish an arrival-volume trigger.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e09

Sequence controller seq_d_o1_s01 is a strong candidate for the displayed arrival subtitle because its bound resource contains the matching line.

Support: static_supported; confidence: high. Cause event candidates: e08.

Features: none. Controller/resource candidates: 3d68033c:5:4.

Alternatives: Another producer requests the same subtitle resource.; The sequence is armed earlier than its visible subtitle presentation.

Evidence needed: The runtime sequence producer and start time. The supplied binding is key 3d68033c, family 5 sequence, index 4; placed tag 80d0bb31, config 80d0bb8a, phase 811c9dc5, placement map -1 unresolved. Object 80d0065f includes Barrens scope map 18/state ba6a188c and Scablands scope map 1/state 295069d0. Resource 80d00a67, component 80d00a8c, one_shots index 0 references subtitle bank 80d00ac9/hash 3496e829 and a 2.732-second duration field. This supports resource identity, not exact screen duration or audible playback.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e12

The player selects vehicle summoning after opening Ghost navigation, causing the vehicle mount transition.

Support: observation_only; confidence: high. Cause event candidates: e11.

Features: none. Controller/resource candidates: none.

Alternatives: A separate summon input follows the displayed prompt; the specific button press is unseen.

Evidence needed: Input recording or intermediate frames showing the summon activation and vehicle appearance.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e18

Traversal through the rock corridor reaches the Scablands region and causes its location banner to appear.

Support: observation_only; confidence: high. Cause event candidates: e17.

Features: none. Controller/resource candidates: none.

Alternatives: The native map transition occurs earlier and banner presentation is delayed.; A location-display volume differs from the native bubble boundary.

Evidence needed: Registered player positions plus region-display and bubble-transition events. The supplied aliases identify maps 18 and 1 but do not supply the observed crossing time.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e20, e28

Approach to the Scablands defenses may activate or reveal locally authored trench and gate encounters. Candidate occupancy monitors reference explicit map-1 volumes, but none is registered to the observed route.

Support: unresolved; confidence: low. Cause event candidates: e18, e19, e26.

Features: S055, S057, S059, S061, S063. Controller/resource candidates: 61f2c2cd:28:69, 61f2c2cd:28:70, 61f2c2cd:28:72, 61f2c2cd:28:73, 61f2c2cd:28:74, 61f2c2cd:1:17, 61f2c2cd:1:18, 61f2c2cd:1:20, 61f2c2cd:1:21, 61f2c2cd:1:23, 61f2c2cd:1:24, 61f2c2cd:1:28, 61f2c2cd:1:30.

Alternatives: Enemies are already active before the player arrives and only become visible after occlusion clears.; Earlier passage through a larger sensor armed the encounter before the first sighting.; Different trench and gate squads account for different visible enemies.; The post-passage enemies belong to an already active group rather than a new wave.

Evidence needed: Registered camera/player positions, actor-to-squad identities, and monitor activation reports. All listed local controllers belong to object 80d0be35, phase 811c9dc5, scope map 1/state 295069d0/state_index 0. Family-28 monitors 69/70/72/73/74 use configs 80d123a9/80d123aa/80d123ac/80d123ad/80d123ae and respectively reference S057=61f2c2cd:58:141, S063=:58:190, S059=:58:150, S061=:58:170, S055=:58:130, all from geometry source tag 80d1238f. Family-1 squad indices 17/18 are trenchleft1, 20/21 trenchright1, 23/24 trenchmid, 28 gate_bridge, and 30 gate_low. The gate volumes S059 and S061 have almost overlapping XYZ bounds, so even proximity would not uniquely select a controller or phase.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e22, e24

The player's gunfire damages and probably defeats the individually targeted defenders.

Support: observation_only; confidence: medium. Cause event candidates: e20, e21.

Features: none. Controller/resource candidates: none.

Alternatives: An earlier thrown effect contributes to damage.; Some disappearance is obscuration or movement rather than a confirmed death.; Unseen surviving members remain elsewhere.

Evidence needed: Intermediate death frames or actor health/death records. No squad-completion or objective-transition evidence accompanies these apparent individual defeats.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e27

Moving through the defeated enemies' vicinity causes proximity collection of an Encrypted Engram.

Support: observation_only; confidence: medium. Cause event candidates: e24, e25, e26.

Features: none. Controller/resource candidates: none.

Alternatives: The pickup originated from the earlier defender.; An item was already present.; The notification is delayed relative to collection.

Evidence needed: A visible dropped item and collection frame, or an inventory acquisition event with source actor and time.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 00: effects e13, e15

The displayed Warbase objective plausibly corresponds to the initial authored Rubicon navigation phase, whose completion candidate is a map-20 bubble reference rather than the Scablands kills.

Support: static_supported; confidence: medium. Cause event candidates: e08.

Features: S024. Controller/resource candidates: 33ccb0f0:32:0, 33ccb0f0:29:44, 33ccb0f0:55:87, 33ccb0f0:5:1, 33ccb0f0:5:2.

Alternatives: The HUD text is supplied by another objective producer.; Unprovided runtime conditions gate completion beyond the bubble reference.; The visible navigation diamond is an intermediate guidance point rather than the authored destination point.

Evidence needed: The HUD objective identifier and runtime objective-completion inputs. S024 is source tag 80d0bb84, key 33ccb0f0:44:83, map 20, named phase_1_rubicon_goto.pf_objective_goto._nav_point; it is a destination candidate, not an observed player position. Family-29 trigger index 44, placed tag 80d0069c/config 80d0069e, references family-55 bubble_reference index 87, placed tag 80d0069d/config 80d0069f. Both are phase 2ce0643f, object 80d0006d, scope map 20/state 06c81f49/state_index 0. Incoming/completion family-5 indices 1/2 have unresolved placement map -1 and null resource bindings in configs 80d0bb6a/80d0bb6b, so they do not independently explain the arrival subtitle. No completion of this phase is observed.

[Unmodified source](../../candidates/astra-spire-00-full-combined/answer.json)

### Chunk 01: effects e03, e06, e07, e09

Scablands gate occupancy may activate or maintain the encountered enemies. Supplied candidates include S059/61f2c2cd:58:150 and S061/61f2c2cd:58:170, both source 80d1238f, with family-28 monitors 61f2c2cd:28:72/config 80d123ac and 61f2c2cd:28:73/config 80d123ad. Their phase is 811c9dc5 and scope is state 295069d0/map 1/index 0. Related family-1 squad definitions include gate-bridge index 28/config 80d12452 and gate-low index 30/config 80d0be9a.

Support: static_supported; confidence: low. Cause event candidates: e04, e10.

Features: S059, S061. Controller/resource candidates: 61f2c2cd:28:72, 61f2c2cd:28:73, 61f2c2cd:1:28, 61f2c2cd:1:30.

Alternatives: Actors were already active before 90 seconds and became visible through movement.; Other overlapping gate, command-area, or trench encounters supplied some actors.; Airborne movement is ordinary traversal by existing actors.

Evidence needed: Registered camera/player positions, active placement scopes, and actor-to-squad identity or activation records. The listed movement events are candidate opportunities for occupancy, not established causes of earlier enemy sightings.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 01: effects e16, e17

Defeating the last visibly engaged Centurion may have left the local route quiet enough for the player to leave, but no mission gate is shown opening.

Support: observation_only; confidence: low. Cause event candidates: e15.

Features: none. Controller/resource candidates: none.

Alternatives: The exit was accessible throughout and departure was simply a player choice.; An earlier unseen prerequisite had already enabled onward progression.; Other enemies remained outside the camera view.

Evidence needed: Evidence of the exit being blocked before the defeat, a verified kill-count condition, or an objective-state transition tied to that enemy.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 01: effects e18

The player selected the vehicle summon action after opening Nav Mode.

Support: observation_only; confidence: high. Cause event candidates: e17.

Features: none. Controller/resource candidates: none.

Alternatives: A vehicle-related input occurred after dismissing the overlay rather than directly selecting its displayed option.

Evidence needed: Input evidence or denser frames between 170 and 171 would establish the exact action; the mounted outcome is already visible.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 01: effects e20

An armed seq_d_o1_s03 sequence responded to its candidate sensor volume during canyon traversal. S040 is tv_seq_d_o1_s03, source 80d0bbad/resource 3d68033c:58:43, with unresolved map -1. Family-5 controller 3d68033c:5:6/config 80d0bb8c references that resource and binds sequence 80d00a69, whose subtitle hash e9fc67f5 in bank 80d00ac9 matches the displayed message. The controller has phase 811c9dc5, unresolved placement map -1, and multiple scopes including Scablands and Rubicon.

Support: static_supported; confidence: medium. Cause event candidates: e19.

Features: S040. Controller/resource candidates: 3d68033c:5:6.

Alternatives: A prior sensor report armed or scheduled the sequence before the subtitle became visible.; Playback waited for another prerequisite or dialogue queue.; A mission transition invoked the sequence through a path not resolved by the supplied graph.

Evidence needed: Registered trajectory against S040 plus controller activation, sensor-report, and subtitle-start timing. The authored approximately 3.903-second sequence duration must not be treated as a measured visible-subtitle duration.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 01: effects e21, e22

Entering the Rubicon bubble may satisfy the phase_1_rubicon_goto condition and permit the next objective. The supplied family-29 player trigger 33ccb0f0:29:44/config 80d0069e references family-55 bubble resource 33ccb0f0:55:87/config 80d0069f, both map 20, phase 2ce0643f, scope state 06c81f49/index 0. S024 is the associated goto nav point from source 80d0bb84, not necessarily an arrival-radius trigger.

Support: static_supported; confidence: medium. Cause event candidates: e19.

Features: S024. Controller/resource candidates: 33ccb0f0:29:44, 33ccb0f0:55:87, 33ccb0f0:32:0.

Alternatives: Objective progression occurred during the canyon ride and the HUD title appeared later.; Another armed prerequisite combined with bubble entry.; The location banner and objective update have separate producers.

Evidence needed: Native bubble-entry and objective-state timing, and the decoded predicate connecting arrival to the next objective. Family-32 objective 33ccb0f0:32:0/config 80d0bb69 retains unresolved placement map -1 and multiple scopes; it is not itself a measured player location.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 01: effects e23, e25, e27, e29

Regional occupancy or a local Rubicon trigger may activate ambient defenders. S303/tv_psions, source 80d1a7e6/resource 21709520:58:57, is linked to family-29 trigger 21709520:29:47/config 80d1a7ec. The broader S301/tv_bubble links to 21709520:29:45/config 80d1a7ea. Both use phase 811c9dc5 and scope state 06c81f49/map 20/index 0.

Support: static_supported; confidence: low. Cause event candidates: e21, e24.

Features: S301, S303. Controller/resource candidates: 21709520:29:45, 21709520:29:47.

Alternatives: The defenders existed before arrival and were revealed by changing sightlines.; Bubble-wide activation, rather than S303, supplied the enemies.; Different squads supplied the Psions and bunker defenders.

Evidence needed: Volume registration and actor-controller provenance. The supplied sq_nomansland, sq_nomansland_b, sq_bunker_a, and sq_bunker_b definitions, family 1/key 21709520/indices 1–4/configs 80d1a802–80d1a805, are contextual candidates, not assignments established by their names.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 01: effects e05, e26, e30

Moving through nearby dropped-item positions likely produced the item notifications.

Support: observation_only; confidence: medium. Cause event candidates: e04, e25, e29.

Features: none. Controller/resource candidates: none.

Alternatives: A notification was delayed after an earlier collection.; One drop yielded multiple notifications.; Some rewards were delivered without walking over the visible pickup.

Evidence needed: Continuous pickup tracking or item-award provenance; temporal proximity to a defeat alone cannot identify the source enemy.

[Unmodified source](../../candidates/astra-spire-01-full-combined/answer.json)

### Chunk 02: effects e01, e03, e04, e07

The defenders may have been active through regional occupancy or an earlier local trigger. Static candidates are S301/tv_bubble, resource 21709520:58:55, source 80d1a7e6, linked to player-trigger family 29/index 45/config 80d1a7ea; S303/tv_psions, resource 21709520:58:57, linked to family 29/index 47/config 80d1a7ec; and occupancy-monitor family 28/index 48/config 80d1a7ed, referencing bubble-reference family 55/index 114/config 80d1a7ee. These belong to object 80d0bf2c, phase 811c9dc5, scope state 06c81f49/map 20/index 0.

Support: static_supported; confidence: low. Cause event candidates: unresolved.

Features: S301, S303. Controller/resource candidates: 21709520:29:45, 21709520:29:47, 21709520:28:48, 21709520:55:114.

Alternatives: Defenders were already active before 190.; Mission state or another unobserved condition enabled them.; Visible arrival reflects movement or newly exposed sightlines rather than activation.

Evidence needed: Registered player positions, native trigger and occupancy reports, and actor activation records linked to controller identities.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 02: effects e03, e04, e07, e12

The bunker encounters are compatible with authored squad family 1 controllers 21709520:1:3/sq_bunker_a and 21709520:1:4/sq_bunker_b. Their configs are 80d1a804 and 80d1a805, squad definitions 80d1a7f1 and 80d1a7f2, and placement sources 80d1a7b1 and 80d1a7b2. Both are object 80d0bf2c, phase 811c9dc5, scope state 06c81f49/map 20/index 0. This supports candidate encounter organization, not a verified spawn rule.

Support: static_supported; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 21709520:1:3, 21709520:1:4.

Alternatives: Actors belong to adjacent squads and moved toward the bunker.; The two visible frontages are parts of the same authored encounter.; Both squads were enabled before this interval.

Evidence needed: Actor-to-squad identity and registered encounter placement data connecting each bunker frontage to a specific squad.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 02: effects e15, e16, e17, e19, e23, e25, e27, e28, e30, e32

Later defenders may belong to the authored defensive-wall and courtyard squads rather than successive newly triggered waves. Relevant family 1 candidates are indices 5, 6, 7, 8, and 9 under key 21709520: sq_defensive_wall_mid, sq_defensive_wall_flank, sq_defensive_wall_under, sq_courtyard_front, and sq_courtyard_rear. Configs are respectively 80d1a806, 80d1a807, 80d1a808, 80d1a809, and 80d1a80a; squad definitions are 80d1a7f3 through 80d1a7f7. All share object 80d0bf2c, phase 811c9dc5, scope state 06c81f49/map 20/index 0.

Support: static_supported; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 21709520:1:5, 21709520:1:6, 21709520:1:7, 21709520:1:8, 21709520:1:9.

Alternatives: Some actors belong to authored floor squads or other nearby squads.; Some reinforcements activate during the interval.; All are existing defenders revealed by the player's repeated changes in facing.

Evidence needed: Actor identities, squad activation records, and spatial registration; the images alone cannot distinguish existing populations from reinforcements.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 02: effects e06

Accumulated player ability energy reached readiness after the preceding combat and movement past pickups.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02, e03, e04, e05.

Features: none. Controller/resource candidates: none.

Alternatives: Passive energy gain supplied the final increment.; A pickup or earlier unseen action contributed.

Evidence needed: Continuous ability-meter history and a record of energy awards; no mission trigger should be inferred from the readiness banner alone.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 02: effects e13, e26

Accumulated combat progression plausibly produced the upgrade and pulse-rifle Grimoire notifications.

Support: observation_only; confidence: medium. Cause event candidates: e12, e23, e25.

Features: none. Controller/resource candidates: none.

Alternatives: The notices were delayed from earlier accumulated progress.; The upgrade concerns equipped gear whose progression threshold was reached through several actions.

Evidence needed: Progression counters and notification dispatch timing. These notices do not demonstrate a mission phase change.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 02: effects e22

The hand action at 274 may have caused the electrical effect, nearby casualty, and associated kill-progress update seen by 277; moving through the resulting pickup area may have produced the equipment notification.

Support: observation_only; confidence: low. Cause event candidates: e21.

Features: none. Controller/resource candidates: none.

Alternatives: The flash includes an enemy attack.; The body or pickups were already present outside the previous view.; The progress update includes earlier kills and the item notification comes from a different pickup.

Evidence needed: Subsecond views of the projectile, impact, target states, pickup collection, and notification onset.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 02: effects e09, e20, e26, e29

Local enemy suppression may have made advancement easier, but the visible route appears traversable without a demonstrated kill-gated opening.

Support: observation_only; confidence: medium. Cause event candidates: e07, e19, e25, e28.

Features: none. Controller/resource candidates: none.

Alternatives: An earlier unseen prerequisite had already unlocked the route.; Combat and movement were independent player choices.; An offscreen gate changed without being captured.

Evidence needed: Continuous views of relevant barriers and runtime prerequisite state. The bunker entrance is visibly open before its occupant is shot.

[Unmodified source](../../candidates/astra-spire-02-full-combined/answer.json)

### Chunk 03: effects e05, e12, e15

A previously armed firebase population system, possibly involving pt_psions, accounts for the Psions encountered around the equipment. S303/tv_psions is resource 21709520:58:57, source 80d1a7e6, map 20, referenced by player-trigger family 29/key 21709520/index 47, placed source 80d1a7da, config 80d1a7ec, phase 811c9dc5, scope 06c81f49/map 20/index 0.

Support: static_supported; confidence: low. Cause event candidates: unresolved.

Features: S303. Controller/resource candidates: 21709520:29:47.

Alternatives: These enemies were already present before the interval.; Other firebase squads supply the visible Psions.; A sensor was activated earlier and its effects became visible only after movement or occlusion changed.

Evidence needed: Registered player trajectory, active phase and sensor reports, and actor-to-squad membership with creation times.

[Unmodified source](../../candidates/astra-spire-03-full-combined/answer.json)

### Chunk 03: effects e18, e19

Launcher damage followed by rifle hits likely depleted the Colossus's remaining health.

Support: observation_only; confidence: medium. Cause event candidates: e16, e18.

Features: none. Controller/resource candidates: none.

Alternatives: The launcher also struck other nearby enemies.; Some of the displayed progression increment came from another target or delayed award.

Evidence needed: Continuous target-health and terminal-body visibility across the explosion and final rifle bursts.

[Unmodified source](../../candidates/astra-spire-03-full-combined/answer.json)

### Chunk 03: effects e21, e22

The player departs through an available passage after the final visible firebase engagements. A combat-clear prerequisite is possible but is not demonstrated.

Support: unresolved; confidence: low. Cause event candidates: e19, e20.

Features: none. Controller/resource candidates: none.

Alternatives: The passage was traversable throughout the fight.; An earlier unseen prerequisite had already enabled passage.; A proximity-controlled door or camera angle accounts for the changing entrance view independently of kills.

Evidence needed: Door-state evidence before and after combat, authoritative gate conditions, and surviving squad counts.

[Unmodified source](../../candidates/astra-spire-03-full-combined/answer.json)

### Chunk 03: effects e25, e26, e27

Progress through the tunnel exit and into the Rubicon Wastes approach may satisfy a location-sensitive mission transition. S043/tv_seq_d_o1_s06 is map-14 resource 3d68033c:58:46, source 80d0bbad. Sequence family 5/key 3d68033c/index 9 references it as a sensor candidate; placed source 80d0bb36, config 80d0bb8f, object 80d00693, phase 811c9dc5, scope fada0975/map 14/index 0. Its placement map remains -1. Binding resource 80d00a6c lies outside the verified cohort, so it does not establish the subtitle's content or exact playback trigger.

Support: static_supported; confidence: low. Cause event candidates: e24, e25.

Features: S043. Controller/resource candidates: 3d68033c:5:9.

Alternatives: The objective and subtitle use separate triggers.; Native execution was armed earlier and playback was delayed until the exit.; A phase transition or prior prerequisite, rather than a fresh volume entry, caused the display.; The region banner uses an independent region-presentation boundary.

Evidence needed: A registered path through S043, sequence sensor and execution timestamps, and a verified binding from the sequence resource to the displayed subtitle and objective.

[Unmodified source](../../candidates/astra-spire-03-full-combined/answer.json)

### Chunk 03: effects e26, e28

The tower-directed objective may correspond to the authored phase_3_mesa_goto objective and its destination point S025. S025 is map-14 activity resource 33ccb0f0:44:88, source 80d0bb84. Candidate player-objective family 32/key 33ccb0f0/index 3 uses placed source 80d0bb0a and config 80d0bb63 in phase c72442ed; inspected placements retain map -1 and include scope 06c81f49/map 20/index 0. Matching native names and a nearby destination do not establish the HUD text binding.

Support: static_supported; confidence: low. Cause event candidates: e25.

Features: S025. Controller/resource candidates: 33ccb0f0:32:3.

Alternatives: The displayed objective is controlled by another phase or localization binding.; The objective became active before it was visibly presented at the exit.

Evidence needed: Objective-text bindings, active phase transition records, and waypoint-to-activity-point registration.

[Unmodified source](../../candidates/astra-spire-03-full-combined/answer.json)

### Chunk 03: effects e30, e31, e35, e36

The tower approach encounters may draw from tower1 or carrot populations, whose authored areas overlap the candidate approach region. S176/resource 77e0c26a:58:120 and S179/resource 77e0c26a:58:136, source 80d12ced, map 14, are referenced by occupancy-monitor family 28/key 77e0c26a/indices 64 and 66. Their placed sources are 80d12c70 and 80d12c72, configs 80d12d04 and 80d12d06, phase 811c9dc5, scope fada0975/map 14/index 0. Candidate squads are family 1/indices 45, 46 and 51, with definitions 80d0bd87, 80d12d2d and 80d12d30 respectively; the inspected definition dictionary does not provide those squad payloads.

Support: static_supported; confidence: low. Cause event candidates: e28.

Features: S176, S179. Controller/resource candidates: 77e0c26a:28:64, 77e0c26a:28:66, 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:1:51.

Alternatives: The visible enemies were already active before approach.; The first targets and later Phalanxes belong to different populations.; Another player's presence or an earlier timer state affected population readiness.; The camera reveals pre-existing enemies without any new activation.

Evidence needed: Actor membership and creation records, monitor occupancy reports, active population state, and registered player positions. Nearby-player notices alone are insufficient.

[Unmodified source](../../candidates/astra-spire-03-full-combined/answer.json)

### Chunk 04: effects e03, e05, e07, e10

Tower-area occupancy may have enabled or maintained authored tower1, tower2, or carrot encounters before the enemies entered view. S176/S178/S179 are source 80d12ced, resources 77e0c26a:58:120/:130/:136; their family-28 monitors are indices 64/65/66 in phase 811c9dc5, scope fada0975/map 14/index 0.

Support: static_supported; confidence: low. Cause event candidates: e01, e04, e09.

Features: S176, S178, S179. Controller/resource candidates: 77e0c26a:28:64, 77e0c26a:28:65, 77e0c26a:28:66.

Alternatives: Enemies were already active before 390.; Another player or an earlier mission condition activated them.; Some visible enemies belong to a different overlapping encounter.

Evidence needed: Registered positions, activation/report timestamps, and entity-to-squad membership. Static monitor existence does not identify the runtime producer.

[Unmodified source](../../candidates/astra-spire-04-full-combined/answer.json)

### Chunk 04: effects e16

Approaching the terminal may have satisfied a proximity condition associated with S044, source 80d0bbad/resource 3d68033c:58:47. Sequence family 5/key 3d68033c/index 10, config 80d0bb90, references this volume; it retains placement map -1, phase 811c9dc5, with a scope fada0975/map 14/index 0 instance under object 80d00693.

Support: static_supported; confidence: medium. Cause event candidates: e15.

Features: S044, S017. Controller/resource candidates: 3d68033c:5:10.

Alternatives: The subtitle is dispatched by objective progression or terminal availability.; A sequence was armed earlier and played after a delay.

Evidence needed: A verified subtitle-to-sequence binding plus runtime arming, sensor-report, and playback timestamps. Resource 80d00a6d and the static duration do not independently establish observed playback.

[Unmodified source](../../candidates/astra-spire-04-full-combined/answer.json)

### Chunk 04: effects e17, e18

The completed hold interaction at the console accepts Ghost deployment and starts the visible scan. S474's dg_m05_mesa_ghost device-group binding and adjacent S017 objective point support the terminal association.

Support: static_supported; confidence: high. Cause event candidates: e15.

Features: S017, S474. Controller/resource candidates: 77e0c26a:4:54, 33ccb0f0:32:6, 33ccb0f0:61:91.

Alternatives: The interaction was enabled by an earlier unseen prerequisite.; The nearby S473 placement participates in the same visual console, although S474's device-group binding is the stronger match.

Evidence needed: Runtime accepted-use and object-token records to confirm the exact native object and prerequisite. Visible deployment already distinguishes acceptance from prompt display.

[Unmodified source](../../candidates/astra-spire-04-full-combined/answer.json)

### Chunk 04: effects e16, e17

Defeating the last visible platform enemies may have enabled the terminal interaction.

Support: unresolved; confidence: low. Cause event candidates: e13, e14.

Features: none. Controller/resource candidates: none.

Alternatives: The terminal was usable throughout combat.; Proximity alone exposed the prompt.; A different actor or earlier unseen encounter state satisfied the prerequisite.

Evidence needed: Terminal availability before the last engagements, complete squad state, and an authored or runtime dependency from encounter completion to interaction enablement.

[Unmodified source](../../candidates/astra-spire-04-full-combined/answer.json)

### Chunk 04: effects e19, e21, e22

Accepted terminal use and the ensuing scan plausibly advance the mission from the mesa interaction to travel toward the gatehouse. Candidate objective controllers are family 32/key 33ccb0f0/index 6, phase a3ff7388/config 80d0bb7a, and index 9, phase d44b7882/config 80d0bb66; both retain placement map -1 and have map-14 scoped instances.

Support: static_supported; confidence: medium. Cause event candidates: e17, e18.

Features: S017, S026, S474. Controller/resource candidates: 33ccb0f0:32:6, 33ccb0f0:32:9.

Alternatives: Phase advancement occurs at interaction acceptance, with later animation and subtitle presentation.; Scan completion or a timer advances the phase.; Leaving the terminal area supplies an additional condition.

Evidence needed: Objective-state transition timestamps and the terminal completion/report chain. The phase-4 incoming and completion sequence bindings have null resource sentinels and cannot be treated as proof of the visible dialogue.

[Unmodified source](../../candidates/astra-spire-04-full-combined/answer.json)

### Chunk 04: effects e25

Vehicle summoning from navigation mode leads to mounting the Sparrow and the third-person travel view.

Support: observation_only; confidence: high. Cause event candidates: e24.

Features: none. Controller/resource candidates: none.

Alternatives: The precise command may have been entered between the sampled frames.

Evidence needed: Input timing would identify the exact command instant; the visible mount already supports the behavioral transition.

[Unmodified source](../../candidates/astra-spire-04-full-combined/answer.json)

### Chunk 05: effects e06, e09

Arrival in the gatehouse region advances the mission from its gatehouse approach phase into the gate-opening phase. A relevant supplied candidate is phase_5_gatehouse_goto player trigger 33ccb0f0:29:46, config 80d00641, placed tag 80d005f6, referencing bubble 33ccb0f0:55:92. Its object is 80d005f0, phase d44b7882, scope 3a1e396e/map 9/state index 0. The associated approach objective is 33ccb0f0:32:9, config 80d0bb66; the wall objective is 33ccb0f0:32:13, config 80d0bb6f, phase 59f177c7. Both objective placements retain map -1 despite their map-9 scoped instances.

Support: static_supported; confidence: medium. Cause event candidates: e04, e10.

Features: S026. Controller/resource candidates: 33ccb0f0:29:46, 33ccb0f0:55:92, 33ccb0f0:32:9, 33ccb0f0:32:13.

Alternatives: A prior prerequisite already armed the phase and presentation was deferred until region entry.; Restriction, location banner, and objective presentation may use separate conditions.

Evidence needed: Runtime phase changes and trigger reports synchronized with the HUD, including the exact bubble-membership condition. S026 is only a destination activity point, source 80d0bb84/key 33ccb0f0:44:95, not the trigger's geometric boundary.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e07, e08

Approaching the entrance may activate a door-access sequence and spatial dialogue playback. The invitation subtitle matches sequence resource 80d00a70, subtitle bank 80d00ac9/hash 383995a5. Sequence controller 3d68033c:5:13, config 80d0bb93, placed tag 80d0bb3a, has a sensor-reference candidate to S045/3d68033c:58:48, source 80d0bbad. Its map-9 instance belongs to object 80d005ad, scope 3a1e396e/state index 0, phase 811c9dc5. Both sequence placement and S045 retain unresolved map -1.

Support: static_supported; confidence: medium. Cause event candidates: e04, e06.

Features: S045. Controller/resource candidates: 3d68033c:5:13.

Alternatives: The door was opened by an earlier mission-state change, with dialogue triggered separately by proximity.; Door accessibility and subtitle presentation are separate effects of a common phase transition.

Evidence needed: A registered door identity, native device-state changes, and sequence start/report timestamps. The supplied subtitle match does not establish that the sequence itself operates the door.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e11

The trap-warning subtitle may be spatially activated on the chamber approach. The displayed text matches resource 80d00a71, subtitle bank 80d00ac9/hash d85b9363. Controller 3d68033c:5:14 has config 80d0bb94, placed tag 80d0bb3b, and a sensor-reference candidate to map-9 volume S046/3d68033c:58:49, source 80d0bbad. The relevant instance is object 80d005ad, scope 3a1e396e/map 9/state index 0, phase 811c9dc5; sequence placement remains map -1.

Support: static_supported; confidence: medium. Cause event candidates: e10.

Features: S046. Controller/resource candidates: 3d68033c:5:14.

Alternatives: A timer or queued dialogue condition releases the subtitle after an earlier trigger.; The controller was armed earlier and only reports or presents after a later condition.

Evidence needed: Registered player trajectory through S046 and native sequence arming, sensor-report, and presentation times. Authored duration 1.298 seconds is not an observed trigger delay.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e13, e14, e16

Movement deeper into the chamber may satisfy the gatehouse wall trigger and initiate the ambush phase. S031 is volume 33ccb0f0:58:60, source 80d0bb85, map 9, linked to player_trigger family 29/controller 33ccb0f0:29:47, config 80d0062f, placed tag 80d005f3. The ambush player_objective is family 32/controller 33ccb0f0:32:16, config 80d0bb72, placed tag 80d0bb19, placement map -1. Both relevant instances use object 80d005f0, phase 59f177c7, scope 3a1e396e/map 9/state index 0.

Support: static_supported; confidence: medium. Cause event candidates: e10, e12.

Features: S031. Controller/resource candidates: 33ccb0f0:29:47, 33ccb0f0:32:16.

Alternatives: An earlier S031 entry armed a delayed encounter, with 531 only marking HUD presentation.; A timer, prior state prerequisite, or different player report advanced the phase while this player traversed the perimeter.; Enemies were active before they became visible at 541.

Evidence needed: A registered trajectory, S031 entry/exit and native report times, phase-state transitions, and actor creation records. The source volume's broad footprint cannot be reduced to the rock gap solely from this recording.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e14

The chamber's red-lit ambush presentation could involve sequence controller db9e22b4:5:42 named seq_alarm, config 80d00645, placed tag 80d005f9, binding resource 80d00ad3. Its object is 80d00062, phase 811c9dc5, scope 3a1e396e/map 9/state index 0, with placement map -1.

Support: unresolved; confidence: low. Cause event candidates: e13.

Features: none. Controller/resource candidates: db9e22b4:5:42.

Alternatives: The lights are operated by another device or phase controller.; Some apparent change results from looking toward already illuminated portions of the room.

Evidence needed: The sequence's decoded visual targets and runtime activation, or fixed-view frames showing the light transition. The native name supplies no evidence of audible alarm playback.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e16, e30

The encounter may introduce successive authored groups. Map-9 squad-family controllers under key db9e22b4 include wave_1_a index 7/config 80d00673/definition 80d00660, wave_1_b index 12/config 80d00674/definition 80d00661, wave_2_a index 13/config 80d00675/definition 80d00662, wave_2_b index 14/config 80d00676/definition 80d00663, wave_3_a index 15/config 80d00677/definition 80d00664, and wave_3_b index 16/config 80d00678/definition 80d00665. These share object 80d00062, phase 811c9dc5, scope 3a1e396e/map 9/state index 0. They support a multi-group design but do not identify the visible groups.

Support: static_supported; confidence: low. Cause event candidates: e13, e17, e19, e20, e23, e25.

Features: none. Controller/resource candidates: db9e22b4:1:7, db9e22b4:1:12, db9e22b4:1:13, db9e22b4:1:14, db9e22b4:1:15, db9e22b4:1:16.

Alternatives: The later group consists partly or entirely of surviving enemies becoming visible after camera movement.; Reinforcements are timer-driven or use a partial-kill threshold.; Complete clearance of an earlier group is required, but occurred outside the field of view.

Evidence needed: Actor-to-squad identity, creation/death timestamps, and the mission's activation conditions. The supplied definitions do not establish runtime wave order, thresholds, or counts.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e27

A gate interaction may remain unavailable until an encounter prerequisite is satisfied. The static package separates button objective 33ccb0f0:32:19/config 80d0bb75/placed tag 80d0bb1c from button object 33ccb0f0:4:22/config 80d0066c/placed tag 80d005f2. They use object 80d005f0, phase 59f177c7, scope 3a1e396e/map 9/state index 0; objective placement is map -1 and button placement is map 9. The separate ambush door object db9e22b4:4:1/config 80d0066e/placed tag 80d00601 uses object 80d00062 and phase 811c9dc5 in the same map scope.

Support: unresolved; confidence: low. Cause event candidates: e13.

Features: S022, S353, S359. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:4:22, db9e22b4:4:1.

Alternatives: The inspected fitting is not the authored objective button.; The player is outside the correct interaction distance or facing condition.; No interaction was attempted, or a brief prompt fell between samples.

Evidence needed: A registered visual-to-object match and interaction availability/acceptance state. Absence of a visible prompt does not by itself prove combat gating.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 05: effects e29, e30, e34

The circular doorway may cycle to permit enemy entry, opening before the later group becomes clearly visible and closing afterward.

Support: observation_only; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Door cycling follows an independent timer or mission sequence.; Enemies were already outside the doorway.; The approach to the red wall fitting is temporally nearby but unrelated.

Evidence needed: Continuous views of the door transition and enemy passage, plus a verified door-object identity and device-state events.

[Unmodified source](../../candidates/astra-spire-05-full-combined/answer.json)

### Chunk 06: effects e01, e10, e13, e18

Previously armed gatehouse encounter controllers introduce or direct successive enemy groups into the chamber. The static inventory contains wave squads db9e22b4:1:7 and :1:12–16, miniboss and backup squads :1:17–19, and exit squads :1:20–21, all in phase 811c9dc5 with map-9 scope 3a1e396e/state_index 0. Their config sources are 80d00673–80d0067d. This supports an authored multi-group encounter, but not a frame-to-wave assignment.

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: S000, S001, S002, S031, S046. Controller/resource candidates: db9e22b4:1:7, db9e22b4:1:12, db9e22b4:1:13, db9e22b4:1:14, db9e22b4:1:15, db9e22b4:1:16, db9e22b4:1:17, db9e22b4:1:18, db9e22b4:1:19, db9e22b4:1:20, db9e22b4:1:21, 33ccb0f0:29:47.

Alternatives: Some apparent groups are surviving enemies revealed by camera movement.; Reinforcements follow timers or earlier unseen prerequisites rather than a visible kill.; A threshold or named subset, rather than all enemies, controls progression.

Evidence needed: Actor-to-squad identities and activation/death reports, plus the native encounter dependency conditions. Registered player poses would be needed to assess S031 or S046 entry timing.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e05, e12

A reinforcement-door controller closes the circular passage after an enemy release.

Support: unresolved; confidence: low. Cause event candidates: e01, e10.

Features: S354, S355, S356, S357. Controller/resource candidates: db9e22b4:4:2, db9e22b4:4:3, db9e22b4:4:4, db9e22b4:4:5.

Alternatives: The door follows a fixed animation cycle.; A different authored object controls the visible passage.; Viewpoint differences contribute to the apparent open/closed comparison.

Evidence needed: Continuous door animation and a registered visual-object match. S354–S357 are map-9 object origins in phase 811c9dc5, sources 80d0066f–80d00672; their names alone cannot select the visible door.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e15

The player activates a charged electrical super, producing the leap, ground blast, local enemy defeats, and Orb-generation notice.

Support: observation_only; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Other simultaneous damage contributes to some nearby defeats.

Evidence needed: Subsecond combat footage or damage attribution would establish the exact victim set.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e17

Accumulated combat experience reaches the level-17 threshold, and the level transition replenishes the super meter.

Support: observation_only; confidence: medium. Cause event candidates: e14, e15.

Features: none. Controller/resource candidates: none.

Alternatives: An obscured kill near 658 supplies the final experience increment.; Another reward contribution coincides with the level transition.

Evidence needed: A readable experience ledger or uninterrupted HUD view identifying the threshold-crossing reward.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e21, e22

Completion of the required ambush condition enables the gate objective and associated Ghost subtitle. The last visible enemy defeat precedes the new objective by approximately six seconds. The package separately defines the ambush player objective 33ccb0f0:32:16/config 80d0bb72 and button-door player objective 33ccb0f0:32:19/config 80d0bb75 in phase 59f177c7. Their placement map is -1, with a map-9 instance scope 3a1e396e/state_index 0.

Support: static_supported; confidence: medium. Cause event candidates: e19.

Features: S022. Controller/resource candidates: 33ccb0f0:32:16, 33ccb0f0:32:19.

Alternatives: An unseen enemy death or required squad subset completes the condition.; Completion was already armed and presentation waits for a delay or sequence boundary.; Movement toward the lower floor contributes a separate prerequisite.

Evidence needed: The ambush completion predicate, actor census, objective state-change timestamps, and dialogue scheduling inputs. A visible final kill alone is insufficient.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e24, e25

With the gate objective active, entering interaction range at the marked fitting exposes Deploy Ghost; completing the hold accepts the interaction and deploys Ghost. S022 is activity point 33ccb0f0:44:78/source 80d0bb84. S359 is object 33ccb0f0:4:22/source 80d0066c. The related slot reference is family 61, key 33ccb0f0, index 96/config 80d0bb79; it retains placement map -1 with map-9 scope.

Support: static_supported; confidence: high. Cause event candidates: e22, e23.

Features: S022, S359. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:4:22, 33ccb0f0:61:96.

Alternatives: Interaction availability was armed earlier than the objective's presentation.; The exact accepted target is another colocated runtime instance.

Evidence needed: Target-instance identity and the interaction availability/acceptance reports. No exact proximity radius can be derived from the images.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e26, e27, e28, e29, e30

The accepted Ghost deployment starts gate work, after which the objective advances and the gate unlocks and opens. Candidate objects are S358, family 4/key 33ccb0f0/index 12/source 80d0066b, and S353, family 4/key db9e22b4/index 1/source 80d0066e. Both have map-9 scope 3a1e396e/state_index 0, but belong respectively to phases 59f177c7 and 811c9dc5.

Support: static_supported; confidence: medium. Cause event candidates: e25.

Features: S353, S358, S359. Controller/resource candidates: 33ccb0f0:4:12, 33ccb0f0:4:22, 33ccb0f0:32:19, 33ccb0f0:5:21, db9e22b4:4:1.

Alternatives: Ghost removal, objective advancement, mechanism rotation, and panel opening are separately scheduled consequences of the same accepted interaction.; An earlier armed state permits the gate action after a delay.; The visible gate is controlled through another runtime object linked to the same site.

Evidence needed: Native event dependencies and animation/collision state reports. The button completion sequence 33ccb0f0:5:21/config 80d0bb77 has a null resource sentinel and zero duration in the supplied binding, so it does not establish a timed gate-opening sequence.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 06: effects e27, e28

The Iron Line banner is refreshed during objective or encounter-state advancement while the player remains at the gate.

Support: unresolved; confidence: medium. Cause event candidates: e25.

Features: none. Controller/resource candidates: none.

Alternatives: A native region or reporting boundary changes without a clearly visible translation.; The banner is a delayed presentation of an earlier region entry.

Evidence needed: Region-state and HUD scheduling reports correlated with a registered camera trajectory.

[Unmodified source](../../candidates/astra-spire-06-full-combined/answer.json)

### Chunk 07: effects e02, e03, e04, e05

Completion of the previously accepted gate interaction may advance the objective, remove Ghost and authorize gate opening. Static candidates are S358/S359 in phase 59f177c7 and S353, ambush_door, in phase 811c9dc5. S353 source 80d0066e binds object family 4/key db9e22b4/index 1 to device group dg_ambush_door in map-9/state-3a1e396e scope.

Support: static_supported; confidence: medium. Cause event candidates: e01.

Features: S022, S353, S358, S359. Controller/resource candidates: 33ccb0f0:32:19, 33ccb0f0:5:21, 33ccb0f0:4:12, 33ccb0f0:4:22, db9e22b4:4:1.

Alternatives: A mission phase transition or timer armed before 690 independently schedules these milestones.; Earlier combat prerequisites authorize the interaction and opening without Ghost's visible effect duration controlling either.

Evidence needed: A supplied dependency chain linking accepted interaction, completion state, Ghost removal, objective advancement and device-group release. Controller 33ccb0f0:5:21/config 80d0bb77 has a null sequence resource and zero duration; its name alone does not supply the observed delay.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e07

Opening the gate may expose or release an exit-defense group. Map-9 squad candidates are family 1/key db9e22b4/index 20, sq_exit_a, placed source 80d00617/config 80d0067c/definition 80d00669, and index 21, sq_exit_b, placed source 80d00618/config 80d0067d/definition 80d0066a. Both use phase 811c9dc5 and state 3a1e396e.

Support: static_supported; confidence: low. Cause event candidates: e05.

Features: S353. Controller/resource candidates: db9e22b4:4:1, db9e22b4:1:20, db9e22b4:1:21.

Alternatives: The actors already existed behind the closed gate.; They were activated by objective advancement, elapsed time or an earlier trigger.; They belong to another existing group rather than either named exit squad.

Evidence needed: Actor membership and squad activation records, plus an unobstructed view behind the gate before opening. Native squad names do not establish spawn timing or actor identity.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e08, e10

An ability use at 714 may account for some of the blue electrical effects during the ensuing fight.

Support: observation_only; confidence: low. Cause event candidates: e07.

Features: none. Controller/resource candidates: none.

Alternatives: Weapon effects, enemy attacks or another effect source account for some or all of the flashes.

Evidence needed: Intermediate frames showing the ability release, projectile path and effect origin.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e15

Defeating the enemies immediately ahead allows the player to advance through their position and the already-open gate.

Support: observation_only; confidence: medium. Cause event candidates: e10, e12, e13, e14.

Features: S353. Controller/resource candidates: db9e22b4:4:1.

Alternatives: The player could have traversed earlier; the fight may be a tactical obstacle rather than a mission gate.

Evidence needed: Evidence of any progression lock tied to these actors. The red gate is already open before this combat, and no new objective transition is visible immediately after the final targeted defeat.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e18

Close approach to the circular rock-wall door may activate an automatic opening sensor after mission prerequisites have been satisfied.

Support: unresolved; confidence: medium. Cause event candidates: e17.

Features: none. Controller/resource candidates: none.

Alternatives: The door was already authorized and opens on a timer.; Combat completion or a phase change released it before the player's approach.; An unsampled input contributed.

Evidence needed: A verified door-instance identifier and its sensor/device bindings. The supplied map-9 door origins do not uniquely identify this visible door.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e19

Progress along the interior connector may trigger the closeness dialogue. The displayed content matches resource 80d00a7a, component 80d00a9f, subtitle hash e6cde74b in bank 80d00ac9, bound to sequence family 5/key 3d68033c/index 23/config 80d0bb9d. S047/source 80d0bbad, volume 3d68033c:58:50, is a same-name candidate with unresolved map -1.

Support: static_supported; confidence: medium. Cause event candidates: e18.

Features: S047. Controller/resource candidates: 3d68033c:5:23.

Alternatives: A phase transition or earlier sensor arms the sequence, with playback delayed until this point.

Evidence needed: A producer-to-sequence binding and registered sensor occupancy. The content match supports the candidate sequence, but not an exact S047 crossing or activation timestamp.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e22, e23

Arrival at the Keep may complete the warbase goto stage and enable Capture the Spire. S027/source 80d0bb84 is map-28 nav point 33ccb0f0:44:100. Candidate player-objective family 32/key 33ccb0f0/index 23/config 80d0bb6c belongs to phase 9ceb3562, with placement map -1; its incoming and completion sequences are family 5 indices 24 and 25.

Support: static_supported; confidence: medium. Cause event candidates: e20, e21.

Features: S027. Controller/resource candidates: 33ccb0f0:32:23, 33ccb0f0:5:24, 33ccb0f0:5:25.

Alternatives: Objective advancement is driven by bubble loading or another spatial trigger.; The regional banner and mission objective have separate producers.; Arrival was registered earlier than the visible notices.

Evidence needed: The goto completion criterion and next-objective dependency, plus native map/phase transition evidence. The nav point is not itself proof of a trigger volume.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 07: effects e26

Entering the exterior bridge approach may trigger the bridge instruction. Its displayed content matches resource 80d00a7c, component 80d00aa1, subtitle hash c5c79034, bound to sequence 3d68033c:5:25/config 80d0bb9f. Candidate volume S036 is map-28/source-80d0bbad/key-3d68033c:58:38.

Support: static_supported; confidence: medium. Cause event candidates: e25.

Features: S036. Controller/resource candidates: 3d68033c:5:25.

Alternatives: Playback follows an earlier trigger, objective state or queued sequence rather than immediate visible entry.

Evidence needed: An explicit S036-to-sequence activation relationship and registered player path. The sequence's placement map remains -1 despite a map-28 scoped instance.

[Unmodified source](../../candidates/astra-spire-07-full-combined/answer.json)

### Chunk 08: effects e06

Upper-deck progression leads to playback of sequence 3d68033c:5:26, config 80d0bba0, resource 80d00a7d. Component 80d00aa2 contains the matching Spire-direction subtitle, string hash 8c334d27 in bank 80d00ac9. The controller's candidate sensor reference at offset 528 points to 3d68033c:58:40, S038, rather than the name-matched S037. Both volumes are map 28, source 80d0bbad. The sequence has placement map -1, phase 811c9dc5, and map-28/state-162aa800 scope.

Support: static_supported; confidence: medium. Cause event candidates: e04, e05.

Features: S037, S038. Controller/resource candidates: 3d68033c:5:26.

Alternatives: S038 is the relevant sensor resource despite its different name suffix.; The candidate reference has a role other than immediate playback triggering.; S037 or earlier mission progression participates through an unresolved producer.; Playback follows a previously armed sequence rather than the visible ramp ascent.

Evidence needed: Verified semantics of the candidate sensor reference, sequence input bindings, and registered occupancy/report timing for S037 and S038.

[Unmodified source](../../candidates/astra-spire-08-full-combined/answer.json)

### Chunk 08: effects e07, e08

Bridge progression activates or releases the near-deck enemies through one of the authored player triggers: S009/tv_bridge_spawn with f305afe6:29:48, config 80d00727; S010/tv_bridge_spawn_close with f305afe6:29:49, config 80d00728; or S013/tv_bridge_approach with f305afe6:29:52, config 80d00731. These family-29 controllers have map 28, phase 811c9dc5, state 162aa800. Their volume keys are f305afe6:58:105, :58:106, and :58:109, source 80d0070c. Authored bridge squads include family-1 controllers f305afe6:1:2 and f305afe6:1:7, but no visible actor is assigned to them.

Support: static_supported; confidence: low. Cause event candidates: e04, e05.

Features: S009, S010, S013. Controller/resource candidates: f305afe6:29:48, f305afe6:29:49, f305afe6:29:52, f305afe6:1:2, f305afe6:1:7.

Alternatives: Already active enemies jump or move into view as the player rounds cover.; An earlier unseen prerequisite armed a timed insertion.; The relevant trigger activated before the subtitle and before the figures entered view.; The overhead vessel is unrelated to the visible airborne motion.

Evidence needed: Actor creation and movement histories, squad membership, trigger-to-squad runtime bindings, and registered player occupancy. The supplied graph exposes no explicit edge proving this activation chain.

[Unmodified source](../../candidates/astra-spire-08-full-combined/answer.json)

### Chunk 08: effects e15, e18, e19, e20, e28, e29, e32

Later enemy exposure could reflect staged encounter activation associated with S011/tv_legionary_sq2 or S015/tv_phalanx_trench. These are map-28 volumes f305afe6:58:107 and f305afe6:58:111, source 80d0070c, linked to family-29 player triggers f305afe6:29:53/config 80d00736 and f305afe6:29:54/config 80d0073b, phase 811c9dc5, state 162aa800. The static names and overlaps provide candidates but do not assign these combat episodes to either trigger.

Support: unresolved; confidence: low. Cause event candidates: e13, e27.

Features: S011, S015. Controller/resource candidates: f305afe6:29:53, f305afe6:29:54.

Alternatives: Enemies were already active behind machinery, walls, or cover.; Existing enemies repositioned into the newly exposed lanes.; Kill count, elapsed time, or an earlier mission-state transition activated additional actors.; The same broadly overlapping volume was occupied during multiple visible combat episodes.

Evidence needed: Registered path and volume occupancy, per-actor identity and squad assignment, and actual controller activation dependencies. Enemy class labels alone cannot discriminate these candidates.

[Unmodified source](../../candidates/astra-spire-08-full-combined/answer.json)

### Chunk 08: effects e11, e26

Combat-related equipment progression crosses an upgrade threshold shortly after visible attacks and score increments.

Support: observation_only; confidence: medium. Cause event candidates: e08, e10, e25.

Features: none. Controller/resource candidates: none.

Alternatives: The notice reflects accumulated progress from multiple earlier kills rather than the immediately preceding target.; Presentation is delayed relative to the underlying threshold update.

Evidence needed: Equipment progress values and notification timestamps. No evidence connects either notice to a mission-clearance predicate.

[Unmodified source](../../candidates/astra-spire-08-full-combined/answer.json)

### Chunk 08: effects e24

Movement beside the green glowing pickup near the outer cover block collects the item subsequently announced as Highlander Type 1.

Support: observation_only; confidence: medium. Cause event candidates: e23.

Features: none. Controller/resource candidates: none.

Alternatives: A different nearby pickup was collected between samples.; The HUD notice was delayed from an earlier acquisition.

Evidence needed: Continuous pickup-contact imagery or an item acquisition record linking the world pickup to the HUD notification.

[Unmodified source](../../candidates/astra-spire-08-full-combined/answer.json)

### Chunk 08: effects e27

The player chooses to advance through the illuminated passage after reducing nearby opposition and probably defeating the elevated Colossus.

Support: observation_only; confidence: medium. Cause event candidates: e20, e25.

Features: none. Controller/resource candidates: none.

Alternatives: The passage was traversable throughout the fight and advancement depended only on player choice.; An unseen earlier prerequisite allowed passage.; An unobserved collision or progression gate changed without a visible door animation.

Evidence needed: Earlier physical-access evidence or native barrier and progression-state records. The visible open ramp and absence of a door transition do not prove a kill-gated unlock.

[Unmodified source](../../candidates/astra-spire-08-full-combined/answer.json)

### Chunk 09: effects e09, e11, e12

Advancing into the pillar arena may satisfy the phase_7_5_warbase ascend trigger or a related preboss condition, enabling the encounter and objective presentation. S032 is source 80d0bb85, key 33ccb0f0:58:63, explicitly referenced by player-trigger family 29 controller 33ccb0f0:29:51, config 80d006f9, phase 11242320, scope map 28/state 162aa800/index 0. S014 is source 80d0070c, key f305afe6:58:110, associated with f305afe6:29:50, config 80d0072f, phase 811c9dc5 in the same map scope.

Support: static_supported; confidence: low. Cause event candidates: e08.

Features: S032, S014. Controller/resource candidates: 33ccb0f0:29:51, f305afe6:29:50, 33ccb0f0:32:26.

Alternatives: The encounter was already active and the ascent merely exposed its actors.; Earlier combat completion or another unseen prerequisite armed the phase before this movement.; The objective display or subtitle was delayed relative to native activation.

Evidence needed: A registered player trajectory and timestamped trigger reports, phase changes, and actor activation records. The current images cannot identify a precise volume crossing.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 09: effects e11, e20, e25

The three displayed subtitle passages match supplied sequence resources 80d00a7f, 80d00a80, and 80d00a81. Their family-5 bindings are respectively 3d68033c:5:28/seq_d_o3_s06/config 80d0bba2, 3d68033c:5:29/seq_d_o3_s07/config 80d0bba3, and 3d68033c:5:30/seq_d_o3_s08/config 80d0bba4. Each has unresolved placement map -1, phase 811c9dc5, with a map-28 scope record under state 162aa800/index 0. This identifies plausible playback content, not its mission producer.

Support: static_supported; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 3d68033c:5:28, 3d68033c:5:29, 3d68033c:5:30.

Alternatives: Another producer may invoke the same content.; Sequences may be armed earlier than the first visible subtitle sample.

Evidence needed: Timestamped invocation and playback records identifying the invoking mission condition. Catalog text and authored durations alone cannot establish that condition.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 09: effects e20, e22

Completion of a combat-clearance condition may release the conduit instruction and subsequent Wake the Eye objective after the last visible Psion engagement. The package contains phase_7_5_warbase.pf_gen_obj_clear._player_objective, family 32 controller 33ccb0f0:32:26, config 80d0bb7e, phase 11242320, placement map -1 and map-28 scope state 162aa800/index 0. Its name supports a clearance candidate, but its exact predicate is not supplied.

Support: static_supported; confidence: medium. Cause event candidates: e18.

Features: S028. Controller/resource candidates: 33ccb0f0:32:26, 3d68033c:5:29.

Alternatives: Proximity or a location report during the return to the pillar caused the transition.; A timed or previously armed phase transition became visible after combat.; A required subset died while other enemies remained elsewhere.

Evidence needed: The required actor set, its alive/dead state, objective completion records, and the player's registered position between 954 and 966.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 09: effects e22, e23

An enabled console objective plus proximity and player input plausibly produces the Deploy Ghost prompt and accepted deployment. Candidate family-32 objectives are 33ccb0f0:32:33/button_b/config 80d0bb55 and 33ccb0f0:32:40/button_c/config 80d0bb5b, phase 5cd3a17b, placement map -1, map-28 scope state 162aa800/index 0. Their candidate object placements S361 and S362 are family-4 controllers 33ccb0f0:4:36 and 33ccb0f0:4:43, sources 80d007c5 and 80d007c6, both bound to device group dg_m05_eyeconsole.

Support: static_supported; confidence: medium. Cause event candidates: e21.

Features: S019, S023, S361, S362. Controller/resource candidates: 33ccb0f0:32:33, 33ccb0f0:32:40, 33ccb0f0:4:36, 33ccb0f0:4:43.

Alternatives: Only one of the nearly coincident button placements is active in this mission state.; The prompt became available earlier but was not visible until the player faced the console.; Objective presentation and proximity acceptance may occur independently.

Evidence needed: The active objective index, device-instance identity, input event, acceptance radius, and acceptance timestamp. Geometry alone cannot distinguish button_b from button_c.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 09: effects e24, e25, e26, e27

The accepted Ghost deployment plausibly starts or advances the console activation sequence: Ghost hovers, a subtitle appears, the circular face opens, and its center illuminates. Candidate assembly records include S360/o_minoeye_cage, family-4 controller 33ccb0f0:4:32, source 80d007c4, phase 5cd3a17b; and S367/o_minotaur_eye, family-4 controller f305afe6:4:46, source 80d007f3, phase 811c9dc5. Both are in map 28, scope state 162aa800/index 0.

Support: static_supported; confidence: medium. Cause event candidates: e23.

Features: S360, S367. Controller/resource candidates: 33ccb0f0:4:32, f305afe6:4:46, 3d68033c:5:30.

Alternatives: Deployment releases a previously armed sequence rather than creating it.; An additional hidden progress condition or timer controls the iris and lighting.; Ghost deployment and the environment animation may be separate consumers of a shared phase event.

Evidence needed: Interaction completion and animation-start records, including any authored delays. The button incoming/completion sequence bindings inspected have null resource sentinels, so they do not provide a direct decoded animation chain.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 09: effects e28

Console activation plausibly enables the beam between the circular console and tall pillar. S363/specops_warbase_key.o_laser is family-4 controller f305afe6:4:42, source 80d007e1; S364/vex_pillar is f305afe6:4:43, source 80d007e2. Their authored origins are clustered around the tall pillar position, while S367 is offset toward the console. All are phase 811c9dc5, map 28, scope state 162aa800/index 0.

Support: static_supported; confidence: medium. Cause event candidates: e23, e27.

Features: S363, S364, S367. Controller/resource candidates: f305afe6:4:42, f305afe6:4:43, f305afe6:4:46.

Alternatives: The beam is a timed effect sharing a phase trigger with the glowing mechanisms.; Glare hides its actual onset before 988.

Evidence needed: A beam-instance binding and activation timestamp. The images do not establish energy direction or whether the iris state is a required predicate.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 09: effects e29, e30, e31

The beam/console activation is followed by a staged transformation of the tall pillar's upper assembly. Candidate records are S364/vex_pillar, S365/garden_key, and S366/o_cable, family-4 controllers f305afe6:4:43, f305afe6:4:44, and f305afe6:4:45, sources 80d007e2, 80d007e3, and 80d007f2. They share phase 811c9dc5 and map-28 scope state 162aa800/index 0. S365's authored origin is elevated above the pillar origin, supporting an upper-assembly candidate association.

Support: static_supported; confidence: medium. Cause event candidates: e23, e28.

Features: S364, S365, S366. Controller/resource candidates: f305afe6:4:43, f305afe6:4:44, f305afe6:4:45.

Alternatives: The beam and block transformation are parallel stages of one scheduled sequence, rather than the beam causing the transformation.; A hidden state condition releases the upper assembly after an animation delay.; The visible pieces belong to a composite animation not individually represented by these origins.

Evidence needed: Object-template-to-mesh bindings and the animation/event graph controlling cable release, block separation, and fading.

[Unmodified source](../../candidates/astra-spire-09-full-combined/answer.json)

### Chunk 10: effects e02, e03, e04, e06, e07

A previously initiated console operation continues through a scripted pillar transformation, culminating in the upper luminous object's disappearance. The current frames show the already-active beam and an uninterrupted progression of effects; supplied prior context reports an earlier console deployment, which is not independently re-observed here. S363–S367 are family-4 objects in map 28, phase 811c9dc5, scope state 162aa800/index 0. Their source tags are respectively 80d007e1, 80d007e2, 80d007e3, 80d007f2, and 80d007f3.

Support: static_supported; confidence: medium. Cause event candidates: e01.

Features: S363, S364, S365, S366, S367. Controller/resource candidates: f305afe6:4:42, f305afe6:4:43, f305afe6:4:44, f305afe6:4:45, f305afe6:4:46.

Alternatives: Several separately armed animations may produce the apparent continuous sequence.; A hidden phase or timer may drive both the beam and transformation, rather than the beam itself causing the change.

Evidence needed: An authored execution chain linking the earlier interaction to animation commands and completion reports, with runtime timing distinct from visible playback.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 10: effects e09, e10

Completion of the console/pillar sequence, possibly combined with an already satisfied proximity condition, enables the boss encounter. S012 is tv_boss, source 80d0070c, volume key f305afe6:58:108, linked to family-29 player trigger f305afe6:29:51/pt_boss, config 80d00730 and placed tag 80d006ef. That trigger is in map 28, phase 811c9dc5, scope state 162aa800/index 0. Its native name makes it a candidate, but no crossing is established.

Support: unresolved; confidence: low. Cause event candidates: e07, e08.

Features: S012, S021. Controller/resource candidates: f305afe6:29:51, f305afe6:1:25, f305afe6:2:26, 33ccb0f0:32:37.

Alternatives: The boss may already exist offscreen before the player turns toward the arch.; A timer armed by the prior console interaction may start the encounter independently of animation completion.; S012 may have reported earlier, with its result consumed only after another prerequisite.; Objective display and enemy appearance may be separate consequences of a phase transition.

Evidence needed: Boss creation and activation times, objective state changes, trigger arming/report times, and a registered player trajectory relative to S012.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 10: effects e11, e15, e18, e21, e24

The visible named boss plausibly corresponds to the authored sq_boss actor and squad. Family-2 f305afe6:2:26/sq_boss__boss, placed tag 80d006da/config 80d00719, references family-1 f305afe6:1:25/sq_boss. The squad placement is 80d006d9/config 80d007d7, with squad definition ID 80d007bc. Both belong to map 28, phase 811c9dc5, scope state 162aa800/index 0.

Support: static_supported; confidence: medium. Cause event candidates: e09.

Features: S021. Controller/resource candidates: f305afe6:1:25, f305afe6:2:26.

Alternatives: The native actor name is not a runtime identity binding; a different placement could produce the labeled boss.; Nearby Legionaries could belong to intro, reinforcement, wave, or surviving pre-boss squads.

Evidence needed: An actor-instance-to-controller binding and squad membership records. The referenced squad definition IDs alone do not expose the missing activation rules.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 10: effects e20

The electrical ability thrown toward clustered enemies may continue damaging or killing enemies after the player retreats, contributing to the later score increments.

Support: observation_only; confidence: low. Cause event candidates: e19.

Features: none. Controller/resource candidates: none.

Alternatives: The score display may be delayed feedback from preceding gunfire.; Other ongoing damage effects may account for the increments.

Evidence needed: Continuous views of the affected enemies or time-stamped damage and kill attribution.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 10: effects e25

Accumulated rifle and launcher damage leaves the boss with low health, and the final sidearm shots produce its defeat and disintegration effect.

Support: observation_only; confidence: high. Cause event candidates: e11, e17, e18, e21, e24.

Features: none. Controller/resource candidates: f305afe6:2:26.

Alternatives: A lingering damage effect could supply the actual final hit between samples.

Evidence needed: Damage attribution at the exact death frame; the visible sequence already strongly supports defeat of the tracked boss.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 10: effects e27

The boss defeat satisfies a boss objective and enables the subsequent eye objective. Authored family-32 controllers 33ccb0f0:32:37/pf_kill_boss and 33ccb0f0:32:40/pf_objective_button_c provide matching objective roles, with configs 80d0bb58 and 80d0bb5b and placed tags 80d0baff and 80d0bb02. Their placement map is -1, unresolved, while the inspected object 80d006a3 supplies map-28 scope state 162aa800/index 0 in phase 5cd3a17b. Family-61 slot 33ccb0f0:61:107, config 80d0bb61, is named pf_kill_boss._squad, but its resolved runtime target is not supplied.

Support: static_supported; confidence: medium. Cause event candidates: e25.

Features: S021, S023. Controller/resource candidates: 33ccb0f0:32:37, 33ccb0f0:61:107, 33ccb0f0:32:40.

Alternatives: The objective transition may require a delayed squad-state report or another condition in addition to the boss's death.; Residual enemies may be irrelevant to the objective, or required members may die offscreen.; The HUD may display a transition later than its native execution.

Evidence needed: The boss objective's resolved squad slot, completion predicate, and transition timestamps. Family-5 incoming/completion bindings 33ccb0f0:5:38, :5:39, :5:41, and :5:42 have ffffffff resource sentinels and do not establish a playback chain.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 10: effects e27, e28, e30

Moving among post-combat drops may produce the acquisition notices and ammunition increases, while the Network Keys notice could alternatively be a direct boss or objective reward.

Support: observation_only; confidence: medium. Cause event candidates: e25, e26, e28, e29.

Features: none. Controller/resource candidates: none.

Alternatives: Some notices may be delayed or queued rewards rather than immediate proximity pickups.; The displayed Cydonia-AR3 notice need not originate from the nearby pale pickup.

Evidence needed: Item creation and pickup records, reward-grant events, and unbroken tracking of individual drops.

[Unmodified source](../../candidates/astra-spire-10-full-combined/answer.json)

### Chunk 11: effects e09, e10

Entering usable range of the enabled eye-console object exposes Deploy Ghost, followed by player interaction and accepted deployment. The post-boss button_c candidate is S362/33ccb0f0:4:43, whose definition 80d007c6 includes the asset string dg_m05_eyeconsole.

Support: static_supported; confidence: medium. Cause event candidates: e04, e08, e09.

Features: S019, S023, S361, S362. Controller/resource candidates: 33ccb0f0:4:36, 33ccb0f0:4:43, 33ccb0f0:32:40, 33ccb0f0:33:54, 33ccb0f0:61:108.

Alternatives: The overlapping button_b placement supplies the visible interaction.; The prompt is governed by an earlier armed objective state plus object proximity, rather than a newly entered authored volume.

Evidence needed: The active object handle, interaction acceptance report, usability range, and binding between objective slot 33ccb0f0:61:108 and the button object. Button_c object/filter/slot sources are 80d007c6, 80d0bb5f, and 80d0bb62; phase is 5cd3a17b with relevant scope state 162aa800/map 28/index 0.

[Unmodified source](../../candidates/astra-spire-11-full-combined/answer.json)

### Chunk 11: effects e11, e12, e13, e14

Accepted Ghost deployment initiates a console/eye state progression, followed by objective completion and mission completion. The stationary view supplies a roughly 12-second visible interval between deployment presentation and mission-end UI, without demonstrating a fixed timer.

Support: static_supported; confidence: medium. Cause event candidates: e10.

Features: S360, S362, S367. Controller/resource candidates: 33ccb0f0:4:32, 33ccb0f0:4:43, f305afe6:4:46, 33ccb0f0:32:40, 33ccb0f0:5:41, 33ccb0f0:5:42.

Alternatives: Deployment starts an animation whose completion report advances the mission.; Deployment satisfies an immediate objective while another already-running sequence delays visible completion.; A separate eye-object state or previously satisfied prerequisite gates completion.

Evidence needed: Object-state transitions, animation completion reports, and the mission-completion dependency. The button_c incoming/completion sequence records 33ccb0f0:5:41 and :5:42, configs 80d0bb5c and 80d0bb5d, both have null resource ffffffff and duration 0; they do not establish the visible delay. S360/S362 use phase 5cd3a17b, while S367 uses 811c9dc5, all with scope state 162aa800/map 28/index 0.

[Unmodified source](../../candidates/astra-spire-11-full-combined/answer.json)

### Chunk 11: effects e15

The final eye/mission state enables the displayed Ghost subtitle about the charged Eye. The supplied metadata matches subtitle hash d9de6a57 in bank 80d00ac9 to both seq_d_o3_s12 and seq_d_o3_s15.

Support: static_supported; confidence: medium. Cause event candidates: e13, e14.

Features: none. Controller/resource candidates: 3d68033c:5:34, 3d68033c:5:37.

Alternatives: Subtitle playback and mission completion are sibling outputs of a shared prerequisite.; The sequence was armed earlier and its visible playback began after the object transition.; Either of the two resources containing the same subtitle could be responsible.

Evidence needed: The runtime sequence identity and its input timing. Controller :5:34 binds config 80d0bba8 to resource 80d00a85, duration 6.727 seconds; :5:37 binds config 80d0bbab to 80d00a88, duration 2.987 seconds. Both use phase 811c9dc5 and placement map -1, with a scope entry state 162aa800/map 28/index 0. Duration similarity alone cannot select playback or establish arming time.

[Unmodified source](../../candidates/astra-spire-11-full-combined/answer.json)

### Chunk 11: effects e07

Walking through nearby ammunition drops increases reserves. The Cydonia-AR3 acquisition notice may result from another pickup encountered along the same route.

Support: observation_only; confidence: medium. Cause event candidates: e06.

Features: none. Controller/resource candidates: none.

Alternatives: The weapon notice is delayed from the earlier Encrypted Engram acquisition.; Multiple nearby drops were collected between samples.

Evidence needed: Pickup object identities and acquisition event timestamps linked to the inventory changes.

[Unmodified source](../../candidates/astra-spire-11-full-combined/answer.json)

### Chunk 11: effects e18

Passing over the green pickup near the stacked slabs produces the later Psi Tempus acquisition notice.

Support: observation_only; confidence: medium. Cause event candidates: e17.

Features: none. Controller/resource candidates: none.

Alternatives: The acquisition notice is delayed from another earlier pickup or reward.

Evidence needed: Continuous pickup visibility or an inventory-acquisition report identifying the green object's contents.

[Unmodified source](../../candidates/astra-spire-11-full-combined/answer.json)

### Chunk 11: effects e24

Expiry of the mission-end countdown initiates the fade and loading transition. Countdown values approach zero immediately before gameplay disappears, despite the player continuing to move.

Support: observation_only; confidence: high. Cause event candidates: e14, e22, e23.

Features: none. Controller/resource candidates: none.

Alternatives: A proximity trigger at the rectangular opening coincides with countdown expiry.; An independently scheduled mission transition produces both the countdown and the fade.

Evidence needed: The mission-exit timer and transition reason. The imagery does not identify an authored exit controller or show entry into the opening.

[Unmodified source](../../candidates/astra-spire-11-full-combined/answer.json)

