# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 23:10–23:27

The player is in menus with no visible world movement. They are presumably standing still where the previous chunk left them, at the Vanguard table in the Tower.

Proposed region: Tower social space (non-mission; not in mission atlas); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The world is not visible behind most of the menu frames.

## 23:28–23:28

Standing at the side of the Vanguard table with the yellow inlaid floor in front, bookshelves on the left and a window/balcony on the upper left.

Proposed region: Tower Hall of Guardians / Vanguard table area (HUD later labels the area 'TOWER PLAZA'); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Tower has no geometry in the supplied atlas (maps -1, 3, 5, 12, 13, 14 cover only the Cosmodrome mission).

## 23:29–23:32

Still in the Vanguard hall. At 1409 the view shows the yellow banner pillar and tiered seating ahead. From 1410 to 1412 the view faces the Titan from the front, with the bookshelf wall, the railing and the upper equipment balcony behind, and the yellow banner pillar on the left. The player's displacement looks small, probably just a few steps away from the table, or only camera rotation.

Proposed region: Tower – 'TOWER PLAZA' (HUD label), Vanguard hall; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Player motion and Nav Mode camera rotation cannot be separated.

## 23:33–23:33

No world is visible (black screen). This is probably the start of the transition from the Tower to orbit.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The destination is not visible.

## Final visible location

```json
{
  "time_seconds": 1412,
  "region": "Tower \u2013 Vanguard hall, HUD 'TOWER PLAZA'",
  "map_bubble": null,
  "visible_landmarks": [
    "Yellow Vanguard banner pillar",
    "Bookshelf wall",
    "Railing and upper balcony with equipment",
    "NAV MODE / GO TO ORBIT prompt",
    "No Tracked Items panel"
  ],
  "player_xyz": null,
  "uncertainty": [
    "At 1413 the screen goes black and the player is probably transitioning to orbit, but this is unconfirmed.",
    "There is no Tower geometry in the supplied data."
  ]
}
```

