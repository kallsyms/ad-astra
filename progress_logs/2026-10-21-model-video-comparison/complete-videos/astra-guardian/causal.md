# astra: guardian complete-video reconstruction

15/15 chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.

No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.

[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)
## Causal hypotheses

Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.

### Chunk 00: effects e04, e05, e06, e07, e08, e09, e10, e11, e12, e13, e14, e15, e16, e17, e18, e19, e20, e21, e22, e23, e24, e25, e26, e27, e28, e29, e30

An already-started cinematic playback timeline advances through credits, landing, disembarkation and exploration shots. This is the strongest visible explanation for the sequence of cuts; it does not require reconstructing a separate player-volume trigger for each shot.

Support: observation_only; confidence: high. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Several separately initiated cinematic segments could be joined by the observed cuts.; The recording may include editorial joins that conceal original playback boundaries.

Evidence needed: A supplied binding from these exact opening shots to a media or cinematic resource, plus native start/completion timing. Playback may have been armed before its first visible frame.

[Unmodified source](../../candidates/astra-guardian-00-full-combined/answer.json)

### Chunk 00: effects e07, e08, e10

Within the depicted flight sequence, atmospheric entry is followed by a possible component release and jet-supported descent that culminates in landing.

Support: observation_only; confidence: medium. Cause event candidates: e06, e07, e08.

Features: none. Controller/resource candidates: none.

Alternatives: The jets and apparent separation may simply be animated cinematic beats without independently evaluated flight conditions.; The sampled mechanical transition may show a different configuration change than separation.

Evidence needed: Denser imagery of seconds 37–40 and a supplied cinematic shot or animation binding identifying the components and their authored transitions.

[Unmodified source](../../candidates/astra-guardian-00-full-combined/answer.json)

### Chunk 00: effects e12, e13, e14, e16

The depicted landing enables the explorers to exit the capsule and assemble beside it.

Support: observation_only; confidence: medium. Cause event candidates: e10.

Features: none. Controller/resource candidates: none.

Alternatives: Landing and disembarkation may be consecutive preauthored shots with no runtime landing-complete dependency.; The dark transition may omit a longer preparation sequence.

Evidence needed: An authored dependency or playback schedule connecting the landing segment to the disembarkation segment; the visual transition alone cannot identify a native completion trigger.

[Unmodified source](../../candidates/astra-guardian-00-full-combined/answer.json)

### Chunk 00: effects e19, e21, e22

The equipment check and wrist-display consultation may prepare the group to choose a route; the subsequent hand gesture may cue departure.

Support: unresolved; confidence: low. Cause event candidates: e17, e18, e19.

Features: none. Controller/resource candidates: none.

Alternatives: The gesture may acknowledge another explorer rather than specify direction.; Departure may be the next cinematic beat regardless of the wrist interaction.; An unseen prior instruction may already have determined the route.

Evidence needed: Readable display content, denser gesture-to-departure footage, or an explicit supplied cinematic script associating these actions. No dialogue is available to establish intent.

[Unmodified source](../../candidates/astra-guardian-00-full-combined/answer.json)

### Chunk 00: effects e23, e24, e26, e27, e28, e29, e30

The group follows a continuous narrative route from the plain onto progressively higher rocky terrain, eventually reaching a rise.

Support: observation_only; confidence: medium. Cause event candidates: e21, e22.

Features: none. Controller/resource candidates: none.

Alternatives: The montage may skip disconnected terrain sections or substantial travel time.; The final helmet close-up may precede a reveal without indicating arrival at an actual destination.; No evidence excludes an unseen route-setting prerequisite.

Evidence needed: A registered cinematic terrain layout or continuous route footage. Mission atlas volumes cannot establish crossings for this unregistered Mars scenery.

[Unmodified source](../../candidates/astra-guardian-00-full-combined/answer.json)

### Chunk 01: effects e08, e09, e10

The ascent culminates in an authored cinematic reveal: reaching the ridge is presented as allowing the explorers to see the enormous sphere.

Support: observation_only; confidence: medium. Cause event candidates: e01, e05, e07.

Features: none. Controller/resource candidates: none.

Alternatives: The sphere was already visible to the explorers, with the reveal delayed only for the audience.; All movement and camera changes are fixed cinematic playback with no position-dependent trigger.

Evidence needed: A supplied cinematic timeline or camera/actor track identifying the reveal cue and whether it depends on any spatial condition.

[Unmodified source](../../candidates/astra-guardian-01-full-combined/answer.json)

### Chunk 01: effects e11, e12, e13, e14

Completion of the ridge scene advances an authored presentation through the title card into the illustrated history sequence.

Support: observation_only; confidence: medium. Cause event candidates: e10.

Features: none. Controller/resource candidates: none.

Alternatives: The ridge scene, title and history are segments of one continuous media resource.; Separate resources are chained by a presentation controller.; An unseen input or earlier prerequisite controls a transition between resources.

Evidence needed: A resource binding and authored transition definition for the actual displayed cinematic, including completion and skip handling.

[Unmodified source](../../candidates/astra-guardian-01-full-combined/answer.json)

### Chunk 01: effects e14, e15, e16, e17, e18, e19, e20, e21, e22, e23, e24

A presentation timeline synchronizes subtitle changes with the planetary illustration, encroaching darkness and final fade.

Support: observation_only; confidence: high. Cause event candidates: e13.

Features: none. Controller/resource candidates: none.

Alternatives: The subtitles are embedded in the displayed media.; A separate subtitle system follows the cinematic clock.; Independently scheduled cues share a common earlier start condition.

Evidence needed: The displayed media's subtitle binding or timeline. The inspected sequence catalog did not yield matching roots for the searched distinctive subtitle phrases.

[Unmodified source](../../candidates/astra-guardian-01-full-combined/answer.json)

### Chunk 01: effects e25, e26, e29

The introductory presentation ends and the game waits for a subsequent scene or activity to become ready, exposing a busy indicator.

Support: unresolved; confidence: medium. Cause event candidates: e23, e24.

Features: none. Controller/resource candidates: none.

Alternatives: Loading began earlier while the cinematic was still playing.; The black period includes a fixed presentation delay before a separate loading phase.; The indicator represents another pending operation rather than world loading.

Evidence needed: A supplied transition definition distinguishing cinematic completion, loading start and destination readiness, plus continuation frames showing the next scene.

[Unmodified source](../../candidates/astra-guardian-01-full-combined/answer.json)

### Chunk 01: effects e27, e28

A queued item notification is displayed during the black-screen transition.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: An earlier inventory or account event queued the notice.; A grant is processed during activity initialization.; The notice is tied to a condition unrelated to this mission's cinematic progression.

Evidence needed: Supplied notification or inventory provenance identifying what generated the Happy Horn notice and when it was queued. Temporal proximity alone cannot identify a grant trigger.

[Unmodified source](../../candidates/astra-guardian-01-full-combined/answer.json)

### Chunk 02: effects e06, e07

Completion of a transition or resource-readiness prerequisite permits the highway introduction to become visible. The package contains highway-intro cinematic controllers 992bb471:6:1 and 992bb471:6:2 as candidates.

Support: static_supported; confidence: medium. Cause event candidates: e05.

Features: none. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: Playback was armed earlier and the black interval is part of its presentation.; A prior unseen progression condition starts playback independently of when the emblem disappears.; The visible introduction is bound to another resource not identified by the inspected definitions.

