# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:35

Pre-core context. Up a short metal stair past a fallen green door panel, then up rubble stone stairs through a narrow hazy passage. With no weapon HUD, no objective and no radar, this is consistent with the first steps inside the Wall after the highway. Candidate authored entry volumes are clustered at x~304-330, y~-826..-794: G069 cosmo_m0_phase00_highway.tv_in_wall (map 14, 992bb471:58:70, watched by occupancy_monitor 992bb471:28:33 pm_in_wall), G104 tv_in_wall_2 (map -1, 3c2f5ed5:58:90, player_trigger 3c2f5ed5:29:46) and G107 tv_music_in_wall (map -1, 3c2f5ed5:58:93).

Proposed region: Wall interior entry (inferred, not a supplied alias); native map: None; confidence: low.

Source feature candidates: G069, G104, G107.
Controller/resource references: 992bb471:28:33, 3c2f5ed5:29:46.

Uncertainty: Footage cannot show whether the player is inside G069/G104 or still on the approach; Volume Z spans (2.8-23.8) are compatible with stair climbing but are not walkable floor; Bubble may still be 14 (highway) or already 3 (breach); the HUD gives no bubble indicator

## 06:36–06:42

Up further stone stairs into an orange-lit hall, then along a railed catwalk with slanted broken windows on the right, toward the waypoint diamond (first shown 401). Spatially this is the corridor between the in-wall entry volumes (x<=330) and the dark interior at x~327-384. It plausibly crosses the phase-00 objective player trigger G071 (map 14, 992bb471:58:77, x315-376, z4.8-18.8; player_trigger 992bb471:29:30), whose far edge (x375.8) almost coincides with the phase-00 nav point G057 (375.7,-796.6,13.4).

Proposed region: Wall interior, orange-lit catwalk hall (inferred); native map: None; confidence: low.

Source feature candidates: G071, G057.
Controller/resource references: 992bb471:29:30.

Uncertainty: Which waypoint the diamond marks (G057 phase-00 nav point vs G055 investigate-wall nav point) is unresolved; No registered camera pose

## 06:43–06:52

In darkness under a heavy vignette: along a railed catwalk, up a wide stair, past riveted cross-braced panel walls, to a landing with a red lantern, then out onto a dark grated platform with the waypoint on the railing ahead. 'Quiet. They're right above us' (403) and a red radar wedge at the top of the minimap (406-409) fit tv_fallen_above G089 (map -1 scope, 3c2f5ed5:58:75, x327-342, y-805..-792, z10.1-18.1; player_trigger 3c2f5ed5:29:47 pt_fallen_above). Its paired activity point G076 ap_fallen_above (339.0,-796.7,18.9) lies just above that volume's top. The climb at 406-410 would then continue upward and east toward tv_flashlight G090. Map-3 bubble volume G023 sov_breach (x310-431, y-803..-741) covers this whole stretch.

Proposed region: Breach interior, dark entry catwalks (inferred); native map: 3; confidence: low.

Source feature candidates: G089, G076, G023, G090.
Controller/resource references: 3c2f5ed5:29:47, 3c2f5ed5:5:36.

Uncertainty: Matching is by dialogue semantics and the AP height relation, not by registered position; G089's controllers are listed for many bubble scopes (map -1); the bubble for this playthrough is inferred as 3 only from G023 and the THE BREACH banner

## 06:53–07:12

The Ghost light appears at 413 and leads the player across dark railed catwalks under trusses and a large diagonal red pipe, then along orange-railed walkways in near-total darkness (427-432). The candidate authored chain runs west to east: G090 tv_flashlight (3c2f5ed5:58:76, x346-384, y-808.7..-788.4, z12-23; no controller in its map record); G019 tv_nux_first_fallen_wall_climb (fc0e45a3:58:176 / player_trigger fc0e45a3:29:122, x371.7-390.4); G016/G017 tv_nux_ghost_light_up_start/continue (fc0e45a3:29:120 / 29:121, x~388-394, y-791.7..-785.3); and G068 pf_104a_pwr._trigger[0] (992bb471:58:67 / player_trigger 992bb471:29:37, x387.9-393.2, y-785.8..-783.6, z17.5-25.5). Objects near the end of this stretch: G117 o_breach_gating_back and G118 o_breach_nut_back (390.4,-793,17.4).

