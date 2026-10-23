# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Approach the green-panel obstruction, pass through the doorway, and climb successive damaged interior stairs. This is a visible wall-entry route, but no supplied feature can be securely registered to these particular steps.

Proposed region: Wall entrance and interior stairwell; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The supplied map-14 highway alias describes context, not a verified map assignment for these frames.; No precise native boundary crossing is visible.

## 06:39–06:45

Traverse the orange-window catwalk into darkness, then approach the illuminated stairs. The Breach banner supports the regional identification. G104 tv_in_wall_2, G089 tv_fallen_above, and G090 tv_flashlight are candidate authored context for this entry and warning sequence.

Proposed region: The Breach entrance; native map: 3; confidence: medium.

Source feature candidates: G104, G089, G090.
Controller/resource references: 3c2f5ed5:29:46, 3c2f5ed5:29:47.

Uncertainty: Map 3 is a regional association supported by the package and banner, not measured runtime map telemetry.; All three cited features retain authored map_bubble -1; they are not reassigned to map 3 by this association.; The package ordering and names do not prove that any boundary was crossed at subtitle onset.

## 06:45–06:52

Climb toward the paneled wall, inspect its upper opening, turn right, and pass the orange flare into the chamber platform. G019 is a candidate for the nearby first wall-climb presentation; G016 and G017 are candidates for the subsequent light-up approach.

Proposed region: The Breach, stairs before the large dark chamber; native map: 3; confidence: medium.

Source feature candidates: G019, G016, G017.
Controller/resource references: fc0e45a3:29:122, fc0e45a3:29:120, fc0e45a3:29:121.

Uncertainty: The red-accented form at 407 seconds is insufficient to identify a particular wall-climb actor.; No registered pose establishes which trigger, if any, is occupied on these frames.

## 06:53–07:17

Remain around the railed chamber platform while tracking Ghost overhead, then pan down and across the room before the broad lighting reveal. The nearby authored light-up volumes and Ghost performance provide a plausible association with this staging area.

Proposed region: The Breach, Ghost light-up chamber; native map: 3; confidence: medium.

Source feature candidates: G016, G017, G055, G061, G064.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:40:125, fc0e45a3:2:95, 992bb471:29:34.

Uncertainty: Mostly rotational camera motion is apparent, but small translations are difficult to resolve.; G055 and G064 are investigate-wall objective features; identifying them with the displayed staging destination is a hypothesis.; Authored object and volume positions do not reconstruct the chamber's floor or collision.

## 07:18–07:26

Turn toward the low opening, follow Ghost into the side room, and approach the rifle against the pale container. G111 o_weapon and its nearby G056 navigation point form the strongest candidate anchor for this location; G020 and G070 are nearby authored monitoring volumes.

Proposed region: The Breach, rifle pickup room; native map: 3; confidence: medium.

Source feature candidates: G020, G056, G070, G111.
Controller/resource references: fc0e45a3:28:123, 992bb471:29:35, 992bb471:4:6.

Uncertainty: The object identity and local landmark sequence support the association, but no pixel-to-world registration exists.; G070 is much larger vertically than a hand-use region and cannot be assumed to define the actual pickup acceptance distance.

## 07:27–07:44

Leave the rifle room through the service passages, pass the broken-wall opening, then advance into the cable-lined combat corridor. G000, G002, and unresolved-map G091 are candidates for the first combat approach rather than confirmed crossed boundaries.

Proposed region: The Breach, first armed corridor; native map: 3; confidence: medium.

Source feature candidates: G000, G002, G091.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109, 3c2f5ed5:29:48.

Uncertainty: The authored features lie beyond the weapon cluster in the rendered map, but the corridor has not been geometrically registered.; G091 remains map -1.; Enemy labels do not identify their package squad or controller.

## 07:45–07:53

Round the corridor end to the right, pass the yellow tank row, then turn near a green-striped wall for the close melee strike. G003 followed by the overlapping G004/G085 melee regions is a plausible authored progression.

Proposed region: The Breach, tank passage and melee corner; native map: 3; confidence: medium.

Source feature candidates: G003, G004, G085.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:111, 3c2f5ed5:29:58.

Uncertainty: The two melee volumes overlap and have distinct controllers; their names do not establish which was active.; The exact route between authored regions remains inferred.

## 07:54–08:11

Cross the lit platform and enter the cargo room, using a cabinet and support column as near cover while firing toward yellow cargo stacks. G005 and G083 are overlapping arena-approach candidates consistent with this stage after the melee corner.

Proposed region: The Breach, cargo combat room; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: The map views show overlapping authored volumes, not the cabinets or room walls.; It is unresolved whether either trigger initiates this fight, merely arms it, or serves another phase.

## 08:12–08:21

Pass the cargo-room exit and run along the rail-lined bridge under red overhead pipes and fabric toward the chest platform. G092 tv_halfway and G006 tv_bridge lie between the arena-side cluster and G093/G119 in the authored map, making them plausible route associations.

Proposed region: The Breach, bridge toward the loot cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: The spatial ordering is authored evidence, not a measured player trajectory or proof of a halfway report.; No bridge enemy encounter is clearly visible here.

## 08:22–08:29

Stop at the green-lit chest on the raised platform, open it, then turn slightly toward the descending passage while equipping and loading the shotgun. G119 lies inside the authored G093 loot-cache region and is the strongest candidate anchor for the final position.

Proposed region: The Breach, loot-cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: The object name o_chest_primary_weapon does not determine the observed reward, which is identified by the HUD.; The authored chest origin is not the player's position.; No completed descent beyond the chest is visible.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach, loot-cache platform",
  "map_bubble": 3,
  "visible_landmarks": [
    "Opened ornate chest immediately to the right",
    "Grated platform",
    "Bright lamp beside the passage",
    "Descending passage ahead",
    "Red fabric and industrial structures beyond"
  ],
  "player_xyz": null,
  "uncertainty": [
    "G119 within G093 is a supported candidate anchor, not a camera registration.",
    "The player is loading the shotgun and facing toward the descent; completed movement down it is not visible.",
    "The requested 510-second endpoint is not supplied."
  ]
}
```

