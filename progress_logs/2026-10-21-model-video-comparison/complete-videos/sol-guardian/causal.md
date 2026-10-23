# sol: guardian complete-video reconstruction

15/15 chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.

No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.

[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)
## Causal hypotheses

Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.

### Chunk 00: effects e04, e05, e06, e07, e08, e09, e10, e11

An opening cinematic timeline advances through publisher cards, spacecraft approach, atmospheric descent and landing.

Support: observation_only; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Playback could be a movie asset or an engine-rendered scripted sequence.; The recording may include editorial material before the game cinematic.

Evidence needed: A supplied playback-resource binding and activation record identifying the opening sequence and its clock; its native execution could have been armed before the first visible image.

[Unmodified source](../../candidates/sol-guardian-00-full-combined/answer.json)

### Chunk 00: effects e09, e11

The capsule enters a powered landing stage, with lower plumes accompanying its final descent and dust around touchdown.

Support: observation_only; confidence: medium. Cause event candidates: e08.

Features: none. Controller/resource candidates: none.

Alternatives: The plumes and dust may be baked cinematic effects rather than runtime physics.; Shot changes can conceal intermediate descent or component changes.

Evidence needed: The cinematic's authored stage/event tracks or uninterrupted higher-frequency imagery around 38–49 seconds. No gameplay volume crossing is evidenced.

[Unmodified source](../../candidates/sol-guardian-00-full-combined/answer.json)

### Chunk 00: effects e13, e14, e15, e16

Following the presented landing, the cinematic depicts the occupants exiting and establishing a surface expedition.

Support: observation_only; confidence: high. Cause event candidates: e11, e12.

Features: none. Controller/resource candidates: none.

Alternatives: The dark transition may omit an unknown interval between landing and departure.; Surface shots may be separate edits within the same cinematic rather than continuous actor execution.

Evidence needed: A continuous exit shot or authored cinematic track linking the landed capsule, hatch action and surface actors.

[Unmodified source](../../candidates/sol-guardian-00-full-combined/answer.json)

### Chunk 00: effects e22, e23

The group departs after suit checks, wrist-display examination and gestures.

Support: unresolved; confidence: low. Cause event candidates: e17, e18, e19, e20.

Features: none. Controller/resource candidates: none.

Alternatives: All actions may simply occur at fixed positions on a cinematic timeline.; An unseen earlier instruction or prerequisite may explain departure.; The wrist-display contact may have no causal relationship to movement.

Evidence needed: Readable display content, displayed dialogue or an authored dependency connecting the check or gesture to departure. Temporal adjacency alone is insufficient.

[Unmodified source](../../candidates/sol-guardian-00-full-combined/answer.json)

### Chunk 00: effects e24, e25, e27, e28, e29, e30, e31, e32

The cinematic continues an authored expedition route from the plain up a rocky ridge to a local crest.

Support: observation_only; confidence: high. Cause event candidates: e22, e23.

Features: none. Controller/resource candidates: none.

Alternatives: Cuts may join separate terrain sections and omit substantial travel.; The leader's pause and rifle movement may be staging rather than a response to a threat.

Evidence needed: Registered cinematic camera and actor tracks or continuous intervening imagery. No supplied evidence supports a combat, proximity or objective-completion trigger here.

[Unmodified source](../../candidates/sol-guardian-00-full-combined/answer.json)

### Chunk 01: effects e10, e11, e12

A scripted cinematic progression presents the group's ascent, apparent arrival at a crest, helmet close-up and sphere reveal in sequence.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02, e03, e05, e06, e07, e08, e09.

Features: none. Controller/resource candidates: none.

Alternatives: The shots are separately scheduled segments of a larger presentation rather than effects of the figures reaching a physical boundary.; A playback prerequisite may have been satisfied before this interval.

Evidence needed: A supplied media timeline or runtime playback trace linking these shots to a controller and showing whether any spatial report gates the reveal.

[Unmodified source](../../candidates/sol-guardian-01-full-combined/answer.json)

### Chunk 01: effects e01, e12, e13

The visible prologue might be associated with an intro playback mechanism, but the supplied highway intro controllers cannot be matched to it.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: The Mars-associated prologue is a separate presentation outside these mission controller definitions.; One of these controllers governs a later highway scene rather than the visible prologue.; Native execution was armed before visible playback.

Evidence needed: A resolved cinematic media reference or runtime invocation trace for controller family cinematic, key 992bb471, indices 1 and 2; their supplied definitions contain no resolved reference identifying these images.

[Unmodified source](../../candidates/sol-guardian-01-full-combined/answer.json)

### Chunk 01: effects e13, e14, e15, e16, e17, e18, e19, e20, e21, e22, e23, e24, e25, e26

Presentation timing advances from the sphere reveal through title animation into an illustrated history with coordinated displayed subtitles.

Support: observation_only; confidence: medium. Cause event candidates: e12.

Features: none. Controller/resource candidates: none.

Alternatives: The title and illustrated history are separate media assets joined by a transition.; An unseen input or prior prerequisite advanced playback.

Evidence needed: A supplied presentation timeline and input or controller trace identifying asset boundaries, completion callbacks and any skip or advance input.

[Unmodified source](../../candidates/sol-guardian-01-full-combined/answer.json)

### Chunk 01: effects e27, e28, e30

Completion of the illustrated introduction is followed by a transition or loading hold before an unseen destination scene.

Support: observation_only; confidence: medium. Cause event candidates: e25, e26.

Features: none. Controller/resource candidates: none.

Alternatives: The black interval includes a scheduled hold before loading begins.; The changing symbol reflects another background operation.; A scene may already be armed or loaded while its presentation remains hidden.

Evidence needed: A loading-state trace and later frames showing the first destination scene and any playable handoff; no such completion appears in the assigned interval.

[Unmodified source](../../candidates/sol-guardian-01-full-combined/answer.json)

### Chunk 01: effects e29

A separate notification process displays the Happy Horn label and icon during the black-screen interval.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: An item-related notification occurs independently of mission progression.; A delayed account or session notice is presented.; The notice is associated with an unseen background state change.

Evidence needed: The notice's event definition or a supplied account, inventory or UI event trace. Temporal overlap with the changing symbol cannot establish a reward or loading dependency.

[Unmodified source](../../candidates/sol-guardian-01-full-combined/answer.json)

### Chunk 02: effects e06

Completion of an unseen loading or transition prerequisite permits the highway cinematic to become visible after the black-screen hold.

Support: unresolved; confidence: medium. Cause event candidates: e02, e04, e05.

Features: none. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: The cinematic was already running behind black or a fade.; A separate scheduled transition, rather than loading completion itself, exposed the image.

Evidence needed: A loading-state trace, cinematic activation and playback timestamps, or a resolved cinematic resource binding.

[Unmodified source](../../candidates/sol-guardian-02-full-combined/answer.json)

### Chunk 02: effects e06, e09, e12, e16, e18, e22, e23, e26, e29

An authored highway intro cinematic timeline advances through establishing shots, drone inspection, armed-figure reaction and the opening-drone effect. The supplied cinematic family 6/key 992bb471/indices 1 and 2 are candidates.

Support: static_supported; confidence: medium. Cause event candidates: e06.

Features: G168. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: Multiple cinematic or scripted presentation segments are chained.; Some shots are driven by a separate presentation resource not resolved in these definitions.

Evidence needed: Resolved media or timeline references for definitions 80cb8d56 and 80cb8d57, plus runtime playback reports identifying which controller owns each shot.

