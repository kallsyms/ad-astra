# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 16:30–16:57

Stationary on the raised stone platform close to the cabled pillar socket, looking up at the dissolving Vex structure and the hovering blue object above the pillar top.

Proposed region: The Legion's Keep (alias for map 28); pillar platform (inferred); native map: 28; confidence: medium.

Source feature candidates: S364, S366, S363, S018, S365.
Controller/resource references: f305afe6:4:43, f305afe6:4:45, f305afe6:4:42, 33ccb0f0:44:62, f305afe6:4:44.

Uncertainty: The pillar ≈ vex_pillar S364 (-4.8,114.1,122.7) is a name and position match only; The hovering object ≈ garden_key S365 (z 137.9, about 15 units above the pillar origin) is a height and name match only

## 16:58–17:09

Turning on the platform from the beam view toward the lower crater and grated bridge, then firing at Primus on the bridge from beside concrete blocks at the platform edge.

Proposed region: Warbase pillar platform overlooking the grated bridge (inferred); native map: 28; confidence: low.

Source feature candidates: S014, S016.
Controller/resource references: f305afe6:58:110, f305afe6:58:116.

Uncertainty: Being inside the broad tv_preboss S014 or kv_boss_arena S016 (z ≥126.8) volumes is unverified

## 17:10–17:48

Down onto the sandy floor past a large cable into a dark covered passage with orange strip lights, then fighting toward its bright opening. Primus and Legionaries close in at the opening.

Proposed region: Covered passage within the warbase (inferred); native map: 28; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: No supplied feature identifies this passage

## 17:49–18:11

Out of the passage onto a rocky slope with white-edged panels, into an open lot with stone blocks and blue containers, and onto higher ground. Primus is killed near a ledge by a tall tank.

Proposed region: Open lot of the warbase (inferred); native map: 28; confidence: low.

Source feature candidates: S021.
Controller/resource references: 33ccb0f0:44:75.

Uncertainty: pf_kill_boss nav point S021 (37.9,143.7,120.5) is only a named objective anchor. The kill location is not registered against it

## 18:13–18:29

Collecting drops near the grated walkway and crater with Vex cubes, then back up the stairs to the spiked pillar socket. The Deploy Ghost prompt shows at 1108–1109.

Proposed region: Second (spiked) pillar near the platform (inferred); native map: 28; confidence: low.

Source feature candidates: S360, S367, S361, S362, S019, S023, S012.
Controller/resource references: 33ccb0f0:4:32, f305afe6:4:46, 33ccb0f0:4:36, 33ccb0f0:4:43, 33ccb0f0:44:68, 33ccb0f0:44:80, f305afe6:58:108.

Uncertainty: Spiked pillar ≈ o_minoeye_cage S360 / o_minotaur_eye S367 / button placement S361/S362 (about -33,115,122, roughly 29 units from S364). The match rests on names and on the visible beam between the two pillars; button_b and button_c share the same position. Which one is active is unknown; tv_boss S012 (x -45.8..-35) is near this pillar, but entry is unverified

## Final visible location

```json
{
  "time_seconds": 1109,
  "region": "Second (spiked) pillar by the cabled pillar platform, The Legion's Keep (inferred)",
  "map_bubble": 28,
  "visible_landmarks": [
    "spiked stone pillar with sphere socket and 'Deploy Ghost' prompt",
    "cabled pillar sphere with beam to the spiked pillar",
    "grated ramp at left",
    "city skyline at right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "The spiked pillar \u2248 S360/S367/S361 is a name and position match only",
    "Whether the Ghost was deployed after 1109 is unseen"
  ]
}
```