Evidence needed: A binding from the displayed cinematic resource to the candidate controller, together with activation/readiness and first-visible-frame timing.

[Unmodified source](../../candidates/astra-guardian-02-full-combined/answer.json)

### Chunk 02: effects e03, e04

An item-notification queue displays a Happy Horn notice during the transition.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: A grant or entitlement was processed before this interval.; Mission initialization produced the notice.; An unrelated queued notification happened to overlap loading.

Evidence needed: The notification's originating event and grant timestamp; the visible notice alone supplies neither.

[Unmodified source](../../candidates/astra-guardian-02-full-combined/answer.json)

### Chunk 02: effects e17, e18

An authored cinematic search beat directs the drone to inspect a skeleton in a vehicle and then move onward. G168 supplies a compatible intro-phase skeleton landmark.

Support: static_supported; confidence: medium. Cause event candidates: e15.

Features: G168. Controller/resource candidates: 992bb471:4:0, 992bb471:6:1.

Alternatives: The skeleton is cinematic scenery unrelated to the supplied placed object.; The blue light is a staged visual effect without a scan-result operation.; The shots depict separate scripted paths whose continuity is created by editing.

Evidence needed: A cinematic actor binding to object 992bb471:4:0/template 80cb8d67 and a timeline or operation identifying the illumination and any scan result.

[Unmodified source](../../candidates/astra-guardian-02-full-combined/answer.json)

### Chunk 02: effects e22, e23, e24

The restricted optical view and subsequent armed-figure reaction are edited as a possible observation-and-response sequence.

Support: observation_only; confidence: low. Cause event candidates: e20, e21.

Features: none. Controller/resource candidates: none.

Alternatives: The optical view belongs to the drone rather than an armed observer.; The figure movements are predetermined cinematic animation without detection logic.; The cut juxtaposes unrelated simultaneous actions.

Evidence needed: A viewpoint/actor binding and authored detection or reaction linkage. No gameplay alert, acquisition report or combat response is visible.

[Unmodified source](../../candidates/astra-guardian-02-full-combined/answer.json)

### Chunk 03: effects e09, e10, e13

Completion of the external resurrection presentation leads through a black transition into a distinct first-person awakening cinematic.

Support: static_supported; confidence: medium. Cause event candidates: e06, e07, e08.

Features: G086. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: Both views are sections of one higher-level presentation with independent loading.; The player-revival state was committed before the visible effect.; G086 is unrelated to the cinematic handoff and serves a separate runtime phase.

Evidence needed: Verified cinematic resource bindings, completion transitions, and the activation relationship for G086. The supplied cinematic names and layouts do not expose these.

[Unmodified source](../../candidates/astra-guardian-03-full-combined/answer.json)

### Chunk 03: effects e18, e19, e20

The introductory cinematic completes, playable highway state becomes active, and an early player report from G060 enables the first wall objective and associated guidance.

Support: static_supported; confidence: medium. Cause event candidates: e16, e17.

Features: G060, G057. Controller/resource candidates: 992bb471:29:42, 992bb471:32:3, 3c2f5ed5:5:3.

Alternatives: Objective and dialogue are started by phase activation independently of G060.; The sensor was already occupied or reported before visible movement, with HUD presentation delayed.; The subtitle and objective use separate producers.

Evidence needed: An authored producer edge connecting G060's trigger to the objective and sequence, plus registered position or timestamped sensor reports. Controller 3c2f5ed5:5:3 binds the matching subtitle resource, but its start condition is not supplied.

[Unmodified source](../../candidates/astra-guardian-03-full-combined/answer.json)

### Chunk 03: effects e25, e27

Progress through the highway wall-entry objective and into the interior advances the mission to the weapon-finding stage.

Support: static_supported; confidence: medium. Cause event candidates: e23, e24.

Features: G071, G069, G104, G056. Controller/resource candidates: 992bb471:29:30, 3c2f5ed5:29:46, 992bb471:32:11, 3c2f5ed5:5:9.

Alternatives: G071 completes the approach, while a separate interior report starts the weapon subtitle.; The subtitle is scheduled by an earlier phase transition and the objective appears after it.; An unseen prerequisite, rather than the visible doorway crossing, controls advancement.

Evidence needed: The objective transition graph and runtime reports for G071/G104. Registered geometry would separate the doorway crossing from later interior-volume entry.

[Unmodified source](../../candidates/astra-guardian-03-full-combined/answer.json)

### Chunk 04: effects e02, e04

Interior progression may report G104 through player_trigger 3c2f5ed5:29:46 and advance the weapon-finding stage. The displayed weapon-search subtitle matches sequence 3c2f5ed5:5:9; the name-matched objective is 992bb471:32:11.

Support: static_supported; confidence: medium. Cause event candidates: e01, e03.

Features: G104, G056. Controller/resource candidates: 3c2f5ed5:29:46, 3c2f5ed5:5:9, 992bb471:32:11.

Alternatives: An earlier unseen prerequisite armed a delayed subtitle and objective presentation.; The subtitle and objective have separate producers.

Evidence needed: A supplied runtime trace identifying the G104 sensor report, active objective transition, and sequence start, or an independently registered route with authored producer relationships.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e05, e06

Entrance progression may pass the unresolved-map G090 flashlight volume and G089 overhead-warning volume. G089 explicitly links to player_trigger 3c2f5ed5:29:47; the visible warning matches sequence 3c2f5ed5:5:10.

Support: static_supported; confidence: medium. Cause event candidates: e03, e08.

Features: G090, G089, G076. Controller/resource candidates: 3c2f5ed5:29:47, 3c2f5ed5:5:10.

Alternatives: Beam activation is automatic environmental behavior independent of the warning.; Either effect follows an already armed sequence rather than immediate volume entry.

Evidence needed: The flashlight producer and warning-sequence dispatch conditions, with sensor-report timestamps. G090 has no controller binding in its feature record.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e09

The possible figure behind the opening may belong to the event suggested by G019 and player_trigger fc0e45a3:29:122, named for a first Fallen wall climb.

Support: static_supported; confidence: low. Cause event candidates: e08.

Features: G019. Controller/resource candidates: fc0e45a3:29:122.

Alternatives: The actor was already present and is merely revealed by the camera.; The small form is not a reliably identifiable actor.; The named performance occurred outside the sampled views.

Evidence needed: Closer continuous imagery identifying the form and its movement, plus a supplied binding from the trigger to a specific actor or performance.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e11, e12, e13, e15

Entry to the chamber may activate the G016/G017 lighting-start and continuation triggers, followed by a Ghost performance and delayed restoration of illumination. The package supplies these player triggers, a Ghost performance controller, and a light holder; the visible subtitles describe attempting that operation.

Support: static_supported; confidence: medium. Cause event candidates: e10.

Features: G016, G017, G112, G113, G116. Controller/resource candidates: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:24:101, fc0e45a3:40:125, 3c2f5ed5:5:14, 3c2f5ed5:5:15, 3c2f5ed5:5:16.

Alternatives: The sequence was armed before visible chamber entry.; The operation follows an objective-state transition or timer without a new trigger report here.; Some apparent brightening results from camera direction or exposure.

