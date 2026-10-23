# A Guardian Rises: movement narrative

Model hypotheses, not a verified player path. Times refer to the source video. Each section retains its context overlap; repeated segments are intentional. Feature IDs refer to the supplied partial atlas. Exact player coordinates are unresolved. Review warnings and the findings before using these candidates as trigger evidence.

[Findings](findings.md) · [Event timeline](guardian-timeline.md)

## Section 00: core 00:00–01:40

[Original spatial output](chunks/guardian/00/route.json) · [Original observations](chunks/guardian/00/observations.json)

Spatial localization skipped: Opening pre-rendered cinematic/menus before playable revival

Observed endpoint: No player character visible; cutscene depiction of three astronauts climbing a steep rocky desert hillside.

## Section 01: core 01:40–03:20

[Original spatial output](chunks/guardian/01/route.json) · [Original observations](chunks/guardian/01/observations.json)

Spatial localization skipped: Opening pre-rendered cinematic/menus before playable revival

Observed endpoint: Black loading screen with animated geometric wireframe glyph rotating in the bottom-right corner; no player avatar or gameplay perspective visible

## Section 02: core 03:20–05:00

[Original spatial output](chunks/guardian/02/route.json) · [Original observations](chunks/guardian/02/observations.json)

Spatial localization skipped: Opening pre-rendered cinematic/menus before playable revival

Observed endpoint: Ground-level view facing a rusted vehicle field before a massive industrial facility wall, with a small robotic drone hovering in extreme close-up.

## Section 03: core 05:00–06:40

[Original spatial output](chunks/guardian/03/route.json) · [Original observations](chunks/guardian/03/observations.json)

**06:14–06:25:** Player sprints forward along a snow-dusted dirt path weaving between rusted automobile wreckage across an open highway graveyard toward the base of the massive concrete wall.

Proposed region: Cosmodrome highway car graveyard outside the Wall (Phase 00 Highway); map 14; model confidence: high.

Candidate atlas associations (unverified):

- G087 (cross): tv_toward_wall volume located directly along the forward approach path toward the wall base (X: 322.8-356.4, Y: -835.3 to -809.7, Z: 0.87-21.87)
- G071 (cross): cosmo_m0_phase00_highway.obj_m0_phase00_m1._trigger_volume governing the 'ENTER THE WALL' objective progression (X: 315.3-375.8, Y: -821.7 to -789.5, Z: 4.78-18.78)
- G057 (approach): cosmo_m0_phase00_highway.obj_m0_phase00_m1._nav_point waypoint placed at the wall entrance approach [375.725, -796.574, 13.351]
- G086 (near): tv_player_rez volume situated near the revival clearing where the player initiates movement (X: 370.8-388.6, Y: -982.4 to -937.1, Z: 6.65-24.51)

Model uncertainty: Authored volumes provide regional bounds rather than walkable foot surfaces; player XYZ is left unresolved to preserve tracking uncertainty.

**06:25–06:31:** Player transitions from snowy dirt ground onto an elevated concrete platform beside rusted bus shelters, turns left toward an illuminated entryway marked with a blue and white arrow sign, and ascends short metal steps over a detached green door into the wall doorway threshold.

Proposed region: Wall entrance platform and doorway threshold (transition from Phase 00 Highway to Phase 01 Breach); map 14; model confidence: high.

Candidate atlas associations (unverified):

- G069 (cross): cosmo_m0_phase00_highway.tv_in_wall volume defining the doorway entrance threshold into the wall (X: 315.8-330.1, Y: -823.2 to -794.3, Z: 2.78-23.78)
- G104 (cross): tv_in_wall_2 volume in map -1 directly matching the doorway entrance portal (X: 323.5-330.1, Y: -802.6 to -794.3, Z: 2.78-23.78)
- G107 (cross): tv_music_in_wall volume covering the approach threshold entering the wall structure (X: 303.3-325.6, Y: -825.9 to -802.3, Z: 3.71-14.71)
- G023 (cross): sov_breach volume defining the spatial boundary entering the Breach interior (X: 310.1-430.9, Y: -803.2 to -740.6, Z: -55.68 to 24.32)

Model uncertainty: Threshold represents boundary between exterior bubble 14 and interior bubble 3.

**06:31–06:39:** Player enters the wall interior, runs through a narrow dimly lit service corridor, ascends a first flight of concrete stairs, turns left on an intermediate landing, and ascends a second flight of concrete stairs lined with conduits and utility boxes toward the upper catwalk exit.

Proposed region: The Breach entrance utility stairwell (Phase 01 Breach); map 3; model confidence: high.

Candidate atlas associations (unverified):

- G089 (cross): tv_fallen_above volume covering the vertical stairwell corridor ascending inside the wall (X: 327.2-342.1, Y: -805.2 to -792.5, Z: 10.05-18.05)
- G076 (near): ap_fallen_above activity point located directly above the stairwell vertical ascent [339.011, -796.685, 18.874]
- G023 (same_region): sov_breach volume encompassing the interior breach entry corridor and stairwell structure
- G019 (approach): tv_nux_first_fallen_wall_climb volume near the top of the wall entry structure (X: 371.7-390.4, Y: -803.1 to -791.8, Z: 13.04-19.22)

