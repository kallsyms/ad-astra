# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Approach the doorway over the displaced green panel, then ascend the enclosed, turning stair route through damaged walls and pipes.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No authored identifiers or registered coordinates are supplied.

## 06:39–06:44

Leave the stairs onto the elevated walkway beside slanted orange-lit windows; continue along the railings into darkness, where a forward light reveals the bridge.

Proposed region: THE BREACH, displayed at 404; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The title's appearance does not locate an exact region boundary or native map transition.

## 06:45–06:51

Continue off the walkway and up broad stairs toward a cross-braced wall, look upward, then turn toward a flare-lit doorway reached by a short stair segment.

Proposed region: THE BREACH; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Upward camera motion at 408–409 cannot be used as a measured vertical displacement.

## 06:52–07:06

Enter a railing-lined platform overlooking a dark chamber. Turn and tilt upward to follow Ghost's light around overhead framing and diagonal red pipes.

Proposed region: THE BREACH, based on the preceding location title; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Rotation dominates the visible changes; the amount of player translation is uncertain.

## 07:07–07:17

Look down along nearby railings, across dark platforms, briefly back toward the flare-lit entrance, and then around the increasingly illuminated chamber.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Remaining on the same platform is plausible but not a measured stationary pose.

## 07:18–07:26

Turn toward the side opening and enter the low equipment alcove, approaching the pale case with a rifle leaning against it; remain close enough for the acquisition sequence.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No pickup radius or interaction volume can be measured.

## 07:27–07:37

Leave the case area, follow the orange-lit service corridor through a damaged opening, then turn into a narrower combat lane with hanging cables and wall pipes.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 07:38–07:45

Engage enemies along the narrow corridor from its near end, then advance toward the teal-and-orange far wall while reloading.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Aiming changes obscure small movements during firing.

## 07:46–07:53

Turn right at the corridor's end, pass the row of yellow cylinders and enter the larger platform space; turn close to a green support during the melee encounter.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The melee target's approach route is not captured clearly.

## 07:54–08:00

Cross the illuminated grated floor, turn through the adjoining passage between equipment and supports, and approach the opening into the yellow-crate combat room.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 08:01–08:11

Fire from near the room entrance and adjacent equipment, adjust laterally behind partial cover, then advance into the crate room to engage a more distant target and reload.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The exact cover edges and movement distances cannot be reconstructed from these views.

## 08:12–08:20

Continue through the room past bodies and equipment, align with the far exit and cross the long railed bridge under red fabric and pipes.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 08:21–08:26

Climb the short steps to the chest landing and approach the green-lit chest beside skull decorations, stopping in front of it as it opens.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 08:27–08:29

Remain near the open chest while drawing and loading the shotgun, then turn toward the downward grated route beyond the landing.

Proposed region: THE BREACH, continuity inferred; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The final view does not establish how far the player has moved off the chest landing.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "THE BREACH, continuity inferred from the earlier location title",
  "map_bubble": null,
  "visible_landmarks": [
    "Open loot chest at the right edge",
    "Grated route descending beyond the chest landing",
    "Metal railings",
    "Bright white lamp ahead",
    "Red fabric and industrial structures around the route"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The player is near the chest landing and facing the onward route; exact translation during the final turn is unresolved.",
    "A shotgun shell-loading sequence is still in progress.",
    "No frame at 510 is supplied."
  ]
}
```

