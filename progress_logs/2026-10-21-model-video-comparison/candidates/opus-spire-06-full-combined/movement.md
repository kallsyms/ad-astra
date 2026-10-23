# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 09:50–10:02

In the gatehouse interior, between the red ladder structure near the round red gate and the blue twin-pipe cover. The player fights from behind low cover.

Proposed region: Iron Line gatehouse interior (inferred); native map: 9; confidence: low.

Source feature candidates: S030, S031.
Controller/resource references: 33ccb0f0:29:47, 33ccb0f0:30:49.

Uncertainty: Containment in S030/S031 is inferred from the continuity of the gatehouse phase, not registered

## 10:03–10:27

Gate area and rocks, up the blue grated ramp to the white-container deck, back down to the pipes, back up the ramp, then across the deck past red canisters toward grey barricades and the rock wall with the round geared hatch.

Proposed region: Iron Line gatehouse interior (inferred); native map: 9; confidence: low.

Source feature candidates: S030.
Controller/resource references: none.

Uncertainty: Relative orientation of ramp, gate and hatch cannot be mapped to authored XY

## 10:28–11:10

Fights around the metal-arched rock tunnel mouth, the grey barricades, the white pylon by the large round geared door, the red girder area, the canister floor and the white conical tower and containers.

Proposed region: Iron Line gatehouse interior (inferred); native map: 9; confidence: low.

Source feature candidates: S030, S352.
Controller/resource references: none.

Uncertainty: S352 (o_device_invis_ambush, about (67.6,-140.4,56.3)) is cited by name and role only; no visible object corresponds to it

## 11:11–11:23

Crosses the grated platform with the green floor object, then the debris floor with bodies, and walks to the red girder wall and the round-seal door with the waypoint.

Proposed region: Iron Line gatehouse, at the button door (inferred); native map: 9; confidence: medium.

Source feature candidates: S022, S359, S353.
Controller/resource references: 33ccb0f0:4:22, 33ccb0f0:32:19.

Uncertainty: The door is associated with the S022/S359/S353 cluster (about (41,-91,62–64)) because of the Deploy Ghost prompt and the objective, not geometric registration

## 11:24–11:44

Stationary facing the round-seal door while the Ghost scans, then turns right to a second round seal on the same wall.

Proposed region: Iron Line gatehouse, at the button door (inferred); native map: 9; confidence: medium.

Source feature candidates: S359, S358, S022, S353.
Controller/resource references: 33ccb0f0:4:22, 33ccb0f0:4:12.

Uncertainty: S358 o_m05_ghost (about (42.4,-89.8,63.6)) fits the Ghost appearing; this is a name/role inference; Whether the second seal at 704 is mc_door_a/b (S354/S355, z about 76) is unregistered

## 11:45–11:49

Moves away from the door through the red girder structure to an opening facing grey barricades, a white pylon and red-lit rock.

Proposed region: Iron Line gatehouse (inferred); native map: 9; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The view at 709 may be the same deck seen earlier, not a newly opened area

## Final visible location

```json
{
  "time_seconds": 709,
  "region": "Iron Line gatehouse, Meridian Bay, Mars (inferred)",
  "map_bubble": 9,
  "visible_landmarks": [
    "red girder structure doorway",
    "grey barricade blocks",
    "white pylon",
    "red-glowing rock beyond"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The opening's relation to the scanned door and to phase 7's route is unknown",
    "Map 9 is inferred from the gatehouse phase features"
  ]
}
```

