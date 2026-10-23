# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 04:50–04:59

The cinematic changes from an optical view of wrecks to three armed figures among cars, then reframes toward sky and a tree. No continuous player route connects these shots.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: Map 14 is a setting association supported by supplied starting context. The two intro cinematic controllers are candidates, not verified shot owners.

## 05:00–05:14

The camera travels low between wrecks with the massive wall on its left, then tilts upward toward the approaching drone. The blue shell-opening effect occupies the foreground against the upper wall and sky.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: This remains camera choreography. No position is registered to G086 or another authored volume.

## 05:15–05:27

After a black loading transition, a restricted dark viewpoint gradually opens onto a close rusted vehicle surface and begins lifting.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The exterior setting becomes clearer later, but no route or relocation can be observed through the black interval.

## 05:28–06:04

The first-person viewpoint rises beside an overturned rusted vehicle, faces the Ghost, looks down at both hands and returns upward. It then pans right across cars, sparse trees and lamp posts to face a path toward the wall opening. These are mostly local changes of view rather than demonstrated travel.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: G086, G060.
Controller/resource references: 992bb471:6:1, 992bb471:6:2.

Uncertainty: G086 and G060 are overlapping authored revival/first-objective candidates, not measured occupancy. The first-person cinematic controller's name does not prove which frames it owns. The previous chunk's skeleton landmark is not visible enough here to register this position.

## 06:05–06:11

Black presentation with a loading indicator hides the scene and any movement.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Continuity of position across this transition is unverified.

## 06:12–06:24

The viewpoint advances through the exterior car field toward the wall's dark entrance, weaving between abandoned vehicles. The wall is ahead and to the right; the objective diamond guides the approach.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: G057, G087, G071.
Controller/resource references: 992bb471:32:3, 992bb471:29:30.

Uncertainty: G057 is the authored highway objective nav point; G087 and G071 are candidate approach/completion features. The rendered views show their authored relationship, not a registered visible path or crossing time.

## 06:25–06:32

The route reaches a raised platform beside damaged shelters, follows a narrow ledge with the wall on the left and a railing on the right, then climbs short steps over a loose green panel and enters the narrow doorway.

Proposed region: Wall entrance between exterior highway and interior passage; native map: None; confidence: medium.

Source feature candidates: G069, G071, G104.
Controller/resource references: 992bb471:29:30, 3c2f5ed5:29:46.

Uncertainty: G069 and G071 belong to map 14; G104 has unresolved map -1 despite a map-3 controller scope. The doorway is visually identifiable, but no exact native bubble boundary or volume membership is measured.

## 06:33–06:40

Inside the wall, the viewpoint ascends several damaged stair sections through a tight pipe-lined passage, then emerges onto a railed catwalk with orange-lit gridded windows on the right.

Proposed region: Interior wall passage leading into the Breach; native map: 3; confidence: medium.

Source feature candidates: G104, G089, G090.
Controller/resource references: 3c2f5ed5:29:46, 3c2f5ed5:29:47, 3c2f5ed5:5:9.

Uncertainty: Map 3 is a regional inference supported by the later Breach banner and scoped interior records. All three listed features retain map -1 in their source records. They are candidate route beats, not confirmed crossings.

## 06:41–06:43

The viewpoint proceeds along the catwalk away from the bright windows into darkness. At 403 a forward circular beam reveals rails and overhead bracing, with the objective diamond farther ahead.

Proposed region: The Breach interior catwalk; native map: 3; confidence: medium.

Source feature candidates: G090, G076, G089.
Controller/resource references: 992bb471:32:11, 3c2f5ed5:5:10, 3c2f5ed5:29:47.

Uncertainty: The flashlight and overhead-warning feature names fit the visible beats but do not register the catwalk to source XYZ. G076, G089 and G090 remain map -1.

## 06:44–06:49

The viewpoint follows the illuminated catwalk to another staircase, climbs toward a damaged metal wall, then tilts upward into an opening crossed by diagonal braces with a vertical cylinder behind them.

Proposed region: The Breach, Old Russia, Earth; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:32:11.

Uncertainty: The HUD establishes the region name. The specific stair, aperture and nearby enemies cannot be matched to an authored placement. G016–G020 belong to a separately named tutorial controller set and are not established by this footage.

## Final visible location

```json
{
  "time_seconds": 409,
  "region": "The Breach, Old Russia, Earth",
  "map_bubble": 3,
  "visible_landmarks": [
    "Top of an interior metal staircase",
    "Damaged wall aperture with diagonal cross-bracing",
    "Large vertical cylinder behind the opening",
    "Circular forward illumination"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 3 is supported as the regional association, not an independently registered player pose.",
    "The specific aperture and stair have no confirmed feature identifier.",
    "A red radar sector is visible, but no enemy identity or precise position is established.",
    "The weapon-search objective remains active; no weapon acquisition is shown."
  ]
}
```

