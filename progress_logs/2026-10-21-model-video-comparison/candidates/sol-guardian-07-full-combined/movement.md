# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 11:30–11:35

Advance across the snowy forecourt toward the garage opening, using the yellow utility vehicle and doorway as firing landmarks. G051/G133 form an authored objective-point and gating-origin pair that is a provisional association for this entrance, not a registered threshold.

Proposed region: Garage forecourt, probable continuation of The Divide; native map: 12; confidence: medium.

Source feature candidates: G051, G059, G133.
Controller/resource references: 992bb471:29:39, 9243dffb:4:1.

Uncertainty: Map association remains provisional.; No visible movement of the authored gate is established.

## 11:36–11:41

Enter the debris-strewn garage, turn toward stacked cargo for close combat, then turn toward interior stairs. G100 is retained as a possible broad transition sensor, with unresolved placement map.

Proposed region: Garage interior beyond the snowy forecourt; native map: None; confidence: medium.

Source feature candidates: G100.
Controller/resource references: 3c2f5ed5:29:53.

Uncertainty: The native bubble boundary is not visible.; G100 has placement map -1; its scoped instances do not resolve its physical placement.

## 11:42–11:50

Climb metal steps, cross grating past shelving and cargo, climb another short stair section, then turn right into the orange-and-yellow passage and cross the work-lit doorway.

Proposed region: Interior route toward Dock 13; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: 992bb471:32:20.

Uncertainty: The objective-controller association is a static candidate; the corridor is not spatially registered.

## 11:51–11:58

Pass warm floor lights, round an orange glazed partition and cross a cluttered combat room toward its large cabinet. Move around the cabinet to view hostiles through the next glazed partition.

Proposed region: Dock 13 approach rooms; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Dock 13 is established by the HUD; its banner onset is not an exact native map transition.

## 11:59–12:07

Fire through or beside the partition, move around the connecting doorway and fight in the adjoining pale-floored room beside a yellow shutter. G101 and G135 are candidate records for a hangar approach or gate area, but the visible shutter is not securely identified as either gate object.

Proposed region: Dock 13 adjoining room and yellow-shutter corner; native map: None; confidence: medium.

Source feature candidates: G101, G135.
Controller/resource references: 3c2f5ed5:29:54, 062dd95d:4:0.

Uncertainty: The feature association is provisional.; No sensor crossing or gate-opening animation is measured.

## 12:08–12:14

Leave the shutter corner, follow a rubble-filled opening toward a larger chamber and approach its entrance. At 732 the suspended ship, red rounded tank, central supports and a stairway on the right become visible. The ship and hanging-wire arrangement support a regional association with G137/G138.

Proposed region: Dock 13 ship-hangar entrance; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 062dd95d:4:2, 062dd95d:4:3.

Uncertainty: Map 13 is a regional association supported by the ship-and-wires cluster; it is not a camera registration.; The exact entry frame into a native map or authored volume is unknown.

## 12:15–12:25

Engage from the hangar entrance, retreat past the red rounded tank and tall dark cover, then peek around cover toward enemies below the suspended ship. G045 is a candidate main-room sensor, without a measured crossing.

Proposed region: Dock 13 hangar, entrance-side cover; native map: 13; confidence: medium.

Source feature candidates: G045, G137, G138.
Controller/resource references: 062dd95d:29:16, 062dd95d:4:2, 062dd95d:4:3.

Uncertainty: The sensor cannot be assigned to the visible entrance edge from the supplied geometry.

## 12:26–12:36

Move out from entrance cover toward the enemies beneath the ship, circle a structural column and nearby crates, then withdraw toward the shutter-side perimeter while changing weapons.

Proposed region: Dock 13 hangar, ship underside and perimeter; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 062dd95d:4:2.

Uncertainty: Rapid turns prevent a reliable floor trajectory or assignment to G044/G046/G047.

## 12:37–12:48

Turn back from the perimeter, fight around a low crate and central support, retreat briefly into the side opening, then return toward the Captain and flying Shank beneath the ship.

Proposed region: Dock 13 hangar, central supports and side opening; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 062dd95d:4:2.

Uncertainty: No native trigger occupancy can be recovered from these views.

## 12:49–12:56

Circle the pale rounded floor machine, shoot a nearby Dreg, then cross sightlines toward the tall wheeled equipment frame beneath the ship and shoot the Dreg beside it.

Proposed region: Dock 13 hangar, pale machine and equipment frame; native map: 13; confidence: medium.

Source feature candidates: G137.
Controller/resource references: 062dd95d:4:2.

Uncertainty: Neither floor machine nor equipment frame has an independently identified supplied feature record.

## 12:57–13:03

Remain near the equipment frame and bodies, then raise the view toward the suspended ship's hull and engine. No explicit activation of the ship is visible. G052/G054/G062 are nearby authored objective candidates, not measured player positions or confirmed interaction sites.

Proposed region: Dock 13 hangar beneath the suspended ship; native map: 13; confidence: medium.

Source feature candidates: G052, G054, G062, G137, G138.
Controller/resource references: 062dd95d:4:2, 062dd95d:4:3.

Uncertainty: The static objective points do not establish where the player stood or whether a completion sensor reported.

## 13:04–13:09

Black loading transition; movement and destination are not visible.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No world-space continuity can be measured across the transition.

## 13:10–13:19

In the cinematic, the Guardian walks toward the suspended ship with Ghost alongside, then stands below it in a wide shot. The hangar landmarks support continuity of setting, while the camera has switched to authored shots.

Proposed region: Dock 13 ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The outro controller has placement map -1 and scope map 13, state index 1.; Cinematic actor positions are not registered playable positions.

## 13:20–13:29

The cinematic cuts above the hull as Ghost flies along it, then behind the stationary Guardian facing the ship, and finally close to Ghost beside the hull. These cuts do not imply corresponding player travel.

Proposed region: Dock 13 ship hangar, cinematic setting; native map: 13; confidence: medium.

Source feature candidates: G137, G138.
Controller/resource references: 992bb471:6:29.

Uncertainty: The last close-up does not show the Guardian.; No boarding or flight occurs within supplied coverage.

## Final visible location

```json
{
  "time_seconds": 809,
  "region": "Dock 13 ship hangar, cinematic setting",
  "map_bubble": 13,
  "visible_landmarks": [
    "Ghost hovering beside the ship",
    "Weathered ship hull",
    "Curved external rail and adjacent hull panels"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The last frame is a cinematic close-up, not a playable camera pose.",
    "The Guardian was last directly visible at 806 facing the ship.",
    "Map 13 is a regional setting association; the outro controller itself has placement map -1 and map-13 state-index-1 scope.",
    "The ship's eventual flight and destination are outside supplied coverage."
  ]
}
```

