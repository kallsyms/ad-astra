# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 14:50–15:17

Moving between grid barricades, stone blocks and skull-emblem Cabal structures on the upper outdoor level, with the dark orange-lit tower in the background.

Proposed region: The Legion's Keep (alias for map 28); upper level before the basin; native map: 28; confidence: low.

Source feature candidates: S015, S014.
Controller/resource references: f305afe6:29:54, f305afe6:29:50.

Uncertainty: The volumes are associated by name and extent only (S015 phalanx_trench z 102–147; S014 preboss z 104–174); there is no registration; Map 28 is carried over from the previous chunk

## 15:18–15:28

Down a sandy slope into a lower basin, then across it toward a fortified structure with blue panel walls, a stair and a white round-emblem column.

Proposed region: The Legion's Keep, warbase basin (inferred); native map: 28; confidence: low.

Source feature candidates: S014, S032.
Controller/resource references: f305afe6:29:50, 33ccb0f0:29:51.

Uncertainty: The S032 trigger_ascend volume (x -84..48, y 73..172, z 99..169) and S014 overlap widely. When the player entered either one cannot be determined.

## 15:29–15:56

Fighting in front of the blue panel walls: near the stair, behind tilted panels, up a sandy ridge to a slanted ramp, then back to the stone blocks.

Proposed region: Warbase arena floor (inferred); native map: 28; confidence: low.

Source feature candidates: S028, S016.
Controller/resource references: none.

Uncertainty: S028 (phase_7_5_warbase.ap_clear_obj, about -18.5,126.1,117.7) is a named point that may anchor the hold-off objective. It is not a registered player location.; Whether the player was inside kv_boss_arena S016 (z ≥126.8) is unknown

## 15:57–16:49

Up onto the raised stone platform with the grated ramp and ring railing, to the cabled pillar's circular socket, where the Ghost is deployed. The player then steps back slightly and watches the beam to the second pillar and the Vex blocks breaking apart above.

Proposed region: Vex pillar / conduit platform in the warbase (inferred); native map: 28; confidence: medium.

Source feature candidates: S364, S366, S363, S018, S365, S367, S360.
Controller/resource references: 33ccb0f0:29:51.

Uncertainty: Cabled pillar ≈ specops_warbase_key.vex_pillar S364 (-4.8,114.1,122.7) with o_cable S366 and o_laser S363 next to it. The trigger_ascend nav point S018 (-2.8,115.2,117.8) is at the same spot, matching the waypoint shown on the pillar.; The second pillar receiving the beam may be o_minotaur_eye S367 / o_minoeye_cage S360 (about 29 units west). This is unverified.; The floating blocks may be garden_key S365 (z 137.9, above the pillar). This is a name and height match only.

## Final visible location

```json
{
  "time_seconds": 1009,
  "region": "Vex pillar / conduit platform in the warbase, The Legion's Keep (inferred)",
  "map_bubble": 28,
  "visible_landmarks": [
    "cabled stone pillar with lit socket",
    "dissolving Vex block fragments above the pillar",
    "large Cabal ship hull on the left",
    "night sky"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The pillar \u2248 S364 by name and position only",
    "The next objective is unknown"
  ]
}
```

