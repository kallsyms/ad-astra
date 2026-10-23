# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 11:30–11:39

From the snowy yard in front of the garage (rusted yellow truck at the doorway, small tree, posted sign), the player advances into the dark garage interior past crates and a red tarp-covered vehicle.

Proposed region: Garage frontage and interior after the graveyard (continuity candidate); native map: 12; confidence: low.

Source feature candidates: G036, G099, G100.
Controller/resource references: 9243dffb:29:31, 3c2f5ed5:29:53.

Uncertainty: The map 12 assignment is carried over from the previous chunk and is unverified.; G036 tv_exit_shanks (map 12, X 97–182, Y -641..-559) and G100 tv_hangar1 (map -1, X 23–153, Y -630..-486; pt_hangar1 is scoped to many bubbles) are associated by name and extent only.

## 11:40–11:51

The player crosses a grated floor inside the building, climbs metal stairs to an orange-lit doorway, and passes through peach/orange-walled rooms with a white door, a light stand and debris. The player follows the FIND THE SHIP waypoint.

Proposed region: Building interior between the garage and the dock offices; native map: None; confidence: low.

Source feature candidates: G100, G108.
Controller/resource references: 3c2f5ed5:29:53.

Uncertainty: G108 tv_music_hangar_start (map -1) has no controller in the supplied record. Its relevance is by name and extent only.

## 11:51–12:10

Inside the 'Dock 13' office/warehouse complex: a room with windows, overhead fluorescent lights and crates, then a corridor with rolling shutters and a wall panel, then a debris room leading to stairs and an opening.

Proposed region: Dock 13 interior (HUD location name); native map: None; confidence: low.

Source feature candidates: G100, G045, G047.
Controller/resource references: 3c2f5ed5:29:53, 062dd95d:29:16, 062dd95d:29:18.

Uncertainty: The 'DOCK 13' banner shows a named area but not whether native bubble 13 is active.; Map-13 volumes G045 tv_main_room (X 55–106, Y -564..-529) and G047 tv_fallen_backup (X 55–119, Y -605..-556) are candidates only. No measured position can be placed inside them.

## 12:11–12:25

The player reaches the opening overlooking the hangar floor, where the jumpship hangs on cables with a red tank in front. The player then fights from cover at the hangar edge (container, red tank).

Proposed region: Hangar entry edge facing the suspended jumpship; native map: 13; confidence: low.

Source feature candidates: G101, G046, G135, G065, G137.
Controller/resource references: 3c2f5ed5:29:54, 062dd95d:29:17, 992bb471:29:41.

Uncertainty: G137 o_ship (74.5,-573.6,9.9) is the authored ship origin in map 13. The visible ship plausibly corresponds to it.; The small G101 tv_hangar2 volume (X 95–112, Y -540..-525) contains G135 o_hangar_gating_nux (105.7,-537.8). This suggests an entry chokepoint, but the camera is not registered to it.; G065 is the obj_m0_m04a player-trigger volume (X 67–108, Y -564..-524). Entry into it is hypothesized, not measured.

## 12:26–12:52

The player circles the hangar floor beneath the ship: around the red tank, past the white rounded machine and wooden/red crates, through a shuttered side doorway and back, and finishes near the white machine and the lit grassy patch.

Proposed region: Hangar floor under the jumpship; native map: 13; confidence: low.

Source feature candidates: G062, G047, G045, G044.
Controller/resource references: 062dd95d:29:18, 062dd95d:29:16, 062dd95d:29:15.

Uncertainty: G062 tv_obj_m0_m04b (X 47–122, Y -603..-522) has no controller record in the supplied data.; Association with the pt_fallen_backup and pt_grenade_reinforce volumes is by name and region only.

## 12:53–13:03

With combat over, the player walks past bodies and the yellow cargo-lift frame toward the ship's underside, then looks up at the jumpship.

Proposed region: Beneath the suspended jumpship; native map: 13; confidence: low.

Source feature candidates: G137, G139, G054, G052.
Controller/resource references: none.

Uncertainty: G139 obj_placement_m0_m05._object (74.7,-571.5,6.5) and G054 obj_m0_m04a nav point (78.8,-565.4,10.6) lie at the ship. No player position is registered.

## 13:04–13:29

Loading screen, then a cutscene in the hangar. Camera shots are authored, so player movement is not under player control.

Proposed region: Hangar (cinematic); native map: None; confidence: medium.

Source feature candidates: G137.
Controller/resource references: none.

Uncertainty: Cinematic camera and character placement are not the player's gameplay position.

## Final visible location

```json
{
  "time_seconds": 809,
  "region": "Hangar beside the suspended jumpship (cinematic)",
  "map_bubble": null,
  "visible_landmarks": [
    "The Ghost scanning the ship's engine nacelle",
    "The jumpship's hull",
    "The hangar interior (from 797\u2013806: white round machine, cables, lights)"
  ],
  "player_xyz": null,
  "uncertainty": [
    "A cinematic camera is not a player pose.",
    "Map 13 is likely given G137 o_ship, but bubble state is not observed."
  ]
}
```

