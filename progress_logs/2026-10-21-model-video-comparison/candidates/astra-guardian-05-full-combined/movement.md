# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 08:10–08:12

Finish reloading in the cargo-like room and move past a fallen figure toward the far opening.

Proposed region: The Breach, room preceding the long bridge; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map attribution follows visible continuity with the supplied previous context; no registered camera pose is available.

## 08:12–08:22

Pass box-like machinery, enter the long railed bridge under torn red fabric, and run to the chest platform. In the authored map, G092 and G006 form an approach toward the G093/G119 cache cluster.

Proposed region: The Breach, bridge approach to cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006, G093, G119.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: The rendered map supports relative feature ordering, not a walkable route or measured volume crossing. G092 and G093 have no listed controllers.

## 08:22–08:29

Stand directly before the chest beside the skull poles, complete the loot interaction, then begin moving toward the descending grating beyond it. G119's object origin lies within the authored G093 cache volume.

Proposed region: The Breach, loot-cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: The chest association is strong contextually, but the object is not independently registered to the image. Its native primary-weapon name does not determine the observed reward category.

## 08:29–08:40

Descend beside the cache, turn left into the low pipe-lined corridor, briefly inspect the left wall machinery, and advance toward a broken floor-grating opening. The map places overlapping mine volumes beyond the cache, followed by corridor volumes and the paired G123/G124 grate origins.

Proposed region: The Breach, tripwire corridor entrance; native map: 3; confidence: medium.

Source feature candidates: G018, G084, G094, G007, G008, G123, G124, G130, G131.
Controller/resource references: fc0e45a3:29:104, 3c2f5ed5:29:57, 3c2f5ed5:29:49, fc0e45a3:29:114, fc0e45a3:29:115.

Uncertainty: The visible floor opening is a candidate match to G123/G124, not proof of their animation or collision state. Individual red beams cannot be assigned to G130 or G131.

## 08:40–08:53

Fight at the floor opening, turn around a support into the adjoining corridor, advance toward the marked yellow wall, then reverse toward the beam-lined route and use a wall edge as cover. G007/G008/G009 are plausible corridor-encounter regions in the same authored strip.

Proposed region: The Breach, connected tripwire corridors; native map: 3; confidence: medium.

Source feature candidates: G007, G008, G009.
Controller/resource references: fc0e45a3:29:114, fc0e45a3:29:115, fc0e45a3:29:116.

Uncertainty: Camera reversals do not prove a second trigger entry. No enemy-to-controller membership is supplied.

## 08:53–09:13

Return to the yellow wall with white markings, pass through its adjacent opening, circle the square structure, and fight through an alcove containing a white column and orange-and-white tanks. Leave the alcove along the grating.

Proposed region: The Breach, corridor side rooms and tank alcove; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible local loop is clear, but the atlas lacks environment surfaces needed to assign each turn to a particular volume.

## 09:13–09:34

Enter the taller chamber beside yellow equipment and slanted teal supports. Move onto the lower central route, fight around the support bases and tanks, and circle toward the orange-striped wall. G001 and G010 occupy overlapping authored bands in the chamber-side cluster beyond the corridor features.

Proposed region: The Breach, large slanted-support chamber; native map: 3; confidence: medium.

Source feature candidates: G001, G010.
Controller/resource references: fc0e45a3:29:107, fc0e45a3:29:106.

Uncertainty: These are encounter-area candidates based on route order and geometry clustering. Neither named spawn volume is established as the cause of the enemies first seen here.

## 09:34–09:47

Approach the oval doorway in the striped wall, fight on its threshold and adjacent stairs, turn back across the chamber for another rifle engagement, then return beside the rail and enter the doorway. G015 is the authored exit-volume candidate.

Proposed region: The Breach, chamber exit and adjacent stairs; native map: 3; confidence: medium.

Source feature candidates: G015.
Controller/resource references: fc0e45a3:29:119.

Uncertainty: The doorway is already open when first approached. Its passage cannot be attributed to the final visible kill, and the exact exit-volume crossing is unmeasured.

## 09:47–09:55

Follow the rounded wet duct toward the illuminated fan, turn into the right-side passage, and continue past rubble toward the brighter exit. The static ordering of G015 and G095 supports an exit-to-transition route.

Proposed region: The Breach, fan duct and exterior transition passage; native map: 3; confidence: medium.

Source feature candidates: G015, G095.
Controller/resource references: fc0e45a3:29:119, 3c2f5ed5:29:50.

Uncertainty: G095 is a transition candidate, not a measured location of the HUD title or native map switch.

## 09:55–09:57

Move from the rubble-lined passage past barrels onto the snowy exterior apron. The Divide title begins before the full yard view. Map-3 transition feature G095 and map-12 arrival features G072/G103 are candidates on opposite sides of this progression.

Proposed region: Transition from the Breach to The Divide; native map: None; confidence: medium.

Source feature candidates: G095, G072, G103.
Controller/resource references: 3c2f5ed5:29:50, 992bb471:29:38, 3c2f5ed5:29:51.

Uncertainty: No single frame establishes the native map boundary. G072 and G103 substantially overlap but belong to different controller keys and phases.

## 09:57–10:09

Advance a short distance into the snowy yard, survey the rounded building and skeletal tower, then look upward and left toward the sky disturbance. G058/G072/G103 provide an authored exterior-arrival cluster; the larger G029/G030 footprints are candidates for arrival-effect activation.

Proposed region: The Divide, exterior entrance overlook; native map: 12; confidence: medium.

Source feature candidates: G058, G072, G103, G029, G030.
Controller/resource references: 992bb471:29:38, 3c2f5ed5:29:51, 9243dffb:29:23, 9243dffb:29:24.

Uncertainty: Map association is contextual. Aiming toward the tower does not register the camera to an authored point. The effects develop after translation appears to slow, allowing an earlier trigger with delayed playback.

## Final visible location

```json
{
  "time_seconds": 609,
  "region": "The Divide, snowy exterior entrance overlook",
  "map_bubble": 12,
  "visible_landmarks": [
    "Tall skeletal tower with stacked rounded structures",
    "Orange light and horizontal red flare near the tower",
    "Low industrial roofs and distant towers",
    "Pale residual sky disturbance left of the tall tower",
    "Snow-covered industrial yard below the elevated view"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 12 is a contextual association from the exterior arrival cluster and continuous route, not a registered player position.",
    "The precise point reached in the yard is unknown.",
    "The effect after 609 and any subsequent arrival or encounter are outside the supplied frames."
  ]
}
```

