# Event and causal narrative

Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.

[Movement narrative](movement.md) · [Actual task](TASK.md)

| Video time | Kind | Model observation | Evidence frames |
| --- | --- | --- | --- |
| [06:30–06:31](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=390s) (e01) | movement | First-person, no weapon in hand. The player walks across a snowy concrete ledge next to a rust-coloured building and climbs a short metal stair. A green door has fallen onto the stair, and the doorway above it leads into the building. Uncertainty: Exterior vs. interior is judged from snow and daylight only; Earlier route not in interval | 390, 391 |
| [06:32–06:35](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=392s) (e02) | movement | The player goes through the doorway and up dim, narrow, debris-covered concrete stairwells inside the wall structure. The only HUD element is the small top-left marker. Uncertainty: Frame 394 is heavily washed out by haze/light | 392, 393, 394, 395 |
| [06:36–06:40](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=396s) (e03) | dialogue_subtitle | The GHOST speaker icon appears at top right. A subtitle has the Ghost saying it must find the player a weapon before the Fallen find them. The player keeps climbing dark stairs and comes out onto a catwalk in a large orange-lit interior with slanted broken windows. Uncertainty: Text matches sequence seq_d_o2_10 (3c2f5ed5:5:9, resource 80cb9169, 4.7 s), but the producer that started it is not shown; No audio | 396, 397, 398, 399, 400 |
| [06:41–06:41](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=401s) (e04) | objective | Objective 'FIND A WEAPON' (with 'for details') appears at upper left, along with a diamond waypoint ahead on the catwalk. Uncertainty: It is not visible whether the objective was granted exactly at 401 or only displayed then | 401 |
| [06:42–06:42](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=402s) (e05) | environment | The scene goes nearly black on a catwalk under a truss ceiling. A circular tracker/radar now shows at top left (only a small marker before this). The waypoint is still visible. Uncertainty: Darkness could come from geometry/lighting or a scripted light change | 402 |
| [06:43–06:46](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=403s) (e07) | dialogue_subtitle | Subtitle: the Ghost warns quietly that 'they' are right above the player. Uncertainty: Text matches seq_d_o2_20 (3c2f5ed5:5:10, 80cb9169+1 = 80cb916a, 2.68 s). Producer not shown; No enemy is visible above | 403, 404, 405, 406 |
| [06:43–07:15](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=403s) (e06) | environment | A flashlight-style circular vignette lights the centre of the view and blacks out the edges. It lasts until about 435. At 403 a bright point light is visible at lower left. Uncertainty: Could be the player flashlight, Ghost light, or a post effect | 403, 404, 410, 420, 430, 435 |
| [06:44–06:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=404s) (e08) | environment | Location banner 'THE BREACH / OLD RUSSIA, EARTH' at lower left. It fades out around 412. Uncertainty: Banner timing need not equal crossing into a native bubble | 404, 405, 406, 408, 411, 412 |
| [06:45–06:51](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=405s) (e09) | movement | The player crosses the dark catwalk, turns and climbs a wide metal staircase between X-braced steel panels, and reaches an upper landing. A red lantern/candle and debris sit on a grated floor there. | 405, 406, 407, 408, 409, 410, 411 |
| [06:46–06:49](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=406s) (e10) | enemy_appearance | A red wedge shows on the tracker's upper edge while the player climbs the stairs. This means a hostile was detected ahead/above, but no enemy model is visible. Uncertainty: The tracker wedge is not a spawn; Whether the enemies are the 'above us' Fallen is inferred | 406, 407, 408, 409 |
| [06:50–06:50](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=410s) (e11) | environment | Horizontal red light beams cross the frame at the stair top, near the red lantern. Uncertainty: Could be laser sights, a lighting effect or a lens artifact | 410 |
| [06:52–06:53](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=412s) (e12) | cinematic | The player steps onto a grated platform with railings facing a dark void, with the waypoint diamond on the railing. At 413 a blue nebula-like glow appears at left and a horizontal lens streak crosses the screen; the Ghost begins to manifest. Uncertainty: Whether this is a scripted performance or free-roam with an effect is unclear; HUD remains | 412, 413 |
| [06:54–07:01](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=414s) (e13) | dialogue_subtitle | The Ghost appears as a glowing blue orb with a wide blue lens-flare band. Subtitle: Fallen thrive in the dark and the player needs more light, so the Ghost will see what it can do. The orb drifts while the player looks up at trusses and a red diagonal pipe. Uncertainty: Matches seq_d_o2_40 (3c2f5ed5:5:14, 80cb916e, 7.84 s) | 414, 415, 416, 417, 418, 419, 420, 421 |
| [07:02–07:11](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=422s) (e14) | dialogue_subtitle | New subtitle (cross-fading with the previous one at 422): the Ghost remarks on another hardened military system and centuries of entropy working against it. The Ghost orb moves up and away along a gantry/catwalk structure. By 427 the Ghost has left view and the scene is very dark; the player pans across railings and grates. Uncertainty: Matches the first one-shot of resource 80cb916f, which is bound to both seq_d_o2_50 (3c2f5ed5:5:15) and seq_d_o2_60 (3c2f5ed5:5:16). It is unclear which controller played | 422, 423, 424, 425, 426, 427, 428, 429, 430, 431 |
| [07:12–07:15](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=432s) (e15) | environment | Lighting changes. At 432 the frame is near-black. At 433–435 shafts of light and a row of lit lamps show along an elevated gantry, which was unlit in the earlier views of this structure (426). The vignette is still present. Uncertainty: Lamps 'turning on' is inferred from comparing camera angles that differ; Lights could have been on but out of view | 426, 432, 433, 434, 435 |
| [07:16–07:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=436s) (e16) | dialogue_subtitle | The vignette is gone and the large hall is lit. Subtitle: the Ghost exclaims that they are coming for the player. Uncertainty: Text exists both as the 10.4 s delayed one-shot inside 80cb916f and as seq_d_o2_70 (3c2f5ed5:5:17, 80cb9170). If 80cb916f started at about 422, the delayed one-shot would fire at about 432.4, but the subtitle first shows at 436 | 436, 437 |
| [07:18–07:20](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=438s) (e17) | movement | The Ghost orb leads the player across the lit hall floor past a green girder toward a lit window/opening. The tracker shows red hostile wedges on its left side. Uncertainty: No enemy models visible | 438, 439, 440 |
| [07:20–07:22](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=440s) (e18) | dialogue_subtitle | Subtitle: the Ghost has found a rifle and tells the player to grab it. The Ghost hovers beside a grey metal crate on a lit ledge. Uncertainty: Matches seq_d_o2_80 (3c2f5ed5:5:18, 80cb9171) | 440, 441, 442 |
| [07:21–07:23](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=441s) (e19) | objective | The objective changes to 'GRAB THE RIFLE'. The player approaches the grey crate with debris around it. Uncertainty: No pickup prompt seen in the sampled frames | 441, 442, 443 |
| [07:23–07:25](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=443s) (e20) | interaction | The rifle is acquired. At 444 the HUD shows a primary-weapon icon with ammo 25 / reserve 184 and a pickup icon at right. At 445 a pickup notice reads 'Khvostov 7G-02', and the rifle is drawn with a materialise effect. Uncertainty: The interaction happened between frames 443 and 444; the button press itself was not sampled | 443, 444, 445, 446 |
| [07:26–07:27](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=446s) (e21) | movement | With the rifle, the player moves through a dim, cluttered service area with pipes and panel crates toward a lit corridor. | 446, 447 |
| [07:28–07:35](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=448s) (e22) | objective | New objective 'FIGHT THROUGH THE WALL', with a waypoint far down a long corridor. Subtitles: 448–450, the Ghost hopes the player knows how to use the weapon; 452–454, eyes forward and watch the tracker. Orange flashes/streaks show down the corridor (447, 450–452) while the ammo counter stays at 25. Uncertainty: Subtitles match seq_d_o2_90 (3c2f5ed5:5:19) and one of three alternate one-shots in seq_d_o2_95 (3c2f5ed5:5:20); The orange streaks may be incoming fire or ambient sparks; the player is not firing | 448, 449, 450, 451, 452, 453, 454, 455 |
| [07:36–07:37](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=456s) (e23) | movement | The player enters a corridor overgrown with roots/vines, with green pipe bundles along the walls and a lit doorway ahead. A red tracker wedge appears at 457. | 456, 457 |
| [07:38–07:43](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=458s) (e24) | combat | First firefight. The player aims down sights at a 'Dreg' (nameplate and health bar) at the corridor end and fires (ammo 24→19→13→8). At 460 a second named target is hit; its name is unreadable. At 461 another Dreg appears at right. At 462 a further target is engaged (name unreadable). By 463 the player lowers or swings the weapon, and XP/score pop-ups (+55) show. Uncertainty: The number of enemies killed is not certain; first sighting is not a spawn; Names at 460/462 unreadable | 458, 459, 460, 461, 462, 463 |
| [07:41–07:51](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=461s) (e25) | environment | A white horizontal bar shows at top centre of the HUD from 461 to about 471, then disappears. Uncertainty: Purpose unknown (encounter, progression or other HUD element) | 461, 462, 465, 468, 470, 471 |
| [07:44–07:45](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=464s) (e26) | interaction | Ammo reserve goes up 184→266→293, with pop-ups +105 and +132. Reload is complete (25 in the magazine), suggesting ammo pickups from fallen enemies. Uncertainty: The pickup itself is not seen; the source is inferred | 464, 465 |
| [07:46–07:50](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=466s) (e27) | movement | The player crosses a teal/orange-walled room with yellow pressurised tanks and keeps going toward a larger hall. At 470 there is an orange glow/flash near a box at the far end. Uncertainty: The 470 flash may be an enemy or a light | 466, 467, 468, 469, 470 |
| [07:51–07:53](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=471s) (e28) | combat | A close-quarters engagement: a red-tinted figure at the lower-right edge at 471; at 472 a melee strike with damage number 101; at 473 a +20 pop-up and sparks. Uncertainty: The melee target is not clearly visible; a kill is inferred from the score pop-up only | 471, 472, 473 |
| [07:54–07:59](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=474s) (e29) | movement | The player explores a large hazy industrial hall with green steel girders, grated floors, a small cabin and debris, and turns toward a stacked yellow crate column. | 474, 475, 476, 477, 478, 479 |
| [08:00–08:12](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=480s) (e30) | combat | Second firefight in an area with sparking hanging cables and yellow crates. The tracker shows red at 480. A Dreg is targeted and shot from 481 to 485 (ammo 22→9, damage numbers such as 22), with a hit marker at 485. More hits follow at 486. A Fallen body lies on the floor at 487. Another target is engaged at 489 (name unreadable, ammo down to 1). At 490 a blue arc leaves the player's open hand (likely a grenade throw, damage 51). At 491 the player reloads (25/268), with +35 pop-ups. Uncertainty: The grenade is inferred from the hand gesture and blue arc; The total enemy count and whether all died are unknown | 480, 481, 482, 483, 484, 485, 486, 487, 488, 489, 490, 491, 492 |
| [08:13–08:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=493s) (e31) | dialogue_subtitle | Subtitle: the Ghost says there's more ahead and urges the player to keep it up. The player walks past a small cabin onto a long railed catwalk/bridge toward a tunnel draped in red cloth. Uncertainty: Matches seq_d_o3_10 (3c2f5ed5:5:21, 80cb9174); no static volume reference | 493, 494, 495, 496, 497 |
| [08:18–08:21](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=498s) (e32) | movement | The player crosses the catwalk under the red drapery toward a lit platform. At 501 a Fallen-style loot chest becomes visible ahead on a grated landing. | 498, 499, 500, 501 |
| [08:22–08:24](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=502s) (e33) | dialogue_subtitle | Subtitle: the Ghost identifies a loot cache and suggests looking inside. A 'Collect Loot' prompt (button icon) appears on the chest. The chest is decorated with skulls on poles. Uncertainty: Matches seq_d_o3_30 (3c2f5ed5:5:23, 80cb9176); The prompt alone is not the interaction | 502, 503, 504 |
| [08:25–08:26](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=505s) (e34) | interaction | The chest opens with a blue glow (+53 pop-up and a pickup icon at 505). At 506 the notice 'Preacher Mk. 20' appears with three blue pips. | 505, 506 |
| [08:27–08:29](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=507s) (e35) | interaction | The weapon HUD changes: two weapon icons, and a new weapon is drawn and loaded by hand with a shell. At 509 the magazine shows 1 while loading. The player turns away from the open chest toward the tunnel. Uncertainty: Weapon type is inferred from the shell-loading animation; no class label was read | 507, 508, 509 |

