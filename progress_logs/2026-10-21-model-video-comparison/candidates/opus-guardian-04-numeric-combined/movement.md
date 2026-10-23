# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

From the bottom of a stair with a fallen green door, the player goes up through dim stairwells and masonry corridors into the wall structure.

Proposed region: Inside the wall (approach to the Breach); native map: None; confidence: low.

Source feature candidates: G069, G104, G107.
Controller/resource references: 3c2f5ed5:29:46.

Uncertainty: The tv_in_wall (G069, map 14), tv_in_wall_2 (G104, map -1) and tv_music_in_wall (G107, map -1) volumes are only candidates by name and sequence. No visible feature registers them.; The map bubble during these frames can't be resolved (map 14 or map 3).

## 06:39–06:49

The player crosses an orange-lit catwalk under tilted lattice windows, then walks in flashlight darkness to a lit staircase and climbs beside X-braced riveted panels. The 'THE BREACH' banner shows during this stretch.

Proposed region: The Breach (HUD banner); native map: 3; confidence: low.

Source feature candidates: G089, G090, G019, G011.
Controller/resource references: 3c2f5ed5:29:47, fc0e45a3:29:122, fc0e45a3:29:102, fc0e45a3:55:194.

Uncertainty: Map bubble 3 is inferred from the Breach banner and the Breach-named controllers being scoped to bubble 3. It isn't registered from any visible feature.; tv_flashlight (G090, x≈346–384) is a name-based candidate for the onset of the flashlight vignette (~402). tv_fallen_above (G089) and tv_nux_first_fallen_wall_climb (G019) are candidates for the 'right above us' warning. The order along x is consistent with the observed sequence, but this is not proof.

## 06:50–07:12

At the top of the stairs (red lantern), the player steps onto a dark grated platform with railings, stops near the waypoint while the Ghost manifests and flies up along the red pipe, and waits or looks around in the dark.

Proposed region: The Breach: dark platform near the 'Find a weapon' waypoint; native map: 3; confidence: low.

Source feature candidates: G064, G055, G016, G017, G068, G061.
Controller/resource references: 992bb471:29:34, 992bb471:32:7, fc0e45a3:29:120, fc0e45a3:29:121, 992bb471:29:37, 992bb471:6:10.

Uncertainty: Candidates: the obj_investigate_wall trigger (G064, x 385–400, y −787…−772) and nav point G055 (392.1, −773.4, 17.3); tv_nux_ghost_light_up_start/continue (G016/G017); and pf_104a_pwr._trigger (G068, map −1, unresolved scope). They are clustered around x≈388–400. This is a name/sequence association only, and the player's position inside them isn't measured.

## 07:13–07:27

The hall lights up. The player turns toward a floor-level lit opening, follows the Ghost light to a grey crate amid scrap, and picks up the Khvostov rifle there.

Proposed region: The Breach: weapon crate; native map: 3; confidence: medium.

Source feature candidates: G020, G070, G056, G111, G088.
Controller/resource references: fc0e45a3:28:123, 992bb471:29:35, 992bb471:32:11, 992bb471:4:6.

Uncertainty: o_weapon (G111, 410.6, −794.4, 17.7) lies inside the obj_get_weapon trigger (G070) and near nav point G056. The visible crate pickup is strongly consistent with this, but the crate isn't registered to that origin.; pm_nux_ghost_light_up_fly_to_gun (G020 volume, no controller link in map data; occupancy monitor fc0e45a3:28:123) matches the Ghost flying to the crate by name only.

## 07:28–07:44

With 'Fight through the wall' active, the player advances down a long corridor toward the waypoint under incoming fire. They pass white barricade panels and X-braces, then fight in the cable-draped corridor with the valve wheel.

Proposed region: The Breach: first corridor fight; native map: 3; confidence: low.

Source feature candidates: G079, G091, G000, G002.
Controller/resource references: 3c2f5ed5:29:48, fc0e45a3:29:108, fc0e45a3:29:109, 3c2f5ed5:5:40, 3c2f5ed5:5:38.

Uncertainty: ap_ambush_hallway (G079, 424.1, −814.4, 17.5), tv_fallen_around_corner (G091) and tv_fallen_1b_spawn/b_spawn (G000/G002) sit along a y≈−811…−823 corridor eastward from the weapon. They are candidates by name and order, not registered.

## 07:44–07:59

The player passes the debris-strewn barricade, the teal/orange striped wall, the caged booth and the yellow tank bank, then crosses the large green-truss smoky hall into a lower room with painted floors and stacked crates.

Proposed region: The Breach: tank corridor to the truss hall; native map: 3; confidence: low.

Source feature candidates: G003, G004, G085, G014.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:111, 3c2f5ed5:29:58, fc0e45a3:29:118.

Uncertainty: tv_fallen_c_spawn (G003, x 460–472) and tv_fallen_melee/_nux (G004/G085, x 483–500) are candidates. The melee at 472 lines up suggestively with 'melee' names, but this isn't established.

## 08:00–08:12

The firefight around the stacked crates, sparking cables and a radio-like console in a high-ceilinged room with green girders.

Proposed region: The Breach: crate room fight; native map: 3; confidence: low.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: tv_fallen_arena_spawn and its _nux variant (G005/G083, x 501–520, y −824…−812) are name-level candidates only.

## 08:13–08:29

The player moves past small huts and onto a long railed catwalk into a red-banner tunnel, to a landing with a Fallen loot cache, which they open. They end facing the cache area and turning right.

Proposed region: The Breach: catwalk to the loot cache; native map: 3; confidence: low.

Source feature candidates: G092, G006, G093, G119.
Controller/resource references: fc0e45a3:29:113, fc0e45a3:4:7.

Uncertainty: tv_halfway (G092), tv_bridge (G006, pt_bridge) and tv_lootcache (G093) are candidates. o_chest_primary_weapon (G119, 534.9, −736.8, 16.5) is a name-level candidate for the visible cache, but it yielded a shotgun (Preacher), which conflicts with the 'primary weapon' name.; The catwalk can't be registered to any volume.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach: landing with the opened Fallen loot cache at the end of the red-banner catwalk",
  "map_bubble": 3,
  "visible_landmarks": [
    "opened Fallen loot cache",
    "skulls on poles",
    "barred/caged wall section to the right",
    "graffiti-covered room beyond with a round orange shape",
    "grated floor",
    "overhead spotlight"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The link to tv_lootcache (G093) / o_chest_primary_weapon (G119) is a name-level candidate only.",
    "Map bubble 3 is inferred from the Breach banner and controller scopes, not registered."
  ]
}
```

