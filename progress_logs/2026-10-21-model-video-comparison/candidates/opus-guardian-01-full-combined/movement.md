# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 01:30–01:56

Pre-rendered cinematic only. Astronaut characters climb a dusty rocky slope to a summit facing a large sphere. There is no player avatar, HUD or controllable camera.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The cinematic scenery is not part of any supplied mission map, so no geometry association is made.

## 01:57–03:08

Title card and subtitled schematic lore sequence. No world location.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 03:09–03:29

Black or loading screen with no world view. No player movement can be observed.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The upcoming spawn may be on the highway (map 14), as the supplied known_start says, but that is not observed in this interval.

## Final visible location

```json
{
  "time_seconds": 209,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [
    "black loading screen with an animated hexagon glyph at the lower right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Still loading at the end of the interval. Supplied context says the playable start is the map 14 highway, but no world view has been seen yet."
  ]
}
```

