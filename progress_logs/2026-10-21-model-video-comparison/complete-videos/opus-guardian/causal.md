# opus: guardian complete-video reconstruction

15/15 chunks complete. The rows below are model claims, not independently verified mission logic. Source core intervals are half-open; displayed sample ranges are clipped at core boundaries. Continuing events can appear in adjacent sections. Counts are not distinct occurrences.

No audio was supplied. Dialogue refers to visible subtitles; music and audio-only VO are unmeasured. Map associations are hypotheses, not a registered player path.

[Movement](movement.md) · [Causal hypotheses](causal.md) · [Structured timeline and unresolved questions](timeline.json)
## Causal hypotheses

Event IDs are local to the linked chunk. Nearby observations do not prove a causal edge.

### Chunk 00: effects e04, e05, e06, e07, e08, e09, e10, e11, e12, e13, e14, e15, e16, e17, e18, e19, e20, e21, e22, e23

Starting the first story mission or a new character plays the pre-rendered opening cinematic (Activision/Bungie logos, then the Mars landing) before the mission world appears. The index states that the intro cinematic comes before playable movement on map bubble 14 (Cosmodrome highway).

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: The cinematic is attract-mode or title-screen video the recorder captured before launching the mission.; The video was edited to put the cinematic first, and its timing does not reflect the game's real launch order.

Evidence needed: Frames after 110s showing whether the cinematic flows straight into the mission's loading or opening or into a title or character-creation menu, plus any menu or launch footage before the cinematic (absent here).

[Unmodified source](../../candidates/opus-guardian-00-full-combined/answer.json)

### Chunk 00: effects e02

The uploader added a channel or branding intro before the game footage; it is not game behavior.

Support: observation_only; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: A capture-device or platform splash screen.

Evidence needed: Provenance metadata for the source video, or the same logo appearing outside game context.

[Unmodified source](../../candidates/opus-guardian-00-full-combined/answer.json)

### Chunk 01: effects e06, e07

Scripted continuation of one pre-rendered opening movie: the Mars summit reveal flows into the title card and then the lore schematic.

Support: observation_only; confidence: high. Cause event candidates: e05.

Features: none. Controller/resource candidates: none.

Alternatives: Separate video assets queued one after another by the front end

Evidence needed: Movie asset or playback logs. This does not matter for mission triggers.

[Unmodified source](../../candidates/opus-guardian-01-full-combined/answer.json)

### Chunk 01: effects e16, e17

Once the opening narration ends, the client starts loading the first mission activity (Cosmodrome highway, bubble 14). The resurrection cinematic, cosmo_m0_phase00_highway_intro.pf_104_res._cinematic or its _fp variant (cinematic family, key 992bb471, variant 6, index 1/2, scope state 00bc0bb1 on map bubble 14, record map_bubble -1), would then be the next expected visible content.

Support: unresolved; confidence: low. Cause event candidates: e15.

Features: G168. Controller/resource candidates: 992bb471:6:1, 992bb471:6:2.

Alternatives: The loading screen could be generic game or character load, with mission scripts not armed until later; The pf_104_res cinematic may play after the load, or may have been armed natively before any visible playback; The 'Happy Horn' emblem may be unrelated to the mission (e.g., an inventory or emblem display during load)

Evidence needed: Frames after 209s showing whether the resurrection cinematic plays, plus a load-completion or phase-state log for state 00bc0bb1.

[Unmodified source](../../candidates/opus-guardian-01-full-combined/answer.json)

### Chunk 02: effects e05

Finishing the mission or bubble load (e02) releases intro cinematic playback.

Support: observation_only; confidence: medium. Cause event candidates: e02, e04.

Features: none. Controller/resource candidates: none.

Alternatives: The cinematic is a pre-rendered movie that plays on a fixed schedule independent of the load.; The load continues hidden behind the cinematic.

Evidence needed: Engine logs or timing of the load-complete and movie-start events, or a second capture with a different load duration.

[Unmodified source](../../candidates/opus-guardian-02-full-combined/answer.json)

### Chunk 02: effects e05

The 'COSMODROME / OLD RUSSIA, EARTH' card is baked into the cinematic, not a destination HUD banner driven by the mission.

Support: observation_only; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: A HUD location banner overlaid on the movie at bubble entry.

Evidence needed: Whether the same card appears in the source movie asset or in the UI string tables, and whether it repeats at gameplay start.

[Unmodified source](../../candidates/opus-guardian-02-full-combined/answer.json)

### Chunk 02: effects e16

The optic POV (e15) is the armed alien's scope view of the area the drone is searching. The cut to the aliens follows editorially.

Support: observation_only; confidence: low. Cause event candidates: e15.

Features: none. Controller/resource candidates: none.

Alternatives: The POV belongs to a different observer, such as the drone's own sensor view.; An unrelated cut.

Evidence needed: Audio or uninterrupted footage between 290 and 291s, or the cinematic's shot list.

[Unmodified source](../../candidates/opus-guardian-02-full-combined/answer.json)

### Chunk 02: effects e03

An account or platform notification (an item or emblem named 'Happy Horn') shown during loading, unrelated to mission scripting.

Support: observation_only; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: A loading-screen tip or inventory preview.

Evidence needed: UI resource identification of the emblem and notification type.

[Unmodified source](../../candidates/opus-guardian-02-full-combined/answer.json)

