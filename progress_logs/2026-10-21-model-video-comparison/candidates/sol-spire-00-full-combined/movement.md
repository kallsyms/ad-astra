# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 00:00–00:38

Exterior spacecraft shots, aerial terrain, and black transitions precede the first player view. These camera paths cannot be treated as measured player movement through mission geometry.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No cinematic-to-atlas registration or preexisting player position is available.

## 00:39–00:46

The first gameplay position is on a sandy slope overlooking distant industrial buildings. A dead tree lies left of the initial view; a banner and equipment stand beside layered rocks to the right. The player surveys these landmarks and the sky, then faces downhill. The Barrens overlay and supplied known-start context support map 18 at region level.

Proposed region: The Barrens; native map: 18; confidence: high.

Source feature candidates: S254.
Controller/resource references: none.

Uncertainty: S254 is map 18's authored tv_bubble, key 75179c09:58:52, source_tag 80d1a62d; it is regional context, not a demonstrated containment measurement.; No supplied object identifier securely matches the visible banner or equipment.

## 00:47–00:54

After mounting, the player descends away from the starting banner along sandy grooves, steering between low rocks and past a dead tree on the right.

Proposed region: The Barrens; native map: 18; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The route cannot be assigned to individual Barrens encounter volumes from the available geometry.

## 00:55–01:01

The Sparrow swings around scattered outcrops across open sand and approaches a tall dune whose dark face forms the left side of an upcoming gap. Layered rock shelves form its right side. The navigation overlay still identifies The Barrens at 61 seconds.

Proposed region: The Barrens; native map: 18; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The objective diamond gives direction without a recoverable world coordinate.

## 01:02–01:08

The player rides into the gap between the shadowed dune on the left and shelves on the right, then bends around a dark rock mass.

Proposed region: The Barrens approach toward Scablands; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The native map boundary within this connecting route is unregistered.

## 01:09–01:15

The rider emerges into a sandy hollow facing distant industrial silhouettes, makes a pronounced steering swing, and continues into another passage between layered rocks.

Proposed region: The Barrens–Scablands connecting route; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No reliable compass heading, repeated-location match, or exact boundary is available.

## 01:16–01:19

The Sparrow follows a narrow sandy corridor with a high shaded rock mass on the left and a sunlit rock slope on the right, approaching the open basin.

Proposed region: Scablands approach; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The impending location banner cannot retrospectively locate a precise volume crossing.

## 01:20–01:24

The player enters the open, HUD-labeled Scablands basin and rides toward the industrial compound. Tall rounded towers stand beyond low metal structures and segmented barricades; a low rocky lip lies across the immediate approach.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 1 follows the supplied region alias and visible banner; no particular command or gate volume is confirmed.

## 01:24–01:31

The player dismounts to the Sparrow's right, advances over or around the low rocky lip, and approaches the segmented barricades. After firing toward a gap, the view turns left toward a broad circular structure.

Proposed region: Scablands industrial compound; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible compound is not registered to a unique authored encounter footprint.

## 01:32–01:38

While reloading, the player turns back toward the barricades, engages a close shield-bearing enemy beside the covered structure, and advances toward its illuminated canopy.

Proposed region: Scablands industrial compound; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: S062 and neighboring command/gate volumes are candidates only; their boundaries cannot be matched to these player positions.

## 01:39–01:42

The player passes beneath the low canopy, moving between cylindrical banded supports and metal walls, with sand spilling into the structure. The camera briefly looks up at its roof edge and the tower above.

Proposed region: Scablands industrial compound; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied identifier securely identifies the canopy or a traversed doorway.

## 01:43–01:49

The player reaches the sandy exterior beside a tall rounded tower and a low metal wall, then aims and fights toward the tower's adjoining wall. The final view remains near this cover with enemies directly ahead.

Proposed region: Scablands industrial compound; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No transition into Firebase Rubicon or later mission region is established.

## Final visible location

```json
{
  "time_seconds": 109,
  "region": "Scablands industrial compound",
  "map_bubble": 1,
  "visible_landmarks": [
    "Tall rounded industrial tower ahead",
    "Low metal cover wall along the player's left",
    "Sandy fighting area",
    "Adjoining tall metal wall behind enemies",
    "Close bulky armored enemy and farther Centurion"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Region-level association follows the earlier Scablands banner and continuous local travel.",
    "The exact compound subarea and authored encounter volume remain unresolved.",
    "The rifle shows 24 rounds during the concluding reload, and enemies remain active ahead.",
    "No position or outcome after the 109-second sample is observed."
  ]
}
```

