# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 03:10–03:35

No world view: black and loading screens only. No player avatar or camera location.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Loading destination unknown.

## 03:36–04:11

Cinematic camera only, no player control: descends through clouds, skims water toward the coast, then moves along a snowy clifftop past a ruined tower and over a wrecked-car plateau with a suspended industrial pod.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The cinematic camera is not the player. Shots may come from pre-rendered or out-of-bubble scenery, so map registration is not justified.

## 04:12–04:59

Cinematic shots around a highway and car graveyard: broken overpass pillars, an overturned car by a barrier, the sphere tower in the distance, an overhead view of cars, the drone weaving among wrecks, the van with a skeleton, an optic POV, and a group of armed aliens on rocky ground. Still no player.

Proposed region: Cosmodrome highway outside wall (supplied alias; visual resemblance only); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Highway scenery is consistent with the supplied map 14 alias, but no camera pose is registered. Map 14 contains a placed intro skeleton (G168) and Ghost origins (G140, G141), but the van skeleton cannot be matched to G168 without registration.

## 05:00–05:09

Cinematic camera low beside wrecked cars, looking along a long ruined industrial wall. The drone approaches along the path and opens its shell high in front of the wall.

Proposed region: Cosmodrome highway outside wall (supplied alias; visual resemblance only); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 14 has tv_player_rez (G086, X≈371–389, Y≈-982 to -937), o_ghost_ab_int (G141 at 379.7,-958.9,11.8) and tv_toward_wall (G087), which suggests a rez area near the wall. This shot is not registered to them.

## Final visible location

```json
{
  "time_seconds": 309,
  "region": "Cosmodrome highway outside wall (supplied alias; cinematic resemblance only)",
  "map_bubble": null,
  "visible_landmarks": [
    "long ruined rust-colored industrial wall/building with broken window panels",
    "wrecked car at right",
    "drone with its shell opened and a blue spherical field, against the sky"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Still in the cinematic. No player visible.",
    "Map 14 is the supplied playable start, but the cinematic camera is not registered to it."
  ]
}
```