### Chunk 03: effects e08, e09

The end of the intro cinematic (Ghost field plus 'There you are') hands off, after a load or streaming wait, to the in-engine rez scene in map 14.

Support: observation_only; confidence: medium. Cause event candidates: e06, e07.

Features: G086, G141. Controller/resource candidates: none.

Alternatives: The black spinner is a stylized fade inside a single pre-rendered movie.; The rez POV is still part of the movie, and gameplay starts only after 365–371.

Evidence needed: Whether the 318–364 frames are rendered by the engine at the map-14 rez point (camera pose vs G086/G141), or the movie and sequence boundaries.

[Unmodified source](../../candidates/opus-guardian-03-full-combined/answer.json)

### Chunk 03: effects e10, e11, e12, e14, e15

A scripted rez dialogue sequence playing after the player is placed at the tv_player_rez area.

Support: unresolved; confidence: low. Cause event candidates: e09.

Features: G086, G106. Controller/resource candidates: none.

Alternatives: These subtitles belong to a movie or cinematic track. Catalog searches for 'Eyes up', 'looking for you', 'Fallen territory' and 'Hold still' returned no match in sequence-metadata.

Evidence needed: The subtitle resource that owns these lines, and whether a controller sequence starts at rez.

[Unmodified source](../../candidates/opus-guardian-03-full-combined/answer.json)

### Chunk 03: effects e18, e20

After control begins, the first-objective logic starts objective obj_m0_phase00_m1 (incoming sequence 992bb471:5:4) and dialogue seq_d_o1_10 (3c2f5ed5:5:3). seq_d_o1_10 carries the catalog line about getting inside the Wall. It could be triggered by the player being in tv_first_obj G060 or tv_player_rez G086.

Support: static_supported; confidence: medium. Cause event candidates: e17, e19.

Features: G060, G086, G057. Controller/resource candidates: 3c2f5ed5:5:3, 992bb471:5:4.

Alternatives: A timer after spawn or after the fade-in.; A tv_ab volume crossing as the player starts walking.

Evidence needed: Native wiring from seq_d_o1_10 and the objective's incoming sequence to their activating volume or state, plus registered player XYZ at 372–377.

[Unmodified source](../../candidates/opus-guardian-03-full-combined/answer.json)

### Chunk 03: effects e24, e25

The player enters the wall through obj_m0_phase00_m1._trigger_volume G071 / tv_in_wall G069, completing ENTER THE WALL (completion sequence 992bb471:5:5). That leads to dialogue seq_d_o2_10 (3c2f5ed5:5:9, the weapon line) and the obj_get_weapon incoming sequence (992bb471:5:12) showing FIND A WEAPON.

Support: static_supported; confidence: medium. Cause event candidates: e22, e23.

Features: G071, G069, G104, G070, G056. Controller/resource candidates: 992bb471:5:5, 3c2f5ed5:5:9, 992bb471:5:12.

Alternatives: Completion happened earlier, on the apron (G071 is large). The ENTER THE WALL panel vanishing at 385 is consistent with this, but is better explained by the ~8 s auto-fade also seen at 401–408.; Dialogue is triggered by tv_in_wall_2 G104 (map -1) separately from objective completion.

Evidence needed: An objective-complete notification or HUD log, the native order between the objective completion sequence and seq_d_o2_10, and player XYZ at 385–396.

[Unmodified source](../../candidates/opus-guardian-03-full-combined/answer.json)

### Chunk 04: effects e10, e11

Entering tv_nux_ghost_light_up_start (G016) or a neighbouring Ghost light-up volume triggers the Ghost light-up sequence and seq_d_o2_40, then seq_d_o2_50/60.

Support: static_supported; confidence: low. Cause event candidates: e09.

Features: G016, G017. Controller/resource candidates: 3c2f5ed5:5:14, 3c2f5ed5:5:15, 3c2f5ed5:5:16.

Alternatives: The light-up chained from the end of seq_d_o2_20 or an earlier volume such as tv_flashlight G090, not from G016.; A timer after the flashlight vignette started.

Evidence needed: A registered player position at 412–413, or decoded encounter-graph edges from G016/G017 to the seq_d_o2_40 controller.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e13

The Ghost restoring power (pf_104a_pwr trigger G068, possibly o_breach_gating_lights G116) switches on the hall lights after the light-up dialogue.

Support: static_supported; confidence: low. Cause event candidates: e10, e11.

Features: G068, G116. Controller/resource candidates: none.

Alternatives: A timed state change at the end of the Ghost dialogue sequence.; The player entering tv_nux_ghost_light_up_continue G017.

Evidence needed: Placement and sequence edges for G068/G116, and whether map -1 G068 belongs to the map-3 scope.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e14, e15, e17

After the lights come on, seq_d_o2_70 runs, then the Ghost flies to the gun (tv_nux_ghost_light_up_fly_to_gun G020) and seq_d_o2_80 plays. The objective advances to GRAB THE RIFLE.

Support: static_supported; confidence: medium. Cause event candidates: e13.

Features: G020, G111. Controller/resource candidates: 3c2f5ed5:5:17, 3c2f5ed5:5:18, 992bb471:5:12.

Alternatives: Player entry into G020 triggers the fly-to-gun independently of the lights.

Evidence needed: Encounter-graph edges linking G020 to seq_d_o2_80 and to the obj_get_weapon incoming sequence. The player's position at 437–439.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e18, e19

