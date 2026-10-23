# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 04:50–05:12

From the grated supply-area floor, the player goes under rock arches and past beige cylinder-rack modules and crate dispensers. They end beneath a large rock arch facing a raised Cabal walkway with pylons.

Proposed region: Firebase Rubicon (alias for bubble 20; no new region banner); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55, 21709520:29:45.

Uncertainty: Bubble 20 is kept from the previous chunk and the absence of a new banner. S301 (tv_bubble) is only the bubble's enclosing volume, and no position within it is registered

## 05:13–05:30

The player fights around and up the raised walkway and ramp complex (grated ramps, red-capped canister stacks, pylons) and ends on an upper metal deck.

Proposed region: Firebase Rubicon; native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55.

Uncertainty: Which part of S301 this is cannot be registered from the vertices alone

## 05:31–06:02

The player fights Psions and then a Colossus in an area of cylinder racks and dark metal panels in front of a round tunnel arch lit by a red strip, using panels as cover.

Proposed region: Firebase Rubicon; native map: 20; confidence: low.

Source feature candidates: S301, S303, S302, S041.
Controller/resource references: 21709520:58:57, 21709520:29:47, 21709520:58:56, 21709520:29:46.

Uncertainty: S303 (tv_psions, pt_psions) is listed only because its name matches the visible Psions and it lies on the north side of the bubble, next to S302 (tv_countdown) and S041 (tv_seq_d_o1_s04). Physical correspondence is not established

## 06:03–06:21

The player passes through the tunnel mouth into a dark, curved Cabal tunnel with ring bulkheads, a hanging lamp, conduits and orange strip lights, and comes out through a broken rock opening.

Proposed region: transition between Firebase Rubicon and Rubicon Wastes; native map: None; confidence: low.

Source feature candidates: S042.
Controller/resource references: none.

Uncertainty: S042 (tv_seq_d_o1_s05, map -1, x 348–397, y −287 to −253) lies just past the north-east edge of S041 and is only a candidate for the transition area. Map -1 has unresolved scope, and nothing ties the tunnel to it

## 06:22–06:49

The player comes out onto the Rubicon Wastes dunes and heads up a slope toward the tall Cabal observation tower and the dark Cabal structure at its base. They fight Psions and Phalanxes there near crate dispensers and a rock alcove.

Proposed region: Rubicon Wastes (HUD banner; alias for bubble 14); native map: 14; confidence: medium.

Source feature candidates: S043, S025, S017, S035.
Controller/resource references: none.

Uncertainty: The bubble comes from the HUD banner plus the region alias. Banner and bubble timing may differ; S043 (tv_seq_d_o1_s06) is a large volume between Rubicon and the tower. S025 (phase_3_mesa_goto nav point) and S017 / S035 cluster near (406–409, −145, about 51–53), which may be the tower objective. The player's position relative to them is not registered

## Final visible location

```json
{
  "time_seconds": 409,
  "region": "Rubicon Wastes (HUD banner at 383\u2013388)",
  "map_bubble": 14,
  "visible_landmarks": [
    "rock alcove with two Phalanxes",
    "the tall Cabal observation tower and its dark base structure seen just before",
    "crate dispensers on the sand",
    "dune slopes"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The bubble is inferred from the region banner and alias",
    "The position relative to S025 / S017 (tower objective nav points) is not registered"
  ]
}
```