Evidence needed: Explicit producer edges and runtime activation times for the start/continue triggers, Ghost performance, and lighting objects. A visible control interaction is absent.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e16, e17

The pursuit warning and reveal of distant silhouettes may be later stages of the lighting sequence. Both 3c2f5ed5:5:15 and :5:16 bind resource 80cb916f, which contains the old-system subtitle and a warning child with a 10.4-second authored delay. A separate warning sequence, 3c2f5ed5:5:17, binds 80cb9170.

Support: unresolved; confidence: low. Cause event candidates: e13, e15.

Features: G088. Controller/resource candidates: 3c2f5ed5:5:15, 3c2f5ed5:5:16, 3c2f5ed5:5:17.

Alternatives: The warning is dispatched independently after a timer, enemy condition, or player progression.; Existing actors become visible when illumination improves.; The actors enter the visible platforms through performances begun earlier.

Evidence needed: The selected sequence instance and child-dispatch timing, plus actor lifecycle records. The approximately 14-second separation between first sampled system subtitle and warning does not directly reproduce the authored 10.4-second child delay.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e18, e19

A report from G020 may permit Ghost to fly toward the gun. The exact source reference fc0e45a3:58:177 is used by occupancy_monitor fc0e45a3:28:123, rather than a player_trigger. The rifle guidance subtitle matches sequence 3c2f5ed5:5:18.

Support: static_supported; confidence: medium. Cause event candidates: e10, e15.

Features: G020, G056, G111. Controller/resource candidates: fc0e45a3:28:123, fc0e45a3:40:125, 3c2f5ed5:5:18.

Alternatives: The flight is a timed continuation of an earlier performance.; Occupancy was satisfied earlier and another condition releases the movement.; The guidance subtitle has a separate location or objective predicate.

Evidence needed: Occupancy membership and reporting semantics, the monitor's runtime report, and the dependency that releases the flight and rifle subtitle.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e20, e22

Acquiring the visible rifle plausibly satisfies the weapon objective and allows FIGHT THROUGH THE WALL. G111 weapon origin and G056 navigation point are closely situated, while G070 is a distinct weapon-objective trigger.

Support: static_supported; confidence: medium. Cause event candidates: e18, e19.

Features: G056, G070, G111. Controller/resource candidates: 992bb471:4:6, 992bb471:29:35, 992bb471:32:11, 3c2f5ed5:5:19.

Alternatives: G070 proximity completes an objective stage independently of inventory acquisition.; An interaction or inventory event is required in addition to proximity.; The next HUD objective is presented after a fixed delay.

Evidence needed: The weapon object's interaction/inventory event and the objective-completion predicate. The supplied object template 80cb828c is unresolved, and no input press is visible.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e24, e25

Movement away from the rifle nook through the first corridors may report one or more of G000/G002/G003, which bind player triggers named for successive Fallen spawning stages.

Support: static_supported; confidence: low. Cause event candidates: e20, e21.

Features: G000, G002, G003. Controller/resource candidates: fc0e45a3:29:108, fc0e45a3:29:109, fc0e45a3:29:110.

Alternatives: Actors activate on weapon acquisition and are encountered later.; Pre-existing actors move from concealed positions.; Only one of the candidate volumes is relevant; others govern unseen actors.

Evidence needed: Registered trigger occupancy, producer-to-squad relationships, and actor creation versus activation records. First visibility at 457 is insufficient.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e28

Approaching the painted-wall corner may trigger the close encounter through G004 or its overlapping nux counterpart G085.

Support: static_supported; confidence: medium. Cause event candidates: e27.

Features: G004, G085. Controller/resource candidates: fc0e45a3:29:111, 3c2f5ed5:29:58.

Alternatives: The hostile is already active and reaches the corner through ordinary movement.; The ordinary and nux controllers have different prerequisites despite overlapping geometry.

Evidence needed: The active controller scope and prerequisite state, plus an actor-to-controller association and crossing evidence.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e30, e31

Entering the cargo room may report G005 or overlapping G083 and enable its enemy encounter.

Support: static_supported; confidence: medium. Cause event candidates: e29.

Features: G005, G083. Controller/resource candidates: fc0e45a3:29:112, 3c2f5ed5:29:56.

Alternatives: The encounter activates before entry and actors are first revealed by the turn.; A preceding combat condition or timer enables the room.; The two overlapping controllers have distinct tutorial or mission-state roles.

Evidence needed: Trigger-report and encounter-activation records with active scope and squad identity; the visible labels alone cannot select a controller.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 04: effects e32, e33

The end of visible cargo-room combat and forward progression precede the encouragement subtitle. G092 halfway or G006 bridge progression are candidates, while the text matches sequence 3c2f5ed5:5:21.

Support: unresolved; confidence: low. Cause event candidates: e30, e31.

Features: G092, G006. Controller/resource candidates: fc0e45a3:29:113, 3c2f5ed5:5:21.

Alternatives: The subtitle is triggered by a kill count or encounter state.; A location condition initiates it while enemies remain elsewhere.; An earlier event schedules delayed playback.

Evidence needed: The sequence's actual producer and encounter membership/state. No visible gate change proves that clearing the room was necessary for onward travel.

[Unmodified source](../../candidates/astra-guardian-04-full-combined/answer.json)

### Chunk 05: effects e05

Approaching the chest enters the cache region G093 and requests the matching cache subtitle sequence.

Support: static_supported; confidence: medium. Cause event candidates: e02, e04.

Features: G093, G119. Controller/resource candidates: fc0e45a3:4:7, 3c2f5ed5:5:23.

Alternatives: An object-proximity condition requests the line independently of G093.; A prior route event arms playback before the chest is reached.

Evidence needed: The missing runtime linkage from cache volume or chest proximity to the sequence request. G093 itself has no listed controller.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e06, e07

The completed loot hold opens the chest and grants the displayed reward; the subsequent weapon change makes the acquired shotgun available for use.

Support: static_supported; confidence: high. Cause event candidates: e04.

Features: G119. Controller/resource candidates: fc0e45a3:4:7.

Alternatives: The reward is directly tied to the chest, while equipping is a separate player action.; The mission automatically equips the weapon after acquisition.

Evidence needed: Input or inventory-transition evidence would separate manual from automatic equip. The unresolved chest template 80cb82a8 prevents reconstructing exact interaction acceptance and reward logic.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e09

Entering the overlapping mine-region candidates G018, G084, or G094 requests the tripmine warning as the red beams become visible.

Support: static_supported; confidence: medium. Cause event candidates: e07, e08.

Features: G018, G084, G094. Controller/resource candidates: fc0e45a3:29:104, 3c2f5ed5:29:57, 3c2f5ed5:29:49, 3c2f5ed5:5:24.

Alternatives: Only one of the ordinary and nux controllers is active.; A larger proximity region requests the line before the narrower tripmine volume is entered.; The warning is delayed from an earlier armed request.

Evidence needed: Active phase/controller state and sequence-request provenance, with a registered trajectory. The sampled delay between beam visibility and subtitle display cannot identify the producer.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e10, e11, e12

Progress through corridor volumes G007/G008/G009 activates or releases nearby enemies, including a possible floor-grate ambush near G123/G124.

Support: static_supported; confidence: low. Cause event candidates: e08.

Features: G007, G008, G009, G123, G124. Controller/resource candidates: fc0e45a3:29:114, fc0e45a3:29:115, fc0e45a3:29:116, fc0e45a3:4:11, fc0e45a3:4:12.

