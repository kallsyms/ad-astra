# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:41

From a red-rock trench with a cable on the ground, the player advances toward the base of the tall Cabal tower and the dark plated wall around it, then moves left along the wall toward the crates.

Proposed region: tower/mesa approach (provided alias: Barrens/Rubicon edge); native map: 14; confidence: low.

Source feature candidates: S043, S176.
Controller/resource references: 3d68033c:5:9, 3d68033c:58:46, 77e0c26a:58:120.

Uncertainty: The bubble 14 'mesa' assignment is inferred from the tower and terminal objective, not from registered position; S043 (tv_seq_d_o1_s06) is the volume referenced by seq_d_o1_s06 and plausibly covers this approach; S176 belongs to 77e0c26a, a family that may not be active in this story mission

## 06:42–06:55

The player is near the tower's outer wall and crates, turns into a rocky alcove/ledge where two Phalanx stand, then goes back out toward the tower ramp.

Proposed region: tower base; native map: 14; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The view is heavily occluded by combat

## 06:56–07:20

The player climbs the metal ramp/deck that wraps around the tower's lower structure, fighting along it, and then reaches a doorway with an opening onto the dunes.

Proposed region: tower deck / ramps; native map: 14; confidence: low.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: This is a hint from the volume extents only (S176 z 38.6–83.6); The controller family's activation in this mission is unknown

## 07:21–07:37

The player is inside the tower control room at the beige console where the Ghost was deployed. The console is the objective-marked terminal.

Proposed region: tower terminal room; native map: 14; confidence: medium.

Source feature candidates: S017, S025, S474, S473, S035, S044.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10, 3d68033c:58:47.

Uncertainty: The terminal origin is at about (406–407, −145, 51–52.5) per S017, S474 and S473, but the player's own position is not registered; Two button placements (S473 ch3_button, S474 button) overlap, so which one is the mission object is unresolved

## 07:37–07:49

The player leaves the room onto the deck, looks out over the sand dune and the distant fortified wall, drops down a sand slope and heads toward a rock arch.

Proposed region: tower exit toward Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 07:49–08:03

The player summons a Sparrow and crosses the wastes past Cabal bunkers and walls with emblem markings, then crates and banners at a rocky canyon entrance.

Proposed region: Rubicon Wastes (HUD label); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: The route crosses bubbles that cannot be resolved; The map 20 'rubicon' bubble lies south of the tower, so the route may run through it or through unsupplied geometry

## 08:04–08:20

The player rides through a dark tunnel into a cylindrical lit corridor ending at a large round door, dismounts and walks across a metal platform toward a lit opening.

Proposed region: tunnel to Iron Line; native map: None; confidence: low.

Source feature candidates: S045.
Controller/resource references: 3d68033c:58:48.

Uncertainty: S045 (tv_seq_d_o2_s01, map −1, x 85–118, y −195 to −154) is a candidate for the area where the following subtitle was triggered; The map scope of S045 is unresolved

## 08:21–08:29

The player enters the Iron Line area through a dark ringed passage and walks into a dark rocky cavern with a waypoint to the right.

Proposed region: Iron Line (HUD label), Meridian Bay; native map: 9; confidence: low.

Source feature candidates: S003, S045, S046.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92, 3d68033c:5:13.

Uncertainty: The bubble 9 'gatehouse' assignment is inferred from the objective changing from goto to 'OPEN THE GATE'; The S003 tv_bubble footprint is very large; The gate objects S353 and S358 at about (41, −91) are not visibly reached

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line, Meridian Bay, Mars (HUD label)",
  "map_bubble": 9,
  "visible_landmarks": [
    "dark rocky cavern",
    "lit opening to the left",
    "waypoint diamond at the right",
    "objective 'OPEN THE GATE'"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Bubble 9 is inferred from the objective progression, not from registered position"
  ]
}
```

