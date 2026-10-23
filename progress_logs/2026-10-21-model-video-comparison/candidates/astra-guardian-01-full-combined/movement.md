# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 01:30–01:36

The cinematic explorers proceed uphill through dust and scattered rocks. The leader gains a raised rock while the following pair remain below. This describes depicted actor movement, not a measured player path.

Proposed region: Dusty rocky cinematic ascent; Mars attribution inherited from supplied continuity; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The current frames do not independently label the planet.; No landmark matches an authored mission feature with sufficient specificity.

## 01:37–01:42

The sequence alternates between a steep escarpment, a visor-framed look across and down the slope, boots negotiating loose ground, and three figures near the upper part of a rock face.

Proposed region: Cinematic rocky escarpment; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Cuts prevent recovery of a continuous traversed route.; The downward viewpoint does not prove falling.; The visor wearer is not established as the playable avatar.

## 01:43–01:48

Two explorers approach a foreground companion. A subsequent distant view places the group on a hillside rising toward screen right, followed by their arrival among broken rocks on a crest.

Proposed region: Cinematic hillside and rocky crest; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The apparent progression is editorially connected but not spatially registered.; No volume boundary, interaction point or objective marker is visible.

## 01:49–01:56

After a visor close-up, a wide shot locates the three explorers together on a ridge beneath a huge pale sphere. The framing widens; no distinct further traversal is resolved.

Proposed region: Cinematic ridge beneath a pale sphere; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera widening is not evidence of player movement.; The sphere's distance and altitude cannot be measured.; This remains a cinematic setting, not a localized playable area.

## 01:57–02:08

The physical landscape disappears into a title card and then a developing circular diagram. No avatar or traversable surroundings are visible.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No movement or map transition can be localized from the title graphics.

## 02:09–02:49

The illustrated view moves outward from a pale sphere through planetary compositions to a wider orbital diagram with a golden star. These are changes in graphic framing, not a route through mission geometry.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Planet names in subtitles cannot be converted to mission map IDs.; Illustrated trajectories have no established relationship to authored activity points or volumes.

## 02:50–03:08

The orbital illustration is encircled by dark shapes and fades away. Subsequent frames contain only subtitles against black, leaving no observable actor position.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No physical destination can be inferred from the fade.

## 03:09–03:29

The screen remains black, later showing an animated lower-right indicator and a temporary upper-right item notification. No route, avatar, floor or destination landmark is visible.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The supplied known playable start is contextual information, not proof that the player is already in map 14.; The next visible location lies outside the supplied frames.

## Final visible location

```json
{
  "time_seconds": 209,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [],
  "player_xyz": null,
  "uncertainty": [
    "The last frame shows a black screen and a faint animated lower-right emblem, with no physical scene.",
    "The last physical setting visible was the cinematic rocky ridge beneath a pale sphere at 116; it is not an established player location.",
    "The supplied known playable start in the Cosmodrome does not establish that the player has reached or loaded it by 209.",
    "No frame at 210 or later destination reveal is supplied."
  ]
}
```

