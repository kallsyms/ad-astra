# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:35

From a snowy exterior ledge, up a short stair over a fallen green door, through a doorway and up internal concrete stairwells.

Proposed region: Wall structure entry (Cosmodrome); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The in-wall volumes G069 (map 14), G104 and G107 (map -1) lie around x≈303–330, y≈-826..-794. That is plausible but not registered, so no association is claimed

## 06:36–06:42

Continues up dark stairs and comes out onto a long catwalk in a large interior with slanted windows. Then walks into a dark truss area with the waypoint ahead.

Proposed region: The Breach interior, early section; native map: 3; confidence: low.

Source feature candidates: G104, G089.
Controller/resource references: 3c2f5ed5:29:46, 3c2f5ed5:29:47.

Uncertainty: Based on sequence order (in_wall_2, then fallen_above) and timing of the 'right above us' line. No visual registration; G104/G089 are on map -1 (unresolved), with controller scopes listing bubble 3

## 06:43–06:51

Flashlight vignette on. Crosses the catwalk, climbs a wide metal stair between X-braced panels and reaches an upper landing with a red lantern.

Proposed region: The Breach (banner); native map: 3; confidence: low.

Source feature candidates: G090, G019.
Controller/resource references: 3c2f5ed5:5:11, fc0e45a3:29:122.

Uncertainty: G090 tv_flashlight (x346–384) is statically referenced by seq_d_o2_30 (3c2f5ed5:5:11). Matching the flashlight onset to this volume is a hypothesis; G019 is the wall-climb trigger (x371–390, z13–19); the stair climb only plausibly matches

## 06:52–07:15

On a grated railed platform overlooking a dark void, watching the Ghost manifest and fly up along gantries. Small camera turns along railings; little translation.

Proposed region: The Breach, Ghost light-up platform; native map: 3; confidence: low.

Source feature candidates: G016, G017, G068, G116, G117.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, 992bb471:29:37, 992bb471:6:10, fc0e45a3:40:125, fc0e45a3:2:95.

Uncertainty: Authored names pt_nux_ghost_light_up_start/continue, the pf_104a_pwr trigger and cinematic, and nux_ghost performance all cluster around x≈388–394, y≈-792..-784. Visual correspondence is inferred from behaviour, not geometry; G068 is map -1

## 07:16–07:25

Crosses the now-lit hall, following the Ghost past a green girder to a lit ledge with a grey weapon crate, and picks up the rifle.

Proposed region: The Breach, weapon location; native map: 3; confidence: medium.

Source feature candidates: G020, G070, G056, G111.
Controller/resource references: fc0e45a3:28:123, 992bb471:29:35, 992bb471:32:11, 992bb471:4:6.

Uncertainty: o_weapon G111 at (410.6,-794.4,17.7) and the get_weapon trigger G070 are near the fly_to_gun monitor G020. The match rests on the objective text and Ghost behaviour, not registration

## 07:26–07:45

Through a cluttered service area into a long corridor (waypoint far ahead), then a vine-choked corridor where the first Dregs are fought.

Proposed region: The Breach, corridor beyond weapon; native map: 3; confidence: low.

Source feature candidates: G000, G091, G002, G079, G121, G122, G120.
Controller/resource references: fc0e45a3:29:108, 3c2f5ed5:29:48, fc0e45a3:29:109.

Uncertainty: The east–west strip at y≈-823..-810 (x≈397–445) holds the fallen spawn/around-corner triggers and ap_ambush_hallway G079 (424,-814). The matching corridor topology is plausible but unregistered

## 07:46–08:12

Through a room with yellow tanks into a large girdered hall, then to an area with sparking hanging cables and yellow crate stacks where the second fight happens.

Proposed region: The Breach, large hall / arena; native map: 3; confidence: low.

Source feature candidates: G003, G004, G005, G080, G115.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:111, fc0e45a3:29:112.

Uncertainty: Sparking cables are suggestive of o_breach_cables G115 (535,-815.8,28.2) near ap_ambush_garage G080. Only the name supports this

## 08:13–08:29

Leaves the arena onto a long railed catwalk under red drapery, to a landing with the skull-decorated loot cache, then opens it.

Proposed region: The Breach, catwalk to loot cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006, G093, G119.
Controller/resource references: 3c2f5ed5:5:23, fc0e45a3:29:113.

Uncertainty: tv_lootcache G093 (x506–544, y-747..-726) contains o_chest_primary_weapon G119 (534.9,-736.8,16.5). G093 is statically referenced by seq_d_o3_30, whose subtitle was displayed; G092 tv_halfway and G006 tv_bridge lie on a north–south line just south of G093, consistent with the catwalk, but this is not registered; The weapon received (Preacher Mk. 20) does not prove the object's 'primary weapon' naming

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach, loot-cache landing at the end of the red-draped catwalk",
  "map_bubble": 3,
  "visible_landmarks": [
    "opened Fallen loot chest",
    "skull-topped poles",
    "grated landing with railings",
    "tunnel with red drapery and lights"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Near tv_lootcache G093 / o_chest_primary_weapon G119 by hypothesis only"
  ]
}
```

