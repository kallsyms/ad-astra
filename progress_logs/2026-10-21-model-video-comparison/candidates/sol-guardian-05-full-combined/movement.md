# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 08:10–08:11

Finish reloading in the industrial combat room beside yellow containers, facing the route past gray machinery.

Proposed region: The Breach, interior combat room; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map association uses visual continuity and supplied continuity notes, not a registered pose.

## 08:12–08:21

Pass the gray machinery and enter the long grated bridge, continuing beneath red overhead structures to shallow steps before the cache. G092 and G006 have a compatible authored ordering before the cache cluster.

Proposed region: The Breach, bridge approaching cache; native map: 3; confidence: medium.

Source feature candidates: G092, G006.
Controller/resource references: fc0e45a3:29:113.

Uncertainty: Neither the bridge entry nor the halfway-volume crossing can be timed exactly from these views.

## 08:22–08:28

Approach and remain immediately before the chest beside skull poles and the rail above the descending walkway. The authored chest origin G119 lies within cache volume G093.

Proposed region: The Breach, cache platform; native map: 3; confidence: medium.

Source feature candidates: G093, G119.
Controller/resource references: fc0e45a3:4:7, 3c2f5ed5:5:23.

Uncertainty: The chest association is stronger than the precise player-position association.

## 08:29–08:35

Leave the chest to the right, descend the grated ramp toward rounded tanks, and turn left into the passage crossed by red beams. The cache-to-mine feature arrangement supports this broad progression.

Proposed region: The Breach, descent into tripmine passage; native map: 3; confidence: medium.

Source feature candidates: G093, G084, G094, G018.
Controller/resource references: 3c2f5ed5:29:57, 3c2f5ed5:29:49, fc0e45a3:29:104.

Uncertainty: G084, G094 and G018 overlap substantially; visible beam entry cannot select one controller or report time.

## 08:36–08:41

Move along the left-side pipes, return toward the passage centre, and look down at the floor opening containing a Dreg. G123/G124 are a paired floor-grate placement near the overlapping corridor and mine volumes; G130/G131 are nearby tripwire origins.

Proposed region: The Breach, grated mine corridor; native map: 3; confidence: medium.

Source feature candidates: G007, G008, G123, G124, G130, G131.
Controller/resource references: fc0e45a3:29:114, fc0e45a3:29:115, fc0e45a3:4:11, fc0e45a3:4:12, fc0e45a3:4:18, fc0e45a3:4:19.

Uncertainty: The floor opening is a plausible match to the grate pair, not a registered identification. No grate animation is observed.

## 08:42–08:53

Turn left around columns into a parallel dark passage, re-enter the orange-lit corridor beside the white graffiti wall, then retreat and turn back through the beam-crossed approach. The authored rear-corridor volume and tripwire cluster are plausible local associations.

Proposed region: The Breach, corridor and side cover; native map: 3; confidence: low.

Source feature candidates: G009, G125, G126, G127, G128, G129.
Controller/resource references: fc0e45a3:29:116, fc0e45a3:4:13, fc0e45a3:4:14, fc0e45a3:4:15, fc0e45a3:4:16, fc0e45a3:4:17.

Uncertainty: Individual visible devices cannot be assigned to numbered origins. G127 and G128 share an authored origin, so position alone cannot distinguish them.

## 08:54–09:11

Use the graffiti partition and doorway as cover, circle its corner, then enter and fight within a brighter side room containing rounded tanks and a white vertical cylinder.

Proposed region: The Breach, side room adjoining corridor; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature can be securely assigned to this particular partition or tank-room boundary.

## 09:12–09:34

Leave the side room, approach the taller chamber, descend beside yellow containers and slanted teal braces, then circle the braces and tanks while fighting. G010 is a candidate for the later chamber approach in the authored route.

Proposed region: The Breach, tall chamber with slanted braces; native map: 3; confidence: medium.

Source feature candidates: G010.
Controller/resource references: fc0e45a3:29:106.

Uncertainty: Route ordering and visible Vandals support a candidate association; the native name alone does not establish the chamber boundary or activation.

## 09:35–09:44

Approach the oval doorway in the orange-and-teal striped wall, fight on its short stairs, turn toward the wall at close range, then look back across the chamber toward the paired tanks.

Proposed region: The Breach, chamber exit stairs; native map: 3; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible stairs are not independently matched to a supplied object origin.

## 09:45–09:54

Follow the right rail through the doorway into the rounded wet tunnel, approach the backlit fan, and turn right into a concrete side passage. G015 followed by G095 is a plausible authored exit-to-transition progression.

Proposed region: The Breach, exit and fan tunnel; native map: 3; confidence: medium.

Source feature candidates: G015, G095.
Controller/resource references: fc0e45a3:29:119, 3c2f5ed5:29:50.

Uncertainty: No runtime map-change report establishes where the native transition occurs.

## 09:55–09:56

Move through the short concrete exit past rubble, plants and barrels until the exterior yard opens into view.

Proposed region: Tunnel mouth entering The Divide; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible region transition is clear; the exact boundary between native maps 3 and 12 remains unresolved.

## 09:57–10:00

Emerge onto the exterior landing overlooking snow, low barriers and industrial buildings. Look right toward a rounded building and then left toward the tower. The map-12 reveal/objective cluster is a plausible threshold association.

Proposed region: The Divide, exterior entrance overlook; native map: 12; confidence: medium.

Source feature candidates: G072, G096, G103.
Controller/resource references: 992bb471:29:38, 3c2f5ed5:29:51.

Uncertainty: G072 and G103 have nearly coincident footprints in different phases. Neither their crossing nor a Ghost scan is directly observed.

## 10:01–10:09

From approximately the exterior entrance area, tilt up the spherical-topped tower and follow the bright sky effect to its left. Large G029/G030 volumes are candidate encounter context rather than measured occupancy.

Proposed region: The Divide, entrance area looking over yard; native map: 12; confidence: medium.

Source feature candidates: G029, G030.
Controller/resource references: 9243dffb:29:23, 9243dffb:29:24.

Uncertainty: Camera rotation dominates these samples; small translations cannot be excluded. The tower has no securely identified supplied origin.

## Final visible location

```json
{
  "time_seconds": 609,
  "region": "The Divide, near the exterior entrance overlook",
  "map_bubble": 12,
  "visible_landmarks": [
    "Damaged tower topped by stacked spherical structures on the right",
    "Snow-covered industrial rooftops and yard below",
    "Narrow damaged gantry near the centre",
    "Fading pale sky disturbance to the left of the tower",
    "Rifle in the foreground"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 12 is a regional association supported by the exterior reveal and authored feature context, not a measured player placement.",
    "The final samples mainly show camera rotation, so exact distance travelled after emerging is unknown.",
    "No clearly identified incoming craft or subsequent landing/drop is established before coverage ends."
  ]
}
```