Picking up the rifle (o_weapon G111 within the obj_get_weapon trigger G070) completes obj_get_weapon. Its completion sequence posts FIGHT THROUGH THE WALL and seq_d_o2_90, followed by seq_d_o2_95.

Support: static_supported; confidence: medium. Cause event candidates: e17.

Features: G070, G111, G056. Controller/resource candidates: 992bb471:5:13, 3c2f5ed5:5:19, 3c2f5ed5:5:20.

Alternatives: The objective advances on entering the G070 volume rather than on pickup.; Dialogue follows the weapon-equip event with no objective controller involved.

Evidence needed: Frames between 443 and 444 at higher rate to see a prompt, and decoded completion conditions for obj_get_weapon.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e22

An ambush-hallway or around-corner Fallen spawn (seq_fallen_around_corner, seq_ambush_hallway, tv_fallen_b_spawn) triggered as the player advanced down the corridor after getting the rifle.

Support: static_supported; confidence: low. Cause event candidates: e19, e21.

Features: G091, G079, G002. Controller/resource candidates: 3c2f5ed5:5:38, 3c2f5ed5:5:40.

Alternatives: The Fallen were spawned earlier, as the radar wedges at 439–442 hint, and the player simply reached them.; The fallen_c_spawn/vandal volumes G003/G014 are the actual source.

Evidence needed: Spawn time from the native actor log and a registered player position when the radar first shows a contact.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e25

An authored close-range melee Fallen encounter (tv_fallen_melee G004 / G085).

Support: unresolved; confidence: low. Cause event candidates: e24.

Features: G004, G085. Controller/resource candidates: none.

Alternatives: The player chose to melee a remaining enemy from the earlier group.

Evidence needed: Actor identity and spawn source for the enemy at 470, and the player's position relative to G004.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e27, e28

Arena or garage ambush spawn (tv_fallen_arena_spawn G005/G083, ap_ambush_garage G080, seq_ambush_garage) triggered on entering the crate hall.

Support: static_supported; confidence: low. Cause event candidates: e26.

Features: G005, G083, G080. Controller/resource candidates: 3c2f5ed5:5:41.

Alternatives: The enemies were spawned earlier by the corridor triggers and held position.

Evidence needed: Spawn timestamps and the volume entered at 478–480.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 04: effects e29

Clearing the crate-hall combat group, or crossing tv_halfway G092, triggers seq_d_o3_10.

Support: static_supported; confidence: low. Cause event candidates: e28.

Features: G092. Controller/resource candidates: 3c2f5ed5:5:21.

Alternatives: A volume trigger independent of kills.

Evidence needed: Whether seq_d_o3_10 is bound to an encounter-cleared condition or to G092 entry.

[Unmodified source](../../candidates/opus-guardian-04-full-combined/answer.json)

### Chunk 05: effects e04

Player entry into G093 tv_lootcache starts seq_d_o3_30, the loot-cache line.

Support: static_supported; confidence: medium. Cause event candidates: e03.

Features: G093, G119. Controller/resource candidates: 3c2f5ed5:5:23.

Alternatives: Line-of-sight or proximity to the cache object G119.; A chain from seq_d_o3_10 or tv_halfway G092.

Evidence needed: Decoded trigger→sequence binding for 3c2f5ed5:58:79, and the registered player position when the subtitle first appears.

[Unmodified source](../../candidates/opus-guardian-05-full-combined/answer.json)

### Chunk 05: effects e10

Player entry into G094 tv_mine fires pt_mine (3c2f5ed5:29:49), which starts seq_d_o3_40 ('Tripmines!'). seq_d_o3_40 lists 3c2f5ed5:58:80 (G094) as a reference candidate.

Support: static_supported; confidence: medium. Cause event candidates: e07.

Features: G094, G084, G018. Controller/resource candidates: 3c2f5ed5:29:49, 3c2f5ed5:5:24, 3c2f5ed5:29:57, fc0e45a3:29:104.

Alternatives: G084 tv_mine_nux (pt_mine_nux) is a variant that overlaps the same area. Which phase variant is active is unresolved.; fc0e45a3 pt_tripmines (G018) may be what enables the mines rather than the dialogue.; The line could be triggered by seeing the laser beams.

Evidence needed: [Not supplied by model.]

[Unmodified source](../../candidates/opus-guardian-05-full-combined/answer.json)

### Chunk 05: effects e12

Entering G007 tv_corr_spawn_b or G008 tv_corr_spawn_b_melee spawns Dregs. One of them emerges through the o_floor_grate_2a/2b opening in front of the player.

Support: static_supported; confidence: low. Cause event candidates: e11.

Features: G007, G008, G123, G124. Controller/resource candidates: fc0e45a3:29:114, fc0e45a3:29:115.

Alternatives: The Dregs were placed or spawned earlier, for example by pt_tripmines or the loot-cache trigger, and only became visible here.; The grate opening is unrelated scenery.

Evidence needed: The actor spawn timeline and the floor grate's state changes, plus a registered player position at 518–520.

[Unmodified source](../../candidates/opus-guardian-05-full-combined/answer.json)

### Chunk 05: effects e21, e22, e23

Approaching the large hall triggers pt_fallen_vandal_spawn (G010) and/or pt_garage_fallback (G013), which brings in the Vandal and Dreg group fought from 560 to 578.

