# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:47

Approach the observation tower on the sandy cable route, then skirt the right side of its raised base. The tower and subsequent terminal provide a regional match to the mesa objective cluster on map 14. S025 is the phase_3_mesa_goto objective activity point, key 33ccb0f0:44:88, source 80d0bb84. S043 is the broad tower-guidance volume, key 3d68033c:58:46, source 80d0bbad. These are candidate spatial context, not measured crossings.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025, S043, S176.
Controller/resource references: 33ccb0f0:29:45, 33ccb0f0:55:89, 77e0c26a:28:64.

Uncertainty: Region identification is supported retrospectively by the continuous route to the Rubicon Wastes overlay at 469.; 33ccb0f0:29:45 is a player_trigger referencing bubble_reference 33ccb0f0:55:89, map 14, scope state fada0975, phase c72442ed, config 80d00697; its activation could precede this interval.; No camera registration establishes occupancy of S043 or S176.

## 06:48–07:19

Fight beside the rock wall, turn onto the metal ramp, and climb to the tower's upper platform before sweeping its outer corner. The authored tower encounter cluster contains S176, sp_simple_tower1._trigger_volume, key 77e0c26a:58:120, and S178, sp_simple_tower2._trigger_volume, key 77e0c26a:58:130; both originate in 80d12ced. Their monitor and squad families are plausible encounter context.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65, 77e0c26a:1:45, 77e0c26a:1:46, 77e0c26a:1:48, 77e0c26a:1:49.

Uncertainty: All listed tower controllers have map 14, scope state fada0975, and phase 811c9dc5; actor-to-squad membership is unverified.; S178 is a small elevated volume at authored Z approximately 71–73, whereas the terminal cluster is near Z 51–53; reaching the visible platform does not prove entry into S178.; The rendered volumes do not supply the ramp surface or active collision.

## 07:20–07:35

Enter the tower recess and stop directly in front of the cream console for Ghost deployment. The strongest authored match is S474, pf_placement_button._object, object controller 77e0c26a:4:54, source/config 80d12d6b, with device binding dg_m05_mesa_ghost. Its origin [406.3253, -144.8352, 52.5015] lies beside S017, phase_4_mesa objective point 33ccb0f0:44:61, source 80d0bb84, and inside the bounds of S044, terminal-dialogue volume 3d68033c:58:47, source 80d0bbad.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S017, S025, S044, S474.
Controller/resource references: 77e0c26a:4:54, 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10.

Uncertainty: The quoted XYZ is an authored object origin, not the player's position.; The object placement has map 14, scope state fada0975, phase 811c9dc5. The phase_4 player_objective and slot_reference retain placement map -1, phase a3ff7388, with a map-14 scope instance in object 80d00692.; Nearby S473, source 80d12d6a, is another terminal-like placement using the same template; proximity alone cannot distinguish it, while S474's Ghost device binding favors S474.; High confidence concerns the functional terminal-cluster association, not a registered pose or proven slot-to-object resolution.

## 07:36–07:48

Turn away from the terminal, move around the exterior tower supports, look over the lower sandy route, and descend from the platform. This is departure from the same mesa terminal cluster.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S474.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: 33ccb0f0:32:9 is the phase_5_gatehouse_goto player_objective, placed tag 80d0bb0d, config 80d0bb66, phase d44b7882, placement map -1. It is a candidate for the displayed crossing stage, not a location sensor.; Leaving the visible platform cannot be assigned an exact authored-volume exit time.

## 07:49–07:59

Summon the Sparrow on the sandy floor, accelerate beneath the rock overhang, pass the illuminated installation on the right, and arc across the open field toward the tunnel route. The navigation overlay explicitly names Rubicon Wastes.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region alias maps Rubicon Wastes to bubble 14; exact native occupancy is not independently measured.; No individual field spawn, dropship, garage, or Taken placement can be assigned to a passing actor from this route alone.

## 08:00–08:05

Curve toward the emblem-marked entrance, thread between exterior crates, and ride into the dark circular-ribbed tunnel. This remains the outward route from Rubicon Wastes toward Iron Line.

Proposed region: Rubicon Wastes / Iron Line approach; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The entrance cannot be registered to a particular supplied object origin.; A visual outdoor-to-indoor transition is not sufficient to locate the native bubble boundary.

## 08:06–08:13

Ride through curved metal-and-rock passages, climb short ramps, pass another player, then stop and dismount at a crate-lined landing.

Proposed region: Passage toward Iron Line; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The geometry atlas does not resolve a registered route through these tunnel bends.

## 08:13–08:22

Continue on foot up sloping metal floors and around circular structural ribs until the Iron Line title appears near a brighter crate-lined landing. Map 9 is supported at the named destination, but the preceding tunnel's map membership remains uncertain.

Proposed region: Iron Line approach, then Iron Line; native map: None; confidence: medium.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: S026 is a destination activity point, key 33ccb0f0:44:95, source 80d0bb84, map 9; it is not the player's landing position.; The phase_5 player_trigger 33ccb0f0:29:46, config 80d00641, references gatehouse bubble_reference 33ccb0f0:55:92, config 80d00643. Both have map 9, scope state 3a1e396e, phase d44b7882.; The HUD banner cannot timestamp the trigger's sensor report.

## 08:23–08:29

Approach the blue-lit circular opening, pass into the rocky industrial passage, and continue toward the diamond ahead on the right. The named region supports map 9. The authored gatehouse destination cluster includes S026 and the closely grouped phase_6 points S020 and S022; these provide mission context rather than a precise match to the opening.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026, S020, S022.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: S020 and S022 are activity points 33ccb0f0:44:69 and 33ccb0f0:44:78, source 80d0bb84, map 9; proximity in authored coordinates does not prove arrival at them.; The blue-lit entrance is not securely identified as S353 ambush_door or the later gate-button location.; S045, associated with the displayed entry dialogue, retains unresolved map -1 and is not used as a registered physical landmark.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rock-walled passage beyond the blue-lit circular opening",
    "Large industrial structure overhead",
    "Rubble and equipment along the left",
    "Warm wall lights farther ahead",
    "Objective diamond ahead and to the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map association follows the visible Iron Line title and supplied region alias, not a registered pose.",
    "The player has not visibly used the gate terminal or reached a conclusively identified gatehouse button.",
    "No sample at 510 is available."
  ]
}
```