Model uncertainty: Vertical travel ascends from ~3m at ground level to ~18m at the upper catwalk exit.

**06:40–06:49:** Player emerges from the stairwell onto an elevated metal catwalk with pipe railings in a vast dark industrial hangar. As the flashlight beam activates, the player walks forward along the catwalk, ascends short steps onto a raised catwalk landing, and looks upward toward an overhead opening with structural X-bracing and pipes.

Proposed region: The Breach, upper catwalk / entrance hangar, Old Russia, Earth (Phase 01 Breach); map 3; model confidence: high.

Candidate atlas associations (unverified):

- G090 (cross): tv_flashlight volume covering the unlit elevated catwalk where the player flashlight beam turns on (X: 346.4-384.1, Y: -808.7 to -788.4, Z: 12.03-23.03)
- G016 (approach): tv_nux_ghost_light_up_start volume positioned along the forward catwalk progression (X: 387.9-393.1, Y: -791.7 to -787.4, Z: 11.88-25.00)
- G055 (approach): cosmo_m0_phase01_breach.obj_investigate_wall._nav_point located along the catwalk path [392.126, -773.447, 17.345]
- G056 (approach): cosmo_m0_phase01_breach.obj_get_weapon._nav_point waypoint for the 'FIND A WEAPON' objective displayed on HUD at 400s [410.782, -794.414, 18.516]

Model uncertainty: Player stops at 409s beneath the overhead opening; clip ends at 410s while player is looking up at structural rafters.

## Section 04: core 06:40–08:20

[Original spatial output](chunks/guardian/04/route.json) · [Original observations](chunks/guardian/04/observations.json)

**06:30–06:40:** Player ascends exterior metal stairs past a discarded green door slab, enters an industrial concrete wall portal, ascends interior concrete stairs, and emerges onto an elevated catwalk overlooking gridded wall windows.

Proposed region: The Breach, entrance stairwell and approach catwalk inside wall facility, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G090 (approach): tv_flashlight volume in map -1 encompasses the transition corridor and approach catwalk where darkness requires illumination.
- G019 (near): tv_nux_first_fallen_wall_climb volume bounds the entry into the wall structure.
- G023 (same_region): sov_breach volume encompasses the entire initial Breach interior section.

Model uncertainty: Exterior stair threshold transitions from exterior map 14 into map bubble 3 / map -1 boundary without explicit boundary marker.

**06:40–06:52:** Player advances along the catwalk, ascends a short flight of metal stairs, passes a red flare beacon, and walks through a cross-braced portal onto an elevated platform deck overlooking the dark chamber.

Proposed region: The Breach, elevated platform overlooking main chamber, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G016 (cross): tv_nux_ghost_light_up_start volume covers the catwalk steps and entry onto the elevated platform where Ghost initiates light-up sequence.
- G055 (approach): cosmo_m0_phase01_breach.obj_investigate_wall._nav_point corresponds to the 'FIND A WEAPON' objective waypoint marker on the platform.
- G023 (same_region): sov_breach volume encompasses the chamber.

Model uncertainty: Slight overlap between tv_flashlight G090 and tv_nux_ghost_light_up_start G016 across map bubble boundary.

**06:52–07:16:** Player remains stationary on the elevated platform deck while Ghost materializes, flies overhead to interface with ceiling systems, and activates the industrial hall floodlights.

Proposed region: The Breach, elevated platform overlooking main chamber, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G017 (near): tv_nux_ghost_light_up_continue volume encompasses the waiting area on the platform where Ghost interfaces overhead.
- G068 (near): cosmo_m0_phase01_breach.pf_104a_pwr._trigger[0] volume in map -1 matches the power restoration trigger activating chamber floodlights.
- G055 (near): Objective nav point remains situated on the platform deck.

Model uncertainty: G068 is indexed in map -1 unresolved scope while sharing spatial coordinates with map bubble 3.

**07:16–07:24:** Player turns right and moves forward from the platform deck through an open doorway into an adjacent low-ceilinged side equipment room toward a storage footlocker.

Proposed region: The Breach, side equipment room off elevated platform, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G020 (cross): tv_nux_ghost_light_up_fly_to_gun volume marks the traversal path where Ghost flies from overhead into the side room toward the weapon chest.
- G056 (approach): cosmo_m0_phase01_breach.obj_get_weapon._nav_point corresponds precisely to the 'GRAB THE RIFLE' objective waypoint marker above the chest.
- G111 (approach): cosmo_m0_phase01_breach.o_weapon object origin corresponds to the physical weapon footlocker.

**07:24–07:37:** Player transmats the Khvostov 7G-02 rifle, moves past equipment panels through an industrial corridor under sparking overhead pipes, and turns right toward a wire-hung hallway.

Proposed region: The Breach, interior maintenance corridors, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G111 (interact): Player interacts with o_weapon to receive the Khvostov rifle before departing.
- G088 (cross): tv_fallen_invaders volume encompasses the corridor immediately following the weapon room.
- G079 (approach): ap_ambush_hallway marks the upcoming hallway ambush encounter.

**07:37–07:50:** Player advances down the cable-draped hallway while shooting and defeating a Dreg and a Vandal, reloads over enemy ammo drops, and turns right past three yellow gas cylinders toward an open catwalk.

