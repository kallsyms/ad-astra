# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:37

The player exits a red-rock canyon toward the dark armored base of the tall observation tower, which is ahead and slightly left. The subtitle about the observation tower is visible at 390. That line is authored as seq_d_o1_s06, and its same-named volume tv_seq_d_o1_s06 (S043) covers the tower approach (footprint x 347..496, y -254..-80, floor z about 23). So the player was probably inside that footprint at or just before 390. The adjacent dialogue volume tv_seq_d_o1_s05 (S042, map -1, x 348..397, y -287..-253) lies just south and was probably crossed before the clip.

Proposed region: Rubicon Wastes (mesa/tower area); native map: 14; confidence: medium.

Source feature candidates: S043, S042.
Controller/resource references: 3d68033c:5:9.

Uncertainty: The map-14 assignment rests on the subtitle-text-to-sequence-to-volume name pairing, not on a registered camera pose.; S043's map record lists no controllers, so the volume-to-sequence binding is a name inference.; The subtitle started before 390 (authored duration about 4.0 s), so the volume entry time isn't observed.

## 06:38–06:55

Along the dark armored wall at the tower base, past a Cabal crate, then turning to a rock-wall alcove (Phalanx fight, 408-413) and pressing against a large Cabal at 414-415. This fits the ground level of the sp_simple_tower1 trigger volume (S176, x 359..484, y -195..-78, z 39..84) and the larger sp_simple_carrot volume (S179).

Proposed region: Rubicon Wastes (tower base); native map: 14; confidence: low.

Source feature candidates: S176, S179.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:66.

Uncertainty: No frame registers player position inside S176 or S179. The association rests on the tower being the subject of e01 and the encounter names.; The order of turns between 402 and 408 is unclear.

## 06:56–07:19

Up an inclined metal ramp onto platforms against the tower facade (lit yellow window panels), then along the upper ramp to a doorway framed in red trim that looks out over the dunes (434-439). This is the climb from the tower base toward the terminal level. The terminal-related origins sit at about z 51-53 (S017, S025, S474), and the small sp_simple_tower2 volume (S178) sits higher, at about (419,-145,71).

Proposed region: Rubicon Wastes (observation tower ramps); native map: 14; confidence: low.

Source feature candidates: S176, S178.
Controller/resource references: 77e0c26a:28:64, 77e0c26a:28:65.

Uncertainty: Ramp elevation can't be measured from frames.; S178 is a 2 m-square volume. Whether the player ever touched it is unknown.; The iron_listening_tower object (6077c7e8:4:1, placements near x 451-458, y -146..-167, z 45-47) is only a name hint, not a visual match.

## 07:20–07:36

Inside the tower room at the console the waypoint marks. The 'Let's try that terminal!' subtitle (443-444) corresponds to seq_d_o1_s07, whose same-named volume tv_seq_d_o1_s07 (S044) is a small box (x 404.7..414.4, y -151.4..-138.6, z 41.4..81.4). That box encloses the terminal placement origins pf_placement_button._object (S474, about 406.3,-144.8,52.5) and pf_placement_ch3_button._object (S473), the phase_4_mesa button nav point (S017), the phase_3_mesa_goto nav point (S025) and ap_alarm_mesa (S035, map -1). The player stands within a few metres of the console from 444 to 455.

Proposed region: Rubicon Wastes (observation tower terminal room); native map: 14; confidence: high.

Source feature candidates: S044, S474, S473, S017, S025, S035.
Controller/resource references: 3d68033c:5:10, 33ccb0f0:32:6, 33ccb0f0:61:91.

Uncertainty: Player XYZ isn't registered. Proximity to the S474 origin is inferred from the hold-interaction range and the framing, not measured.; S035 sits in map -1 (unresolved scope), even though its XYZ coincides with the terminal.

## 07:37–07:48

Turning away from the terminal, out past perforated metal panels and an orange pipe to a walkway facing a large far wall and dunes (461-463), then down a sand slope into the field (465-468) as 'CROSS THE FIELD' appears. The new goto's nav point is phase_5_gatehouse_goto (S026, map 9, about 41.3,-91.5,61.9), roughly 370 m west of the terminal in source coordinates. So the route leaves the tower westward.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S026.
Controller/resource references: 33ccb0f0:32:9.

Uncertainty: Exit direction relative to source axes can't be measured. 'Westward' is inferred from the goto target's coordinates, not from any frame.

## 07:49–08:02

The player opens nav mode (labeled RUBICON WASTES, which matches the map-14 alias), summons a sparrow and rides across the sandy field past Cabal structures with emblems and lit windows (474-476), rocks, and Cabal banners at a choke (481-482). Source coordinates place mission-relevant map-14 content between the tower (x about 400) and the tunnel (x about 107-212), including the garage volumes (S167, S169), the dropship landing-zone volumes (S175, S181, S182, S183) and vehicle origins (S464-S472). This ride plausibly crosses some of them.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S167, S169, S175, S181, S182, S183.
Controller/resource references: none.

Uncertainty: None of these volumes is visually registered. The lit Cabal structure at 474-476 could be the garage, but that isn't confirmed.; The player summoned a vehicle rather than using a placed vehicle origin.

## 08:03–08:12

The sparrow enters a rock cave mouth (483-485), then a dark, lined metal tunnel with lamp posts, ending at a large circular sealed iris door (489-492) where the player dismounts. Candidate authored features are the sp_simple_tunnel_front volume (S173, x 107..212, y -145..-28, z 20..55) and the tiny sp_simple_tunnel_rear volume (S174, about 124,-53,33).

Proposed region: Rubicon Wastes (tunnel toward Iron Line); native map: 14; confidence: low.

Source feature candidates: S173, S174.
Controller/resource references: 77e0c26a:28:62, 77e0c26a:28:63.

Uncertainty: No tunnel enemies were engaged, so the occupancy monitors' effect isn't visible.; The tunnel could straddle the map 14 / map 9 boundary.

## 08:13–08:20

On foot along the metal tunnel deck toward a lit vertical lamp panel and the circular door frame (496-500). 'SUPER CHARGED' (493-496) and the Taken notice (499) appear here.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: S173.
Controller/resource references: none.

Uncertainty: The map bubble at 493-500 is unresolved. It could be map 14 or 9, or a boundary.

## 08:21–08:29

Past crates and lockers (502) and a blue-lit circular ring or door (504-505), then into a dark rock cave passage with a waypoint diamond (506-509). The IRON LINE banner matches the map-9 alias. The 'invited us in' subtitle (504-508) is seq_d_o2_s01, whose same-named volume tv_seq_d_o2_s01 (S045, map -1, x 85..118, y -195..-154, z 27..67) lies inside the map-9 tv_bubble footprint (S003, x -88..203, y -239..38). So the player is plausibly inside S045 around 503-504.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S045, S003.
Controller/resource references: 3d68033c:5:13, 33ccb0f0:29:46, db9e22b4:29:46.

Uncertainty: S045 belongs to map -1 (unresolved scope), so its bubble is inferred.; S003's own map record lists no controllers. The bubble entry is inferred from the banner and the objective change.; The gatehouse goal (S026, S353 ambush_door) is about 100 m beyond S045 and not yet reached by 509.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Dark rock cave passage lit orange on the right",
    "Waypoint diamond ahead and to the right",
    "'OPEN THE GATE' objective",
    "'Iron Line, Meridian Bay, Mars' banner (to 508)"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is inferred from the banner, the alias, and the bubble-referenced phase_5 goto completion.",
    "The player is probably just past the tv_seq_d_o2_s01 volume (S045), still short of the gatehouse goal (S026, S353)."
  ]
}
```

