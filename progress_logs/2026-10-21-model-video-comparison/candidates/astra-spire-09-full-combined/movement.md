# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 14:50–14:58

Remain on the upper defended platform, aiming between cover ahead of the central tower and the close right-hand slanted support. Turns expose separate Phalanx and Psion targets.

Proposed region: The Legion’s Keep, upper defended approach; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional association agrees with supplied continuity and the continuous route; no exact platform-to-volume registration exists.; Enemy names alone do not justify assigning this position to S011 or S015.

## 14:59–15:12

Advance to the large black crate, pass a fallen body, and use the crate for repeated reloads and peeks toward a pale low block and dark barriers. Brief rightward turns expose incoming fire.

Proposed region: The Legion’s Keep, upper defended approach; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The crate and cover cannot be matched to specific supplied object origins.

## 15:13–15:19

Pivot toward the emblem-bearing structure for a close engagement, return to the low barriers, then move past bodies and the pale block to the sandy exit from the platform.

Proposed region: The Legion’s Keep, transition from defended platform to sandy ascent; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No visible gate operation accompanies departure.

## 15:20–15:26

Climb the sandy route between rocks, cross the ground cable or strip, and turn right into the pillar arena. This ascent is a candidate approach to the authored ascend/preboss region.

Proposed region: The Legion’s Keep, sandy ascent into the pillar arena; native map: 28; confidence: low.

Source feature candidates: S032, S014.
Controller/resource references: 33ccb0f0:29:51, f305afe6:29:50.

Uncertainty: S032 and S014 are candidate associations, not measured crossings.; The top-down and oblique atlas show broad overlapping volumes, not the visible sandy path or walkable floor.; S032 is phase 11242320; S014 is phase 811c9dc5. Their overlap does not make them one trigger.

## 15:27–15:38

Face across the arena toward the far sandy incline and leaning panels, with the tall pillar and steps on the right. Engage moving enemies, then shift left toward the rock-side ascent.

Proposed region: The Legion’s Keep, pillar arena; native map: 28; confidence: medium.

Source feature candidates: S364.
Controller/resource references: f305afe6:4:43.

Uncertainty: S364 is a plausible landmark match for the tall pillar; its origin is not the player's position.; No actor-to-squad or path-to-trigger mapping is established.

## 15:39–15:56

Climb the narrow left perimeter slope beside the rock wall, reach the leaning metal panels and pale cover, and fight along this elevated side of the arena. The pillar remains off to the player's right or behind during much of the fighting.

Proposed region: The Legion’s Keep, elevated perimeter of the pillar arena; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas does not supply a registered route or usable collision surface for this slope.

## 15:57–16:05

Turn back toward the central pillar, move along the raised sandy edge, and approach the smaller stepped console until its circular inset fills the center of the view. The console and tall pillar are spatially distinct landmarks.

Proposed region: The Legion’s Keep, circular console beside the pillar arena; native map: 28; confidence: medium.

Source feature candidates: S019, S023, S360, S361, S362, S364, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:43, f305afe6:4:46.

Uncertainty: These are candidate matches to the console/pillar assembly, not identification of every visible component.; S019 and S023 have identical authored activity-point positions. S361 and S362 are nearly coincident alternative button placements; geometry cannot select between them.

## 16:06–16:16

Stand close to the circular console for the interaction prompt and Ghost deployment, then retreat slightly while maintaining a frontal view of Ghost working around the mechanism.

Proposed region: The Legion’s Keep, circular console interaction position; native map: 28; confidence: medium.

Source feature candidates: S360, S361, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:46.

Uncertainty: Interaction proximity is visually demonstrated, but no metric acceptance radius is supplied.; S012 is nearby in authored space, but no evidence establishes the player's side of its boundary or its activation.

## 16:17–16:27

Remain near the console, watch its circular face open and illuminate, then tilt upward and adjust the view to include the taller pillar behind and to the left.

Proposed region: The Legion’s Keep, console overlooking the central pillar; native map: 28; confidence: medium.

Source feature candidates: S360, S364, S367.
Controller/resource references: 33ccb0f0:4:32, f305afe6:4:43, f305afe6:4:46.

Uncertainty: Camera tilt and small repositioning cannot be converted into source XYZ.

## 16:28–16:49

Hold a view across the paired structures and their connecting beam, then tilt upward to follow the tall pillar's separating upper blocks. End looking at the remaining column and luminous lattice, without a demonstrated departure from the console area.

Proposed region: The Legion’s Keep, console-side view of the central pillar; native map: 28; confidence: medium.

Source feature candidates: S363, S364, S365, S366.
Controller/resource references: f305afe6:4:42, f305afe6:4:43, f305afe6:4:44, f305afe6:4:45.

Uncertainty: The laser, pillar, upper object, and cable records are assembly-level candidates; the imagery does not independently identify each animated mesh.; S365's elevated origin supports an upper-assembly association but does not prove that all floating pieces are that object.

## Final visible location

```json
{
  "time_seconds": 1009,
  "region": "The Legion\u2019s Keep, console-side view toward the central pillar",
  "map_bubble": 28,
  "visible_landmarks": [
    "Remaining pale vertical pillar",
    "Small luminous lattice above the pillar",
    "Large dark structure at the left edge",
    "Dark sky and cloud band behind the pillar",
    "Yellow rifle in the foreground"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 28 is a supported regional and assembly-level association, not measured camera registration.",
    "The last view is tilted upward; the player's feet, immediate floor, and exact console distance are not visible.",
    "Most upper pieces have faded, but a luminous remnant remains.",
    "No mission-completion state or subsequent objective is established."
  ]
}
```

