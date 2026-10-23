# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 04:50–04:59

Restricted optical imagery gives way to a cinematic view of armed figures among wrecked cars. Their motion is separate from player movement.

Proposed region: Cosmodrome highway outside the wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:1.

Uncertainty: Map 14 is a contextual setting association.; The cinematic controller is a candidate, not a verified playback binding.; No actor origin is registered to these figures.

## 05:00–05:14

The cinematic camera moves between cars with the wall on its left, then tilts up as Ghost approaches and opens its shell. G086 is a candidate resurrection-area volume, not a measured location of the camera.

Proposed region: Cosmodrome highway outside the wall; native map: 14; confidence: medium.

Source feature candidates: G086.
Controller/resource references: 992bb471:6:1.

Uncertainty: G086's association is based on context and its authored role hint; no boundary crossing is proven.; The cinematic viewpoint is not player XYZ.

## 05:15–05:17

Black transition conceals any relocation between the external cinematic camera and the awakening viewpoint.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No world geometry is visible.

## 05:18–05:57

The first-person viewpoint brightens beside a rusted blue-and-orange vehicle, rises to face Ghost, dips to examine gloved hands, and returns to Ghost. The wall and surrounding car field remain the principal landmarks.

Proposed region: Cosmodrome highway outside the wall; native map: 14; confidence: medium.

Source feature candidates: G086.
Controller/resource references: 992bb471:6:2.

Uncertainty: The first-person cinematic controller is a plausible association only.; G086 is not registered to the visible vehicle.; Apparent rising and hand movement do not prove player control.

## 05:58–06:04

The camera pans from Ghost's former position toward the wall entrance, framing a pale route through the wrecked cars.

Proposed region: Cosmodrome highway outside the wall; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 992bb471:6:2.

Uncertainty: This remains a likely scripted camera orientation; forward player movement is not yet demonstrated.

## 06:05–06:11

A second black transition hides the handoff into the subsequent running view.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither relocation nor continued occupancy can be verified.

## 06:12–06:24

The viewpoint runs toward the wall through an open path between cars, weaving around wrecks and an overturned vehicle. G060 is a candidate for early objective presentation; G057 is the authored highway objective navigation point, not a registered HUD-marker coordinate.

Proposed region: Cosmodrome highway outside the wall; native map: 14; confidence: medium.

Source feature candidates: G060, G057.
Controller/resource references: 992bb471:29:42, 992bb471:32:3.

Uncertainty: The top-down and oblique atlas show the first-objective volume apart from the wall-side objective cluster, but do not register this route.; No specific pigeon origin is matched to the visible birds.

## 06:25–06:31

The route rises beside damaged shelters, follows a wall-side ledge with a railing and arrow sign, then climbs over a fallen door panel into the open entrance. G087, G069, and G071 are candidate approach/entry features.

Proposed region: Highway approach to the wall entrance; native map: 14; confidence: medium.

Source feature candidates: G087, G069, G071.
Controller/resource references: 992bb471:29:30.

Uncertainty: Their source footprints cluster near the wall-side objective, but visible landmarks do not uniquely locate a boundary.; Map 14 denotes the approach association, not a verified bubble-switch time.

## 06:32–06:38

The viewpoint climbs successive interior stairs through rusted walls, conduits, landings, and large pipes. G104 is a candidate interior-entry sensor; its feature map remains unresolved at -1 despite a Breach-scoped controller instance.

Proposed region: Wall interior approaching the Breach catwalk; native map: 3; confidence: medium.

Source feature candidates: G104.
Controller/resource references: 3c2f5ed5:29:46.

Uncertainty: Map 3 is supported contextually by the continuous interior route and later Breach title.; G104 itself is not reassigned from map -1 to map 3.; Exact entry time and source-coordinate direction are unknown.

## 06:39–06:43

The route leaves the stairs for a railed catwalk with slanted lit windows on the right, then proceeds into darkness. A forward beam appears while the weapon objective guides movement ahead.

Proposed region: Breach entrance catwalk; native map: 3; confidence: medium.

Source feature candidates: G090, G056.
Controller/resource references: 992bb471:32:11.

Uncertainty: G090 tv_flashlight is a role-based candidate with feature map -1 and no controller association in its record.; The weapon nav point G056 is not proven to coincide with the projected marker.

## 06:44–06:49

The viewpoint crosses the dark catwalk beneath beams, approaches and climbs a short staircase, then turns toward a braced wall opening with a vertical pipe. G089/G076 provide an overhead-event candidate; G019 provides a separate wall-climb candidate.

Proposed region: The Breach, Old Russia, Earth; native map: 3; confidence: medium.

Source feature candidates: G089, G076, G019.
Controller/resource references: 3c2f5ed5:29:47, fc0e45a3:29:122.

Uncertainty: The location name is directly displayed, but atlas registration remains approximate.; G089 and G076 retain feature map -1.; The small form at 407 cannot establish execution of the wall-climb controller.; No authored point is substituted for player coordinates.

## Final visible location

```json
{
  "time_seconds": 409,
  "region": "The Breach, Old Russia, Earth",
  "map_bubble": 3,
  "visible_landmarks": [
    "Wall opening with X-shaped metal braces",
    "Large vertical pipe behind the opening",
    "Rusted wall panels illuminated by a circular forward beam",
    "Upper end of the recently climbed short staircase"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Region text is visible in the preceding and final frames; map 3 is a contextual atlas association rather than a measured camera registration.",
    "FIND A WEAPON remains active; no weapon acquisition is shown.",
    "The possible actor seen in the opening at 407 is not clearly identifiable at 409.",
    "The exact position, heading, active sensor occupancy, and continuation at 410 are unresolved."
  ]
}
```

