# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 23:10–23:20

Character and quest interfaces obscure the world. Supplied continuity places the preceding world position beside the central table in the Hall of Guardians, and the later world view returns beside that table. No physical route is visible during menu inspection.

Proposed region: Hall of Guardians, carried contextual location while the world is hidden; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Continuity is contextual, not an independently measured position.; Menu cursor movement is not player movement.

## 23:21–23:27

The ship preview and subsequent character-interface transition replace the world view. The ship is shown against a uniform preview backdrop; its appearance and framing provide no movement path for the Guardian.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The hidden world position is not directly observable.; The preview cannot be registered to the mission ship origin.

## 23:28–23:29

The Guardian is beside the central table in the chamber identified by continuity as the Hall of Guardians. The camera turns from the tabletop and broad steps toward nearby figures and a yellow-and-red banner. The HUD supplies the broader Tower Plaza label.

Proposed region: Tower Plaza HUD region; Hall of Guardians chamber by continuity; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied Tower geometry or registered camera pose establishes a map bubble.; The view change does not demonstrate a significant walk away from the table.

## 23:30–23:32

The camera faces the Guardian near the hanging yellow banner. The long bookcase, upper railing and angular wall panels remain behind the character. The composition changes slightly while the orbit control remains available; no doorway crossing or departure path is visible.

Proposed region: Tower Plaza HUD region; interior beside the central-table area; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Small displacement cannot be separated from camera movement.; A partially visible nearby actor at the left edge does not establish an actor spawn.

## 23:33–23:34

The last supplied frame is black, so no subsequent physical location or movement is observable.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No frame at 1414 is supplied.; Travel to orbit is a candidate explanation, not a confirmed destination.

## Final visible location

```json
{
  "time_seconds": 1412,
  "region": "Tower Plaza HUD region; interior identified by continuity as the Hall of Guardians",
  "map_bubble": null,
  "visible_landmarks": [
    "Hanging yellow banner with dark triangular markings",
    "Long bookcase behind the Guardian",
    "Elevated railing",
    "Large angular wall panels and overhead lighting",
    "Nav Mode overlay with Go to Orbit and No Tracked Items"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is the last visibly localizable frame; 1413 is black.",
    "No supplied authored Tower feature or controller is spatially registered.",
    "The orbit action's completion and the subsequent destination remain unconfirmed."
  ]
}
```

