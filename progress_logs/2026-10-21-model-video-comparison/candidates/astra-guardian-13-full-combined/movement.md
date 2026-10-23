# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 21:30–21:32

Run past the slanted structural wall and stacked crates, then turn right toward the hangar entrance passage.

Proposed region: Tower interior, approach to Tower Hangar; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The region is established retrospectively by the immediately following Tower Hangar title; no supplied Tower geometry is registered.

## 21:33–21:35

Descend between tall wall panels toward a mesh barrier, reach the lower landing and turn left.

Proposed region: Tower Hangar entrance; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The title's appearance cannot locate a precise authored region boundary.

## 21:36–21:43

Cross the hangar toward the broad staircase under the red conduits, climb to the raised work area and approach Amanda's large orange display.

Proposed region: Tower Hangar, route to Amanda Holliday; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Cosmodrome map 13's hangar names do not establish a match to this Tower hangar.

## 21:44–21:57

Amanda's loading, reward and stock interfaces obscure the world. Continued presence at her workstation is inferred from the world views before and after them.

Proposed region: Tower Hangar, Amanda Holliday's workstation; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Vendor portraits do not supply a physical player pose.

## 21:58–22:03

Turn away from Amanda and the orange display, traverse the raised platform beside machinery bays, descend to the lower hangar floor and turn left.

Proposed region: Tower Hangar, departure from Amanda's work area; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 22:04–22:10

Climb a short metal staircase, follow the fenced exterior-facing walkway along the wall, turn right and climb the larger stairwell toward the crate-lined interior.

Proposed region: Tower Hangar exit route; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Similar entrance landmarks support a return route, but exact overlap with the inbound path is not measured.

## 22:11–22:16

Turn left past crates, run through the angular passage and successive illuminated frames, then bend right toward daylight.

Proposed region: Tower passage between Hangar and Plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No exact native subregion identifier is available.

## 22:17–22:20

Exit between red panels onto the terrace and descend to the plaza facing blue-and-white kiosks and red posts.

Proposed region: Tower Plaza; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: HUD naming supports the region but not a map-bubble assignment.

## 22:21–22:28

Run between the kiosks, pass left of the broad stairs, descend beneath the upper terrace toward the illuminated wall crest, then turn left down another passage.

Proposed region: Tower Plaza, descending route toward Hall of Guardians; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The destination name follows the displayed quest and continuous route, not a new location banner.

## 22:29–22:34

Enter the red-bannered hall, cross its central circular floor design and pass through the straight central passage toward the arched planning chamber.

Proposed region: Hall of Guardians approach; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The exact boundary of the named hall is not visible.

## 22:35–22:38

Enter the chamber, descend to the central planning table, pass Ikora on the near side and continue along the right edge toward Zavala at the far end beneath the tall central ornament.

Proposed region: Hall of Guardians, Vanguard planning chamber; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Zavala's identity at the endpoint is corroborated by the subsequent portrait and return-to-world label, not a registered location.

## 22:39–22:55

Zavala's loading, quest and stock interfaces obscure the world. The player is inferred to remain at the far end of the planning table.

Proposed region: Hall of Guardians, beside Zavala; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The interface supplies no player position or camera registration.

## 22:56–22:59

Remain beside the planning table and rotate the camera across its illuminated surface toward the room's entrance stairs and bookshelves.

Proposed region: Hall of Guardians, Vanguard planning chamber; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Small player translations cannot be measured from the camera turn.

## 23:00–23:27

Character, subclass, quest and ship-preview interfaces obscure the world. Matching table-side views before and after support continued presence in the chamber.

Proposed region: Hall of Guardians, inferred table-side position; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The ship model is an item-preview asset and does not establish any world-space ship location.

## 23:28–23:29

Return to the table-side world view and rotate toward Zavala and the hanging banners while opening navigation mode.

Proposed region: Hall of Guardians, beside Zavala and the planning table; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No departure is visible before coverage ends.

## Final visible location

```json
{
  "time_seconds": 1409,
  "region": "Hall of Guardians, beside Zavala and the central planning table in the Tower",
  "map_bubble": null,
  "visible_landmarks": [
    "Commander Zavala beside the table",
    "Illuminated planning-table surface",
    "Tall hanging yellow and red banners",
    "Steps along the chamber wall",
    "Curved blue-gray chamber structure"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The HUD uses the broader Tower Plaza title while navigation mode is open; the chamber identity is supported by the continuous route, displayed quest destination and vendor identity.",
    "Go to Orbit is only a prompt at the endpoint; no orbit transition is observed.",
    "No supplied Tower geometry or registered world transform establishes an exact location."
  ]
}
```

