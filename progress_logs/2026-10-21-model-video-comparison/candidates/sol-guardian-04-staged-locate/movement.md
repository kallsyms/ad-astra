# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Approach the damaged doorway over the fallen green panel, enter, and climb successive stairs and turning landings. This is the approach to the later Breach chamber, but the doorway and stair flights lack a uniquely identifiable supplied spatial anchor.

Proposed region: Wall entrance and interior stairs; native boundary unresolved; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The connecting landing is obscured at 394.; The known map-14 highway start is contextual evidence from before this interval, not proof that the player remains in map 14 at 390.; No frame establishes the instant of a native map transition.

## 06:39–06:42

Advance along the orange catwalk with slanted illuminated windows on the right toward the dark bridge and destination diamond. Relative to the later rifle and lighting anchors, this is plausibly the western approach to map 3. G089 and G090 provide candidate above-enemy and flashlight regions along that approach, but both retain unresolved map -1.

Proposed region: Approach to The Breach chamber; native map: None; confidence: medium.

Source feature candidates: G089, G090.
Controller/resource references: 3c2f5ed5:29:47.

Uncertainty: Association depends on route order and subsequent chamber evidence, not a registered camera pose.; G089 is 3c2f5ed5:58:75 and G090 is 3c2f5ed5:58:76, both source 80cb915b, map -1; neither is reassigned to map 3.; The warning sensor could have reported before the warning became visible.

## 06:43–06:49

Cross the narrow illuminated bridge, pass leaning panels and drums, and ascend toward the cross-braced wall. The HUD names The Breach. The subsequent Ghost, rifle, combat, and cache sequence supports a provisional map-3 association; the supplied broad sov_breach volume G023 is context rather than a measured title boundary.

Proposed region: The Breach — HUD title; provisional native map-3 correlation; native map: 3; confidence: medium.

Source feature candidates: G023, G090.
Controller/resource references: none.

Uncertainty: G023 is fc0e45a3:58:180, source 80cb8215, map 3; its name and extent do not establish the location-banner producer.; G090 remains map -1.; The bridge cannot be equated with G006 tv_bridge merely because both are bridges; G006 belongs to the later cacheward spatial cluster.

## 06:50–06:52

Turn from the braced wall, climb the short stair beside the burning red container, and pass onto the wider railed platform. This is the strongest visible candidate passage for the nearby authored lighting-start and lighting-continue regions G016/G017 and the investigate-wall region G064. Their precise crossings are unregistered.

Proposed region: The Breach — lighting chamber arrival; native map: 3; confidence: medium.

Source feature candidates: G016, G017, G061, G064, G068.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, 992bb471:29:34, 992bb471:29:37.

Uncertainty: G016/G017 are map-3 volumes; G068 pf_104a_pwr._trigger[0], source 80cb9125, remains map -1 despite its controller having a map-3 scope occurrence.; The doorway has no independently matched object origin.; Closely neighboring trigger bounds allow an earlier or near-simultaneous report; the visible Ghost deployment does not time either crossing.

## 06:53–07:06

Remain around the arrival platform and pan upward following the blue-white object beneath diagonal red pipes and overhead steelwork. The authored nux_ghost performance controller binds to the Ghost actor, supporting a candidate identity and behavior correlation. The player is not shown traveling with the object into the overhead structure.

Proposed region: The Breach — lighting chamber platform; native map: 3; confidence: medium.

Source feature candidates: G016, G017, G055, G064, G068.
Controller/resource references: fc0e45a3:40:125, fc0e45a3:2:95, fc0e45a3:1:94, fc0e45a3:24:101, 992bb471:6:10.

Uncertainty: G055, 992bb471:44:65, is an authored investigate-wall navigation point, not the player's location or a demonstrated Ghost destination.; The named power cinematic controller is a candidate authoring mechanism; no forced camera takeover is established.; The footage does not identify a terminal being operated or establish occupancy of any particular volume.

## 07:07–07:17

