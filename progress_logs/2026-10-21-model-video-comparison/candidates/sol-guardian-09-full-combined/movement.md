# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 14:50–14:52

The rewards interface supplies no world-space movement or character position.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: A reward picture is not a location anchor.

## 14:53–15:15

Black loading and the temporary ship notification hide the environment and any movement.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither departure position nor destination position can be recovered.

## 15:16–15:24

The visible craft traverses snowy mountain clouds, recedes over a cloud field and is then followed from the side. These are edited views of the craft; the Guardian remains unseen.

Proposed region: Unregistered mountain and cloud flight cinematic; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No continuous route connects the camera cuts.; The supplied mission atlas does not register these landscapes.

## 15:25–15:35

The craft crosses a misty forested valley, then dark clouds. The presentation moves through lightning-like flashes and converging streaks into a bright transition.

Proposed region: Unregistered valley and storm-cloud cinematic; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera motion and craft motion cannot be separated metrically.; No geographic threshold or authored sensor crossing is established.

## 15:36–15:47

Warm clouds open onto the sphere and city panorama. A small craft continues toward the skyline while the camera develops the wide view, followed by a fade.

Proposed region: City and Traveler arrival panorama, identified by later subtitles; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Guardian's presence aboard the craft is inferred from the arrival presentation.; No coordinate relationship to mission map 13 or another atlas bubble is supported.

## 15:48–15:54

Black loading interrupts geographic continuity between the panorama and the next approach shots.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Movement during this transition is unseen.

## 15:55–16:04

The cinematic moves rapidly over terrain, then reveals a craft approaching a tall rectangular tower. The camera passes alongside the tower toward its projecting upper platforms beneath the sphere.

Proposed region: City/Tower aerial approach cinematic; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The first two frames show camera travel without a visible carrier.; The tower's visual form has no supplied atlas feature identifier.

## 16:05–16:09

An outward-facing terrace view is framed by red banners and planted edges. The craft enters from the left and hovers above the central tiled pad in front of the railing, with a blue-white effect beneath it.

Proposed region: Tower overlook terrace, cinematic; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Confidence concerns the visible relative layout, not native coordinates.; No Guardian position is visible until the next frame.

## 16:10–16:12

The Guardian is crouched on the central pad beneath the departing craft, then rises to stand. The railing lies behind, with recessed grass strips on either side of the paved approach.

Proposed region: Tower overlook terrace, cinematic; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The arrival animation is only sampled at one-second intervals.; No transport endpoint coordinates or player spawn record are supplied.

## 16:13–16:21

The Guardian remains near the central terrace position while the companion hovers nearby. The camera advances and arcs around the character; no substantial walking route is visible.

Proposed region: Tower overlook terrace, cinematic; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Small character turns and shifts cannot be converted into measured translation.; Subtitle onset does not prove a location sensor report.

## 16:22–16:30

The camera continues around the Guardian, bringing the stairs and plaza buildings into view. The companion moves across the character's front. The Guardian remains in approximately the same terrace area.

Proposed region: Tower terrace beside the broad plaza stairs, cinematic; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The camera orbit prevents exact comparison of character displacement.; No authored mission feature can be matched to the stairs, planters or companion path.

## 16:31–16:37

The Guardian faces toward the broad stairs and upper arched structure, remaining near their foot while the companion floats ahead. Other figures occupy the upper steps and right edge. No ascent is shown before the fade.

Proposed region: Tower terrace at the foot of the plaza stairs, cinematic; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Tower designation comes from the displayed subtitle.; The mission atlas supplies no registration for this terrace or its figures.

## 16:38–16:49

Black frames and loading hide the Guardian and destination. The preceding terrace location cannot be assumed to persist as an active playable position.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The next visible or playable location is outside coverage.

## Final visible location

```json
{
  "time_seconds": 1009,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [],
  "player_xyz": null,
  "uncertainty": [
    "The final frame shows black loading with a geometric emblem and no visible world location.",
    "The last clear geographic view is at 996: the Guardian near the foot of broad Tower plaza stairs, with planters, red banners, an arched upper structure and other figures. That view fades at 997.",
    "Tower naming is supported by subtitles at 991\u2013993, but no native mission-map registration is supplied.",
    "The final loading stage does not establish that the preceding cinematic position persists as the active player location."
  ]
}
```