## Candidate causal relationships

These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.

### 1. Effects: e06

Entering tv_flashlight G090 (3c2f5ed5:58:76) drives seq_d_o2_30 (3c2f5ed5:5:11, no subtitle), which turns on the dark/flashlight effect

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e05. Features: G090. Controller/resource references: 3c2f5ed5:5:11.

Alternatives: Automatic flashlight in dark areas; Effect tied to the Ghost performance

Evidence needed: seq_d_o2_30 payload/events and a player position registered at 402–403

### 2. Effects: e07, e10

pt_fallen_above (3c2f5ed5:29:47, G089) fires and starts seq_fallen_above (3c2f5ed5:5:36) with Fallen at ap_fallen_above G076, and the Ghost line seq_d_o2_20

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e03. Features: G089, G076. Controller/resource references: 3c2f5ed5:29:47, 3c2f5ed5:5:36, 3c2f5ed5:5:10.

Alternatives: Dialogue chained after seq_d_o2_10 completes (396+4.7 s ≈ 400.7); Tracker wedge from unrelated pre-placed actors

Evidence needed: An authored edge from pt_fallen_above to seq_d_o2_20, and actor positions

### 3. Effects: e04

Activation of obj_get_weapon (992bb471:32:11) after seq_d_o2_10 or after obj_investigate_wall completes

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e03. Features: G056. Controller/resource references: 992bb471:32:11, 992bb471:5:12.

