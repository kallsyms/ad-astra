# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 11:30–11:35

Advance across the pale exterior ground toward the already-open garage entrance, keeping the yellow industrial vehicle on the right of the approach.

Proposed region: Exterior entrance forecourt continuing from the previous chunk's Divide route; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The previous context's map-12 assignment remains contextual; the supplied geometry does not uniquely register this doorway.

## 11:36–11:40

Pass inside, turn past a red covered object and storage shelving, confront an enemy beside crates, then turn toward the metal steps.

Proposed region: First interior rooms beyond the exterior entrance; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Confidence concerns visible relative movement; the native map transition is unresolved.

## 11:41–11:50

Climb the steps and grated walkway, pass shelving and orange panels, then turn through the brighter yellow-and-white room and its doorway. G100 is a broad contextual approach-volume candidate.

Proposed region: Interior approach to Dock 13; native map: None; confidence: low.

Source feature candidates: G100.
Controller/resource references: 3c2f5ed5:29:53.

Uncertainty: G100 has source map -1, not map 13. Its wide footprint and name do not establish a crossing at any particular frame.; The displayed jumpship subtitle does not locate the player within the ship chamber.

## 11:51–12:01

Round the yellow windowed partition into an equipment room, advance to the large central enclosure, and move around the windowed divider through a side opening.

Proposed region: Dock 13 approach rooms; native map: 13; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Dock 13 HUD text and continuous travel toward the authored hangar support the broad association; they do not precisely identify the bubble-entry time or individual room volumes.

## 12:02–12:11

Fight through the doorway into a control-room-like space, follow enemies through the opening beside the partly raised yellow shutter, then turn across the next room toward the damaged broad entrance.

Proposed region: Dock 13 rooms immediately before the ship chamber; native map: 13; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible shutter cannot be uniquely identified as the authored gating object G135.; No change in door collision or opening state is established.

## 12:12–12:18

Reach the threshold overlooking the ship chamber, with the red tank left and stairs beside the damaged pillar right. Face and fire toward the elevated ship. The ship and surrounding cables provide a plausible landmark match to G137 and G138; G101 and G065 remain candidate approach volumes.

Proposed region: Dock 13 ship-chamber entrance; native map: 13; confidence: medium.

Source feature candidates: G137, G138, G101, G065.
Controller/resource references: 062dd95d:4:2, 062dd95d:4:3, 3c2f5ed5:29:54, 992bb471:29:41.

Uncertainty: The ship landmark supports chamber identity, not camera registration.; The rendered volumes are not walls; neither G101 nor G065 has a proven visible crossing.; G101 and G065 belong to different authored phases.

## 12:19–12:27

Move left past the red rounded tank, use a tall dark enclosure for cover, peek toward the ship, then circle back around the cover and select the shotgun.

Proposed region: Dock 13 ship chamber, entrance-side cover; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 062dd95d:4:2.

Uncertainty: G137 anchors the chamber only; the red tank and dark enclosure have no uniquely identified supplied object records.

## 12:28–12:36

Advance under the ship toward the enemies, shift beside a structural support and low crates, then retreat and turn around partitions while alternating weapons.

Proposed region: Dock 13 ship chamber, open floor and support columns; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 062dd95d:4:2, 062dd95d:4:3.

Uncertainty: The combat route cannot be converted into exact crossings of G045, G047, or G062 without a registered pose.

## 12:37–12:48

Loop around the low crate and vertical support, briefly withdraw through a side gap, then return toward the support and pale floor unit to engage the Captain and Shank at close range.

Proposed region: Dock 13 ship chamber, central supports; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 062dd95d:4:2.

Uncertainty: Rapid camera turns obscure parts of the loop, and repeated enemy appearances need not indicate new spawns.

## 12:49–13:00

Move beside the pale rounded floor unit, turn toward the narrow rack beneath the ship, approach and shoot the Dreg beside it, then stop advancing and raise the view toward the hull.

Proposed region: Dock 13 floor beneath the ship; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 062dd95d:4:2, 062dd95d:4:3.

Uncertainty: The equipment rack is not independently matched to G139.; Proximity to the ship does not establish a device interaction or exact objective-volume occupancy.

## 13:01–13:03

Remain looking up at the ship and overhead cables as Ghost's subtitle appears and the image fades.

Proposed region: Dock 13 beneath the ship, last visible gameplay position; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 062dd95d:4:2, 062dd95d:4:3.

Uncertainty: Small motion cannot be excluded. No interaction prompt or button action is visible.

## 13:04–13:09

Only the loading screen is visible; no path or location can be reconstructed.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: World position and any phase transfer are hidden.

## 13:10–13:29

In a cinematic, the Guardian walks across the familiar hangar floor and stops below the ship. Ghost moves from alongside the Guardian to the hull. Wide, overhead, rear, and close-up camera cuts show the same ship setting.

Proposed region: Dock 13 ship hangar, cinematic staging; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The cinematic controller is a contextual association, not a verified playback binding.; The candidate cinematic scope is 439d9d22/13/1; gameplay ship origins belong to 194d9275/13/0. Shared scenery does not prove shared actor instances or coordinates.; Cinematic camera motion is separate from Guardian motion.

## Final visible location

```json
{
  "time_seconds": 809,
  "region": "Dock 13 ship hangar during the cinematic; camera close to Ghost beside the hull",
  "map_bubble": 13,
  "visible_landmarks": [
    "Weathered ship hull",
    "Curved external piping",
    "Ghost hovering close to the ship"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The Guardian is off-camera at 809 and was last visibly standing beneath the ship earlier in the cinematic.",
    "Map 13 is a setting association supported by the continuous hangar imagery and outro scope, not a registered player pose.",
    "The candidate cinematic has placement map -1 and scope 439d9d22/13/1; it must not be collapsed into the gameplay scope 194d9275/13/0.",
    "The cinematic continues beyond the supplied samples; flight and mission completion are not observed."
  ]
}
```