Proposed region: The Breach, cable-hung corridor and gas cylinder annex, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G079 (cross): ap_ambush_hallway in map -1 matches the location of the hallway Fallen ambush.
- G091 (cross): tv_fallen_around_corner volume bounds the corridor bend and combat engagement zone.
- G003 (near): tv_fallen_c_spawn represents enemy spawn volume in the nearby sector.

**07:50–08:00:** Player exits onto an upper catwalk, drops down vertically to a lower platform deck, turns right and advances into a staging area with stacked shipping containers.

Proposed region: The Breach, lower catwalk and container depot, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G085 (cross): tv_fallen_melee_nux volume covers the lower platform area where the player drops down.
- G004 (cross): tv_fallen_melee volume encompasses the lower platform traversal.
- G127 (near): o_fallen_tripwire_3 object origin situated near the entrance to the container depot.

**08:00–08:16:** Player fights and defeats multiple Dregs and a Vandal around shipping containers using cover, reloads, and proceeds through the cleared depot toward a long straight catwalk.

Proposed region: The Breach, container depot and catwalk junction, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G083 (cross): tv_fallen_arena_spawn_nux volume represents the container arena engagement area.
- G008 (cross): tv_corr_spawn_b_melee volume covers the exit path through the container area toward the bridge.
- G018 (near): tv_tripmines volume borders the container combat corridor.

**08:16–08:30:** Player sprints along a long straight catwalk beneath suspended red tarps to a raised landing, opens a loot cache chest, and equips and loads the Preacher Mk. 20 shotgun.

Proposed region: The Breach, long catwalk and loot cache landing, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G006 (cross): tv_bridge volume covers the long straight suspended catwalk traversed by the player.
- G093 (approach): tv_lootcache volume encompasses the landing platform where the loot chest is situated.
- G119 (interact): o_chest_primary_weapon authored chest origin corresponds directly to the physical loot chest opened by the player.

Model uncertainty: Authored package name o_chest_primary_weapon designates this object origin despite yielding a special weapon shotgun in gameplay.

## Section 05: core 08:20–10:00

[Original spatial output](chunks/guardian/05/route.json) · [Original observations](chunks/guardian/05/observations.json)

**08:10–08:22:** Player finishes combat in corridor, reloads auto rifle, and sprints forward along an elevated metal grating catwalk beneath hanging red fabric drapes toward an elevated landing platform.

Proposed region: The Breach, bridge catwalk approaching loot platform, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G006 (cross): Player traverses elevated metal bridge catwalk corridor leading toward loot platform
- G092 (cross): Intermediate hallway volume along the bridge catwalk
- G093 (approach): Catwalk leads directly toward the loot cache platform

Model uncertainty: Exact player foot position along catwalk length is unmeasured; landmark reference is authored chest origin G119 ahead.

**08:22–08:31:** Player steps onto the raised landing platform, stands directly before the loot chest to interact and collect loot, equips the newly awarded Preacher Mk. 20 shotgun while loading shells into the magazine tube, and walks down the narrow adjoining walkway past the chest.

Proposed region: The Breach, loot cache platform at catwalk terminus, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G119 (interact): Direct player interaction opening the authored primary weapon loot chest
- G093 (cross): Player occupies the authored loot cache volume platform during chest opening and reload

Model uncertainty: Precise player feet coordinates on the platform are unmeasured; authored chest origin G119 provides anchor reference.

**08:31–08:40:** Player turns right off the platform walkway into an enclosed industrial corridor lined with large horizontal pipes and active red laser tripwires, moving cautiously forward past wall conduits and debris.

Proposed region: The Breach, tripmine corridor, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G018 (near): Authored volume defining the tripmine corridor section
- G094 (cross): Authored mine volume covering the entrance to the corridor
- G130 (approach): First visible tripwire explosive mounted at corridor threshold [503.56, -724.38, 16.56]

Model uncertainty: Multiple tripwire devices are spaced along corridor; exact longitudinal position is approximate.

**08:40–08:56:** Player advances along corridor engaging advancing Fallen Dregs with shotgun fire, then shoots down the corridor detonating a tripmine explosive that engulfs the hallway in a fireball and clears hostiles.

Proposed region: The Breach, tripmine corridor and ambush passage, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G007 (cross): Corridor enemy spawn volume along middle corridor stretch
- G009 (cross): Corridor rear spawn volume toward which player fires to trigger explosion
- G125 (near): Down-corridor tripwire explosive origin near the detonation blast area

Model uncertainty: Combat movement involves dodging and stutter-stepping along corridor; precise coordinates remain unmeasured.

**08:56–09:11:** Player maneuvers around a corrugated partition wall marked with white glyph graffiti while under fire, passes through doorway into an adjacent storage room containing large spherical tanks, and eliminates Dregs with shotgun blasts while shields recover.

Proposed region: The Breach, spherical tank storage room and partition bypass, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G013 (cross): Large garage fallback volume covering the storage room and partition bypass
- G010 (approach): Vandal spawn volume extending from tank storage room toward hangar

Model uncertainty: Interior room partitions and spherical tank clutter are not represented as geometric meshes in atlas volumes.