[Unmodified source](../../candidates/sol-guardian-02-full-combined/answer.json)

### Chunk 02: effects e19, e20

The drone pauses to inspect the remains in the van, then departs as part of its authored search sequence; G168 is a possible inspected skeleton landmark.

Support: static_supported; confidence: medium. Cause event candidates: e18.

Features: G168. Controller/resource candidates: 992bb471:4:0, 992bb471:6:1, 992bb471:6:2.

Alternatives: The pause and blue glow are fixed cinematic staging without a target-detection operation.; The visible remains are another skeleton asset rather than G168.

Evidence needed: A cinematic binding to skeleton object 992bb471:4:0 or independently registered van and skeleton geometry, together with a scan-result event if one exists.

[Unmodified source](../../candidates/sol-guardian-02-full-combined/answer.json)

### Chunk 02: effects e22

The edit switches from observing the drone to a representation of its optical scanning view.

Support: observation_only; confidence: medium. Cause event candidates: e20, e21.

Features: none. Controller/resource candidates: none.

Alternatives: The vignette belongs to another observer.; The circular graphics are a cinematic overlay without an executed sensing operation.

Evidence needed: Camera ownership or timeline bindings linking the optical shot to the drone, and any native detection report.

[Unmodified source](../../candidates/sol-guardian-02-full-combined/answer.json)

### Chunk 02: effects e23, e24, e25

The optical search may reveal the armed figures, whose subsequent posture changes may represent noticing the drone or another disturbance.

Support: unresolved; confidence: low. Cause event candidates: e22.

Features: none. Controller/resource candidates: none.

Alternatives: The cut independently introduces figures that were already present.; Their movements are a fixed cinematic performance unrelated to sensing the drone.; They react to an offscreen stimulus unavailable without audio or wider coverage.

Evidence needed: Shot or performance bindings, matching sight lines across the edit, and actor perception or alert-state reports. First appearance alone cannot establish a spawn.

[Unmodified source](../../candidates/sol-guardian-02-full-combined/answer.json)

### Chunk 02: effects e06

The Happy Horn notice might share an initialization period with the subsequent cinematic, but no dependency is demonstrated.

Support: unresolved; confidence: low. Cause event candidates: e03.

Features: none. Controller/resource candidates: none.

Alternatives: The notice is independent of mission progression.; Both presentations follow an unseen initialization event without causing one another.

Evidence needed: The notice's producer and its relationship, if any, to mission or cinematic state transitions.

[Unmodified source](../../candidates/sol-guardian-02-full-combined/answer.json)

### Chunk 03: effects e01, e02, e03, e04, e06, e08

An already-running highway intro cinematic controls the optical shot, armed-figure cutaways and drone effect. The supplied intro cinematic controllers are plausible owners.

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: One controller may own only part of the presentation, with another sequence or native handoff controlling the remainder.

Evidence needed: Resolved cinematic assets or execution records linking each controller to shots and transitions; their inspected definitions contain no resolved tag-reference candidates identifying these frames.

[Unmodified source](../../candidates/sol-guardian-03-full-combined/answer.json)

### Chunk 03: effects e09, e10, e11, e12, e15

Completion of the drone's discovery effect advances into a staged first-person revival sequence across the first loading transition.

Support: unresolved; confidence: medium. Cause event candidates: e06, e07, e08.

Features: G086. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: Both presentations may follow an authored timeline rather than one effect triggering the next.; A native state change or earlier prerequisite may initiate the first-person segment.; G086 may serve a separate revival-related purpose rather than starting this cinematic.

Evidence needed: A cinematic completion/state transition link and registered target or player placement relative to G086. Its name and bounds alone do not prove a spatial resurrection trigger.

[Unmodified source](../../candidates/sol-guardian-03-full-combined/answer.json)

### Chunk 03: effects e22, e23, e24

The staged introduction finishes, a loading/state transition occurs, and the initial highway objective becomes visible during subsequent forward movement.

Support: static_supported; confidence: medium. Cause event candidates: e20, e21.

Features: G060, G057. Controller/resource candidates: 992bb471:29:42, 992bb471:32:3, 3c2f5ed5:5:3.

Alternatives: The objective may already be armed before 377 and merely become visible after a presentation delay.; A movement-sensitive report from G060 may participate.; The objective and safety subtitle may be independently scheduled after the handoff.

Evidence needed: Objective activation and display timestamps, control-handoff timing and sensor reports for pt_first_obj. The static dialogue sequence matches the visible request to enter the wall but does not identify its native producer.

[Unmodified source](../../candidates/sol-guardian-03-full-combined/answer.json)

### Chunk 03: effects e29, e31

Advancement from the highway approach into the interior changes mission progression to the weapon-search objective, with dialogue displayed before the objective panel.

Support: static_supported; confidence: medium. Cause event candidates: e25, e26, e27, e28.

Features: G071, G069, G104, G055, G061, G064. Controller/resource candidates: 992bb471:29:30, 3c2f5ed5:29:46, 992bb471:32:7, 992bb471:29:34, 992bb471:32:11, 3c2f5ed5:5:9.

Alternatives: The highway objective may complete before the doorway, with later interior progression producing the weapon objective.; Dialogue completion or a queued phase change may explain the 396-to-401 delay.; An unseen prerequisite could already have armed the interior objective.

Evidence needed: Ordered objective-state and player-trigger reports with registered positions. The source records provide separate highway, investigate-wall and get-weapon controllers, but not a proven runtime chain between them.

[Unmodified source](../../candidates/sol-guardian-03-full-combined/answer.json)

### Chunk 03: effects e29, e30

The displayed weapon-search dialogue is a playback candidate for sequence controller 3c2f5ed5:5:9, whose supplied metadata contains matching subtitle content.

Support: static_supported; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 3c2f5ed5:5:9.

Alternatives: Another producer could use the same dialogue resource.

Evidence needed: Runtime playback resource and producer identity. The visible subtitle establishes presentation; the catalog alone does not establish controller execution.

[Unmodified source](../../candidates/sol-guardian-03-full-combined/answer.json)

### Chunk 04: effects e03, e05, e07

Progress through wall-entry and early interior sensors may arm the weapon-search objective and overhead-warning sequence. G104 links to 3c2f5ed5/player_trigger 29/index 46; G089 links to index 47. The visible subtitles match sequence indices 9 and 10.

Support: static_supported; confidence: medium. Cause event candidates: e01, e02, e04.

Features: G104, G089, G090. Controller/resource candidates: 3c2f5ed5:29:46, 3c2f5ed5:29:47, 3c2f5ed5:5:9, 3c2f5ed5:5:10, 992bb471:32:11.

Alternatives: An earlier unseen prerequisite armed these sequences before the sampled approach.; Objective state, dialogue completion and separate spatial reports could independently produce the observed displays.; G090's flashlight name does not prove it directly activates the visible beam.

Evidence needed: Runtime objective-state changes and sensor reports, with registered player positions and resolved trigger-to-sequence dispatch.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e10, e11, e12, e13

Arrival at the chamber may activate the authored Ghost light-up sequence. G016/G017 link to start/continue player triggers, and the map-3 nux_ghost performance binds actor fc0e45a3:2:95. Ghost's displayed intention and system-difficulty subtitles precede the room becoming illuminated.

Support: static_supported; confidence: medium. Cause event candidates: e09.

