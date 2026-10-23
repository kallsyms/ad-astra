# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:32

Approach along a narrow ledge to a rusted door, climb over the fallen green panel, and enter the enclosed stairs.

Proposed region: Wall entrance; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible exterior-to-interior threshold is not registered to an atlas boundary.

## 06:32–06:40

Ascend successive enclosed stair flights and emerge onto the warm-lit catwalk with slanted windows. G104 is an interior-entry candidate, supported by its Breach-scoped player-trigger instance rather than a measured crossing.

Proposed region: Wall interior approaching The Breach; native map: 3; confidence: medium.

Source feature candidates: G104.
Controller/resource references: 3c2f5ed5:29:46.

Uncertainty: Map 3 is contextual, supported by the continuous route and subsequent location title.; G104 itself retains unresolved feature map -1.; Its trigger could have reported before this segment.

## 06:40–06:46

Proceed straight along the catwalk from the windows into darkness, beneath cross-braces, toward the broad stairs. The beam onset and overhead warning suggest the vicinity of G090 and G089; the weapon marker is consistent with the G056 objective target farther along the route.

Proposed region: The Breach entrance catwalk; native map: 3; confidence: medium.

Source feature candidates: G090, G089, G076, G056.
Controller/resource references: 3c2f5ed5:29:47, 992bb471:32:11.

Uncertainty: G090, G089, and G076 remain feature map -1.; The projected marker cannot be registered to G056 from these views alone.; The atlas does not supply the catwalk surface.

## 06:46–06:52

Climb to the X-braced opening, look through it, then turn toward another short stair and pass the orange-lit doorway into the large dark chamber. G019 is a candidate for the earlier wall-opening encounter, followed by the G016/G017 lighting-start area.

Proposed region: The Breach, stairs into the large chamber; native map: 3; confidence: medium.

Source feature candidates: G019, G016, G017.
Controller/resource references: fc0e45a3:29:122, fc0e45a3:29:120, fc0e45a3:29:121.

Uncertainty: The association follows visible scene order and authored feature roles, not a registered camera pose.; The possible figure at 407 does not prove execution of the wall-climb controller.; G016 and G017 overlap spatially, preventing an assumed clean start-then-continue crossing.

## 06:53–07:12

Remain around the railed chamber platform while looking upward and across diagonal red pipes, trusses, and dark opposing platforms. The camera follows the floating light, then scans railings and the surrounding void.

Proposed region: The Breach lighting chamber; native map: 3; confidence: medium.

Source feature candidates: G016, G017, G112, G113, G116.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:24:101, fc0e45a3:40:125.

Uncertainty: Local translation is difficult to separate from camera rotation.; The named control, lights, and gate origins are candidates, not visually identified meshes.; G113's origin lies well below nearby activity points and must not be interpreted as a floor or switch position.

## 07:13–07:26

Survey the illuminated chamber, then follow the blue object toward the low shutter opening and pale chest holding the rifle. G020's fly-to-gun volume and the closely situated G056/G111 weapon target and origin form a plausible authored progression.

Proposed region: The Breach lighting chamber to rifle nook; native map: 3; confidence: medium.

Source feature candidates: G020, G088, G056, G070, G111.
Controller/resource references: fc0e45a3:28:123, 992bb471:32:11, 992bb471:29:35, 992bb471:4:6.

Uncertainty: G020 is linked by the controller definition to an occupancy monitor, although its map record lists no controllers.; G088 has no listed controller; its name does not establish an invasion trigger.; The light's flight may follow a timed performance or an earlier prerequisite rather than immediate occupancy.

## 07:26–07:45

Leave the rifle nook through an orange-lit corridor, round the broken pale partition, and enter the cable-filled combat passage. G000 and G002 are nearby authored spawn-trigger candidates; G003 is a farther candidate along the first combat progression.

Proposed region: The Breach first armed corridors; native map: 3; confidence: medium.

Source feature candidates: G000, G002, G003.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109, fc0e45a3:29:110.

Uncertainty: The source volumes form successive spatial bands, but no observed doorway is uniquely registered to a band.; Which candidate controls the enemies visible at 457–462 is unresolved.; A trigger with spawn in its name does not establish spawning when a target first enters view.

## 07:45–07:53

Turn around a support, pass yellow cylinders, and enter a broad walkway. A rightward turn encounters the close hostile beside the painted wall. The overlapping G004/G085 melee volumes are plausible authored counterparts.

Proposed region: The Breach tank passage and melee corner; native map: 3; confidence: medium.

Source feature candidates: G004, G085.
Controller/resource references: fc0e45a3:29:111, 3c2f5ed5:29:58.

Uncertainty: The ordinary and nux melee volumes substantially overlap.; Neither active instance nor precise entry time can be selected from the imagery.

## 07:53–08:12

Cross the walkway, turn through a wide opening, and enter the cargo room with yellow stacks and low equipment. Fight from the entrance and nearby cover, then advance toward the far side. G005/G083 are plausible arena-entry counterparts.

Proposed region: The Breach cargo combat room; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: The ordinary and nux arena volumes overlap and cannot be distinguished by the observed entrance.; Enemy labels do not identify package squad membership.

## 08:12–08:22

Pass the room's machines and bodies, enter a long railed bridge beneath torn red fabric, and reach the chest platform. The atlas places G092 halfway and G006 bridge candidates on the approach toward the G093/G119 cache cluster.

Proposed region: The Breach bridge toward the loot cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006, G093, G119.
Controller/resource references: fc0e45a3:29:113, fc0e45a3:4:7.

Uncertainty: The relative source-coordinate arrangement supports this route hypothesis but is not a reconstructed walkable path.; G092 and G093 have no listed controllers.; The encouragement subtitle may precede reaching G006 rather than result from it.

## 08:22–08:29

Stop immediately in front of the green-lit chest beside the skull poles and railing, open it, equip the shotgun, and begin moving toward the adjacent descending stairs. G119 lies inside the authored G093 cache volume and is the strongest local feature association.

Proposed region: The Breach loot-cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: The visible chest is strongly consistent with this feature pair, but no camera registration proves identity.; The authored name o_chest_primary_weapon does not determine the observed reward category.; The origin coordinates are not player coordinates.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach loot-cache platform, beginning toward adjacent descending stairs",
  "map_bubble": 3,
  "visible_landmarks": [
    "Open loot chest at the right edge",
    "Descending grated stairs ahead",
    "Metal railing and tall support on the left",
    "Bright lamp over the lower passage",
    "Orange-lit industrial machinery farther ahead"
  ],
  "player_xyz": null,
  "uncertainty": [
    "G093/G119 provide a strong contextual cache association, not a registered player pose.",
    "The shotgun reload is still in progress in the last supplied sample.",
    "No exit from map 3 or transition into another region is shown."
  ]
}
```