Alternatives: Enemies were already present behind occlusion and merely enter view.; Earlier progression activated the actors, which then approach through the corridors.; The low Dreg is moving across an existing opening rather than emerging through an animated grate.

Evidence needed: Actor lifecycle and squad membership records, trigger reports, and continuous footage of the floor opening before 520. The grate template 80cb82ab is unresolved.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e12

Rifle fire or nearby combat detonates a corridor tripmine, producing the blast visible at 532.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: G130, G131. Controller/resource candidates: fc0e45a3:4:18, fc0e45a3:4:19.

Alternatives: The blast comes from a different explosive or enemy attack.; A mine is triggered by movement rather than a bullet.; Several overlapping effects obscure the source.

Evidence needed: Higher-rate footage showing the initiating impact or contact, an identified mine object, and its destruction state. The shared tripwire template 80cb826c is absent from the explicit definitions.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e18, e19, e20, e22

Entry into the larger chamber reaches the G001/G010 encounter region, enabling the Dreg and Vandal engagements that follow.

Support: static_supported; confidence: low. Cause event candidates: e17.

Features: G001, G010. Controller/resource candidates: fc0e45a3:29:107, fc0e45a3:29:106.

Alternatives: The actors were preplaced or activated before entry.; The elevated actor descends into view after an earlier trigger.; Doorway enemies are survivors or mobile reinforcements rather than a newly spawned group.

Evidence needed: Registered volume entry times, active encounter state, and actor creation/activation histories. Names and first visibility alone cannot determine spawning.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e24, e25

Approaching or crossing the chamber exit candidate G015 requests the onward-progress subtitle and permits continued traversal toward the transition passage.

Support: static_supported; confidence: medium. Cause event candidates: e23.

Features: G015. Controller/resource candidates: fc0e45a3:29:119, 3c2f5ed5:5:22.

Alternatives: The last visible defeat satisfies a combat prerequisite before the exit condition can report.; The route is continuously traversable, and only the dialogue is progression-triggered.; The subtitle was scheduled earlier and plays during departure.

Evidence needed: Exit-controller state and dialogue-request provenance, plus any door/collision state history. The open doorway at 575 and the lack of a visible opening event do not support asserting a final-kill door unlock.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 05: effects e26, e27, e28

Movement through the Breach transition region G095 and into the map-12 arrival/reveal cluster G072/G103 advances exterior presentation and requests the Cosmodrome subtitle.

Support: static_supported; confidence: medium. Cause event candidates: e24.

Features: G095, G058, G072, G103. Controller/resource candidates: 3c2f5ed5:29:50, 992bb471:29:38, 3c2f5ed5:29:51, 3c2f5ed5:5:27.

Alternatives: The region title uses a separate location system.; The reveal subtitle and objective trigger are independent despite overlapping footprints.; A native transition arms the subtitle before the exterior becomes visible.

Evidence needed: Native map-state transition timing, registered passage trajectory, and distinct request records for the HUD title, objective trigger, and subtitle sequence.

[Unmodified source](../../candidates/astra-guardian-05-full-combined/answer.json)

### Chunk 06: effects e03, e04

Leaving the Breach and reaching the exterior arrival cluster may advance the arrival objective and queue the Cosmodrome subtitle. G072 binds to 992bb471:29:38, while the overlapping G103 binds separately to 3c2f5ed5:29:51.

Support: static_supported; confidence: medium. Cause event candidates: e01.

Features: G095, G072, G103. Controller/resource candidates: 3c2f5ed5:29:50, 992bb471:29:38, 3c2f5ed5:29:51, 3c2f5ed5:5:27.

Alternatives: The subtitle may be queued by a prior objective completion and presented after a delay.; Location-title presentation may use a separate region system.

Evidence needed: Registered player positions, active phase and scope, and a verified execution link from the arrival or reveal controller to subtitle and objective presentation.

[Unmodified source](../../candidates/astra-guardian-06-full-combined/answer.json)

### Chunk 06: effects e06, e07, e08

An earlier entry into the exterior cue region may arm the arrival presentation. G029 and G030 bind to distinct cue and ketch player triggers, and the same exterior scope contains cinematic controller 9243dffb:6:22.

Support: static_supported; confidence: medium. Cause event candidates: e05.

Features: G029, G030. Controller/resource candidates: 9243dffb:29:23, 9243dffb:29:24, 9243dffb:6:22.

Alternatives: An objective transition or timed script could initiate playback independently of a new position crossing.; The blur and moving silhouettes may be separate effects rather than outputs of one controller.

Evidence needed: A runtime or decoded execution chain distinguishing cue arming, cinematic start, warning presentation, and individual environmental effects. The cinematic's placement map -1 must remain unresolved without such evidence.

[Unmodified source](../../candidates/astra-guardian-06-full-combined/answer.json)

### Chunk 06: effects e10, e11, e12, e13

Progress along the exterior lane may activate a dropship and early combat stage. G031/G038 supply two dropship trigger candidates, G032 supplies a first-drop candidate, and the package separately defines dropship and ground-drop squads.

Support: static_supported; confidence: medium. Cause event candidates: e09.

Features: G031, G032, G038. Controller/resource candidates: 9243dffb:29:29, 9243dffb:29:30, 9243dffb:29:25, 9243dffb:1:4, 9243dffb:1:14, 3c2f5ed5:5:29.

Alternatives: The craft pass may be timed from the earlier arrival event.; The ground enemies may already be active before the objective banner or before entering view.; The observed craft may correspond to another dropship squad or path.

Evidence needed: Craft and combatant identities, deployment frames, registered crossings, and execution links among dropship triggers, command paths, ground squads, and objective activation.

[Unmodified source](../../candidates/astra-guardian-06-full-combined/answer.json)

### Chunk 06: effects e16

Breaking exposure by retreating behind the truck and wall plausibly allows the depleted upper status bar to recover.

Support: observation_only; confidence: medium. Cause event candidates: e15.

Features: none. Controller/resource candidates: none.

Alternatives: Recovery could depend solely on elapsed time since the last damage rather than cover itself.; Incoming fire may cease for enemy-behavior reasons.

Evidence needed: Damage timestamps and status-bar state at finer temporal resolution; geometry alone cannot establish the recovery rule.

[Unmodified source](../../candidates/astra-guardian-06-full-combined/answer.json)

### Chunk 06: effects e23, e25, e26

Approaching the late-yard entrance may activate the exit-Shank encounter represented by G036 and squad 9243dffb:1:18.

Support: static_supported; confidence: low. Cause event candidates: e19, e20.

Features: G036. Controller/resource candidates: 9243dffb:29:31, 9243dffb:1:18.

Alternatives: The Shanks could have been active earlier but occluded.; They could belong to another group or share the area with unrelated combatants.

Evidence needed: A verified G036 crossing, an activation edge to the exit-Shank squad, and actor-to-squad identities for the visible hovering enemies.

[Unmodified source](../../candidates/astra-guardian-06-full-combined/answer.json)

### Chunk 07: effects e04, e08

Experience accumulated during the entrance combat crosses a level threshold, producing Level 2 and a subsequent upgrade notification.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02, e03.

Features: none. Controller/resource candidates: none.