Features: G016, G017, G113, G116. Controller/resource candidates: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:40:125, fc0e45a3:2:95, fc0e45a3:24:101, fc0e45a3:4:1, fc0e45a3:4:4, 3c2f5ed5:5:14, 3c2f5ed5:5:15, 3c2f5ed5:5:16.

Alternatives: A prior trigger may have armed a timed performance before the platform entry.; Start and continue sensors may gate different stages rather than each starting playback.; A mission-state timer could control room lighting independently of the visible Ghost performance.; Camera orientation and exposure contribute to the apparent brightness transition.

Evidence needed: Activation and completion reports for the Ghost performance, device-group changes, and the native conditions connecting G016/G017 to lighting. The supplied trigger definitions expose no resolved dispatch chain.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e14

The chamber reveal may be followed by an authored first-Fallen presentation associated with G019 and player_trigger fc0e45a3:29:122. The warning subtitle has multiple possible sequence producers.

Support: static_supported; confidence: low. Cause event candidates: e13.

Features: G019. Controller/resource candidates: fc0e45a3:29:122, 3c2f5ed5:5:15, 3c2f5ed5:5:16, 3c2f5ed5:5:17.

Alternatives: The figures were already active but hidden by darkness, geometry or camera direction.; A spatial trigger could activate actors independently of the lighting transition.; The warning may come from the delayed child in resource 80cb916f or the standalone resource 80cb9170; matching subtitle text cannot distinguish them.; The visible figures may belong to another staged group rather than the specifically named wall-climb beat.

Evidence needed: Actor activation records, performance states and sequence-instance timestamps. Resource 80cb916f includes a warning child delayed 10.4 seconds, but its local timing is not an absolute video schedule.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e15, e16, e17

The Ghost light-up sequence may advance into a fly-to-gun stage when occupancy monitor fc0e45a3:28:123 reports G020. The resulting route leads to the get-weapon cluster G056/G070/G111.

Support: static_supported; confidence: medium. Cause event candidates: e09, e13, e14.

Features: G020, G056, G070, G111. Controller/resource candidates: fc0e45a3:28:123, fc0e45a3:40:125, 3c2f5ed5:5:18, 992bb471:32:11, 992bb471:29:35.

Alternatives: Ghost's departure may follow a timer or presentation completion rather than player occupancy.; The rifle instruction and objective update may be driven separately from Ghost movement.; The monitor may keep an already-armed stage active rather than initiate it.

Evidence needed: G020 occupancy transitions, performance-stage changes and objective update producers, with resolved native dispatch conditions.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e18, e20

Reaching and acquiring the rifle at the crate enables the armed progression stage. The new ammunition HUD and equip effect establish acquisition before FIGHT THROUGH THE WALL appears.

Support: static_supported; confidence: medium. Cause event candidates: e17, e19.

Features: G070, G111. Controller/resource candidates: 992bb471:4:6, 992bb471:29:35, 992bb471:32:11, 992bb471:5:13, 3c2f5ed5:5:19.

Alternatives: Acquisition may be automatic at close range or require an unsampled button input.; The next objective may require both pickup and forward movement.; The get-weapon trigger may report proximity while an independent inventory condition completes the stage.

Evidence needed: Pickup/input events, inventory grant timing, get-weapon completion criteria and the next objective's activation condition. The supplied completion-sequence binding is a null sentinel.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e21, e23, e24

Forward progress around the broken corridor may report G091 or one of the nearby spawn-named volumes G000/G002, arming a corridor encounter or warning. The records separately contain an around-corner trigger and hallway sequence.

Support: static_supported; confidence: low. Cause event candidates: e19, e22.

Features: G091, G000, G002, G079. Controller/resource candidates: 3c2f5ed5:29:48, 3c2f5ed5:5:38, 3c2f5ed5:5:40, 3c2f5ed5:5:20, fc0e45a3:29:108, fc0e45a3:29:109.

Alternatives: Enemies may already have been active beyond the turn.; The tracker subtitle may be a separate mission-state response.; The 3c2f5ed5 presentation sequences and fc0e45a3 combat triggers may operate independently.

Evidence needed: Registered corridor positions, individual sensor reports, actor creation/activation records and resolved connections between triggers, sequences and squads.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e27

Progress past the tanks may activate a close-range enemy through the overlapping melee features G004 and G085, followed by the player's visible strike.

Support: static_supported; confidence: low. Cause event candidates: e26.

Features: G004, G085. Controller/resource candidates: fc0e45a3:29:111, 3c2f5ed5:29:58.

Alternatives: The enemy may have approached from an already-active group.; One volume may drive tutorial messaging while the other controls encounter progression.; The +20 reward may reflect a defeat completed between samples rather than a visible collapse.

Evidence needed: The enemy's actor identity and approach trajectory, both trigger reports, and the damage/death event corresponding to the melee.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e29, e30, e31

Entering the cargo-room approach may report the overlapping arena-entry features G005/G083 and activate the next encounter.

Support: static_supported; confidence: low. Cause event candidates: e28.

Features: G005, G083. Controller/resource candidates: fc0e45a3:29:112, 3c2f5ed5:29:56, fc0e45a3:1:64.

Alternatives: The room's actors may already be active and become visible only after the turn.; Garage objective and other garage squad families could supply different targets.; Tutorial and combat triggers may have separate effects despite overlapping geometry.

Evidence needed: Actor-to-squad identities, activation timestamps, registered entry position and native trigger-to-squad conditions. The garage objective squad is a candidate, not an identification of every visible actor.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 04: effects e34

The encouragement may follow combat progress or approach to the authored halfway/bridge region. Its displayed wording matches sequence 3c2f5ed5:5:21.

Support: static_supported; confidence: low. Cause event candidates: e30, e31, e32, e33.

Features: G092, G006. Controller/resource candidates: 3c2f5ed5:5:21, fc0e45a3:29:113.

Alternatives: A kill threshold or encounter-state change may queue the line.; A spatial report may start it regardless of remaining enemies.; A previously armed sequence may play after a delay.

Evidence needed: Dialogue dispatch time and producer, encounter completion state and halfway/bridge sensor reports.

[Unmodified source](../../candidates/sol-guardian-04-full-combined/answer.json)

### Chunk 05: effects c05e05, c05e06

Approaching the cache makes the chest interaction available and enables the cache subtitle. Sequence 3c2f5ed5:5:23 contains a sensor-reference candidate to G093's source key and binds the matching subtitle resource.

Support: static_supported; confidence: medium. Cause event candidates: c05e04.

Features: G093, G119. Controller/resource candidates: 3c2f5ed5:5:23, fc0e45a3:4:7.

Alternatives: Dialogue and prompt use different proximity conditions.; Dialogue was armed earlier and released when another condition became valid.

Evidence needed: Decoded meaning of the sequence's sensor-reference field, interaction-range data and runtime occupancy/sequence reports.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e07

Completion of the interaction indicated by the progress ring opens the chest and awards loot.

Support: static_supported; confidence: high. Cause event candidates: c05e05.

Features: G119. Controller/resource candidates: fc0e45a3:4:7.

Alternatives: The exact award producer may be an associated inventory or mission handler rather than the chest controller itself.

Evidence needed: Interaction-completion and inventory transaction records would identify the producer and exact completion time.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e10

Entry into the mine-region context enables sequence 3c2f5ed5:5:24. Its instance has a sensor-reference candidate to G094's source key, and its bound resource contains the displayed tripmine warning.

Support: static_supported; confidence: medium. Cause event candidates: c05e08, c05e09.

