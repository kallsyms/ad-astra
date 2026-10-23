# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:43

Approach the tower uphill along the ground cable, then move around the right side of its dark base toward industrial equipment. The visible tower, later console interaction, and continuous route support a Rubicon Wastes tower-area association. Candidate authored context is S043, tv_seq_d_o1_s06, key 3d68033c:58:46, source 80d0bbad, map 14; this is an area association, not a measured crossing.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S043, S025.
Controller/resource references: 3d68033c:5:9.

Uncertainty: The regional identity is inferred retrospectively from the continuous route and the 469 overlay.; No player-to-volume registration is supplied.

## 06:44–06:54

Circle the platform base toward the rocky flank and fight beside the ramp. S176, sp_simple_tower1._trigger_volume, key 77e0c26a:58:120, source 80d12ced, is a candidate tower encounter volume on map 14. Its occupancy monitor is family 28, index 64, key 77e0c26a, config 80d12d04, in state fada0975/index 0 and phase 811c9dc5.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: The encounter name and region are compatible, but membership in the authored volume is unmeasured.

## 06:55–07:20

Ascend the metal ramp, fight uphill beneath illuminated tower panels, and move onto the upper platform before turning toward its outer edge. This remains the tower complex associated with the nearby S025 mission destination. The camera's elevation change cannot be converted into authored Z.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025.
Controller/resource references: none.

Uncertainty: No evidence establishes entry into the elevated, small tower2 volume S178.; Apparent upper-platform movement does not identify a particular squad controller.

## 07:21–07:35

Enter the tower alcove and stop facing the console. The strongest authored match is the map-14 cluster comprising S017, phase_4_mesa button nav point, key 33ccb0f0:44:61/source 80d0bb84; S025, phase_3 destination, key 33ccb0f0:44:88/source 80d0bb84; and S474, pf_placement_button object, key 77e0c26a:4:54/source 80d12d6b. Their authored positions cluster around X 406–409, Y -145, Z 51–53. These are feature coordinates, not the player's coordinates. S474 binds device group dg_m05_mesa_ghost. S473 is a nearby alternative console placement, key 77e0c26a:4:53/source 80d12d6a. S044, key 3d68033c:58:47/source 80d0bbad, encloses this cluster numerically.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S017, S025, S044, S473, S474.
Controller/resource references: 77e0c26a:4:54, 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10.

Uncertainty: The console/device-group match is strong, but the exact rendered object instance is not registered.; S473 and S474 are nearby placements; proximity alone does not merge their roles.; The mission objective and slot-reference controllers retain map -1; their relevant placement scope is map 14, state fada0975/index 0, phase a3ff7388.

## 07:36–07:49

Leave the console alcove, turn around the tower supports, move across the exterior platform, then descend to the sandy route. Navigation mode explicitly identifies Rubicon Wastes at 469. This is departure from the console cluster, not evidence of a region transition at the overlay.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S017, S474.
Controller/resource references: none.

Uncertainty: The precise descent trajectory and landing position are not measured.

## 07:50–08:02

Mount the Sparrow and descend between rocks into the open field. Pass the industrial structures on the right, follow the winding sandy track around boulders, and approach a fortified tunnel entrance.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map 14 is inferred from continuity after the explicit Rubicon Wastes overlay.; The available geometry does not register this route to specific garage, dropship, or tunnel volumes.

## 08:03–08:12

Ride into the enclosed passage through a sand-covered threshold, pass equipment and another player, and follow circular metal ribs, ramps, and cabinet-lined bends deeper inside.

Proposed region: Passage between Rubicon Wastes and Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visual route is clear, but the native bubble transition cannot be placed within it.; This descriptive passage label is not an authored region alias.

## 08:13–08:20

Dismount beside the ramp and continue on foot uphill through the industrial corridor, following successive circular openings and illuminated metal walkways.

Proposed region: Passage approaching Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No HUD location banner or registered pose fixes the bubble at these samples.

## 08:21–08:25

Pass between cabinets into the Iron Line entry space and approach a blue-lit circular feature. The location banner supports the supplied Iron Line/map-9 alias. The phase_5 gatehouse arrival controller is a relevant regional candidate: player_trigger 33ccb0f0:29:46, source config 80d00641, referencing bubble_reference 33ccb0f0:55:92, config 80d00643; both use map 9, state 3a1e396e/index 0, phase d44b7882.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: The banner establishes the presented region, not exact boundary-crossing or trigger-report timing.; The circular feature is not securely matched to a supplied door object.

## 08:26–08:29

Turn from the circular feature toward the sandy cavern route and continue between exposed rock and dark structural supports, with lamps and a waypoint ahead. S026, the map-9 phase_5 gatehouse destination, key 33ccb0f0:44:95/source 80d0bb84, is a candidate destination context rather than a demonstrated current position.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: The visible waypoint has no exposed source identifier.; No arrival at S026 or crossing of the later wall trigger S031 is established.; The objective controller retains map -1; its map-9 placement scope is state 3a1e396e/index 0, phase d44b7882.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Sandy cavern route",
    "Exposed rock walls and pale rock faces",
    "Dark overhead and side structural supports",
    "Small standing lamps",
    "Scattered industrial equipment",
    "Objective waypoint ahead and to the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map association follows the Iron Line banner and supplied alias, not a registered coordinate.",
    "Open the Gate remains active.",
    "No gate interaction, gate completion, or arrival at an authored wall/nav point is demonstrated.",
    "The requested 510-second endpoint has no supplied frame."
  ]
}
```

