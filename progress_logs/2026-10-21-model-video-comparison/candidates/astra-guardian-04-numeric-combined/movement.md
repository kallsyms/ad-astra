# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

From the narrow approach beside the green-and-orange exterior wall, pass the fallen green door panel and ascend the enclosed, turning stair passage. No supplied feature can be registered confidently to these individual steps.

Proposed region: Wall entrance and enclosed stair passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The physical entrance and native map transition may occur at different points.; The supplied initial highway context does not establish the player's bubble at 390.

## 06:39–06:45

Follow the window-lit elevated walkway into darkness and toward the stair landing. Candidate environmental records are G089, tv_fallen_above, source 80cb915b, resource 3c2f5ed5:58:75, and G090, tv_flashlight, source 80cb915b, resource 3c2f5ed5:58:76. Both retain authored map -1. G089 references player-trigger family 29, key 3c2f5ed5, index 47; its map-3 scope is a38f9d03/state 0, phase 811c9dc5.

Proposed region: The Breach approach walkway; native map: None; confidence: medium.

Source feature candidates: G089, G090.
Controller/resource references: 3c2f5ed5:29:47.

Uncertainty: Feature associations are candidates based on the flashlight and overhead-warning sequence, not measured volume occupancy.; Map -1 has not been reassigned to a physical room.

## 06:45–06:52

Climb toward the paneled wall, turn right at its upper landing, and pass the red-lit broken doorway onto the large chamber's near platform. G019 is a possible approach-stage feature: tv_nux_first_fallen_wall_climb, source 80cb8215, resource fc0e45a3:58:176; player-trigger fc0e45a3:29:122 has config 80cb8259, map 3, phase 811c9dc5, scope a38f9d03/state 0.

Proposed region: The Breach stair landing and dark chamber entrance; native map: 3; confidence: low.

Source feature candidates: G019.
Controller/resource references: fc0e45a3:29:122.

Uncertainty: Map 3 is a contextual association supported by the later rifle and chamber sequence.; No definite wall-climb animation is resolved, so G019 is not an identified crossing.

## 06:53–07:06

Remain around the chamber's near railed platform while looking upward and following Ghost beneath the red pipes. Candidate start/continue volumes G016 and G017 share source 80cb8215 and resources fc0e45a3:58:173 and fc0e45a3:58:174. They partially overlap around authored X 388–394, Y -792 to -785, Z 11.88–25.00. Their player triggers are fc0e45a3:29:120/config 80cb8257 and fc0e45a3:29:121/config 80cb8258, map 3, phase 811c9dc5, scope a38f9d03/state 0. These are authored bounds, not player coordinates.

Proposed region: The Breach lighting chamber, near platform; native map: 3; confidence: medium.

Source feature candidates: G016, G017.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:24:101.

Uncertainty: The camera cannot distinguish the two overlapping trigger volumes.; Holder fc0e45a3:24:101, ho_ghostlight, config 80cb8244, references entity 80a3d8ad; that entity is unresolved in the supplied graph.

## 07:07–07:17

Look down across the near railing, sweep across the dark platform, then look across and upward into the newly illuminated chamber. The player remains in the same broad chamber, but the amount of translation is uncertain.

Proposed region: The Breach lighting chamber; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No numerical camera registration supports assigning this sweep to a particular platform polygon.

## 07:18–07:26

Turn right from the chamber, follow Ghost through the low opening, and approach the rifle against the metal crate. G020, source 80cb8215/resource fc0e45a3:58:177, is linked by occupancy-monitor fc0e45a3:28:123/config 80cb825a to the fly-to-gun stage, map 3, phase 811c9dc5, scope a38f9d03/state 0. G111 is the weapon object, source 80cb828b/key 992bb471:4:6, phase 36d0e115. Its authored origin [410.6444,-794.3845,17.7230] is close to G056's objective point [410.7824,-794.4143,18.5161], source 80cb9124/key 992bb471:44:78. Both lie within the broad bounds of G070, source 80cb9125/key 992bb471:58:74, linked to player-trigger 992bb471:29:35/config 80cb8204.

Proposed region: The Breach rifle alcove; native map: 3; confidence: medium.

Source feature candidates: G020, G056, G070, G111.
Controller/resource references: fc0e45a3:28:123, 992bb471:4:6, 992bb471:29:35, 992bb471:32:11.

Uncertainty: The rifle landmark and clustered static records support this association, but do not register the player position.; G020 occupancy need not coincide with the first visible Ghost movement.; The objective controller 992bb471:32:11 has placement map -1; the relevant occurrence is scoped to map 3/a38f9d03/state 0.