Look down over orange railings, sweep across dark platforms and the flame-lit doorway side, then look across the increasingly legible chamber and up toward elevated steelwork. The visible route does not cross to the opposite catwalk. G019 is a candidate staging region for the elevated traversal, not a measured location of the figures.

Proposed region: The Breach — lighting chamber and opposite-catwalk view; native map: 3; confidence: medium.

Source feature candidates: G019, G020, G116.
Controller/resource references: fc0e45a3:29:122, fc0e45a3:28:123, fc0e45a3:4:4.

Uncertainty: Translation and rotation cannot be reliably separated during the dark sweep.; G019's wall-climb name does not identify the figures or establish activation at their first visible appearance.; G116 is the authored o_breach_gating_lights origin, not a confirmed visible shutter or lamp location.

## 07:18–07:23

Turn toward the adjacent wall and partly lowered shutter, follow Ghost's glow beneath it, and enter the equipment alcove toward the pale rifle crate. This connects the lighting cluster to the authored weapon cluster: G020 lies between the lighting approach and the area containing G056/G070/G111. The latter three provide mutually consistent navigation-point, trigger-volume, and weapon-origin evidence.

Proposed region: The Breach — rifle alcove; native map: 3; confidence: medium.

Source feature candidates: G020, G056, G070, G088, G111, G116.
Controller/resource references: fc0e45a3:28:123, 992bb471:29:35, 992bb471:4:6, 992bb471:32:11.

Uncertainty: The visible path supports the spatial ordering but does not prove a crossing time for G020 or G070.; G020 is monitored by family 28 occupancy_monitor, not family 29 player_trigger; accepted occupant types and report policy are unresolved.; G088 tv_fallen_invaders overlaps the weapon-area cluster, but does not establish that all visible elevated figures belong to it.; The shutter is already partly open when revealed.

## 07:24–07:31

At the rifle crate acquire the firearm, turn away past machinery and low pipes, and enter the flame-lit corridor. G111 is the candidate rifle anchor; its authored origin is inside G070 and close to G056. The route then leaves the weapon cluster toward the early combat-volume cluster represented by G000/G002.

Proposed region: The Breach — rifle pickup to first combat approach; native map: 3; confidence: medium.

Source feature candidates: G056, G070, G111, G000, G002.
Controller/resource references: 992bb471:4:6, 992bb471:29:35, fc0e45a3:29:108, fc0e45a3:29:109.

Uncertainty: G111's authored position [410.6444,-794.3845,17.7230] is an object origin, not a player coordinate.; No input record distinguishes interaction from proximity pickup.; G119 o_chest_primary_weapon is a different, much later spatial anchor and is not assigned to this pale rifle crate.

## 07:32–07:37

Continue toward bent pale panels, round the structural corner, and face along the cable-filled passage. The path from the rifle area toward the later melee and arena areas makes G000/G002 and unresolved-map G091 plausible corridor-stage candidates. Their overlapping bounds prevent choosing a unique boundary from this view.

Proposed region: The Breach — first combat corridor entrance; native map: 3; confidence: medium.

Source feature candidates: G000, G002, G091.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109, 3c2f5ed5:29:48.

Uncertainty: G091 tv_fallen_around_corner is map -1, source 80cb915b; its controller's map-3 scope does not resolve its placement map.; Hanging cables alone do not identify G115 o_breach_cables, whose origin is in a different authored cluster.; The enemy's appearance at 457 does not register the camera or time a sensor report.

## 07:38–07:45

Fight down the corridor axis with small aim and lateral adjustments, reload, and advance to the low obstruction. In the provisional map-3 route this occupies the first corridor cluster before the later melee cluster. G003/G014 are plausible onward-stage or fallback regions, rather than established enemy positions.

Proposed region: The Breach — first combat corridor; native map: 3; confidence: medium.

Source feature candidates: G000, G002, G003, G014, G091.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109, fc0e45a3:29:110, fc0e45a3:29:118, 3c2f5ed5:29:48.

Uncertainty: No actor-to-squad assignment or exact corridor-volume occupancy is established.; The low obstruction has no uniquely matched supplied object origin.; Advancing after combat does not demonstrate an encounter-clear gate.

