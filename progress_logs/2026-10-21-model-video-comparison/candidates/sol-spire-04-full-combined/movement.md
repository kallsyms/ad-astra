# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:37

Climb the sandy cable-lined approach toward the observation tower, keeping its dark base left and the rock wall right. S025 is a plausible authored destination for this tower-directed travel: phase_3_mesa_goto.pf_objective_goto._nav_point, key 33ccb0f0:44:88, source_tag 80d0bb84, map 14. It is not a measured arrival position.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025.
Controller/resource references: 33ccb0f0:32:3.

Uncertainty: The regional association follows supplied continuity and the later Rubicon Wastes banner. Exact approach geometry and objective acceptance are unregistered.

## 06:38–06:47

Advance between the tower base and the circular-faced equipment block, then turn along the lower wall and cable toward the dead tree and rock-side defenders.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible tower does not register the camera to a particular authored combat volume.

## 06:48–06:56

Fight beside the pale tree and layered rock wall, then turn away and approach the tower's sloping metal access ramp.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No exact authored volume crossing can be assigned to the turn or ramp approach.

## 06:57–07:19

Climb and fight along the inclined metal ramp, repeatedly using its dark edge as cover. Reach the upper tower platform and turn outward to engage a defender against the dunes and layered rock outcrop. This establishes an exterior ramp ascent, not travel to the tower summit.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Authored floor height and exact defender placements are not registered.

## 07:20–07:36

Turn from the upper platform into the console alcove and remain immediately in front of its controls during Ghost deployment. The candidate authored cluster comprises S017, the phase-4 button activity point; S044, the terminal-suggestion sequence volume; and S474, the object bound to dg_m05_mesa_ghost. S473 is a nearby alternative button origin, so the rendered console is not uniquely identified by proximity alone.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S044, S474, S473.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10, 77e0c26a:4:54, 77e0c26a:4:53.

Uncertainty: The matching subtitle, interaction behavior and static cluster support this association, but neither object identity nor a geometric S044 crossing is independently registered.

## 07:37–07:48

Look around the console enclosure and exterior platform, then turn to its edge and descend the sandy slope toward the waypoint beyond the dead tree. The tower is left behind as Cross the Field becomes current.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: The phase-5 objective association is a static candidate; its controller's own map remains -1 despite this visible travel occurring outdoors.

## 07:49–07:57

Summon and mount a Sparrow on the sand, then ride down the canyon past a rock overhang, scattered equipment and a large industrial installation on the right. The navigation overlay explicitly identifies Rubicon Wastes.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region-to-map association uses the supplied alias. Individual route bends and structures are not registered to atlas origins.

## 07:58–08:04

Follow the winding canyon between layered rocks, passing equipment and armored figures, then ascend the sandy approach through a large circular industrial entrance.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 14 is a continuity association for the outdoor portion; the entrance's exact bubble boundary is unknown.

## 08:05–08:12

Ride through a dim tunnel with circular ribs and rock intrusions, turning around equipment and passing another player before approaching a circular end wall and tall work lights.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: This is the visible connector between Rubicon Wastes and the later Iron Line banner. No supplied registration locates the transition within it.

## 08:13–08:21

Dismount beside the tunnel ramp and proceed on foot through connected metal passages, turning through a junction and climbing toward equipment under bright vertical lights. S026 identifies the authored gatehouse travel destination, rather than a point demonstrably reached in these frames.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:32:9, 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: S026 is explicitly on map 9, but its use as a destination does not place the player at its coordinates. Native bubble acceptance may precede the readable banner.

## 08:22–08:26

Enter the banner-identified Iron Line area, move between equipment and approach the blue-lit circular passage. Continue through its segmented rim toward rocky interior space. S045 is a candidate dialogue volume for this approach, retaining map -1; S031 is a separate map-9 wall-objective trigger candidate and is not proven crossed here.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S045, S031.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92, 3d68033c:5:13, 33ccb0f0:32:13, 33ccb0f0:29:47.

Uncertainty: The regional banner supports map 9 through the supplied alias. It does not resolve S045's map or establish S031 sensor acceptance.

## 08:27–08:29

Proceed into the rocky Iron Line interior, facing dark structural masses between pale rock faces and small work lights, with the objective marker to the right. S020 and S031 describe the candidate wall-directed objective area ahead, not a measured player location.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S020, S031.
Controller/resource references: 33ccb0f0:32:13, 33ccb0f0:29:47.

Uncertainty: The marker cannot be registered to S020 from the image alone. No subsequent wall or terminal interaction is visible.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rocky interior beyond the blue-lit circular passage",
    "Pale illuminated rock faces on the left",
    "Dark structural masses ahead",
    "Small upright work lights",
    "Objective marker toward the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The region follows the recent readable Iron Line banner and supplied map-9 alias.",
    "The player is not registered to S020, S031 or another exact feature.",
    "Open the Gate remains displayed; no gate interaction or completion is demonstrated.",
    "The final second through 510 is not supplied."
  ]
}
```

