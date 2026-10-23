# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 03:10–03:17

In a sandy hollow at the foot of a rock ridge, fighting Psions. At 196–197 the player turns back toward the ridge, with a mesa and a thin tower on the skyline and Cabal structures on the ridge.

Proposed region: Firebase Rubicon, Meridian Bay (HUD notice at 179–186 in the previous chunk); native map: 20; confidence: low.

Source feature candidates: S301, S303.
Controller/resource references: 21709520:58:55, 21709520:29:45, 21709520:29:47.

Uncertainty: Bubble 20 rests only on the region name matching 'rubicon' controller names; S303 'tv_psions' (pt_psions 21709520:29:47) is linked by name only, because Psions are fought here. Being inside it is not registered

## 03:18–03:29

Through a rocky canyon gap to a lit Cabal barricade with a signpost of light panels, fighting a Legionary and a Phalanx.

Proposed region: Firebase Rubicon (HUD); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55.

Uncertainty: No specific volume inside S301 can be matched

## 03:30–03:40

Into a small dark Cabal bunker (lit ceiling, metal grate floor, cylinder racks), clearing it, and out the far side onto sand near a signpost.

Proposed region: Firebase Rubicon (HUD); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55.

Uncertainty: Squad names such as sq_first_floor (21709520:1:10) suggest an interior. Matching them to this bunker would rest on the name only, so they are not used

## 03:41–03:49

Up perforated metal ramps beside Cabal wall panels to a raised walkway. There is a brief overlook at 222 toward a distant mesa with structures, then a view down to Cabal crates, a dish antenna and a signpost among rock formations.

Proposed region: Firebase Rubicon (HUD); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55.

Uncertainty: Heading and elevation are not registered. Volume floors are not walkable mesh

## 03:50–04:05

Down from the walkway, past a covered Cabal structure, to a lit Cabal gate or doorway set in a rock wall, fighting a Legionary. Then on to a closed panel gate with an antenna, and around a dark wall where a body lies by metal panels.

Proposed region: Firebase Rubicon (HUD); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55.

Uncertainty: The closed gate cannot be linked to any supplied door object

## 04:06–04:29

The player works along large pipelines and rock outcrops and engages a line of Cabal barricades and modules from cover. They move up a dune slope under a rock overhang to shoot a Cabal on a raised platform, then fall back to a rock and metal-panel corner for a close fight with the secondary.

Proposed region: Firebase Rubicon (HUD); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55, 21709520:1:5, 21709520:1:6, 21709520:1:7.

Uncertainty: The squad controllers sq_defensive_wall_mid/flank/under (21709520:1:5–7) are listed only because their names resemble the visible barricade line. Which squads were deployed is not established

## 04:30–04:53

Into the Cabal supply area behind the barricade line (crate dispensers, canisters, orange-trimmed boxes, metal panels). The player fights a Phalanx and a Legionary there, then crosses a grated metal floor toward a rock arch.

Proposed region: Firebase Rubicon (HUD); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55, 21709520:1:8, 21709520:1:9.

Uncertainty: The courtyard squads (21709520:1:8, 1:9) are a name-only hint. It is not shown that this area is the 'courtyard'

## 04:54–05:09

Under rock arches past Cabal storage modules with cylinder racks, fighting a Psion and other enemies. The player ends facing a raised Cabal platform with pylons under a large rock arch.

Proposed region: Firebase Rubicon (HUD), or possibly past it; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The player may still be in bubble 20 or moving north toward the S042 (tv_seq_d_o1_s05, map -1) or S043 (tv_seq_d_o1_s06, map 14) areas. No new region notice or subtitle tells which

## Final visible location

```json
{
  "time_seconds": 309,
  "region": "Firebase Rubicon, Meridian Bay (HUD earlier); possibly at its edge",
  "map_bubble": null,
  "visible_landmarks": [
    "large rock arch",
    "raised Cabal platform with pylons and an enemy on it",
    "beige crate dispenser",
    "sandy floor"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Whether the player is still in bubble 20 or past it is unresolved"
  ]
}
```

