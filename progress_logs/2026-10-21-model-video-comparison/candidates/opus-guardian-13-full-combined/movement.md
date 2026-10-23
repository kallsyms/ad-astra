# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 21:30–21:40

Service corridors to the Tower Hangar: down the gated ramp, across the hangar floor under cable bundles, and up the right-hand wide staircase.

Proposed region: Tower – hangar access corridors / Tower Hangar; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: There is no Tower geometry in the supplied mission atlas.

## 21:41–21:59

At the shipwright deck facing Amanda Holliday, beside the orange display panel. The player stays here through the vendor and quest UI.

Proposed region: Tower Hangar – Amanda Holliday station; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 21:59–22:16

Back down past the ordnance racks to the hangar floor, up a wooden staircase onto an exterior railed walkway, up a long staircase to tall barred doors, then through corridors and an orange angled tunnel.

Proposed region: Tower Hangar to plaza connector; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: We cannot confirm whether this route is the same one used to enter.

## 22:17–22:25

Out through a red-walled gate onto the Tower Plaza, between the kiosk pillars, toward the big staircase and tree, then to the lower ramp at the right.

Proposed region: Tower Plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 22:26–22:38

Down the ramp past the Vanguard emblem wall, through the antechamber with red banners and vendor desks, through the arch into the Vanguard room, and around the table to Zavala's side.

Proposed region: Tower – Hall of Guardians; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The HUD at 1409 labels the area 'TOWER PLAZA', so the native region label may differ from the room name.

## 22:39–23:29

The player stays at the Vanguard table near Zavala during the dialogue, the level-up and the menus.

Proposed region: Tower – Hall of Guardians, Vanguard table; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## Final visible location

```json
{
  "time_seconds": 1409,
  "region": "Tower \u2013 Hall of Guardians, Vanguard table near Commander Zavala (HUD label reads 'TOWER PLAZA')",
  "map_bubble": null,
  "visible_landmarks": [
    "Vanguard table",
    "Commander Zavala",
    "Yellow banner pillar",
    "Wooden tiered seating",
    "Nav Mode 'GO TO ORBIT' prompt"
  ],
  "player_xyz": null,
  "uncertainty": [
    "There is no Tower geometry in the atlas.",
    "We cannot tell whether the player goes to orbit next."
  ]
}
```

