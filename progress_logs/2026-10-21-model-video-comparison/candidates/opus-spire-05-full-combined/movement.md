# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 08:10–08:20

On a sparrow, then on foot, through the metal tube with round bulkheads and a light panel; up the grated ramp to the tube exit.

Proposed region: transit tunnel into Iron Line (inferred); native map: None; confidence: low.

Source feature candidates: S045.
Controller/resource references: none.

Uncertainty: S045 (tv_seq_d_o2_s01, map -1, unresolved scope) is associated by name and position only, carried from the previous chunk; No registration of the tube against any volume

## 08:21–08:31

Out of the tube, past a blue-ringed circular structure, into a reddish rock cavern heading toward the 'Open the Gate' waypoint to the right.

Proposed region: Iron Line, Meridian Bay (HUD banner); native map: 9; confidence: low.

Source feature candidates: S003, S046.
Controller/resource references: 33ccb0f0:55:92, 33ccb0f0:29:46.

Uncertainty: Bubble 9 is inferred from the 'IRON LINE' banner and gatehouse objectives matching the phase_5/phase_6 gatehouse controllers; S046 (tv_seq_d_o2_s02) lies in the south of bubble 9 near the likely entry, but no player position is registered

## 08:32–08:50

Overlooks a floodlit Cabal staging area (white conical tower, green-lit platforms, ramp), turns past a blue twin lamp, and climbs a dark rock passage that comes out above the base near Cabal banners.

Proposed region: Iron Line, Darkness Zone (HUD banner); native map: 9; confidence: low.

Source feature candidates: S003, S001, S352.
Controller/resource references: none.

Uncertainty: S001 (ap_wave_announce2, about (28,-150,67)) and S352 (o_device_invis_ambush, about (67,-140,56)) are in the southern part of the bubble where entry is likely, but neither can be matched to anything visible

## 08:51–09:21

Into the base interior past catwalk ramps, banners and pipes; fights near a white pillar and under blue pipes.

Proposed region: Iron Line gatehouse interior (inferred); native map: 9; confidence: low.

Source feature candidates: S031, S030.
Controller/resource references: 33ccb0f0:29:47, 33ccb0f0:30:49.

Uncertainty: Being inside S031 (x -2 to 113, y -168 to -61, z 50 to 102) is inferred only from the objective change at 531, not from visible geometry; S030 is the authored spawn/climax volume and only plausibly contains the fight

## 09:22–10:09

Moves around the closed round red-glowing gate: the catwalk, the red-lit canister area with white containers, a red wall with a small hatch (583–587), back past blue pipes, and finally up a blue grated ramp toward white crates and a pillar.

Proposed region: Iron Line gatehouse, near the gate (inferred); native map: 9; confidence: low.

Source feature candidates: S353, S359, S022, S029.
Controller/resource references: 33ccb0f0:4:22.

Uncertainty: The round gate is linked to ambush_door S353 and button placement S359 (about (41,-91,63)) by role and name only; The red hatch could be mc_door_a/b (S354/S355 at z 76), but this is unregistered

## Final visible location

```json
{
  "time_seconds": 609,
  "region": "Iron Line, Meridian Bay, Mars (Darkness Zone), gatehouse interior (inferred)",
  "map_bubble": 9,
  "visible_landmarks": [
    "blue-grated ramp",
    "white Cabal crates and pillar at top",
    "red-lit structure at left",
    "enemy on the ramp under fire"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is inferred",
    "Position relative to S022/S359 (about (41,-91,62)) is unknown",
    "The ambush is still in progress"
  ]
}
```

