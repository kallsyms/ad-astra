# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:35

From an exterior concrete wall the player enters a doorway with a collapsed green door, then climbs interior stairs through dark, narrow corridors.

Proposed region: The Breach approach / inside the wall (continuing from previous chunk); native map: None; confidence: low.

Source feature candidates: G104, G107.
Controller/resource references: none.

Uncertainty: G104 tv_in_wall_2 and G107 tv_music_in_wall are on unresolved map -1 and are cited only by name and source X. Not registered.

## 06:36–06:49

Up the stairs onto a railed catwalk in a large orange-lit hall, then into darkness with the flashlight vignette. The catwalk leads to a landing and a wooden stair, looking up at steel bracing.

Proposed region: The Breach (HUD banner); native map: None; confidence: low.

Source feature candidates: G090, G089, G023.
Controller/resource references: 3c2f5ed5:5:9, 3c2f5ed5:5:10, 3c2f5ed5:5:36.

Uncertainty: G090 tv_flashlight (map -1, source X 346–384, Y -809 to -788) is a name-based candidate for the vignette onset at 403. G089 tv_fallen_above (map -1) and the ap_fallen_above point G076 are candidates for the 'right above us' moment. Map scope is unresolved and nothing is registered. G023 sov_breach (map 3) spans X 310–431, Y -803 to -741.

## 06:50–07:12

Up a short candle-lit stair onto a dark grated platform with railings. The player stays near there while the Ghost floats ahead and upward among trusses, a leaning red pipe and green girders, then looks around the dark area.

Proposed region: The Breach interior, dark gantry area; native map: 3; confidence: low.

Source feature candidates: G016, G017, G068, G061, G064, G055.
Controller/resource references: 3c2f5ed5:5:14, 3c2f5ed5:5:15, 3c2f5ed5:5:16, 992bb471:5:8, 992bb471:5:9.

Uncertainty: Map-3 volumes G016 tv_nux_ghost_light_up_start (X 388–393, Y -792 to -787) and G017 ..._continue, plus G068 pf_104a_pwr trigger (map -1, at the same XY), are name-based fits for the Ghost light-up sequence. Not registered.; G061 / G064 / G055 (obj_investigate_wall) overlap this X range, but no 'investigate wall' objective text is seen in this interval.

## 07:13–07:23

Once the hall lights come on, the player crosses the lit floor below the catwalks and leaning pipes. The player follows the Ghost to an opening into a side room and approaches a metal crate holding the rifle.

Proposed region: The Breach interior, weapon room; native map: 3; confidence: medium.

Source feature candidates: G116, G020, G070, G056, G111.
Controller/resource references: 992bb471:5:12, 992bb471:5:13, 3c2f5ed5:5:17, 3c2f5ed5:5:18.

Uncertainty: G111 cosmo_m0_phase01_breach.o_weapon origin (410.6, -794.4, 17.7) and G070 obj_get_weapon trigger volume (X 402–416, Y -806 to -793) match the visible rifle crate by name and objective. G020 fly_to_gun (X 400–416, Y -789 to -776) matches the Ghost flying to the gun. G116 o_breach_gating_lights (410.1, -788.7) is a candidate for the lights. All are name/sequence associations; the player's position is not measured.

## 07:24–07:37

With the rifle, the player leaves the crate room down a long industrial corridor toward a waypoint, past bracing, into a cable-hung passage.

Proposed region: The Breach, 'Fight through the wall' corridor; native map: None; confidence: low.

Source feature candidates: G091, G078, G079, G002.
Controller/resource references: 3c2f5ed5:5:19, 3c2f5ed5:5:20, 3c2f5ed5:5:38, 3c2f5ed5:5:40.

Uncertainty: Candidates: G091 tv_fallen_around_corner (map -1, X 417–434, Y -824 to -812), ap_ambush_hallway G079 (424, -814), and map-3 G002 tv_fallen_b_spawn (X 428–445, Y -823 to -811). These lie just east of the weapon origin. They are name-based only, and map -1 scope is unresolved.

## 07:38–07:53

Fights at the end of the cable corridor, then on through a teal/orange room with debris and a corridor with yellow gas cylinders, into a large dim hall. A melee kill happens near a crate.

Proposed region: The Breach, interior corridors; native map: 3; confidence: low.

Source feature candidates: G003, G014, G004, G085.
Controller/resource references: none.

Uncertainty: G003 tv_fallen_c_spawn / G014 tv_fallen_vandal_fallback (X 461–472) and G004 tv_fallen_melee / G085 tv_fallen_melee_nux (X 484–501, Y -802 to -778) are candidates by name and progression order. The visible melee fits 'melee' only by name.

## 07:53–08:14

Across a large girder hall with floodlights and huts, through a plywood-debris room, to a crate-stacked floor where the second firefight happens. The player fires from cover behind crates and a console.

Proposed region: The Breach, crate/arena hall; native map: 3; confidence: low.

Source feature candidates: G005, G083, G080.
Controller/resource references: 3c2f5ed5:5:41, 3c2f5ed5:5:21.

Uncertainty: G005 tv_fallen_arena_spawn / G083 _nux (X 501–520, Y -824 to -812) and ap_ambush_garage G080 (527, -818; map -1) are name-based candidates. Not registered.

## 08:15–08:29

Along a long railed grated catwalk under red-orange tarps toward a floodlight, up steps to a platform with a skull-decorated loot cache. The player opens it, then turns left toward a grated passage.

Proposed region: The Breach, catwalk to loot cache; native map: 3; confidence: medium.

Source feature candidates: G006, G092, G093, G119.
Controller/resource references: 3c2f5ed5:5:23.

Uncertainty: G006 tv_bridge (X 528–538, Y -772 to -750) is a name-based fit for the catwalk. G093 tv_lootcache (X 506–544, Y -747 to -726) and G119 o_chest_primary_weapon origin (534.9, -736.8, 16.5) fit the visible cache. G092 tv_halfway (X 527–538, Y -780 to -775) lies on the same line. None of this is a measured player position.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach, loot-cache platform at the end of the red-tarp catwalk",
  "map_bubble": null,
  "visible_landmarks": [
    "opened Fallen loot cache",
    "skull totem on a pole",
    "grated floor with railings",
    "orange spherical object and lit area beyond the passage at left"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Near G119 o_chest_primary_weapon (534.9, -736.8, 16.5) within G093 tv_lootcache on map 3 by name match, but the player position is not registered. Map 3 is a candidate, not confirmed."
  ]
}
```