## 07:27–07:45

Leave the rifle alcove, follow the long orange-lit passage, turn at the damaged junction, and fight along the hanging-cable corridor. Candidate encounter volumes G000, G002 and G003 are source 80cb8215/resources fc0e45a3:58:157, :159 and :160. Their associated player triggers are fc0e45a3:29:108, :109 and :110, configs 80cb824b, 80cb824c and 80cb824d, map 3, phase 811c9dc5, scope a38f9d03/state 0. Their bounds form successive authored X bands roughly 397–428, 428–445 and 461–472 near Y -823 to -797; no camera-derived axis direction is asserted.

Proposed region: The Breach passage beyond rifle alcove and first combat corridor; native map: 3; confidence: low.

Source feature candidates: G000, G002, G003.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109, fc0e45a3:29:110.

Uncertainty: These records support successive encounter gates, but no visible corner can be uniquely assigned to one gate.; The specific squad associated with the observed Dregs and Vandals remains unresolved.

## 07:45–07:53

Turn right past the yellow tanks, enter the wider platform, and briefly face the teal wall for the close melee encounter. G004, tv_fallen_melee, source 80cb8215/key fc0e45a3:58:161, and G085, tv_fallen_melee_nux, source 80cb915b/key 3c2f5ed5:58:61, occupy substantially overlapping authored bounds near X 484–501, Y -803 to -778, Z 14.50–25.50. Their player triggers are fc0e45a3:29:111/config 80cb824e and 3c2f5ed5:29:58/config 80cb820b, both map 3, phase 811c9dc5, scope a38f9d03/state 0.

Proposed region: The Breach yellow-tank passage and melee corner; native map: 3; confidence: medium.

Source feature candidates: G004, G085.
Controller/resource references: fc0e45a3:29:111, 3c2f5ed5:29:58.

Uncertainty: The visible melee encounter supports the candidate area, not selection between overlapping standard and nux controllers.

## 07:54–08:11

Cross the platform and enter the crate-filled storage combat area, initially firing from near a doorway or cabinet and then advancing between cover. G005, tv_fallen_arena_spawn, source 80cb8215/key fc0e45a3:58:162, and G083, tv_fallen_arena_spawn_nux, source 80cb915b/key 3c2f5ed5:58:59, have closely overlapping bounds near X 502–520, Y -824 to -812, Z 14.65–25.65. Associated player triggers are fc0e45a3:29:112/config 80cb824f and 3c2f5ed5:29:56/config 80cb8209, map 3, phase 811c9dc5, scope a38f9d03/state 0.

Proposed region: The Breach crate-filled combat area; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: The association follows encounter order and landmarks; exact gate entry is unmeasured.; The two overlapping authored variants cannot be distinguished visually.

## 08:12–08:21

Leave the storage fight and follow the long railed catwalk under red pipes and cloth toward the cache landing. G092, tv_halfway, source 80cb915b/key 3c2f5ed5:58:78, is a candidate route marker between the arena and cache in the authored layout; its bounds are X 527.40–537.98, Y -779.65 to -774.66, Z 12.81–33.81. No controller link is supplied for it.

Proposed region: The Breach catwalk toward the loot cache; native map: 3; confidence: low.

Source feature candidates: G092.
Controller/resource references: none.

Uncertainty: The halfway name and spatial ordering do not prove that it caused the displayed encouragement.

## 08:22–08:29

Stop close to the green-lit chest on the landing beside skull decorations, open it, then turn toward the downward passage. G119, o_chest_primary_weapon, source 80cb82a7/key fc0e45a3:4:7, has authored origin [534.8649,-736.8001,16.5070], inside the bounds of G093, tv_lootcache, source 80cb915b/key 3c2f5ed5:58:79. The chest object is map 3, phase 811c9dc5, scope a38f9d03/state 0. G093 has no supplied controller association.

Proposed region: The Breach loot-cache landing; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: The object name mentions a primary weapon, while the visible reward is a shotgun; the name is not treated as a definitive reward specification.; The chest origin is not the player's position.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach loot-cache landing, facing the descending passage",
  "map_bubble": 3,
  "visible_landmarks": [
    "Opened chest at the right edge",
    "Skull decoration beside the chest",
    "Grated descending route ahead",
    "Bright overhead work light",
    "Red fabric and industrial wall structures beyond"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 3 is a contextual static association, not a recorded native map report.",
    "The camera is turning away from the chest while the shotgun is being loaded; subsequent displacement is unseen.",
    "G119's authored origin identifies a candidate chest location, not measured player coordinates."
  ]
}
```

