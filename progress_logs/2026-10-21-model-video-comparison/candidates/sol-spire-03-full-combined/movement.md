# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 04:50–04:58

Move across the metal equipment yard between low barriers, fire across cover toward the rocks, then turn toward a close enemy beside circular-faced machinery.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region-level continuity is consistent with previous-context.json and current scenery; no exact atlas feature or camera pose is registered.

## 04:59–05:08

Thread between housings and paired equipment blocks into a sandy rock-side lane, then pivot toward the raised platform under the overhang.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The platform and equipment cannot be assigned to a named squad's location from names alone.

## 05:09–05:19

Fight from the sandy area below the raised platform, then turn right toward a close Phalanx beside equipment. The broad ramp remains across the yard.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Local displacement during bright impacts is difficult to separate from camera rotation.

## 05:20–05:30

Face the broad metal ramp, shoot toward its landing and the circular entrance to its right, then advance up the ramp past stacked cylindrical containers.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ramp is visually clear but has no independently matched supplied feature ID.

## 05:31–05:45

Fight around the upper landing's equipment, looking between circular-faced blocks, cylindrical container stacks, and the large circular entrance. The Colossus becomes visible to the entrance's right.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Overlapping atlas volumes S041, S302, and S303 do not establish which, if any, the player occupies.

## 05:46–05:58

Retreat against a tall dark housing, remain close behind it while switching weapons and reloading, then repeatedly peek toward the entrance and Colossus.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The cover housing has no secure authored origin match.

## 05:59–06:04

Leave cover, cross the yard past bodies and dropped items, turn toward the circular entrance, and approach its threshold.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Entering the passage is visible, but its native bubble assignment is not independently measured.

## 06:05–06:14

Run down the cylindrical passage beneath a red pipe into a chamber with standing work lights. Look into an equipment recess containing red containers, then turn toward the next circular opening.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Confidence concerns the visible route. The connector's map and exact authored boundary remain unresolved; S042 is not assigned to this chamber.

## 06:15–06:22

Pass through the next rounded doorway, climb the amber-lit metal incline, round its upper bend, and approach daylight through a damaged opening.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied geometry registers this incline or a precise Rubicon Wastes entry plane.

## 06:23–06:24

Reach the outdoor canyon mouth beside a dead tree; cliffs and the large distant wall are visible as the Rubicon Wastes banner appears.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 14 follows the supplied region alias and visible banner, not a measured camera-to-map registration.

## 06:25–06:32

Turn right around the dead tree and climb the sandy path between rocks toward the observation tower. Follow the thick cable toward its lower platform. S025 is a candidate authored destination for this tower-directed travel, rather than a measured point reached here.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025.
Controller/resource references: 33ccb0f0:32:3.

Uncertainty: The destination association is provisional. The objective controller retains map -1 with broader placement scopes, while S025 is explicitly on map 14. No arrival threshold is demonstrated.

## 06:33–06:43

Approach the tower's dark lower wall while engaging enemies along its base. Follow the cable past fallen actors toward a circular-faced equipment block on the right.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The tower is visible, but the camera cannot be registered to S176 or another exact volume.

## 06:44–06:49

Look along the tower base, turn around its right side, and follow the cable toward the pale dead tree and rock wall. Finish aiming at two close Phalanxes beside that wall.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No tower ascent, terminal approach, or exact authored trigger crossing is established.

## Final visible location

```json
{
  "time_seconds": 409,
  "region": "Rubicon Wastes",
  "map_bubble": 14,
  "visible_landmarks": [
    "Rock wall beside the observation tower approach",
    "Pale dead tree at the right edge",
    "Two close shield-bearing enemies",
    "Nearer Phalanx centered in the rifle sight"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Region and map association follow the displayed Rubicon Wastes banner, supplied alias, and continuous outdoor route.",
    "No exact authored feature or camera position is registered.",
    "The player is firing at the final sample; target outcomes and behavior after 409 are unseen."
  ]
}
```