Support: static_supported; confidence: low. Cause event candidates: e20.

Features: G010, G013, G001. Controller/resource candidates: fc0e45a3:29:106, fc0e45a3:29:117, fc0e45a3:29:107.

Alternatives: The enemies were spawned earlier by corridor triggers and fell back into the hall.; G081 ap_ambush_finalroom is an activity-point ambush on unresolved map -1.

Evidence needed: Spawn-point bindings for these triggers and actor first-spawn times. Confirmation that the striped hall falls inside G013/G010.

[Unmodified source](../../candidates/opus-guardian-05-full-combined/answer.json)

### Chunk 05: effects e26

seq_d_o3_20 starts when the hall group is cleared or the player reaches the exit stairs or tunnel, perhaps via pt_exit (G015).

Support: unresolved; confidence: low. Cause event candidates: e24, e25.

Features: G015. Controller/resource candidates: 3c2f5ed5:5:22, fc0e45a3:29:119.

Alternatives: A combat-completion event for the final group.; pt_trans_graveyard (G095).; A timer after the last kill.

Evidence needed: Decoded producers for 3c2f5ed5:5:22 (no volume reference was found), and whether all enemies were dead at 585.

[Unmodified source](../../candidates/opus-guardian-05-full-combined/answer.json)

### Chunk 05: effects e29, e31

Crossing G072, the obj_goto_graveyard player trigger, or G103 tv_graveyard_reveal at the tunnel mouth shows the region banner and starts seq_d_o4_30.

Support: static_supported; confidence: low. Cause event candidates: e27, e30.

Features: G072, G103, G096, G095. Controller/resource candidates: 992bb471:29:38, 3c2f5ed5:29:51, 3c2f5ed5:29:50, 3c2f5ed5:5:27.

Alternatives: The banner is driven by the bubble or region change, while the dialogue is started separately by pt_trans_graveyard.; seq_d_o4_30 has no volume reference, so a sequence chain is also possible.

Evidence needed: Sequence producers for 3c2f5ed5:5:27 and objective-completion sequence contents (992bb471:5:16). Registered tunnel-mouth XYZ.

[Unmodified source](../../candidates/opus-guardian-05-full-combined/answer.json)

### Chunk 06: effects e04, e05

The player enters pt_ketch_cue/pt_ketch (volumes G029/G030) at the tunnel mouth. That starts the ketch arrival (ci_ketch_arrival_cinematic 9243dffb:6:22) and the Ghost line seq_d_o4_40 'Incoming!'.

Support: static_supported; confidence: low. Cause event candidates: e02.

Features: G029, G030. Controller/resource candidates: 9243dffb:29:23, 9243dffb:29:24, 9243dffb:6:22, 3c2f5ed5:5:28.

Alternatives: Chained after seq_d_o4_30 finishes (604 timing fits its about 6.8 s length starting at 597).; Started by completion of obj_goto_graveyard (992bb471:29:38 trigger volume G072) rather than by a ketch volume.

Evidence needed: Native trigger-to-sequence references for pt_ketch_cue/pt_ketch, the cinematic's start condition, and a registered player position at 604.

[Unmodified source](../../candidates/opus-guardian-06-full-combined/answer.json)

### Chunk 06: effects e06

A screen-effect or shockwave from the ketch arrival warp.

Support: unresolved; confidence: low. Cause event candidates: e04.

Features: none. Controller/resource candidates: 9243dffb:6:22.

Alternatives: Sprint motion blur.; Video encoding artefacts.

Evidence needed: Full-rate video around 610–614, or the cinematic's effect payload.

[Unmodified source](../../candidates/opus-guardian-06-full-combined/answer.json)

### Chunk 06: effects e08, e09

seq_d_o4_45 ('Fallen ships'/'Move!') plays as the follow-up to the ketch arrival, possibly cued by pt_ketch_dropship (G031) as the player crosses the compound.

Support: static_supported; confidence: low. Cause event candidates: e05.

Features: G031. Controller/resource candidates: 3c2f5ed5:5:29, 9243dffb:29:29.

Alternatives: A fixed chain from seq_d_o4_40.; A delay timer independent of position.

Evidence needed: Sequence-chaining data or volume-to-sequence bindings, plus timing across repeated runs.

[Unmodified source](../../candidates/opus-guardian-06-full-combined/answer.json)

### Chunk 06: effects e13, e14

A Fallen dropship squad (sq_fallen_dropship_1..4 with cp_dropship_enter_N paths) deploys troops into the yard after pt_ketch_dropship or pt_drop_1 fires.

Support: static_supported; confidence: low. Cause event candidates: e11.

Features: G031, G032. Controller/resource candidates: 9243dffb:29:29, 9243dffb:29:25, 9243dffb:1:4, 9243dffb:56:76, 9243dffb:1:14.

Alternatives: The enemies were pre-placed (e.g. sq_fallen_m0_drop_1) and the overhead craft is ambient.; pt_drop_2/drop_2_ambush (G033/G034) squads.

Evidence needed: Frames showing actors leaving the craft, squad spawn-point coordinates, and the trigger graph for the drop squads.

[Unmodified source](../../candidates/opus-guardian-06-full-combined/answer.json)

### Chunk 06: effects e12

Completion of obj_goto_graveyard activates the graveyard objective cosmo_m0_phase02_graveyard.obj_m0_m04 (nav point G051), shown as 'FIGHT THROUGH THE FALLEN'.

