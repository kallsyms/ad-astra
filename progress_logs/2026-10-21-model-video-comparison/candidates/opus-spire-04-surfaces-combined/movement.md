# Movement and candidate location narrative

These are model hypotheses, not a registered camera/player trajectory. Source features can match narrative context without establishing actual volume crossings.

[Event and causal narrative](narrative.md) · [Raw output](answer.json)

## 06:30–06:41

The player is on the canyon floor with cables underfoot, approaching the base of the large Cabal tower with a dark barricade and drop crate ahead.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S043.
Controller/resource references: 3d68033c:58:46, 3d68033c:5:9.

Uncertainty: The S043 link rests only on the subtitle matching seq_d_o1_s06, whose sensor references tv_seq_d_o1_s06. The volume is large (x 347-496, y -254 to -80), so this is not a position fix.; Map 14 is inferred from the tower and the later Rubicon Wastes nav label.

## 06:42–06:55

The player fights around the tower base: the barricade, drop crate and a rock overhang/cave wall with lanterns.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The candidate spawner volumes (S176 sp_simple_tower1, S179 sp_simple_carrot) are listed under key 77e0c26a, which may be patrol or strike content and not this mission. The link is not established.

## 06:56–07:20

The player climbs the tower's sloped metal walkways to the upper deck beside the lit-window wall, then reaches a doorway looking out over the dunes.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: S176.
Controller/resource references: 77e0c26a:58:120, 77e0c26a:28:64.

Uncertainty: S176 (z 39-84 over the tower) is cited only as a nearby authored volume. Partial surfaces show a raised tower structure around S474, but they give no camera registration.

## 07:21–07:36

The player is inside the sheltered terminal room at the console.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: S044, S474, S017, S473, S035.
Controller/resource references: 3d68033c:58:47, 3d68033c:5:10, 33ccb0f0:32:6, 33ccb0f0:61:91, 77e0c26a:4:54.

Uncertainty: The 'Let's try that terminal' subtitle matches seq_d_o1_s07, whose sensor references the small S044 volume (x 405-414, y -151 to -139, z 41-81) next to the S474 button (406.3, -144.8, 52.5). This is a strong static match but not a registered player position.; S035 ap_alarm_mesa is on map -1 at the same XY as the button.

## 07:36–07:48

The player leaves the terminal room through perforated doorways onto an outer deck and descends onto the sand slope.

Proposed region: Rubicon Wastes; native map: 14; confidence: medium.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: None listed.

## 07:49–08:03

The player rides a Sparrow across the dune field, past Cabal buildings and crates, toward a Cabal-emblem gate area.

Proposed region: Rubicon Wastes; native map: 14; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: The Cabal structures could be the garage (S169/S475 near x 230-310, y -118 to -13), but there's no registration. The direction relative to source axes is unknown.

## 08:04–08:20

The player rides through a rock tunnel into a metal tube corridor, dismounts at a bulkhead and continues on foot.

Proposed region: unknown; native map: None; confidence: low.

Source feature candidates: none.
Controller/resource references: none.

Uncertainty: This may be the area of S173/S174 (sp_simple_tunnel_*, x 107-212), but the link is unverified.; The bubble boundary between map 14 and map 9 is unknown.

## 08:21–08:29

The Iron Line banner appears, the player passes a circular blue-lit doorway, and enters a dark rocky cave toward a waypoint.

Proposed region: Iron Line; native map: 9; confidence: medium.

Source feature candidates: S003, S045.
Controller/resource references: db9e22b4:29:46, 33ccb0f0:29:46, 33ccb0f0:55:92, 3d68033c:58:48, 3d68033c:5:13.

Uncertainty: Map 9 is inferred from the HUD banner plus the supplied alias. Banner timing can differ from the bubble boundary.; S045 (tv_seq_d_o2_s01, x 85-118, y -195 to -154) is on unresolved map -1. It is linked only by the matching subtitle and its sensor reference.

## Final visible location

```json
{
  "time_seconds": 509,
  "region": "Iron Line",
  "map_bubble": 9,
  "visible_landmarks": [
    "Dark rocky cave just past a circular blue-lit doorway",
    "Waypoint diamond on the right",
    "Objective 'OPEN THE GATE'"
  ],
  "player_xyz": null,
  "uncertainty": [
    "Map 9 is inferred from the banner and the region alias, not from a registered position."
  ]
}
```

