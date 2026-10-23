# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 19:50–20:26

The player stays at Zavala's position at the Vanguard room table while working through vendor and Character menus.

Proposed region: Tower – Vanguard room (Zavala); native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Tower has no supplied geometry; the atlas only covers Cosmodrome mission maps -1, 3, 5, 12, 13 and 14, and none has Tower or vendor feature names.

## 20:27–20:36

From Zavala's table: up the arch steps, out of the Vanguard room, through the corridor and into the hall with red ribbon sculptures.

Proposed region: Tower – Vanguard room to the inner hall; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 20:37–20:48

Up two stairways onto the Traveler-facing plaza, across it, and up the steps to Banshee-44's gunsmith counter.

Proposed region: Tower – plaza to Gunsmith; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 20:49–21:18

The player stays at Banshee-44 for the vendor screen and Character menu, apart from a brief step away at 1270–1271.

Proposed region: Tower – Gunsmith; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 21:19–21:32

Along the railed walkway at the plaza edge to the 'TOWER HANGAR' sign, then through the red passage and service corridors full of crates.

Proposed region: Tower – plaza edge to the hangar corridor; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 21:33–21:49

Down into the Tower Hangar (confirmed by the location banner), across the floor, up the right-hand staircase to Amanda Holliday on the upper deck, then the vendor screen.

Proposed region: Tower Hangar; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Cosmodrome feature G100 'tv_hangar1' (map -1) is a mission volume and does not refer to the Tower Hangar.

## Final visible location

```json
{
  "time_seconds": 1309,
  "region": "Tower Hangar \u2013 Amanda Holliday (Shipwright), upper deck",
  "map_bubble": null,
  "visible_landmarks": [
    "Amanda Holliday vendor screen",
    "'TOWER HANGAR \u2013 THE LAST CITY, EARTH' banner (1293\u20131300)",
    "Upper deck reached by the right-hand hangar staircase"
  ],
  "player_xyz": null,
  "uncertainty": [
    "There is no Tower geometry in the atlas.",
    "The vendor screen is still open with the Claim Your Ship reward unclaimed."
  ]
}
```

