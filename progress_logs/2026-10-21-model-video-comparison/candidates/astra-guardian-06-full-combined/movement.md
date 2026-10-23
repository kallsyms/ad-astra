# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 09:50–09:55

Approach the illuminated fan through the wet duct, take the passage to its right, and continue toward rubble and daylight. The authored Breach exit and transition volumes provide a plausible route context.

Proposed region: The Breach, fan-side exit passage; native map: 3; confidence: medium.

Source feature candidates: G015, G095.
Controller/resource references: fc0e45a3:29:119, 3c2f5ed5:29:50.

Uncertainty: Neither volume is registered to the player's camera or feet.; The exact crossing times remain unknown.

## 09:55–09:57

Pass the barrels at the passage mouth and emerge onto the snowy exterior apron. The map-3 transition volume and map-12 arrival cluster are candidates on opposite sides of this continuous route.

Proposed region: Breach-to-Divide transition; native map: None; confidence: medium.

Source feature candidates: G095, G058, G072, G103.
Controller/resource references: 3c2f5ed5:29:50, 992bb471:29:38, 3c2f5ed5:29:51.

Uncertainty: The title appears before the full yard view.; G072 and G103 overlap substantially but belong to different phases and are not interchangeable.

## 09:57–10:10

Advance a short distance from the entrance, look between the rounded building and skeletal tower, then hold the view upward and left during the sky disturbance. The static arrival cluster and larger cue volumes support this as the exterior-arrival portion of the route.

Proposed region: The Divide, entrance apron and overlook; native map: 12; confidence: medium.

Source feature candidates: G058, G072, G103, G029, G030.
Controller/resource references: 992bb471:29:38, 3c2f5ed5:29:51, 9243dffb:29:23, 9243dffb:29:24.

Uncertainty: The rendered atlas establishes relative authored volume placement, not a measured route through them.; The delay before the effect permits an earlier arming event.

## 10:11–10:19

Lower the view from the tower and shift right along the exterior approach, with low roofs and railings increasingly occupying the foreground.

Proposed region: The Divide, exterior approach; native map: 12; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera rotation, translation, and visual distortion cannot be separated quantitatively.; The visible moving structures are not uniquely matched to G132 or another authored origin.

## 10:20–10:29

Turn beneath the sign into a lane between buildings, climb shallow steps under broken elevated structures, then descend beside a container truck into the open yard. Dropship and first-drop volumes are plausible encounter candidates along this progression, but no precise boundary crossing is established.

Proposed region: The Divide, approach lane and container-truck yard; native map: 12; confidence: medium.

Source feature candidates: G031, G032, G038.
Controller/resource references: 9243dffb:29:29, 9243dffb:29:25, 9243dffb:29:30.

Uncertainty: The overlapping volumes and lack of camera registration prevent selecting the first or second dropship trigger.; The downward viewpoint does not supply a measured landing point.

## 10:30–10:43

Fight facing the large wreck and low building, shift left around a building corner to a snow-covered concrete block, peek toward the wreck, then turn back toward the wall under heavy incoming fire.

Proposed region: The Divide, wreck-side combat yard; native map: 12; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied geometry uniquely identifies the visible wreck or individual concrete block.; A retreat toward cover is not evidence that a named fallback volume fired.

## 10:44–10:50

Retreat along the container truck toward a shuttered wall and small tree, circle the truck's end while reloading, then re-enter the open yard and pass the low block and fallen enemies.

Proposed region: The Divide, container-truck cover loop; native map: 12; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The loop is established by repeated landmarks, not by measured coordinates.

## 10:51–11:05

Aim toward the paired bent pipes, cross the open snow, climb through shrubs along the retaining wall, and pursue close enemies toward crates below the pipes.

Proposed region: The Divide, pipe-side slope; native map: 12; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible pipe geometry is not supplied as a registered physical surface.; The second-drop and ambush names alone do not localize this exchange.

## 11:06–11:30

Advance toward the lit entrance under the large pipes, weave around a long container and upright equipment enclosures, and repeatedly face the entrance-side enemies. The map-12 exit-Shank volume is a candidate for this late yard encounter because of route progression and visible Shanks.

Proposed region: The Divide, pipe-side entrance forecourt; native map: 12; confidence: medium.

Source feature candidates: G036.
Controller/resource references: 9243dffb:29:31.

Uncertainty: The association to G036 is weaker than the visual landmark continuity.; Enemy type and a matching controller name do not identify the active squad or prove a volume entry.

## 11:31–11:39

Move directly toward the yellow industrial vehicle, pass through the already-open garage entrance, and turn among crates, shelving, and a red covered object to engage enemies inside. The authored exit/objective cluster is a contextual candidate for the transition.

Proposed region: The Divide, garage entrance and first interior room; native map: None; confidence: low.

Source feature candidates: G051, G059, G100, G133.
Controller/resource references: 992bb471:29:39, 3c2f5ed5:29:53, 9243dffb:4:1.

Uncertainty: G051, G059, and G133 are map-12 records; G100 has unresolved map -1.; The visible entrance is not uniquely matched to G133, and no gating-object animation is shown.; The native transition into map 13 cannot be placed.

## 11:40–11:49

Turn from the interior combat corner toward metal stairs, climb onto a grated walkway, pass shelving and orange wall panels, then turn right into a brighter yellow-and-white room facing another doorway. The broad hangar-approach volume is a possible contextual association; the main hangar or ship is not yet visibly established.

Proposed region: Interior passage beyond the Divide entrance, approaching the ship objective; native map: None; confidence: low.

Source feature candidates: G100.
Controller/resource references: 3c2f5ed5:29:53.

Uncertainty: G100 remains map -1 despite having controller instances in several map scopes.; Map-13 top-down and oblique views were inspected, but no landmark registers this passage to G101, G135, or the ship cluster.; The distant authored G053 navigation point is not evidence of player position.

## Final visible location

```json
{
  "time_seconds": 709,
  "region": "Interior passage beyond the Divide entrance, on the route indicated by Find the Ship",
  "map_bubble": null,
  "visible_landmarks": [
    "Yellow lower wall panels with pale upper walls",
    "Portable multi-lamp floodlight at the right",
    "Rubble and loose panels on the floor",
    "Rectangular doorway into a darker room with warm light beyond",
    "Navigation diamond toward the left side of the route"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The interior is continuously reached from the Divide yard, but the exact native map-12-to-map-13 transition is not established.",
    "No ship or uniquely identifiable main-hangar landmark is visible.",
    "G100 is a contextual approach candidate with unresolved map -1, not a measured final location."
  ]
}
```