## 07:45–07:53

Turn right beyond the obstruction, follow the wall past upright yellow tanks, and enter the adjoining space. Turn toward the green wall for the close melee strike. The route order and authored separation between first-corridor and arena regions support G004/G085 as alternative ordinary and NUX melee-stage candidates.

Proposed region: The Breach — yellow-tank passage and melee area; native map: 3; confidence: medium.

Source feature candidates: G003, G004, G014, G085.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:111, fc0e45a3:29:118, 3c2f5ed5:29:58.

Uncertainty: G004 and G085 have substantially overlapping authored extents; geometry cannot determine which controller branch is active.; A melee-named sensor does not prove the player must perform melee to advance.; The close enemy may be separately staged or already active.

## 07:53–08:00

Cross the brighter grated platform, turn through the cluttered opening, and approach equipment cabinets and tall yellow-crate stacks. The sequence from melee area to room entrance fits the next authored arena cluster G005/G083.

Proposed region: The Breach — approach to yellow-crate arena; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: G005/G083 overlap and differ in extent; their ordinary versus NUX names do not establish branch selection.; The supplied geometry contains no registered cabinet, yellow-crate stack, or doorway surface.; The enemy visible at 480 could have been active before this approach.

## 08:01–08:11

Fight from near the cabinet and doorway edge, shifting laterally while aiming between yellow-crate stacks, then aim farther into the room and reload. Continue to correlate this room with the arena cluster on the basis of its position between the melee passage and the long cacheward bridge.

Proposed region: The Breach — yellow-crate arena; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: The farther Vandal is not independently assigned to a supplied actor controller.; Trigger regions are not enemy spawn coordinates, cover surfaces, or the full arena perimeter.; Awards and bodies do not establish a complete clear.

## 08:12–08:20

Advance past bodies and cabinets onto the long railed bridge beneath red pipes and hanging fabric. The route toward the later cache fits G092 tv_halfway followed by G006 tv_bridge: G092's authored Y bounds are about -779.65 to -774.66, and G006 continues farther toward the cache at about -772.08 to -749.75. This is a proposed spatial ordering, not measured travel along source axes.

Proposed region: The Breach — arena exit and cacheward bridge; native map: 3; confidence: medium.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: G092 has no attached controller in its map record.; Neither volume's exact entry time can be recovered from the imagery.; The encouragement subtitle is not sufficient to identify G092 as its producer.

## 08:21–08:29

Climb the short steps onto the cache platform, approach the green-lit container beside skull-topped poles and the right railing, and remain nearby while opening it and loading the shotgun. Turn toward the descending grated route beyond the platform. G093 contains the authored origin G119, supporting their association with this later cache rather than the earlier rifle crate.

Proposed region: The Breach — loot-cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7.

Uncertainty: G093 tv_lootcache is 3c2f5ed5:58:79, source 80cb915b, map 3, with no attached controller in the map record.; G119 o_chest_primary_weapon is fc0e45a3:4:7, source/config 80cb82a7, phase 811c9dc5; its origin [534.8649,-736.8001,16.5070] is not player XYZ.; The chest template 80cb82a8 is unresolved in the supplied encounter graph, so its native name alone does not establish reward behavior.; The last sample does not show departure down the descending route.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach \u2014 last displayed region; provisional map-3 loot-cache platform",
  "map_bubble": 3,
  "visible_landmarks": [
    "Open green-lit loot cache at the right edge",
    "Grated platform and descending route ahead",
    "Bright lamp on the left-side support",
    "Red hanging fabric and industrial machinery farther ahead"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The player remains near the opened cache and is loading the shotgun; departure down the descending route is not established.",
    "The candidate authored anchors are map-3 G093 tv_lootcache and G119 o_chest_primary_weapon. Their association follows the visible route and feature ordering, not a registered camera pose.",
    "G119's object origin is not a measured player position.",
    "No frame at 510 is supplied."
  ]
}
```

