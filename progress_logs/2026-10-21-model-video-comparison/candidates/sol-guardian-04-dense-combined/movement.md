# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Approach the damaged wall doorway, climb over the fallen panel, and ascend successive enclosed stairs. G069 and G104 are boundary-related candidates rather than registered crossings: G069 is map 14, key 992bb471:58:70, source 80cb9125; G104 retains map -1, key 3c2f5ed5:58:90, source 80cb915b.

Proposed region: Wall entrance and interior stair passage; native map: None; confidence: medium.

Source feature candidates: G069, G104.
Controller/resource references: 992bb471:28:33, 3c2f5ed5:29:46.

Uncertainty: The highway-to-Breach native scope transition cannot be timed from the doorway.; Neither candidate volume is visually registered.

## 06:39–06:46

Follow the amber window-side catwalk into darkness, then the illuminated catwalk toward stairs. The Breach banner provides the region name. G089 tv_fallen_above and G090 tv_flashlight are contextual candidates from source 80cb915b, both with unresolved map -1.

Proposed region: The Breach entrance catwalk; native map: 3; confidence: medium.

Source feature candidates: G089, G090.
Controller/resource references: 3c2f5ed5:29:47.

Uncertainty: Map 3 is inferred from the Breach feature cohort and later landmarks, not read from the HUD.; G090 has no directly attached controller in its supplied geometry record.

## 06:47–06:52

Approach the cross-braced aperture, look upward into it, turn toward the flare, and climb onto the dark chamber landing.

Proposed region: The Breach, stairs before the dark pipe chamber; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature can be securely assigned to this particular aperture.; The early silhouette is not enough to identify the later wall-climb controller.

## 06:53–07:12

Remain around the chamber's railing-lined landing while looking across the void, diagonal pipes, and overhead trusses and tracking Ghost. The authored light-up cluster is a plausible spatial association: map-3 G016/G017 use source 80cb8215; nearby G068 uses source 80cb9125 but retains map -1.

Proposed region: The Breach, dark pipe chamber landing; native map: 3; confidence: medium.

Source feature candidates: G016, G017, G068.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, 992bb471:29:37.

Uncertainty: The landing is recognizable, but player occupancy of any volume is unmeasured.; The camera sweep does not establish a stationary player.; No visible panel identifies G112 o_breach_control as Ghost's destination.

## 07:13–07:21

Survey the brighter pipe chamber, then turn toward Ghost and follow it toward the low side opening. G019 wall-climb and G020 fly-to-gun volumes are plausible authored context for this transition, not confirmed crossings.

Proposed region: The Breach, lit pipe chamber toward rifle alcove; native map: 3; confidence: medium.

Source feature candidates: G019, G020, G088.
Controller/resource references: fc0e45a3:29:122, fc0e45a3:28:123.

Uncertainty: No continuous wall-climb animation is established.; G088 tv_fallen_invaders, source 80cb915b, has no attached controller in the supplied geometry record.; G019/G020 are source 80cb8215, map 3; names do not prove execution.

## 07:22–07:26

Enter the low opening and approach the rifle leaning against the pale container. This distinct weapon landmark supports association with map-3 G111 o_weapon, object key 992bb471:4:6, source 80cb828b, and nearby G056 weapon nav point and G070 objective volume.

Proposed region: The Breach, rifle alcove; native map: 3; confidence: medium.

Source feature candidates: G056, G070, G111.
Controller/resource references: 992bb471:4:6, 992bb471:29:35, 992bb471:32:11.

Uncertainty: The authored weapon origin is not player feet.; G056 source 80cb9124 and G070 source 80cb9125 establish authored placement, not actual occupancy.

## 07:26–07:36

Leave the alcove, round machinery into the amber service corridor, advance to the broken partition, and turn left into the cable-lined firing corridor. G091 around-corner volume and G079 hallway activity point are contextual candidates, retaining map -1.

Proposed region: The Breach, service corridor before first firefight; native map: 3; confidence: medium.