Alternatives: Earlier accumulated experience is an essential unseen prerequisite; the last visible hit need not supply the entire threshold.; Upgrade presentation may be delayed independently of mission progression.

Evidence needed: An experience ledger, threshold data, and UI notification timing would distinguish the exact award and presentation sequence.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e06, e07

Progress into the hangar approach, potentially reported by G100/pt_hangar1, advances the ship-search stage and schedules the jumpship-detection subtitle.

Support: static_supported; confidence: low. Cause event candidates: e03, e05.

Features: G100. Controller/resource candidates: 3c2f5ed5:29:53, 3c2f5ed5:5:30, 992bb471:32:20.

Alternatives: Completion of preceding combat or an earlier objective may arm the transition before this movement.; A bubble report, timer, or delayed notification could produce the visible sequence without a new G100 entry.; The level-up notice and mission progression may be independent.

Evidence needed: Registered movement through G100 plus mission-state, trigger-report, and sequence-start timing. The text match identifies sequence resource 80cb917d but supplies no verified producer edge.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e10

Travel into the Dock 13 region causes the location banner; the authored hangar bubble reference and its player trigger are candidate native boundary machinery.

Support: static_supported; confidence: medium. Cause event candidates: e09.

Features: none. Controller/resource candidates: 992bb471:29:40, 992bb471:55:85.

Alternatives: The HUD banner may be delayed after a boundary report.; The location-label boundary may differ from the native map or objective boundary.

Evidence needed: The location-banner producer and a timestamped bubble transition report. Trigger 992bb471:29:40 references bubble resource 992bb471:55:85 rather than a supplied geometric volume.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e11, e12, e13, e14

The approach-room enemies may be members of the authored hangar initial or gating squads, with their encounter state potentially permitting onward progression.

Support: static_supported; confidence: low. Cause event candidates: e09.

Features: G135. Controller/resource candidates: 062dd95d:1:5, 062dd95d:1:6, 062dd95d:1:7, 062dd95d:4:0.

Alternatives: These enemies could already have been active before entering view.; The doorway and shutter may remain passable regardless of these kills.; The named gating object may be elsewhere or control a different phase.

Evidence needed: Actor-to-squad identities and the gating object's animation, collision, and state history. The observed passage contains no demonstrated unlock transition.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e16, e18

Approach to the ship chamber satisfies a location or objective condition, potentially involving G101/pt_hangar2 or G065/the m04a player trigger, causing ship-recognition dialogue and the clear-enemies objective.

Support: static_supported; confidence: medium. Cause event candidates: e14, e15.

Features: G101, G065, G046. Controller/resource candidates: 3c2f5ed5:29:54, 992bb471:29:41, 062dd95d:29:17, 3c2f5ed5:5:31, 992bb471:32:23, 992bb471:32:26.

Alternatives: Completion of the preceding encounter may arm the objective before the player sees the ship.; A previously entered volume may report later or wait for another prerequisite.; Combat engagement could contribute, but the first shot is not established as the trigger.

Evidence needed: Registered camera/player poses and separate timestamps for volume reports, objective state changes, and sequence dispatch. Resource 80cb917e matches the displayed line, but the supplied definitions do not connect it to a particular trigger.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e17, e19, e21, e22, e23, e24, e25

One or more authored ship-area squads are already active or become enabled as the player enters and moves through the chamber; G045, G046, and G047 are candidate spatial controls for stages of that encounter.

Support: static_supported; confidence: low. Cause event candidates: e14, e15, e20.

Features: G045, G046, G047. Controller/resource candidates: 062dd95d:29:16, 062dd95d:29:17, 062dd95d:29:18, 062dd95d:1:8, 062dd95d:1:9, 062dd95d:1:10, 062dd95d:1:11, 062dd95d:1:12.

Alternatives: All encountered actors may belong to a preactivated group moving through cover.; Later appearances may be existing actors reacquired after camera turns.; Timed, kill-count, or objective-state conditions could activate groups independently of these volumes.

Evidence needed: Persistent actor IDs, squad membership, spawn/enable times, and native trigger outputs. Similar names do not establish trigger-to-squad links or distinct waves.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e29, e30, e31

Satisfying the ship encounter's completion condition allows Ghost's departure-preparation line and a delayed transition into the outro cinematic.

Support: static_supported; confidence: medium. Cause event candidates: e24, e25, e26, e27, e28.

Features: G062, G139. Controller/resource candidates: 992bb471:32:26, 3c2f5ed5:5:32, 992bb471:6:29, 062dd95d:4:13, 062dd95d:33:14.

Alternatives: A kill condition may already be satisfied, with proximity or occupancy near the ship as an additional prerequisite.; A timer or scheduled sequence may explain the delay after the last visible Dreg defeat.; A specific enemy or subset of squads may be required rather than every actor.; Native cinematic execution may be armed before the visible fade or loading screen.

Evidence needed: The objective completion predicate, enemy membership ledger, G062 occupancy, any G139 device/filter events, and cinematic request/start/visible-playback times. No manual interaction is visible, and the last visible kill alone is insufficient.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 07: effects e31, e32, e33, e34, e35, e36, e37

The authored phase04 outro cinematic runs a staged sequence of Guardian movement, camera cuts, Ghost inspection, and dialogue after loading.

Support: static_supported; confidence: medium. Cause event candidates: e30.

Features: G137, G138. Controller/resource candidates: 992bb471:6:29.

Alternatives: The cinematic could have been requested or started internally before loading completed.; The supplied cinematic definition names the candidate but does not expose a verified shot or subtitle playback binding.

Evidence needed: A binding from config 80cb8704 to the cinematic resource and its event timeline, plus request and playback acknowledgments. The visible sequence itself is directly established by frames.

[Unmodified source](../../candidates/astra-guardian-07-full-combined/answer.json)

### Chunk 08: effects e01, e03, e13, e19, e24, e25

A previously satisfied mission prerequisite initiates an authored outro presentation. Cinematic controller 992bb471:6:29 is a static candidate for this sequence, with object 80cb8701, placed tag 80cb8702, config 80cb8704, phase 439d9d22, scope 439d9d22/13/1 and unresolved placement map -1.

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: G137, G138. Controller/resource candidates: 992bb471:6:29.

Alternatives: The cinematic may have been armed before the preceding loading period and started presentation only when resources became ready.; A prior encounter-completion condition, ship proximity condition or combined prerequisite could have initiated the transition; none is visible here.

Evidence needed: A supplied activation edge or timestamped controller-state record linking the hangar prerequisite to this cinematic, plus a playback-resource binding. The name and class alone cannot establish the initiating event.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 08: effects e10, e12, e13

Ghost's hull inspection and disappearance are presented as preparing the ship for power-up, engine ignition and lift.

Support: observation_only; confidence: medium. Cause event candidates: e04, e05, e07, e08.

Features: G137, G138. Controller/resource candidates: 992bb471:6:29.

Alternatives: All beats may be scheduled on one cinematic timeline without a separate scan-completed or repaired state.; A hidden readiness condition may have been satisfied before the visible inspection.

Evidence needed: Cinematic event tracks or explicit dependencies between Ghost actions, ship power state and engine animation; visual ordering alone cannot establish separate runtime gates.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 08: effects e17, e20

Alien appearances are staged as an interruption during the outro after the ship becomes airborne.

