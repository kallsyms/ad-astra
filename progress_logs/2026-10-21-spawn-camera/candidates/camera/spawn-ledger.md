# Sol spawn ledger — camera

Readable rendering of the original [answer](answer.json). Claims are model observations, not coordinator corrections.

## Events

### E1 — [530, 531]

Player enters the chamber; an ambush-survival objective appears at 531. This establishes visible notification, not server arming.

Frames: [530, 531]

### E2 — [534, 542]

Bright upright shapes on the right platform at 534–535 are ambiguous. By 541, multiple armored enemies occupy its ramp; at 542, one is airborne beside the tall white column and a Legionary is labeled below.

Frames: [534, 535, 541, 542]

### E3 — [543, 561]

Fighting spreads between the column-side slope, lower equipment bank and blue-pipe ledge. A Legionary approaches to melee range at 557–560 and is down by 561.

Frames: [543, 548, 553, 557, 560, 561]

### E4 — [566, 578]

Enemies occupy the upper platform near a small equipment housing. A close small enemy disappears during the 568–569 attack; another is engaged beside red cover at 577–578.

Frames: [566, 568, 569, 577, 578]

### E5 — [583, 587]

Player closely inspects a circular fitting on the red wall. No visible interaction prompt, activation or door opening is established.

Frames: [583, 585, 586, 587]

### E6 — [568, 590]

A large circular hatch beyond a short ramp shows a solid radial face at 568–569; a dark open aperture is visible by 590. Opening time is unseen.

Frames: [568, 569, 590]

### E7 — [591, 603]

Enemies appear along the raised route between the open hatch and blue pipes, including an airborne heavy enemy. Psion and Centurion labels are visible during combat. The circular hatch shows its solid radial face again at 603.

Frames: [591, 594, 595, 597, 600, 603]

### E8 — [604, 617]

Remaining contacts are encountered below the platform, on the central ramp and beside the blue pipes. The pipe-side Legionary is struck and visibly breaks down at 616–617; subsequent reward feedback supports a kill.

Frames: [604, 605, 609, 616, 617, 618]

### E9 — [626, 631]

A circular hatch beyond gray equipment changes from a solid face at 626 to an open passage by 627–628. Multiple enemies occupy the passage, with a heavy enemy labeled Centurion and another airborne figure.

Frames: [626, 627, 628, 629, 630, 631]

### E10 — [632, 649]

Player withdraws behind equipment, then reengages enemies around the white column. The hatch has a solid face at 636. Legionaries and a shield-bearing Phalanx remain active; later combat reaches the red wall. No encounter completion is shown.

Frames: [632, 636, 639, 642, 644, 645, 647, 649]

## Arrival clusters

These are observational clusters; they are not proven distinct native waves.

### W1

**arrival interval:** [null, 541]

**visible composition:** At least three armored enemies on the right ramp/platform at 541; subsequent labels establish Legionary and Psion presence in this opening combat period.

**entry location:** Right raised platform and descending ramp beside the white column; original doorway crossing unseen.

**candidate native ids:** []

**last observed kill:** {"time_interval": [560, 561], "observation": "Close Legionary falls; attribution to this initial cluster is provisional."}

**clear status:** Unknown; later enemies may include survivors.

**delay observations:** [{"seconds": 10, "endpoints": [531, 541], "meaning": "Objective first visible to confirmed ramp group, not arming-to-spawn delay."}]

**uncertainty:** Possible earlier figures at 534–535 are insufficient for a reliable count or creation time.

### W2

**arrival interval:** [null, 566]

**visible composition:** At least two enemies near the upper equipment housing; small unshielded silhouettes are consistent with Psions.

**entry location:** Upper platform, near the blue-pipe side; entry itself unseen.

**candidate native ids:** []

**last observed kill:** {"time_interval": [578, 579], "observation": "Small enemy engaged beside red cover is down by 579."}

**clear status:** Unknown.

**delay observations:** [{"seconds": 5, "endpoints": [561, 566], "meaning": "Close Legionary down to upper-platform contacts observed."}]

**uncertainty:** May be redistribution of W1 rather than a separate arrival.

### W3

**arrival interval:** [null, 591]

**visible composition:** At least one Psion and one Centurion, identified at 595 and 600; additional armored contacts are visible but cannot be reliably deduplicated.

**entry location:** Raised hatch-side route toward the blue pipes; airborne movement at 591 and 597. Direct emergence is not established.

**candidate native ids:** []

**last observed kill:** {"time_interval": [616, 617], "observation": "Pipe-side Legionary death; membership in W3 remains uncertain. Centurion defeat is supported at 600–601."}

