# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 13:10–13:16

The cinematic Guardian walks across cracked hangar flooring with Ghost beside the left shoulder, approaching the ship shown in the following wide shot. Camera movement toward the Guardian contributes to the apparent approach.

Proposed region: Ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: Map 13 is a regional association supported by the ship-and-wires context and outro scope, not a measured camera registration.; The cinematic controller has placement map -1 and map-13 state-index-1 scope.; G137 and G138 belong to map-13 state index 0; their existence does not prove that these exact object instances are animated in the cinematic.

## 13:17–13:30

The Guardian stands below and faces the suspended ship near its central access scaffold. Ghost flies along the hull while the camera cuts between wide, overhead, rear and close views.

Proposed region: Ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: Ghost's path and cinematic camera cuts are not player movement.; No authored volume crossing can be measured.

## 13:31–13:44

The Guardian takes a short approach toward the scaffold beneath the ship and then looks upward. The surrounding rounded container, scaffold and ship remain consistent across cuts.

Proposed region: Ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The nearby authored objective points G052 and G054 are not registered destinations for this walk.; No visible interaction establishes that approaching the scaffold starts the ship.

## 13:45–13:59

The Guardian remains on the hangar floor while the ship powers up and rises overhead toward the damaged roof opening. The increasing separation is ship motion, accompanied by changing camera angle.

Proposed region: Ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The roof opening is visible scenery without an independently matched feature ID.; No position inside a trigger volume is established.

## 14:00–14:10

The Guardian stays beneath the hovering ship, turns toward the darker opening containing alien figures, and is then enveloped by a blue segmented disappearance effect.

Proposed region: Ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 992bb471:6:29.

Uncertainty: Transport aboard is suggested, but no destination position or completed boarding is visible.; The alien opening cannot be assigned to G136 merely from its exit-gating name.

## 14:11–14:18

The camera follows the ship climbing and rotating through the open roof, then looks back down at three aliens on the hangar floor. The Guardian's body is no longer shown.

Proposed region: Ship hangar and roof opening, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 992bb471:6:29.

Uncertainty: The setting association does not locate the unseen Guardian.; The ship's cinematic trajectory is not supplied as authored geometry.

## 14:19–14:29

Exterior cameras show the ship rising above industrial roof pipes and broken panels, banking, and flying toward the distant skyline. A hooded observer stands on the rooftop in the foreground.

Proposed region: Industrial rooftop exterior, unlocalized cinematic setting; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: 992bb471:6:29.

Uncertainty: The outro controller is a sequence-level candidate; its map-13 scope does not register every exterior shot to map 13.; The observer is not identified as the player.; The Guardian's presence inside the departing ship is inferred from the transport sequence.

## 14:30–14:37

The exterior shot fades out, followed by black loading and then a menu background. No character route is visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No world-space continuity or destination can be measured across this transition.

## 14:38–14:52

Advancement and Activity Rewards interfaces occupy the screen. The displayed character model does not supply a world location.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Menu presentation cannot establish movement to the City, Tower or any mission-map location.

## 14:53–15:09

Black loading continues, temporarily overlaid by the ship reward notification. There is no visible environment or character movement.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The destination remains unseen at the end of coverage.

## Final visible location

```json
{
  "time_seconds": 909,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [],
  "player_xyz": null,
  "uncertainty": [
    "The final frame is black loading with a geometric emblem; no current world location is visible.",
    "The last geographic view is the industrial rooftop departure scene at 869, which is not registered to a mission map bubble.",
    "The Guardian is last directly visible at 850 during the blue disappearance effect in the hangar.",
    "Transport aboard the departing ship is supported by presentation but its destination position is not shown.",
    "No arrival at the City, Tower or another playable destination is covered."
  ]
}
```

