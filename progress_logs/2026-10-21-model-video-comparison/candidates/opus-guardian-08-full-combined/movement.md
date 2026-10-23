# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 13:10–14:16

Cutscene only, with no player control. The Guardian is placed by authored camera shots on the hangar floor under the suspended jumpship, next to the round white machine and the yellow cargo-lift frame. At 850 they are transmatted aboard, and the ship climbs out through the roof opening. Camera framing is not a player pose.

Proposed region: Hangar with the suspended jumpship (cinematic); native map: 13; confidence: medium.

Source feature candidates: G137, G138, G139.
Controller/resource references: 992bb471:6:29.

Uncertainty: Map 13 is inferred from the hangar or ship props seen in the previous chunk and from the o_ship (G137, 062dd95d:4:2, origin about [74.5,-573.6,9.9]) and obj_placement_m0_m05._object (G139, 062dd95d:4:13) records, which are bubble 13 state 194d9275. The bubble state is not observed.; Controller 992bb471:6:29 (cosmo_m0_phase04_outro.pf_105_cto._cinematic, scope bubble 13 state 439d9d22 index 1) is a name-level candidate for this cutscene, not a proven binding.

## 14:17–14:31

Cinematic cutaways: the hangar floor with Fallen (857–858), then exterior rooftops or wall sheds as the ship flies away, then a hooded figure on a ledge. None of these is the player's position.

Proposed region: Exterior over the walled complex (cinematic); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The exterior shots may be outside any mission bubble in the atlas.

## 14:32–15:09

Mission end: loading, then post-game Advancement and Activity Rewards menus, then loading to the next destination. There is no in-world location.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Next destination unknown.

## Final visible location

```json
{
  "time_seconds": 909,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [
    "Black loading screen with a hexagonal glyph at lower right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The mission has ended, and the next destination has not been shown yet.",
    "The last in-world player shot is at 850 (transmat out of the hangar, inferred to be bubble 13)."
  ]
}
```

