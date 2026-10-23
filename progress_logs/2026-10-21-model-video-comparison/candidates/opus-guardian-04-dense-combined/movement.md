# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:35

Outside-to-inside transition: up the short staircase past the fallen green door into a dim passage, then up interior steps.

Proposed region: Entry into the Wall interior (between highway exterior and Breach interior); native map: None; confidence: low.

Source feature candidates: G104, G107.
Controller/resource references: 3c2f5ed5:29:46.

Uncertainty: G104 tv_in_wall_2 (pt_in_wall_2) and G107 tv_music_in_wall are map -1, unresolved scope. The association is by name and by their westmost x≈303–330 position on the Breach axis, not by registration

## 06:36–06:42

Up a narrow stair onto a railed catwalk in a large orange-lit hall with slanted window panes, continuing forward into darkness.

Proposed region: Breach interior, entry catwalk; native map: 3; confidence: low.

Source feature candidates: G089, G076, G023.
Controller/resource references: 3c2f5ed5:29:47.

Uncertainty: G089 tv_fallen_above / G076 ap_fallen_above are map -1, x≈327–342. The proximity is only by authored ordering; G023 sov_breach (map 3) bounds x 310–431

## 06:43–06:49

With the flashlight vignette on: walkway, then down/up a staircase to the wooden-panelled wall with a cross-braced window, looking up.

Proposed region: Breach interior, dark section; native map: 3; confidence: low.

Source feature candidates: G090, G019.
Controller/resource references: fc0e45a3:29:122.

Uncertainty: G090 tv_flashlight is map -1 (x 346–384) and has no controller attached. The match is by name plus the visible vignette; G019 tv_nux_first_fallen_wall_climb (pt_nux_first_fallen_wall_climb) is adjacent (x 372–390). No wall climb is clearly seen

## 06:50–07:12

Past the candle landing onto a dark railed platform with the waypoint. The player stays roughly in place while the Ghost hovers and talks, looking up at the trusses and red pipes.

Proposed region: Breach interior, Ghost light-up/power platform; native map: 3; confidence: low.

Source feature candidates: G016, G017, G068, G064, G055, G112, G061.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, 992bb471:29:37, 992bb471:29:34, 992bb471:6:10, 992bb471:32:7.

Uncertainty: This cluster (x≈385–400, y≈-793..-766) holds the light-up start/continue, the pf_104a_pwr trigger/cinematic, the investigate_wall trigger, and o_breach_control at (396.8,-766.1,18.7). The visual match (waypoint, Ghost appearance, power-related subtitle) is suggestive, not registered; G068 is listed under map -1 in the index

## 07:13–07:23

The player looks over the now-lit catwalk and girder hall, then follows the Ghost right to a lit opening and into the room with the rifle crate.

Proposed region: Breach interior, rifle room; native map: 3; confidence: low.

Source feature candidates: G020, G070, G056, G111, G088.
Controller/resource references: fc0e45a3:28:123, 992bb471:29:35, 992bb471:32:11, 992bb471:4:6.

Uncertainty: o_weapon G111 at (410.6,-794.4,17.7) coincides with obj_get_weapon nav point G056. A rifle on a crate is visible, but the camera pose is not registered; G020 fly_to_gun has no controller in the volume record; the encounter graph lists the occupancy monitor pm_nux_ghost_light_up_fly_to_gun fc0e45a3:28:123

## 07:26–07:42

From the rifle room through a dim area into a long corridor with fires, then a cable-hung corridor toward a teal-lit opening, where the firefight happens.

Proposed region: Breach interior, hallway; native map: 3; confidence: low.

Source feature candidates: G079, G000, G091, G002, G121, G122.
Controller/resource references: fc0e45a3:29:108, 3c2f5ed5:29:48, fc0e45a3:29:109.

Uncertainty: ap_ambush_hallway G079 (424.1,-814.4) and the floor grates G121/G122 lie along y≈-815, east of the rifle. The corridor match is name- and order-based only

## 07:43–08:12

Through the smoky room with yellow gas tanks, into a large green-girder hall with a booth and crates, fighting among the caged crate stacks.

Proposed region: Breach interior, large hall / arena; native map: 3; confidence: low.

Source feature candidates: G003, G014, G078, G004, G085, G005, G083, G080.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:118, fc0e45a3:29:111, 3c2f5ed5:29:58, fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: Candidate volumes span x≈461–520 along y≈-824..-781. The specific room cannot be tied to one volume; The '_nux' duplicates suggest variant or phase alternates

## 08:13–08:21

Past the booth toward a red-lit passage, then across a long railed catwalk under red tarps to a raised platform.

Proposed region: Breach interior, bridge toward the loot cache; native map: 3; confidence: low.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: G092 tv_halfway and G006 tv_bridge (pt_bridge) run north between the arena and the loot cache volume. The catwalk visual fits the name; not registered

## 08:22–08:29

At the Fallen loot cache beside a skull totem on a grated platform: open it, then turn back.

Proposed region: Breach interior, loot cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: o_chest_primary_weapon G119 at (534.9,-736.8,16.5) lies inside G093 tv_lootcache (x 506–544, y -747..-726). The match is by name plus the visible cache and weapon reward. The object origin is not player feet

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Breach interior, Fallen loot cache platform at the end of the red-tarp catwalk",
  "map_bubble": 3,
  "visible_landmarks": [
    "opened Fallen loot cache",
    "skull totem",
    "grated platform with railings",
    "lamp-lit catwalk/doorway behind"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Likely near G093 tv_lootcache / G119 o_chest_primary_weapon (534.9,-736.8,16.5), but not registered"
  ]
}
```

