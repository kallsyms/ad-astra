# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 03:10–03:35

No physical scene or route is visible during the black-screen transition, animated emblem and item notification.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither destination loading nor player placement can be localized from the black screen.

## 03:36–03:48

The cinematic reveals clouds, low sunlight and distant terrain. The displayed location card places the scene in the Cosmodrome, Old Russia, Earth.

Proposed region: Cosmodrome, Old Russia, Earth; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The vista alone does not identify a native bubble or camera position.

## 03:49–04:11

The camera tracks right from a drop and broken roadside edge, past foreground trees, to an abandoned roadway filled with cars and a damaged overhead sign. The scene is consistent with the supplied highway-outside-wall region.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 14 is a contextual scene association, not a registered camera or player location.; The atlas contains no matched road surface or sign placement.

## 04:12–04:31

Successive cinematic shots show separated highway decks, a ground-level gap beside an overturned vehicle, cars facing the distant wall, and an overhead corridor between wrecks. These are edited viewpoints rather than an established continuous traversal.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The edits prevent reconstruction of distances and turns between shots.; No camera-to-geometry registration or player-controlled motion is available.

## 04:32–04:37

The drone crosses above wrecked cars from the left toward the center, then passes out of clear view while the camera continues along the vehicle rows.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: This is drone motion, not player movement.; The visible drone cannot be assigned to the authored o_ghost_ab or o_ghost_ab_int origins merely from their names.

## 04:38–04:46

The camera holds near the open side of a rusted vehicle containing a skeleton while the drone approaches, illuminates the interior, moves outward and exits. The skeleton is a plausible visual counterpart of G168, the authored highway-intro skeleton origin.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: G168.
Controller/resource references: 992bb471:4:0.

Uncertainty: G168 is a candidate landmark association, not a uniquely registered visual match.; Its authored origin is not the camera position or player feet.; The object belongs to the intro phase; nearby origins in another phase must remain distinct.

## 04:47–04:59

A restricted optical viewpoint sweeps the vehicle field, followed by a cut to three armed figures standing on or among wrecks. The foreground figure rises, turns and approaches the camera before leaving its right edge.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The owner of the optical viewpoint is unresolved.; No supplied actor placement is verified for these figures.; The cut does not establish their distance from the skeleton vehicle or drone.

## 05:00–05:09

The cinematic camera glides forward through a grassy and rocky gap between wrecks with the large wall on its left. The drone travels ahead, then approaches and rises into a closer sky-backed composition, opening its shell at the end.

Proposed region: Cosmodrome highway outside wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither G086 tv_player_rez nor any other volume is registered to this viewpoint.; The apparent forward path cannot establish sensor entry.; No playable movement or final location of a player avatar is shown.

## Final visible location

```json
{
  "time_seconds": 309,
  "region": "Cosmodrome highway outside wall",
  "map_bubble": 14,
  "visible_landmarks": [
    "Large weathered wall extending behind and to the left of the viewpoint",
    "Sky above the abandoned roadside",
    "Floating drone with separated shell pieces and a blue spherical effect"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is the last visible cinematic setting, not an established player location.",
    "Map 14 is a contextual association supported by the supplied highway alias, visible roadside/wall setting and compatible intro-phase evidence.",
    "The frame does not establish entry into tv_player_rez, resurrection completion or a transition to player control.",
    "The outcome after 309 is unseen."
  ]
}
```