Source feature candidates: G091, G079.
Controller/resource references: 3c2f5ed5:29:48, 3c2f5ed5:5:20.

Uncertainty: G091 source 80cb915b and G079 source 80cb915a do not identify the exact visible corner.; The tracker subtitle controller is associated by its displayed text, not measured position.

## 07:37–07:45

Fight along the hanging-cable corridor, then advance through its bodies and debris to the far corner. Map-3 G000 and G002 are plausible early encounter trigger candidates in the authored corridor chain.

Proposed region: The Breach, first combat corridor; native map: 3; confidence: medium.

Source feature candidates: G000, G002.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109.

Uncertainty: These source-80cb8215 volumes are candidates; the camera is not registered to their footprints.; No visible enemy is assigned to a native squad by position alone.

## 07:45–07:53

Turn right, pass the upright yellow tanks, enter the larger platform, and turn right for a close melee strike before facing the forward route again. G003 is a possible intermediate encounter boundary; G004 and G085 are competing ordinary and nux melee-volume candidates.

Proposed region: The Breach, tank passage and melee platform; native map: 3; confidence: medium.

Source feature candidates: G003, G004, G085.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:111, 3c2f5ed5:29:58.

Uncertainty: G003/G004 source 80cb8215 and G085 source 80cb915b overlap the plausible route but do not select the active controller family.; The enemy's approach occurs mostly outside the camera view.

## 07:53–08:00

Cross the platform, turn left into storage, and move around cabinets and braces toward the yellow-crate room. G005 and G083 are overlapping arena-entry candidates, with distinct ordinary and nux player-trigger IDs.

Proposed region: The Breach, approach to crate combat area; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: Geometry supplies alternative phase-related volumes, not proof that either fired.; G005 source is 80cb8215; G083 source is 80cb915b.

## 08:00–08:12

Fight from equipment cover at the crate room's entrance, adjust around a vertical obstruction, then advance past bodies toward the far side. The arena-volume association remains provisional.

Proposed region: The Breach, yellow-crate combat area; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: No authored squad is uniquely matched.; Enemy first visibility and activation may occur at different times.

## 08:13–08:21

Leave the crate area beside equipment housings, enter the long catwalk, and continue beneath red pipes toward the chest landing. G006 tv_bridge and G092 tv_halfway are plausible route landmarks in the authored bridge-to-cache arrangement.

Proposed region: The Breach, pipe-covered bridge toward cache; native map: 3; confidence: medium.

Source feature candidates: G006, G092.
Controller/resource references: fc0e45a3:29:113, 3c2f5ed5:5:21.

Uncertainty: G006 source 80cb8215 has an attached player trigger; G092 source 80cb915b has none in its geometry record.; The encouragement subtitle cannot prove a crossing of G092.

## 08:22–08:29

Approach and stop facing the green-lit chest beside skull ornaments, open it, switch weapons, then start toward the adjacent descending grating. The distinct cache supports map-3 G119 o_chest_primary_weapon, key fc0e45a3:4:7, source 80cb82a7; G093 tv_lootcache is its surrounding authored candidate region.

Proposed region: The Breach, loot-cache landing; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7, 3c2f5ed5:5:23.

Uncertainty: The chest-origin association is stronger than the unmeasured surrounding volume crossing.; G093, key 3c2f5ed5:58:79, source 80cb915b, has no attached controller in its geometry record.; The native object name does not determine the awarded weapon category.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach, loot-cache landing at the top of the adjacent descending grating",
  "map_bubble": 3,
  "visible_landmarks": [
    "Open chest at the right edge",
    "Grated steps or sloping grating ahead",
    "Railing and a bright lamp on the left",
    "Lower industrial passage with pipes and debris",
    "Shotgun being loaded in the foreground"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 3 is inferred from the authored cache and preceding route, not independently registered.",
    "The final sample shows one loaded shell; subsequent reload completion and movement are unseen.",
    "G119's object origin is not the player's location."
  ]
}
```

