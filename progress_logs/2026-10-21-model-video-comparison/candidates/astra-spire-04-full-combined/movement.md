# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:47

Follows the cable uphill toward the tower, advances along its dark base past the circular-housing equipment block, briefly looks along the ramp, then turns toward the pale tree. Broad tower-area associations are plausible.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S179.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:66.

Uncertainty: Region assignment is supported by continuous scenery and the later Rubicon Wastes navigation overlay, not solely by previous-context.json.; S176 and S179 are map-14 volumes 77e0c26a:58:120 and 77e0c26a:58:136, source 80d12ced. Their family-28 occupancy monitors have configs 80d12d04 and 80d12d06, phase 811c9dc5, scope fada0975/map 14/index 0.; These are candidate area associations, not measured volume occupancy or proven squad activation.

## 06:48–06:55

Faces the shallow recess beside the pale tree and layered cliff while fighting shield-bearing enemies, then turns back toward the tower ramp during reload.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The particular recess and enemies are not registered to a supplied feature or squad.

## 06:56–07:20

Climbs the broad metal ramp alongside the tower, fights toward the illuminated wall panels from below the ramp edge, reaches the upper platform, then engages an enemy toward the outer rock ledge.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65.

Uncertainty: The visible ascent does not establish entry into S178.; S178 is the small elevated tower2 volume, map 14, resource 77e0c26a:58:130, source 80d12ced, authored Z approximately 71.12–73.12. Monitor 77e0c26a:28:65 uses config 80d12d05, phase 811c9dc5, scope fada0975/map 14/index 0.; The terminal activity point lies much lower in authored Z; climbing a ramp is insufficient to identify the tower2 sensor.

## 07:21–07:35

Moves around the tower to the recessed terminal, stops immediately before its sloped controls, deploys Ghost, and remains facing it throughout the visible scan.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S025, S044, S473, S474.
Controller/resource references: 77e0c26a:4:54, 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10.

Uncertainty: S017 and S025 are nearby map-14 activity points 33ccb0f0:44:61 and 33ccb0f0:44:88 from source 80d0bb84; their proximity supports a shared tower destination, not a measured camera pose.; S474 is object origin 77e0c26a:4:54, source/config 80d12d6b, placed tag 80d12c67, phase 811c9dc5, scope fada0975/map 14/index 0. Its device-group binding is dg_m05_mesa_ghost, making it a stronger candidate than adjacent S473, source 80d12d6a.; Objective 33ccb0f0:32:6 and slot reference 33ccb0f0:61:91 use configs 80d0bb7a and 80d0bb7d, phase a3ff7388. Their placement map is -1; a map-14 scoped instance exists under object 80d00692, but runtime selection is unobserved.; S044 is source 80d0bbad/resource 3d68033c:58:47. Sequence 3d68033c:5:10 has placement map -1 and a candidate reference to that volume; proximity does not prove its execution.

## 07:36–07:50

Turns away from the terminal, surveys the platform and dunes, walks to the edge, drops onto the sand, descends, opens navigation mode, and mounts a Sparrow.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The departure path is visually continuous, but no authored perimeter crossing is registered.

## 07:51–08:04

Rides downhill through the rocky field, passes illuminated industrial structures, bends around outcrops, and ascends a sandy approach into a circular tunnel entrance.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 14 is a regional association; the exact native transition may occur before the later Iron Line banner.; The names tunnel_front and tunnel_rear alone are insufficient to assign the visible tunnel to S173 or S174.

## 08:05–08:13

Rides through curved rock-and-metal tunnel sections, passes a labeled player, slows among crates near a circular panel, and dismounts beside a ramp.

Proposed region: Tunnel between Rubicon Wastes and Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Continuous imagery establishes the route, but the native map boundary inside this connector is unresolved.

## 08:14–08:21

Runs up the industrial tunnel ramps, turning between circular ribs and passing rectangular lamps, debris, and equipment. The Iron Line banner begins at the end of this segment.

Proposed region: Approach to Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The banner is a presentation landmark, not an exact native boundary measurement.

## 08:22–08:29

Passes the crates under the Iron Line and respawn-restriction overlays, approaches the blue-segmented circular entrance, and continues into the rocky passage toward a rightward objective marker.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026, S031.
Controller/resource references: 33ccb0f0:32:9, 33ccb0f0:32:13, 33ccb0f0:29:47.

Uncertainty: Map 9 follows the supplied Iron Line alias and visible region banner. S026 and S031 identify candidate destination/encounter context, not confirmed occupancy.; S026 is map-9 activity point 33ccb0f0:44:95, source 80d0bb84.; S031 is map-9 volume 33ccb0f0:58:60, source 80d0bb85. Its player trigger 33ccb0f0:29:47 uses config 80d0062f, placed tag 80d005f3, phase 59f177c7, scope 3a1e396e/map 9/index 0.; Objectives 33ccb0f0:32:9 and 33ccb0f0:32:13 retain placement map -1, configs 80d0bb66 and 80d0bb6f, phases d44b7882 and 59f177c7; map-9 scoped instances exist under object 80d005f0.; The circular entrance cannot be equated with S353/ambush_door or the objective's gate from imagery alone.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rocky passage beyond the blue-segmented circular entrance",
    "Dark overhead structural ribs",
    "Scattered ground debris and low warm lamps",
    "Objective diamond ahead and to the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is supported by the Iron Line banner and supplied region alias, not coordinate registration.",
    "Exact position relative to S031, the gatehouse terminal, and authored door origins is unknown.",
    "Open the Gate remains active; no completion is shown.",
    "Frame 510 and subsequent events are unavailable."
  ]
}
```

