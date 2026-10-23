# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:41

On foot on the red-sand canyon floor below the tall Cabal observation tower. The player advances toward dark Cabal barrier walls and a metal crate at the tower base, engaging enemies ahead.

Proposed region: Rubicon Wastes (alias, inferred); native map: 14; confidence: low.

Source feature candidates: S043.
Controller/resource references: 3d68033c:58:46, 3d68033c:5:9.

Uncertainty: Map 14 is inferred from the tower→terminal sequence matching map-14 mesa records and the nav banner at 469, not from a registered pose.; S043 is a large volume (x 347–496, y −254 to −80). Being inside it is only implied by its subtitle having played.

## 06:42–06:55

Near the crate and a rock alcove on the left of the canyon. Close-range fight with Phalanxes against the rock face.

Proposed region: Rubicon Wastes (alias, inferred); native map: 14; confidence: low.

Source feature candidates: S179, S182.
Controller/resource references: none.

Uncertainty: S179 sp_simple_carrot and S182 sp_dropship_grotto are only candidate encounter volumes that overlap the mesa approach. No visible evidence ties this fight to either.

## 06:56–07:20

Climbing the tower's exterior sloped metal walkways and ledges, fighting a Colossus and Legionaries, to an upper doorway facing the dunes.

Proposed region: Rubicon Wastes (alias, inferred); native map: 14; confidence: low.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65, 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:1:48, 77e0c26a:1:49.

Uncertainty: S176 sp_simple_tower1 (x 359–484, y −195 to −78, z 38.6–83.6) and S178 sp_simple_tower2 (a tiny trigger near 418.8, −145.1, z 71–73) are name-and-position candidates only.; The vertical route is not resolved.

## 07:21–07:36

Inside the top-of-tower room at the beige terminal console. The player deploys the Ghost there and stays in place during the scan.

Proposed region: Rubicon Wastes (alias, inferred); native map: 14; confidence: medium.

Source feature candidates: S044, S474, S473, S017, S035.
Controller/resource references: 3d68033c:58:47, 3d68033c:5:10, 33ccb0f0:32:6, 33ccb0f0:61:91.

Uncertainty: The terminal object origin S474 is at (406.3, −144.8, 52.5) and S044 spans x 404.7–414.4, y −151.4 to −138.6. The player is within interaction range of the console, but exact XYZ is not registered.; Whether the button is S474 or S473 (ch3 variant) is not discriminated.

## 07:36–07:48

The player exits the terminal room through an opening, crosses a metal deck with barrier walls, and drops onto a dune slope below the tower.

Proposed region: Rubicon Wastes (alias, inferred); native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 07:49–08:03

Sparrow ride across the open dunes of Rubicon Wastes, past Cabal structures, and into a sandy chokepoint with Cabal-emblem containers.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region comes from the nav-mode label at 469. It does not prove the bubble boundary later in the ride.

## 08:04–08:18

Into a dark ribbed rock tunnel to a round door. The player dismounts and walks along the metal-floored tunnel.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: S173.
Controller/resource references: none.

Uncertainty: S173 sp_simple_tunnel_front (map 14) is only a name candidate.; Whether this tunnel is map 14, map 9 or a transition space is unresolved.

## 08:19–08:29

Into the Iron Line area. The player passes through a round passage past crates into a dark cavern-like space toward a waypoint.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S003, S045.
Controller/resource references: db9e22b4:58:92, 3d68033c:58:48, 3d68033c:5:13, 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: The IRON LINE banner supports the map 9 alias, but banner timing can lag the crossing.; S045 is map −1 (unresolved scope) at x 85–118, y −195 to −154. Being inside it is inferred only from its subtitle.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "dark cavern-like space with blue-grey rock",
    "pale rock outcrop on the left",
    "distant warm lights on the right",
    "waypoint diamond on the right",
    "OPEN THE GATE objective panel"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The map 9 assignment comes from the IRON LINE banner (501\u2013507) and the alias, not a measured position.",
    "The player is somewhere between the tunnel exit and the gatehouse nav point S026 (41.3, \u221291.5, 61.9). Their distance from it is unknown."
  ]
}
```

