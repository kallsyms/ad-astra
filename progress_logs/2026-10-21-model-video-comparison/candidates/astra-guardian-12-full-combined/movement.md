# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 19:50–19:59

Zavala's vendor interface obscures the world. The return view at 1200 places the Guardian beside his central table; remaining there during the interface is inferred.

Proposed region: Tower, Vanguard chamber, inferred during vendor interface; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Vendor portraits are not world-position measurements.

## 20:00–20:27

The Guardian is beside Zavala, the central table and a long yellow banner at 1200. Character and quest menus then obscure the world until the same vicinity reappears at 1227.

Proposed region: Tower, Vanguard chamber; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No physical trajectory can be measured through the menu interval.

## 20:28–20:37

The route leaves the table, passes the purple-robed figure, ascends the broad archway steps, continues between counters and red decorations, and exits through the far rectangular doorway to another stair landing.

Proposed region: Tower, Vanguard chamber exit and adjoining vendor hall; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: These descriptive room labels have no supplied Tower map registration.

## 20:38–20:42

The Guardian climbs an interior flight, rounds the red-and-gray wall, then ascends a wider outdoor-facing flight to the plaza with blue banners and a view of the suspended sphere.

Proposed region: Tower, stairs to outdoor plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 20:43–20:48

The Guardian turns left beside the tall blue-lit structure, crosses the paved plaza, climbs the covered stall steps and approaches Banshee-44 behind a counter surrounded by weapon racks.

Proposed region: Tower, Gunsmith stall; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The interaction radius cannot be derived from the visible Approach prompt.

## 20:49–21:18

Vendor screens hide the world until 1269, when the Guardian is again at Banshee-44's counter. The camera turns outward toward the plaza before the character screen opens at 1272. No substantial traversal is visible during this interval.

Proposed region: Tower, Gunsmith stall vicinity; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Location during menus is inferred from surrounding world views.

## 21:19–21:24

The Guardian leaves the stall, runs onto the exterior walkway with the blue-lit wall on the left and railing on the right, then reaches the red Tower Hangar sign at the building's corner.

Proposed region: Tower, exterior approach to Tower Hangar; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 21:25–21:32

Turning inward beside the sign, the Guardian follows a narrow passage through upright panels and framing, continues past crates along the slanted structural wall, then bends right toward the hangar entrance corridor.

Proposed region: Tower, passage to Tower Hangar; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Exact path curvature and jump motion between samples are unresolved.

## 21:33–21:35

The Guardian descends the short flight between tall wall panels, reaches the mesh-barrier landing and turns left. The Tower Hangar location title appears during the descent.

Proposed region: Tower Hangar entrance; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: HUD-title presentation cannot locate the exact region sensor.; Tower Hangar is not assigned to the supplied mission's map 13.

## 21:36–21:42

The route crosses the industrial hangar toward the broad staircase beneath red conduits, climbs to the raised work area and approaches Amanda Holliday beside the large orange display.

Proposed region: Tower Hangar, route to Amanda Holliday's workstation; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied Tower feature or controller identifier can be justified for this route.

## 21:43–21:49

The last world view is at Amanda Holliday's workstation. Her loading and reward interfaces then obscure the world; continued presence at the workstation is inferred.

Proposed region: Tower Hangar, Amanda Holliday's workstation; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The portrait and reward interface do not provide a world pose.

## Final visible location

```json
{
  "time_seconds": 1309,
  "region": "Tower Hangar, Amanda Holliday's workstation; inferred while vendor interface is open",
  "map_bubble": null,
  "visible_landmarks": [
    "Last world view at 1303: workstation reached from the broad metal stairs",
    "Large orange display beside Amanda Holliday",
    "Industrial framing and mesh structures around the raised work area",
    "At 1309: Amanda's A Titan Rises ship-reward interface obscures the world"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The latest physical location observation is 1303.",
    "The ship reward is offered but not visibly claimed.",
    "No Tower map identifier or registered player transform is supplied."
  ]
}
```

