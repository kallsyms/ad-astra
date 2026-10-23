# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 18:10–18:14

At the outer Tower terrace, the camera surveys the City, sphere and adjacent craft, then turns toward the plaza stairs. Most apparent directional change is camera motion around the Guardian.

Proposed region: Tower Plaza, outer overlook; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied Tower registration supports a map assignment or exact position.

## 18:15–18:19

Walk straight inward between planters and ascend the first broad staircase to the upper plaza.

Proposed region: Tower Plaza, central approach stairs; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The stairs have no verified authored feature in the supplied atlas.

## 18:20–18:36

Cross the plaza along its central axis, leaving the kiosk left and the tall columns right. Approach the lower central opening beneath the raised landing, between the two flanking upward staircases and banner poles.

Proposed region: Tower Plaza, route to the lower central passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Marker positions do not supply measured player coordinates.; No spatial trigger is identified by the static mission records.

## 18:37–18:42

Descend beneath the landing into the covered passage toward the illuminated circular crest wall. This confirms the passage entry that remained unresolved in the previous context.

Proposed region: Tower, passage beneath the central landing; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visual threshold cannot be equated with native bubble or sensor timing.

## 18:43–18:53

Turn left before the crest wall, pass its planted edge into the darker side corridor, then turn right and descend beside a railing toward the wide doorway into the bannered hall.

Proposed region: Tower, lower connecting passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: These are relative turns in the visible route, not registered world headings.

## 18:54–19:06

Enter the hall, pass Lord Shaxx on the right, and continue across the circular floor motif between counters toward the opposite tapered doorway.

Proposed region: Tower, bannered vendor hall; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region description is based on visible landmarks, not an atlas alias or displayed region banner.

## 19:07–19:15

Continue through the dim corridor with crates on the right and floor-level lights toward the chamber enclosed by curved ribs.

Proposed region: Tower, corridor to the Vanguard chamber; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No authored doorway, loading volume or activity transition is identified.

## 19:16–19:23

Enter the chamber at its elevated edge, approach the steps, and descend to the table floor. Ikora stands by the near side of the table; the route angles along its right side.

Proposed region: Tower, Vanguard chamber; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Vanguard chamber is a descriptive identification supported by NPC labels.; Its formal bubble and physical bounds are unavailable.

## 19:24–19:30

Pass Ikora without opening her interface, continue along the table's right perimeter toward Zavala at the far end, then turn left to face him at interaction distance.

Proposed region: Tower, Vanguard chamber beside Zavala; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The prompt suggests interaction eligibility but supplies neither an exact distance nor a native sensor identifier.

## 19:31–19:59

World position is hidden by the vendor transition and Zavala interface. Remaining beside Zavala is consistent with the uninterrupted interaction and the subsequent world view, but no movement can be measured during the menu.

Proposed region: Tower, Vanguard chamber beside Zavala, inferred during menu; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Menu imagery is not a world-position observation.

## 20:00–20:00

The world view returns beside Zavala at the table, with the hanging yellow banner and broad rear steps nearby.

Proposed region: Tower, Vanguard chamber beside Zavala; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Exact orientation and position remain unregistered.

## 20:01–20:09

The character and equipment menus obscure the world. No further physical traversal is visible; Zavala's vicinity is the last directly observed location.

Proposed region: Tower, Vanguard chamber beside Zavala, last observed at 1200; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The inventory character model is not a registered world pose.

## Final visible location

```json
{
  "time_seconds": 1209,
  "region": "Tower, Vanguard chamber beside Zavala; last directly visible at 1200",
  "map_bubble": null,
  "visible_landmarks": [
    "At 1200: Commander Zavala beside the central table",
    "At 1200: long yellow hanging banner",
    "At 1200: broad rear steps and curved chamber structure",
    "At 1209: character menu obscures the world"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The latest world-space observation is 1200, not the inventory character model at 1209.",
    "No subsequent world movement is visible.",
    "No supplied Tower map registration or exact player transform is available."
  ]
}
```