Support: static_supported; confidence: low. Cause event candidates: e02.

Features: G072, G051. Controller/resource candidates: 992bb471:29:38, 992bb471:32:17, 992bb471:5:18.

Alternatives: Started by entering a yard volume or by the drop squad spawning.

Evidence needed: Objective-string-to-controller mapping and the objective activation dependency chain.

[Unmodified source](../../candidates/opus-guardian-06-full-combined/answer.json)

### Chunk 06: effects e22

Entering pt_exit_shanks (G036) spawns sq_fallen_m0_exit_shanks near the garage frontage.

Support: static_supported; confidence: low. Cause event candidates: e20, e21.

Features: G036. Controller/resource candidates: 9243dffb:29:31, 9243dffb:1:18.

Alternatives: The Shanks were already present and only came into view as the player approached.; Another squad includes Shanks.

Evidence needed: Squad definition 80cc362f composition, spawn positions, and registered player position at about 675–680.

[Unmodified source](../../candidates/opus-guardian-06-full-combined/answer.json)

### Chunk 07: effects e03, e07

XP threshold crossed by the close-range kill at 699. The UPGRADE UNLOCKED notice follows the level-up.

Support: observation_only; confidence: medium. Cause event candidates: e02.

Features: none. Controller/resource candidates: none.

Alternatives: A scripted XP grant on an objective step.

Evidence needed: Per-kill XP telemetry or a replay with a different kill order.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e05, e06

Completion of the graveyard/exit encounter, or advancement to the hangar phase, starts seq_d_o5_10 (3c2f5ed5:5:30). It is followed by the 'FIND THE SHIP' objective, plausibly cosmo_m0_phase03_hangar.obj_m0_goto_hangar or obj_m0_m04a (incoming sequences 992bb471:5:21 and 992bb471:5:24 have null resources).

Support: static_supported; confidence: low. Cause event candidates: e01, e02.

Features: G100, G053. Controller/resource candidates: 3c2f5ed5:29:53.

Alternatives: Player entry into a volume such as tv_hangar1 (G100) triggered the line.; An encounter-death count from the garage group triggered it.

Evidence needed: Native objective-state logs or a replay where the player enters the garage without killing the last Dreg.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e09

Crossing into a named location region labelled Dock 13 produced the HUD location banner.

Support: unresolved; confidence: low. Cause event candidates: e06.

Features: none. Controller/resource candidates: none.

Alternatives: The banner may be tied to bubble 13 activation rather than a separate region volume.

Evidence needed: The location-name volume source or bubble-transition telemetry.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e10, e11, e12

Fallen pre-placed or activated in the Dock 13 offices when the player reached the hangar approach (pt_hangar1 or pt_main_room sensors).

Support: static_supported; confidence: low. Cause event candidates: e06.

Features: G100, G045. Controller/resource candidates: 3c2f5ed5:29:53, 062dd95d:29:16.

Alternatives: These were stragglers from the garage group.; They were ambient placements with no trigger.

Evidence needed: Spawn timestamps compared with player-volume entry times for G100/G045.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e15, e16, e17

The player reached the hangar opening with the ship in sight. Entering the obj_m0_m04a player trigger (G065, 992bb471:29:41) completed FIND THE SHIP, which played seq_d_o5_20 (3c2f5ed5:5:31) and started obj_m0_m04b (CLEAR OUT THE FALLEN, tied to the G062 volume).

Support: static_supported; confidence: medium. Cause event candidates: e14.

Features: G065, G054, G062, G101, G046. Controller/resource candidates: 992bb471:29:41, 3c2f5ed5:29:54, 062dd95d:29:17.

Alternatives: pt_hangar2 (G101) or pt_fallen_ship (G046) sensors started the dialogue and the Captain encounter independently of the objective.; The Captain was already active before the player saw him.

Evidence needed: Objective completion and dialogue start timestamps relative to player XYZ crossing G065, G101 and G046.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e21, e22, e23

Reinforcement waves (Shanks, extra Vandals) were released mid-fight by pt_fallen_backup or pt_grenade_reinforce sensors, or by an encounter death count.

Support: static_supported; confidence: low. Cause event candidates: e19, e20.

Features: G047, G044. Controller/resource candidates: 062dd95d:29:18, 062dd95d:29:15.

Alternatives: All enemies were present from the start and only came into view later.

Evidence needed: Actor spawn logs and player position relative to G047/G044 at 745–755.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e26, e27, e28

Killing the remaining hangar Fallen completed obj_m0_m04b (completion sequence 992bb471:5:28). This played seq_d_o5_30 (3c2f5ed5:5:32) and then transitioned to the ship cinematic or the m05 step (obj_placement_m0_m05, G139).

Support: static_supported; confidence: medium. Cause event candidates: e24, e25.

Features: G062, G139, G137. Controller/resource candidates: none.

Alternatives: The player's proximity to the ship (G139 or G054 area) triggered the line or the cinematic after the clear.; A timer after the clear.

Evidence needed: An objective-completion event timestamp and whether the cinematic waits for a player position or interaction.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 07: effects e23

The white flash at 765 may be the Devil Captain's death or shield break.

Support: unresolved; confidence: low. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: Player grenade or ability.; Shank explosion.

Evidence needed: A higher frame rate or a kill feed for 763–768.

