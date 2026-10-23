# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 03:10–03:16

Follow the sandy approach between the large left boulder and right cliff, turning right to engage the second Psion and passing bodies and a green glow. Continuity supports Firebase Rubicon; S301 and S303 are regional trigger candidates, not measured occupancy.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: S301, S303.
Controller/resource references: 21709520:29:45, 21709520:29:47.

Uncertainty: The current frames contain no region banner; the regional association uses supplied continuity and uninterrupted scenery.; No camera registration establishes either volume crossing.

## 03:17–03:29

Advance between the rocks toward the low strip-lit fortification, fighting along its approach and keeping a narrow upright rock to the right of the firing line. Finish near bodies outside the entrance.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The fortification cannot be uniquely matched to a supplied object origin or named squad.

## 03:30–03:37

Move down to the open shelter entrance, aim into its interior, then close along the right-hand equipment block with several circular protrusions. A brief arm action and bright wash obscure the immediate surroundings.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible equipment has no secure authored feature match.; No console use or door activation is demonstrated.

## 03:38–03:47

Turn from the shelter toward its exterior slope, climb the grated ramp, briefly survey the wider compound, then continue uphill between tall dark panels and the cliff. Round the panel edge to an overlook.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The atlas contains authored volumes, not the visible ramp or a walkable surface model.; Ascending the ramp does not identify a native floor or phase controller.

## 03:48–03:54

Aim from the overlook down toward a square metal panel beside a jagged rock slab and small upright sign-like structures. Leave the ledge, reload near the rocks, and turn around the slab to face a second open shelter.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Samples establish a change in relative height and viewpoint but do not resolve every intervening footstep or landing.

## 03:55–04:03

Fight toward the second shelter entrance, turn back around the tall rock slab, and approach the square panel in the sandy lane. Finish behind its dark reverse face after firing and reloading.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The two shelter views are distinguishable visually but lack unique supplied object identifiers.

## 04:04–04:15

Leave panel cover with the pistol, round the boulder, and peek into the larger machinery area across a low dark wall. Exchange rifle fire, retreat along the rock and sloping metal wall to reload, then peek out again.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No authored courtyard boundary or defensive-wall placement is registered to these views.

## 04:16–04:30

Turn toward the dune-facing side and engage a Legionary near low cover. Return to the narrow passage beside the cliff and sloping panels, track an airborne Psion downward, and advance toward beige upright housings after reloading.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Enemy vertical movement does not locate an insertion point or author a player route.

## 04:31–04:37

Enter among beige equipment housings and paired cylindrical containers, close against the housing beside the sloping wall, then turn around it toward a low barrier and fallen actor with pickups.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The whiteout at 275 prevents resolving the intermediate movement.; No unique feature identifies this housing in the atlas.

## 04:38–04:44

Fight beside the low barrier at close range, tracking the Phalanx down the sandy side beyond a horizontal rail. Turn back across the open metal area while reloading and look toward the higher platform at the cliff.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The target moves downhill; the samples do not prove that the player follows it to the same level.

## 04:45–04:53

Aim upward along the right rock face at the higher platform, then move between low barriers and machinery across grated and solid metal sections. Finish looking across cover toward the opposite rocky side.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The static first-floor and second-floor squad names cannot establish which visible platform is intended.

## 04:54–05:02

Fire across a low barrier, turn toward nearby circular-faced equipment, and engage a close Psion. Reload while threading between large housings and canisters, then round two upright equipment blocks toward the rock-side lane.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The equipment layout supports local visual continuity but no exact authored coordinate match.

## 05:03–05:09

Fight a Psion in the sandy lane beside equipment and rocks, reload, and pivot toward a raised metal platform beneath a large dark rock overhang. Aim at the next enemy near upright structures on that platform.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The dark overhang is a visible landmark, not an independently identified room or map boundary.; The final platform has no secure authored feature match.

## Final visible location

```json
{
  "time_seconds": 309,
  "region": "Firebase Rubicon",
  "map_bubble": 20,
  "visible_landmarks": [
    "Raised metal platform beneath a large dark rock overhang",
    "Upright metal structures beside the targeted actor",
    "Jagged tan rock outcrops bordering the platform",
    "Sandy foreground and nearby equipment housings"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Firebase Rubicon/map 20 remains a region-level continuity inference, not a measured camera-to-atlas match.",
    "The final platform and overhang have no uniquely identified supplied feature.",
    "The player is firing at the final sample; the target's outcome and subsequent progression are unseen."
  ]
}
```

