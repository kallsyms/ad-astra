# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 00:00–00:24

Black frames and opening graphics transition into a star field containing a small approaching object. No player body, controllable camera or ground route is established.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative object and camera motion cannot be separated.

## 00:25–00:32

The cinematic camera moves from a close capsule view to broad views of the capsule against a planet and its surface. This presents an orbital-to-surface approach rather than a measured player path.

Proposed region: Planetary approach; subsequently identified on screen as Mars; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied atlas registration connects this planetary imagery to a mission bubble.

## 00:33–00:49

The capsule descends through haze, appears with lower exhaust plumes, and settles upright in a dusty basin framed by ridges. Camera cuts alternate between exterior close-ups, an empty basin and the landing assembly.

Proposed region: Mars cinematic landing basin, identified retrospectively by the setting title; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No continuous trajectory or exact touchdown position can be recovered.

## 00:50–00:58

After a dark transition, a suited figure faces out through a confined opening. Ground shadows and close suit and boot views suggest movement from the capsule opening down to the surface.

Proposed region: Mars cinematic landing site; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The descent is fragmented by cuts; individual identities and exact stepping positions remain unresolved.

## 00:59–01:08

A boot presses into granular soil, leaving a footprint. Wider shots establish three figures near an upright lander on an open plain with distant mesas and ridges.

Proposed region: Mars, present day, as displayed by the cinematic; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The footprint and lander have no justified correspondence to supplied feature IDs.

## 01:09–01:21

The group remains near the lander while touching suit equipment, examining a wrist display and gesturing. The lander remains behind the group when the view widens.

Proposed region: Mars cinematic landing site; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither wrist-display use nor gestures supply a readable destination.; Helmet-framed shots do not establish a playable first-person phase.

## 01:22–01:29

An empty plain is shown before rear views of the three figures walking toward low rocky terrain. They next appear as distant silhouettes on a rise and continue across it in a spaced line.

Proposed region: Mars cinematic plain and low ridge; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Cuts omit the continuous connection between the landing site and the ridge.; Travel distance and elapsed story time cannot be measured.

## 01:30–01:37

The figures climb a loose, dusty incline among scattered rocks. The leader gains an elevated foothold and briefly pauses with a rifle-shaped object as the others follow. A landscape insert shows steeper crags.

Proposed region: Mars cinematic rocky ascent; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No measured heading or connection to an authored trigger boundary is available.

## 01:38–01:44

A helmet-framed view looks along and down the slope. Close boots disturb loose soil, followed by a wide view of three figures ascending a steep ridge. A foreground figure then turns as the companions approach.

Proposed region: Mars cinematic steep ridge; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The viewpoint's identity and continuity between close and wide shots are not independently established.

## 01:45–01:49

The group traverses an exposed ascending slope and appears among large broken rocks at a local crest. The final view closes on one figure's helmet.

Proposed region: Mars cinematic rocky crest; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied geometry identifies this crest.; There is still no independently observed player location or gameplay handoff.

## Final visible location

```json
{
  "time_seconds": 109,
  "region": "Mars cinematic rocky crest; setting established by earlier on-screen title",
  "map_bubble": null,
  "visible_landmarks": [
    "Reflective helmet filling the foreground",
    "Dusty pale sky",
    "Faint distant rocky terrain; preceding shots show large broken rocks at the group's crest"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This locates the cinematic subject only; no playable character position has been established.",
    "No supplied feature identifies the crest or registers its camera.",
    "The action after the final sample is unseen."
  ]
}
```