Alternatives: A different objective record whose text is 'FIND A WEAPON'

Evidence needed: Objective string mapping. The incoming-sequence bindings are null sentinels

### 4. Effects: e12, e13, e14

The player reaches the platform volumes pt_nux_ghost_light_up_start/continue (G016/G017) and the nux_ghost performance starts; the Ghost appears and seq_d_o2_40 then 80cb916f play

Model confidence: **low**; support label: `observation_only`.

Cause candidates: e09. Features: G016, G017. Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:40:125, 3c2f5ed5:5:14, 3c2f5ed5:5:15, 3c2f5ed5:5:16.

Alternatives: The waypoint/objective nav-point arrival triggers it; A timed chain after the stair climb

Evidence needed: Performance → sequence edges; whether seq_d_o2_50 or _60 was selected

### 5. Effects: e15, e16

The power cinematic pf_104a_pwr (992bb471:6:10), triggered by G068, restores the lights. The 10.4 s delayed 'coming for us' one-shot in 80cb916f, or seq_d_o2_70, follows

Model confidence: **low**; support label: `observation_only`.

Cause candidates: e14. Features: G068. Controller/resource references: 992bb471:29:37, 992bb471:6:10, 3c2f5ed5:5:17.

Alternatives: Lamps were always lit and newly visible; The line is from seq_d_o2_70 alone, started by the light-up completion

