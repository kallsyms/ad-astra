# Sol spawn ledger — focused

Readable rendering of the original [answer](answer.json). Claims are model observations, not coordinator corrections.

## Events

### E1 — [530, 531]

Player leaves the rock passage; the survive-ambush objective becomes visible at 531. This establishes HUD presentation, not encounter arming.

Frames: [530, 531]

### E2 — [541, 542]

At least three bulky Cabal are visible along the elevated right ramp/platform, including airborne movement. A Legionary label is readable at 542 beside the tall white pillar and red-lit recess.

Frames: [541, 542]

### E3 — [544, 561]

Individual defeats occur around the pillar, lower equipment bank and pipe-side ledge. A Psion is labeled at 548; Legionaries are labeled at 555 and 558. The close Legionary falls by 561.

Frames: [544, 545, 548, 551, 555, 556, 558, 560, 561]

### E4 — [566, 578]

A small purple-armed enemy and a bulky Cabal occupy the banner-wall platform at 566. Fighting shifts toward the circular hatch and white equipment barriers; a small enemy is shot down by 578.

Frames: [566, 568, 569, 575, 576, 577, 578]

### E5 — [583, 587]

Player approaches the red wall's circular fitting. Close views show the fitting, but no reliable opening or activation is established; perspective changes account for much of its apparent size change.

Frames: [583, 584, 585, 586, 587]

### E6 — [574, 591]

The large circular hatch has a visible solid face at 574 and a dark open passage at 590–591. Opening time is unknown between these observations.

Frames: [574, 590, 591]

### E7 — [591, 601]

Cabal appear near the open hatch and move toward the twin blue pipes. Psion and Centurion labels become readable. The Centurion is defeated by 601.

Frames: [591, 592, 593, 594, 595, 597, 599, 600, 601]

### E8 — [603, 618]

The circular hatch is visibly shut at 603. Residual fighting continues below the central rocks, at the ramp and beside the blue pipes; a pipe-side Legionary is defeated by 618.

Frames: [603, 604, 605, 609, 610, 616, 617, 618]

### E9 — [626, 630]

Hatch face is present at 626; a bulky enemy is visible in the approach at 627, and the hatch is open at 628. Multiple Cabal advance or jump around the threshold by 630.

Frames: [626, 627, 628, 629, 630]

### E10 — [632, 636]

Player withdraws behind gray equipment barriers. The hatch is shut again at 636 while a Legionary remains active near the white pillar.

Frames: [632, 633, 634, 635, 636]

### E11 — [637, 642]

Combat spreads around the pillar and lower equipment bank. Bulky enemies jump, and a shield-bearing Phalanx remains visibly alive at 642.

Frames: [637, 638, 639, 640, 641, 642]

### E12 — [644, 649]

A Legionary and smaller enemy are engaged near the red wall. A defeat is indicated during 645–647, followed by withdrawal and reloading. No whole-group clear or encounter completion is visible by 649.

Frames: [644, 645, 646, 647, 648, 649]

## Arrival clusters

These are observational clusters; they are not proven distinct native waves.

### W1

**arrival interval:** [541, 542]

**visible composition:** At least three bulky Cabal simultaneously at 541; across the fighting, at least one Legionary and one Psion are positively labeled.

**entry location:** Elevated right ramp/platform beside the tall white pillar; exact doorway crossing unseen.

**candidate native ids:** []

**last observed kill:** {"time_interval": [560, 561], "observation": "Close Legionary falls."}

**clear status:** Unknown; subsequent enemies may be survivors.

**delay observations:** ["10 seconds from objective appearance at 531 (E1) to first clear group view at 541 (E2); creation time unknown."]

**uncertainty:** Composition is a lower bound, not an authored squad definition.

### W2

**arrival interval:** [566, 566]

**visible composition:** At least two enemies: one small purple-armed figure and one bulky Cabal.

**entry location:** Raised platform beneath the banner, near the blue pipes; later combat reaches the hatch-side equipment deck.

**candidate native ids:** []

**last observed kill:** {"time_interval": [577, 578], "observation": "Small enemy collapses beside red cover."}

**clear status:** Unknown; weak candidate for a separate arrival cluster.