Support: unresolved; confidence: medium. Cause event candidates: e13, e16.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: The figures may already exist off-camera and move into view on a fixed timeline.; A cinematic event could enable actors shortly before the cut.; Gameplay actors might be reused, but the supplied gameplay squad names do not prove that association.

Evidence needed: Cinematic actor bindings and activation or visibility tracks. A direct mapping would be required before assigning these figures to any 062dd95d squad controller.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 08: effects e18, e19, e23

The presented transmat action moves the Guardian aboard, allowing the narrative escape while aliens remain in the hangar.

Support: observation_only; confidence: medium. Cause event candidates: e15, e17.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: Transport and departure may occur at fixed cinematic offsets regardless of alien visibility or proximity.; The visible body effect may be a cinematic substitution while the actual player entity is transferred at another time.

Evidence needed: Transport and departure event tracks, player-entity relocation records, and any conditional dependency on the aliens. An onboard pose would establish the visual destination but not the runtime trigger.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 08: effects e28, e29

Completion of the outro presentation releases the activity into advancement and rewards interfaces.

Support: observation_only; confidence: medium. Cause event candidates: e25, e26, e27.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: Mission completion and rewards may have been committed before the cinematic, with interface display deferred.; The transition may depend on both cinematic completion and asynchronous readiness.

Evidence needed: Mission-completion flag timing, cinematic-finished notification and results-interface entry condition. The rewards screen establishes a results state, not the earlier completion predicate.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 08: effects e32

Activation of Continue, suggested by the progressively filled circular indicator, dismisses the rewards screen and starts loading.

Support: observation_only; confidence: medium. Cause event candidates: e31.

Features: none. Controller/resource candidates: none.

Alternatives: The ring could represent an automatic countdown or transition progress rather than a held input.; A separate input may have been accepted between samples.

Evidence needed: Input telemetry or a supplied definition of the Continue control's ring semantics, with the timestamp at which dismissal is accepted.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 08: effects e33

The ship reward presented in Activity Rewards is subsequently announced by a notification during loading.

Support: observation_only; confidence: high. Cause event candidates: e29, e30, e31.

Features: none. Controller/resource candidates: none.

Alternatives: The ship was awarded earlier and its notification was queued.; The award was finalized during or after Continue processing.

Evidence needed: Inventory-award and notification-queue timestamps. Matching displayed item names do not identify the commit time.

[Unmodified source](../../candidates/astra-guardian-08-full-combined/answer.json)

### Chunk 09: effects e03

A ship reward presentation queued during activity completion is displayed after leaving the rewards screen.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02.

Features: none. Controller/resource candidates: none.

Alternatives: The inventory award occurred earlier and only its notification was delayed.; Leaving the screen caused a new notification without changing inventory at that moment.

Evidence needed: Inventory-award timing and the notification queue's enqueue and presentation conditions.

[Unmodified source](../../candidates/astra-guardian-09-full-combined/answer.json)

### Chunk 09: effects e05

A post-results progression state and readiness of the next cinematic allow mountain-flight playback to become visible.

Support: unresolved; confidence: medium. Cause event candidates: e02, e04.

Features: none. Controller/resource candidates: none.

Alternatives: Playback was armed before the loading interval ended.; A destination activity owns the cinematic independently of the mission results screen.

Evidence needed: The activity handoff, cinematic resource binding and separate activation versus first-visible-frame timestamps.

[Unmodified source](../../candidates/astra-guardian-09-full-combined/answer.json)

### Chunk 09: effects e15

Completion of the wide City-reveal cinematic, followed by loading readiness, starts a separate Tower-approach presentation.

Support: unresolved; confidence: medium. Cause event candidates: e12, e13, e14.

Features: none. Controller/resource candidates: none.

Alternatives: Both sections belong to one larger sequence with an internal loading boundary.; The first cinematic completes in one activity and the second begins under destination ownership.

Evidence needed: Resource identities and ownership on both sides of the 948–954 loading interval.

[Unmodified source](../../candidates/astra-guardian-09-full-combined/answer.json)

### Chunk 09: effects e19, e20

A cinematic transport cue coordinated with the hovering ship places or reveals the Guardian on the terrace, followed by a rise-to-standing animation.

Support: observation_only; confidence: high. Cause event candidates: e18.

Features: none. Controller/resource candidates: none.

Alternatives: The Guardian was already positioned but hidden, and the cue only changes visibility.; A cut or unsampled animation bridges the light effect and the crouched pose without a gameplay relocation.

Evidence needed: The cinematic actor track and the transport, visibility and runtime player-placement operations.

[Unmodified source](../../candidates/astra-guardian-09-full-combined/answer.json)

### Chunk 09: effects e21, e23, e26

An authored cinematic timeline schedules the introductory subtitles while the camera approaches and circles the Guardian.

Support: observation_only; confidence: medium. Cause event candidates: e17, e20.

Features: none. Controller/resource candidates: none.

Alternatives: Animation milestones or camera-track callbacks schedule the subtitles.; A separate dialogue sequence began before the first displayed line.

Evidence needed: A verified binding from the visible cinematic to subtitle events, including authored delays or callback conditions.

[Unmodified source](../../candidates/astra-guardian-09-full-combined/answer.json)

### Chunk 09: effects e28, e29

The Tower-introduction presentation reaches its ending and transitions toward the next scene.

Support: observation_only; confidence: medium. Cause event candidates: e27.

Features: none. Controller/resource candidates: none.

Alternatives: An unobserved skip input ends playback.; The fade belongs to an internal sequence transition rather than final completion.

Evidence needed: A completion or skip indication, the next visible scene, and the destination activation binding.

[Unmodified source](../../candidates/astra-guardian-09-full-combined/answer.json)

### Chunk 10: effects e05, e06

Completion of the Tower-arrival cinematic initiates a transition into the playable destination.

Support: unresolved; confidence: medium. Cause event candidates: e01, e02, e03, e04.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: A user skip initiates the fade.; A separate transfer state or timer ends the shot.; The supplied mission-outro controller governs an earlier cinematic rather than this Tower sequence.

Evidence needed: A verified resource binding and activation/completion edge for cinematic controller 992bb471:6:29, plus an input or transition record distinguishing completion from skipping. The supplied controller name alone does not bind it to this shot.

[Unmodified source](../../candidates/astra-guardian-10-full-combined/answer.json)

### Chunk 10: effects e07, e08, e09

A previously satisfied progression prerequisite or destination-initialization step exposes the next quest instruction while the world is still hidden.

Support: unresolved; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: The quest changed earlier and its notification was queued.; Cinematic completion advances the quest.; Activity entry or another hidden state advances the quest during loading.

Evidence needed: Quest-state transition data and its prerequisite binding. The notice is visible before rendered arrival, so visible walking at 1095–1109 cannot be its cause; hidden initialization or an earlier prerequisite remains possible.

[Unmodified source](../../candidates/astra-guardian-10-full-combined/answer.json)

### Chunk 10: effects e10

The quest notification finishes its display duration and clears while loading continues.

Support: observation_only; confidence: medium. Cause event candidates: e07, e08, e09.

Features: none. Controller/resource candidates: none.

Alternatives: A hidden input dismisses the notice.; A UI state transition removes it.

Evidence needed: Notification lifetime rules or an input trace. There is no visible interaction or completion event supporting quest completion at dismissal.

