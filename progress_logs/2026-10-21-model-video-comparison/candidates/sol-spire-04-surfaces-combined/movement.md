# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:41

Advance along the cable-marked sandy approach toward the tower, then favor the gap between its dark base and the rock outcrop on the right. The tower and ramp configuration broadly agrees with the source-centered map-14 physical-surface views. S043 is a broad authored dialogue volume around this tower area; association does not establish entry at 390.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S043, S176.
Controller/resource references: 3d68033c:5:9, 77e0c26a:28:64.

Uncertainty: Region assignment is retrospective, supported by the later terminal match and Rubicon Wastes label.; No registered camera pose or measured volume crossing is available.

## 06:42–06:54

Move past square machinery beside the tower, look around the lower base, then face the recess between the sloping ramp and the layered rock wall. Fight shield-bearing enemies there. This remains within the visually identified tower complex; the broad tower1 occupancy volume is a candidate spatial association.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: The rendered surfaces do not register this recess to an exact source position.; The enemy roster cannot be assigned to tower1 solely from the controller name.

## 06:55–07:14

Turn onto and climb the sloping metal ramp toward the yellow-lit tower wall, repeatedly pausing below its opaque side panel to reload and fire uphill. The surface detail views show a ramped structure around the terminal cluster. S176 and the smaller, higher S178 describe distinct authored occupancy regions rather than two proven spawn moments.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65.

Uncertainty: No evidence establishes entry into the small S178 volume.; Source height ranges cannot be substituted for measured player elevation.

## 07:15–07:22

Reach the upper platform, turn outward toward the rock outcrop and desert to fight, then turn back toward the console recess. S025, the phase_3_mesa_goto navigation point, lies near the same authored terminal cluster as S017 and S474.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S025, S017, S474.
Controller/resource references: 33ccb0f0:29:45, 33ccb0f0:55:89.

Uncertainty: The phase-3 trigger references a bubble, not a demonstrated arrival radius around S025.; The exact point at which the earlier objective completed is unknown.

## 07:23–07:35

Stand immediately in front of the pale-backed console, deploy Ghost and remain facing it during the visible scan. The strongest authored association is S474, pf_placement_button._object, map 14, source 80d12d6b, controller 77e0c26a:4:54, template 80d13844, with device-group binding dg_m05_mesa_ghost. S017 is the phase-4 button navigation point; S044 is the nearby terminal-dialogue volume.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: S474, S017, S044.
Controller/resource references: 77e0c26a:4:54, 33ccb0f0:32:6, 33ccb0f0:61:91, 3d68033c:5:10.

Uncertainty: This identifies the console cluster, not the player's exact XYZ.; The phase-4 slot reference is not an independently decoded direct link to the placed console.; S044 containment and sensor-report timing are unmeasured.

## 07:36–07:49

Leave the console recess through the desert-facing side of the tower, look briefly back at its supports, then cross the platform edge and descend to the sandy canyon route. Navigation mode at 469 explicitly displays Rubicon Wastes. The source-centered surfaces support the broad platform-and-ramp arrangement but not the precise descent.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S474, S044, S043.
Controller/resource references: 3d68033c:5:11, 3d68033c:5:12.

Uncertainty: The appearance of Cross the Field cannot be assigned to a particular platform edge or volume exit.; The 469 location label is not evidence of a new map entry.

## 07:50–07:56

Mount the Sparrow and accelerate down the sandy field, passing scattered cover and combatants with the long yellow-lit installation on the right.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature is registered closely enough to identify the precise driving lane or the passing enemies' controllers.

## 07:57–08:03

Follow the canyon bends past boulders, steer toward the industrial opening beneath rock and climb the sandy entrance between crates. S173 and S174 are map-14 tunnel-related authored volumes, providing candidate associations for this general destination.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S173, S174.
Controller/resource references: 77e0c26a:28:62, 77e0c26a:28:63.

Uncertainty: The tunnel names and relative atlas placement do not prove that either volume was entered.; The route has no measured XYZ registration.

## 08:04–08:12

Ride through the dark rock-and-metal connecting passage, steer around rubble and equipment, then ascend an amber-edged metal ramp toward portable work lights and equipment cases.

Proposed region: Connecting passage toward Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No visible banner or registered boundary establishes which native bubble owns each section of the passage.

## 08:13–08:20

Dismount beside the ramp and continue uphill on foot through successive rounded tunnel sections, passing rectangular lights and loose floor cables.

Proposed region: Connecting passage toward Iron Line; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The timing of native Iron Line entry may precede its visible banner.

## 08:21–08:25

Reach the equipment-case landing, receive the Iron Line banner and turn toward the blue-lit circular structure. The supplied alias associates Iron Line with map 9. The authored gatehouse arrival trigger 33ccb0f0:29:46 references bubble controller 33ccb0f0:55:92; S026 is its navigation destination, not a measured player position.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92.

Uncertainty: Banner timing does not establish the exact bubble transition.; The circular structure is not securely matched to any supplied door origin.

## 08:26–08:29

Continue into the adjacent rocky passage beneath industrial ribs, keeping rubble to the left and wall lamps to the right while following the forward-right waypoint. The gatehouse objective remains active; the deeper authored gatehouse interaction points are not reached visibly.

Proposed region: Iron Line; native map: 9; confidence: high.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:32:13.

Uncertainty: Association with the phase-6 objective is functional and provisional, not a registration to its wall-trigger volume.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rock-lined industrial passage beneath curved metal supports",
    "Rubble and large dark rocks on the left",
    "Paired vertical lamps on the right wall",
    "Forward-right objective waypoint"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map association follows the visible Iron Line banner and supplied region alias, not a registered camera pose.",
    "The exact passage segment and relationship to S045 or the deeper gatehouse wall volume remain unresolved.",
    "Open the Gate remains active; no gate interaction or completion is visible by the last sample."
  ]
}
```