Features: G094, G084, G018. Controller/resource candidates: 3c2f5ed5:5:24, 3c2f5ed5:29:49, 3c2f5ed5:29:57, fc0e45a3:29:104.

Alternatives: G084 controls tutorial arming while G094 controls playback eligibility.; G018 controls hazard activation separately from dialogue.; A previously armed sequence begins after an internal delay.

Evidence needed: Native field semantics and ordered reports for the three overlapping sensors and the sequence.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e12

Progress into overlapping G007/G008 corridor volumes enables an enemy approach through the paired floor-grate area.

Support: static_supported; confidence: low. Cause event candidates: c05e11.

Features: G007, G008, G123, G124. Controller/resource candidates: fc0e45a3:29:114, fc0e45a3:29:115, fc0e45a3:4:11, fc0e45a3:4:12.

Alternatives: The Dreg was already active below the floor and only became visible at the opening.; A prior trigger enabled the enemy independently of the floor devices.

Evidence needed: Earlier uninterrupted views of the opening, device state changes, actor identity and activation reports. The grate pair's shared floor_gate_2 binding does not establish an observed opening animation.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e14, c05e15, c05e17, c05e18, c05e19, c05e20

Progress through corridor and rear-corridor trigger regions may enable additional close-range opposition while existing enemies pursue the player.

Support: static_supported; confidence: low. Cause event candidates: c05e11, c05e13.

Features: G007, G008, G009. Controller/resource candidates: fc0e45a3:29:114, fc0e45a3:29:115, fc0e45a3:29:116.

Alternatives: All observed enemies were active before the player entered view.; Only some appearances are trigger-driven; others are pursuit around cover.; An unseen prerequisite or earlier sensor enabled multiple groups.

Evidence needed: Runtime actor-to-squad joins, squad activation histories and sensor reports. Camera occlusion prevents wave boundaries from being inferred from first visibility.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e15, c05e18

A weapon, ability, enemy projectile or tripmine interaction produces the bright corridor blasts.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: G125, G126, G127, G128, G129, G130, G131. Controller/resource candidates: none.

Alternatives: A player ability causes one flash while a separate hazard causes another.; An enemy effect produces the blast.; A tripmine is shot or crossed between samples.

Evidence needed: Intermediate frames showing projectiles, contact or a device changing state, plus damage-source records.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e22, c05e23, c05e24, c05e25, c05e27

Approach through the later chamber's candidate G010 region enables defenders or their movement toward the player.

Support: static_supported; confidence: low. Cause event candidates: c05e21.

Features: G010. Controller/resource candidates: fc0e45a3:29:106.

Alternatives: Defenders were already active and are revealed by the chamber sightline.; Separate earlier conditions activate the wall, floor and doorway actors.; Surviving actors move between these positions.

Evidence needed: A registered route, trigger-report history and actor/squad identities. No visible target can currently be assigned to a specific authored squad.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e31

Leaving the combat chamber toward the exit/transition regions enables sequence 3c2f5ed5:5:22, whose resource contains the displayed passage dialogue.

Support: static_supported; confidence: low. Cause event candidates: c05e30.

Features: G015, G095. Controller/resource candidates: fc0e45a3:29:119, 3c2f5ed5:29:50, 3c2f5ed5:5:22.

Alternatives: A kill-count or encounter-state prerequisite enables the line.; An earlier trigger arms the sequence and playback occurs during departure.; A timer produces the apparent exit correlation.

Evidence needed: Decoded dispatch and prerequisite logic, with ordered exit-sensor, encounter-state and sequence-start records. The last visible kill is insufficient evidence for total clearance.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 05: effects c05e33, c05e35

Progress through the exterior reveal context enables the location presentation and Cosmodrome dialogue; G103 is a candidate reveal sensor and 3c2f5ed5:5:27 binds the matching subtitle resource.

Support: static_supported; confidence: medium. Cause event candidates: c05e32, c05e34.

Features: G095, G072, G096, G103. Controller/resource candidates: 3c2f5ed5:29:50, 992bb471:29:38, 3c2f5ed5:29:51, 3c2f5ed5:5:27.

Alternatives: The HUD banner, objective sensor and dialogue have separate conditions.; Dialogue was armed inside the transition tunnel.; G072 and G103 report similar occupancy in different phases without directly causing each other's effects.

Evidence needed: Native map-change timing, objective state and reveal/sequence reports. No scan or objective completion should be inferred solely from the overlapping volumes.

[Unmodified source](../../candidates/sol-guardian-05-full-combined/answer.json)

### Chunk 06: effects e03, e05

Leaving the tunnel may satisfy the graveyard-entry objective or reveal condition represented by G072 and G103, enabling the exterior presentation and Cosmodrome subtitle sequence.

Support: static_supported; confidence: medium. Cause event candidates: e01, e04.

Features: G072, G096, G103. Controller/resource candidates: 992bb471:29:38, 3c2f5ed5:29:51, 3c2f5ed5:5:27.

Alternatives: A condition satisfied earlier armed delayed playback.; The HUD location banner and mission reveal may use separate systems.; Only one of the overlapping phase-specific volumes may be active.

Evidence needed: Registered player positions, active phase and scope, sensor reports, and the dispatch relationship to sequence resource 80cb917a.

[Unmodified source](../../candidates/sol-guardian-06-full-combined/answer.json)

### Chunk 06: effects e07, e08, e09

A ketch-cue or ketch-arrival condition in the broad G029/G030 area may arm the sky presentation, incoming warning and subsequent distortion. The supplied cinematic controller is a candidate presentation controller, not proof that player control was removed.

Support: static_supported; confidence: medium. Cause event candidates: e04.

Features: G029, G030. Controller/resource candidates: 9243dffb:29:23, 9243dffb:29:24, 9243dffb:6:22, 3c2f5ed5:5:28.

Alternatives: Arrival playback follows an objective or timer armed before the camera looks upward.; The distortion is a separate effect with a different cause.; G029 and G030 serve distinct cue and execution stages.

Evidence needed: Runtime activation times for both player triggers and the cinematic controller, effect ownership, and dispatch timestamps. Camera direction alone cannot establish the trigger.

[Unmodified source](../../candidates/sol-guardian-06-full-combined/answer.json)

### Chunk 06: effects e11, e12, e14

Progress through the upper approach and into the yard may satisfy a dropship condition represented by G031 or G038, or advance an already armed arrival sequence, producing the close flyover and combat objective presentation.

Support: static_supported; confidence: low. Cause event candidates: e10, e13.

Features: G031, G038. Controller/resource candidates: 9243dffb:29:29, 9243dffb:29:30, 3c2f5ed5:5:29, 992bb471:32:17.

Alternatives: The flyover is timed from the earlier arrival and independent of current movement.; Fight Through the Fallen was active before its sampled HUD appearance.; The close craft belongs to a different dropship instance than the first arrival presentation.

Evidence needed: Sensor reports, objective activation records, craft runtime identity and route assignment. The footage does not distinguish the first and second dropship trigger.

[Unmodified source](../../candidates/sol-guardian-06-full-combined/answer.json)

### Chunk 06: effects e15

Entering the combat yard may activate a drop or ambush encounter represented by G032, G033 or G034, after which ground enemies engage the player near the wreck.

Support: static_supported; confidence: low. Cause event candidates: e12, e13, e14.

Features: G032, G033, G034. Controller/resource candidates: 9243dffb:29:25, 9243dffb:29:26, 9243dffb:29:28, 9243dffb:1:14, 9243dffb:1:15.

