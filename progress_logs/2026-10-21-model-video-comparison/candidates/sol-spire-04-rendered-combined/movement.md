# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:43

Uphill approach along a black ground cable toward the observation tower, then along its lower right wall. Rubicon Wastes/map 14 is a retrospective regional association supported by the later location overlay and mesa terminal correspondence. S043 is a broad authored dialogue-volume candidate around the tower area, not a measured path.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S043.
Controller/resource references: 3d68033c:5:9.

Uncertainty: No registered camera pose establishes entry into S043.; The displayed tower subtitle can predate this interval's first sample.

## 06:44–06:55

Movement and turns around the tower's lower ramp, equipment blocks and adjacent rock recess. S176 supplies a broad tower occupancy volume associated with monitor 77e0c26a:28:64; it is a candidate regional encounter association rather than proof that these particular enemies were activated by the player's movement.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: The geometry provides authored volume bounds, not visible ramp or floor triangles.; No frame registers an occupancy report or exact boundary crossing.

## 06:56–07:20

The player advances up the sloping metal ramp, repeatedly uses its lip as cover, reaches the upper platform and turns toward enemies outside the structure. The broad S176 tower volume remains a plausible association. The separately authored tower2 volume S178 cannot be assigned to this ascent from imagery alone.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:28:64.

Uncertainty: S178 occupies source Z approximately 71–73, whereas the terminal activity-point cluster is around Z 51; reaching the visible platform does not establish entry into that elevated volume.; Camera pitch and ramp occlusion prevent an exact route reconstruction.

## 07:21–07:35

The player enters the terminal alcove, approaches the console and stays facing it during Ghost deployment. The strongest authored landmark candidates are S017, the phase_4_mesa button navpoint, and S474, pf_placement_button._object, whose controller explicitly binds dg_m05_mesa_ghost. Nearby S473 is a distinct button placement and remains an alternative physical association. S044 is a small dialogue-volume candidate surrounding the terminal cluster.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S025, S044, S473, S474.
Controller/resource references: 33ccb0f0:32:6, 33ccb0f0:61:91, 77e0c26a:4:54, 3d68033c:5:10, 3d68033c:5:11.

Uncertainty: These are correlated authored candidates, not independently registered object-to-pixel matches.; S017 and S025 are activity points; their coordinates are not player coordinates.; The mission slot-reference definition does not expose a verified binding to the visible console in the inspected records.

## 07:36–07:44

The player leaves the console, turns through the tower supports and emerges onto an exterior metal platform overlooking dunes, rock shelves and a large opposing wall. The terminal cluster provides the departure anchor, without establishing an exact source-coordinate bearing.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S017, S474.
Controller/resource references: 33ccb0f0:32:9, 3d68033c:5:12.

Uncertainty: The Cross the Field objective's gatehouse destination is authored in map 9, but this does not place the player there yet.

## 07:45–07:50

The player descends from the tower platform to a red sandy slope and opens navigation. Rubicon Wastes is explicitly displayed at 469 before the Sparrow mounting transition.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The map number follows the supplied region alias; the overlay supplies no exact position.

## 07:51–07:57

The Sparrow descends between rock outcrops, emerges onto the field and travels beside the long industrial structures on the right.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: The objective-controller association describes the travel phase, not a verified movement sensor.; No individual shared-world squad or activity-point placement can be registered to the passing figures.

## 07:58–08:03

The rider follows bends between boulders, crates and armored figures toward a sand-filled entrance under the industrial structure.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied landmark match fixes the entrance to a specific origin or volume.

## 08:04–08:12

The Sparrow crosses from exterior sand into a dark, circular-ribbed tunnel, negotiates metal ramps and equipment, and stops near a circular bulkhead. This is the approach between the last explicit Rubicon Wastes location and the later Iron Line banner.

Proposed region: unknown; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: The precise transition from map 14 to map 9 is unresolved.; Assigning the whole tunnel to either bubble from the later banner would overstate the evidence.

## 08:13–08:20

After dismounting, the player runs uphill through the ribbed tunnel, passing vertical work lights, crates and floor debris toward the next circular opening.

Proposed region: unknown; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: No independently registered feature locates the player in source coordinates during this approach.

## 08:21–08:25

The player reaches the Iron Line entrance area and approaches the circular blue-lit barrier. Map 9 is supported by the visible region banner and supplied alias. S045 is only a possible approach-dialogue volume: its native map remains -1 and must not be silently resolved to map 9.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S045.
Controller/resource references: 3d68033c:5:13, 33ccb0f0:32:13.

Uncertainty: The visible circular barrier is not securely identified with any supplied door origin.; S045's relationship to this passage is suggested by matching dialogue names and content, not measured occupancy.

## 08:26–08:29

The player passes into the rocky Iron Line chamber beneath large curved industrial structures. The map-9 gatehouse cluster contains destination navpoints S026/S020 and trigger volume S031, making it relevant to the next objective. The player is not proven to have reached those points or entered S031 before coverage ends.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S026, S020, S031.
Controller/resource references: 33ccb0f0:32:9, 33ccb0f0:32:13, 33ccb0f0:29:47.

Uncertainty: The objective marker's screen position does not yield a source-coordinate position.; The later gatehouse wall, console and ambush sequence are not observed in this interval.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Rocky industrial chamber beyond the circular blue-lit passage",
    "Large curved metal structures overhead",
    "Illuminated rock faces and upright work lights",
    "Scattered equipment beside a sandy route",
    "Objective diamond ahead and to the right",
    "Open the Gate objective still displayed"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The map association follows the visible Iron Line banner and supplied alias, not a registered camera pose.",
    "Arrival at the authored gatehouse destination or entry into S031 is not established.",
    "No frame at 510 is provided."
  ]
}
```

