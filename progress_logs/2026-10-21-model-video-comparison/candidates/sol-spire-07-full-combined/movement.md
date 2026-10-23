# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 11:30–11:43

Remain immediately before the red gate during scanning and mechanism rotation. The authored Ghost/button cluster beside ambush_door is a plausible functional match: S358 and S359 are close to S353 in map 9.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S353, S358, S359.
Controller/resource references: db9e22b4:4:1, 33ccb0f0:4:12, 33ccb0f0:4:22.

Uncertainty: Object-to-image registration remains a candidate match.; S353 source/config 80d0066e, object family 4/index 1, phase 811c9dc5, scope map 9/state 3a1e396e.; S358 source/config 80d0066b and S359 source/config 80d0066c use object family 4/indices 12 and 22, phase 59f177c7, scope map 9/state 3a1e396e.; Authored origins are not measured player positions.

## 11:44–11:52

Move away toward the adjoining slope, turn back toward the open red gate, then skirt the pale housing and red framework while looking into the chamber.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S353.
Controller/resource references: db9e22b4:4:1.

Uncertainty: No continuous view proves traversal of the red gate opening.

## 11:53–12:17

Fight from the pale housing's edge, withdrawing behind it and repeatedly peeking toward the dark opening. The map-9 exit squads are candidates for this group, but no individual actor is registered to them.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: db9e22b4:1:20, db9e22b4:1:21.

Uncertainty: Candidate squad controllers sq_exit_a and sq_exit_b are family 1/indices 20 and 21, phase 811c9dc5, scope map 9/state 3a1e396e; configs 80d0067c and 80d0067d, squad definitions 80d00669 and 80d0066a.; Their names and timing do not identify the visible enemies or prove activation.

## 12:18–12:30

Leave cover, pass the fallen enemies and diagonal support, cross the rocky chamber floor, and ascend the broad metal ramps toward the rock wall.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The supplied atlas does not identify these ramps as physical surfaces.

## 12:31–12:38

Approach the rock-set circular door, move close to its blue-lit hub, and pass through after the door shifts aside.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied identifier securely distinguishes this door's controller or the native map boundary.

## 12:38–12:42

Ascend the first amber-lit connecting corridor toward its small doorway.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The nearby displayed dialogue does not localize the player inside unresolved-map volume S047.

## 12:43–12:48

Cross the rounded gray chamber, pass the tall crate and cylinder stack, turn right, and approach its smaller exit.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No securely registered authored landmark is available for this room.

## 12:49–12:55

Ascend the second amber-lit passage, reach its rounded end, turn right, and continue up the next ramp.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Keep banner begins during this route; exact physical and native boundaries remain unresolved.

## 12:56–13:00

Continue through the angular entrance into the Keep interior. The map-28 travel objective point S027 is a plausible destination association for the transition from Storm the Keep to Capture the Spire.

Proposed region: The Legion's Keep; native map: 28; confidence: medium.

Source feature candidates: S027.
Controller/resource references: 33ccb0f0:32:23.

Uncertainty: S027 is activity point 33ccb0f0:44:100, source 80d0bb84, map 28.; The associated player-objective controller is family 32/index 23, config 80d0bb6c, phase 9ceb3562, placement map -1; it is listed in map-28 scope state 162aa800 and other scopes.; The activity point is not a measured crossing position or proof of the completion radius.

## 13:01–13:11

Circle the pale machinery base, ascend the interior ramp, turn left past cylinders, and emerge through the low opening onto an exposed platform overlooking the elevated span.

Proposed region: The Legion's Keep; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region association follows the displayed banner and continuous route; no exact pose registration exists.

## 13:12–13:23

Advance along the right side toward the lit passage beneath the span, briefly look overhead, then climb the short ramps. S036 and S013 are candidate dialogue/bridge-approach associations, not demonstrated volume crossings.

Proposed region: The Legion's Keep; native map: 28; confidence: medium.

Source feature candidates: S036, S013.
Controller/resource references: 3d68033c:5:25, f305afe6:29:52.

Uncertainty: S036 is map-28 volume 3d68033c:58:38, source 80d0bbad; its record has no controller links.; Sequence family 5/index 25 has placement map -1, phase 811c9dc5, config 80d0bb9f; it is listed in map-28 scope state 162aa800 and other scopes.; S013 is map-28 volume f305afe6:58:109, source 80d0070c, directly linked to player-trigger family 29/index 52, config 80d00731, phase 811c9dc5, scope map 28/state 162aa800.

## 13:24–13:29

Turn left up the broad ramp, crest beside the dark crate, move around its left side, and look toward the route ahead and airborne figures. S037 and the bridge-spawn volumes are reconstruction candidates for this vicinity.

Proposed region: The Legion's Keep; native map: 28; confidence: medium.

Source feature candidates: S037, S009, S010.
Controller/resource references: 3d68033c:5:26, f305afe6:29:48, f305afe6:29:49.

Uncertainty: S037 is map-28 volume 3d68033c:58:39, source 80d0bbad, with no controller links in its feature record.; Sequence family 5/index 26 uses config 80d0bba0, phase 811c9dc5, placement map -1; map-28 scope state 162aa800 is among its listed scopes.; S009 and S010 are map-28 volumes f305afe6:58:105 and :58:106, source 80d0070c, linked to player-trigger family 29/indices 48 and 49, configs 80d00727 and 80d00728, phase 811c9dc5, scope map 28/state 162aa800.; Neither the visible route nor the figures establishes acceptance of either spawn trigger.

## Final visible location

```json
{
  "time_seconds": 809,
  "region": "The Legion's Keep",
  "map_bubble": 28,
  "visible_landmarks": [
    "Upper exposed platform beyond the broad ramp",
    "Large dark equipment crate beside the recent route",
    "Illuminated structure ahead across the platforms",
    "Massive illuminated vessel-like structure overhead to the right",
    "Two airborne humanoid figures above the route"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 28 follows the displayed Keep banner, supplied alias, and continuous route; no exact camera registration exists.",
    "The player has not demonstrably crossed a particular bridge-trigger boundary.",
    "The figures' subsequent landing and combat are unseen."
  ]
}
```