Alternatives: Ground enemies were already present but off camera.; An earlier condition activated them before the player's descent.; The craft and ground combat are coordinated without a visible passenger drop.

Evidence needed: Actor creation and activation records joined to squad IDs, passenger deployment evidence, and player-trigger reports. First visibility and flyover adjacency cannot substitute for these.

[Unmodified source](../../candidates/sol-guardian-06-full-combined/answer.json)

### Chunk 06: effects e18, e19

Incoming attacks reduce the player's status bar and produce the critical-damage overlay; retreat behind the building and containers reduces exposure, followed by visible recovery.

Support: observation_only; confidence: high. Cause event candidates: e17, e18.

Features: none. Controller/resource candidates: none.

Alternatives: Several attackers or area effects contribute damage.; Recovery begins because sufficient time passes without damage rather than because a particular cover threshold is crossed.

Evidence needed: Damage-source records and recovery-state timing; the visible sequence does not require a mission trigger.

[Unmodified source](../../candidates/sol-guardian-06-full-combined/answer.json)

### Chunk 06: effects e23, e25, e27

Movement toward the garage may satisfy exit-shank or backup-area conditions associated with G036/G037, contributing enemies to the entrance engagement.

Support: static_supported; confidence: low. Cause event candidates: e21, e22.

Features: G036, G037. Controller/resource candidates: 9243dffb:29:31, 9243dffb:29:32, 9243dffb:1:18.

Alternatives: The enemies were preplaced or activated earlier.; The hovering actors are not members of the authored exit-shank squad.; The backup trigger concerns a later state not reached here.

Evidence needed: Runtime actor-to-squad joins, active encounter phase, trigger reports and activation timestamps. Shank labels establish actor type, not controller ownership.

[Unmodified source](../../candidates/sol-guardian-06-full-combined/answer.json)

### Chunk 07: effects e04

Accumulated combat rewards, including the close garage defeat, cross the level-2 progression threshold.

Support: observation_only; confidence: medium. Cause event candidates: e02, e03.

Features: none. Controller/resource candidates: none.

Alternatives: Earlier unseen rewards contributed to the threshold.; The progression display was delayed relative to the decisive reward.

Evidence needed: Experience totals and reward-dispatch timing around the garage fight.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 07: effects e06, e08

Advancing from the garage into the interior satisfies an already active route condition, potentially involving G100/3c2f5ed5:29:53, and advances ship-search presentation. The visible old-jumpship subtitle matches sequence resource 80cb917d bound to 3c2f5ed5:5:30.

Support: static_supported; confidence: low. Cause event candidates: e03, e05.

Features: G100. Controller/resource candidates: 3c2f5ed5:29:53, 3c2f5ed5:5:30, 992bb471:32:20.

Alternatives: A prior encounter completion, rather than interior occupancy, enabled the objective.; The sequence was armed earlier and playback waited for another condition.; G100 reported at a different point because of its broad extent or active scope.

Evidence needed: The active scoped instance, runtime sensor reports and the dispatch chain to the objective and dialogue sequence.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 07: effects e11, e13, e14, e15

The Dock 13 approach enemies may belong to the map-13 initial or gating squads 062dd95d:1:5, :1:6 and :1:7.

Support: static_supported; confidence: low. Cause event candidates: e10, e12.

Features: none. Controller/resource candidates: 062dd95d:1:5, 062dd95d:1:6, 062dd95d:1:7.

Alternatives: The actors were already active before the approach.; Some actors came from another squad or moved between connected spaces.

Evidence needed: Actor-to-squad identity and activation records; the images establish visibility and combat, not spawn events.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 07: effects e17, e19

Hangar progression is reported by a region or volume condition, with 992bb471:29:40 referencing hangar sensor 992bb471:55:85, G065 linked to 992bb471:29:41, and G101 linked to 3c2f5ed5:29:54 as competing candidates. The ship-clearance subtitle matches resource 80cb917e bound to 3c2f5ed5:5:31.

Support: static_supported; confidence: medium. Cause event candidates: e16.

Features: G065, G101. Controller/resource candidates: 992bb471:29:40, 992bb471:55:85, 992bb471:29:41, 3c2f5ed5:29:54, 3c2f5ed5:5:31, 992bb471:32:23.

Alternatives: Clearing the approach enemies enabled progression before the ship entered view.; Earlier sensor reporting armed a delayed presentation.; Another native condition selects the objective while these sensors serve other purposes.

Evidence needed: Registered player poses, sensor firing times and executable connections between the sensors, objective and sequence.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 07: effects e18, e21, e23, e24, e25, e26, e27

The hangar battle uses authored initial, ship-associated or subsequent squad groups; G045/G046/G047 and their player-trigger controllers are possible spatial inputs to encounter staging.

Support: static_supported; confidence: low. Cause event candidates: e16, e22.

Features: G044, G045, G046, G047. Controller/resource candidates: 062dd95d:29:15, 062dd95d:29:16, 062dd95d:29:17, 062dd95d:29:18, 062dd95d:1:8, 062dd95d:1:9, 062dd95d:1:10, 062dd95d:1:11, 062dd95d:1:12.

Alternatives: All observed actors were present before entering view.; Later visibility reflects movement or occlusion rather than a reinforcement wave.; A casualty count or timer, rather than player movement, staged later actors.

Evidence needed: Runtime squad activation and actor identity records correlated with sensor occupancy; no observed first appearance alone discriminates these models.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 07: effects e31

A hangar completion condition becomes satisfied after the observed combat, potentially through the authored m04a/m04b objective progression. The displayed departure-attempt subtitle matches resource 80cb917f bound to 3c2f5ed5:5:32.

Support: static_supported; confidence: medium. Cause event candidates: e26, e27, e28, e29, e30.

Features: G062. Controller/resource candidates: 992bb471:32:23, 992bb471:32:26, 3c2f5ed5:5:32.

Alternatives: A selected subset of enemies, rather than every hostile, is required.; The Captain's defeat is the decisive prerequisite and remaining actors are optional.; A spatial condition near the ship is additionally required.; The native completion condition was already satisfied and presentation waited for a delay or queue.

Evidence needed: Objective completion predicates, surviving actor states and the timestamp of the native completion report. The last visible kill at 776 does not establish which predicate changed.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 07: effects e32, e33

Post-combat progression starts the outro cinematic represented by 992bb471:6:29, scoped to map 13 state index 1 and phase 439d9d22.

Support: static_supported; confidence: medium. Cause event candidates: e29, e31.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: A previously armed cinematic waits for the departure-attempt sequence to finish.; A hidden phase transition independently schedules loading and cinematic playback.; The initiating condition includes an unobserved state change during the one-second gaps.

Evidence needed: The outro controller's runtime start request and phase-transition dispatch. Its definition names the cinematic but does not expose the start dependency.

[Unmodified source](../../candidates/sol-guardian-07-full-combined/answer.json)

### Chunk 08: effects e01, e03, e20, e24

An earlier mission prerequisite arms and dispatches the authored outro cinematic, whose timeline then directs the hangar and exterior shots.

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: A mission-completion condition, ship-object interaction or objective completion before this interval may dispatch the cinematic.; Native execution may have been armed before visible playback; the fade-in need not coincide with the dispatch time.

Evidence needed: The runtime dispatch and completion-predicate trace for cinematic 992bb471:6:29, including its transition from the preceding phase.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 08: effects e10, e12, e13

