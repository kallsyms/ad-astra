# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 09:50–09:54

Follow the water-filled tunnel toward the illuminated fan, then take the right-hand concrete passage immediately before it.

Proposed region: Tunnel leading out toward The Divide; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The previous context proposed map 3 for the preceding area; the current view does not independently register this passage or its boundary.

## 09:55–10:00

Pass the rubble and barrels at the tunnel mouth and emerge onto the snowy exterior overlook. The clustered graveyard objective/reveal features are plausible authored context for this transition.

Proposed region: The Divide, exterior entrance overlook; native map: 12; confidence: medium.

Source feature candidates: G058, G072, G096, G103.
Controller/resource references: 992bb471:29:38, 3c2f5ed5:29:51.

Uncertainty: Map 12 is a regional association, not measured occupancy.; G072 and G103 nearly overlap but belong to different phases; neither crossing is directly registered.; G096 does not establish a performed Ghost scan.

## 10:01–10:15

From near the exterior approach, look up the spherical-topped tower, follow the bright disturbance to its left, then lower the view across the yard. Broad ketch-cue volumes are candidates for this presentation area.

Proposed region: The Divide, entrance-side view over the industrial yard; native map: 12; confidence: medium.

Source feature candidates: G029, G030.
Controller/resource references: 9243dffb:29:23, 9243dffb:29:24.

Uncertainty: Camera rotation dominates; translation cannot be measured.; No supplied tower origin is securely matched.; The two volumes have identical axis-aligned bounds but different footprints.

## 10:16–10:22

Turn right, run under the overhead building connector and ascend shallow steps toward the ruined raised supports. This progression is compatible with moving farther into the broad dropship-trigger area.

Proposed region: The Divide, upper approach beside industrial buildings; native map: 12; confidence: medium.

Source feature candidates: G031, G038.
Controller/resource references: 9243dffb:29:29, 9243dffb:29:30.

Uncertainty: The visible connector is not securely identified as G132.; Neither dropship sensor occupancy nor which one might report is established.

## 10:23–10:29

Move to the snowy ledge above a container truck and crate, descend into the yard beside the truck, look up beneath the passing craft, then face the central wreck.

Proposed region: The Divide, lower combat yard; native map: 12; confidence: medium.

Source feature candidates: G032, G033, G034.
Controller/resource references: 9243dffb:29:25, 9243dffb:29:26, 9243dffb:29:28.

Uncertainty: The broad drop volumes and smaller ambush volume are candidate encounter context; the truck and ledge cannot be registered to their vertices.; A descent by the player is visible; a troop drop is not.

## 10:30–10:38

Fight toward the wreck, shift left along a building corner and low concrete block, reload, press close to the block, then peek back into the yard.

Proposed region: The Divide, concrete cover beside the wreck; native map: 12; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Relative route is clear; no individual block or building has a secure supplied feature match.

## 10:39–10:47

Fire from the block, turn away under heavy damage, retreat past the building and concrete cover to the container trailers, then round a trailer end and look back toward the wreck.

Proposed region: The Divide, container-side retreat loop; native map: 12; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The loop is described relative to visible cover; no cardinal direction or measured path is available.

## 10:48–11:00

Return toward the open wreck yard, then advance toward the large curved ducts and climb the snowy shrub-covered rise along the far wall while changing weapons and reloading.

Proposed region: The Divide, yard rising toward the duct-side wall; native map: 12; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ducts are strong visual landmarks but have no securely matched origin in the inspected records.

## 11:01–11:18

Turn downhill toward the garage beneath the curved ducts, engage enemies among cargo boxes, then use the long container and adjacent upright machinery as cover while circling their ends.

Proposed region: The Divide, garage forecourt and container lane; native map: 12; confidence: medium.

Source feature candidates: G036, G037, G099.
Controller/resource references: 9243dffb:29:31, 9243dffb:29:32.

Uncertainty: Exit-shank, backup and keep-moving features are plausible regional context, not proven sensor crossings.; The visible containers do not identify authored volume edges.

## 11:19–11:35

Fight from beside the upright cover, close on the garage opening and yellow utility vehicle, and approach the interior while shooting enemies in and around the entrance.

Proposed region: The Divide, garage entrance; native map: 12; confidence: medium.

Source feature candidates: G051, G059, G133.
Controller/resource references: 992bb471:29:39, 9243dffb:4:1.

Uncertainty: The objective point and gating origin are nearly coincident in source space, but their association with this specific entrance is provisional.; No visible gate movement proves G133 changed state.

## 11:36–11:41

Enter the debris-strewn garage, turn toward a close enemy beside stacked cargo, then turn away and proceed toward the interior stairs. G100 is a possible transition-area sensor, with unresolved placement map.

Proposed region: Garage interior beyond The Divide forecourt; native map: None; confidence: medium.

Source feature candidates: G100.
Controller/resource references: 3c2f5ed5:29:53.

Uncertainty: G100 is authored on map -1 and must not be reassigned to map 12 or 13 from its name.; The native bubble transition is not visible.; A sensor may have reported before the visible entry or may still be inactive.

## 11:42–11:49

Climb the short metal stairs onto grating, continue past cargo and shelving toward a pale wall, then turn right into the brighter orange-and-yellow corridor and approach its doorway.

Proposed region: Interior passage beyond the garage, approaching the ship-search route; native map: None; confidence: medium.

Source feature candidates: G100.
Controller/resource references: 3c2f5ed5:29:53.

Uncertainty: Map 13 is a possible subsequent region but is not securely established by these corridor views.; The sampled endpoint is before confirmed passage through the final doorway.; G100 is retained only as an unresolved transition candidate.

## Final visible location

```json
{
  "time_seconds": 709,
  "region": "Bright orange-and-yellow interior corridor beyond the garage route",
  "map_bubble": null,
  "visible_landmarks": [
    "Rectangular doorway immediately ahead",
    "Orange lower wall panels and pale upper walls",
    "Bright portable work lights beside the doorway",
    "Loose floor panels and rubble",
    "Warm light inside the next passage",
    "Shotgun in the foreground"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The native boundary between exterior map 12 and a subsequent interior bubble is not established.",
    "The ship-search objective is visible, but no ship is yet seen.",
    "G100 has unresolved placement map -1; its name and overlapping scoped instances do not locate the player.",
    "Passage through the final doorway occurs beyond supplied coverage, if at all."
  ]
}
```

