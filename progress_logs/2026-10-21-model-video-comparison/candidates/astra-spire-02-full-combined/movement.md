# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 03:10–03:16

The player follows the sandy channel between the large left boulder and right cliff, turns toward enemies against the right wall, and passes bodies and a green pickup. Regional continuity agrees with the supplied previous-context description. S303 is a candidate area association only: tv_psions, resource 21709520:58:57, source 80d1a7e6; its player trigger is family 29/index 47/config 80d1a7ec.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: S303.
Controller/resource references: 21709520:29:47.

Uncertainty: The regional name is carried from supplied continuity, not a fresh location banner.; S303 membership or crossing is not registered.; Controller scope is state 06c81f49/map 20/index 0, phase 811c9dc5.

## 03:17–03:30

The player advances between rocks toward the low bunker with illuminated roof edges, uses the right rock during reloading, then approaches the fallen Phalanx and the sandy lip outside the entrance.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The bunker has no independently registered authored feature in the inspected atlas.; Its visible identity cannot select bunker squad A versus B.

## 03:31–03:38

The player descends into or beneath the bunker's open front, passes a grated approach, and moves around the right circular-housing panel toward a dark inner wall before looking upward at the roof edge.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The roof and wall occlude the route; exact floor height and interior extent are unknown.

## 03:39–03:50

The player turns outside toward sand and a rectangular pole-mounted fixture, then ascends perforated ramps onto a raised metal route. After looking across the emplacement, the player follows a narrow passage between dark parapets and looks down at the square panel and enemy on the sand.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Visible ramps support elevation change, but no exact Z or authored first/second-floor identity can be assigned.

## 03:51–04:03

The player turns around rock cover onto the sandy route, faces a bunker across a narrow lane beside a tall blade-shaped rock, then turns back toward the square freestanding panel. The interval ends close behind that panel.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The movements establish a local loop around cover, but do not fix the orientation of that loop in source XYZ.

## 04:04–04:15

The player leaves the panel, rounds an angular rock, and gains sight of a broader metal emplacement containing cream housings, red inset containers, and low barriers. After firing, the player withdraws into the narrow gap between the rock and angled metal wall and peeks out again.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The area could correspond to an authored defensive-wall or courtyard encounter, but native names alone cannot discriminate.

## 04:16–04:23

The player pivots from the equipment area toward the dune-facing perimeter, engages an enemy beyond a low barrier, then turns back past the angular rock and returns to the gap facing the equipment.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: This is principally a change in facing and local repositioning, not evidence of a map transition.

## 04:24–04:33

The player looks upward beside the cliff to track an airborne enemy, follows it down toward angled wall panels, then advances through the same gap onto the platform among upright canisters and tall equipment housings.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The enemy's trajectory is not the player's trajectory.; No trigger boundary can be timed to the advance.

## 04:34–04:42

The player rounds the tall housing, approaches pickups and a body beside a low dark barrier, then moves along the platform edge while tracking a Phalanx down the adjacent sandy slope.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The flash at 275 obscures the intervening movement.; The exact player height relative to the Phalanx is not measured.

## 04:43–04:53

The player turns back across the metal deck, engages an enemy on the raised ledge beside the right cliff, then moves among low partitions and circular-housing blocks toward the middle of the emplacement.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible raised ledge cannot be equated with a named authored floor controller.

## 04:54–05:02

After firing over a low panel toward the rock shelf, the player turns toward the sandy side of the equipment, advances between partitions, and rounds paired circular-housing blocks.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The repeated equipment designs prevent unique atlas registration.

## 05:03–05:09

The player fights beside a circular-housing block, reloads while turning away, then faces another raised platform against the cliff. The final view aims toward low cover near tall red-inset fixtures and a narrow pole-mounted apparatus.

Proposed region: Firebase Rubicon; native map: 20; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Regional continuity is supported, but no exact platform or controller match is established.

## Final visible location

```json
{
  "time_seconds": 309,
  "region": "Firebase Rubicon",
  "map_bubble": 20,
  "visible_landmarks": [
    "Raised metal platform against layered rock",
    "Low angled metal cover",
    "Tall fixtures with reddish inset panels",
    "Narrow pole-mounted apparatus",
    "Dark recess beneath the rock overhang"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Region assignment follows supplied continuity and uninterrupted movement; no fresh region banner appears.",
    "The platform is not registered to a specific authored feature or squad.",
    "The final target remains under fire; its defeat and encounter completion are unresolved.",
    "The state at 310 seconds is not supplied."
  ]
}
```

