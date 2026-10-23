# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 16:30–16:33

During the cinematic, the Guardian turns toward the central staircase and advances a short distance as the camera moves behind. The floating companion travels ahead toward the landing.

Proposed region: Tower plaza approach, cinematic view; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative staging is visible; player-driven movement and exact translation are not established.; No supplied Tower geometry is registered to this scene.

## 16:34–16:37

The Guardian remains near the foot of the broad steps, facing the white central structure, until the shot fades.

Proposed region: Tower plaza approach, cinematic view; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Small posture shifts are not enough to define a further route.

## 16:38–18:04

The environment is hidden throughout black loading. Quest UI appears temporarily, but neither a travel route nor a runtime player position is visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The cinematic location cannot be carried forward as a measured playable spawn.; The quest's stated destination is not evidence of the player's current location.

## 18:05–18:07

The post-loading view appears at the circular paved approach below the broad central steps. The Guardian becomes clearly visible facing inward, with planters to either side.

Proposed region: Tower Plaza, The Last City, Earth; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region is established by visible location text, not by the mission atlas.; The exact arrival transform and relationship to the cinematic actor placement are unknown.

## 18:08–18:14

The camera circles the Guardian's immediate position: central steps, side building, grassy edge, City overlook and sphere, nearby craft, then the inward plaza view again. The actor stays in the same general lower terrace area.

Proposed region: Tower Plaza, lower terrace beside the City overlook; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Minor actor displacement is possible; the camera orbit does not establish a circular traversal.; The visible craft cannot be matched to G137 solely because both are ships.

## 18:15–18:19

The Guardian walks directly inward, approaches and ascends the first broad staircase, and reaches the upper paved plaza between the planters.

Proposed region: Tower Plaza, central approach stairs; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature bounds this staircase or supports an exact crossing time.

## 18:20–18:25

The Guardian crosses the upper plaza along its central axis, leaving the low kiosk on the left and the columns and nearby figures on the right, heading toward the lower opening beneath the central raised landing.

Proposed region: Tower Plaza, upper central paving; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Travel is consistent with following the displayed destination, but the destination of this opening is unverified.

## 18:26–18:29

The straight approach continues toward the dark opening under the landing, between the two flanking staircases and banner poles. The Guardian has not visibly crossed the opening's threshold in the final sample.

Proposed region: Tower Plaza, approach to the lower central passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Hall of Guardians entry is not established.; The 1110-second endpoint is not supplied.

## Final visible location

```json
{
  "time_seconds": 1109,
  "region": "Tower Plaza, approach to the lower central passage beneath the raised landing",
  "map_bubble": null,
  "visible_landmarks": [
    "Dark lower opening beneath a raised central landing",
    "Broad staircases flanking the opening",
    "Railings and tall banner poles",
    "Pale cyan panel on the upper landing",
    "Rounded illuminated recess in the white central structure",
    "Red-leaved tree to the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The Guardian remains visibly outside the lower opening.",
    "The passage destination and Hall of Guardians entry are unconfirmed.",
    "No Tower map ID, camera registration or exact player transform is supplied.",
    "No frame at 1110 is available."
  ]
}
```