**delay observations:** ["5 seconds from close Legionary defeat at 561 (E3) to platform enemies at 566 (E4); not a demonstrated inter-wave delay."]

**uncertainty:** Could consist entirely of W1 survivors revealed by player movement.

### W3

**arrival interval:** [591, 595]

**visible composition:** At least two distinct enemies; labels establish Psion and Centurion. A Legionary is encountered later at the pipes.

**entry location:** Open circular hatch and adjoining raised walkway toward the twin blue pipes.

**candidate native ids:** []

**last observed kill:** {"time_interval": [617, 618], "observation": "Pipe-side Legionary defeat; membership in this cluster is provisional."}

**clear status:** Unknown; quiet views afterward cover only selected lanes.

**delay observations:** ["13 seconds from small-enemy collapse at 578 (E4) to hatch-side enemy visibility at 591 (E7).", "Centurion defeat at 601 (E7) precedes the later Legionary defeat at 618 (E8) by 17 seconds."]

**uncertainty:** Open-hatch association is stronger than proof that every enemy crossed it.

### W4

**arrival interval:** [627, 630]

**visible composition:** At least three Cabal visible around the hatch approach by 630. Later labels establish Legionary and Phalanx; smaller Psion-like enemies also fight on the deck.

**entry location:** Circular hatch approach below the gray equipment barriers; enemies spread around the pillar and red-wall platform.

**candidate native ids:** []

**last observed kill:** {"time_interval": [646, 647], "observation": "Small-enemy defeat indicated near the red wall; attribution remains provisional."}

**clear status:** Unconfirmed through 649; Phalanx last clearly alive at 642.

**delay observations:** ["9 seconds from pipe-side defeat at 618 (E8) to first approach enemy at 627 (E9).", "37 seconds between open-hatch observations at 591 (E6) and 628 (E9); these are observations, not opening timestamps."]

**uncertainty:** No fixed spawn timer follows from these intervals; later enemies could include previously occluded survivors.

## Spatial Findings

```json
{
  "candidate_correspondences": [
    {
      "visual": "Red-wall circular fitting approached at 583–587",
      "authored_candidates": [
        "S353 ambush_door",
        "S359 phase_6_gatehouse.pf_placement_button_door._object",
        "S022 phase_6_gatehouse.pf_objective_button_door._nav_point"
      ],
      "assessment": "Functional/contextual candidates only; no accepted visual registration."
    },
    {
      "visual": "Elevated arrival lanes and door-associated platforms",
      "authored_candidates": [
        "S354 mc_door_a",
        "S355 mc_door_b",
        "S356 mc_door_left",
        "S357 mc_door_right"
      ],
      "assessment": "Atlas places these above the objective-door origins. Neither visible hatch nor screen-relative left/right is assigned to a specific source ID."
    },
    {
      "visual": "Ambush encounter area",
      "authored_candidates": [
        "S030 gatehouse encounter volume",
        "S031 player-trigger volume",
        "S000–S002 wave-announcement activity points"
      ],
      "assessment": "Authored context supports candidates for encounter control; announcement points do not establish enemy creation locations."
    }
  ],
  "registered_player_xyz": null,
  "limits": "Authored atlas contains volumes and origins, not physical walls or walkable floors. Directions above are relative to pictured landmarks. No camera probes or geometry rendering were performed. The 26-pixel timestamp strip is outside gameplay."
}
```

## Camera Review

```json
[]
```

## Subtitle Cues

```json
[]
```

## Unresolved

```json
[
  "No readable dialogue subtitles are visible; the survive-ambush text is an objective cue. Earlier server arming remains unknown.",
  "Native squad identities and authored composition are unverified; candidate_native_ids remain empty.",
  "W2 may be a continuation of W1 rather than a separate arrival.",
  "Exact creation times and most threshold crossings are unseen.",
  "Hatch transitions are bounded by observations, not continuously tracked.",
  "No last individual kill proves any complete group clear.",
  "Visual doors and platforms remain unregistered to source coordinates.",
  "The bounded source read was truncated, limiting reliable sequence linkage; no sequence duration is treated as an observed spawn delay."
]
```
