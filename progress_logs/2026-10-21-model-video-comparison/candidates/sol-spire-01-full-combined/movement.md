# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 01:30–01:38

The player fights among metal barricades, turns past a low circular rooftop unit, then returns toward a shield-bearing enemy beside an illuminated canopy.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region continuity agrees with the supplied previous context and the later Scablands navigation label. No individual compound feature is registered to the camera.

## 01:39–01:43

The route passes under the canopy between cylindrical supports and metal partitions, then exits onto sand beside the rounded tower.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas does not identify the visible canopy or tower as a uniquely matchable object.

## 01:44–01:57

The player remains near the low cover and sandy frontage of the rounded tower, tracks enemies along its adjoining wall, and closes toward fallen bodies.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Command, gate, and neighboring encounter footprints overlap in the atlas. None can be assigned from the tower's appearance alone.

## 01:58–02:05

The player approaches the black crates with round fittings and the sloped ramp beneath the raised walkway, fights beside the nearest crate, then moves toward the ramp's base.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible ramp is not proven to be the native feature suggested by gate or bridge naming.

## 02:06–02:15

The view tracks an enemy above the walkway, follows the tall wall beneath it, looks upward at its edge, and reaches a raised platform overlooking a recessed bunker.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ascent and exact supporting geometry are not resolved at 1 fps. No authored elevation is assigned to the player.

## 02:16–02:28

The player fights beside the raised platform, faces the rocky recess, and aims downward toward the bunker mouth before moving around its sandy frontage.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The precise descent between the platform and bunker frontage is not continuously visible.

## 02:29–02:42

The player scans across the sandy yard and equipment cabinets, returns to the dark bunker opening, and pulls back into the yard while fighting the Centurion.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The bunker and yard cannot be assigned uniquely to a supplied command or gate footprint.

## 02:43–02:50

Leaving the compound, the player takes a sandy passage between layered rocks, passes a small upright panel and pale dead trunk, and runs toward a natural arch. Navigation mode still labels the location Scablands at 170 seconds.

Proposed region: Scablands; native map: 1; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region label supports the broad location, not a measured native boundary.

## 02:51–02:53

Mounted on the Sparrow, the player accelerates through the arch and into a narrow rock corridor with a waypoint ahead on the right.

Proposed region: Scablands-to-Firebase Rubicon passage; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The canyon's map scope is not independently established.

## 02:54–02:58

The Sparrow banks around close canyon walls and boulders while the Ghost subtitle about locating the Spire is displayed. S040 is a candidate sequence-related volume associated through the subtitle binding, not a measured traversal.

Proposed region: Scablands-to-Firebase Rubicon passage; native map: None; confidence: low.

Source feature candidates: S040.
Controller/resource references: 3d68033c:5:6.

Uncertainty: S040 is tv_seq_d_o1_s03, resource 3d68033c:58:43, source_tag 80d0bbad, with unresolved map -1.; The sequence binding supports the displayed line's identity, not camera registration or volume-entry time.

## 02:59–03:04

The route emerges from the canyon onto a sandy cliffside approach. The Firebase Rubicon banner appears, the player dismounts, and continues toward boulders and the first visible Psion. The authored Rubicon objective point S024 provides regional context.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: S024.
Controller/resource references: 33ccb0f0:32:0, 33ccb0f0:29:44, 33ccb0f0:55:87.

Uncertainty: Map 20 follows the supplied alias and visible banner; exact entry timing is unresolved.; S024 is a regional objective anchor, not the player's position or proof the point was reached.; The controller associations are candidates for the travel-stage transition.

## 03:05–03:14

The player rounds the large dark boulder beside the right cliff, follows the descending sandy lane toward metal cover, then turns between Psions near the left boulder and right rock wall.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: S301, S303.
Controller/resource references: 21709520:29:45, 21709520:29:47.

Uncertainty: S301 tv_bubble and S303 tv_psions are regional trigger candidates only; occupancy is unproven.; No projection of this lane onto authored coordinates is available.

## 03:15–03:23

The player passes pickups and bodies, faces forward between the boulders toward the defensive position, and advances while fighting a Legionary and the Phalanx behind it.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible metal position cannot be assigned uniquely to a named bunker or defensive-wall squad.

## 03:24–03:29

The player approaches the low metal fortification, aiming past a narrow upright rock at the Phalanx, then reloads beside the fallen actors. Strip lights run along the fortification roof, and a small upright panel stands against the rocky slope beyond.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No authored object identifier securely identifies the visible panel, rock, or roof edge.

## Final visible location

```json
{
  "time_seconds": 209,
  "region": "Firebase Rubicon",
  "map_bubble": 20,
  "visible_landmarks": [
    "Low metal fortification with illuminated roof edge",
    "Narrow upright rock beside the approach",
    "Layered rocky ridge and red sand slope beyond",
    "Small upright rectangular panel against the slope",
    "Fallen armored actors near the player's path"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 20 is a region-level association supported by the Firebase Rubicon banner and supplied alias.",
    "No unique authored object or footprint identifies the final camera position.",
    "The rifle has 24 rounds after reloading; the mission remains active.",
    "No conclusion about surviving offscreen enemies or the next objective transition is supported."
  ]
}
```

