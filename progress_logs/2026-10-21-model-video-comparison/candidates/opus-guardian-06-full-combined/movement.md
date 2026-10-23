# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 09:50–09:54

Through the wet fan tunnel and into the dark concrete exit tunnel toward daylight.

Proposed region: Breach exit tunnel (carried from previous chunk); native map: 3; confidence: low.

Source feature candidates: G015, G095.
Controller/resource references: none.

Uncertainty: G015 tv_exit and G095 tv_trans_graveyard sit at the northwest edge of map 3 near the map-12 volumes. They are proximity candidates only, carried from the prior analysis.

## 09:55–10:09

Out of the tunnel mouth past barrels onto a snowy overlook of the compound, the sphere tower and the raised control building. The player holds position looking at the sky effect.

Proposed region: The Divide (HUD banner); native map: 12; confidence: low.

Source feature candidates: G072, G103, G096, G058, G029, G030.
Controller/resource references: 992bb471:29:38, 3c2f5ed5:29:51, 9243dffb:29:23, 9243dffb:29:24.

Uncertainty: G072/G103 (X about 346–367, Y about -662..-643) and the obj_goto_graveyard nav point G058 (347,-646,9) fit a tunnel mouth, but this is not registered.; G029/G030 (X 264–392, Y -716..-576) would contain the player if the mouth lies there. This is an inference.

## 10:10–10:19

Turns right and crosses the compound past raised concrete structures and a streetlight, toward a long building with a ramp below the sphere tower.

Proposed region: The Divide compound; native map: 12; confidence: low.

Source feature candidates: G029, G030, G031, G097.
Controller/resource references: 9243dffb:29:23, 9243dffb:29:24, 9243dffb:29:29.

Uncertainty: Direction relative to source axes is unregistered. The westward progression toward lower X is inferred from where the hangar volumes are.

## 10:20–10:25

Passes under a sign between two buildings, sees the curved elevated causeway and arches, and drops into a snowy yard with containers, a crate and a wrecked walker hulk.

Proposed region: Graveyard yard (candidate); native map: 12; confidence: low.

Source feature candidates: G031, G032, G098.
Controller/resource references: 9243dffb:29:29, 9243dffb:29:25.

Uncertainty: G032 tv_drop_1 (X 98–399) and G098 tv_pub_event are large enough that nearly any yard position overlaps them. This gives little discriminating power.

## 10:26–10:50

Fights in the yard around the wrecked walker, using cover by a building with a Cyrillic-style sign and later blue shipping containers by a shuttered building.

Proposed region: Graveyard yard (candidate); native map: 12; confidence: low.

Source feature candidates: G032, G033, G034, G038, G098.
Controller/resource references: 9243dffb:29:25, 9243dffb:29:26, 9243dffb:29:28, 9243dffb:29:30.

Uncertainty: Which drop or ambush volume is occupied cannot be told from the imagery.

## 10:51–11:11

Advances across shrubs and snow toward a retaining wall with orange segmented pipes, then to a building with a lit doorway and crates.

Proposed region: Graveyard west side (candidate); native map: 12; confidence: low.

Source feature candidates: G039, G040, G099, G059, G051, G133.
Controller/resource references: 992bb471:29:39.

Uncertainty: G051 (obj_m0_m04 nav point, 141,-609,4) coincides with the gating object G133. Whether the lit doorway is that gate is unverified.

## 11:12–11:35

Fights along a container in front of a garage and storefront with a sign, a small tree, a red vehicle and a rusted yellow truck.

Proposed region: Garage frontage before the hangar (candidate); native map: 12; confidence: low.

Source feature candidates: G036, G037, G099, G100, G108.
Controller/resource references: 9243dffb:29:31, 9243dffb:29:32, 3c2f5ed5:29:53.

Uncertainty: G036 tv_exit_shanks (X 97–182, Y -641..-559) is tied to the Shank presence only by name and by the Shanks being seen. G100 tv_hangar1 is map -1 with unresolved scope.

## 11:36–11:49

Enters the dark garage interior, crosses debris and a grated floor, climbs stairs and reaches orange-walled rooms with a doorway.

Proposed region: Garage/building interior on route to hangar (candidate); native map: None; confidence: low.

Source feature candidates: G100, G108, G047, G062.
Controller/resource references: 3c2f5ed5:29:53, 062dd95d:29:18.

Uncertainty: The interior could still be map 12 or a transition into map 13 (hangar). Map 13 G047 tv_fallen_backup (X 55–119, Y -605..-556) is a candidate only.

## Final visible location

```json
{
  "time_seconds": 709,
  "region": "Interior orange-walled room of the garage/building reached from the graveyard, en route to the ship (candidate for the hangar approach)",
  "map_bubble": null,
  "visible_landmarks": [
    "orange and peach walls with a horizontal stripe",
    "doorway with fire or light inside",
    "white light stand at right",
    "floor debris",
    "FIND THE SHIP waypoint diamond at left"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Could be map 12 or map 13. G100 tv_hangar1 (map -1) and map-13 G047/G062 are candidates only."
  ]
}
```