Evidence needed: Continuous video at 431–437; the cinematic payload; whether seq_d_o2_70 has a separate producer

### 6. Effects: e18, e19

The Ghost reaches the gun via pm_nux_ghost_light_up_fly_to_gun (fc0e45a3:28:123, G020), seq_d_o2_80 plays, and the objective updates to GRAB THE RIFLE

Model confidence: **low**; support label: `observation_only`.

Cause candidates: e17. Features: G020, G111. Controller/resource references: fc0e45a3:28:123, 3c2f5ed5:5:18.

Alternatives: The player enters obj_get_weapon trigger G070

Evidence needed: Occupancy-monitor subject (player or Ghost) and its edges

### 7. Effects: e20, e22

Weapon pickup completes obj_get_weapon; seq_d_o2_90 and then seq_d_o2_95 play and the next objective 'FIGHT THROUGH THE WALL' appears

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e19. Features: G070, G111. Controller/resource references: 992bb471:29:35, 992bb471:32:11, 992bb471:4:6, 3c2f5ed5:5:19, 3c2f5ed5:5:20.

Alternatives: The completion is tied to the G070 volume rather than the pickup

Evidence needed: The record for the 'fight through the wall' objective and the completion → next-objective link

### 8. Effects: e24

The player crossing pt_fallen_1b_spawn / pt_fallen_around_corner / pt_fallen_b_spawn spawns Dregs at ap_ambush_hallway

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e23. Features: G000, G091, G002, G079. Controller/resource references: fc0e45a3:29:108, 3c2f5ed5:29:48, fc0e45a3:29:109.

