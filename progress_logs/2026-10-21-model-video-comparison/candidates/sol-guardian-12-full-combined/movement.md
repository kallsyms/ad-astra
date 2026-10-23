# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 19:50–19:59

Zavala's vendor interface obscures the world. The return at 1200 supports continuity beside the central table; the preceding context reports the same location.

Proposed region: Tower Vanguard chamber beside Zavala; world position obscured; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The previous-context location is continuity evidence, not independently measured position.; The mission atlas does not register this Tower chamber.

## 20:00–20:26

At 1200 the Guardian is beside Zavala and the table. Character, subclass and quest screens then cover the world until a dark transition at 1226. Cursor travel does not indicate physical travel.

Proposed region: Last world view: Tower Vanguard chamber beside Zavala; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: World position during menus is carried forward, not observed.

## 20:27–20:30

Turn away from Zavala, pass around the central table and the purple-robed figure, then ascend the broad steps toward the curved doorway.

Proposed region: Tower Vanguard chamber exit; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Approach prompts do not define measured interaction radii.

## 20:31–20:36

Run through the curved doorway along the central aisle of the red-bannered hall, between vendor counters, toward the far rectangular opening.

Proposed region: Tower interior vendor hall; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature or controller is registered to this hall.

## 20:37–20:41

Turn left beyond the far opening, climb the interior stairs, turn across the red-and-gray landing and climb the wider staircase into the outdoor plaza.

Proposed region: Tower interior stairs to plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 20:42–20:48

Turn left in the plaza around the blue-paneled structure, ascend shallow steps beneath the canopy and approach Banshee-44's counter beneath wall-mounted weapons.

Proposed region: Tower plaza and Banshee-44's weapons stall; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The vendor label identifies the destination but supplies no native map registration.

## 20:49–21:08

Vendor loading and weapon selection cover the world. The subsequent return at 1269 is at the same counter.

Proposed region: Last world view: Banshee-44's counter; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Physical position is not visible while the vendor interface is open.

## 21:09–21:11

Return at Banshee-44's counter and rotate the view outward toward the plaza and railing. The Guardian remains close to the stall.

Proposed region: Banshee-44's stall overlooking the Tower plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Camera rotation and character displacement cannot be fully separated from these samples.

## 21:12–21:18

The character screen covers the world during the primary-weapon change. Physical location is carried forward from the Gunsmith stall.

Proposed region: Last world view: Banshee-44's stall; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Equipment-screen motion provides no world-space trajectory.

## 21:19–21:24

Leave the stall area, turn onto the exterior walkway and follow the blue building wall on the left with the city railing on the right. Continue past tall red uprights to the red Tower Hangar sign.

Proposed region: Tower exterior walkway toward Hangar entrance; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible destination sign does not establish a mission-atlas bubble.

## 21:25–21:32

Turn left into the signed opening, follow the service corridor through successive support frames, descend the short ramp near a white equipment case and turn right beside stacked containers.

Proposed region: Tower passage to Hangar; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The waypoint is a screen-space guide, not measured player XYZ.

## 21:33–21:35

Move between tall padded wall panels, descend the entry stairs and enter the large industrial hangar as its location banner appears.

Proposed region: Tower Hangar entrance, The Last City, Earth; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Banner timing does not locate an exact sensor boundary.; The mission map-13 hangar features are not associated with this Tower location.

## 21:36–21:43

Turn left along the industrial platform, traverse a short drop, approach the metal stairs beside red pipes, climb to the workstation level and approach Amanda Holliday beside the orange display.

Proposed region: Tower Hangar, route to Amanda Holliday's workstation; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied geometry registers the stairs, pipes or workstation.; The last world frame darkens during the interface transition.

## 21:44–21:49

Vendor loading and Amanda Holliday's ship-retrieval panel obscure the world. The last observed physical destination is her workstation.

Proposed region: Last world view: Amanda Holliday's workstation, Tower Hangar; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The final screen is a vendor interface, not a world view.

## Final visible location

```json
{
  "time_seconds": 1309,
  "region": "Amanda Holliday vendor interface; last world location at her workstation in Tower Hangar, The Last City, Earth",
  "map_bubble": null,
  "visible_landmarks": [
    "Final interface: Amanda Holliday portrait",
    "Final interface: A Titan Rises, Retrieve Your Ship and Claim Your Ship reward icon",
    "Last world view at 1302\u20131303: Amanda Holliday's workstation beside an orange display",
    "Approach route: metal stairs, industrial platforms and large red pipes"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Physical location is carried forward from the world view at 1303.",
    "The ship reward is offered but no claim is visible.",
    "No supplied Tower map registration exists.",
    "No frame at 1310 is available."
  ]
}
```