Ghost's depicted work on the ship is the narrative prerequisite for the startup and lift sequence.

Support: unresolved; confidence: medium. Cause event candidates: e04, e05, e07, e08.

Features: G137, G138. Controller/resource candidates: 992bb471:6:29, 062dd95d:4:2, 062dd95d:4:3.

Alternatives: The beams, Ghost disappearance and startup may be independent timed beats in one cinematic.; A prior unseen prerequisite may already have authorized ship startup.; The Guardian's short approach may coincide with startup without controlling it.

Evidence needed: Cinematic event tracks or runtime messages connecting Ghost's effect completion to ship illumination, engine activation and lift; object-controller definitions alone expose no such dependency.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 08: effects e13, e20, e22

The visually activated engines provide the depicted propulsion for the ship's rise and departure.

Support: observation_only; confidence: medium. Cause event candidates: e10, e12.

Features: G137. Controller/resource candidates: 992bb471:6:29.

Alternatives: Engine effects and ship transforms may be synchronized animation outputs without a simulated thrust dependency.

Evidence needed: The ship animation and effects tracks, or runtime evidence showing whether engine activation gates motion.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 08: effects e17, e18, e21

The outro timeline reveals or directs the alien arrival after the ship has lifted, creating the immediate threat before departure.

Support: unresolved; confidence: medium. Cause event candidates: e13, e16.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: Actors may already exist outside the camera view before 844.; Arrival could be tied to an earlier mission state or a timed cinematic cue rather than ship altitude.; The apparent threat reveal may be accomplished entirely by camera cuts.

Evidence needed: Actor creation, visibility and animation tracks with runtime identities; a link to any gameplay squad controller would be required before treating this as a reinforcement spawn.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 08: effects e19, e20, e22

The transport introduced in the displayed dialogue removes the Guardian from the hangar and places the Guardian aboard before the ship leaves.

Support: observation_only; confidence: medium. Cause event candidates: e15, e17, e18.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: The transport effect may be a fixed cinematic beat whose timing does not depend on alien presence.; The blue effect may hide the actor before an offscreen placement change; no destination transform is visible.

Evidence needed: The transport event's actor-removal and destination-placement records, and its dependency on enemy arrival versus cinematic time.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 08: effects e28, e29, e30, e31

Completion of the outro leads into the post-activity advancement and reward presentation.

Support: observation_only; confidence: medium. Cause event candidates: e24, e25, e26, e27.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: Activity completion and reward eligibility may have been committed before the cinematic ended.; The cinematic's end may only release a presentation transition already pending.

Evidence needed: Activity-completion, reward-grant and cinematic-completion timestamps; the result screen alone does not identify the mission's terminal predicate.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 08: effects e33, e34, e35

A Continue confirmation on the rewards page initiates the next loading transition, during which the ship reward notification appears.

Support: observation_only; confidence: medium. Cause event candidates: e32.

Features: none. Controller/resource candidates: none.

Alternatives: A timed automatic transition could coincide with the changing Continue indicator.; The reward may already have been granted before confirmation, with its notification delayed until loading.

Evidence needed: Recorded controller inputs and UI transition events, together with the reward-grant timestamp.

[Unmodified source](../../candidates/sol-guardian-08-full-combined/answer.json)

### Chunk 09: effects e03

A queued reward notification is presented after leaving the results screen.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02.

Features: none. Controller/resource candidates: none.

Alternatives: The award was committed earlier and only its notification is delayed.; Leaving results initiates the award rather than merely displaying it.

Evidence needed: Reward transaction timing, inventory state before and after dismissal, and notification queue timing.

[Unmodified source](../../candidates/sol-guardian-09-full-combined/answer.json)

### Chunk 09: effects e05

A post-results transition reaches readiness and begins the flight cinematic; its native execution could have been armed during the preceding black interval.

Support: unresolved; confidence: medium. Cause event candidates: e02, e04.

Features: none. Controller/resource candidates: none.

Alternatives: Destination loading completion directly dispatches playback.; A pre-armed cinematic becomes visible after a fade or readiness gate.; An automatic sequence proceeds independently of the exact rewards-dismissal time.

Evidence needed: The destination transition record, cinematic resource binding, and separate native start and first-visible-frame timestamps.

[Unmodified source](../../candidates/sol-guardian-09-full-combined/answer.json)

### Chunk 09: effects e15, e16, e17

The panorama finishes, then a loading boundary prepares the closer Tower arrival presentation.

Support: observation_only; confidence: medium. Cause event candidates: e12, e13, e14.

Features: none. Controller/resource candidates: none.

Alternatives: One cinematic is temporarily interrupted while additional resources load.; Two separately dispatched cinematics are joined by a destination transition.

Evidence needed: Cinematic instance/resource IDs and transition callbacks spanning 947–955.

[Unmodified source](../../candidates/sol-guardian-09-full-combined/answer.json)

### Chunk 09: effects e20

The hovering craft's transport presentation deposits the Guardian on the terrace, followed by the craft's departure and a stand-up animation.

Support: observation_only; confidence: high. Cause event candidates: e19.

Features: none. Controller/resource candidates: none.

Alternatives: The craft, effect and Guardian are independently animated elements synchronized by a cinematic timeline.; The Guardian is revealed at an authored point without a gameplay transport operation.

Evidence needed: The arrival animation track, actor visibility/placement events and any transport or player-creation callback. The visual sequence alone cannot identify a gameplay spawn.

[Unmodified source](../../candidates/sol-guardian-09-full-combined/answer.json)

### Chunk 09: effects e22, e24, e26, e27

An authored cinematic schedule coordinates subtitle changes, companion movement, camera orbit and the Guardian's turn toward the stairs.

Support: observation_only; confidence: high. Cause event candidates: e20, e21.

Features: none. Controller/resource candidates: none.

Alternatives: Animation completion callbacks advance individual beats.; Camera or actor milestones release particular subtitle segments.; A prerequisite armed before the Guardian became visible controls the presentation.

Evidence needed: The exact cinematic timeline and event bindings, including subtitle dispatches and actor/camera callbacks. No measured movement supports assigning these beats to mission trigger volumes.

[Unmodified source](../../candidates/sol-guardian-09-full-combined/answer.json)

### Chunk 09: effects e29

The terrace cinematic reaches its ending and hands off to another loading stage.

Support: observation_only; confidence: medium. Cause event candidates: e27, e28.

Features: none. Controller/resource candidates: none.

Alternatives: A skip input ends the cinematic.; A queued destination transition becomes ready and closes the presentation.; The fade is an internal loading break before further cinematic content.

Evidence needed: Input history, cinematic completion/skip events and the next visible scene after 1009.

[Unmodified source](../../candidates/sol-guardian-09-full-combined/answer.json)

### Chunk 10: effects e04, e05

Completion of the introduction initiates a transition to the playable Tower destination.

Support: unresolved; confidence: medium. Cause event candidates: e03.

Features: none. Controller/resource candidates: none.

Alternatives: An unseen skip input ends the cinematic.; A previously queued destination request independently produces the fade and loading presentation.

Evidence needed: Cinematic completion, skip-input and destination-request timestamps; the inspected mission outro definition does not bind this Tower handoff.

[Unmodified source](../../candidates/sol-guardian-10-full-combined/answer.json)

### Chunk 10: effects e06, e07

An earlier progression or Tower-entry prerequisite queues the next quest step, whose notification becomes visible during loading.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: The quest state changes at approximately 1031.; The state changed earlier and presentation is delayed.; Destination initialization advances the quest before world rendering resumes.

