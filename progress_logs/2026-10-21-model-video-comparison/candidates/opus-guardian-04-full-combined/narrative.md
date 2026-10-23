# Event and causal narrative

Unmodified model observations are in [answer.json](answer.json). This readable view is not a verified trigger specification. Audio was not supplied; dialogue observations refer to visible subtitles. Review warnings and limitations are in the comparison report.

[Movement narrative](movement.md) · [Actual task](TASK.md)

| Video time | Kind | Model observation | Evidence frames |
| --- | --- | --- | --- |
| [06:30–06:32](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=390s) (e01) | movement | The player moves along a rusty exterior wall to a doorway. A green door lies collapsed on its steps (390–391). The player steps over it into a dark interior with pipes and an electrical box (392). No interaction prompt is visible. Uncertainty: Stepping over the fallen door looks like plain traversal. Nothing suggests a scripted interaction. | 390, 391, 392 |
| [06:33–06:35](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=393s) (e02) | movement | The player climbs a narrow interior stone or concrete stair. Frame 394 is a bright, washed-out haze. By 395 the player is in a tight stair corridor with an arm or hand close in view. Uncertainty: The haze at 394 may be an exposure change, a lit opening or a scripted effect. Its cause is unresolved. | 393, 394, 395 |
| [06:36–06:40](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=396s) (e03) | dialogue_subtitle | A Ghost subtitle appears with the GHOST HUD tag: the Ghost needs to find the player a weapon before the Fallen find them. The player keeps climbing past an opening that shows large yellow ducting (398). The player reaches a railed catwalk in a large hall with orange light and slanted lattice windows (399–400). Uncertainty: Static metadata maps this subtitle text to sequence seq_d_o2_10 (3c2f5ed5 family 5 index 9). The metadata says a subtitle hash does not prove which event started the line. | 396, 397, 398, 399, 400 |
| [06:41–06:42](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=401s) (e04) | objective | The objective panel 'FIND A WEAPON' ('for details') appears at upper left, with a white diamond waypoint straight ahead along the catwalk. By 402 the scene is much darker. Uncertainty: It is unclear whether the panel is new here or redisplayed. Objective controller cosmo_m0_phase01_breach.obj_get_weapon has incoming/completion sequences (992bb471 family 5 indices 12/13), but their exact start time is not established. | 401, 402 |
| [06:43–06:46](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=403s) (e05) | dialogue_subtitle | A Ghost subtitle warns that they must be quiet because the enemy is right above them. At the same moment a circular light vignette appears around the view and a radar circle appears at upper left. The catwalk leads past a cross-shaped truss to a landing with stairs. Uncertainty: The text matches seq_d_o2_20. The vignette is read as a Ghost or flashlight mode, and no enemy model is visible. | 403, 404, 405, 406 |
| [06:44–06:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=404s) (e06) | environment | A location banner 'THE BREACH' appears at lower left (404), with 'OLD RUSSIA, EARTH' added from 405. It fades by 412. Uncertainty: Banner timing need not match a bubble or volume crossing. | 404, 405, 406, 409, 411, 412 |
| [06:45–06:49](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=405s) (e07) | movement | The player crosses the landing, climbs a wooden-paneled stair (405–407), then tilts the view up at cross-braced steel framing and a vertical cylinder (408–409). The FIND A WEAPON panel is gone by 409. Uncertainty: The objective panel likely just timed out. No completion is shown. | 405, 406, 407, 408, 409 |
| [06:46–06:49](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=406s) (e08) | enemy_appearance | From 406 to 409 the radar shows a red wedge at its top, toward the front. No enemy model is visible. Uncertainty: A red wedge suggests a hostile contact, possibly the Fallen 'above' mentioned in dialogue. Its spawn time and position are unknown, and radar timing need not match spawning. | 406, 407, 408, 409 |
| [06:50–06:52](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=410s) (e09) | movement | Under the flashlight vignette, the player climbs a further short stair toward a doorway with a hanging cloth and a red flare or candle glow (410). The player steps onto a dark grated floor beside a red candle-like pot (411), then reaches a dark platform with railings. A white waypoint diamond is ahead and a small flame is at the right (412). Uncertainty: The red glow at 410–411 is a scene light (candle or flare), not an enemy. | 410, 411, 412 |
| [06:53–07:00](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=413s) (e10) | cinematic | A blue Ghost glow enters from the left (413) and floats in the dark ahead of the player with horizontal lens streaks, rising toward overhead steel trusses (414–420). A Ghost subtitle runs from 414 to 421: Fallen thrive in the dark and they need more light, so the Ghost will see what it can do. HUD stays visible and the player keeps control: the view pans and the radar stays visible. Uncertainty: Text matches seq_d_o2_40. The Ghost's flight path is scripted but its exact trajectory is not registered. | 413, 414, 415, 416, 417, 418, 419, 420 |
| [07:01–07:08](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=421s) (e11) | dialogue_subtitle | The Ghost keeps floating near a leaning red pipe and green girders, above railings and a flame light (421). Next subtitle: the Ghost complains about hardened military systems and centuries of decay working against it (422–430). The view follows the Ghost upward, then looks back down at orange railings in near-darkness (427–428). Uncertainty: Text maps to the shared resource 80cb916f used by seq_d_o2_50 and seq_d_o2_60. Which controller played it is unresolved. | 421, 422, 423, 424, 425, 426, 427, 428 |
| [07:09–07:12](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=429s) (e12) | waiting | The player looks around a dark area under the flashlight vignette: a dim stair or grate structure and small point lights (429–431), and a candle-lit corner at left (430). The GHOST HUD tag is gone by 431. Frame 432 is almost black except a pink-lit scaffold at the right. Uncertainty: The player may be waiting for the Ghost or just exploring. It is unknown where the Ghost is off-view. | 429, 430, 431, 432 |
| [07:13–07:15](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=433s) (e13) | environment | Lights come on. A shaft of light reveals a structure at 433. By 434–435 a row of lamps lights a long catwalk in a tall hall with leaning pink/red pipes and green girders, and the flashlight vignette fades. Uncertainty: This is consistent with the Ghost restoring power, but the switch-on itself is not seen, and the light change might be partly camera exposure. | 433, 434, 435 |
| [07:16–07:17](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=436s) (e14) | dialogue_subtitle | A Ghost subtitle warns that the enemy is coming for them. The player looks around the now-lit hall of leaning pipes and catwalks. No enemy is visible. Uncertainty: Text matches seq_d_o2_70 (and the shared 80cb916f resource). No enemy is in view, so the threat is only implied by dialogue. | 436, 437 |
| [07:18–07:20](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=438s) (e15) | cinematic | The blue Ghost glow moves past a green girder at floor level (438), then hovers beside an opening into a side room with a lit box or crate (439–440). Ghost subtitle: it has found a rifle and the player should grab it (440–442). Uncertainty: Text matches seq_d_o2_80. The Ghost's path from the hall to the crate is only partly visible. | 438, 439, 440 |
| [07:19–07:22](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=439s) (e16) | enemy_appearance | The radar shows a red wedge on its left/upper-left side from 439 to 442. No enemy model is visible. Uncertainty: A hostile is detected but not seen. It may be the 'coming for us' Fallen, or a contact already present before this point. | 439, 440, 441, 442 |
| [07:21–07:23](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=441s) (e17) | objective | The objective 'GRAB THE RIFLE' ('for details') appears (441–443). The player walks through the opening toward a metal crate in a cluttered room and closes in on it (443). Uncertainty: No pickup prompt is legible at 443. | 441, 442, 443 |
| [07:23–07:25](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=443s) (e18) | interaction | Between 443 and 444 the player gets the rifle. By 444 the HUD shows a weapon icon with 25 rounds and 184 reserve. At 445 a pickup notice reads 'Khvostov 7G-02' and the first-person rifle is shown (fully held by 446–447). At 444 an enemy-style skull diamond marker appears at the right edge, and the Ghost hovers ahead. Uncertainty: No interaction prompt or button press is visible. It could be a proximity pickup or a prompt that fell between samples.; The skull marker's meaning (kill objective or enemy indicator) is not certain. | 443, 444, 445, 446, 447 |
| [07:28–07:31](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=448s) (e19) | objective | The objective changes to 'FIGHT THROUGH THE WALL' with a waypoint down a long corridor. Ghost subtitle: it hopes the player knows how to use the weapon (448–450). Orange glows and sparks are ahead near the waypoint. A dark humanoid silhouette appears on the right wall at 449. Uncertainty: Text matches seq_d_o2_90.; The silhouette at 449 is most likely the player's own shadow but could be a Fallen. The orange glows could be fires, flares or enemy fire; the ammo count stays at 25, so the player is not firing. | 448, 449, 450, 451 |
| [07:32–07:34](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=452s) (e20) | dialogue_subtitle | Ghost subtitle: keep eyes forward and watch the tracker (452–454). The player moves through an industrial passage with cross bracing and a lit opening ahead. The objective panel is still shown. Uncertainty: Text matches seq_d_o2_95. | 452, 453, 454 |
| [07:35–07:37](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=455s) (e21) | movement | The player passes bracing into a corridor with hanging cables and roots, pipes along the walls and a lit gap at the end (455–457). At 457 the radar shows a red mark at its top. | 455, 456, 457 |
| [07:38–07:42](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=458s) (e22) | combat | Aiming down sights, the player engages a Fallen labeled 'Dreg' with a red health bar at the end of the cable corridor (458). Ammo falls 24→19→13→8 (459–461). At 461 a second Fallen with orange lights is visible at the right, and the target label then reads something like 'Vandal' (460/462, blurry). The magazine empties at 462 (red ammo indicator). Uncertainty: Enemy names after 'Dreg' are blurry, so 'Vandal' is low-confidence.; First visibility at 458 is not proof the enemy spawned then. | 458, 459, 460, 461, 462 |
| [07:42–07:44](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=462s) (e23) | combat | The player reloads with the weapon lowered (463–464). The reserve rises with '+105' (464), suggesting an ammo pickup. Small '+55' and '+35' score popups appear. Remains or debris lie at the corridor end. A white horizontal bar appears at top center from 461. Uncertainty: The popups suggest kills, but there is no clear visible death of every enemy. It is unknown what the top-center bar (461–471) shows. | 462, 463, 464 |
| [07:45–07:49](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=465s) (e24) | movement | The player advances into a room with teal and orange walls, debris and a fallen panel (465). The player passes a dark corridor toward a lit area with yellow gas cylinders on frames (466–469). Ammo is 25 with 293 reserve, the '+132' pickup notice is still visible, and the white top-center bar persists. | 465, 466, 467, 468, 469 |
| [07:50–07:53](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=470s) (e25) | combat | A figure with an orange glow, likely a Fallen, is beside a crate in a larger dim hall (470). The player swings a melee, showing a '101' damage number (472). A '+20' popup follows (473), consistent with a kill. Uncertainty: The identity of the figure at 470 and whether the melee target is the same actor are not certain. It is not visible whether the melee killed it. | 470, 471, 472, 473 |
| [07:53–08:00](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=473s) (e26) | movement | The player crosses a large girder hall with grated and plated floors, floodlights, railings and small huts (473–476). The player passes through a room of plywood debris (477–478) to a floor with stacked yellow crates in a wire cage (479–480). At 479–480 the radar shows red at its top. | 473, 474, 475, 476, 477, 478, 479, 480 |
| [08:01–08:07](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=481s) (e27) | combat | From cover behind crates and a console, the player fights Dregs in the crate area (481–486). Ammo goes 22→19→14→10→9, with damage numbers and '+20/+40' popups. A Dreg body lies on the floor at right (487). Uncertainty: The number of enemies is unknown. One body is visible, which is not proof that all members died. | 481, 482, 483, 484, 485, 486, 487 |
| [08:08–08:12](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=488s) (e28) | combat | A blue glow or projectile appears down the hall (488). The player fires at another target, possibly labeled 'Vandal' (489), and the magazine empties (ammo shows 1). The player reloads while a blue streak, likely enemy fire, passes left (490). A damage number '51' appears. Ammo is back to 25/268 with '+35' (491–492), and a red-bodied Fallen lies by crates at 492. Uncertainty: The blue streak may be enemy fire or an effect. The target label is blurry. | 488, 489, 490, 491, 492 |
| [08:13–08:14](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=493s) (e29) | dialogue_subtitle | Ghost subtitle: there is more ahead and the player should keep going. The view turns from the cleared crate area toward a passage with a red-lit glow and a floodlight. Uncertainty: Text matches seq_d_o3_10. It suggests, but does not prove, that this combat group was cleared. | 493, 494 |
| [08:15–08:21](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=495s) (e30) | movement | The player walks along a long railed grated catwalk under orange-red Fallen tarps and banners toward a floodlight (495–500). Steps lead up to a platform where a Fallen loot cache sits, with an orange spherical object beyond (501). | 495, 496, 497, 498, 499, 500, 501 |
| [08:22–08:24](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=502s) (e31) | dialogue_subtitle | The player walks up to a Fallen loot cache decorated with skulls on spikes. Ghost subtitle: it's a loot cache and they should see what's inside (502–504). The prompt 'Collect Loot' appears (503–504). Uncertainty: Text matches seq_d_o3_30. A prompt appearing does not by itself prove an interaction. | 502, 503, 504 |
| [08:25–08:26](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=505s) (e32) | interaction | The cache opens with a blue glow (505). Pickup notices show '+53' glimmer-style currency and the item 'Preacher Mk. 20' (505–509). Uncertainty: The opening implies the 'Collect Loot' action was used, but the button press is not visible. | 505, 506 |
| [08:27–08:29](https://www.youtube.com/watch?v=ZPjk3nulFu8&t=507s) (e33) | menu | The player switches to a different weapon: the HUD shows two weapon icons and a circular reticle. A white or gray weapon is brought up (507–508). At 509 the player turns left toward a grated passage while the weapon is still coming up. Uncertainty: It is not certain whether the drawn weapon is the newly found Preacher Mk. 20. The weapon class is not verified. | 507, 508, 509 |

## Candidate causal relationships

These are hypotheses. A source resource existing or referencing a volume does not prove the original server activation time.

### 1. Effects: e10, e11

Entering tv_nux_ghost_light_up_start (G016) or a neighbouring Ghost light-up volume triggers the Ghost light-up sequence and seq_d_o2_40, then seq_d_o2_50/60.

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e09. Features: G016, G017. Controller/resource references: 3c2f5ed5:5:14, 3c2f5ed5:5:15, 3c2f5ed5:5:16.

Alternatives: The light-up chained from the end of seq_d_o2_20 or an earlier volume such as tv_flashlight G090, not from G016.; A timer after the flashlight vignette started.

Evidence needed: A registered player position at 412–413, or decoded encounter-graph edges from G016/G017 to the seq_d_o2_40 controller.

### 2. Effects: e13

The Ghost restoring power (pf_104a_pwr trigger G068, possibly o_breach_gating_lights G116) switches on the hall lights after the light-up dialogue.

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e10, e11. Features: G068, G116. Controller/resource references: none.

Alternatives: A timed state change at the end of the Ghost dialogue sequence.; The player entering tv_nux_ghost_light_up_continue G017.

Evidence needed: Placement and sequence edges for G068/G116, and whether map -1 G068 belongs to the map-3 scope.

### 3. Effects: e14, e15, e17

After the lights come on, seq_d_o2_70 runs, then the Ghost flies to the gun (tv_nux_ghost_light_up_fly_to_gun G020) and seq_d_o2_80 plays. The objective advances to GRAB THE RIFLE.

Model confidence: **medium**; support label: `static_supported`.

Cause candidates: e13. Features: G020, G111. Controller/resource references: 3c2f5ed5:5:17, 3c2f5ed5:5:18, 992bb471:5:12.

Alternatives: Player entry into G020 triggers the fly-to-gun independently of the lights.

Evidence needed: Encounter-graph edges linking G020 to seq_d_o2_80 and to the obj_get_weapon incoming sequence. The player's position at 437–439.

### 4. Effects: e18, e19

Picking up the rifle (o_weapon G111 within the obj_get_weapon trigger G070) completes obj_get_weapon. Its completion sequence posts FIGHT THROUGH THE WALL and seq_d_o2_90, followed by seq_d_o2_95.

Model confidence: **medium**; support label: `static_supported`.

Cause candidates: e17. Features: G070, G111, G056. Controller/resource references: 992bb471:5:13, 3c2f5ed5:5:19, 3c2f5ed5:5:20.

Alternatives: The objective advances on entering the G070 volume rather than on pickup.; Dialogue follows the weapon-equip event with no objective controller involved.

Evidence needed: Frames between 443 and 444 at higher rate to see a prompt, and decoded completion conditions for obj_get_weapon.

### 5. Effects: e22

An ambush-hallway or around-corner Fallen spawn (seq_fallen_around_corner, seq_ambush_hallway, tv_fallen_b_spawn) triggered as the player advanced down the corridor after getting the rifle.

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e19, e21. Features: G091, G079, G002. Controller/resource references: 3c2f5ed5:5:38, 3c2f5ed5:5:40.

Alternatives: The Fallen were spawned earlier, as the radar wedges at 439–442 hint, and the player simply reached them.; The fallen_c_spawn/vandal volumes G003/G014 are the actual source.

Evidence needed: Spawn time from the native actor log and a registered player position when the radar first shows a contact.

### 6. Effects: e25

An authored close-range melee Fallen encounter (tv_fallen_melee G004 / G085).

Model confidence: **low**; support label: `unresolved`.

Cause candidates: e24. Features: G004, G085. Controller/resource references: none.

Alternatives: The player chose to melee a remaining enemy from the earlier group.

Evidence needed: Actor identity and spawn source for the enemy at 470, and the player's position relative to G004.

### 7. Effects: e27, e28

Arena or garage ambush spawn (tv_fallen_arena_spawn G005/G083, ap_ambush_garage G080, seq_ambush_garage) triggered on entering the crate hall.

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e26. Features: G005, G083, G080. Controller/resource references: 3c2f5ed5:5:41.

Alternatives: The enemies were spawned earlier by the corridor triggers and held position.

Evidence needed: Spawn timestamps and the volume entered at 478–480.

### 8. Effects: e29

Clearing the crate-hall combat group, or crossing tv_halfway G092, triggers seq_d_o3_10.

Model confidence: **low**; support label: `static_supported`.

Cause candidates: e28. Features: G092. Controller/resource references: 3c2f5ed5:5:21.

Alternatives: A volume trigger independent of kills.

Evidence needed: Whether seq_d_o3_10 is bound to an encounter-cleared condition or to G092 entry.

### 9. Effects: e31, e32

Entering tv_lootcache G093 plays seq_d_o3_30. The cache (o_chest_primary_weapon G119) gives the Preacher Mk. 20 when used.

Model confidence: **medium**; support label: `static_supported`.

Cause candidates: e30. Features: G093, G119, G006. Controller/resource references: 3c2f5ed5:5:23.

Alternatives: The line is triggered by looking at or getting near the cache rather than by volume entry.

Evidence needed: Encounter-graph edges between G093 and seq_d_o3_30, and the cache reward table.

## Remaining unknowns

- How the rifle pickup was triggered: proximity or prompt.

- What turned on the hall lights at 433–435 (G068/G116 or a timer).

- Which controller played the 'entropy' line (seq_d_o2_50 or seq_d_o2_60 share a resource).

- Spawn sources and times for the Dregs and Vandal-like enemies fought at 458–462, 470–472 and 481–492.

- What the white top-center bar visible from 461 to 471 represents.

- Whether the weapon drawn at 507–509 is the Preacher Mk. 20 and what class it is.

- Map scope of the map -1 features (G068, G089, G090, G091, G079, G080) relative to map 3.