**09:11–09:21:** Player walks through connecting corridor past spherical containers reloading shotgun, arriving at an elevated metal catwalk overlooking a large hangar bay with torn fabric and an exterior wall breach, observing a Vandal crawling down an angled structural beam.

Proposed region: The Breach, hangar bay upper catwalk overlook, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G010 (cross): Authored Vandal spawn volume matching the hostile crawling down the girder
- G001 (cross): Upper catwalk spawn volume overlooking the hangar floor
- G081 (same_region): Activity point ap_ambush_finalroom in map--1 covering this final hangar chamber

Model uncertainty: Player stands on elevated catwalk prior to vertical drop to lower floor.

**09:21–09:42:** Player drops down from the high catwalk to the lower hangar floor (vertical descent), engages and defeats the Vandal with shotgun fire, backpedals while firing at charging Dregs, shoots into an arched perimeter doorway on the right wall, and executes a melee strike on a Dreg leaping from the metal staircase.

Proposed region: The Breach, hangar bay lower floor, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G013 (cross): Garage fallback volume spanning the lower hangar floor
- G010 (cross): Volume where Vandal lands and combat occurs
- G081 (near): Final room combat activity point on lower floor level

Model uncertainty: Vertical travel involves dropping approximately 8 meters from catwalk down to floor level.

**09:42–09:55:** Player fires rifle burst across bay, moves through jagged wall breach in hangar, descends into a flooded circular pipe duct, and wades through water past the right side of a massive rotating industrial fan into an exit conduit.

Proposed region: The Breach, wall breach and ventilation fan drainage tunnel, Old Russia, Earth; map 3; model confidence: high.

Candidate atlas associations (unverified):

- G015 (cross): Exit volume from the hangar bay toward the exterior tunnel
- G095 (cross): Transition volume into the graveyard drainage pipe in map bubble 3
- G072 (approach): Objective trigger volume for reaching graveyard located at conduit exit in bubble 12

Model uncertainty: The drainage tunnel transitions across the boundary between map bubble 3 and map bubble 12.

**09:55–10:10:** Player exits the drainage tunnel portal into the open snowy yard of The Divide, surveys the launch towers and industrial yard under an open sky, and looks upward as an arc electrical warp flash heralds an incoming Fallen craft overhead.

Proposed region: The Divide, Cosmodrome rocket yard, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G103 (cross): Graveyard reveal volume positioned directly at the tunnel mouth stepping into The Divide
- G072 (cross): Authored trigger volume for reaching the graveyard at the tunnel exit threshold
- G097 (cross): Audio volume covering the exterior yard where Ghost speaks regarding the Cosmodrome
- G031 (same_region): Dropship arrival volume matching the incoming craft warp event at 605s
- G058 (near): Authored nav point cosmo_m0_phase01b_breach.obj_goto_graveyard._nav_point at tunnel threshold

Model uncertainty: Player remains near the tunnel exit apron in the expansive outdoor yard; precise position in open snow is unmeasured.

## Section 06: core 10:00–11:40

[Original spatial output](chunks/guardian/06/route.json) · [Original observations](chunks/guardian/06/observations.json)

**09:50–09:56:** Player moves forward through a flooded drainage tunnel toward a large spinning ventilation fan blade, turns right into an illuminated corrugated side pipe, and exits out into the snowy courtyard.

Proposed region: Drainage tunnel portal exit transitioning from the Breach into The Divide, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G072 (cross): Authored trigger volume cosmo_m0_phase01b_breach.obj_goto_graveyard._trigger_volume situated directly across the drainage tunnel portal opening into the Divide/graveyard
- G103 (cross): Authored volume tv_graveyard_reveal positioned precisely at the tunnel exit threshold into the snowy yard
- G058 (approach): Authored activity navigation point cosmo_m0_phase01b_breach.obj_goto_graveyard._nav_point marking the transition from Breach to graveyard

Model uncertainty: Sub-meter player path within the curved drainage pipe cannot be reconstructed from volume boundaries alone.; Map bubble transition boundary between interior Breach (bubble 3) and exterior Divide (bubble 12) occurs within this segment.

**09:56–10:10:** Player steps out of the drainage tunnel portal into the open snowy yard, walking forward and looking upward and left toward a tall launch gantry tower as a violet warp rift expands and a Fallen dropship arrives overhead.

Proposed region: The Divide, open snowy yard outside drainage tunnel portal, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G031 (near): Authored volume tv_ketch_dropship encompassing the initial entry sector and dropship arrival airspace above the yard
- G097 (same_region): Authored audio volume tv_audio_graveyard1 covering the entry yard sector
- G132 (near): Authored object origin o_ketch_gantry representing the prominent launch gantry tower visible ahead

Model uncertainty: Player movement speed varies as view angle tilts upward to track the aerial sky distortion and ship arrival.; Exact altitude of dropship traversal cannot be measured from ground perspective.

**10:10–10:24:** Player traverses forward northwest across the open snowy yard, passing beneath elevated signage and heading towards elevated highway overpass pillars and central courtyard roadblocks.

Proposed region: The Divide, central snowy yard advancing toward elevated roadway pillars, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G032 (cross): Authored volume tv_drop_1 covering the broad central courtyard where initial enemy drops occur
- G134 (near): Authored object origin o_signal_flare situated near the central courtyard path
- G098 (same_region): Authored volume tv_pub_event spanning the central rocket yard expanse

