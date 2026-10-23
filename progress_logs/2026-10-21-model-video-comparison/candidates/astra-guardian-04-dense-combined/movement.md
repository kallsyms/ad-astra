# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Approach through the damaged green-panel doorway, followed by ascending interior stair flights. G069 is a candidate wall-entry transition feature, not a measured crossing: cosmo_m0_phase00_highway.tv_in_wall, source 80cb9125, key 992bb471:58:70, map 14. No controller association is supplied for that volume.

Proposed region: Wall entrance and interior stairwell; native map: None; confidence: low.

Source feature candidates: G069.
Controller/resource references: none.

Uncertainty: The visible route connects the exterior approach to the Breach, but the native map transition cannot be registered.; The supplied map-14 context is not proof that the entire stairwell remains in map 14.

## 06:39–06:46

Follow the orange-window catwalk into darkness, cross beneath steel bracing and ascend the next stairs. Candidate early-Breach features are G089 tv_fallen_above and G090 tv_flashlight, both source 80cb915b with unresolved placement map -1, keys 3c2f5ed5:58:75 and 3c2f5ed5:58:76. G089 links to player_trigger 3c2f5ed5:29:47; G090 has no supplied controller link.

Proposed region: The Breach — entrance catwalk; native map: 3; confidence: medium.

Source feature candidates: G089, G090.
Controller/resource references: 3c2f5ed5:29:47.

Uncertainty: Map 3 is a contextual association supported by the banner and ensuing authored weapon sequence, not a measured loading boundary.; The two volumes retain map -1 despite their candidate relationship to this map-3 route.; Neither exact volume entry nor flashlight activation time is established.

## 06:47–06:52

Look upward into the cross-braced opening, turn toward the side staircase and pass the orange-lit red barrel onto the broad platform. G019 tv_nux_first_fallen_wall_climb is a tentative association for the upper-opening sighting: map 3, source 80cb8215, key fc0e45a3:58:176, player_trigger fc0e45a3:29:122.

Proposed region: The Breach — upper opening and chamber entrance; native map: 3; confidence: low.

Source feature candidates: G019.
Controller/resource references: fc0e45a3:29:122.

Uncertainty: The small figure is insufficient to identify a specific authored actor or prove wall climbing.; No camera registration establishes overlap with G019.

## 06:53–07:12

Remain around the railed platform and scan upward through the red-pipe chamber while Ghost moves away. Candidate map-3 setup volumes are G016 and G017, source 80cb8215, keys fc0e45a3:58:173 and :174, linked to player_trigger indices 120 and 121. G064, source 80cb9125, key 992bb471:58:59, belongs to the separate investigate-wall objective phase. Nearby candidate G068, key 992bb471:58:67, retains placement map -1 and a distinct power-performance trigger.

Proposed region: The Breach — dark pipe chamber platform; native map: 3; confidence: medium.

Source feature candidates: G016, G017, G064, G068.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:40:125, 992bb471:29:34, 992bb471:29:37, 992bb471:6:10.

Uncertainty: The start and continue volumes overlap in authored space, so the imagery cannot separate their crossings.; The phase-811c9dc5 Ghost performance and phase-36d0e115 objective/power controllers must not be collapsed into one proven trigger chain.; Small platform movement cannot be reconstructed metrically.

## 07:13–07:23

After the chamber brightens, scan the opposite walkways, then turn right and follow Ghost through the low shutter toward the rifle crate. G020 tv_nux_ghost_light_up_fly_to_gun, source 80cb8215, key fc0e45a3:58:177, is explicitly referenced by occupancy_monitor fc0e45a3:28:123. The rifle destination is supported by G056, source 80cb9124, key 992bb471:44:78, and G111, source 80cb828b, object key 992bb471:4:6.

Proposed region: The Breach — illuminated chamber to rifle alcove; native map: 3; confidence: medium.

Source feature candidates: G020, G056, G111.
Controller/resource references: fc0e45a3:28:123, fc0e45a3:40:125, 992bb471:4:6.

Uncertainty: The occupancy monitor is a supported static association, but its required occupants and report time are not supplied.; The weapon origin is an authored landmark, not the player's position.; No shutter-opening transition is visible.

## 07:23–07:27