[Unmodified source](../../candidates/opus-guardian-07-full-combined/answer.json)

### Chunk 08: effects e01, e02

Completing the hangar clear objective (obj_m0_m04b, 992bb471 completion sequence index 28), together with the Ghost line from the previous chunk, moved the mission to the phase04 outro. That phase plays pf_105_cto._cinematic (992bb471:6:29), scoped to bubble 13 at state 439d9d22 index 1.

Support: static_supported; confidence: medium. Cause event candidates: unresolved.

Features: G062, G052. Controller/resource candidates: 992bb471:5:28, 992bb471:6:29.

Alternatives: Player proximity to the ship or the tv_hangar2 (G101) or tv_fallen_ship (G046) volumes triggered the cinematic after the clear.; A timer after the Ghost line started it.

Evidence needed: Encounter edges linking obj_m0_m04b completion, or the phase change to 439d9d22, to cinematic 992bb471:6:29. The supplied edge list does not contain them (only one edge), and the binding's sensor reference is self-referential.

[Unmodified source](../../candidates/opus-guardian-08-full-combined/answer.json)

### Chunk 08: effects e06, e07, e08, e09

The Ghost's scan and repair effect at 800–810 is shown in the authored sequence before the ship's lights, engines and lift-off. This ordering is part of the cutscene's own timeline, not a gameplay trigger.

Support: observation_only; confidence: high. Cause event candidates: e04.

Features: G137. Controller/resource candidates: none.

Alternatives: All of it is one prerendered or authored cinematic with no runtime causality.

Evidence needed: Cinematic resource timeline. No subtitle metadata for these lines was found in sequence-metadata.json.

[Unmodified source](../../candidates/opus-guardian-08-full-combined/answer.json)

### Chunk 08: effects e18, e19, e20, e22

The outro cinematic finishing completes the activity, which brings up the Advancement and Activity Rewards screens and the Arcadia Class Jumpship reward.

Support: observation_only; confidence: medium. Cause event candidates: e17.

Features: none. Controller/resource candidates: 992bb471:6:29.

Alternatives: Activity completion was flagged at the start of the cinematic, and the rewards screens simply wait for playback to end.

Evidence needed: An activity-complete event or controller record. None was found under 'complete' or 'outro' except the cinematic controller.

[Unmodified source](../../candidates/opus-guardian-08-full-combined/answer.json)

### Chunk 08: effects e22

Holding CONTINUE on the rewards screen (ring fills 889–892) dismissed the summary and started the load out.

Support: observation_only; confidence: medium. Cause event candidates: e21.

Features: none. Controller/resource candidates: none.

Alternatives: An automatic timeout advanced the screen.

Evidence needed: Controller input log.

[Unmodified source](../../candidates/opus-guardian-08-full-combined/answer.json)

### Chunk 09: effects e03, e04

The Arcadia Class Jumpship reward granted at mission completion is shown as an inventory notification once the rewards screen is dismissed.

Support: observation_only; confidence: medium. Cause event candidates: e01.

Features: none. Controller/resource candidates: none.

Alternatives: The grant happened earlier (at completion) and the notification is just deferred UI; The notification is triggered by the inventory sync during the load

Evidence needed: Server reward or inventory transaction timestamps compared with the UI notification time.

[Unmodified source](../../candidates/opus-guardian-09-full-combined/answer.json)

### Chunk 09: effects e06, e07, e08, e09, e10, e11, e12, e13, e15, e16, e17, e18, e19, e20, e21, e22, e23

The destination transition after the first mission plays a scripted first-arrival Tower cinematic. It is triggered by loading into the Tower destination, or by a first-visit flag, rather than by any controller in the guardian mission package.

Support: unresolved; confidence: medium. Cause event candidates: e02, e05.

Features: none. Controller/resource candidates: none.

Alternatives: Part of the mission's own outro sequence chain that continues across the load; An activity-transition video that plays whatever the destination flags are

Evidence needed: Tower destination package or sequence data, plus a capture of a second Tower load to see whether the cinematic repeats. The supplied guardian sequence metadata contains none of these subtitle strings.

[Unmodified source](../../candidates/opus-guardian-09-full-combined/answer.json)

### Chunk 09: effects e14

Streaming or a transition between two cinematic segments (the flight segment and the arrival segment) shows the generic loading glyph.

Support: observation_only; confidence: low. Cause event candidates: e13.

Features: none. Controller/resource candidates: none.

Alternatives: A real map load of the Tower happening between segments; A deliberate cut to black in the authored sequence with the glyph added by the platform

Evidence needed: Engine load or log timing, or a capture on faster storage, to see whether the gap gets shorter.

[Unmodified source](../../candidates/opus-guardian-09-full-combined/answer.json)

### Chunk 09: effects e25

The end of the arrival cinematic hands control to the load of the playable Tower space.

Support: observation_only; confidence: medium. Cause event candidates: e24.

Features: none. Controller/resource candidates: none.

Alternatives: Orbit or another destination load instead of the Tower

Evidence needed: Frames after 1009 showing the arrival scene.

[Unmodified source](../../candidates/opus-guardian-09-full-combined/answer.json)

### Chunk 10: effects e04, e07

The end of the arrival cinematic hands off to a load of the Tower social destination, which ends the mission activity's presentation.

Support: observation_only; confidence: medium. Cause event candidates: e03.

Features: none. Controller/resource candidates: none.