Model uncertainty: Exact crossing coordinates across the wide open snowfield are approximate.; Ground path weaves around slight terrain depressions and snow banks.

**10:24–10:38:** Player sprints forward through the yard as the dropship roars low overhead, slides behind a low concrete roadblock, and aims auto rifle down sights to engage advancing Fallen infantry, eliminating a Vandal.

Proposed region: The Divide, central courtyard roadblock cover position, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G032 (cross): Authored volume tv_drop_1 covering the active engagement zone for the first enemy drop wave
- G034 (near): Authored volume tv_drop_2_ambush covering the ambush approach sector adjacent to the concrete barrier
- G134 (near): Authored object origin o_signal_flare in immediate vicinity of central engagement

Model uncertainty: Player crouches and peeks over concrete roadblock, altering eye height during firefight.

**10:38–10:49:** Player fires from cover to eliminate a Dreg, sustains heavy incoming fire that breaks personal shields, turns around and retreats westward behind two blue-striped shipping containers to break line of sight and regenerate shields.

Proposed region: The Divide, fallback cover alcove behind shipping containers, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G039 (cross): Authored volume tv_primary_fallback_1 specifically designed to encompass the player fallback and recovery cover positions in the yard
- G040 (near): Authored volume tv_primary_fallback_2 adjacent secondary fallback cover zone
- G033 (same_region): Authored volume tv_drop_2 surrounding the engagement zone

Model uncertainty: Player position is tight against the blue shipping container wall; precise stance coordinates inside fallback volume are unmeasured.

**10:49–11:00:** Player emerges from behind the shipping containers, shoots down an elevated Vandal up the snowy embankment, swaps to shotgun while loading four shells, and advances uphill toward two large rusty pipeline conduits.

Proposed region: The Divide, snowy embankment ascending toward large pipeline conduits, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G033 (cross): Authored volume tv_drop_2 covering the western embankment slope and pipeline approach
- G035 (approach): Authored volume tv_bunker_ambush positioned on the elevated ground near the pipeline junction
- G099 (approach): Authored volume tv_keep_moving guiding player progression up the slope corridor

Model uncertainty: Vertical gain occurs continuously along the snowy slope, transitioning from lower yard floor to upper pipeline terrace.

**11:00–11:11:** Player reaches the slope crest and engages multiple charging Dregs at point-blank range with shotgun blasts and a melee strike past the large rusty pipes, then ducks left behind a metal cargo container as shotgun ammo is exhausted.

Proposed region: The Divide, upper snowy terrace adjacent to large pipeline conduits and cargo containers, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G035 (cross): Authored volume tv_bunker_ambush situated at the elevated pipeline junction and ambush choke point
- G099 (cross): Authored volume tv_keep_moving covering the movement corridor between the pipes and facility approach
- G059 (approach): Authored volume cosmo_m0_phase02_graveyard.tv_obj_backup_adv ahead along the path to the entrance
- G051 (approach): Authored activity point cosmo_m0_phase02_graveyard.obj_m0_m04._nav_point marking the path toward the facility entrance

Model uncertainty: Close-quarters evasive movement during melee combat produces rapid lateral shifts around the cargo container corner.

**11:11–11:26:** Player swaps back to auto rifle behind the container to kill two flanking Dregs at point-blank range, then advances along the snowy alley towards the facility garage entrance while systematically destroying two Shanks and killing three Dregs.

Proposed region: The Divide, snowy approach alleyway outside facility garage entrance, Old Russia, Earth; map 12; model confidence: high.

Candidate atlas associations (unverified):

- G036 (cross): Authored volume tv_exit_shanks covering the alleyway outside the garage where Shanks deploy and engage
- G059 (cross): Authored volume cosmo_m0_phase02_graveyard.tv_obj_backup_adv covering the direct advance toward the entrance
- G133 (approach): Authored object origin o_graveyard_gating_nux placed directly at the garage entrance threshold
- G051 (near): Authored activity navigation point cosmo_m0_phase02_graveyard.obj_m0_m04._nav_point located at the entrance gateway

Model uncertainty: Player stutters forward step-by-step between rifle bursts while clearing hostile targets in the entrance threshold.

**11:26–11:35:** Player crosses the exterior threshold into the dark garage structure, eliminates a Dreg behind a parked vehicle with rifle fire, melees an ambushing Dreg with a punch, and turns toward an interior metal staircase as a level-up banner triggers.

Proposed region: Cosmodrome facility garage interior and lower stairwell, transition from The Divide to Hangar complex, Old Russia, Earth; map 12; model confidence: medium.

Candidate atlas associations (unverified):

- G133 (cross): Authored object origin o_graveyard_gating_nux positioned precisely at the gateway boundary into the garage
- G136 (approach): Authored object origin o_hangar_gating_exit positioned inside the facility threshold in map bubble 13
- G062 (cross): Authored volume cosmo_m0_phase03_hangar.tv_obj_m0_m04b overlapping the interior garage and lower transition space
- G047 (near): Authored volume tv_fallen_backup covering interior garage and stair approach

Model uncertainty: Map bubble boundary between 12 and 13 is crossed at or immediately after entering the garage portal.; Dark interior lighting and rapid melee turn reduce visual orientation landmarks momentarily.

