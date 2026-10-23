# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 01:30–01:36

Cinematic subjects climb a dusty incline among scattered rocks. The leader gains an elevated foothold while two companions approach from below; the camera alternates between side, frontal and rear views.

Proposed region: Dusty rocky ascent; Mars attribution carried provisionally from previous-context.json; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Confidence concerns visible relative movement only.; The earlier setting title is not independently visible in this interval.; No authored feature or registered camera matches this ascent.

## 01:37–01:37

The camera shows steep crags and a distant pointed mountain without a securely identifiable subject position.

Proposed region: Cinematic mountain landscape; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The landscape insert does not establish a continuous path from the preceding foothold.

## 01:38–01:42

A helmet-framed viewpoint looks along and then down toward the slope. A boot close-up shows a step in loose ground, followed by a distant view of three figures ascending a diagonal ridge.

Proposed region: Cinematic steep ridge; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The edits suggest one ascent but do not register the close-ups to particular figures or measured positions.; No fall or trigger-volume crossing is established.

## 01:43–01:50

One figure turns while companions approach. Subsequent wide views place the group along an exposed slope and then among large broken rocks at an apparent crest; the sequence ends on a helmet close-up.

Proposed region: Cinematic rocky crest; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The crest is a visual interpretation, not a supplied region alias or authored destination.; Shot continuity does not establish continuous player travel.

## 01:51–01:56

Three figures occupy a rocky ridge below an immense sphere. The composition shifts emphasis upward toward the sphere rather than showing a further identifiable route.

Proposed region: Cinematic ridge beneath immense sphere; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied geometric landmark registers this ridge.; Cinematic subjects cannot be equated with the playable Guardian's position.

## 01:57–02:04

The landscape is replaced by a title presentation; there is no visible physical route or character movement.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The title does not reveal any underlying loaded world or player position.

## 02:05–03:00

Graphic assembly, cuts and outward framing move between a pale sphere, colored planets, an Earth-like globe and a larger celestial diagram. These are illustrated presentation changes rather than evidence of player travel between locations.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Planetary imagery and narration cannot be assigned to the mission atlas's map bubbles.; No physical camera pose or playable surface is supplied for these graphics.

## 03:01–03:11

The illustrated scene fades away. Subtitles persist and then disappear over black; no location or movement remains visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The absence of scenery does not establish whether the player is stationary, uninstantiated or being transferred.

## 03:12–03:29

Black-screen presentation continues with a changing lower-right symbol and a temporary upper-right notice. No destination environment becomes visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Loading is plausible, but neither the source nor destination map is observable.; The eventual Cosmodrome start supplied by the index is not a measured current location.

## Final visible location

```json
{
  "time_seconds": 209,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [],
  "player_xyz": null,
  "uncertainty": [
    "The final sample is black with a faint lower-right geometric symbol; it provides no physical location.",
    "The last visible physical setting was the cinematic rocky ridge beneath an immense sphere at 116 seconds.",
    "That cinematic setting does not establish the playable Guardian's location.",
    "The atlas's eventual Cosmodrome start does not prove that map 14 is active during this black-screen interval."
  ]
}
```

