# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:37

On foot through a red-sand trench with a black hose or cable, heading toward the base of the tall observation tower and its dark Cabal barrier structures.

Proposed region: Rubicon Wastes (map-14 alias; inferred from the tower terminal records and the later NAV-MODE label); native map: 14; confidence: low.

Source feature candidates: S043, S176, S179.
Controller/resource references: 33ccb0f0:32:3, 33ccb0f0:29:45, 77e0c26a:28:64.

Uncertainty: S043 tv_seq_d_o1_s06, S176 sp_simple_tower1 and S179 sp_simple_carrot are large boxes around the tower; containment is not measured.; The bubble could still have been 20 (S041/S301 lie nearby to the south).

## 06:38–06:53

Fighting around the tower base among Cabal crates and black barrier walls, then moving to a layered rock wall with a lamp post where the two Phalanxes stand.

Proposed region: Rubicon Wastes, tower base; native map: 14; confidence: low.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:3:47.

Uncertainty: The squad associations rest on name hints only.

## 06:54–07:19

Up the sloped metal ramp and decks of the tower superstructure (lit window panels, red girders), fighting along the deck railing and ending at an upper doorway that looks out over the dunes.

Proposed region: Rubicon Wastes, observation tower exterior decks; native map: 14; confidence: low.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65.

Uncertainty: S178 (sp_simple_tower2) is a tiny 2 m box at about z=72, above the terminal at z≈51; no evidence that the player entered it.

## 07:20–07:36

Inside the tower room at the terminal console marked by the waypoint. The Ghost is deployed at the console.

Proposed region: Rubicon Wastes, tower terminal room; native map: 14; confidence: medium.

Source feature candidates: S044, S474, S473, S017, S025, S035.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 77e0c26a:4:54, 77e0c26a:4:53, 3d68033c:5:10.

Uncertainty: The player is near S474 (406.3,-144.8,52.5) and S044 (box x404.7–414.4, y-151.4 to -138.6), but camera pose is not registered.; S035 ap_alarm_mesa sits on map -1 (unresolved scope) at the same spot.

## 07:36–07:47

Back out the doorway onto the walkway, then off the tower onto the sand field.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S043.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: None listed.

## 07:48–08:03

Sparrow ride across the field (Ghost UI labels it 'RUBICON WASTES'), past Cabal buildings and into a rock canyon with Cabal emblem banners.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The route cannot be registered to supplied volumes.

## 08:04–08:21

Into a lantern-lit rock tunnel, then a round metal tunnel; dismount at 493 and walk the remaining metal corridor.

Proposed region: Tunnel between Rubicon Wastes and Iron Line; native map: None; confidence: low.

Source feature candidates: S173.
Controller/resource references: 77e0c26a:28:62.

Uncertainty: S173 sp_simple_tunnel_front (x107–212) is linked only by its name.

## 08:21–08:29

Leaving the tunnel into Iron Line (banner shown) and moving into a dark rocky cave toward the 'Open the Gate' waypoint.

Proposed region: Iron Line (map-9 alias); native map: 9; confidence: low.

Source feature candidates: S003, S045, S046.
Controller/resource references: db9e22b4:55:120, 3d68033c:55:53, 33ccb0f0:55:92.

Uncertainty: S045 is on map -1 (unresolved).; The banner may not coincide with the bubble switch.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line (map-9 alias)",
  "map_bubble": 9,
  "visible_landmarks": [
    "Dark rocky cave or passage",
    "Lantern light on right",
    "Waypoint diamond ahead-right",
    "Objective 'OPEN THE GATE'",
    "IRON LINE banner"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Bubble inferred from the banner; position not registered."
  ]
}
```

