# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 08:10–08:12

Ride through the enclosed metal connector toward a circular bulkhead, passing freestanding equipment and cables.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative motion is clear, but this tunnel section is not registered to the atlas.

## 08:13–08:21

Dismount, climb a metal ramp, turn through the connector and continue uphill toward equipment under a vertical lamp. S026 is an authored gatehouse travel destination, not a measured location reached here.

Proposed region: unknown; native map: None; confidence: medium.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:32:9, 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: Map-9 destination S026 cannot locate the player within the connector.; Objective controller 33ccb0f0:32:9 has unresolved placement map -1 despite its map-9 scope record.

## 08:22–08:26

In banner-identified Iron Line, pass between equipment and through the blue-lit circular structure into rock. S045 is a candidate approach-dialogue volume, retaining unresolved map -1.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S045.
Controller/resource references: 3d68033c:5:13.

Uncertainty: Map 9 follows the supplied region alias, not camera registration.; Neither S045 membership nor the circular structure's authored object identity is proven.

## 08:27–08:37

Follow the rocky approach toward the industrial chamber, then face its central ramps and far wall. S046 provides a candidate spatial association for the trap subtitle; S020 identifies the authored wall-directed objective destination farther within the gatehouse.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S046, S020.
Controller/resource references: 3d68033c:5:14, 33ccb0f0:32:13.

Uncertainty: The subtitle match supports sequence context, not a measured crossing of S046.; The objective marker is not geometrically registered to S020.

## 08:38–08:45

Turn left around the large housing and twin-tube lamp, climb into a rocky recess, follow its slope and turn back toward the chamber.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature is independently matched to this recess.

## 08:46–08:51

Rejoin the chamber edge and ascend the left dirt slope through a lit rock gap. The ambush objective appears at the gap's far side. S031 is the relevant authored wall-trigger candidate, but the route cannot be plotted inside its footprint.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S031.
Controller/resource references: 33ccb0f0:29:47, 33ccb0f0:32:13, 33ccb0f0:32:16.

Uncertainty: The visible gap is not established as the exact sensor boundary.; The objective controllers retain placement map -1 and are distinct from the map-9 player trigger.

## 08:52–09:01

Move and scan among central ramps, machinery and rock islands, revealing red-lit upper platforms to the right and enemies above the lower route.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: db9e22b4:3:6.

Uncertainty: The gatehouse AI objective supplies encounter context, not a registered position or proof of active policy.

## 09:02–09:12

Fight along the lower route beside the white support, red-lit opening and equipment rack, then move back past rock cover and a portable lamp toward the central ramp.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative landmarks are clear; no individual firing position is registered to authored XYZ.

## 09:13–09:23

Engage enemies on the blue-pipe ledge, turn to a close attacker beside the rock and lamp, then advance up the central metal ramp while reloading.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The blue pipes are visual landmarks without an identified atlas origin.

## 09:24–09:40

Cross the machinery and horizontal-cylinder side onto the red-lit upper platform. Move around red cover, pale equipment and stacked spherical containers, engaging enemies on adjoining ramps.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Elevation changes are visible, but their authored heights and traversal boundaries are unknown.

## 09:41–09:47

Turn from the pipe-side aisle to a red vertical panel and approach its circular fitting at close range. The clustered authored wall, door and button features provide candidate associations for this destination, not a confirmed panel registration.

Proposed region: Iron Line; native map: 9; confidence: low.

Source feature candidates: S020, S022, S029, S353, S359.
Controller/resource references: db9e22b4:4:1, 33ccb0f0:4:22, 33ccb0f0:32:19, 33ccb0f0:61:96.

Uncertainty: These authored origins cluster near the same wall destination across different phases.; There are multiple door-like structures in the chamber.; Proximity to the visible fitting does not prove button use or objective activation.

## 09:48–10:01

Leave the panel, climb the adjacent ramp and move toward low cover beneath the blue pipes, tracking ground and airborne enemies across the upper platform and toward the rock below the pipes.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No visible enemy trajectory is registered to an authored squad entry point.

## 10:02–10:09

Look back toward the red-framed circular bulkhead, fire down into the lower route, then turn around large orange spherical tanks toward the metal ramp. The final view aims up its base toward pale equipment cover.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The final ramp is identified visually, without an exact atlas coordinate or feature match.

## Final visible location

```json
{
  "time_seconds": 609,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Base of a broad metal ramp with parallel pale ribs",
    "Pale equipment housing above the ramp",
    "Large orange spherical tanks immediately behind the preceding route",
    "Red-lit industrial structures around the rocky chamber"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The player is still firing at an enemy; no ambush completion or subsequent gate-opening state is shown.",
    "The ramp is not registered to a supplied feature origin or measured coordinate.",
    "The final second through 610 is not supplied."
  ]
}
```

