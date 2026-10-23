# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 16:30–16:37

During the cinematic, the Guardian turns toward the broad plaza stairs while the camera moves behind. The character remains near their foot, beside planted containers and the curved paving. No ascent is visible before the fade.

Proposed region: Tower plaza stairs, cinematic; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Tower naming is supported by the subtitle; no supplied mission geometry is registered to this scene.; Small displacement is difficult to separate from camera motion.

## 16:38–18:04

Black presentation and the loading emblem hide the world. The quest notification supplies a destination instruction but no observable route or current position.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The cinematic location cannot be assumed to persist as an active player position.; Any movement or destination setup behind black is unobservable.

## 18:05–18:07

The visible scene returns to a circular paved area below broad stairs, facing the central tower structure. The Guardian becomes clear in the foreground by 1086.

Proposed region: Tower Plaza, lower circular forecourt; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The HUD names the region but does not provide a native map ID.; Similarity to the cinematic viewpoint does not prove identical placement.

## 18:08–18:14

The camera surveys from the central stairs across the side buildings, perimeter railing, city panorama, suspended sphere and craft, then returns toward the stairs. The Guardian stays near the lower plaza's grass and curved paving.

Proposed region: Tower Plaza, lower forecourt beside the perimeter lawn; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera rotation dominates; a physical circular route is not established.; No compass registration or exact translation is available.

## 18:15–18:16

The Guardian walks from the circular lower paving toward the center of the broad main stair flight, between the planted containers.

Proposed region: Tower Plaza, approach to main stairs; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied volume or activity point can be associated with the approach.

## 18:17–18:20

The Guardian ascends the main stairs onto the upper forecourt, with a kiosk to the left and a tall blue-marked column to the right.

Proposed region: Tower Plaza, main stairs and upper forecourt; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible elevation change is relative to stair geometry; no source-coordinate height is registered.

## 18:21–18:26

The Guardian crosses the upper forecourt toward the central low passage beneath a railed landing, keeping the cyan display ahead-left and passing the blue column on the right.

Proposed region: Tower Plaza, upper forecourt approaching central passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The quest's Hall of Guardians destination does not independently name this visible passage.; Nearby labels and markers are not registered authored features.

## 18:27–18:29

The Guardian approaches the mouth of the passage between the flanking stairs, remaining outside its shaded interior at the last sample.

Proposed region: Tower Plaza, exterior approach to central passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No interior transition or boundary crossing is established before coverage ends.

## Final visible location

```json
{
  "time_seconds": 1109,
  "region": "Tower Plaza, exterior approach to the central passage beneath the raised landing",
  "map_bubble": null,
  "visible_landmarks": [
    "Low shaded opening directly ahead",
    "Broad stair flights flanking the opening",
    "Railed landing and cyan display above-left",
    "Tall central facade with an upper arched doorway",
    "Hanging vegetation and a large tree to the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The Guardian has not visibly entered the passage.",
    "The passage's destination is not independently established by the quest instruction.",
    "No supplied mission feature, native Tower bubble or exact coordinate is registered to this location."
  ]
}
```