Evidence needed: Quest-state mutation and notification-queue timestamps together with destination initialization records. No visible player movement can establish a proximity trigger while the world is hidden.

[Unmodified source](../../candidates/sol-guardian-10-full-combined/answer.json)

### Chunk 10: effects e08

A notification display timer expires after the new-step card finishes presenting.

Support: observation_only; confidence: medium. Cause event candidates: e06, e07.

Features: none. Controller/resource candidates: none.

Alternatives: An unseen dismissal input removes the notification.; A UI-state change suppresses it while loading continues.

Evidence needed: Notification lifetime configuration or dismissal-input evidence; disappearance alone does not indicate objective completion.

[Unmodified source](../../candidates/sol-guardian-10-full-combined/answer.json)

### Chunk 10: effects e09, e10

Destination presentation becomes ready, revealing the plaza and restoring the third-person Guardian and gameplay HUD.

Support: observation_only; confidence: medium. Cause event candidates: e05.

Features: none. Controller/resource candidates: none.

Alternatives: The world and actor were already active behind black.; Rendering, actor visibility and control become available in separate stages.; The haze is an arrival effect rather than merely a fade transition.

Evidence needed: Destination readiness, actor creation or visibility, and control-enable records. One-second images cannot establish their order.

[Unmodified source](../../candidates/sol-guardian-10-full-combined/answer.json)

### Chunk 10: effects e11

The Tower Plaza location banner is dispatched during destination presentation.

Support: observation_only; confidence: medium. Cause event candidates: e09, e10.

Features: none. Controller/resource candidates: none.

Alternatives: A region sensor reported earlier and the banner was delayed.; A fixed arrival sequence displays the banner without a fresh physical boundary crossing.

Evidence needed: Banner dispatch and native region-sensor timestamps, with a registered player pose if a boundary trigger is proposed.

[Unmodified source](../../candidates/sol-guardian-10-full-combined/answer.json)

### Chunk 10: effects e16, e17, e18, e19, e20

Player navigation takes the Guardian from the lower plaza up the stairs toward the central passage, plausibly following the displayed instruction to find Zavala.

Support: observation_only; confidence: medium. Cause event candidates: e07, e15.

Features: none. Controller/resource candidates: none.

Alternatives: The player is exploring independently.; Colored markers lead toward other actors rather than the quest destination.; The selected passage may be only part of a longer route.

Evidence needed: Input or tracked-objective evidence and continued footage showing the passage destination. No conversation, quest completion or passage-entry trigger is visible here.

[Unmodified source](../../candidates/sol-guardian-10-full-combined/answer.json)

### Chunk 11: effects e13, e15

Entering a vendor's eligible interaction range exposes an Approach prompt.

Support: observation_only; confidence: medium. Cause event candidates: e12, e14.

Features: none. Controller/resource candidates: none.

Alternatives: Prompt visibility also depends on facing, target selection or UI priority.; Eligibility may already have been armed by an earlier quest prerequisite.

Evidence needed: Registered player and vendor poses, interaction eligibility state and prompt-target records around both prompt appearances.

[Unmodified source](../../candidates/sol-guardian-11-full-combined/answer.json)

### Chunk 11: effects e16, e17

An interaction input directed at Zavala opens his vendor interface and selects the eligible A Titan Rises conversation.

Support: observation_only; confidence: high. Cause event candidates: e15.

Features: none. Controller/resource candidates: none.

Alternatives: Proximity or another UI command could initiate the transition.; The conversation's eligibility was established before this interval, while the local interaction only displayed it.

Evidence needed: Input timing, vendor-open request and quest eligibility state; the visible prompt alone cannot establish activation.

[Unmodified source](../../candidates/sol-guardian-11-full-combined/answer.json)

### Chunk 11: effects e19

Activating Continue advances the visible conversation stage to the Titan cache reward stage.

Support: observation_only; confidence: high. Cause event candidates: e17, e18.

Features: none. Controller/resource candidates: none.

Alternatives: A previously scheduled conversation completion could expose the reward at approximately the same time.; The quest state may advance before its notification finishes rendering.

Evidence needed: Continue input and quest-transition timestamps, including any native sequence completion condition.

[Unmodified source](../../candidates/sol-guardian-11-full-combined/answer.json)

### Chunk 11: effects e21, e25

Acquiring Titan's Field Issue grants Scoutmail and currency, then satisfies the cache stage and exposes the Equip Armor stage.

Support: observation_only; confidence: high. Cause event candidates: e19, e20.

Features: none. Controller/resource candidates: none.

Alternatives: The acquisition and quest advancement may be separate handlers sharing an eligibility condition.; The later Equip Armor notification may be delayed behind other queued notices.

Evidence needed: Reward transaction, inventory grant and quest-state records, with notification enqueue and display times.

[Unmodified source](../../candidates/sol-guardian-11-full-combined/answer.json)

### Chunk 11: effects e22, e23, e24

Resolving the initial vendor conversation or cache transaction makes additional quest offers and progression notices eligible for presentation.

Support: unresolved; confidence: low. Cause event candidates: e18, e21.

Features: none. Controller/resource candidates: none.

Alternatives: The offers were already eligible and merely queued behind the introductory panels.; Prior mission completion, account state or an unseen prerequisite enabled some or all of them.; Legend of the Titan progression and the two optional offers may use independent conditions.

Evidence needed: Quest eligibility snapshots before opening Zavala, the vendor offer queue and state changes during Continue and Acquire.

[Unmodified source](../../candidates/sol-guardian-11-full-combined/answer.json)

### Chunk 12: effects e07, e10, e13

The optional Zavala offers were accepted during the vendor sequence, with their active-step notifications presented later.

Support: observation_only; confidence: high. Cause event candidates: e01, e02, e03.

Features: none. Controller/resource candidates: none.

Alternatives: Acceptance occurred before or between the sampled offer screens.; Notifications represent delayed presentation of previously established quest state.

Evidence needed: Accept/decline input history or timestamped quest-state changes would establish the exact acceptance moments.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 12: effects e06, e12

Equipping the newly received Scoutmail satisfied A Titan Rises step 4 and enabled the weapon-requisition step.

Support: observation_only; confidence: high. Cause event candidates: e03, e05.

Features: none. Controller/resource candidates: none.

Alternatives: A broader equipment-state check recognized completion after the equip action.; Quest state advanced earlier than the notification was presented.

Evidence needed: An equipment-change record and quest-condition evaluation timestamps would distinguish immediate equip handling from deferred state evaluation.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 12: effects e07, e10, e12

Several quest notices were presented serially after their underlying changes, explaining their appearance during unrelated menu inspections.

Support: unresolved; confidence: medium. Cause event candidates: e01, e02, e06.

Features: none. Controller/resource candidates: none.

Alternatives: Each notification followed a separate delayed condition evaluation.; Menu changes released suppressed notices.; Some notices were caused by prerequisites outside the supplied interval.

Evidence needed: Separate timestamps for quest-state mutation, notification enqueueing and notification display; presentation timing alone cannot recover native execution or arming time.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 12: effects e21, e22

An interaction input within Banshee-44's available Approach range opened the vendor and its eligible weapon-requisition panel.

Support: observation_only; confidence: high. Cause event candidates: e12, e19, e20.

Features: none. Controller/resource candidates: none.

Alternatives: The interface opened automatically on proximity.; A pending interaction request was accepted after the visible prompt appeared.

