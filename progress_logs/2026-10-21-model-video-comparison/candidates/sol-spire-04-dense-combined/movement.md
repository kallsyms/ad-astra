# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Uphill approach along the black cable toward the tower, then around its right flank. The tower and later terminal provide a contextual match to map 14's mesa cluster. Candidate features are S176, sp_simple_tower1._trigger_volume, key 77e0c26a:58:120, source 80d12ced, and S043, tv_seq_d_o1_s06, key 3d68033c:58:46, source 80d0bbad. Occupancy monitor 77e0c26a:28:64 references S176's resource; this does not register a crossing.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S043.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: Region identification here is retrospective from the terminal sequence and later location overlay.; No camera-to-source coordinate registration is supplied.

## 06:38–06:54

The player moves beside the tower's sloped base, passes circular-faced equipment, turns back toward the base, then enters the rock-wall pocket containing shielded enemies. This remains a contextual association with the broad S176 tower volume, not a measured route through its vertices.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: No supplied identifier independently identifies the circular-faced prop or rock pocket.; Squad ownership of individual enemies is unresolved.

## 06:54–07:20

The player turns toward and climbs the inclined tower access surface, fighting uphill near yellow-lit wall panels and along the exterior platform. S176 and the tower squad controllers are relevant encounter candidates. S178, sp_simple_tower2._trigger_volume, key 77e0c26a:58:130, source 80d12ced, is a separate tiny authored volume at source Z approximately 71–73; it cannot be assumed crossed merely because the player ascends.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65, 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:1:48, 77e0c26a:1:49.

Uncertainty: The two native tower encounter names do not establish two observed spawn waves.; The footage does not measure player elevation or identify membership in these squads.

## 07:20–07:27

The player enters the orange-framed tower opening and stops at the pale console. Map 14 has a closely grouped mission button/navpoint cluster: S017, phase_4_mesa.pf_objective_button._nav_point, key 33ccb0f0:44:61, source 80d0bb84; S025, phase_3_mesa_goto.pf_objective_goto._nav_point, key 33ccb0f0:44:88, same source; and object origins S473 and S474, keys 77e0c26a:4:53 and 77e0c26a:4:54, sources 80d12d6a and 80d12d6b. Their authored positions cluster near source X 406–409, Y -145, Z 51–53. These are feature coordinates, not player coordinates.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S025, S473, S474, S044.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 77e0c26a:4:53, 77e0c26a:4:54, 3d68033c:5:10.

Uncertainty: The visible terminal is strongly consistent with this cluster, but the two adjacent object origins cannot be distinguished visually.; S044's association with terminal dialogue is a candidate based on placement and naming.

## 07:27–07:36

The player stays immediately in front of the same console during Ghost deployment and scanning. S017 and S474 remain the principal mission-terminal candidates. The phase_4_mesa player objective and slot reference have unresolved placement map -1, despite their semantic association with this map 14 feature cluster.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S473, S474.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:11.

Uncertainty: No exact player position or complete runtime terminal binding is supplied.

## 07:36–07:49

The player turns away from the console, surveys the dunes from the exterior platform, circles the tower, then descends to the sandy field. The navigation overlay explicitly identifies Rubicon Wastes at 469. The route leaves the candidate S017/S474 terminal cluster toward the next objective; the direction cannot be converted into source-axis travel.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S017, S474.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: Map 14 is supported by the supplied region alias and contextual features, not a registered pose.; Controller 33ccb0f0:32:9 is a destination-objective candidate with placement map -1.

## 07:50–07:57

The Sparrow descends between rock shelves and enters the open field, passing a long yellow-windowed industrial building on the right before turning among rocks. This is departure from the tower area within the observed Rubicon Wastes route.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature can securely identify the building or individual turns.

## 07:57–08:05

The Sparrow threads through rock formations, passes enemies and equipment, then climbs a sandy entrance ramp into a circular industrial tunnel. Map 14 includes S173, sp_simple_tunnel_front._trigger_volume, key 77e0c26a:58:102, and S174, sp_simple_tunnel_rear._trigger_volume, key 77e0c26a:58:109, both source 80d12ced. They are contextual tunnel candidates rather than confirmed crossings.

Proposed region: Rubicon Wastes / approach to Iron Line; native map: None; confidence: low.

Source feature candidates: S173, S174.
Controller/resource references: none.

Uncertainty: The rendered authored volumes contain no environment triangles permitting a unique tunnel registration.; The native map transition could precede or follow the visible entrance.

## 08:05–08:13

The Sparrow follows the dark curved interior, crossing metal floor panels and passing crates, lamps and round wall machinery. The player dismounts near an inclined metal floor section at 493.

Proposed region: Interior route toward Iron Line; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The later Iron Line banner does not retrospectively determine the exact map assignment of every tunnel segment.

## 08:14–08:22

The player runs uphill through curved industrial corridors to a pair of upright equipment cases. Iron Line's location banner appears at 501–502, supporting association with map 9. S003 is that map's broad tv_bubble volume, key db9e22b4:58:92, source 80d0064e; its polygon is not a measured entry boundary for this footage.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S003.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: Map 9's phase_5 destination trigger references a bubble resource, not a demonstrated crossing of S003.; The route's earliest native map 9 occupancy is unknown.

## 08:23–08:26

The player leaves the equipment cases and approaches the circular blue-lit door, then passes beneath its opening assembly into the rocky interior. The Iron Line banner and gatehouse objective family support map 9, but no supplied object origin can uniquely identify this entrance door.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S003.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92, 3d68033c:5:13.

Uncertainty: S353, ambush_door, is an authored map 9 object, but the footage does not establish that it is this entrance assembly.; The door's opening trigger is unresolved.

## 08:26–08:29

Inside the rocky chamber, the player turns around a central rock toward lamps and the objective diamond. Candidate authored destination features are S026, phase_5_gatehouse_goto.pf_objective_goto._nav_point, key 33ccb0f0:44:95, and S020, phase_6_gatehouse.pf_trigger_wall._nav_point, key 33ccb0f0:44:69, both source 80d0bb84. S031 is the separate wall trigger volume, key 33ccb0f0:58:60, source 80d0bb85; entry into it is not established.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026, S020, S031.
Controller/resource references: 33ccb0f0:29:47, 33ccb0f0:32:13.

Uncertainty: The objective marker is not registered to either nearby authored navpoint.; No wall-trigger report, terminal use or subsequent encounter is visible.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rocky chamber beyond the circular industrial entrance",
    "Large dark central rock",
    "Raised segmented industrial structure overhead",
    "Small lamps along the right-hand rocky route",
    "Objective diamond toward the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The region is supported by the recent Iron Line banner and supplied map alias; the player pose is unregistered.",
    "The objective marker is not uniquely matched to S020, S026 or a later button placement.",
    "Entry into S031 and completion of OPEN THE GATE are not demonstrated."
  ]
}
```