**11:35–11:49:** Player ascends the metal-grated industrial staircase, turns right down an upper interior hallway, and walks through a doorway into an illuminated room with yellow-orange walls, ceiling rubble, and twin tripod work lights as HUD updates objective to 'FIND THE SHIP'.

Proposed region: Cosmodrome facility upper staging room adjacent to jumpship hangar, Old Russia, Earth; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G054 (near): Authored activity navigation point cosmo_m0_phase03_hangar.obj_m0_m04a._nav_point precisely matching the active HUD waypoint position for 'FIND THE SHIP' in this room
- G065 (cross): Authored trigger volume cosmo_m0_phase03_hangar.obj_m0_m04a._trigger_volume encompassing the staging room leading into the hangar
- G101 (approach): Authored volume tv_hangar2 covering the portal from the staging room into the jumpship hangar
- G137 (near): Authored object origin o_ship representing the jumpship located in the immediately adjacent hangar bay

Model uncertainty: Staircase climb involves approximately 5 to 6 meters of vertical ascent from garage floor to staging room floor.; Final player resting coordinates inside the orange room are approximate relative to the doorway threshold and work lights.

## Section 07: core 11:40–13:20

[Original spatial output](chunks/guardian/07/route.json) · [Original observations](chunks/guardian/07/observations.json)

**11:30–11:38:** Player starts outdoors facing the open facility garage door, defeats an alerted Dreg near an abandoned rusted truck on the right, and sprints forward through the entrance into a dark corridor lined with wooden crates while reloading.

Proposed region: Cosmodrome facility exterior entrance threshold, transitioning from the snowy yard into the lower entry corridor of Dock 13; map 12; model confidence: medium.

Candidate atlas associations (unverified):

- G036 (cross): Volume tv_exit_shanks encompasses the exterior threshold and doorway leading out of the Graveyard area into the facility entrance.
- G133 (near): Authored gating prop o_graveyard_gating_nux placed at [141.28, -609.04, 3.99] corresponds to the entrance doorway threshold.

Model uncertainty: Initial player position at 690s is mid-combat with approach vector outside the doorway truncated by the clip boundary.; Transition threshold between map bubble 12 (Graveyard) and bubble 13 (facility interior) is an authored boundary without discrete visible floor seams.

**11:38–11:47:** Advances down the interior corridor, turns slightly right, melees an approaching Dreg, and ascends a metal-grated ramp walkway toward an elevated doorway while loading shotgun shells.

Proposed region: Cosmodrome facility interior lower connector corridor and metal stair ramp ascending toward Dock 13 upper rooms; map 13; model confidence: medium.

Candidate atlas associations (unverified):

- G047 (cross): Volume tv_fallen_backup covers the lower interior facility corridor and foot of the ascending ramp walkway.
- G136 (near): Authored prop o_hangar_gating_exit placed at [89.27, -600.84, 7.24] sits along the corridor passage.

Model uncertainty: Grating ramp elevation change is not modeled as walkable mesh in the atlas; player climbs several vertical meters toward the upper room.

**11:47–11:53:** Passes through the doorway into a brightly lit orange staging room with portable halogen lights, walks straight across the room, and crosses the threshold into the first Dock 13 hall as the area title card appears.

Proposed region: Dock 13 upper staging room and threshold into the main entrance hall, Old Russia, Earth; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G045 (approach): Player approaches and crosses into the boundary of tv_main_room covering the first chamber of Dock 13 as the location title card triggers.
- G054 (approach): Authored nav point cosmo_m0_phase03_hangar.obj_m0_m04a._nav_point at [78.81, -565.43, 10.63] corresponds to the distant FIND THE SHIP HUD waypoint diamond appearing at 707s.

Model uncertainty: The HUD diamond marker indicates G054 in the distance inside the hangar, not the player's immediate foot position in the staging room.

**11:53–12:08:** Enters the room, fires rifle at a Dreg behind crates, equips shotgun, moves forward along the right side of the central glass kiosk, circles around the kiosk corner while engaging a Vandal and Dregs in close quarters, and finishes clearing near the rear wall.

Proposed region: Dock 13 central kiosk and office chamber, Old Russia, Earth; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G045 (cross): Volume tv_main_room directly bounds the kiosk room where this encounter takes place.
- G108 (cross): Volume tv_music_hangar_start in map -1 encompasses this space, spatially coinciding with the combat music beginning at 712s.

Model uncertainty: Player circles around the glass kiosk during active combat; kiosk interior footprint is not individually outlined in the atlas package.

**12:08–12:15:** Passes through the rear doorway of the kiosk chamber, traverses a connecting corridor with corrugated metal siding, descends slightly onto a landing, and enters the open jumpship hangar bay.

Proposed region: Dock 13 connecting corridor and entrance landing into the jumpship hangar bay; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G045 (cross): Player exits through the rear boundary of tv_main_room.
- G101 (approach): Volume tv_hangar2 covers the entrance threshold and upper floor leading into the hangar bay.
- G135 (near): Authored prop o_hangar_gating_nux placed at [105.67, -537.77, 4.94] marks the doorway threshold into the hangar bay.

