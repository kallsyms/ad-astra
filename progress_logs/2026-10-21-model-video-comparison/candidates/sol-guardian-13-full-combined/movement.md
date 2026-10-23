# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 21:30–21:32

Run through the enclosed service passage past metal frames and crates, then turn right beyond the diagonal red wall marking.

Proposed region: Tower Hangar approach passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region is identified from the ensuing Tower Hangar banner and continuous route, not atlas registration.

## 21:33–21:35

Descend the stairs between tall padded wall panels and emerge into the industrial hangar.

Proposed region: Tower Hangar entrance, The Last City, Earth; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The mission atlas's Cosmodrome hangar volumes are not associated with this Tower entrance.

## 21:36–21:43

Turn left across the platform, traverse a short drop, approach the stairs beside the large red pipes, climb to the upper work area and approach Amanda beside the orange display.

Proposed region: Tower Hangar, Amanda Holliday's workstation approach; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied Tower geometry registers these stairs, pipes or workstation.

## 21:44–21:58

The vendor interface obscures world movement until the view returns facing Amanda at the same workstation.

Proposed region: Amanda Holliday's workstation, Tower Hangar; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Physical continuity during the interface is inferred from the matching before-and-after world views.

## 21:59–22:06

Turn away from Amanda, move toward the recessed machinery wall, descend to the lower route, turn left and climb the short stairs onto the fenced passage along the hangar wall.

Proposed region: Tower Hangar, return route from Amanda; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Directions are relative to the recorded camera, not source-world axes.

## 22:07–22:11

Turn right from the fenced passage, ascend the broad padded-wall stairway, then bend left past the tall metal frames and crates.

Proposed region: Tower Hangar exit stairs and service passage; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The repeated padded-wall and crate landmarks support a return through the entrance route, without proving exact path overlap.

## 22:12–22:16

Continue through repeated rectangular frames and orange panels, passing crates and floor mats, then enter the curved exit passage.

Proposed region: Passage between Tower Hangar and Tower Plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 22:17–22:20

Exit the red-sided doorway, follow the exterior route between tall red posts and descend into the open plaza toward the blue kiosks.

Proposed region: Tower Plaza, The Last City, Earth; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible banner transition does not define an exact sensor crossing.

## 22:21–22:25

Cross between the blue kiosk towers, pass toward the blue banners and broad stairs, then angle toward the lower entrance beneath the raised platform.

Proposed region: Tower Plaza, route to the Hall of Guardians entrance; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 22:26–22:29

Descend toward the illuminated crest wall, turn left around it and continue down the short interior stairs into the banner-lined hall.

Proposed region: Hall of Guardians approach beneath Tower Plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The destination name is supported by the active objective and ensuing vendor chamber; no separate location banner defines the hall entrance.

## 22:30–22:34

Cross the interior hall along the circular floor motif, passing desks beneath red-and-black banners, and continue through the far arch toward the central-table chamber.

Proposed region: Hall of Guardians interior approach; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 22:35–22:38

Enter the chamber, descend toward the central table, pass Ikora Rey and continue around the table's right edge toward Zavala beside the rear steps.

Proposed region: Hall of Guardians, central Vanguard table; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Zavala's identity is confirmed by the subsequent interface and the world label at 1376.

## 22:39–22:55

Zavala's loading, quest and vendor screens obscure the world after the approach.

Proposed region: Last world position: beside Zavala at the Hall of Guardians' central table; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No physical movement is directly observable during the interface.

## 22:56–22:59

Remain beside Zavala and the table while the camera rotates to show the Guardian from the side and the opposite stairway beyond the tabletop.

Proposed region: Hall of Guardians, central Vanguard table; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera rotation does not establish a significant change in player position.

## 23:00–23:27

Character, subclass, quest and ship-preview interfaces obscure the world. The subsequent world view returns beside the same table.

Proposed region: Last world position: Hall of Guardians, central Vanguard table; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Physical position during menus is carried from matching surrounding world views; the ship preview is not spatial movement.

## 23:28–23:29

Stand beside the table, turn the view toward Zavala and open Nav Mode. The HUD labels the broader location Tower Plaza.

Proposed region: Hall of Guardians, within the HUD-labeled Tower Plaza region; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The broader HUD region label does not mean the Guardian has returned outdoors.

## Final visible location

```json
{
  "time_seconds": 1409,
  "region": "Hall of Guardians beside Commander Zavala and the central Vanguard table; broader HUD location Tower Plaza",
  "map_bubble": null,
  "visible_landmarks": [
    "Commander Zavala beside the Guardian",
    "Central table with documents, displays and tabletop objects",
    "Hanging yellow-and-red banner",
    "Broad interior steps and curved chamber structure",
    "Nav Mode overlay with Go to Orbit and No Tracked Items"
  ],
  "player_xyz": null,
  "uncertainty": [
    "No supplied geometry registers this Tower chamber.",
    "The Tower Plaza HUD label describes a broader region and does not establish an outdoor position.",
    "No departure is visible, and the 1410 endpoint is unsampled."
  ]
}
```

