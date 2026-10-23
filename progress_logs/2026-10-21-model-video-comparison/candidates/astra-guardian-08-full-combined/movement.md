# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 13:10–13:14

The cinematic Guardian walks across the cracked hangar floor, with a red horizontal tank and pillars behind and Ghost alongside. The view moves closer as the walk ends.

Proposed region: Ship hangar, cinematic staging; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: Map 13 is a contextual setting association, not camera registration.; G137 and G138 identify gameplay ship and wire landmarks; their identity with cinematic object instances is unverified.; The candidate outro controller has placement map -1 and separate scope 439d9d22/13/1.

## 13:15–13:30

The Guardian remains beneath the elevated ship near a ladder and rounded tank. Ghost moves from the Guardian's vicinity to the hull and along its surface. Wide, overhead, rear and close-up cuts change viewpoint without demonstrating player travel between camera positions.

Proposed region: Ship hangar beneath the elevated vessel; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The rendered atlas and exact records place ship and wire origins near one another but supply no floor or cinematic camera poses.; No authored sensor boundary crossing can be inferred from these cuts.

## 13:31–13:44

The Guardian takes a few steps within the floor area below the ship, near the ladder and rounded tank, then watches the vessel power up. Camera cuts alternate between the floor observer and hull.

Proposed region: Ship hangar, floor beside the ship support area; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: Step direction and distance cannot be registered in source coordinates.; Nearby authored activity points and volumes do not establish an interaction location or activation event.

## 13:45–14:09

The Guardian remains on the hangar floor while the ship rises overhead toward the roof opening. The Guardian looks up, then turns toward another part of the room. Shots of the broken wall opening show alien figures, but do not show the Guardian walking there.

Proposed region: Ship hangar below the ascending vessel; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The ship's ascent is distinct from player movement.; The alien entrance cannot be reliably assigned to a particular authored gate, volume or squad.; Source object origins are static landmarks, not the ship's animated positions.

## 14:10–14:16

A transport effect envelops the Guardian below the ship. Subsequent shots follow the vessel upward through the broken roof, with no visible walking or climbing aboard.

Proposed region: Hangar floor to departing ship; boarding inferred; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 992bb471:6:29.

Uncertainty: Map 13 describes the departure setting, not a verified interior ship location.; The transport destination and any gameplay player-entity relocation remain hidden.

## 14:17–14:25

The camera briefly looks down at aliens remaining inside, then cuts outside as the ship clears roof framing, turns and flies away over the industrial complex. The Guardian is not directly visible.

Proposed region: Industrial hangar roof and departure airspace; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:29.

Uncertainty: The exterior remains part of the cinematic presentation, but no supplied geometry registers it to a native map.; The departing ship is the likely narrative carrier of the Guardian; no onboard view verifies the player location.; The cinematic controller remains a contextual candidate, not a verified binding for each shot.

## 14:24–14:31

The viewpoint settles beside roof pipes on a hooded observer watching the distant ship. This is observer and camera staging, not evidence that the Guardian moved onto this roof.

Proposed region: Unregistered industrial rooftop viewpoint; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: 992bb471:6:29.

Uncertainty: The observer's identity is not established by supplied text.; Player location is hidden after transport and departure.; No mission map ID is assigned to the rooftop.

## 14:32–14:37

The cinematic gives way to black loading and then a menu background; no spatial path is visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Any relocation, phase transfer or destination preparation occurs out of view.

## 14:38–14:52

Advancement and Activity Rewards occupy the screen. The displayed Guardian model is a menu presentation and supplies no world position.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No physical movement or destination is observable from the menu sequence.

## 14:53–15:09

Black loading continues, briefly overlaid by the ship reward notification. There is no visible world scene to localize.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither the City, Tower nor orbit can be assigned as an observed destination.

## Final visible location

```json
{
  "time_seconds": 909,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [],
  "player_xyz": null,
  "uncertainty": [
    "The final view is black loading with a geometric indicator, not a world scene.",
    "The Guardian was last directly visible undergoing the transport effect beneath the ship at 850.",
    "Travel aboard the departing ship is strongly suggested by the cinematic, but the destination and runtime player position remain unobserved.",
    "The rooftop observer is not evidence of the Guardian's location."
  ]
}
```

