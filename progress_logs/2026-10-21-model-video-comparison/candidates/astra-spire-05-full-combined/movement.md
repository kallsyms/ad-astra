# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 08:10–08:21

Ride through the circular industrial tunnel, dismount beside equipment, and climb successive metal ramps on foot, turning right at a landing.

Proposed region: Tunnel approaching Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible route is clear, but the map-14/map-9 transition remains unregistered.

## 08:22–08:29

Pass between cabinets, approach the blue-segmented circular entrance, and continue into the rocky passage beneath dark structural ribs.

Proposed region: Iron Line entrance passage; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 9 follows the visible Iron Line banner and supplied alias.; The blue entrance has no verified match to an authored door origin; S045 retains unresolved map -1.

## 08:30–08:37

Follow the reddish floor around the large boulder to the right, then face the chamber's central ramps, equipment cover, and pale tapered structures.

Proposed region: Iron Line, chamber approach; native map: 9; confidence: medium.

Source feature candidates: S046.
Controller/resource references: 3d68033c:5:14.

Uncertainty: S046 is a candidate dialogue-region association, not confirmed player occupancy: volume 3d68033c:58:49, source 80d0bbad, map 9.; The subtitle match and sensor-reference candidate support association, but there is no camera registration.

## 08:38–08:50

Turn left past the twin-tube lamp and stacked machinery, traverse a narrow rock-lined incline, round the rock face, and climb the reddish peripheral ledge to a gap overlooking the arena.

Proposed region: Iron Line, rocky chamber perimeter; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The rendered atlas contains authored volumes and origins, not the ledge or walkable geometry.; No exact route through S031 can be derived from these views.

## 08:51–09:00

Emerge from the rock gap, scan the industrial arena and red-lit structures, then descend toward the lower floor among ramps and rock islands.

Proposed region: Iron Line, ambush chamber; native map: 9; confidence: medium.

Source feature candidates: S031.
Controller/resource references: 33ccb0f0:29:47, 33ccb0f0:32:16.

Uncertainty: S031 is encounter-trigger context, not a measured crossing at 531.; S031 is source 80d0bb85, volume 33ccb0f0:58:60, map 9; its broad footprint and vertical extent do not identify a single visible threshold.

## 09:01–09:23

Fight from the lower rock-side lane toward the raised ramp and pale support, turn toward cabinets at its base, then move between this lane and the central ramp while engaging enemies near the blue pipes.

Proposed region: Iron Line, lower arena and connecting ramps; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible combat lane cannot be assigned to a particular authored firing-area set or squad spawn.

## 09:24–09:40

Cross the central ramp, reach the raised wall-side platform near the horizontal cylinder, follow the red cabinets, and look down over the adjacent ramp and pale tapered support while fighting at close range.

Proposed region: Iron Line, raised equipment platform; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Apparent platform elevation is visual, not measured source Z.

## 09:41–09:47

Turn from the pipe-side platform toward the red industrial wall and approach its small circular fitting until it fills the view, then withdraw.

Proposed region: Iron Line, red wall fitting; native map: 9; confidence: low.

Source feature candidates: S022, S353, S359.
Controller/resource references: 33ccb0f0:32:19, 33ccb0f0:4:22, db9e22b4:4:1.

Uncertainty: These are candidate gate/button-cluster associations only; the fitting is not positively registered to an origin.; S022 is activity point 33ccb0f0:44:78, source 80d0bb84; S353 is ambush_door object db9e22b4:4:1, source 80d0066e; S359 is button-placement object 33ccb0f0:4:22, source 80d0066c. All features are map 9.; Their close source positions do not make the activity point, door object, button object, and player objective interchangeable.

## 09:48–09:57

Leave the red wall, ascend the short ramp between red cabinets, and move toward low cover below the large blue pipes, facing enemies across the platform and toward the circular doorway.

Proposed region: Iron Line, pipe-side platform; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither the circular doorway nor the low cover has a verified feature match.; The authored higher door origins S354–S357 cannot be selected from appearance alone.

## 09:58–10:05

Track enemies above and beneath the blue pipes, reload, turn across the arena toward the circular doorway, and aim downward into the lane between rock outcrops.

Proposed region: Iron Line, elevated overlook of lower combat lane; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The viewpoint height is relative to visible enemies and ramps; no authored elevation is assigned.

## 10:06–10:09

Turn beside the orange cylinder cluster and face the foot of the ribbed metal ramp leading to the bright platform with white equipment cabinets; engage an enemy on that approach.

Proposed region: Iron Line, ramp beside cylinder cluster; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The terminal position is visually established within the same arena but has no exact atlas registration.

## Final visible location

```json
{
  "time_seconds": 609,
  "region": "Iron Line, ambush chamber ramp beside the orange cylinder cluster",
  "map_bubble": 9,
  "visible_landmarks": [
    "Ribbed metal ramp directly ahead",
    "Bright upper platform with upright white equipment cabinets",
    "Large orange cylinders immediately beside the preceding viewpoint",
    "Red-lit industrial wall to the left",
    "Small enemy being engaged at the foot of the ramp"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is a regional association, not exact pose registration.",
    "Combat continues at the final sample; neither ambush clearance nor gate-objective completion is established.",
    "No observation is available at 610 seconds."
  ]
}
```

