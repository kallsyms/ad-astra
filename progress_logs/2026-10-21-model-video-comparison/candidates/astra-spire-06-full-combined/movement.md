# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 09:50–10:01

Advance past red cabinets onto the pipe-side platform, using low barriers while facing the circular passage and then the rock opening beneath the blue pipes.

Proposed region: Iron Line, pipe-side combat platform; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional association is supported by continuous chamber landmarks and the later Iron Line banner.; The blue pipes and low barriers have no independently registered atlas identifiers.

## 10:02–10:11

Turn across the chamber toward the circular door and aim into the lower rocky lane. Move beside orange cylinders at the ribbed ramp, engage its approach, then turn back toward the chamber.

Proposed region: Iron Line, lower-lane overlook and cylinder-side ramp; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative elevation is visible, but authored Z coordinates cannot be assigned.; The circular door remains distinct from the later small interaction fitting.

## 10:12–10:19

Sweep along the metal walkway beside rock outcrops, look upward toward the blue-pipe ledge, and engage an elevated enemy before turning toward the main ramp.

Proposed region: Iron Line, walkway below pipe-side ledge; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No measured route or camera pose connects this walkway to an exact source-space line.

## 10:20–10:35

Ascend the ribbed ramp to the bright platform, pass white cabinets, and approach a gray equipment barrier overlooking the lower circular passage. Fire down the passage, withdraw behind the barrier, and circle toward the white column.

Proposed region: Iron Line, upper equipment platform; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas has no environment surfaces with which to register the platform edge or barrier.; S354–S357 are authored elevated door origins, but none can be selected as the visible circular passage from these images.

## 10:36–10:49

Fight around the white column and adjacent gray cabinets, then turn toward the red wall and retreat along the ramp into close red-wall cover.

Proposed region: Iron Line, column platform and red-wall side; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera turns and combat occlusion prevent a precise continuous trajectory.

## 10:50–11:00

Look down from the red-wall side toward enemies near stacked cylinders, perform an electrical leap-and-impact attack, then move back among bodies and white cabinets while scanning the chamber.

Proposed region: Iron Line, red-wall ledge and equipment platform; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The brief third-person view and bright effects obscure the exact landing point.

## 11:01–11:16

Fight between white cabinets on the upper platform, then turn toward the lower floor and descend past bodies to the grated area with a green pickup and gray equipment.

Proposed region: Iron Line, equipment platform to lower grated floor; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The descent is visually supported, but no supplied feature uniquely identifies the pickup area.

## 11:17–11:25

Turn from the lower floor and run up the central ramp toward the large red gate. Stop directly before its circular interaction fitting. The marked destination and accepted interaction site plausibly correspond to the authored gate-button cluster.

Proposed region: Iron Line, red gate approach and interaction fitting; native map: 9; confidence: medium.

Source feature candidates: S022, S353, S359.
Controller/resource references: 33ccb0f0:32:19, 33ccb0f0:4:22, 33ccb0f0:61:96, db9e22b4:4:1.

Uncertainty: These are functional and clustered-position associations, not camera registration.; S022 is an activity point and S353/S359 are object origins; none is a measured player position.; The objective and slot-reference controllers retain placement map -1 despite a map-9 scope.

## 11:26–11:43

Remain close to the gate while Ghost is deployed beside the fitting, works to its right, disappears, and the circular mechanism rotates. There is little visible player translation during this sequence.

Proposed region: Iron Line, closed gate interaction site; native map: 9; confidence: medium.

Source feature candidates: S022, S353, S358, S359.
Controller/resource references: 33ccb0f0:4:12, 33ccb0f0:4:22, 33ccb0f0:32:19, db9e22b4:4:1.

Uncertainty: The Ghost object's authored position near the button supports the association but does not prove the visible instance ID.; The Iron Line banner confirms the displayed region, not a newly crossed spatial boundary.

## 11:44–11:49

Step and turn along the gate-side ramp, look toward the opening between red panels, then move beside a tall cabinet and red supports and look back into the chamber.

Proposed region: Iron Line, gate-side ramp and equipment recess; native map: 9; confidence: medium.

Source feature candidates: S353.
Controller/resource references: db9e22b4:4:1.

Uncertainty: S353 remains a candidate gate association.; Neither crossing the gate nor entering map 28 is established.; The final cabinet and supports lack registered feature IDs.

## Final visible location

```json
{
  "time_seconds": 709,
  "region": "Iron Line, gate-side equipment recess overlooking the combat chamber",
  "map_bubble": 9,
  "visible_landmarks": [
    "Tall gray cabinet with a light-colored band immediately to the left",
    "Red structural uprights beside the viewpoint",
    "Gray equipment barriers across the platform",
    "Tall white column in the chamber",
    "Red-lit circular doorway beyond the equipment"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The regional association is supported by the Iron Line HUD banner and continuous chamber landmarks.",
    "The gate has visibly opened, but player passage through it is not established.",
    "No transition into The Legion's Keep or map 28 is demonstrated.",
    "No frame 710 is supplied."
  ]
}
```

