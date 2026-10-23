# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 14:50–14:52

The rewards interface supplies no world-space movement or player location.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ship tooltip is an interface element, not a spatial observation.

## 14:53–15:15

Black loading hides all movement between the rewards interface and the mountain cinematic.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither route nor destination can be measured during this interval.

## 15:16–15:27

The cinematic follows a ship through snowy peaks, above clouds and across a forested mountain valley. Cuts alternate distant rear views and side views; they do not supply one continuous navigable route.

Proposed region: Unregistered mountain and cloud flight scenery; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Guardian's presence aboard the ship is inferred from the arrival narrative.; No supplied geometry feature can be matched to these peaks or slopes.

## 15:28–15:38

The ship passes through storm clouds. Camera movement then follows a bright opening into warmer clouds, where the ship crosses the foreground again.

Proposed region: Unregistered storm and cloud flight scenery; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Motion streaks and camera travel cannot be converted into ship speed, distance or player coordinates.

## 15:39–15:47

The approach opens onto a City beneath the Traveler, with a prominent tower in the foreground. The ship remains small relative to the settlement.

Proposed region: City exterior beneath the Traveler; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region naming is supported by later subtitles and visual continuity; the atlas has no verified corresponding map.; This is cinematic travel, not observed player-controlled traversal.

## 15:48–15:54

Black loading interrupts the flight presentation before the closer Tower approach.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The physical or logical gap between the two cinematic sections is unobserved.

## 15:55–16:04

A rapid low pass resolves into an approach toward the Tower's upper platform, with the Traveler to the left and the illuminated City below. The camera closes on the large rectangular tower body and its projecting rooftop terraces.

Proposed region: Tower exterior approach; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The initial blurred ground cannot be registered.; Later subtitles support the Tower name but provide no coordinate transform.

## 16:05–16:11

The ship enters a terrace view from the left, hovers just beyond the railing between red banners, and produces a light below its center. The Guardian subsequently appears crouched on the near-side paving while the ship departs overhead toward the upper right.

Proposed region: Tower arrival terrace; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The light-to-arrival relationship is strongly suggested rather than continuously sampled.; The terrace cannot be assigned to map 13 merely because that map contains a ship object.

## 16:12–16:21

The Guardian stands on the paved area inside the perimeter railing, overlooking the City, with planted areas to either side. The camera approaches from behind as the floating companion hovers nearby.

Proposed region: Tower arrival terrace overlooking the City; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Only posture changes and possibly small steps are evident; most image displacement comes from the camera.

## 16:22–16:30

The camera circles the Guardian toward the plaza-facing side, revealing steps, planters, red banners and white structural supports. The Guardian turns from the overlook toward the stairs while the companion moves inward.

Proposed region: Tower terrace adjoining the central plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera orbit is distinct from actor translation.; No authored volume crossing or proximity report can be identified.

## 16:31–16:37

The Guardian faces inward at the base of the broad steps and advances a short distance toward the central plaza. Other figures occupy the right side and upper landing. The view then fades.

Proposed region: Tower central plaza approach; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No traversal up the entire staircase is shown.; The apparent movement belongs to cinematic staging; player control remains unproven.

## 16:38–16:49

The world view is absent during black loading. The last visible location was the Tower plaza approach, but the current runtime position is unknown.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: A subsequent playable spawn or further transfer is not shown.

## Final visible location

```json
{
  "time_seconds": 1009,
  "region": null,
  "map_bubble": null,
  "visible_landmarks": [],
  "player_xyz": null,
  "uncertainty": [
    "The final sample is black loading with a geometric indicator.",
    "The last visible Guardian location was the Tower plaza approach at the foot of broad steps, clearly shown through 996 and fading at 997.",
    "The subsequent runtime player position and any playable Tower spawn are unobserved."
  ]
}
```

