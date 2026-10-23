# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 04:50–05:02

Crosses the grated firebase platform, turns from the rock shelf toward the sandy equipment lanes, and rounds paired circular-housing blocks. The atlas's map-20 volumes do not register these repeated equipment shapes to a unique position.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional assignment follows continuity and compatible scenery; there is no fresh Firebase Rubicon banner.; Previous-context map attribution is provisional, not independent ground truth.

## 05:03–05:11

Fights beside the equipment blocks, turns across the sandy emplacement, and faces the raised platform with low angled cover, red-inset fixtures, and a dark rock recess behind it.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible raised platform cannot be equated with a named first-floor or second-floor controller solely from its elevation.

## 05:12–05:24

Moves near the foot of the broad metal ramp, fights targets below the adjacent platform and at close range to the right, then redirects fire toward the ramp crest.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Combat obscures short movements between samples; exact platform occupancy is unresolved.

## 05:25–05:39

Faces the circular entrance from below, climbs the central grated ramp, and fights among circular-housing blocks and stacked red-ended cylinders on the upper platform.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Neither the entrance nor the equipment is uniquely registered to an atlas origin.

## 05:40–05:58

Fights across the upper platform toward the circular entrance, retreats behind a tall dark housing, and repeatedly peeks around its edge to engage the Colossus.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No measured location supports assigning these peeks to S302 or S303 volume crossings.

## 05:59–06:06

Walks past bodies and stacked equipment, turns toward the circular entrance, crosses the sandy threshold, and proceeds into the cylindrical passage.

Proposed region: Firebase Rubicon exit passage; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The starting platform is provisionally map 20; the passage's map boundary is not registered.; A doorway transition cannot be inferred from camera parallax alone.

## 06:07–06:15

Runs through a rounded corridor into a lamp-lit chamber, turns right through another circular opening, looks around machinery and containers, then aligns with the ascending passage.

Proposed region: Interior passage between Firebase Rubicon and Rubicon Wastes; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The relative route is visible, but no exact authored tunnel feature or native bubble boundary is identified.

## 06:16–06:22

Ascends the enclosed ramp with orange edge lights and overhead pipes, curves at the upper end, and reaches the bright canyon opening.

Proposed region: Interior passage approaching Rubicon Wastes; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible ramp is not a measured path through the volume atlas.

## 06:23–06:30

Emerges beside layered rock and a dead tree, then turns right toward the observation tower along the sandy approach. S043 is a regional sequence-volume candidate for this transition, not a confirmed crossed boundary.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S043.
Controller/resource references: 3d68033c:5:9.

Uncertainty: The HUD establishes Rubicon Wastes; alias-to-map-14 association is supplied context.; S043 is resource 3d68033c:58:46, source 80d0bbad, map 14. Candidate sequence family 5/index 9 retains placement map -1 despite a map-14 scope; exact crossing and playback ownership are unresolved.

## 06:31–06:41

Follows the thick cable uphill toward the tower, then advances along its black base while engaging enemies near equipment. This is compatible with the broad authored tower1 and carrot approach areas; it does not establish entry into the small elevated tower2 volume.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S176, S179.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:66.

Uncertainty: These are candidate encounter-area associations, not registered player occupancy.; S176 and S179 are map-14 resources 77e0c26a:58:120 and 77e0c26a:58:136 from source 80d12ced; monitors use scope fada0975/map 14/index 0 and phase 811c9dc5.; The atlas supplies volumes and origins, not tower walls, floors, or a camera pose.

## 06:42–06:47

Reloads near the circular-housing block, looks left along the tower base, then follows the cable around the outer side toward the cliff and pale dead tree. The Revive marker stays off the traveled line.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The particular side of the tower is described relative to the camera and landmarks, not a measured compass direction.; No approach to or use of the Revive marker is established.

## 06:48–06:49

Turns toward the cliff-side recess beside the pale tree and aims at two shield-bearing enemies, firing at the nearer one.

Proposed region: Rubicon Wastes; native map: 14; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The specific recess and enemy positions are not registered to authored coordinates or squad membership.

## Final visible location

```json
{
  "time_seconds": 409,
  "region": "Rubicon Wastes",
  "map_bubble": 14,
  "visible_landmarks": [
    "Layered cliff beside the observation tower approach",
    "Pale dead tree at the right edge",
    "Sandy recess beside the cable-following route",
    "Two shield-bearing enemies, with the nearer Phalanx under rifle fire"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 14 follows the visible Rubicon Wastes banner and supplied region alias; the exact location within that map is unregistered.",
    "The particular enemies cannot be assigned conclusively to tower1, tower2, carrot, or another squad.",
    "The nearer target remains unresolved at 409, and no frame 410 is supplied."
  ]
}
```