Model uncertainty: Corridor-to-hangar threshold is an overlapping volume boundary between tv_main_room, tv_hangar2, and tv_fallen_ship.

**12:15–12:58:** Trades rifle fire with Rahn, Devil Captain from behind the large red fuel tank, retreats to recover shield, then pushes forward with shotgun across the central platform beneath the suspended jumpship, eliminating Rahn, Dregs, a Vandal, and a Shank in close quarters, before taking down two remaining Dregs near the right wall generator.

Proposed region: Dock 13 jumpship hangar bay floor and central platform beneath the suspended spacecraft; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G046 (cross): Volume tv_fallen_ship encompasses the hangar floor area where the ship is suspended and combat occurs.
- G137 (near): Placed jumpship object origin o_ship at [74.55, -573.63, 9.87] suspended overhead directly above the combat area.
- G062 (cross): Trigger volume cosmo_m0_phase03_hangar.tv_obj_m0_m04b covers the active hangar combat space.

Model uncertainty: Continuous high-mobility combat across the floor and platform beneath the jumpship prevents establishing a single static coordinate.

**12:58–13:04:** Walks to the center of the hangar floor directly underneath the forward nose and wings of the suspended jumpship, halts, and aims weapon upward toward the cockpit until view fades out.

Proposed region: Dock 13 jumpship hangar bay, center floor directly beneath the suspended jumpship; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G137 (near): Player stands directly beneath the placed jumpship object origin o_ship at [74.55, -573.63, 9.87].
- G139 (near): Authored object origin obj_placement_m0_m05._object at [74.68, -571.55, 6.49] closely marks the ground position under the vessel.
- G062 (cross): Encompassed within the primary hangar objective trigger volume.

Model uncertainty: Z-height of the ground floor is not modeled in atlas; G139 is at Z=6.49 while the suspended ship G137 is at Z=9.87.

**13:04–13:10:** View fades to solid black with animated geometric loading icon in the bottom-right corner; first-person player control ceases.

Proposed region: Loading screen transition / mission phase completion; map None; model confidence: high.

Candidate atlas associations (unverified):

- G062 (same_region): Mission phase completion transition occurs in the context of the hangar encounter area.

Model uncertainty: Gameplay screen is completely black; player control and physical motion are suspended.

**13:10–13:30:** Non-playable in-engine cutscene: scripted third-person camera angles show the Guardian walking under the suspended jumpship and conversing as Ghost flies up to scan the engine cowling with a blue beam.

Proposed region: Dock 13 jumpship hangar bay, Old Russia, Earth (in-engine cutscene); map 13; model confidence: high.

Candidate atlas associations (unverified):

- G137 (near): Cutscene is staged directly around the placed jumpship model o_ship at [74.55, -573.63, 9.87].
- G139 (near): Ground placement origin obj_placement_m0_m05._object at [74.68, -571.55, 6.49] corresponds to the staging area under the ship where the Guardian stands.

Model uncertainty: Non-playable cinematic sequence with scripted character animations and multiple rotating camera viewpoints rather than player navigation.

## Section 08: core 13:20–15:00

[Original spatial output](chunks/guardian/08/route.json) · [Original observations](chunks/guardian/08/observations.json)

**13:10–13:24:** In-engine cinematic cutscene (spans leading context overlap 790-800s and enters core interval at 800s): Armored Guardian walks screen-forward out of the shadows and debris of the Dock 13 hangar toward the grounded Arcadia-class jumpship resting on maintenance scaffolding, coming to a halt facing the ship as Ghost hovers alongside.

Proposed region: Dock 13 jumpship hangar bay, Old Russia, Earth; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G137 (approach): Visual match to the Arcadia-class jumpship resting on scaffolding at authored object origin o_ship [74.55, -573.63, 9.87]
- G138 (near): Authored object origin o_ship_wires [71.79, -573.73, 9.14] representing scaffolding and cable structures supporting the vessel
- G062 (same_region): Major authored trigger volume cosmo_m0_phase03_hangar.tv_obj_m0_m04b enclosing the hangar interior where the jumpship rests

Model uncertainty: No player-controlled first-person navigation occurs; movement is an in-engine cinematic sequence with scripted camera staging.; Exact player foot coordinates on the hangar floor are unmeasured.

**13:24–14:10:** In-engine cinematic cutscene (core interval): Guardian stands stationary on the hangar floor facing the jumpship while Ghost scans the hull and dematerializes inside (807-810s). The ship activates, ignites thrusters with heavy exhaust roar, and lifts off its support scaffolding into a steady low hover (824-834s). Fallen reinforcements breach through an elevated opening in the hangar wall (843-848s), and the Guardian pivots on the spot toward the breach without translating across the deck.

Proposed region: Dock 13 jumpship hangar bay, Old Russia, Earth; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G137 (near): The jumpship activates and hovers directly above its placement origin o_ship [74.55, -573.63, 9.87]
- G047 (near): Authored volume tv_fallen_backup situated near the hangar perimeter [54.57, -604.87, 4.61] to [118.59, -555.97, 12.61], spatially corresponding to the wall aperture where Fallen emerge
- G062 (same_region): Authored volume enclosing the hangar encounter space in bubble 13