Close to the rifle against the pale crate, acquire it and continue into the adjoining passage. G070 is the map-3 get-weapon trigger volume, source 80cb9125, key 992bb471:58:74, linked to player_trigger 992bb471:29:35. G111 is the corresponding weapon object in phase 36d0e115.

Proposed region: The Breach — rifle crate and adjoining passage; native map: 3; confidence: medium.

Source feature candidates: G070, G111.
Controller/resource references: 992bb471:29:35, 992bb471:4:6, 992bb471:32:11.

Uncertainty: G070 is substantially larger than a hand-reach pickup region; its existence does not prove that volume entry directly grants the rifle.

## 07:28–07:45

Advance down the service passage, turn through the damaged partition and fight along the cable-hung hall. G000, G002 and G003 are candidate staged encounter volumes in map 3: source 80cb8215, keys fc0e45a3:58:157, :159 and :160, linked respectively to player_trigger indices 108, 109 and 110. Their authored progression is compatible with successive corridor stages, but no individual crossing can be assigned to a frame.

Proposed region: The Breach — first armed corridors; native map: 3; confidence: low.

Source feature candidates: G000, G002, G003.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109, fc0e45a3:29:110.

Uncertainty: Candidate ordering uses visible route continuity and authored feature arrangement, not a recovered trajectory.; The supplied definitions do not connect these triggers to specific observed Dregs or Vandals.

## 07:45–07:53

Turn right, pass the yellow tank bank and enter the broader braced platform; turn toward the close hostile and strike it. Candidate melee regions G004 and G085 overlap closely. G004 is source 80cb8215, key fc0e45a3:58:161; G085 is source 80cb915b, key 3c2f5ed5:58:61. Their linked player triggers are distinct controllers.

Proposed region: The Breach — yellow tanks and melee corner; native map: 3; confidence: medium.

Source feature candidates: G004, G085.
Controller/resource references: fc0e45a3:29:111, 3c2f5ed5:29:58.

Uncertainty: The observed melee encounter supports a thematic association, not selection of the base or nux controller.; The enemy may have approached before the player turned.

## 07:53–08:11

Cross the platform, enter the equipment room and fight between the doorway, low cases and yellow cargo stacks. Candidate arena volumes G005 and G083 have heavily overlapping map-3 footprints: G005 source 80cb8215, key fc0e45a3:58:162; G083 source 80cb915b, key 3c2f5ed5:58:59. They link to separate base and nux player triggers.

Proposed region: The Breach — cargo combat room; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: Neither overlapping trigger can be selected from geometry alone.; The rendered geometry has no environment triangles that independently match the cargo layout.

## 08:12–08:21

Leave the cargo room and run across the long railed bridge beneath red overhead structures. Candidate G092 tv_halfway, source 80cb915b, key 3c2f5ed5:58:78, lies beside the authored approach to G006 tv_bridge, source 80cb8215, key fc0e45a3:58:163. G006 links to player_trigger fc0e45a3:29:113; G092 has no supplied controller link.

Proposed region: The Breach — long bridge toward loot cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: The bridge appearance and authored arrangement support a route association, not exact boundary timing.; The encouragement subtitle cannot be assigned to G092 solely from its name.

## 08:22–08:29

Stop at the green-lit cache on the landing beside skull decorations, open it, then turn toward the descending grated path while loading the new shotgun. Candidate cache landmarks are G093 tv_lootcache, source 80cb915b, key 3c2f5ed5:58:79, and G119 o_chest_primary_weapon, source 80cb82a7, object key fc0e45a3:4:7. The G119 origin lies inside G093's authored bounds.

Proposed region: The Breach — loot-cache landing; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: G093 has no supplied controller association.; The native primary-weapon chest name does not determine its retail reward; the visible reward is Preacher Mk. 20.; The player is not registered to the chest origin.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach \u2014 loot-cache landing, facing the descending grated route",
  "map_bubble": 3,
  "visible_landmarks": [
    "Open cache close on the right",
    "Descending grated walkway ahead",
    "Tall support and bright lamp to the left",
    "Orange-lit machinery beyond the landing"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map association is contextual, not camera-registered.",
    "G093 and G119 are supported candidate landmarks, not measured player coordinates.",
    "The shotgun is still being loaded; the next route segment is outside coverage."
  ]
}
```