[Unmodified source](../../candidates/astra-guardian-10-full-combined/answer.json)

### Chunk 10: effects e11, e12, e13

Destination loading reaches a display-ready state, followed by the Guardian's arrival presentation and the Tower Plaza location overlay.

Support: observation_only; confidence: medium. Cause event candidates: e06, e10.

Features: none. Controller/resource candidates: none.

Alternatives: The actor and destination were initialized earlier behind black.; The foreground effect is a separate visual transition rather than the exact spawn event.

Evidence needed: Destination readiness, actor creation, control-enable and location-title dispatch records. First rendered visibility supplies only an upper bound on prior hidden initialization.

[Unmodified source](../../candidates/astra-guardian-10-full-combined/answer.json)

### Chunk 10: effects e18, e19, e20, e21, e22

The player turns the view back toward the central structure and walks inward, plausibly pursuing the instruction to speak to Zavala.

Support: observation_only; confidence: medium. Cause event candidates: e09, e17.

Features: none. Controller/resource candidates: none.

Alternatives: The player is exploring independently of the quest.; Visible colored markers refer to actors or another destination.; The central passage may lead elsewhere before the requested destination.

Evidence needed: A verified navigation-marker target, Tower route geometry, or subsequent passage entry and named destination interaction. The footage establishes the route but not player intent or a quest trigger.

[Unmodified source](../../candidates/astra-guardian-10-full-combined/answer.json)

### Chunk 11: effects e14

Approaching Zavala and orienting toward him makes his Approach prompt eligible to display.

Support: observation_only; confidence: medium. Cause event candidates: e13, e14.

Features: none. Controller/resource candidates: none.

Alternatives: Eligibility may depend on targeting direction as well as proximity.; The NPC nameplate and interaction prompt may use different distance or visibility conditions.

Evidence needed: Tower interaction definitions or timestamped target, range and eligibility state; visual approach alone cannot establish a radius.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 11: effects e15, e16

An interaction input while Zavala's Approach prompt is available opens his vendor quest interface.

Support: observation_only; confidence: high. Cause event candidates: e14.

Features: none. Controller/resource candidates: none.

Alternatives: An automatic proximity-driven opening is not logically excluded by still frames.; Interface preparation could begin before the black transition.

Evidence needed: Input telemetry and vendor-interface activation timestamps, plus the Tower interaction controller definition.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 11: effects e18

Activating Continue on the Speak to Zavala panel advances the visible A Titan Rises flow to the cache offer.

Support: observation_only; confidence: high. Cause event candidates: e16, e17.

Features: none. Controller/resource candidates: none.

Alternatives: Opening Zavala's interface may already satisfy the speak requirement, with Continue only advancing presentation.; A prior prerequisite may have armed the cache step before this panel appears.

Evidence needed: Quest-state timestamps separating vendor-open, Continue selection, completion of the speak step and activation of the cache step.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 11: effects e20, e21, e26

Acquiring Titan's Field Issue grants Scoutmail and the displayed +50 currency reward, then enables the armor-equip tutorial and objective.

Support: observation_only; confidence: high. Cause event candidates: e18, e19.

Features: none. Controller/resource candidates: none.

Alternatives: Reward, tutorial and objective notices may be queued and appear after their state changes.; Tutorial activation may listen for inventory acquisition rather than the cache interaction itself.

Evidence needed: The cache reward definition, inventory grant event and tutorial or quest predicates with execution timestamps.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 11: effects e23

Completing the introductory Zavala or cache flow enables Legend of the Titan, whose Early Days step appears during later vendor prompts.

Support: unresolved; confidence: medium. Cause event candidates: e17, e20.

Features: none. Controller/resource candidates: none.

Alternatives: The quest may have been granted earlier and its notification delayed.; Vendor initialization or another unseen progression prerequisite may grant it independently.; Its temporal overlap with Variations on a Theme does not establish a dependency on that offer.

Evidence needed: Legend of the Titan acquisition rules and a timestamped quest-state history.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 11: effects e24, e30, e31

The player accepts Variations on a Theme during the vendor flow; its offer retracts and its active-step notification appears later in the character menu.

Support: observation_only; confidence: medium. Cause event candidates: e21, e22.

Features: none. Controller/resource candidates: none.

Alternatives: The quest could be automatically granted or already owned, with delayed notification.; Panel retraction alone could represent decline or dismissal; the later step notice is the stronger evidence of active quest state.

Evidence needed: The Accept or Decline input and the quest acquisition transaction; notification timing alone cannot identify the transaction time.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 11: effects e26

A choice or dismissal clears the Vanguard Elite offer and exposes Zavala's inventory.

Support: unresolved; confidence: low. Cause event candidates: e25.

Features: none. Controller/resource candidates: none.

Alternatives: Accept Quest was selected.; Decline Quest was selected.; The offer was dismissed through another menu action.

Evidence needed: Unobscured selection feedback, input telemetry or a subsequent quest-log entry for Vanguard Elite.

[Unmodified source](../../candidates/astra-guardian-11-full-combined/answer.json)

### Chunk 12: effects e06, e10

Equipping the Scoutmail received from Zavala satisfies A Titan Rises step 4 and enables the Banshee-44 requisition step.

Support: observation_only; confidence: high. Cause event candidates: e03, e05.

Features: none. Controller/resource candidates: none.

Alternatives: The quest state changes at the equip transaction while its notification waits in a presentation queue.; A later inventory or quest-state refresh reports an already completed equip condition.

Evidence needed: Timestamped equipment transactions and quest-state transitions, including notification enqueue and display times.

[Unmodified source](../../candidates/astra-guardian-12-full-combined/answer.json)

### Chunk 12: effects e05, e08, e11

Earlier Zavala quest acceptance produces the later strike and Vanguard Elite notifications and their presence on the Progress page.

Support: observation_only; confidence: medium. Cause event candidates: e01, e02, e03.

Features: none. Controller/resource candidates: none.

Alternatives: One or more quests were granted automatically by prior progression.; An acceptance occurred before 1190 and the visible offer or notice reflects delayed presentation.

Evidence needed: Quest acquisition records or input evidence covering the Zavala offers and the preceding interval.

[Unmodified source](../../candidates/astra-guardian-12-full-combined/answer.json)

### Chunk 12: effects e17, e18

Interaction with Banshee-44 while the requisition step is active opens the weapon-reward selection.

Support: observation_only; confidence: high. Cause event candidates: e10, e16.

Features: none. Controller/resource candidates: none.

Alternatives: Proximity makes the interaction available, but a separate input initiates it.; The quest reward was already armed before the displayed objective appeared.

Evidence needed: Interaction input timestamps, the vendor eligibility predicate and native quest activation time.

[Unmodified source](../../candidates/astra-guardian-12-full-combined/answer.json)

### Chunk 12: effects e21, e22

Acquiring the highlighted Psi Umbra I completes the requisition condition and enables Equip Weapon.

Support: observation_only; confidence: high. Cause event candidates: e18, e20.

Features: none. Controller/resource candidates: none.

Alternatives: The transaction completes between 1267 and 1268, with objective display delayed until after vendor dismissal.; Inventory possession is evaluated on a later refresh rather than directly on acquisition.

Evidence needed: Reward transaction and inventory-condition evaluation records.

