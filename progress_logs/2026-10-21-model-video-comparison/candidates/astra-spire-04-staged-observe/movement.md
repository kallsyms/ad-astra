# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Climbs a sandy approach toward the tower, following a thick cable. The tower base stays ahead-left and a high layered rock outcrop stays right; the route bends toward the base's right corner.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Tower and cable are visual landmarks only; no authored association is available.

## 06:38–06:47

Moves close to the dark tower-base wall and stacks of circular-faced equipment. Looks toward the ramp on the left, then pivots right toward the rock pocket beside it.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera rotation and translation cannot be metrically separated.

## 06:48–06:55

Fights while facing the rock pocket, with the ramp edge visible to the left. Turns left toward the ramp during the empty-magazine reload.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Small strafing movements cannot be measured from these frames.

## 06:56–07:14

Ascends the broad metal ramp toward the tower facade in stages, repeatedly aiming uphill and dropping the view behind its edge during reloads. Reaches the upper platform by 434.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ramp edge provides visible occlusion, but active cover or collision properties are not known.

## 07:15–07:20

Turns along the platform's outer edge toward a sandstone outcrop and red dunes, fires at an enemy there, then pivots inward toward the tower.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 07:21–07:35

Approaches the cream control console between tall structural supports, stops within interaction range, and remains facing its panel throughout Ghost deployment and the subsequent light effects.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The interaction's distance and authored object identity are unresolved.

## 07:36–07:44

Turns out of the console recess, glances back toward the tall supports, and moves around the exterior platform. The view changes from dunes beside the tower to the lower field and distant cliffs.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: These changes do not establish a separate map transition.

## 07:45–07:49

Descends from the tower platform to sand beneath a rock overhang, facing the downhill waypoint. Opens navigation after reaching ground level; the overlay names Rubicon Wastes.

Proposed region: Rubicon Wastes; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region name is directly displayed at 469; its precise boundary is not established.

## 07:50–07:56

Mounts and rides downhill through the field, passing rocks on the left and the long, lamp-lined industrial installation on the right.

Proposed region: Rubicon Wastes; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region continuity is inferred from the immediately preceding navigation label.

## 07:57–08:03

Curves through open sand between rock outcrops, then turns toward a fortified opening framed by large emblems. Passes containers, low barriers, and armored figures while approaching the entrance.

Proposed region: Rubicon Wastes; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The exact point where the displayed region changes is not visible.

## 08:04–08:08

Rides through the entrance into a dim rock-and-metal tunnel, bends around an interior obstruction, and passes a teammate before reaching a metal ramp under circular ribs.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No native or displayed region boundary is registered for this tunnel section.

## 08:09–08:13

Rides along the ribbed metal corridor toward bright vertical lamps and storage crates, slows near the corridor furnishings, and dismounts.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Dismounting may be voluntary; the frames do not show a forced vehicle boundary.

## 08:14–08:21

Runs on foot up the gently inclined corridor, following the lit floor edges past ribs and pipes toward the crates and bright lamp at its end.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Iron Line title starts appearing at the endpoint; this does not locate its native boundary.

## 08:22–08:25

Moves around the crates toward a circular blue-lit doorway surrounded by dark irregular forms. Iron Line and the respawn restriction are displayed during this approach.

Proposed region: Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Iron Line is a visible location title, not a resolved native map identity.

## 08:26–08:29

Passes through the circular doorway into a larger rocky passage. Looks left across illuminated rock and dark overhanging forms, then faces along the sandy route toward the waypoint on the right side of the view.

Proposed region: Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The destination gate is not identified.; Movement after 509 is unseen.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": null,
  "visible_landmarks": [
    "Rocky passage beyond the circular blue-lit doorway",
    "Dark overhanging forms across the ceiling and left side",
    "Illuminated rough rock on the left",
    "Dirt route and scattered rubble ahead",
    "Small upright lights against the right rock wall",
    "Objective waypoint farther ahead-right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The region follows the recently displayed Iron Line title.",
    "No native map, authored feature, controller, or measured position is identified.",
    "The gate named by the current objective is not conclusively visible.",
    "The 510-second endpoint is unseen."
  ]
}
```

