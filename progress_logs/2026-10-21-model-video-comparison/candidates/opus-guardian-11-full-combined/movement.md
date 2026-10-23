# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 18:10–18:19

From the plaza's left railing (jumpship, Traveler view), the player crosses the circular inlay and climbs the wide central stairs.

Proposed region: Tower Plaza (HUD banner); native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Tower is not in the supplied mission atlas; no Tower records were found in the geometry JSON.

## 18:20–18:32

Straight across the upper courtyard, past the kiosk pillar and the 'Duffy' character, toward the domed entrance under the spire.

Proposed region: Tower courtyard; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 18:33–18:49

Down the stairs into a sunken passage ending at the emblem wall, then a left turn into a dim corridor.

Proposed region: Tower lower passage (unnamed on HUD); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The interior is not named on screen.

## 18:50–19:02

Through the red-bannered hall where Lord Shaxx is labelled, crossing the circular floor toward the far arched exit.

Proposed region: Tower hall containing Lord Shaxx (inferred from NPC label); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 19:03–19:19

Down a crate-lined corridor with walking civilians, through the arch onto the balcony above the Vanguard room.

Proposed region: Corridor to the Vanguard room; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 19:20–19:30

Down into the room, past Ikora at the central table, ending beside Commander Zavala at the far side of the table.

Proposed region: Vanguard room (inferred from the Ikora Rey and Commander Zavala labels); native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 19:31–20:09

Stationary next to Zavala while the vendor and Character menus are open. At 1200 the world view confirms the player is still beside Zavala.

Proposed region: Vanguard room; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The world is hidden by menus except at 1200.

## Final visible location

```json
{
  "time_seconds": 1209,
  "region": "Tower, Vanguard room next to Commander Zavala (inferred from labels; the HUD banner only named Tower Plaza earlier)",
  "map_bubble": null,
  "visible_landmarks": [
    "Character screen open (at 1200: Zavala, the central table, the yellow banner and the stairs)"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The Tower is not in the mission atlas, so no bubble or XYZ applies.",
    "The Character screen is still open at the end of the interval."
  ]
}
```

