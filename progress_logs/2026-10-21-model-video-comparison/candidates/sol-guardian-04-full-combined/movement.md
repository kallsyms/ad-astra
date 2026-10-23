# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:38

Exterior ledge to panel-covered entrance steps, then ascending turns through the pipe-lined wall passage. G104 is a candidate authored wall-entry beat, not a demonstrated volume crossing.

Proposed region: Wall entrance passage leading toward The Breach; native map: 3; confidence: medium.

Source feature candidates: G104.
Controller/resource references: 3c2f5ed5:29:46.

Uncertainty: Map 3 is a regional association supported by subsequent footage and interior controller scope; its activation boundary is unknown.; G104 retains map -1 in the source.

## 06:39–06:49

Orange-window catwalk into darkness, followed by the illuminated catwalk and stairs to a damaged cross-braced wall. G089 and G090 are candidates for the overhead-warning and forward-light route beats.

Proposed region: The Breach, Old Russia, Earth; native map: 3; confidence: medium.

Source feature candidates: G089, G090.
Controller/resource references: 3c2f5ed5:29:47, 3c2f5ed5:5:10.

Uncertainty: The HUD supplies the region name; map 3 remains a static association.; G089 and G090 are map -1 features, not registered stair or camera locations.

## 06:50–07:01

Final short stair through the orange-lit doorway onto a grated platform, then camera tracking of the blue object across the dark chamber. The authored light-up start/continue volumes are plausible counterparts to this chamber sequence.

Proposed region: The Breach, dark chamber; native map: 3; confidence: medium.

Source feature candidates: G016, G017.
Controller/resource references: fc0e45a3:29:120, fc0e45a3:29:121, fc0e45a3:40:125.

Uncertainty: The names and scoped Ghost performance fit the visible sequence but do not prove sensor membership.; Camera tracking does not provide a measured translation path.

## 07:02–07:18

The camera follows the luminous object near diagonal red pipes and rails, turns down and around the dark platform, then surveys the illuminated chamber and distant catwalk. G019 is a candidate enemy-reveal beat; lighting objects G113 and G116 are contextual candidates.

Proposed region: The Breach, pipe chamber platforms; native map: 3; confidence: low.

Source feature candidates: G019, G113, G116.
Controller/resource references: fc0e45a3:29:122, fc0e45a3:4:1, fc0e45a3:4:4.

Uncertainty: No exact source-volume crossing or light-object match is established.; The distant figures do not establish the specific wall-climb action suggested by G019's name.; Object origins are not visible light fixture positions or player positions.

## 07:18–07:25

Turn right after the blue object, pass through a low opening, and approach the rifle against the pale crate. The visible pickup context fits the clustered get-weapon navigation point, trigger volume and weapon object.

Proposed region: The Breach, rifle alcove; native map: 3; confidence: medium.

Source feature candidates: G020, G056, G070, G111.
Controller/resource references: fc0e45a3:28:123, 992bb471:32:11, 992bb471:29:35, 992bb471:4:6.

Uncertainty: The object identity and gameplay beat support the association; the crate and player pose are not independently registered.; G020 is linked through the encounter graph to an occupancy monitor, despite its map record having no listed controllers.; Pickup input and trigger ordering remain unresolved.

## 07:26–07:37

Leave the rifle alcove, turn left into the long corridor, advance through a broken opening, then turn left past diagonal bracing into the cable-filled combat corridor. G091 and the nearby authored spawn-named volumes are candidate route beats.

Proposed region: The Breach, first combat corridors; native map: 3; confidence: low.

Source feature candidates: G091, G000, G002.
Controller/resource references: 3c2f5ed5:29:48, fc0e45a3:29:108, fc0e45a3:29:109.

Uncertainty: Candidate volumes are supported by authored order and corridor context, not measured crossings.; G091 retains map -1; its map-3 scoped controller does not resolve its placement map.

## 07:38–07:45

Aim and fight along the narrow hanging-cable corridor, then reload and advance toward its far end past fallen enemies.

Proposed region: The Breach, first combat corridor; native map: 3; confidence: low.

Source feature candidates: G000, G002.
Controller/resource references: fc0e45a3:29:108, fc0e45a3:29:109.

Uncertainty: The candidate controllers cannot be assigned to individual Dregs or Vandals.; Firing positions and enemy positions are unregistered.

## 07:45–07:53

Turn right into the striped-wall passage, pass yellow tanks, enter an open platform and turn right for a close melee strike. The authored melee volumes form a plausible counterpart to the close encounter.

Proposed region: The Breach, tank passage and melee platform; native map: 3; confidence: low.

Source feature candidates: G003, G004, G085.
Controller/resource references: fc0e45a3:29:110, fc0e45a3:29:111, 3c2f5ed5:29:58.

Uncertainty: G004 and G085 overlap substantially and belong to different controller keys; neither is proven to produce the visible enemy.; A pre-existing or earlier-activated enemy could have approached this location.

## 07:54–08:11

Cross the platform, turn left through a broad entrance, weave past machinery and braces, and fight from the doorway into a room of stacked yellow containers. G005 and G083 are overlapping arena-entry candidates.

Proposed region: The Breach, cargo combat room; native map: 3; confidence: medium.

Source feature candidates: G005, G083.
Controller/resource references: fc0e45a3:29:112, 3c2f5ed5:29:56.

Uncertainty: The arena association fits the encounter and authored route, but no entry report is available.; Visibility does not resolve which arena or garage squad controllers own the targets.

## 08:12–08:21

Advance between gray machinery and fallen enemies, enter the long railed bridge beneath red pipes, and continue up shallow steps toward the chest platform. The authored halfway and bridge features lie in a plausible sequence before the cache cluster.

Proposed region: The Breach, bridge leading to loot cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: The rendered geometry shows authored feature ordering, not a walkable bridge mesh.; The encouragement subtitle cannot identify the exact G092 crossing.

## 08:22–08:29

Approach and open the green-lit chest beside the skull poles and rail, then turn toward the descending grated route while loading the shotgun. The cache volume contains the authored chest origin.

Proposed region: The Breach, loot-cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7, 3c2f5ed5:5:23.

Uncertainty: The chest's role and authored cache cluster strongly support a feature association, but no camera registration establishes exact XYZ.; No exit from the Breach is shown.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "The Breach, loot-cache platform facing the descending walkway",
  "map_bubble": 3,
  "visible_landmarks": [
    "Open chest immediately to the right",
    "Descending grated walkway ahead",
    "Rail beside the platform",
    "Large pipes and orange-lit industrial structures below",
    "Shotgun being loaded in the foreground"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 3 is supported by regional continuity and the cache feature cluster, not an independently registered camera pose.",
    "The shotgun reload is incomplete in the supplied coverage.",
    "No transition to the graveyard or another native map is established."
  ]
}
```

