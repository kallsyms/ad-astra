# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 01:30–01:42

Outer Scablands Cabal outpost: from the dome pods and barricades to under the elevated walkway with its support pillars.

Proposed region: Scablands (HUD label carried from 79–85; Ghost menu at 170); native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The previous chunk's bubble-20 assignment is withdrawn. The 'FIREBASE RUBICON' notice appears only at 179, after a further sparrow drive, so this outpost is probably outside the Rubicon bubble S301; No supplied bubble is registered to this outpost

## 01:43–02:09

Pushing across the outpost to the cylindrical tower base, then to the studded crate stacks and the large structure with lit windows, fighting jump-pack Cabal.

Proposed region: Scablands Cabal outpost; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The path order is visible, but its compass direction isn't registered

## 02:10–02:48

Through or under the lit structure, to a rock-walled area with a low bunker or tunnel mouth under an overhang, fighting inside the overhang, then out along a sand path past a signpost into a canyon.

Proposed region: Scablands Cabal outpost (rear bunker under the overhang); native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The bunker has no matching supplied feature; names like tv_bunker (map 3) are not location proof

## 02:49–02:59

Ghost menu, then a sparrow drive north through a narrow dark canyon toward the waypoint, crossing into the area announced as Firebase Rubicon.

Proposed region: Canyon between the Scablands outpost and Firebase Rubicon; native map: None; confidence: low.

Source feature candidates: S039, S040.
Controller/resource references: 3d68033c:58:42, 3d68033c:58:43, 3d68033c:5:6.

Uncertainty: The Ghost subtitle at 174 could come from the map -1 dialogue volume S040 tv_seq_d_o1_s03 (x 254–331, y −420 to −343, at the south edge of bubble 20), which sequence seq_d_o1_s03 references. That is name and adjacency only; map -1 scope is unresolved; 'North' assumes an approach from the south toward bubble 20, which isn't registered

## 02:59–03:15

On foot on a slope above a hollow, with a mesa skyline and a distant thin tower. The player descends into the hollow and fights Psions.

Proposed region: Firebase Rubicon, Meridian Bay (HUD); native map: 20; confidence: medium.

Source feature candidates: S301, S024, S303.
Controller/resource references: 21709520:58:55, 33ccb0f0:44:83, 33ccb0f0:29:44, 33ccb0f0:55:87, 21709520:58:57.

Uncertainty: Bubble 20 follows from the HUD 'Firebase Rubicon' text matching 'rubicon' names (bubble_reference 33ccb0f0:55:87, tv_bubble S301). This is name-based; Being inside S303 tv_psions (x 266–353, y −324 to −249) is not shown; the Psion tags only match the name

## 03:16–03:29

Through a rocky canyon gap to a lit Cabal barricade structure with a signpost, fighting a Legionary and a Phalanx.

Proposed region: Firebase Rubicon (HUD at 179–186); native map: 20; confidence: low.

Source feature candidates: S301.
Controller/resource references: 21709520:58:55.

Uncertainty: No evidence places the player in S041, S302 or S042

## Final visible location

```json
{
  "time_seconds": 209,
  "region": "Firebase Rubicon, Meridian Bay, Mars (HUD 179\u2013186)",
  "map_bubble": 20,
  "visible_landmarks": [
    "lit Cabal barricade or bunker structure with a light strip",
    "Cabal signpost with horizontal light panels",
    "Cabal corpse on the sand",
    "rock ridge and dune slope"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Bubble 20 rests on the HUD region name matching 'rubicon' controller names; the position inside S301 is unknown"
  ]
}
```

