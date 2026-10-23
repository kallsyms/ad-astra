# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 18:10–18:15

Remain on the open metal arena platform facing the disintegrating large enemy, then turn across the platform toward the bridge and central machinery.

Proposed region: The Legion's Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map association uses the supplied regional context and visual continuity into the identifiable console assembly.; The partial location banner does not register a boundary crossing.

## 18:16–18:24

Circle the central machinery on the platform, head toward the upright blue panels, and descend onto sand among fallen bodies and pickups. Turn along the sandy perimeter after passing the pale pickup.

Proposed region: The Legion's Keep, platform and adjoining sandy arena; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas does not identify these bodies or pickups.; No measured path or volume-crossing time can be recovered.

## 18:25–18:30

Follow the sandy rise beside a white container and approach the objective-marked stepped circular console. The short console, taller pillar, and connecting beam support association with the authored eye-console and pillar assembly.

Proposed region: The Legion's Keep, eye-console assembly; native map: 28; confidence: medium.

Source feature candidates: S019, S023, S360, S361, S362, S363, S364, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:36, 33ccb0f0:4:43, f305afe6:4:42, f305afe6:4:43, f305afe6:4:46.

Uncertainty: S019 and S023 are coincident activity points; S361 and S362 are nearly coincident button objects.; The post-combat Claim the Eye objective favors button_c, but appearance and location alone do not select its runtime phase.; Authored object origins and activity points are not player coordinates.

## 18:31–18:46

Hold a close frontal position at the console through Ghost deployment and the circular-face transition. Only small camera adjustments occur before and during mission completion.

Proposed region: The Legion's Keep, eye-console interaction position; native map: 28; confidence: medium.

Source feature candidates: S023, S360, S362, S367.
Controller/resource references: 33ccb0f0:4:32, 33ccb0f0:4:43, 33ccb0f0:32:40, 33ccb0f0:33:54, 33ccb0f0:61:108, f305afe6:4:46.

Uncertainty: Listed button_c controllers are candidate associations rather than observed runtime identities.; The player-objective, object-filter, and slot-reference records have placement map -1, unresolved, despite a map-28 scope entry.; No new locomotion boundary crossing is required by the visible sequence, but a previously armed sensor or prerequisite remains possible.

## 18:47–18:52

Leave the console, cross sand past a pale block, approach the green pickup near stacked dark slabs, and turn back toward the central machinery.

Proposed region: The Legion's Keep, sandy arena beside the console; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The green pickup has no established authored identifier.; No boundary event is demonstrated by this movement.

## 18:53–19:00

Look across the arena toward the tall pillar and its circular base, then travel over sand past bodies toward the outer wall and blue upright panels.

Proposed region: The Legion's Keep, arena floor; native map: 28; confidence: medium.

Source feature candidates: S364.
Controller/resource references: f305afe6:4:43.

Uncertainty: S364 identifies the viewed pillar candidate, not the player's traversed surface.; No exact compass heading or distance is registered.

## 19:01–19:05

Follow the wall onto the white-bordered metal surface beside the blue panels, then turn left to overlook the container-and-ramp area.

Proposed region: The Legion's Keep, outer arena platforms; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Partial authored volumes cannot uniquely identify the visible platform or establish a sensor crossing.

## 19:06–19:12

Move toward the block with circular fittings and white strapped container, turn toward the broad ribbed ramp, and climb it beside a fallen body.

Proposed region: The Legion's Keep, container area and broad ramp; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied origin or volume is securely matched to this ramp.; The route is described visually rather than projected onto the atlas.

## 19:13–19:14

Reach the ramp-top platform and face down into its rectangular orange-lit opening without visibly entering it.

Proposed region: The Legion's Keep, raised platform with rectangular opening; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The opening has no established authored identifier.; A final mission transition follows, but a location-triggered exit is unproven.

## 19:15–19:16

Gameplay geometry is no longer visible; the dark transition/loading screen provides no spatial localization.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The outgoing arena is the last identifiable location; the loaded destination remains unseen.

## Final visible location

```json
{
  "time_seconds": 1154,
  "region": "The Legion's Keep, raised platform above the broad ramp",
  "map_bubble": 28,
  "visible_landmarks": [
    "Rectangular orange-lit opening",
    "Metal platform rim",
    "Industrial wall and tall towers beyond"
  ],
  "player_xyz": null,
  "uncertainty": [
    "This is the last identifiable gameplay location, not a location assigned to the loading screen at 1155\u20131156.",
    "The player is not shown entering the opening.",
    "The opening and ramp have no securely matched supplied feature identifiers.",
    "The destination after loading and the requested endpoint at 1157 are unseen."
  ]
}
```