[Unmodified source](../../candidates/astra-guardian-12-full-combined/answer.json)

### Chunk 12: effects e24, e25

Equipping Psi Umbra I satisfies Equip Weapon and enables Retrieve Your Ship.

Support: observation_only; confidence: high. Cause event candidates: e21, e23.

Features: none. Controller/resource candidates: none.

Alternatives: The condition requires the particular reward item.; The condition accepts a broader class of valid primary-weapon equip changes; this single example cannot distinguish it.

Evidence needed: The authored equip-step predicate and item identity associated with the successful equipment transaction.

[Unmodified source](../../candidates/astra-guardian-12-full-combined/answer.json)

### Chunk 12: effects e29

Traversal into the Tower Hangar region causes its location title to appear during the entrance descent.

Support: unresolved; confidence: medium. Cause event candidates: e27, e28.

Features: none. Controller/resource candidates: none.

Alternatives: A boundary was crossed earlier in the passage and title presentation was delayed.; A region-state or streaming transition controls the title rather than a sensor at the visible stairs.

Evidence needed: Tower region definitions, registered player transforms and timestamped region/title events.

[Unmodified source](../../candidates/astra-guardian-12-full-combined/answer.json)

### Chunk 13: effects e02, e14

Traversal into or through Tower region boundaries causes the Hangar and Plaza title presentations.

Support: observation_only; confidence: medium. Cause event candidates: e01, e13.

Features: none. Controller/resource candidates: none.

Alternatives: Titles may be delayed relative to an earlier boundary crossing.; A streaming or region-state change may drive the title independently of a simple local volume entry.

Evidence needed: Tower region definitions and runtime region/sensor reports aligned with the video; no supplied mission volume establishes these boundaries.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 13: effects e05, e06

An interaction with Amanda opens the vendor interface, which displays an already eligible ship-retrieval completion and reward.

Support: observation_only; confidence: high. Cause event candidates: e03, e04.

Features: none. Controller/resource candidates: none.

Alternatives: Arrival may complete a proximity requirement before the interaction.; The prerequisite could have completed earlier, with the vendor only presenting its result.; The interaction itself could be the completion condition.

Evidence needed: Quest state immediately before arrival and before interaction, plus vendor input and completion-event timing.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 13: effects e08, e10, e25

Acquiring Amanda's highlighted ship reward grants the Arcadia Class Jumpship and advances the displayed progression to Talk to Zavala.

Support: observation_only; confidence: high. Cause event candidates: e06, e07.

Features: none. Controller/resource candidates: none.

Alternatives: Reward acquisition and quest advancement may be separate operations completed in the same interval.; A previously armed quest update may be presented when the reward panel closes.

Evidence needed: The reward transaction and quest-step event sequence, including state before and after acquisition; the current frames establish the visible result but not internal transaction boundaries.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 13: effects e18, e19

The player interacts with Zavala after reaching him while Talk to Zavala is active.

Support: observation_only; confidence: high. Cause event candidates: e10, e17.

Features: none. Controller/resource candidates: none.

Alternatives: Entering interaction range may satisfy an arrival predicate before the vendor opens.; The Approach prompt seen near Ikora may refer to a different nearby vendor; only the later portrait resolves the opened vendor.

Evidence needed: Input targeting and vendor-open events, together with the Talk to Zavala step's completion predicate.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 13: effects e20, e21

Selecting Continue on Zavala's quest panel acknowledges the conversation step and exposes Restoration as step 2.

Support: observation_only; confidence: high. Cause event candidates: e19.

Features: none. Controller/resource candidates: none.

Alternatives: The step could complete when the panel opens, with Continue only revealing the next state.; The native transition may be armed earlier and its notification deferred until the interface changes.

Evidence needed: Quest-state snapshots at vendor opening, before Continue and after Continue, with input and notification timing.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 13: effects e22, e23

Progression associated with Zavala's acknowledged quest step supplies enough experience to reach level 3.

Support: unresolved; confidence: medium. Cause event candidates: e20.

Features: none. Controller/resource candidates: none.

Alternatives: Experience may have been granted on opening Zavala's panel, with the level-up banner delayed until the world returns.; An earlier reward or another queued progression event may have supplied the threshold-crossing experience.

Evidence needed: Experience totals and grant sources before and throughout the Zavala interaction; the visible banner alone does not identify the grant.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 13: effects e24

The new level makes an ability upgrade available, prompting inspection of the Striker subclass and Lift.

Support: unresolved; confidence: medium. Cause event candidates: e22, e23.

Features: none. Controller/resource candidates: none.

Alternatives: The ability may already have been available before level 3.; The player may merely inspect the subclass without selecting or changing anything.

Evidence needed: Subclass progression and selected-node state before and after this menu visit; no later Lift use is shown.

[Unmodified source](../../candidates/astra-guardian-13-full-combined/answer.json)

### Chunk 14: effects e07, e08

Selecting the displayed Preview action for Arcadia Class Jumpship opens its inspection viewer; subsequent asset availability permits the model to appear.

Support: observation_only; confidence: high. Cause event candidates: e06.

Features: none. Controller/resource candidates: none.

Alternatives: The model delay could reflect presentation scheduling rather than asset loading alone.

Evidence needed: Input timing and viewer asset-ready or presentation-state records would separate selection, loading completion and model display.

[Unmodified source](../../candidates/astra-guardian-14-full-combined/answer.json)

### Chunk 14: effects e09

The inspection viewer's Hide Menu action suppresses the title and description while preserving the ship model.

Support: observation_only; confidence: high. Cause event candidates: e08.

Features: none. Controller/resource candidates: none.

Alternatives: An automatic interface-hide behavior could produce the same visual transition.

Evidence needed: A recorded Hide Menu input or the viewer's automatic-hide rules.

[Unmodified source](../../candidates/astra-guardian-14-full-combined/answer.json)

### Chunk 14: effects e10, e11

Dismissal of the inspection viewer and then the character interface returns presentation to the already occupied Tower chamber.

Support: observation_only; confidence: high. Cause event candidates: e09.

Features: none. Controller/resource candidates: none.

Alternatives: A single dismissal command could unwind both interfaces through an intermediate character-screen frame.

Evidence needed: Input records or more frequent frames showing the interface stack transitions.

[Unmodified source](../../candidates/astra-guardian-14-full-combined/answer.json)

### Chunk 14: effects e14, e15

Holding Go to Orbit in navigation mode reaches its confirmation threshold and initiates a departure transition.

Support: observation_only; confidence: medium. Cause event candidates: e12, e13.

Features: none. Controller/resource candidates: none.

Alternatives: The ring could reflect a different button-feedback state, followed by an unrelated transition.; The black frame could be a recording interruption rather than game loading.

Evidence needed: Input duration, the completed hold state, and post-1413 frames showing orbit or another destination. Native departure initiation may precede visible blackout.

[Unmodified source](../../candidates/astra-guardian-14-full-combined/answer.json)

### Chunk 14: effects e15

The mission's authored outro cinematic causes the final black frame.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: The visible Go to Orbit control is a more immediate candidate.; A generic interface or recording transition could account for the blackout.

Evidence needed: An execution trace binding cinematic family 6, key 992bb471, index 29 to this transition. The supplied definition alone provides no such binding.

[Unmodified source](../../candidates/astra-guardian-14-full-combined/answer.json)