Model uncertainty: Scripted cinematic camera cuts and character dialogue; Guardian remains stationary on the floor while ship hovers and enemies spawn.; Exact player coordinates on the hangar floor remain unmeasured.

**14:10–14:18:** In-engine cinematic cutscene (core interval): Guardian is transmatted from the hangar floor into the hovering jumpship via a blue digital energy beam (850-851s). The jumpship immediately accelerates vertically screen-upward through a ruptured shaft in the hangar ceiling into open daylight, leaving Fallen on the floor below.

Proposed region: Dock 13 jumpship hangar bay vertical shaft / ceiling exit, Old Russia, Earth; map 13; model confidence: high.

Candidate atlas associations (unverified):

- G137 (interact): Guardian boards the Arcadia-class jumpship via transmat as it climbs vertically
- G062 (cross): Vertical ascent trajectory crosses through and exits the upper vertical bound (Z max ~20.19m) of the authored hangar volume

Model uncertainty: Vertical escape trajectory transitions Guardian from hangar floor into vessel and exits map bubble 13 envelope.; Precise 3D trajectory through the roof opening is unmapped in the atlas.

**14:18–14:31:** In-engine cinematic cutscene (core interval): The jumpship flies horizontally screen-away over snow-covered Cosmodrome facility rooftops and the outer perimeter wall toward distant cloudscapes, viewed from behind a hooded figure (the Exo Stranger) observing from an elevated rooftop ledge; cinematic fades to black at 871s.

Proposed region: Cosmodrome exterior airspace / perimeter wall rooftop, Old Russia, Earth; map None; model confidence: low.

Model uncertainty: Cinematic flyaway occurs in exterior airspace outside the authored playable bubbles of the mission map atlas.; Exo Stranger rooftop vantage point has no associated package features in the atlas.

**14:31–14:52:** Non-spatial mission completion and UI progression (core interval): Fade-to-black loading transition with animated wireframe spinner (871-877s); Level 2 Titan Advancement screen showing unlocked abilities Flashbang Grenade and Lift (877-881s); Activity Rewards screen detailing mission combat statistics and revealing the Arcadia Class Jumpship card (882-886s); player navigates menu cursor over the jumpship card tooltip and activates the Continue button (887-892s).

Proposed region: Post-mission summary menus (Advancement and Activity Rewards UI); map None; model confidence: high.

Model uncertainty: Non-spatial menu state outside world geometry.; No game world coordinates, bubbles, or package features exist for UI screens.

**14:53–15:10:** Non-spatial loading state (spans core interval 893-900s through trailing context overlap 900-910s): Black destination loading screen with animated geometric loading icon in the lower-right corner loading the next destination (Tower / Orbit); an item reward banner pops up at 898-904s confirming acquisition of the Arcadia Class Jumpship; loading screen persists through the end of the clip at 910s.

Proposed region: Post-mission loading screen (destination transition to Tower / Orbit); map None; model confidence: high.

Model uncertainty: Loading screen transition between mission completion and destination space; player is outside mission world geometry.; Map coverage is unavailable for post-mission destination loading.

## Section 09: core 15:00–16:40

[Original spatial output](chunks/guardian/09/route.json) · [Original observations](chunks/guardian/09/observations.json)

Spatial localization skipped: Post-mission travel/Tower: Tower geometry not supplied

Observed endpoint: Black loading screen with animating geometric emblem; prior visible scene showed an elevated outdoor fortress plaza overlooking an urban valley and giant sphere.

## Section 10: core 16:40–18:20

[Original spatial output](chunks/guardian/10/route.json) · [Original observations](chunks/guardian/10/observations.json)

Spatial localization skipped: Post-mission travel/Tower: Tower geometry not supplied

Observed endpoint: Upper paved plaza concourse near vendor kiosks and other characters, directly facing a dark central passageway beneath a curved canopy.

## Section 11: core 18:20–20:00

[Original spatial output](chunks/guardian/11/route.json) · [Original observations](chunks/guardian/11/observations.json)

Spatial localization skipped: Post-mission travel/Tower: Tower geometry not supplied

Observed endpoint: Inside the character inventory menu inspecting equipped weapons and armor, with the character standing in the Vanguard council chamber.

## Section 12: core 20:00–21:40

[Original spatial output](chunks/guardian/12/route.json) · [Original observations](chunks/guardian/12/observations.json)

Spatial localization skipped: Post-mission travel/Tower: Tower geometry not supplied

Observed endpoint: Stationary at a metal counter on an elevated platform in an industrial hangar with docked spacecraft and gantries, facing a female mechanic.

## Section 13: core 21:40–23:20

[Original spatial output](chunks/guardian/13/route.json) · [Original observations](chunks/guardian/13/observations.json)

Spatial localization skipped: Post-mission travel/Tower: Tower geometry not supplied

Observed endpoint: Spacious interior chamber with high arched ceiling, central curved tactical table, banners hanging along the side, and decorative crests on the walls.

## Section 14: core 23:20–23:34

[Original spatial output](chunks/guardian/14/route.json) · [Original observations](chunks/guardian/14/observations.json)

Spatial localization skipped: Post-mission travel/Tower: Tower geometry not supplied

Observed endpoint: At the base of the ascending stone stairs leading out of the tactical chamber towards an exit passageway, facing the camera as the screen cuts to black.

