# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:47

Sandy cable-following approach to the tower's dark lower base, followed by a turn into the rock-side recess. The tower, adjacent rocks, and raised structure broadly agree with the map-14 surface crop. S043 is a candidate approach-dialogue volume, not a measured crossing. It is map 14, key 3d68033c:58:46, source 80d0bbad. S176 is the larger tower1 encounter volume, map 14, key 77e0c26a:58:120, source 80d12ced.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S043, S176.
Controller/resource references: 3d68033c:5:9, 77e0c26a:28:64.

Uncertainty: Region assignment uses the continuous route, later region display, and supplied alias.; No camera registration establishes entry into either volume.; The initial dialogue may have been triggered before 390.

## 06:48–06:56

The player fights in the rock recess beside the base, then turns onto the metal ramp and ascends. This is a relative landmark route; the surface detail views support a raised built structure among rock masses but do not identify the exact traversed ramp polygons.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: Association with tower1 is provisional.; No physical acceptance or occupancy report is supplied.

## 06:57–07:19

The player advances up the sloped metal approach, uses its edge while reloading, reaches the upper platform, and turns toward the dune-facing side opening. S178 is a nearby authored tower2 monitor volume, key 77e0c26a:58:130, source 80d12ced, but it is a small elevated volume with Z bounds approximately 71.12–73.12; the visible ascent does not establish that the player entered it.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65, 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:1:48, 77e0c26a:1:49.

Uncertainty: Controller IDs identify candidate authored encounter families, not confirmed memberships of visible actors.; The tiny tower2 sensor must not be treated as a general upper-platform floor volume.

## 07:20–07:26

The route rounds the tower wall into the console recess. The strongest spatial association is the cluster of S017, the phase_4 button nav point; S025, the phase_3 goto nav point; and S474, the mesa Ghost device placement. S017 and S025 come from 80d0bb84 with keys 33ccb0f0:44:61 and 33ccb0f0:44:88. S474 is map 14, key 77e0c26a:4:54, source 80d12d6b. Nearby S473 is a distinct chapter-3 button placement, key 77e0c26a:4:53, source 80d12d6a, and must not be merged with S474. S044, key 3d68033c:58:47 from 80d0bbad, is the narrow terminal-dialogue volume around this cluster.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S025, S044, S473, S474.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 77e0c26a:4:54, 3d68033c:5:10.

Uncertainty: The console behavior and cluster support identification, but no registered pose proves occupancy of S044.; Shared proximity does not make S473 and S474 the same phase object.

## 07:27–07:35

The player remains close to the console during Ghost deployment and hovering. S474's supplied object definition explicitly binds device group dg_m05_mesa_ghost, making it the strongest candidate for the visible interaction. Its authored origin is an object origin, not player coordinates. The north/east surface details place this cluster against the built structure but omit dynamic interaction objects and activation state.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S474.
Controller/resource references: 77e0c26a:4:54, 33ccb0f0:32:6, 33ccb0f0:61:91.

Uncertainty: The runtime binding from the phase_4 slot reference to this particular placement is not directly demonstrated.

## 07:36–07:48

The player leaves the console recess through the exterior opening, traverses the metal platform around the tower, looks over the canyon, and drops to the sand. This remains within the broader tower setting. The departure dialogue references the mesa bubble through 3d68033c:55:52, whose map is 14; it does not supply a local exit plane.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S474.
Controller/resource references: 3d68033c:55:52, 3d68033c:5:12.

Uncertainty: Leaving the visible recess cannot be equated with leaving an authored volume.; The tower surface crop is not a complete terrain or walkability model.

## 07:49–07:56

Navigation mode confirms Rubicon Wastes; the player mounts the Sparrow and rides downhill through the canyon into the installation area, passing the illuminated building on the right. The current travel goal is plausibly the phase_5 gatehouse goto objective. Its destination S026 is on map 9, not the current player location.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: S026 is a candidate destination association only; its source 80d0bb84 and key 33ccb0f0:44:95 do not locate the player.

## 07:57–08:04

The Sparrow follows a winding sandy route around rock formations and containers, then enters a metal-framed passage in the rocks. The supplied surface crop does not provide enough registered detail to assign each turn to a particular authored tunnel or garage monitor.

Proposed region: Rubicon Wastes approach to Iron Line; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The physical entrance and the native bubble boundary may differ.; No exact transition second is established.

## 08:05–08:13

The route continues through a rock-and-metal tunnel and up ramps bounded by circular ribs and strip lights. The player passes another rider, approaches crates, and dismounts. No local feature is confidently registered to this corridor.

Proposed region: Passage toward Iron Line; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The corridor may straddle native map scopes.; Dismount position is not measured.

## 08:14–08:22

On foot, the player ascends further metal ramps and passes the final equipment cluster. The Iron Line banner appears at the end of this stretch. The supplied map-9 top and oblique views show authored volumes and a clustered gatehouse destination, but contain no environment mesh sufficient to register these ramps.

Proposed region: Iron Line approach; Iron Line banner visible by 501–502; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 9 is supported by the banner and supplied alias at the endpoint, but the start of this segment cannot be assigned precisely.

## 08:23–08:29

The player approaches the blue-lit circular entrance and proceeds into the rocky chamber toward the objective marker. The Iron Line banner supports map 9. Candidate phase_5 completion uses the map-9 gatehouse bubble reference 33ccb0f0:55:92 and player trigger 33ccb0f0:29:46. The objective cluster S026/S020 represents successive goto and gate-wall goals, both from 80d0bb84, keys 33ccb0f0:44:95 and 33ccb0f0:44:69. Their proximity in the atlas does not show that the player has reached those points.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026, S020.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92, 33ccb0f0:32:13.

Uncertainty: The circular entrance is not conclusively identified as the gate named by the objective.; No measured crossing of the larger phase_6 trigger volume is established.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rocky chamber beyond the blue-lit circular entrance",
    "Large dark curved metal structural panels overhead and to the sides",
    "Sandy ground with scattered debris",
    "Small upright lamps along the rock walls",
    "Objective diamond ahead-right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map identification uses the recent Iron Line HUD banner and the supplied region alias, not a registered pose.",
    "The player has not visibly reached or interacted with the gate-objective destination.",
    "The exact relationship to S031, the phase_6 wall-trigger volume, is unmeasured.",
    "No frame at 510 is supplied."
  ]
}
```