Proposed region: Breach interior, dark catwalks before the power/light-up area (inferred); native map: 3; confidence: low.

Source feature candidates: G090, G019, G016, G017, G068, G117, G118.
Controller/resource references: fc0e45a3:29:122, fc0e45a3:29:120, fc0e45a3:29:121, 992bb471:29:37.

Uncertainty: Little visible geometry; turns and height changes cannot be read; No enemy wall-climb is visible despite G019's name; The ordering of G016/G017/G068 crossings is inferred from their adjacency only

## 07:13–07:23

A lit hall comes into view (433-435, vignette still present) with catwalk light strings, pink diagonal pipes and a green girder. The Ghost marker moves ahead (438-441) to an alcove with a window, and the player reaches a metal crate amid debris (442-443). This fits the Ghost fly-to-gun volume G020 tv_nux_ghost_light_up_fly_to_gun (fc0e45a3:58:177, x399.7-416.4, y-788.9..-776.4), monitored by occupancy_monitor fc0e45a3:28:123, and then the weapon objective volume G070 (992bb471:58:74, x402-416.4, y-805.8..-793; player_trigger 992bb471:29:35), which contains the weapon object origin G111 cosmo_m0_phase01_breach.o_weapon (410.6,-794.4,17.7; 992bb471:4:6) and the nav point G056 (410.8,-794.4,18.5). G088 tv_fallen_invaders (x404.4-415.3, y-795.8..-788.8) and G116 o_breach_gating_lights (410.1,-788.7,17.6) overlap the same spot.

Proposed region: Breach weapon alcove (inferred); native map: 3; confidence: medium.

Source feature candidates: G020, G070, G111, G056, G088, G116, G064.
Controller/resource references: fc0e45a3:28:123, 992bb471:29:35, 992bb471:4:6.

Uncertainty: The crate matched to G111 rests on the GRAB THE RIFLE objective, its waypoint and the pickup, not on registered position; G064 obj_investigate_wall trigger (x385-400) lies between G068 and G020 and may have been crossed unseen

## 07:24–07:35

From the crate down a long industrial corridor toward the far waypoint, through debris and a broken bulkhead with cross-bracing. In the static layout the only volume run leading on from the weapon area is a corridor band at y~-824..-811 extending east from x~397: G000 tv_fallen_1b_spawn (fc0e45a3:58:157 / 29:108, x397-428), G091 tv_fallen_around_corner (3c2f5ed5:58:77 / 29:48, x416.7-434.1) and G002 tv_fallen_b_spawn (fc0e45a3:29:109, x427.6-445). The objects G121/G122 o_floor_grate_1a/1b (422.1,-816,17.5), G120 o_device_invis_light (428.8,-813.8,21.8) and AP G079 ap_ambush_hallway (424.1,-814.4,17.5) also sit in that band.

Proposed region: Breach east corridor (inferred); native map: 3; confidence: low.

Source feature candidates: G000, G091, G002, G079, G120, G121, G122.
Controller/resource references: fc0e45a3:29:108, 3c2f5ed5:29:48, fc0e45a3:29:109.

Uncertainty: No visual landmark registers a specific volume; The waypoint likely targets the next objective's nav point (G058 obj_goto_graveyard, map 12) far beyond, so its bearing does not localize the player

## 07:36–07:42

Holding position in a vine- and pipe-overgrown corridor while firing on Dregs further down it. The candidate volumes, by corridor continuity, are G002 tv_fallen_b_spawn (x427.6-445) and G003 tv_fallen_c_spawn (fc0e45a3:58:160 / 29:110, x460.7-471.8) / G014 tv_fallen_vandal_fallback (fc0e45a3:29:118). AP G078 ap_fallen_around_corner (461.3,-813.1,17.6) is ahead in the same band.

Proposed region: Breach east corridor, vine section (inferred); native map: 3; confidence: low.

Source feature candidates: G002, G003, G014, G078.
Controller/resource references: fc0e45a3:29:109, fc0e45a3:29:110, fc0e45a3:29:118.