**clear status:** Unknown despite a subsequent interval without visible targets.

**delay observations:** [{"seconds": 12, "endpoints": [579, 591], "meaning": "Downed small enemy to next observed hatch-side contact."}, {"seconds": 13, "endpoints": [617, 630], "meaning": "Pipe-side death to confirmed multi-enemy passage view; no clear-to-spawn timer established."}]

**uncertainty:** Creation time, exact hatch origin and separation from earlier survivors are unknown.

### W4

**arrival interval:** [null, 627]

**visible composition:** At least three enemies visible together around 630, including a labeled Centurion and an airborne armored figure. Later combat establishes Legionary and Phalanx presence.

**entry location:** Open circular passage beyond gray equipment, then column-side lower floor.

**candidate native ids:** []

**last observed kill:** {"time_interval": [645, 646], "observation": "Red-wall Legionary defeat is supported by depleted health and death effects; exact cluster membership is uncertain."}

**clear status:** Not demonstrated; a Psion remains visibly active at 647 and the sample ends at 649.

**delay observations:** [{"seconds": 1, "endpoints": [626, 627], "meaning": "Closed-face hatch sample to open-passage/contact sample; opening and enemy creation need not coincide."}]

**uncertainty:** Later shielded and small enemies may be additional arrivals or members already concealed.

## Spatial Findings

```json
{
  "candidate_correspondences": [
    {
      "features": "White vertical column, sloped metal ramps, gray portable equipment, blue pipe pair and circular red-lit hatches",
      "assessment": "Useful retail-relative landmarks. No source mesh, package or coordinate correspondence is independently established."
    },
    {
      "features": "Circular hatch views at 568, 590, 603, 626 and 636",
      "assessment": "Support changing door states. Identity across all viewpoints remains provisional because camera orientation changes."
    }
  ],
  "registered_player_xyz": null,
  "limits": [
    "Map-9 provenance identifies compound 80d2596a; provenance alone does not register a retail camera.",
    "room.json reports missing assets and unsupported convex records; dynamic doors and textures are absent.",
    "Projected source origins are not mesh centers.",
    "The 26-pixel timestamp strip lies outside the 640x360 gameplay image.",
    "Directions are relative to the cited views, not world compass bearings."
  ]
}
```

## Camera Review

```json
[
  {
    "probe": "a",
    "matching_features": [
      "Industrial cover",
      "Rock enclosure",
      "Raised floor"
    ],
    "mismatches": [
      "Dominant trapezoidal opening lacks an established retail counterpart",
      "Cover and landmark arrangement are unverified"
    ],
    "accepted": false,
    "reason": "Generic resemblance supplies no independent landmark registration."
  },
  {
    "probe": "b",
    "matching_features": [
      "Cavern setting",
      "Industrial facade and ramp-like foreground"
    ],
    "mismatches": [
      "Broad foreground and facade proportions lack a matching retail view",
      "No verified column, pipe and hatch constellation"
    ],
    "accepted": false,
    "reason": "Wider perspective does not establish correspondence."
  },
  {
    "probe": "c",
    "matching_features": [
      "Metal floor seams",
      "Equipment beside an opening",
      "Rock beyond"
    ],
    "mismatches": [
      "Camera looks through a trapezoidal opening",
      "Retail arrival passages are circular; no unused landmarks validate this pose"
    ],
    "accepted": false,
    "reason": "Unregistered hypothesis; camera receipts do not prove visual alignment."
  }
]
```

## Subtitle Cues

```json
[
  {
    "frame_interval": [
      531,
      538
    ],
    "paraphrase": "Objective directs the player to survive an ambush.",
    "kind": "Objective overlay, not dialogue subtitle",
    "unresolved_trigger_candidates": [
      "Area entry",
      "Earlier encounter arming",
      "Delayed objective presentation"
    ]
  },
  {
    "frame_interval": [
      530,
      649
    ],
    "paraphrase": null,
    "kind": "No readable dialogue subtitle identified",
    "unresolved_trigger_candidates": []
  }
]
```

## Unresolved

```json
[
  "Native squad definitions and visual-to-native candidate IDs remain unestablished; empty ID lists mean unknown.",
  "First creation and off-camera entry times are unknown.",
  "Unique totals cannot be recovered from repeated, occluded contacts.",
  "No whole-group clear endpoint is proven.",
  "Door transitions occur partly off-camera; hatch identity across views needs independent registration.",
  "No fixed engine timer follows from these observation intervals.",
  "All three proposed camera poses remain rejected as registrations."
]
```