Evidence needed: Interaction input and vendor-open records, together with quest eligibility state and a registered interaction volume.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 12: effects e24, e25

Acquiring Psi Umbra I from the four-weapon choice satisfied the requisition step and exposed the equip-weapon step.

Support: observation_only; confidence: high. Cause event candidates: e22, e23.

Features: none. Controller/resource candidates: none.

Alternatives: The acquisition and quest advancement were separate results of the same reward-claim transaction.; A later inventory-state check recognized the requisition.

Evidence needed: The reward transaction, inventory insertion and quest advancement timestamps.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 12: effects e28, e29

Equipping the newly acquired primary weapon satisfied step 6 and advanced A Titan Rises to Retrieve Your Ship.

Support: observation_only; confidence: high. Cause event candidates: e24, e25, e27.

Features: none. Controller/resource candidates: none.

Alternatives: A deferred equipment-state check recognized the equipped reward.; Quest advancement and the Light increase were parallel consequences of the equipment change.

Evidence needed: A post-equip item identity and timestamped quest-condition record would confirm the exact item and evaluation mechanism.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 12: effects e32

The route through the entry corridor crossed a Tower location-report boundary, causing the Tower Hangar banner.

Support: unresolved; confidence: medium. Cause event candidates: e31.

Features: none. Controller/resource candidates: none.

Alternatives: A preceding boundary crossing armed a delayed display.; Streaming readiness or a location-state update released the banner.

Evidence needed: Tower-specific location volumes, registered player poses and native location-report versus banner-presentation timestamps.

[Unmodified source](../../candidates/sol-guardian-12-full-combined/answer.json)

### Chunk 13: effects e05, e06

An explicit vendor interaction after approaching Amanda opens the ship-retrieval completion panel, conditional on previously satisfied quest prerequisites.

Support: observation_only; confidence: high. Cause event candidates: e04.

Features: none. Controller/resource candidates: none.

Alternatives: Proximity could automatically open the panel.; Completion eligibility could have been armed before arrival, with interaction only revealing it.

Evidence needed: Interaction-input timing, vendor activation conditions and quest-state transitions surrounding the panel opening.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 13: effects e08, e10

Acquiring the highlighted Arcadia Class Jumpship reward closes the completion panel, grants the ship and advances the next quest to Talk to Zavala.

Support: observation_only; confidence: high. Cause event candidates: e06, e07.

Features: none. Controller/resource candidates: none.

Alternatives: The new quest step may be committed by an earlier completion acknowledgement and its notice delayed until reward acquisition.; The vendor panel may bundle reward acquisition and quest advancement into one acknowledgement.

Evidence needed: Reward transaction and quest-state logs registered against the acquisition input between 1315 and 1316.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 13: effects e02, e14

Traversing the hangar entrance and later the plaza exit changes the displayed location label.

Support: unresolved; confidence: medium. Cause event candidates: e01, e13.

Features: none. Controller/resource candidates: none.

Alternatives: Region detection may precede the banner by a presentation delay.; A streaming or broader location-state change may drive the label without a dedicated local trigger.

Evidence needed: Tower-specific region volumes, their active scopes and timestamped region sensor reports. Mission map-13 hangar records cannot supply this association.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 13: effects e19, e20

Interacting with Zavala after traversing the chamber opens the active Talk to Zavala quest panel.

Support: observation_only; confidence: high. Cause event candidates: e18.

Features: none. Controller/resource candidates: none.

Alternatives: Proximity alone may open the quest panel.; The Approach prompt earlier in the traversal may initially refer to another nearby vendor before the final interaction target changes.

Evidence needed: The interaction target and input event at the world-to-vendor transition.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 13: effects e22

Acknowledging Continue on Zavala's quest panel completes the conversation step and advances Nothing Left but the Fall to Restoration.

Support: observation_only; confidence: high. Cause event candidates: e20, e21.

Features: none. Controller/resource candidates: none.

Alternatives: The quest may advance when the panel opens, with Continue only dismissing it and releasing the notification.; Vendor dismissal could be the commit point for a pending advance.

Evidence needed: Quest-state snapshots before opening, while displaying and after acknowledging the panel.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 13: effects e23, e24

A reward associated with acknowledging Zavala's conversation grants enough experience to reach level 3.

Support: unresolved; confidence: medium. Cause event candidates: e21.

Features: none. Controller/resource candidates: none.

Alternatives: Previously earned experience may be committed or presented only after the vendor interface closes.; The level-up could be queued independently of the particular Continue action.

Evidence needed: Experience totals and reward-grant records immediately before and after the vendor acknowledgement, including queued presentation timing.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 13: effects e26

The level increase exposes an available Striker progression choice, prompting inspection of the ability grid and Lift.

Support: unresolved; confidence: medium. Cause event candidates: e23, e24, e25.

Features: none. Controller/resource candidates: none.

Alternatives: Subclass progression may use an independent experience threshold.; The available choice may have existed earlier and only now be inspected.

Evidence needed: Subclass progression state before the level-up and an acquisition or selection record after highlighting Lift.

[Unmodified source](../../candidates/sol-guardian-13-full-combined/answer.json)

### Chunk 14: effects e08

Activating Preview on the highlighted Arcadia Class Jumpship opens the item-preview interface.

Support: observation_only; confidence: high. Cause event candidates: e07.

Features: none. Controller/resource candidates: none.

Alternatives: An equivalent item-details input may invoke the same preview.

Evidence needed: The input event between the highlighted inventory item and preview opening.

[Unmodified source](../../candidates/sol-guardian-14-full-combined/answer.json)

### Chunk 14: effects e09

The preview's model becomes available after the empty loading state, allowing the ship to render.

Support: observation_only; confidence: medium. Cause event candidates: e08.

Features: none. Controller/resource candidates: none.

Alternatives: A deliberate reveal delay or another rendering gate could produce the same sequence.

Evidence needed: Asset-readiness and preview-render state events; the samples alone do not identify the loading mechanism.

[Unmodified source](../../candidates/sol-guardian-14-full-combined/answer.json)

### Chunk 14: effects e10

A preview information-toggle action hides the title and description while keeping the model displayed.

Support: observation_only; confidence: medium. Cause event candidates: e09.

Features: none. Controller/resource candidates: none.

Alternatives: The interface may automatically hide its information after inactivity.

Evidence needed: A recorded toggle input or preview-interface timing definition.

[Unmodified source](../../candidates/sol-guardian-14-full-combined/answer.json)

### Chunk 14: effects e11, e12

Dismissal of the ship preview and character interface restores the Tower world view.

Support: observation_only; confidence: high. Cause event candidates: e10.

Features: none. Controller/resource candidates: none.

Alternatives: A single close-all action could replace separate dismissals.

Evidence needed: Input events across 1406–1408 to distinguish one action from multiple interface closures.

[Unmodified source](../../candidates/sol-guardian-14-full-combined/answer.json)

### Chunk 14: effects e16

A Go to Orbit action may progress or complete after the circular Y indicator appears, initiating the black transition.

Support: observation_only; confidence: medium. Cause event candidates: e13, e15.

Features: none. Controller/resource candidates: none.

Alternatives: Another transition could follow an incomplete or canceled orbit action.; The black frame could result from recording interruption.

Evidence needed: Continuation showing orbit or another destination, together with action-completion or transition-state evidence. Trigger acceptance could precede visible blackout.

[Unmodified source](../../candidates/sol-guardian-14-full-combined/answer.json)

