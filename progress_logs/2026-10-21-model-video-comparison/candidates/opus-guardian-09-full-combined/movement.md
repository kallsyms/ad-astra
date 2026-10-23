# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 14:50–15:15

No in-world movement. Post-mission rewards menu, then a black loading screen. The player is out of the mission maps.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The last mission-world shot was before this chunk (around 850–871 in the previous context).

## 15:16–15:47

Cinematic only: the jumpship's flight over mountains, clouds and a storm, then a reveal of the giant sphere over a city. These are camera shots, not player positions.

Proposed region: Post-mission travel cinematic (outside the mission atlas); native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Not represented in any supplied map bubble. A search of the static sequence metadata found no Tower, Traveler, City or 'last safe' text.

## 15:48–15:54

Loading or transition screen in the middle of the cinematic.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 15:55–16:37

Cinematic arrival: the ship flies to a tall tower block, and the Guardian is set down by transmat on a railed overlook plaza. Scripted shots show them walking to the railing, then turning toward wide stairs and a white spired structure. All positions are camera-authored and none are player-controlled.

Proposed region: Tower arrival plaza (cinematic; not a mission map); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region name comes from the on-screen subtitle 'this Tower'. The atlas covers only the guardian mission, so no bubble applies.

## 16:38–16:49

Black loading screen. No position.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## Final visible location

```json
{
  "time_seconds": 1009,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [
    "Black loading screen with a hexagonal glyph at lower right",
    "Last in-world (cinematic) shot at 996\u2013997: the Tower plaza stairs below a white spired structure, with red banners"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The player is between the arrival cinematic and the next playable space. The destination is not yet visible.",
    "The Tower plaza is cinematic framing and is not registered to any supplied map."
  ]
}
```

