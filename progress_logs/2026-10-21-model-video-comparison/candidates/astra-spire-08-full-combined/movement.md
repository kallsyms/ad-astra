# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 13:10–13:16

Move along the covered exterior ledge, turn toward the right-side bridge access beside the slanted wall, and look upward. The displayed bridge subtitle supports a candidate association with the authored bridge-dialogue volume.

Proposed region: The Legion's Keep, exterior bridge approach; native map: 28; confidence: medium.

Source feature candidates: S036.
Controller/resource references: 3d68033c:5:25.

Uncertainty: Map 28 is a regional association supported by supplied continuity and alias context, not a newly measured map boundary.; S036 is map-28 volume 3d68033c:58:38, source 80d0bbad. Its crossing is unregistered.; Sequence family 5, key 3d68033c, index 25 has config 80d0bb9f, placement map -1, phase 811c9dc5, and a map-28/state-162aa800 scoped instance.

## 13:17–13:23

Follow the ledge beside the large wall, pass beneath the illuminated rectangular underpass, and climb its short ramp to the landing.

Proposed region: The Legion's Keep, right-side bridge access; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible underpass and ramp have no secure individual feature match in the supplied atlas.

## 13:24–13:30

Turn left up the broad ramp, round the large dark crate, and face the illuminated low structure and distant tower. The Spire subtitle matches the supplied sequence content, but competing volume associations remain.

Proposed region: The Legion's Keep, upper bridge deck; native map: 28; confidence: medium.

Source feature candidates: S037, S038.
Controller/resource references: 3d68033c:5:26.

Uncertainty: S037 is 3d68033c:58:39 and S038 is 3d68033c:58:40, both map 28, source 80d0bbad.; The sequence name suggests S037, but the supplied controller's candidate sensor reference points to S038. Neither establishes measured occupancy.; Sequence family 5, key 3d68033c, index 26 has config 80d0bba0, placement map -1, phase 811c9dc5, and map-28/state-162aa800 scope.

## 13:31–13:44

Fight from the near side of the upper deck between a pale upright barrier, thick pipes, and dark machinery, repeatedly shifting aim toward the low illuminated structure and close enemies. Reloads occur beside available cover.

Proposed region: The Legion's Keep, near bridge fighting area; native map: 28; confidence: low.

Source feature candidates: S009, S010, S013.
Controller/resource references: f305afe6:29:48, f305afe6:29:49, f305afe6:29:52.

Uncertainty: These are candidate bridge-controller associations, not proven crossings or activations.; S009, S010, and S013 are source 80d0070c volumes f305afe6:58:105, f305afe6:58:106, and f305afe6:58:109.; Their player-trigger controllers are family 29, key f305afe6, indices 48, 49, and 52, in map 28, phase 811c9dc5, state 162aa800.; Top-down and oblique views show overlapping footprints and elevations rather than a registered route.

## 13:45–14:08

Move around the large dark housing into the lane beneath the beam, then pivot between that lane and the adjacent pipe-side deck. Stacked pale containers and short ramps provide cover during repeated reloads and changes of target.

Proposed region: The Legion's Keep, bridge machinery lanes; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative movement is visible, but individual machinery and crate origins cannot be registered to supplied authored features.; Repeated turns and enemy exposure do not establish separate trigger crossings.

## 14:09–14:24

Turn toward a short descending ramp and rounded gray container, engage shield-bearing enemies there, then advance past fallen bodies and rotate toward the side of a tall dark housing.

Proposed region: The Legion's Keep, pipe-side bridge deck; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Shield-bearing enemies alone are insufficient to identify S015 or prove entry into a named trench.; No exact platform elevation or player coordinate is measured.

## 14:25–14:38

Face back across the emblem-bearing illuminated structure to attack the elevated Colossus, move to the tall gray block beside the outer railing, peek around it, and then leave cover after the sidearm engagement.

Proposed region: The Legion's Keep, outer edge of bridge deck; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The distant firing platform and cover block have no secure supplied object-origin match.; The Colossus is not assigned to a boss controller merely because it is large or elevated.

## 14:39–14:45

Cross the open deck toward the brightly lit structure with paired emblems, enter its existing opening, climb the orange-walled interior ramp, and turn onto the higher exterior platform beside a dark wall.

Proposed region: The Legion's Keep, passage from bridge deck to upper approach; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The rise is visible but is not a measured source-Z change.; No supplied feature securely identifies this opening as an interaction gate or clearance-controlled barrier.

## 14:46–14:58

Round the wall past a close Psion and face a broader platform containing a central tower, slanted pale supports, black crates, and low gray cover. Pivot between a Phalanx ahead and a Psion beside the right-hand support.

Proposed region: The Legion's Keep, upper defended approach; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region remains consistent with the uninterrupted Keep route, but exact correspondence to S011 or S015 is unresolved.; The central tower is not securely matched to a particular authored object origin.

## 14:59–15:09

Advance toward the large black crate, pass a fallen body, and use the crate for repeated reloads and peeks toward the pale block and lower cover ahead. End facing the same combat area from beside the crate.

Proposed region: The Legion's Keep, upper defended approach; native map: 28; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The player's exact side of an authored trigger boundary is unknown.; No further movement is visible after 909.

## Final visible location

```json
{
  "time_seconds": 909,
  "region": "The Legion's Keep, upper defended approach beyond the illuminated ramp passage",
  "map_bubble": 28,
  "visible_landmarks": [
    "Large black rectangular crate immediately to the right",
    "Low pale block and dark cover ahead",
    "Central tall structure farther ahead-left",
    "Slanted pale structural supports bordering the raised area",
    "Fallen armored bodies on the approach"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 28 is a regional association from supplied continuity, aliases, and the continuous visible route, not a registered location.",
    "The player has reloaded and is peeking toward the ongoing encounter; complete enemy clearance is not established.",
    "No exact relationship to S011, S015, or a later objective controller is demonstrated.",
    "The next second and subsequent outcome are unavailable."
  ]
}
```