Alternatives: The Tower was already the destination, and the cinematic played during the load.; A session or instance join (with other players present) extended the black screen.

Evidence needed: Client or server destination-transition logs, or sequence metadata linking the outro to a Tower destination load. None is supplied.

[Unmodified source](../../candidates/opus-guardian-10-full-combined/answer.json)

### Chunk 10: effects e05, e06

The quest 'A Titan Rises' advances to step 2, 'Speak to Zavala'. The step advance is caused by completing the guardian mission or by arriving at the Tower, and the client shows it during loading.

Support: unresolved; confidence: medium. Cause event candidates: e03, e04.

Features: none. Controller/resource candidates: none.

Alternatives: The quest was granted (step 1 auto-completed) at activity completion earlier, and the notice was queued until the UI was free.; The step advance is triggered by entering the Tower destination, not by mission completion.

Evidence needed: Quest and progression definitions linking the step advance to a mission-complete or destination-enter event, plus server timestamps. The supplied package has no Tower or quest records.

[Unmodified source](../../candidates/opus-guardian-10-full-combined/answer.json)

### Chunk 10: effects e09

Spawning into Tower Plaza triggers the region banner and activates the waypoint for the active quest step.

Support: observation_only; confidence: medium. Cause event candidates: e08, e06.

Features: none. Controller/resource candidates: none.

Alternatives: The banner is triggered by entering a plaza region volume at the spawn point, not by the spawn itself.

Evidence needed: Tower destination region volumes and spawn points. Not supplied.

[Unmodified source](../../candidates/opus-guardian-10-full-combined/answer.json)

### Chunk 10: effects e11, e12, e13, e14

The player follows the 'Speak to Zavala' waypoint toward the Hall of Guardians entrance.

Support: observation_only; confidence: medium. Cause event candidates: e06, e09.

Features: none. Controller/resource candidates: none.

Alternatives: Free exploration that happens to head the same way.

Evidence needed: The next chunk, showing whether the player enters the hall and interacts with Zavala.

[Unmodified source](../../candidates/opus-guardian-10-full-combined/answer.json)

### Chunk 11: effects e14, e15

The player presses Approach on Zavala, which opens his vendor screen with the 'Speak to Zavala' quest step.

Support: observation_only; confidence: high. Cause event candidates: e13.

Features: none. Controller/resource candidates: none.

Alternatives: Proximity-triggered vendor open (unlikely given the explicit prompt).

Evidence needed: Input capture or a controller-button overlay.

[Unmodified source](../../candidates/opus-guardian-11-full-combined/answer.json)

### Chunk 11: effects e16, e17

Pressing CONTINUE completes 'Speak to Zavala' and advances 'A Titan Rises' to step 3. Acquiring the Titan's Field Issue grants Scoutmail and 50 glimmer.

Support: observation_only; confidence: high. Cause event candidates: e15.

Features: none. Controller/resource candidates: none.

Alternatives: None listed.

Evidence needed: Server quest-step logs.

[Unmodified source](../../candidates/opus-guardian-11-full-combined/answer.json)

### Chunk 11: effects e18, e19, e20

Collecting the cache advances 'A Titan Rises' to step 4 (Equip Armor) and offers or grants the follow-on quests: Variations on a Theme / Shadow Thief Strike, Legend of the Titan / Early Days, and Vanguard Elite.

Support: observation_only; confidence: medium. Cause event candidates: e17.

Features: none. Controller/resource candidates: none.

Alternatives: The quests are granted by reaching the Tower or vendor rank rather than by the cache acquisition.; The player pressed Accept on each quest card; this is not visible.

Evidence needed: Inventory and quest-state deltas with timestamps, plus a visible button press on Accept Quest.

[Unmodified source](../../candidates/opus-guardian-11-full-combined/answer.json)

### Chunk 11: effects e12

The waypoint carried from the plaza (the 'Speak to Zavala' objective) guides the route through the Shaxx hall to Zavala.

Support: observation_only; confidence: medium. Cause event candidates: unresolved.

Features: none. Controller/resource candidates: none.

Alternatives: The player knew the route independently.

Evidence needed: Objective marker binding data for the Tower.

[Unmodified source](../../candidates/opus-guardian-11-full-combined/answer.json)

### Chunk 12: effects e06, e08

Equipping Scoutmail completed A Titan Rises step 4 (Equip Armor), which advanced it to step 5 (Requisition Weapon).

Support: observation_only; confidence: medium. Cause event candidates: e05, e06.

Features: none. Controller/resource candidates: none.

Alternatives: The step-5 toast came about 12 s later; the quest may have been checked only when a menu changed (opening the subclass screen) rather than at the moment of equipping.; The toasts may just have been queued behind the Variations on a Theme, Shadow Thief and Vanguard Elite notifications.

Evidence needed: Quest progress or inventory event timestamps from the server or log.

[Unmodified source](../../candidates/opus-guardian-12-full-combined/answer.json)

### Chunk 12: effects e17

Acquiring Psi Umbra I from Banshee's quest card completed step 5 and gave step 6 (Equip Weapon).

Support: observation_only; confidence: high. Cause event candidates: e15, e16.

Features: none. Controller/resource candidates: none.

Alternatives: Closing the vendor screen, rather than the acquisition itself, triggered the step update.

Evidence needed: An event log showing the time of the item grant versus the quest step change.

