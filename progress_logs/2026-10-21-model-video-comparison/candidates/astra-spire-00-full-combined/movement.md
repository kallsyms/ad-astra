# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 00:00–00:10

External spacecraft movement above a planetary horizon; no player ground route can be reconstructed.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Spaceflight scenery is not assigned to a mission gameplay bubble.

## 00:11–00:38

Cinematic flyover of orange cliffs and a sandy canyon, followed by a fade and black frames. No observed continuous ground path connects this camera to the arrival point.

Proposed region: unknown; native map: None; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Cinematic camera position and ship position are not player coordinates.

## 00:39–00:47

Arrival on a sandy overlook beside a red flag, equipment, layered rock, and dead vegetation. The camera surveys the horizon and sky before the player summons and mounts a vehicle. The Barrens overlay agrees with the supplied starting-region context.

Proposed region: The Barrens; native map: 18; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No flag, equipment prop, or starting position is matched to an exact supplied object origin.

## 00:48–01:01

Vehicle route descends from the arrival area across sand tracks, passes scattered rocks and dead trees, then approaches the right side of a sharp dune ridge. The region is reaffirmed by the overlay at 61 seconds.

Proposed region: The Barrens; native map: 18; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Inspection of map-18 top-down and oblique views does not register this route to a particular authored volume.

## 01:02–01:11

The rider follows a narrowing route between a high dune on the left and layered rocks on the right, bends through shadow, and emerges toward a sandy rise beneath distant structures.

Proposed region: The Barrens; native map: 18; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Region assignment is carried forward from 61 seconds; a native boundary could precede the later HUD banner.

## 01:12–01:19

After a sharp turn, the vehicle continues along a winding sandy corridor between rock outcrops and reaches its opening into the next basin.

Proposed region: The Barrens–Scablands approach; native map: None; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Exact transition between maps 18 and 1 is unresolved.; No route heading is registered to source X/Y axes.

## 01:20–01:24

The vehicle enters the open Scablands approach, aiming toward cylindrical towers and low metal fortifications, then reaches a low rock lip in front of the defensive area.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Map identity uses the displayed region and supplied alias; the banner does not measure a volume crossing.

## 01:24–01:31

The player dismounts, climbs or jumps onto the low rock lip, looks down across segmented barricades, then advances toward a gap and engages its defender. A round, low metal emplacement lies to the left.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The visible trench-like geometry alone cannot select S055, S057, or S063; those remain hypotheses rather than location matches.

## 01:32–01:38

The player moves around the barricade edge during a reload, confronts a shield-bearing enemy near the entrance of the covered structure, then approaches that entrance after firing and reloading.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: Enemy and player movement are not registered to the atlas's overlapping gate volumes.

## 01:39–01:42

The player passes beneath the metal canopy, moves between red-banded supports, and proceeds up the sand-covered floor toward daylight at the far opening.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: A lower passage is visually clear, but the name gate_low is insufficient to identify S061 as the occupied volume.

## 01:43–01:49

The player emerges beside a large cylindrical tower, aims along the adjoining wall and sandy approach, tracks enemies across the opening, then reloads near low cover while enemies remain ahead.

Proposed region: Scablands; native map: 1; confidence: high.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No observed transition establishes arrival in Firebase Rubicon or any later mission region.

## Final visible location

```json
{
  "time_seconds": 109,
  "region": "Scablands",
  "map_bubble": 1,
  "visible_landmarks": [
    "Tall cylindrical metal tower",
    "Adjoining high metal wall",
    "Sandy approach beyond the covered passage",
    "Low metal cover in the foreground",
    "Armored enemies ahead"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The player remains in active combat; no mission completion or death is observed.",
    "Specific gate or trench volume membership is unresolved.",
    "Location is established at region scale by continuity from the Scablands banner, not by coordinate registration.",
    "No sample establishes the state at 110 seconds."
  ]
}
```

