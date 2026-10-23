# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:47

The player moves up a dune to the dark Cabal base structure under the tall observation tower. They fight along its front past a crate dispenser, then run along the structure toward a rocky gully.

Proposed region: Rubicon Wastes (HUD banner in the previous chunk); native map: 14; confidence: low.

Source feature candidates: S043, S176, S179.
Controller/resource references: none.

Uncertainty: Bubble 14 is carried forward from the previous chunk's banner and alias reasoning; S043 (tv_seq_d_o1_s06, x 347–496, y −254 to −80), S176 (sp_simple_tower1, x 359–484, y −195 to −78, z 39–84) and S179 (sp_simple_carrot) are large volumes around the tower area. Containment is not registered

## 06:48–06:55

The player fights two Phalanxes in a rock alcove under an overhang next to the tower base.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S176.
Controller/resource references: none.

Uncertainty: The alcove's position relative to the tower is not registered

## 06:56–07:20

The player climbs the sloped metal ramps and walkways on the outside of the tower, fighting a Colossus and Legionaries in front of the lit-window facade, and reaches a doorway by the rock outcrop.

Proposed region: observation tower exterior; native map: 14; confidence: low.

Source feature candidates: S176, S178.
Controller/resource references: none.

Uncertainty: S178 (sp_simple_tower2) is a tiny volume at about (419, −145, z 71–73), above the button point. Its name suggests an upper-tower spawn trigger, but there is no visible link

## 07:21–07:35

The player stands inside the tower room at the console terminal and deploys their Ghost there.

Proposed region: observation tower interior (terminal); native map: 14; confidence: medium.

Source feature candidates: S017, S474, S473, S044, S035, S025.
Controller/resource references: 33ccb0f0:61:91, 33ccb0f0:32:6, 33ccb0f0:5:7, 33ccb0f0:5:8.

Uncertainty: The terminal is matched to S017 (phase_4_mesa.pf_objective_button nav point, (407, −145, 51)), S474 (pf_placement_button object, (406, −145, 53)) and S044 (tv_seq_d_o1_s07, a small volume of about 10 × 13 around it) by name and the visible Ghost-deploy interaction. Exact player XYZ is unknown; S473 (pf_placement_ch3_button) and S025 (phase_3 goto nav point) sit at almost the same XYZ, so co-location does not identify which phase owns the console; S035 (ap_alarm_mesa) is on map −1 (unresolved scope), at the same XYZ

## 07:36–07:49

The player exits to a tower balcony overlooking dunes and a large Cabal wall, drops onto the dune slope past a dead-tree spur, and opens the navigation menu.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S043.
Controller/resource references: none.

Uncertainty: None listed.

## 07:50–08:03

The player rides a sparrow across the field past a large Cabal structure with emblems and yellow lights, rock formations and a Cabal banner, toward a ramp into a dark opening.

Proposed region: Rubicon Wastes (field); native map: 14; confidence: low.

Source feature candidates: S182, S167, S175.
Controller/resource references: none.

Uncertainty: The candidates come only from the geometry: authored volumes lie between the tower (x ≈ 407) and the tunnel volumes (x ≈ 107–212), including S182 (sp_dropship_grotto), S167 (sp_simple_garage_ext) and S175 (sp_dropship_lz_east). No visible feature registers them

## 08:04–08:20

The player passes through a dark rock tunnel with lanterns into a metal tube with round bulkheads, dismounts and walks up a grated ramp.

Proposed region: tunnel between Rubicon Wastes and Iron Line; native map: None; confidence: low.

Source feature candidates: S173, S174, S045.
Controller/resource references: none.

Uncertainty: S173 (sp_simple_tunnel_front, map 14, x 107–212) and S174 (sp_simple_tunnel_rear) are matched by name only; S045 (tv_seq_d_o2_s01, map −1, x 85–118, y −195 to −154) lies between the tunnel volumes and map 9 but has unresolved scope

## 08:21–08:29

The player leaves the tube past a blue-lit circular structure into a dark cavern with lit rock openings, heading toward the 'Open the Gate' waypoint at the right.

Proposed region: Iron Line (HUD banner); native map: 9; confidence: low.

Source feature candidates: S003, S046, S031, S022, S359.
Controller/resource references: 33ccb0f0:29:46, 33ccb0f0:55:92, 33ccb0f0:32:19, 33ccb0f0:29:47.

Uncertainty: Bubble 9 is inferred from 'Open the Gate' matching map 9's phase_6_gatehouse controllers and the gatehouse button (S022, S359 at about (41, −91, 62)), not from a supplied alias; Whether the player is inside S031 (trigger-wall volume, x −2 to 113, y −168 to −61) or S046 (tv_seq_d_o2_s02) is not registered

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line, Meridian Bay, Mars (HUD banner)",
  "map_bubble": 9,
  "visible_landmarks": [
    "dark cavern beyond the tube exit",
    "lit rock openings at left",
    "embers or lights at right",
    "'Open the Gate' waypoint diamond to the right"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is inferred from the gatehouse phase controllers",
    "The player's position relative to S022/S359 (about (41, \u221291, 62)) or S031 is unknown"
  ]
}
```