[Unmodified source](../../candidates/opus-guardian-12-full-combined/answer.json)

### Chunk 12: effects e19

Equipping Psi Umbra I in the primary slot completed step 6 and gave step 7 (Retrieve Your Ship, Amanda Holliday).

Support: observation_only; confidence: high. Cause event candidates: e18.

Features: none. Controller/resource candidates: none.

Alternatives: None listed.

Evidence needed: Equip and quest event timestamps.

[Unmodified source](../../candidates/opus-guardian-12-full-combined/answer.json)

### Chunk 12: effects e14

An Approach interaction with Banshee-44 opened the vendor screen holding the quest's weapon choice.

Support: observation_only; confidence: high. Cause event candidates: e13.

Features: none. Controller/resource candidates: none.

Alternatives: None listed.

Evidence needed: An input log.

[Unmodified source](../../candidates/opus-guardian-12-full-combined/answer.json)

### Chunk 13: effects e06, e07

Interacting with the Amanda Holliday vendor while the 'Retrieve Your Ship' step was active completed that step and the A Titan Rises quest, and showed the Claim Your Ship reward.

Support: observation_only; confidence: high. Cause event candidates: e04, e05.

Features: none. Controller/resource candidates: none.

Alternatives: Completion could have been triggered by entering the hangar or getting near Holliday, with the screen only displaying it.

Evidence needed: Quest-system logs, or a capture of whether the step completed before the vendor screen opened.

[Unmodified source](../../candidates/opus-guardian-13-full-combined/answer.json)

### Chunk 13: effects e09, e10

Acquiring the Arcadia Class Jumpship reward granted the item and started the 'Nothing Left but the Fall' quest at step 1, Talk to Zavala.

Support: observation_only; confidence: medium. Cause event candidates: e08.

Features: none. Controller/resource candidates: none.

Alternatives: The next quest could have been granted when A Titan Rises completed, independent of claiming the reward.

Evidence needed: A capture where the player declines or delays the reward, or quest-grant definitions.

[Unmodified source](../../candidates/opus-guardian-13-full-combined/answer.json)

### Chunk 13: effects e21, e22, e23

Using the Approach interaction on Zavala opened the vendor screen with the Talk to Zavala quest dialog. Pressing CONTINUE then advanced the quest to step 2, Restoration.

Support: observation_only; confidence: high. Cause event candidates: e19, e20.

Features: none. Controller/resource candidates: none.

Alternatives: None listed.

Evidence needed: A frame showing the input. The sequence is otherwise clear.

[Unmodified source](../../candidates/opus-guardian-13-full-combined/answer.json)

### Chunk 13: effects e24

Experience from completing the Talk to Zavala step, together with earlier XP, took the player from level 2 to level 3.

Support: observation_only; confidence: medium. Cause event candidates: e22.

Features: none. Controller/resource candidates: none.

Alternatives: XP from earlier quest completions (Retrieve Your Ship) could have been applied late.; The XP threshold could have been crossed by any accrual in this window.

Evidence needed: XP bar values before and after 1374, or reward definitions for the quest step.

[Unmodified source](../../candidates/opus-guardian-13-full-combined/answer.json)

### Chunk 13: effects e28

Completing A Titan Rises at the Holliday screen granted the follow-up quest 'Legend of the Titan' (Early Days: reach level 4).

Support: unresolved; confidence: low. Cause event candidates: e06.

Features: none. Controller/resource candidates: none.

Alternatives: It could have been granted at level-up, or at any point not shown on screen.

Evidence needed: A quest log viewed between 1318 and 1376, or the grant toast.

[Unmodified source](../../candidates/opus-guardian-13-full-combined/answer.json)

### Chunk 14: effects e13

The player held Y on the Nav Mode 'GO TO ORBIT' prompt, which started the fade from the Tower to orbit.

Support: observation_only; confidence: medium. Cause event candidates: e11, e12.

Features: none. Controller/resource candidates: none.

Alternatives: A video edit or cut in the recording; Some other fade, such as a disconnect or a menu-driven travel

Evidence needed: Frames after 1413 that show the orbit/ship loading or the Director, or higher-resolution frames confirming the Y hold ring fills to completion.

[Unmodified source](../../candidates/opus-guardian-14-full-combined/answer.json)

### Chunk 14: effects e11

The tracked-items panel reads 'No Tracked Items' because the player never pressed Track on the Restoration quest step, despite viewing it at 1393–1394.

Support: observation_only; confidence: low. Cause event candidates: e03.

Features: none. Controller/resource candidates: none.

Alternatives: Quests may need explicit tracking regardless, while the step remains active server-side; The panel may only list bounties or explicitly tracked items

Evidence needed: An input log, or a frame showing the Track prompt being pressed and the panel's state afterward.

[Unmodified source](../../candidates/opus-guardian-14-full-combined/answer.json)

### Chunk 14: effects e07, e08

The ship tooltip offers a 'Preview' option, and selecting it opens the 3D inspect screen. The Arcadia ship was granted earlier, as the previous chunk showed after the mission and quest completion.

Support: observation_only; confidence: high. Cause event candidates: e06.

Features: none. Controller/resource candidates: none.

Alternatives: None listed.

Evidence needed: Not needed for the UI flow. Exactly when the ship was granted lies outside this interval.

[Unmodified source](../../candidates/opus-guardian-14-full-combined/answer.json)