Alternatives: Pre-placed squad already present (the tracker shows red at 457 before contact)

Evidence needed: Squad spawn edges and registered position

### 9. Effects: e30

Arena/melee spawn triggers (pt_fallen_melee, pt_fallen_arena_spawn and nux variants) start the second fight in the cable/garage area

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e29. Features: G004, G005, G083, G085, G080. Controller/resource references: fc0e45a3:29:111, fc0e45a3:29:112, 3c2f5ed5:29:56, 3c2f5ed5:29:58.

Alternatives: Same squad continuing from the 470–473 contact

Evidence needed: Actor spawn records and player position

### 10. Effects: e31

Clearing the arena (squad death count) or entering tv_halfway G092 starts seq_d_o3_10

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e30. Features: G092. Controller/resource references: 3c2f5ed5:5:21.

Alternatives: Entering tv_bridge G006

Evidence needed: seq_d_o3_10 producer; only the volume-to-sequence links for o3_30/40/50 are statically known

### 11. Effects: e33

The player enters tv_lootcache G093 (3c2f5ed5:58:79), which is referenced by seq_d_o3_30, so the loot-cache line plays

Model confidence: **medium**; support label: `static_supported`.

Cause candidates: e32. Features: G093, G119. Controller/resource references: 3c2f5ed5:5:23.

Alternatives: A proximity/interaction-prompt-driven line

Evidence needed: Registered player XYZ at 501–502 and the reference semantics

### 12. Effects: e34, e35

Interaction with o_chest_primary_weapon (fc0e45a3:4:7) grants Preacher Mk. 20

Model confidence: **medium**; support label: `observation_only`.

Cause candidates: e33. Features: G119. Controller/resource references: fc0e45a3:4:7.

Alternatives: None listed.

Evidence needed: Chest loot table; frame of the button press

## Remaining unknowns

- Which controller (seq_d_o2_50 or seq_d_o2_60) played resource 80cb916f

- Whether 'They're coming for us!' came from the delayed one-shot in 80cb916f or from seq_d_o2_70

- Which objective record produces 'FIGHT THROUGH THE WALL'

- Purpose of the white top-centre HUD bar from 461 to 471

- Whether the light change at 433–434 is pf_104a_pwr power restoration

- Total enemy counts in the 458–463 and 480–492 fights

- Producers of seq_d_o2_10, _20, _40 and o3_10

