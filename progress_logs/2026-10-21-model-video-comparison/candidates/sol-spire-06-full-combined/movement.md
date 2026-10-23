# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 09:50–10:01

Climb beside red machinery onto the pipe-side platform, approach low barriers, and track enemies toward the rock beneath the paired blue pipes. The red circular bulkhead remains across the combat space.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional attribution combines visual continuity with the later Iron Line banner and supplied alias.; The platform and enemy paths have no registered atlas coordinates.

## 10:02–10:11

Look back toward the circular bulkhead, fire down between rocks, circle the orange spherical tanks, and face the broad ribbed ramp before turning back during a reload.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible ramp and tanks are not individually identified in the supplied feature records.

## 10:12–10:19

Survey the lower route and rock islands, turn upward toward the pipe-side platform, fire at a raised enemy, then rotate toward the red side of the chamber.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera rotation does not provide measured displacement or altitude.

## 10:20–10:27

Ascend the ribbed ramp onto the brighter platform, pass pale housings, and round the gray equipment barricade toward the rocky gap leading to a circular tunnel.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The tunnel and barricade cannot be matched to a particular authored object origin.

## 10:28–10:35

Fight along the tunnel sightline, retreat behind the gray barricade, and circle the equipment toward the tall pale pillar.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No tunnel threshold crossing or authored trigger acceptance is demonstrated.

## 10:36–10:47

Look and fire down around the pillar and cabinets, then turn toward the red wall and fight along the raised platform edge.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No enemy can be tied to a specific native wave or entry door.

## 10:48–10:58

Move tightly along the red wall, look down beside stacked cylinders, perform an electrical attack in that area, and return across the platform past bodies and pale housings.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Attack effects obscure the exact landing position and intervening path.

## 10:59–11:11

Turn among the pale equipment housings and red machinery while fighting surviving enemies at close range, including a shield-bearing actor beside a housing.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Combat overlays and close cover prevent precise route registration.

## 11:12–11:18

Descend toward perforated flooring and a green glow among bodies, then turn uphill toward the red gate as the Ghost subtitle and Open the Gate objective are displayed.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies the pickup location.; Neither subtitle timing nor the objective display establishes a spatial trigger crossing.

## 11:19–11:25

Run up the central approach and stop at the red gate's circular fitting. Its objective marker and deployment prompt support a candidate association with the authored door-button destination.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S022, S353, S359.
Controller/resource references: 33ccb0f0:32:19, 33ccb0f0:4:22, 33ccb0f0:61:96, db9e22b4:4:1.

Uncertainty: Feature association is functional and regional, not a registered camera pose.; S022 is an activity point and S353/S359 are object origins, not player positions.; Objective and slot-reference controllers retain placement map -1 despite their map-9 scope.

## 11:26–11:35

Remain immediately in front of the gate during Ghost deployment and scanning. The floating device appears beside the fitting, matching the authored nearby Ghost/button cluster in function.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S358, S359, S353.
Controller/resource references: 33ccb0f0:4:12, 33ccb0f0:4:22, db9e22b4:4:1.

Uncertainty: The blue device is visually consistent with the Ghost placement but lacks an actor-to-source registration.; Shared device-group membership does not supply the runtime completion predicate.

## 11:36–11:43

Continue facing the same fitting as scanning disappears, the Iron Line banner and Storm the Keep objective appear, and the circular mechanism rotates.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S353, S359.
Controller/resource references: db9e22b4:4:1, 33ccb0f0:4:22, 33ccb0f0:32:19.

Uncertainty: The location banner is delayed presentation at an apparently unchanged position.; Storm the Keep does not prove map-28 entry.

## 11:44–11:49

Step away toward the adjoining slope, turn back to reveal the opened gate passage, then move beside pale equipment and red framework and look back into the combat chamber.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S353.
Controller/resource references: db9e22b4:4:1.

Uncertainty: The gate association remains a candidate match.; No traversal of the opening or departure from the chamber is shown.

## Final visible location

```json
{
  "time_seconds": 709,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Close pale equipment housing with an orange band",
    "Red vertical gate-side framework",
    "Gray equipment barricades across the chamber",
    "Tall pale pillar beyond the cover"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The gate passage was visibly open at 706\u2013707, but the player is not shown traversing it.",
    "The final view faces back toward the combat chamber; no map-28 or Keep entry is established.",
    "The precise side of each gate component and player coordinates are unregistered.",
    "The interval after the 709 sample through 710 is unavailable."
  ]
}
```