Uncertainty: Positioning by corridor continuity only

## 07:43–07:59

Forward past debris into a teal-and-orange striped corridor, past a row of yellow tanks, then into a big green-girder hall with grated floors, crates and small huts. Statically, the corridor continues to G004/G085 tv_fallen_melee(_nux) (x483.6-500.6, y-802.5..-778.1; fc0e45a3:29:111, 3c2f5ed5:29:58) and the arena spawn volumes G005/G083 (x501.6-519.8, y-823.9..-811.9; fc0e45a3:29:112, 3c2f5ed5:29:56). The large east hall is bounded by kill volumes G025/G022 (x476-700, y-864.7..-796.7, z<=11.4) and G026 (x578.8-700). These sit below a large-span area consistent with the grated floors seen.

Proposed region: Breach east hall (inferred); native map: 3; confidence: low.

Source feature candidates: G004, G085, G005, G083, G022, G025, G026.
Controller/resource references: fc0e45a3:29:111, 3c2f5ed5:29:58, fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: Kill volumes are not floor; their tops only suggest that a walkable level lies above z~11; Whether the tank corridor is inside G004/G085 is not verifiable

## 08:00–08:11

Fighting from cover beside a generator unit, facing stacked yellow crates across the hall. White hanging cable bundles are prominent overhead (480-490). The object origin G115 o_breach_cables (535.0,-815.8,28.2; fc0e45a3:4:3) and AP G080 ap_ambush_garage (527.2,-818.2,16.2) lie in this hall region, just east of the arena spawn volumes G005/G083.

Proposed region: Breach east hall, crate/cable area (inferred); native map: 3; confidence: low.

Source feature candidates: G115, G080, G005, G083.
Controller/resource references: fc0e45a3:4:3, fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: The cable correlation is visual-name only; G115's template appearance is not provided

## 08:12–08:17

Past huts and fallen panels onto a long, narrow grated catwalk heading toward a lit tunnel under red fabric. This fits G092 tv_halfway (3c2f5ed5:58:78, x527.4-538, y-779.6..-774.7, z12.8-33.8; no controller in its record) at the catwalk's near end, followed by G006 tv_bridge (fc0e45a3:58:163 / player_trigger fc0e45a3:29:113, x528.3-537.6, y-772.1..-749.8, z12-26). That is a narrow (~9 m) and long (~22 m) north-running volume matching the catwalk shape.

Proposed region: Breach bridge catwalk (inferred); native map: 3; confidence: medium.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: The shape match is suggestive, not a registration; The 'There's more ahead' subtitle at 493 coincides with the expected G092 crossing

## 08:18–08:29

Across the catwalk under the red canopy onto a platform with a lamp post and the skull-decorated Fallen cache. The player opens it, then turns right toward a dark doorway. The cache fits the object origin G119 o_chest_primary_weapon (534.9,-736.8,16.5; fc0e45a3:4:7) inside G093 tv_lootcache (3c2f5ed5:58:79, x506.2-543.9, y-746.7..-726.4, z12-23), directly north of G006 tv_bridge. The next volumes north are G094 tv_mine / G084 tv_mine_nux / G018 tv_tripmines (y-729..-708.7).

Proposed region: Breach loot-cache platform (inferred); native map: 3; confidence: medium.

Source feature candidates: G006, G093, G119, G094, G084, G018.
Controller/resource references: fc0e45a3:4:7, 3c2f5ed5:5:23.

Uncertainty: The object name 'primary_weapon' is only a hint; the granted item's slot is not established; Whether the right-hand doorway at 509 leads into G094 is unverified

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Breach loot-cache platform north of the bridge (inferred)",
  "map_bubble": 3,
  "visible_landmarks": [
    "opened skull-decorated Fallen loot cache",
    "grated platform with railings",
    "orange-lit area beyond",
    "lamp post",
    "dark doorway on the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "No registered pose",
    "Near object origin G119 o_chest_primary_weapon (534.9,-736.8,16.5) inside G093 tv_lootcache. This is an association, not the player's XYZ",
    "Map bubble 3 is inferred from feature scope and the THE BREACH banner"
  ]
}
```

